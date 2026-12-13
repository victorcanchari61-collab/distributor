import type { DeudaImportada } from './deudaAnteriorApi'

/*
 * Lee el respaldo .sql (phpMyAdmin) del sistema anterior y saca lo que quedó por cobrar y por pagar.
 *
 * Se lee en el navegador y no en el servidor: el archivo pesa decenas de MB y no hace falta subirlo entero — al
 * servidor solo viaja lo pendiente. Las reglas son las del sistema anterior:
 *  - Por cobrar: ventas al crédito (id_tipo_pago 2) vigentes (estado 1 y no en ventas_anuladas). Lo pagado son las
 *    filas de dias_ventas con estado 1; el resto de esas filas son cuotas sin pagar o pagos que se deshicieron.
 *  - Por pagar: compras al crédito, y lo pagado sale de dias_compras con estado 1.
 * Solo queda lo que tiene saldo. El nombre del cliente o proveedor va como texto: no se cruza con nada.
 */

type Fila = Record<string, string | null>

/** Las filas de una tabla del volcado: cada `INSERT INTO `tabla` (...) VALUES (...),(...);`. */
function leerTabla(sql: string, tabla: string): Fila[] {
  const filas: Fila[] = []
  const cabecera = new RegExp('INSERT INTO `' + tabla + '` \\(([^)]*)\\) VALUES\\s*', 'g')
  let m: RegExpExecArray | null
  while ((m = cabecera.exec(sql))) {
    const columnas = m[1].split(',').map((c) => c.trim().replace(/`/g, ''))
    let i = cabecera.lastIndex
    const n = sql.length
    const blanco = (c: string) => c === ' ' || c === '\n' || c === '\r' || c === '\t'
    for (;;) {
      while (i < n && (blanco(sql[i]) || sql[i] === ',')) i++
      if (i >= n || sql[i] === ';') break
      if (sql[i] !== '(') break
      i++
      const valores: (string | null)[] = []
      for (;;) {
        while (blanco(sql[i])) i++
        if (sql[i] === "'") {
          // Texto entre comillas: \' y '' son comillas dentro del texto.
          let texto = ''
          i++
          for (;;) {
            if (i >= n) throw new Error(`El respaldo está cortado en la tabla ${tabla}.`)
            const c = sql[i]
            if (c === '\\') {
              const sig = sql[i + 1]
              texto += sig === 'n' ? '\n' : sig === 'r' ? '\r' : sig === 't' ? '\t' : sig === '0' ? '' : sig
              i += 2
            } else if (c === "'") {
              if (sql[i + 1] === "'") {
                texto += "'"
                i += 2
              } else {
                i++
                break
              }
            } else {
              texto += c
              i++
            }
          }
          valores.push(texto)
        } else {
          let fin = i
          while (fin < n && sql[fin] !== ',' && sql[fin] !== ')') fin++
          const crudo = sql.slice(i, fin).trim()
          valores.push(crudo === 'NULL' ? null : crudo)
          i = fin
        }
        while (blanco(sql[i])) i++
        if (sql[i] === ',') {
          i++
          continue
        }
        if (sql[i] === ')') {
          i++
          break
        }
        throw new Error(`No se entiende el respaldo cerca de la tabla ${tabla}.`)
      }
      const fila: Fila = {}
      columnas.forEach((c, k) => (fila[c] = valores[k] ?? null))
      filas.push(fila)
    }
    cabecera.lastIndex = i
  }
  return filas
}

const num = (v: string | null | undefined) => {
  const x = Number(v ?? 0)
  return Number.isFinite(x) ? x : 0
}
const r2 = (x: number) => Math.round(x * 100) / 100

/** "2026-12-03" o "2026-12-03 10:28:09" → "2026-12-03"; las fechas en cero ("0000-00-00") no valen. */
function dia(v: string | null | undefined): string | null {
  const t = (v ?? '').slice(0, 10)
  return /^\d{4}-\d{2}-\d{2}$/.test(t) && !t.startsWith('0000') ? t : null
}

/**
 * La fecha y hora de un pago: la real si la hay, si no el día programado. El sistema anterior guardaba la hora de
 * Perú; aquí todo se guarda en UTC, así que se convierte (Perú es UTC-5 todo el año).
 */
function momento(real: string | null | undefined, programado: string | null | undefined): string {
  const r = (real ?? '').trim()
  const local =
    /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}/.test(r) && !r.startsWith('0000')
      ? r.slice(0, 19).replace(' ', 'T')
      : `${dia(programado) ?? new Date().toISOString().slice(0, 10)}T12:00:00`
  return new Date(`${local.length === 16 ? `${local}:00` : local}-05:00`).toISOString()
}

function agrupar(filas: Fila[], clave: string) {
  const mapa = new Map<string, Fila[]>()
  for (const f of filas) {
    const k = f[clave] ?? ''
    const lista = mapa.get(k)
    if (lista) lista.push(f)
    else mapa.set(k, [f])
  }
  return mapa
}

export interface RespaldoLeido {
  deudas: DeudaImportada[]
  /** Para comprobar que es el archivo correcto: cuántas ventas y compras traía en total. */
  ventas: number
  compras: number
}

export function leerRespaldoAnterior(sql: string): RespaldoLeido {
  const ventas = leerTabla(sql, 'ventas')
  const compras = leerTabla(sql, 'compras')
  if (ventas.length === 0 && compras.length === 0)
    throw new Error('Este archivo no parece un respaldo del sistema anterior: no tiene ventas ni compras.')

  const anuladas = new Set(leerTabla(sql, 'ventas_anuladas').map((f) => f.id_venta))
  const pagosVenta = agrupar(leerTabla(sql, 'dias_ventas'), 'id_venta')
  const detalleVenta = agrupar(leerTabla(sql, 'productos_ventas'), 'id_venta')
  const pagosCompra = agrupar(leerTabla(sql, 'dias_compras'), 'id_compra')
  const detalleCompra = agrupar(leerTabla(sql, 'productos_compras'), 'id_compra')
  const productos = new Map(leerTabla(sql, 'productos').map((p) => [p.id_producto, p.descripcion ?? '']))
  const clientes = new Map(leerTabla(sql, 'clientes').map((c) => [c.id_cliente, c]))
  const proveedores = new Map(
    leerTabla(sql, 'proveedores').map((p) => [p.proveedor_id, p.razon_social || p.nombre_comercial || '']),
  )

  const deudas: DeudaImportada[] = []

  for (const v of ventas) {
    if (v.id_tipo_pago !== '2' || v.estado !== '1' || anuladas.has(v.id_venta)) continue
    const total = r2(num(v.total))
    const pagos = (pagosVenta.get(v.id_venta ?? '') ?? [])
      .filter((p) => p.estado === '1' && num(p.monto) > 0)
      .map((p) => ({
        fecha: momento(p.fecha_pago_real, p.fecha),
        monto: r2(num(p.monto)),
        metodo: (p.tipo_pago ?? '').trim() || 'Sin método',
      }))
    const pagado = r2(pagos.reduce((s, p) => s + p.monto, 0))
    if (total <= 0 || total - pagado <= 0.009) continue
    deudas.push({
      tipo: 'COBRAR',
      origenId: num(v.id_venta),
      documento: [v.serie, v.numero].filter(Boolean).join('-'),
      nombre: (clientes.get(v.id_cliente)?.datos ?? '').trim() || `Cliente #${v.id_cliente}`,
      // Para que cada vendedor vea las de sus rutas: con esto el servidor halla la ruta del cliente.
      documentoCliente: clientes.get(v.id_cliente)?.documento ?? null,
      rutaAnterior: clientes.get(v.id_cliente)?.id_ruta ?? null,
      fecha: dia(v.fecha_emision) ?? new Date().toISOString().slice(0, 10),
      vencimiento: dia(v.fecha_vencimiento),
      total,
      detalle: (detalleVenta.get(v.id_venta ?? '') ?? []).map((d) => ({
        producto: (productos.get(d.id_producto) ?? '').trim() || `Producto #${d.id_producto}`,
        unidad: (d.medida ?? '').trim() || null,
        cantidad: num(d.cantidad),
        precio: num(d.precio),
        subtotal: r2(num(d.cantidad) * num(d.precio)),
      })),
      pagos,
    })
  }

  for (const c of compras) {
    if (c.id_tipo_pago !== '2') continue
    const total = r2(num(c.total))
    const pagos = (pagosCompra.get(c.id_compra ?? '') ?? [])
      .filter((p) => p.estado === '1' && num(p.monto) > 0)
      .map((p) => ({
        fecha: momento(p.fecha_pago_real, p.fecha),
        monto: r2(num(p.monto)),
        metodo: (p.tipo_pago ?? '').trim() || 'Sin método',
      }))
    const pagado = r2(pagos.reduce((s, p) => s + p.monto, 0))
    if (total <= 0 || total - pagado <= 0.009) continue
    deudas.push({
      tipo: 'PAGAR',
      origenId: num(c.id_compra),
      documento: [c.serie, c.numero].filter(Boolean).join('-'),
      nombre: (proveedores.get(c.id_proveedor) ?? '').trim() || `Proveedor #${c.id_proveedor}`,
      fecha: dia(c.fecha_emision) ?? new Date().toISOString().slice(0, 10),
      vencimiento: dia(c.fecha_vencimiento),
      total,
      detalle: (detalleCompra.get(c.id_compra ?? '') ?? []).map((d) => ({
        producto: (productos.get(d.id_producto) ?? '').trim() || `Producto #${d.id_producto}`,
        unidad: null,
        cantidad: num(d.cantidad),
        precio: num(d.precio),
        subtotal: r2(num(d.cantidad) * num(d.precio)),
      })),
      pagos,
    })
  }

  return { deudas, ventas: ventas.length, compras: compras.length }
}
