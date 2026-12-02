import { useCallback, useEffect, useState } from 'react'
import { fechaCorta, fechaHora } from '../../lib/fechas'
import { RefreshCw, ScrollText, Trash2 } from 'lucide-react'
import { FaEye } from 'react-icons/fa6'
import {
  Alert,
  Badge,
  Button,
  Input,
  ListPage,
  Modal,
  RowAction,
  StatCard,
  useToast,
} from '../../components/ui'
import type { ConsultaTabla, DataTableColumn } from '../../components/ui'
import { ApiError } from '../../lib/apiClient'
import { usePermisos } from '../../lib/permisos'
import { useRealtime } from '../../lib/realtime'
import { auditoriaApi } from './auditoriaApi'
import type { AccionAuditoria, AuditoriaFila, AuditoriaResponse, ResumenAuditoria } from './auditoriaApi'

function accionBadge(accion: AccionAuditoria) {
  const tono = accion === 'CREADO' ? 'success' : accion === 'ELIMINADO' ? 'danger' : 'warning'
  const texto = accion === 'CREADO' ? 'Creado' : accion === 'ELIMINADO' ? 'Eliminado' : 'Actualizado'
  return <Badge tone={tono}>{texto}</Badge>
}

/** Un valor de la bitácora, legible: fechas cortas, vacíos como "—". */
function formatearValor(valor: unknown): string {
  if (valor === null || valor === undefined || valor === '') return '—'
  if (typeof valor === 'boolean') return valor ? 'Sí' : 'No'
  if (typeof valor === 'string' && /^\d{4}-\d{2}-\d{2}T/.test(valor)) {
    return fechaHora(valor)
  }
  if (typeof valor === 'object') return JSON.stringify(valor)
  return String(valor)
}

const ACCIONES: Record<string, string> = {
  CREADO: 'Creado',
  ACTUALIZADO: 'Actualizado',
  ELIMINADO: 'Eliminado',
}

/** La palabra que hay que escribir para depurar TODA la bitácora, sin filtros. */
const PALABRA_CONFIRMACION = 'ELIMINAR'

/**
 * Auditoría: qué cambió en el sistema, quién y cuándo.
 *
 * Los registros los deja el backend al guardar cualquier entidad — nada se
 * anota desde aquí. Lo único que se hace es depurarla: la bitácora crece con
 * cada cambio del sistema, así que se puede borrar en bloque lo que los
 * filtros de la tabla dejan a la vista.
 */
export function AuditoriaPage() {
  const { puede } = usePermisos()
  const toast = useToast()

  const [depurando, setDepurando] = useState(false)
  const [confirmacion, setConfirmacion] = useState('')
  const [eliminando, setEliminando] = useState(false)
  // Al depurar se remonta la tabla: vuelve a la primera página, que es donde
  // hay algo que ver — si estaba en la 7 y ya no quedan 7 páginas, mostraría
  // una tabla vacía sin explicación.
  const [version, setVersion] = useState(0)

  const [registros, setRegistros] = useState<AuditoriaFila[]>([])
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState('')

  const [detalleAbierto, setDetalleAbierto] = useState<AuditoriaResponse | null>(null)

  /*
   * La bitácora crece con CADA cambio del sistema, así que no se trae entera:
   * la tabla dice qué página necesita y solo esa se pide. Búsqueda, filtros y
   * orden se resuelven en la base.
   *
   * Los contadores de arriba salen de `resumen` y no de las filas cargadas:
   * contar sobre la página visible diría "20 registros".
   */
  const [consulta, setConsulta] = useState<ConsultaTabla | null>(null)
  const [total, setTotal] = useState(0)
  const [resumen, setResumen] = useState<ResumenAuditoria | null>(null)

  // Las tarjetas de arriba llevan a lo que cuentan: "Ver los 40" pone ese filtro en Acción.
  const [filtroPedido, setFiltroPedido] = useState<{ column: string; value: string; vez: number }>()
  const verAccion = (value: string) => setFiltroPedido((f) => ({ column: 'accion', value, vez: (f?.vez ?? 0) + 1 }))
  const totalRegistros = resumen?.total ?? 0
  const parte = (n: number | undefined) => (totalRegistros > 0 ? (n ?? 0) / totalRegistros : 0)
  const verLos = (n: number | undefined) => ((n ?? 0) > 0 ? `Ver los ${n}` : 'Ver')

  const cargarPagina = useCallback(async (q: ConsultaTabla) => {
    setCargando(true)
    try {
      const pagina = await auditoriaApi.listar(q)
      setRegistros(pagina.items)
      setTotal(pagina.total)
      setError('')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'No pudimos cargar la auditoría.')
    } finally {
      setCargando(false)
    }
  }, [])

  const cargarResumen = useCallback(async () => {
    try {
      setResumen(await auditoriaApi.resumen())
    } catch {
      // Los contadores son secundarios: si fallan, la tabla igual sirve.
    }
  }, [])

  const cargar = useCallback(async () => {
    await Promise.all([consulta ? cargarPagina(consulta) : Promise.resolve(), cargarResumen()])
  }, [consulta, cargarPagina, cargarResumen])

  useEffect(() => {
    void cargarResumen()
  }, [cargarResumen])

  /*
   * Cualquier cambio en el sistema deja un registro, así que se escucha todo ('*'). Se recarga en silencio (sin el
   * "cargando" de la tabla): con varias personas trabajando, la tabla parpadearía a cada rato.
   */
  const recargarEnSilencio = useCallback(async () => {
    try {
      if (consulta) {
        const pagina = await auditoriaApi.listar(consulta)
        setRegistros(pagina.items)
        setTotal(pagina.total)
      }
      setResumen(await auditoriaApi.resumen())
    } catch {
      // En silencio también si falla: lo que está en pantalla sigue valiendo.
    }
  }, [consulta])
  useRealtime('*', recargarEnSilencio)

  // La fila no trae los valores: el registro completo se pide al abrirlo.
  const verCambios = async (id: number) => {
    try {
      setDetalleAbierto(await auditoriaApi.getById(id))
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos abrir el registro.')
    }
  }

  const columns: DataTableColumn<AuditoriaFila>[] = [
    {
      key: 'fecha',
      label: 'Fecha',
      filterType: 'date',
      render: (row) => fechaHora(row.fecha),
    },
    {
      key: 'usuario',
      label: 'Usuario',
      filterType: 'select',
      filterOptions: (resumen?.usuarios ?? []).map((u) => ({ value: u, label: u })),
    },
    {
      key: 'entidad',
      label: 'Entidad',
      filterType: 'select',
      filterOptions: (resumen?.entidades ?? []).map((e) => ({ value: e, label: e })),
    },
    // El id del registro se busca con el buscador de arriba, no en el panel.
    { key: 'entidadId', label: 'Registro', filterable: false, render: (row) => <Badge>#{row.entidadId}</Badge> },
    {
      key: 'accion',
      label: 'Acción',
      filterType: 'select',
      filterOptions: [
        { value: 'CREADO', label: 'Creado' },
        { value: 'ACTUALIZADO', label: 'Actualizado' },
        { value: 'ELIMINADO', label: 'Eliminado' },
      ],
      render: (row) => accionBadge(row.accion),
    },
    {
      key: 'cambios',
      label: 'Campos',
      align: 'right',
      // Lo cuenta la base; ordenar o filtrar por esto no se ofrece.
      sortable: false,
      filterable: false,
      value: (row) => row.campos,
      render: (row) => String(row.campos),
    },
  ]

  /** Lo que la persona tiene puesto en el buscador y el panel de filtros, en palabras. */
  const filtrosPuestos = consulta
    ? [
        ...(consulta.buscar ? [`Búsqueda: "${consulta.buscar}"`] : []),
        ...consulta.filtros
          .filter((f) => f.valor)
          .map((f) => {
            const columna = columns.find((c) => c.key === f.columna)?.label ?? f.columna
            if (f.columna === 'fecha') {
              return f.valorHasta
                ? `${columna}: ${fechaCorta(f.valor)} → ${fechaCorta(f.valorHasta)}`
                : `${columna}: ${fechaCorta(f.valor)}`
            }
            return `${columna}: ${f.columna === 'accion' ? (ACCIONES[f.valor] ?? f.valor) : f.valor}`
          }),
      ]
    : []
  const sinFiltros = filtrosPuestos.length === 0
  const confirmado = !sinFiltros || confirmacion.trim().toUpperCase() === PALABRA_CONFIRMACION

  const cerrarDepuracion = () => {
    setDepurando(false)
    setConfirmacion('')
  }

  const depurar = async () => {
    if (!consulta) return
    setEliminando(true)
    try {
      const { eliminados } = await auditoriaApi.eliminar(consulta)
      cerrarDepuracion()
      setVersion((v) => v + 1)
      await cargarResumen()
      toast.exito(
        eliminados === 1 ? 'Se eliminó 1 registro' : `Se eliminaron ${eliminados.toLocaleString('es-PE')} registros`,
      )
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos depurar la auditoría.')
    } finally {
      setEliminando(false)
    }
  }

  const campos = detalleAbierto
    ? Array.from(
        new Set([
          ...Object.keys(detalleAbierto.valoresAnteriores ?? {}),
          ...Object.keys(detalleAbierto.valoresNuevos ?? {}),
        ]),
      )
    : []

  return (
    <ListPage
      key={version}
      icon={<ScrollText size={20} />}
      title="Auditoría"
      description="Qué cambió en el sistema, quién lo hizo y cuándo."
      actions={
        <>
          <Button
            variant="secondary"
            size="sm"
            disabled={total === 0 || !consulta}
            onClick={() => setDepurando(true)}
            sinPermiso={!puede('config.auditoria', 'eliminar')}>
            <Trash2 size={15} />
            Depurar
          </Button>
          <Button variant="secondary" size="sm" onClick={() => void cargar()} loading={cargando}>
            <RefreshCw size={15} />
            Actualizar
          </Button>
        </>
      }
      alert={error ? <Alert>{error}</Alert> : undefined}
      filtroPedido={filtroPedido}
      stats={
        <>
          <StatCard
            label="Registros"
            value={String(resumen?.total ?? 0)}
            icon={<ScrollText size={18} />}
            progreso={totalRegistros > 0 ? 1 : 0}
            accion={{ label: 'Ver todos', onClick: () => verAccion('') }}
          />
          <StatCard
            label="Creados"
            value={String(resumen?.creados ?? 0)}
            icon={<ScrollText size={18} />}
            tono="success"
            progreso={parte(resumen?.creados)}
            accion={{ label: verLos(resumen?.creados), onClick: () => verAccion('CREADO') }}
          />
          <StatCard
            label="Actualizados"
            value={String(resumen?.actualizados ?? 0)}
            icon={<ScrollText size={18} />}
            tono="warning"
            progreso={parte(resumen?.actualizados)}
            accion={{ label: verLos(resumen?.actualizados), onClick: () => verAccion('ACTUALIZADO') }}
          />
          <StatCard
            label="Eliminados"
            value={String(resumen?.eliminados ?? 0)}
            icon={<ScrollText size={18} />}
            tono="neutral"
            progreso={parte(resumen?.eliminados)}
            accion={{ label: verLos(resumen?.eliminados), onClick: () => verAccion('ELIMINADO') }}
          />
        </>
      }
      columns={columns}
      rows={registros}
      servidor={{
        total,
        cargando,
        onConsulta: (q) => {
          setConsulta(q)
          void cargarPagina(q)
        },
      }}
      cardIcon={ScrollText}
      searchPlaceholder="Buscar por usuario, entidad, registro..."
      empty={cargando ? 'Cargando auditoría...' : 'No hay cambios registrados con esos filtros.'}
      rowActions={(row) => (
        <RowAction label={`Ver cambios de ${row.entidad} #${row.entidadId}`} tone="view" onClick={() => void verCambios(row.id)}>
          <FaEye size={15} />
        </RowAction>
      )}
    >
      <Modal
        open={depurando}
        title="Depurar auditoría"
        size="sm"
        onClose={cerrarDepuracion}
        footer={
          <>
            <Button variant="secondary" size="sm" onClick={cerrarDepuracion}>
              Cancelar
            </Button>
            <Button
              size="sm"
              loading={eliminando}
              disabled={!confirmado || total === 0}
              onClick={() => void depurar()}
              className="bg-red-600 hover:not-disabled:bg-red-700"
            >
              <Trash2 size={15} />
              Eliminar {total.toLocaleString('es-PE')} {total === 1 ? 'registro' : 'registros'}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <p className="text-sm text-ink-muted">
            Se eliminarán{' '}
            <strong className="text-ink">
              {total.toLocaleString('es-PE')} {total === 1 ? 'registro' : 'registros'}
            </strong>{' '}
            de la bitácora: los que ves ahora en la tabla, de todas sus páginas. No se puede deshacer.
          </p>

          <div>
            <p className="mb-1.5 text-[10.5px] font-semibold tracking-wide text-ink-muted uppercase">
              Filtros aplicados
            </p>
            {sinFiltros ? (
              <Alert tone="warning">No hay ningún filtro: se borrará toda la bitácora.</Alert>
            ) : (
              <div className="flex flex-wrap gap-1.5">
                {filtrosPuestos.map((texto) => (
                  <Badge key={texto}>{texto}</Badge>
                ))}
              </div>
            )}
          </div>

          {sinFiltros ? (
            <Input
              label={`Escribe ${PALABRA_CONFIRMACION} para confirmar`}
              value={confirmacion}
              onChange={(e) => setConfirmacion(e.target.value)}
              autoComplete="off"
            />
          ) : (
            <p className="text-xs text-ink-soft">
              Para depurar otra parte, cierra esta ventana y cambia los filtros del ícono de la tabla.
            </p>
          )}

          <p className="text-xs text-ink-soft">
            Queda un registro con quién depuró, cuántos y con qué filtros.
          </p>
        </div>
      </Modal>

      <Modal
        open={detalleAbierto !== null}
        title={detalleAbierto ? `${detalleAbierto.entidad} #${detalleAbierto.entidadId}` : ''}
        description={
          detalleAbierto
            ? `${fechaHora(detalleAbierto.fecha)} · ${detalleAbierto.usuario}`
            : undefined
        }
        onClose={() => setDetalleAbierto(null)}
        size="lg"
      >
        {detalleAbierto && (
          <div className="flex flex-col gap-3">
            <div>{accionBadge(detalleAbierto.accion)}</div>

            <div className="overflow-x-auto rounded-field border border-line">
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="border-b border-line bg-surface-alt text-left text-[10.5px] font-semibold tracking-wide text-ink-muted uppercase">
                    <th className="px-3 py-1.5">Campo</th>
                    {detalleAbierto.accion !== 'CREADO' && <th className="px-3 py-1.5">Antes</th>}
                    {detalleAbierto.accion !== 'ELIMINADO' && <th className="px-3 py-1.5">Después</th>}
                  </tr>
                </thead>
                <tbody>
                  {campos.map((campo) => (
                    <tr key={campo} className="border-b border-line last:border-0">
                      <td className="px-3 py-2 font-semibold text-ink">{campo}</td>
                      {detalleAbierto.accion !== 'CREADO' && (
                        <td className="px-3 py-2 text-ink-soft">
                          {formatearValor(detalleAbierto.valoresAnteriores?.[campo])}
                        </td>
                      )}
                      {detalleAbierto.accion !== 'ELIMINADO' && (
                        <td className="px-3 py-2 text-ink">{formatearValor(detalleAbierto.valoresNuevos?.[campo])}</td>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </Modal>
    </ListPage>
  )
}
