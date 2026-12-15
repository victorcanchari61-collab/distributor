# Pasar el VPS de .NET a Go (una sola vez)

Después de esto, cada push a `main` que toque `titanicgo/` se despliega solo con `desplegar.sh`.
Todo se corre como root en el VPS, dentro de `/var/www/distributor`.

Primero haz push (el borrado de `Backend/` y `Frontend/` más este `desplegar.sh`). Mientras el VPS no tenga
Go ni `titanicgo/.env`, el despliegue se detiene con un aviso y no toca nada: .NET sigue sirviendo desde
`publish/` y Nginx sigue con `Frontend/dist/`, que no están en git y el `git pull` no borra. Luego sigue estos
pasos, y al final corre `TODO=1 bash desplegar.sh` o vuelve a lanzar el workflow.

## 1. Respaldo de la base

```bash
mysqldump --single-transaction --routines <base> > ~/respaldo-antes-de-go.sql
```

## 2. Go y Node

```bash
curl -fsSL https://go.dev/dl/go1.27.0.linux-amd64.tar.gz | tar -C /usr/local -xz   # la versión de go.mod o mayor
/usr/local/go/bin/go version
node -v    # ya está por la web vieja; Vite pide Node 20 o mayor
```

## 3. `.env` de producción

Crea `/var/www/distributor/titanicgo/.env` (está en `.gitignore`, vive solo en el VPS) tomando los valores
de `Backend/Backend/appsettings.Production.json`:

```dotenv
APP_NAME="Titanic D"
APP_ENV=production
APP_DEBUG=false
APP_URL=http://IP-O-DOMINIO

LOG_CHANNEL=stderr
LOG_LEVEL=info

DATABASE_URL=mysql://USUARIO:CLAVE@127.0.0.1:3306/BASE      # la de ConnectionStrings:DefaultConnection

CACHE_STORE=memory
QUEUE_CONNECTION=sync
SESSION_DRIVER=cookie
BROADCAST_CONNECTION=log

JWT_KEY=...            # la MISMA que Jwt:Key: así las sesiones abiertas (web y app) siguen valiendo
JWT_ISSUER=DistributorApi
JWT_AUDIENCE=DistributorClient
JWT_EXPIRE_MINUTES=120

APISPERU_TOKEN=...     # ApisPeru:Token
APISPERU_URL=https://dniruc.apisperu.com/api/v1/

WHATSAPP_URL_PUBLICA=http://IP-O-DOMINIO
WHATSAPP_DELAY_MS=4000
WHATSAPP_DIR=storage/whatsapp

FACTURACION_DIAS_CREDITO=30
```

Luego: `cd titanicgo && /usr/local/go/bin/go run . key:generate` (llena `APP_KEY`).

## 4. Primer build y migraciones

```bash
cd /var/www/distributor/titanicgo
npm ci && npm run build && rm -f public/hot
/usr/local/go/bin/go build -trimpath -o app .
./app migraciones:base     # marca como aplicadas las migraciones que .NET ya corrió en esta base
./app migrate --force      # corre solo las que faltan (las tablas del framework)
./app migrate:status       # todas deben salir como aplicadas
```

## 5. Archivos subidos

Las fotos de flota/conductores y logos que guardaba .NET pasan a `titanicgo/storage/uploads`:

```bash
find /var/www/distributor -path '*wwwroot/uploads' -type d     # dónde los tenía .NET
mkdir -p storage/uploads && cp -a RUTA_ENCONTRADA/. storage/uploads/
```

## 6. Servicio y Nginx

```bash
cp deploy/distributor-go.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now distributor-go
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: IP-O-DOMINIO' http://127.0.0.1:8020/api/producto    # 401 = arriba (otro host da 400)

# Nginx: respalda el sitio actual y aplica deploy/nginx-distributor.conf
# (si hay HTTPS, conserva las líneas listen 443/ssl_* y cambia solo los location)
nginx -t && systemctl reload nginx

# Apagar lo viejo
systemctl disable --now distributor-backend
systemctl disable --now whatsapp-service 2>/dev/null || pm2 delete whatsapp 2>/dev/null || true
```

## 7. Comprobar

- Panel: entrar por el navegador, abrir varios módulos.
- App móvil: iniciar sesión (apunta a `http://80.65.211.175/api`, no cambia).
- WhatsApp: hay que volver a vincular el celular una vez (Configuración > Empresa > WhatsApp, código QR).
- Después ya puedes hacer push de `main`: el workflow corre el `desplegar.sh` nuevo.

## Si algo sale mal

```bash
systemctl disable --now distributor-go
systemctl enable --now distributor-backend   # .NET sigue publicado en /var/www/distributor/publish
# y restaurar el sitio de Nginx respaldado
```
