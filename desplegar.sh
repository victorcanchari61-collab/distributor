#!/usr/bin/env bash
#
# Despliega lo último de main en este VPS.
#
# Lo corre GitHub Actions por SSH en cada push (.github/workflows/desplegar.yml), y también se
# puede correr a mano: `bash /var/www/distributor/desplegar.sh`. Con TODO=1 rehace todo aunque
# no haya cambios (por ejemplo, después de tocar titanicgo/.env).
#
# Si cambió titanicgo/: compila la web y el binario, migra, cambia el binario y reinicia. Si algo
# falla antes del cambio se detiene ahí, y el servicio sigue con la versión que ya tenía.
#
# La primera vez en el VPS hay pasos a mano (Go, .env, systemd, Nginx): titanicgo/deploy/README.md.

set -euo pipefail

# Todo dentro de una función: el `git pull` de abajo puede cambiar este mismo archivo mientras
# corre, y bash lee los scripts de a poco. Así ya está leído entero antes de empezar.
main() {

RAIZ=/var/www/distributor
APP="$RAIZ/titanicgo"
export PATH="$PATH:/usr/local/go/bin"
export GOTOOLCHAIN=auto

cd "$RAIZ"

antes=$(git rev-parse HEAD)
# --ff-only: si alguien tocó el código en el VPS, falla en vez de pisarlo.
git pull --ff-only --quiet origin main
despues=$(git rev-parse HEAD)
echo "Versión: ${antes:0:7} -> ${despues:0:7}"

cambio() {
  [ "${TODO:-0}" = "1" ] && return 0
  git diff --name-only "$antes" "$despues" | grep -q "^$1"
}

if ! cambio "titanicgo/"; then
  echo "== Sin cambios en titanicgo"
  echo "Despliegue terminado: ${despues:0:7}"
  return
fi

cd "$APP"

if [ ! -f .env ] || ! command -v go >/dev/null; then
  echo "Falta preparar el VPS para Go (titanicgo/.env o Go): sigue titanicgo/deploy/README.md."
  echo "No se tocó nada: lo que estaba sirviendo sigue igual."
  exit 1
fi

echo "== Web: compilación"
npm ci --no-audit --no-fund --loglevel=error
npm run build
rm -f public/hot
# Copias comprimidas (.gz): con `gzip_static on` Nginx las entrega tal cual.
find public/build -type f \( -name '*.js' -o -name '*.css' -o -name '*.svg' -o -name '*.json' \) -exec gzip -kf -9 {} +

echo "== Servidor: compilación"
go build -trimpath -o app.nuevo .

echo "== Migraciones"
./app.nuevo migrate --force

echo "== Cambio de binario y reinicio"
mv -f app.nuevo app
systemctl restart distributor-go

# Que de verdad haya levantado: 401 es lo esperado sin sesión. En producción el servidor solo acepta
# el host de APP_URL (a otro le responde 400), así que la prueba lo manda.
host=$(grep '^APP_URL=' .env | sed -E 's|^APP_URL=https?://||; s|[:/].*||')
codigo=000
for _ in $(seq 1 30); do
  codigo=$(curl -s -o /dev/null -w "%{http_code}" -H "Host: $host" http://127.0.0.1:8020/api/producto || true)
  [ "$codigo" = "401" ] && break
  sleep 2
done
if [ "$codigo" != "401" ]; then
  echo "El servidor no respondió (código $codigo). Últimas líneas del servicio:"
  journalctl -u distributor-go -n 30 --no-pager
  exit 1
fi
echo "Servidor arriba."

echo "Despliegue terminado: ${despues:0:7}"
}

main "$@"
exit
