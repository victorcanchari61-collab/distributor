import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  ArrowDownLeft,
  ArrowUpRight,
  Ban,
  CheckCircle2,
  Eye,
  FileUp,
  HandCoins,
  History,
  ReceiptText,
  Wallet,
} from 'lucide-react'
import { Alert, Badge, Button, Input, ListPage, Modal, Select, StatCard, Tabs, cn, useToast } from '../../components/ui'
import type { DataTableColumn } from '../../components/ui'
import { ApiError } from '../../lib/apiClient'
import { fechaHora } from '../../lib/fechas'
import { usePermisos } from '../../lib/permisos'
import { useRealtime } from '../../lib/realtime'
import { deudaAnteriorApi } from './deudaAnteriorApi'
import type {
  DeudaAnterior,
  DeudaAnteriorFicha,
  DeudaImportada,
  ResumenDeudasAnteriores,
  TipoDeudaAnterior,
} from './deudaAnteriorApi'
import { etiquetaMetodo, metodoPagoApi } from './finanzasApi'
import type { MetodoPagoOpcion } from './finanzasApi'
import { leerRespaldoAnterior } from './leerRespaldoAnterior'

const SUB = 'finanzas.deudasanteriores'

const soles = (n: number) => `S/ ${n.toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`

/** "2026-12-03T00:00:00" → "03/12/2026": un día, sin pasarlo por la zona horaria. */
const dia = (v: string | null) => (v ? v.slice(0, 10).split('-').reverse().join('/') : '—')

const cantidad = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 3 })

/** En qué va una deuda: nadie pagó nada, ya abonó una parte, o está cancelada del todo. */
type Estado = 'SIN_ABONO' | 'CON_ABONO' | 'CANCELADA'

const estadoDe = (d: { pagado: number; saldo: number }): Estado =>
  d.saldo <= 0.009 ? 'CANCELADA' : d.pagado > 0.009 ? 'CON_ABONO' : 'SIN_ABONO'

const ESTADO: Record<Estado, { etiqueta: string; tono: 'danger' | 'warning' | 'success' }> = {
  SIN_ABONO: { etiqueta: 'Sin abonos', tono: 'danger' },
  CON_ABONO: { etiqueta: 'Con abonos', tono: 'warning' },
  CANCELADA: { etiqueta: 'Cancelada', tono: 'success' },
}

/** Los filtros de arriba de la tabla: "Pendientes" junta las sin abono y las con abono. */
type Filtro = 'PENDIENTES' | Estado | 'TODAS'
const FILTROS: { id: Filtro; etiqueta: string }[] = [
  { id: 'PENDIENTES', etiqueta: 'Pendientes' },
  { id: 'SIN_ABONO', etiqueta: 'Sin abonos' },
  { id: 'CON_ABONO', etiqueta: 'Con abonos' },
  { id: 'CANCELADA', etiqueta: 'Canceladas' },
  { id: 'TODAS', etiqueta: 'Todas' },
]
const pasaFiltro = (f: Filtro, e: Estado) => f === 'TODAS' || (f === 'PENDIENTES' ? e !== 'CANCELADA' : f === e)

/** El lote que viaja al servidor en cada llamada al importar. */
const LOTE = 150

/**
 * Lo que quedó por cobrar y por pagar en el sistema anterior.
 *
 * Se sube una vez el respaldo (.sql) del sistema viejo: se lee aquí mismo, se revisa y se importan solo las deudas
 * con saldo, con su detalle de productos y los pagos que ya tenían (historial fijo, con el método de pago de allá).
 * Lo que falta se cobra o paga con los métodos de este sistema, y eso sí mueve la caja.
 */
export function DeudasAnterioresPage() {
  const toast = useToast()
  const { puede } = usePermisos()
  const [tipo, setTipo] = useState<TipoDeudaAnterior>('COBRAR')
  const [filtro, setFiltro] = useState<Filtro>('PENDIENTES')
  const [filas, setFilas] = useState<DeudaAnterior[]>([])
  const [resumen, setResumen] = useState<ResumenDeudasAnteriores | null>(null)
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState('')
  const [viendo, setViendo] = useState<number | null>(null)
  const [cobrando, setCobrando] = useState<DeudaAnterior | null>(null)
  const [importando, setImportando] = useState(false)

  const cargar = useCallback(async () => {
    try {
      // Se traen todas, también las canceladas: el estado se filtra aquí, con su contador en cada botón.
      const [lista, res] = await Promise.all([deudaAnteriorApi.listar(tipo, true), deudaAnteriorApi.resumen()])
      setFilas(lista)
      setResumen(res)
      setError('')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'No pudimos cargar las deudas.')
    } finally {
      setCargando(false)
    }
  }, [tipo])

  useEffect(() => {
    setCargando(true)
    void cargar()
  }, [cargar])

  useRealtime(['deudasanteriores'], () => void cargar())

  const cobrar = tipo === 'COBRAR'
  const conteo = useMemo(() => {
    const c: Record<Filtro, number> = { PENDIENTES: 0, SIN_ABONO: 0, CON_ABONO: 0, CANCELADA: 0, TODAS: filas.length }
    for (const d of filas) {
      const e = estadoDe(d)
      c[e]++
      if (e !== 'CANCELADA') c.PENDIENTES++
    }
    return c
  }, [filas])
  const visibles = useMemo(() => filas.filter((d) => pasaFiltro(filtro, estadoDe(d))), [filas, filtro])

  const columnas: DataTableColumn<DeudaAnterior>[] = [
    { key: 'documento', label: 'Documento', sortable: true, searchable: true, width: 140 },
    {
      key: 'nombre',
      label: cobrar ? 'Cliente' : 'Proveedor',
      sortable: true,
      searchable: true,
      width: 260,
    },
    { key: 'fecha', label: 'Fecha', sortable: true, value: (d) => d.fecha, render: (d) => dia(d.fecha), width: 110 },
    {
      key: 'estado',
      label: 'Estado',
      sortable: true,
      width: 120,
      value: (d) => ESTADO[estadoDe(d)].etiqueta,
      render: (d) => <Badge tone={ESTADO[estadoDe(d)].tono}>{ESTADO[estadoDe(d)].etiqueta}</Badge>,
    },
    {
      key: 'diasVencida',
      label: 'Atraso',
      align: 'right',
      sortable: true,
      width: 100,
      render: (d) =>
        d.saldo <= 0 ? (
          <span className="text-ink-soft">—</span>
        ) : d.diasVencida > 0 ? (
          <span className={cn('font-semibold', d.diasVencida > 60 ? 'text-red-600' : 'text-amber-600')}>
            {d.diasVencida} días
          </span>
        ) : (
          <span className="text-ink-soft">Al día</span>
        ),
    },
    { key: 'total', label: 'Total', align: 'right', sortable: true, render: (d) => soles(d.total), width: 120 },
    { key: 'pagado', label: 'Pagado', align: 'right', sortable: true, render: (d) => soles(d.pagado), width: 120 },
    {
      key: 'saldo',
      label: 'Saldo',
      align: 'right',
      sortable: true,
      width: 120,
      render: (d) => <span className="font-bold text-ink">{soles(d.saldo)}</span>,
    },
  ]

  return (
    <ListPage
      icon={<History size={20} />}
      title="Deudas del sistema anterior"
      description="Lo que quedó por cobrar y por pagar en el sistema viejo, con su detalle y los pagos que ya tenía."
      actions={
        puede(SUB, 'importar') && (
          <Button size="sm" onClick={() => setImportando(true)}>
            <FileUp size={15} />
            Subir respaldo
          </Button>
        )
      }
      alert={error ? <Alert>{error}</Alert> : undefined}
      stats={
        <>
          <StatCard
            label="Por cobrar"
            value={soles(resumen?.porCobrar ?? 0)}
            icon={<ArrowDownLeft size={18} />}
            tono="sys"
            hint={`${resumen?.deudasPorCobrar ?? 0} ventas al crédito`}
          />
          <StatCard
            label="Por pagar"
            value={soles(resumen?.porPagar ?? 0)}
            icon={<ArrowUpRight size={18} />}
            tono="warning"
            hint={`${resumen?.deudasPorPagar ?? 0} compras`}
          />
          <StatCard
            label="Cobrado aquí"
            value={soles(resumen?.cobrado ?? 0)}
            icon={<HandCoins size={18} />}
            tono="success"
            hint="Desde que se importaron"
          />
          <StatCard
            label="Pagado aquí"
            value={soles(resumen?.pagado ?? 0)}
            icon={<Wallet size={18} />}
            tono="neutral"
            hint="A proveedores"
          />
        </>
      }
      banner={
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Tabs
            active={tipo}
            onChange={(id) => setTipo(id as TipoDeudaAnterior)}
            items={[
              { id: 'COBRAR', label: 'Por cobrar', icon: <ArrowDownLeft size={15} /> },
              { id: 'PAGAR', label: 'Por pagar', icon: <ArrowUpRight size={15} /> },
            ]}
          />
          <div className="flex flex-wrap gap-1.5" role="group" aria-label="Estado">
            {FILTROS.map((f) => (
              <button
                key={f.id}
                type="button"
                onClick={() => setFiltro(f.id)}
                className={cn(
                  'flex cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-semibold transition-colors',
                  filtro === f.id
                    ? 'border-transparent bg-[rgb(var(--sys-rgb))] text-[var(--sys-on)]'
                    : 'border-line bg-white text-ink-muted hover:bg-surface-alt',
                )}
              >
                {f.etiqueta}
                <span
                  className={cn(
                    'rounded-full px-1.5 text-[11px] tabular-nums',
                    filtro === f.id ? 'bg-white/25' : 'bg-surface-alt text-ink-soft',
                  )}
                >
                  {conteo[f.id]}
                </span>
              </button>
            ))}
          </div>
        </div>
      }
      columns={columnas}
      rows={visibles}
      cardIcon={ReceiptText}
      searchPlaceholder={cobrar ? 'Buscar cliente o documento…' : 'Buscar proveedor o documento…'}
      empty={
        cargando
          ? 'Cargando…'
          : resumen && resumen.deudasPorCobrar + resumen.deudasPorPagar === 0
            ? 'Todavía no se subió el respaldo del sistema anterior.'
            : 'Nada pendiente aquí.'
      }
      rowActions={(d) => (
        <span className="flex gap-1">
          <button
            type="button"
            onClick={() => setViendo(d.id)}
            title="Ver detalle"
            aria-label="Ver detalle"
            className="cursor-pointer rounded-md p-1.5 text-ink-muted transition-colors hover:bg-surface-alt hover:text-ink"
          >
            <Eye size={16} />
          </button>
          {d.saldo > 0 && puede(SUB, 'cobrar') && (
            <button
              type="button"
              onClick={() => setCobrando(d)}
              title={d.tipo === 'COBRAR' ? 'Registrar cobro' : 'Registrar pago'}
              aria-label={d.tipo === 'COBRAR' ? 'Registrar cobro' : 'Registrar pago'}
              className="cursor-pointer rounded-md p-1.5 text-emerald-600 transition-colors hover:bg-emerald-50"
            >
              <HandCoins size={16} />
            </button>
          )}
        </span>
      )}
    >
      {viendo !== null && (
        <DetalleDeuda id={viendo} puede={puede} onClose={() => setViendo(null)} onCambio={() => void cargar()} />
      )}
      {cobrando && (
        <CobrarDeuda
          deuda={cobrando}
          onClose={() => setCobrando(null)}
          onListo={() => {
            setCobrando(null)
            void cargar()
          }}
        />
      )}
      {importando && (
        <ImportarRespaldo
          onClose={() => setImportando(false)}
          onListo={(mensaje) => {
            toast.exito(mensaje)
            setImportando(false)
            void cargar()
          }}
        />
      )}
    </ListPage>
  )
}

/** Total, pagado y saldo, en tres tarjetas. */
function Cifras({ total, pagado, saldo }: { total: number; pagado: number; saldo: number }) {
  return (
    <div className="grid grid-cols-3 gap-2">
      {[
        { t: 'Total', v: total, c: 'text-ink' },
        { t: 'Pagado', v: pagado, c: 'text-emerald-700' },
        { t: 'Saldo', v: saldo, c: saldo > 0 ? 'text-red-600' : 'text-emerald-700' },
      ].map((x) => (
        <div key={x.t} className="rounded-field border border-line px-3 py-2">
          <p className="text-xs text-ink-muted">{x.t}</p>
          <p className={cn('text-lg font-extrabold tabular-nums', x.c)}>{soles(x.v)}</p>
        </div>
      ))}
    </div>
  )
}

const subtitulo = (d: DeudaAnterior) =>
  `${d.tipo === 'COBRAR' ? 'Venta al crédito' : 'Compra'} del ${dia(d.fecha)}${d.vencimiento ? `, vencía el ${dia(d.vencimiento)}` : ''}`

// ------------------------------------------------------------- Ver detalle

/** Solo lectura: los productos y todos los pagos (los de allá y los de aquí). Desde aquí se anula un pago de aquí. */
function DetalleDeuda({
  id,
  puede,
  onClose,
  onCambio,
}: {
  id: number
  puede: ReturnType<typeof usePermisos>['puede']
  onClose: () => void
  onCambio: () => void
}) {
  const toast = useToast()
  const [ficha, setFicha] = useState<DeudaAnteriorFicha | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    deudaAnteriorApi
      .ficha(id)
      .then(setFicha)
      .catch((e) => setError(e instanceof ApiError ? e.message : 'No pudimos abrir la deuda.'))
  }, [id])

  const anular = async (pagoId: number) => {
    if (!window.confirm('¿Anular este pago? La plata vuelve a su cuenta y el saldo de la deuda sube.')) return
    try {
      setFicha(await deudaAnteriorApi.anularPago(pagoId))
      toast.exito('Pago anulado')
      onCambio()
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos anularlo.')
    }
  }

  return (
    <Modal
      open
      size="xl"
      title={ficha ? `${ficha.documento} · ${ficha.nombre}` : 'Deuda del sistema anterior'}
      description={ficha ? subtitulo(ficha) : undefined}
      onClose={onClose}
      footer={
        <Button variant="secondary" onClick={onClose}>
          Cerrar
        </Button>
      }
    >
      {error && <Alert>{error}</Alert>}
      {!ficha ? (
        !error && <div className="h-40 animate-pulse rounded-panel bg-surface-alt" />
      ) : (
        <div className="space-y-5">
          <Cifras total={ficha.total} pagado={ficha.pagado} saldo={ficha.saldo} />

          <section>
            <h4 className="mb-2 text-sm font-bold text-ink">Productos</h4>
            <div className="overflow-x-auto rounded-field border border-line">
              <table className="w-full text-sm">
                <thead className="bg-surface-alt text-xs text-ink-muted">
                  <tr>
                    <th className="px-3 py-2 text-left font-semibold">Producto</th>
                    <th className="px-3 py-2 text-right font-semibold">Cantidad</th>
                    <th className="px-3 py-2 text-right font-semibold">Precio</th>
                    <th className="px-3 py-2 text-right font-semibold">Subtotal</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {ficha.detalle.length === 0 && (
                    <tr>
                      <td colSpan={4} className="px-3 py-3 text-center text-ink-soft">
                        Sin detalle en el sistema anterior.
                      </td>
                    </tr>
                  )}
                  {ficha.detalle.map((d, i) => (
                    <tr key={i}>
                      <td className="px-3 py-2">{d.producto}</td>
                      <td className="px-3 py-2 text-right tabular-nums">
                        {cantidad(d.cantidad)} {d.unidad ?? ''}
                      </td>
                      <td className="px-3 py-2 text-right tabular-nums">{soles(d.precio)}</td>
                      <td className="px-3 py-2 text-right font-semibold tabular-nums">{soles(d.subtotal)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>

          <section>
            <h4 className="mb-2 text-sm font-bold text-ink">Pagos</h4>
            {ficha.pagos.length === 0 ? (
              <p className="rounded-field border border-dashed border-line px-3 py-3 text-sm text-ink-soft">
                Todavía no tiene pagos.
              </p>
            ) : (
              <ul className="divide-y divide-line rounded-field border border-line">
                {ficha.pagos.map((p) => (
                  <li key={p.id} className={cn('flex items-center gap-3 px-3 py-2.5', p.anulado && 'opacity-50')}>
                    <span className="min-w-0 flex-1">
                      <span className={cn('block text-sm font-semibold text-ink', p.anulado && 'line-through')}>
                        {soles(p.monto)} · {p.metodo}
                      </span>
                      <span className="block text-xs text-ink-muted">
                        {fechaHora(p.fecha)}
                        {p.usuario ? ` · ${p.usuario}` : ''}
                        {p.nota ? ` · ${p.nota}` : ''}
                      </span>
                    </span>
                    {p.delSistemaAnterior ? (
                      <Badge tone="neutral">Sistema anterior</Badge>
                    ) : p.anulado ? (
                      <Badge tone="danger">Anulado</Badge>
                    ) : (
                      <Badge tone="success">Registrado aquí</Badge>
                    )}
                    {!p.delSistemaAnterior && !p.anulado && puede(SUB, 'anular') && (
                      <button
                        type="button"
                        onClick={() => void anular(p.id)}
                        title="Anular este pago"
                        aria-label="Anular este pago"
                        className="cursor-pointer rounded-md p-1.5 text-ink-soft transition-colors hover:bg-red-50 hover:text-red-600"
                      >
                        <Ban size={15} />
                      </button>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
      )}
    </Modal>
  )
}

// ------------------------------------------------------- Registrar cobro

/** Cobrar (o pagar) lo que falta, con los métodos de este sistema: mueve la caja o la cuenta del método. */
function CobrarDeuda({ deuda, onClose, onListo }: { deuda: DeudaAnterior; onClose: () => void; onListo: () => void }) {
  const toast = useToast()
  const [metodos, setMetodos] = useState<MetodoPagoOpcion[]>([])
  const [metodoId, setMetodoId] = useState('')
  const [monto, setMonto] = useState(deuda.saldo.toFixed(2))
  const [desdeBoveda, setDesdeBoveda] = useState(false)
  const [nota, setNota] = useState('')
  const [guardando, setGuardando] = useState(false)

  useEffect(() => {
    metodoPagoApi
      .opciones()
      .then(setMetodos)
      .catch(() => setMetodos([]))
  }, [])

  const cobrar = deuda.tipo === 'COBRAR'
  const metodo = metodos.find((m) => String(m.id) === metodoId)
  const montoNum = Number(monto)
  const montoValido = montoNum > 0 && montoNum <= deuda.saldo + 0.001

  const registrar = async () => {
    if (!metodo || !montoValido) return
    setGuardando(true)
    try {
      await deudaAnteriorApi.registrarPago(deuda.id, {
        metodoPagoId: metodo.id,
        monto: Math.round(montoNum * 100) / 100,
        desdeBoveda: !cobrar && metodo.tipo === 'EFECTIVO' && desdeBoveda,
        nota: nota.trim() || undefined,
      })
      toast.exito(`${cobrar ? 'Cobro' : 'Pago'} de ${soles(montoNum)} registrado`)
      onListo()
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos registrarlo.')
    } finally {
      setGuardando(false)
    }
  }

  return (
    <Modal
      open
      size="md"
      title={`${cobrar ? 'Registrar cobro' : 'Registrar pago'} · ${deuda.documento}`}
      description={deuda.nombre}
      onClose={onClose}
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancelar
          </Button>
          <Button onClick={() => void registrar()} disabled={!metodo || !montoValido} loading={guardando}>
            <CheckCircle2 size={15} />
            {cobrar ? 'Registrar cobro' : 'Registrar pago'}
          </Button>
        </div>
      }
    >
      <div className="space-y-4">
        <Cifras total={deuda.total} pagado={deuda.pagado} saldo={deuda.saldo} />
        <p className="text-xs text-ink-muted">
          Con los métodos de este sistema.{' '}
          {cobrar
            ? 'El efectivo entra a tu caja; los demás, a la cuenta del método.'
            : 'El efectivo sale de tu caja (o de la bóveda); los demás, de la cuenta del método.'}
        </p>
        <Select label="Método de pago" value={metodoId} onChange={(e) => setMetodoId(e.target.value)}>
          <option value="">Elige el método…</option>
          {metodos.map((m) => (
            <option key={m.id} value={m.id}>
              {etiquetaMetodo(m)}
            </option>
          ))}
        </Select>
        <Input
          label="Monto"
          type="number"
          min="0"
          step="0.01"
          value={monto}
          onChange={(e) => setMonto(e.target.value)}
          error={monto && !montoValido ? `Hasta ${soles(deuda.saldo)}` : undefined}
        />
        {!cobrar && metodo?.tipo === 'EFECTIVO' && (
          <label className="flex cursor-pointer items-center gap-2 text-sm text-ink-muted">
            <input type="checkbox" checked={desdeBoveda} onChange={(e) => setDesdeBoveda(e.target.checked)} />
            Sale de la bóveda de la empresa (no de mi caja)
          </label>
        )}
        <Input label="Nota" optional value={nota} onChange={(e) => setNota(e.target.value)} maxLength={250} />
      </div>
    </Modal>
  )
}

// ---------------------------------------------------------------- Importar

function ImportarRespaldo({ onClose, onListo }: { onClose: () => void; onListo: (mensaje: string) => void }) {
  const [leyendo, setLeyendo] = useState(false)
  const [error, setError] = useState('')
  const [deudas, setDeudas] = useState<DeudaImportada[] | null>(null)
  const [fuera, setFuera] = useState<Set<string>>(new Set())
  const [ver, setVer] = useState<TipoDeudaAnterior>('COBRAR')
  const [buscar, setBuscar] = useState('')
  const [progreso, setProgreso] = useState<number | null>(null)

  const clave = (d: DeudaImportada) => `${d.tipo}:${d.origenId}`

  const leer = async (archivo: File) => {
    setLeyendo(true)
    setError('')
    setDeudas(null)
    try {
      const texto = await archivo.text()
      // Un respiro para que se pinte el "Leyendo…" antes del trabajo pesado.
      await new Promise((r) => setTimeout(r, 30))
      const leido = leerRespaldoAnterior(texto)
      setDeudas(leido.deudas)
      setFuera(new Set())
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No pudimos leer el archivo.')
    } finally {
      setLeyendo(false)
    }
  }

  const elegidas = useMemo(() => (deudas ?? []).filter((d) => !fuera.has(clave(d))), [deudas, fuera])
  const totales = useMemo(() => {
    const t = (tipo: TipoDeudaAnterior) => {
      const lista = elegidas.filter((d) => d.tipo === tipo)
      const saldo = lista.reduce((s, d) => s + d.total - d.pagos.reduce((x, p) => x + p.monto, 0), 0)
      return { n: lista.length, saldo }
    }
    return { cobrar: t('COBRAR'), pagar: t('PAGAR') }
  }, [elegidas])

  const visibles = useMemo(() => {
    const q = buscar.trim().toLowerCase()
    return (deudas ?? [])
      .filter((d) => d.tipo === ver)
      .filter((d) => !q || d.nombre.toLowerCase().includes(q) || d.documento.toLowerCase().includes(q))
  }, [deudas, ver, buscar])

  const importar = async () => {
    setError('')
    setProgreso(0)
    let creadas = 0
    let yaEstaban = 0
    try {
      for (let i = 0; i < elegidas.length; i += LOTE) {
        const r = await deudaAnteriorApi.importar(elegidas.slice(i, i + LOTE))
        creadas += r.creadas
        yaEstaban += r.yaEstaban
        setProgreso(Math.min(elegidas.length, i + LOTE))
      }
      onListo(
        yaEstaban > 0
          ? `${creadas} deudas importadas; ${yaEstaban} ya estaban y no se duplicaron.`
          : `${creadas} deudas importadas.`,
      )
    } catch (e) {
      setError(
        e instanceof ApiError ? e.message : 'No pudimos importar. Lo ya subido no se duplica: vuelve a intentarlo.',
      )
      setProgreso(null)
    }
  }

  const alternar = (d: DeudaImportada) =>
    setFuera((prev) => {
      const s = new Set(prev)
      if (s.has(clave(d))) s.delete(clave(d))
      else s.add(clave(d))
      return s
    })

  return (
    <Modal
      open
      size="2xl"
      title="Subir el respaldo del sistema anterior"
      description="Elige el archivo .sql. Se lee en este equipo: solo se suben las deudas con saldo, con su detalle y sus pagos."
      onClose={progreso === null ? onClose : () => {}}
      footer={
        deudas && (
          <div className="flex w-full flex-wrap items-center justify-between gap-2">
            <span className="text-sm text-ink-muted">
              {progreso !== null
                ? `Subiendo ${progreso} de ${elegidas.length}…`
                : `${elegidas.length} de ${deudas.length} marcadas`}
            </span>
            <div className="flex gap-2">
              <Button variant="secondary" onClick={onClose} disabled={progreso !== null}>
                Cancelar
              </Button>
              <Button onClick={() => void importar()} disabled={elegidas.length === 0} loading={progreso !== null}>
                <FileUp size={15} />
                Importar {elegidas.length}
              </Button>
            </div>
          </div>
        )
      }
    >
      <div className="space-y-4">
        {error && <Alert>{error}</Alert>}

        <label
          className={cn(
            'flex cursor-pointer flex-col items-center justify-center gap-1 rounded-panel border-2 border-dashed border-line px-4 py-6 text-center transition-colors hover:bg-surface-alt',
            leyendo && 'pointer-events-none opacity-60',
          )}
        >
          <FileUp size={22} className="text-ink-soft" />
          <span className="text-sm font-semibold text-ink">
            {leyendo ? 'Leyendo el respaldo… (puede tardar unos segundos)' : 'Elegir archivo .sql'}
          </span>
          <input
            type="file"
            accept=".sql,text/plain"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0]
              if (f) void leer(f)
              e.target.value = ''
            }}
          />
        </label>

        {deudas && (
          <>
            <div className="grid gap-2 sm:grid-cols-2">
              <div className="rounded-field border border-line px-3 py-2">
                <p className="text-xs text-ink-muted">Por cobrar</p>
                <p className="text-lg font-extrabold text-ink tabular-nums">{soles(totales.cobrar.saldo)}</p>
                <p className="text-xs text-ink-soft">{totales.cobrar.n} ventas al crédito con saldo</p>
              </div>
              <div className="rounded-field border border-line px-3 py-2">
                <p className="text-xs text-ink-muted">Por pagar</p>
                <p className="text-lg font-extrabold text-ink tabular-nums">{soles(totales.pagar.saldo)}</p>
                <p className="text-xs text-ink-soft">{totales.pagar.n} compras con saldo</p>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2">
              <Tabs
                active={ver}
                onChange={(id) => setVer(id as TipoDeudaAnterior)}
                items={[
                  { id: 'COBRAR', label: 'Por cobrar' },
                  { id: 'PAGAR', label: 'Por pagar' },
                ]}
              />
              <div className="w-64 max-w-full">
                <Input
                  placeholder="Buscar nombre o documento"
                  type="search"
                  value={buscar}
                  onChange={(e) => setBuscar(e.target.value)}
                />
              </div>
            </div>
            <p className="text-xs text-ink-soft">
              Desmarca lo que no quieras traer (por ejemplo, una compra de prueba). Lo que ya se importó antes no se
              duplica.
            </p>

            <div className="max-h-[45vh] overflow-auto rounded-field border border-line">
              <table className="w-full text-sm">
                <thead className="sticky top-0 bg-surface-alt text-xs text-ink-muted">
                  <tr>
                    <th className="w-8 px-3 py-2" />
                    <th className="px-3 py-2 text-left font-semibold">Documento</th>
                    <th className="px-3 py-2 text-left font-semibold">{ver === 'COBRAR' ? 'Cliente' : 'Proveedor'}</th>
                    <th className="px-3 py-2 text-left font-semibold">Fecha</th>
                    <th className="px-3 py-2 text-right font-semibold">Total</th>
                    <th className="px-3 py-2 text-right font-semibold">Pagado</th>
                    <th className="px-3 py-2 text-right font-semibold">Saldo</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {visibles.slice(0, 400).map((d) => {
                    const pagado = d.pagos.reduce((s, p) => s + p.monto, 0)
                    const marcada = !fuera.has(clave(d))
                    return (
                      <tr key={clave(d)} className={cn(!marcada && 'opacity-45')}>
                        <td className="px-3 py-1.5">
                          <input type="checkbox" checked={marcada} onChange={() => alternar(d)} />
                        </td>
                        <td className="px-3 py-1.5 whitespace-nowrap">{d.documento}</td>
                        <td className="max-w-[18rem] truncate px-3 py-1.5" title={d.nombre}>
                          {d.nombre}
                        </td>
                        <td className="px-3 py-1.5 whitespace-nowrap">{dia(d.fecha)}</td>
                        <td className="px-3 py-1.5 text-right tabular-nums">{soles(d.total)}</td>
                        <td className="px-3 py-1.5 text-right tabular-nums">{soles(pagado)}</td>
                        <td className="px-3 py-1.5 text-right font-semibold tabular-nums">{soles(d.total - pagado)}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
              {visibles.length > 400 && (
                <p className="px-3 py-2 text-center text-xs text-ink-soft">
                  Se muestran 400 de {visibles.length}: usa el buscador para encontrar una en particular.
                </p>
              )}
            </div>
          </>
        )}
      </div>
    </Modal>
  )
}
