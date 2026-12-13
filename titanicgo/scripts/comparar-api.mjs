/*
 * Compara el mismo endpoint en el backend .NET y en Go: lo que se migró tiene que devolver lo mismo.
 *
 * Uso: node scripts/comparar-api.mjs /permiso/mios /permiso/catalogo ...
 *   COMPARAR_EMAIL / COMPARAR_PASSWORD: con quién entrar (un usuario de prueba).
 *   COMPARAR_USUARIO_ID: en vez de entrar, firma un token local para ese usuario con la JWT_KEY del .env
 *   (solo en desarrollo: sirve para probar permisos de roles que no son administrador).
 *   DOTNET_URL (por defecto http://127.0.0.1:5220) y GO_URL (por defecto http://127.0.0.1:8020).
 *
 * Los números se comparan por valor (10.5000 == 10.5) y el orden de las llaves no importa.
 */
import { createHmac } from 'node:crypto'
import { readFileSync } from 'node:fs'

const dotnet = process.env.DOTNET_URL ?? 'http://127.0.0.1:5220'
const go = process.env.GO_URL ?? 'http://127.0.0.1:8020'
const token = process.env.COMPARAR_USUARIO_ID ? firmarLocal(process.env.COMPARAR_USUARIO_ID) : await entrar()

let fallas = 0
for (const ruta of process.argv.slice(2)) {
  const [a, b] = await Promise.all([pedir(dotnet, ruta), pedir(go, ruta)])
  const diferencias = []
  if (a.status !== b.status) diferencias.push(`status: .NET ${a.status} / Go ${b.status}`)
  comparar(a.cuerpo, b.cuerpo, '$', diferencias)
  if (diferencias.length === 0) {
    console.log(`OK    ${ruta}`)
  } else {
    fallas++
    console.log(`DIFF  ${ruta}`)
    for (const d of diferencias.slice(0, 15)) console.log(`      ${d}`)
    if (diferencias.length > 15) console.log(`      … y ${diferencias.length - 15} más`)
  }
}
process.exit(fallas ? 1 : 0)

async function entrar() {
  const email = process.env.COMPARAR_EMAIL
  const password = process.env.COMPARAR_PASSWORD
  if (!email || !password) {
    console.error('Define COMPARAR_EMAIL y COMPARAR_PASSWORD, o COMPARAR_USUARIO_ID')
    process.exit(2)
  }
  const res = await fetch(`${dotnet}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  })
  return (await res.json()).token
}

function firmarLocal(usuarioId) {
  const env = Object.fromEntries(
    readFileSync(new URL('../.env', import.meta.url), 'utf8')
      .split(/\r?\n/)
      .filter((l) => l.includes('=') && !l.startsWith('#'))
      .map((l) => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]),
  )
  const b64 = (o) => Buffer.from(JSON.stringify(o)).toString('base64url')
  const cuerpo = `${b64({ alg: 'HS256', typ: 'JWT' })}.${b64({
    sub: String(usuarioId),
    iss: env.JWT_ISSUER,
    aud: env.JWT_AUDIENCE,
    exp: Math.floor(Date.now() / 1000) + 600,
  })}`
  return `${cuerpo}.${createHmac('sha256', env.JWT_KEY).update(cuerpo).digest('base64url')}`
}

async function pedir(base, ruta) {
  const res = await fetch(`${base}/api${ruta}`, { headers: { Authorization: `Bearer ${token}` } })
  const texto = await res.text()
  let cuerpo
  try {
    cuerpo = JSON.parse(texto)
  } catch {
    cuerpo = texto
  }
  return { status: res.status, cuerpo }
}

function comparar(a, b, camino, diferencias) {
  if (typeof a === 'number' && typeof b === 'number') {
    if (Math.abs(a - b) > 1e-9) diferencias.push(`${camino}: ${a} ≠ ${b}`)
    return
  }
  if (Array.isArray(a) || Array.isArray(b)) {
    if (!Array.isArray(a) || !Array.isArray(b)) return diferencias.push(`${camino}: uno es lista y el otro no`)
    if (a.length !== b.length) diferencias.push(`${camino}: largo ${a.length} ≠ ${b.length}`)
    for (let i = 0; i < Math.min(a.length, b.length); i++) comparar(a[i], b[i], `${camino}[${i}]`, diferencias)
    return
  }
  if (a && b && typeof a === 'object' && typeof b === 'object') {
    for (const k of new Set([...Object.keys(a), ...Object.keys(b)])) {
      if (!(k in a)) diferencias.push(`${camino}.${k}: solo en Go`)
      else if (!(k in b)) diferencias.push(`${camino}.${k}: solo en .NET`)
      else comparar(a[k], b[k], `${camino}.${k}`, diferencias)
    }
    return
  }
  if (a !== b) diferencias.push(`${camino}: ${JSON.stringify(a)} ≠ ${JSON.stringify(b)}`)
}
