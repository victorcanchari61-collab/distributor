import { useEffect, useMemo, useState } from 'react'
import { Clock, Plus, Trash2 } from 'lucide-react'
import { BuscadorCampo, Button, Input, useToast } from '../../components/ui'
import type { OpcionBuscador } from '../../components/ui'
import { resolveNav } from '../../components/layout'
import { ApiError } from '../../lib/apiClient'
import { useRealtime } from '../../lib/realtime'
import { ETIQUETA_ACCION, permisoApi } from './permisoApi'
import type { HorarioPermiso } from './permisoApi'
import type { RolResponse } from './rolApi'

const nombrePantalla = (submodulo: string) => resolveNav(submodulo).item?.label ?? submodulo
const nombreAccion = (accion: string) => ETIQUETA_ACCION[accion] ?? accion
const claveDe = (h: { submodulo: string; accion: string }) => `${h.submodulo}:${h.accion}`

/** "20:00" → "8:00 p. m." */
function horaBonita(hhmm: string) {
  const [h, m] = hhmm.split(':').map(Number)
  const d = new Date()
  d.setHours(h, m, 0, 0)
  return d.toLocaleTimeString('es-PE', { hour: 'numeric', minute: '2-digit', hour12: true })
}

/** Cómo se lee un horario: "Solo hasta las 8:00 p. m.", "De 8:00 a. m. a 6:00 p. m.". */
function leerHorario(h: HorarioPermiso) {
  if (h.desde && h.hasta) return `De ${horaBonita(h.desde)} a ${horaBonita(h.hasta)}`
  if (h.hasta) return `Ya no se puede desde las ${horaBonita(h.hasta)} (se habilita al día siguiente)`
  if (h.desde) return `Solo desde las ${horaBonita(h.desde)}`
  return 'A cualquier hora'
}

/** Si ahora (hora de este equipo) el permiso está dentro de su horario. Mismo cálculo que el backend. */
function dentroAhora(h: HorarioPermiso) {
  const ahora = new Date()
  const min = ahora.getHours() * 60 + ahora.getMinutes()
  const aMin = (t: string | null) => (t ? Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5)) : null)
  const d = aMin(h.desde)
  const hh = aMin(h.hasta)
  if (d === null && hh === null) return true
  if (d === null) return min < hh!
  if (hh === null) return min >= d
  return d <= hh ? min >= d && min < hh : min >= d || min < hh
}

/**
 * Horarios del rol: "los vendedores editan pedidos solo hasta las 8 p. m.". Se elige un permiso que el rol ya tiene y
 * desde/hasta qué hora vale cada día (hora de Perú). Fuera de ese horario el rol no lo da: el botón se apaga y, si
 * alguien lo intenta, se le dice que está fuera de horario y puede pedir un permiso suelto.
 */
export function HorariosRol({ rol, puedeEditar }: { rol: RolResponse; puedeEditar: boolean }) {
  const toast = useToast()
  const [horarios, setHorarios] = useState<HorarioPermiso[]>([])
  const [cargando, setCargando] = useState(true)
  const [guardando, setGuardando] = useState(false)
  const [elegido, setElegido] = useState('')
  const [hasta, setHasta] = useState('17:00')

  const cargar = () =>
    permisoApi
      .horariosDeRol(rol.id)
      .then(setHorarios)
      .catch(() => setHorarios([]))
      .finally(() => setCargando(false))

  useEffect(() => {
    setCargando(true)
    setElegido('')
    void cargar()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rol.id])

  useRealtime(['permisos', 'roles'], () => void cargar())

  // Lo que el rol ya tiene guardado y todavía no tiene horario: lo único a lo que se le puede poner uno.
  const opciones = useMemo(() => {
    const conHorario = new Set(horarios.map(claveDe))
    return rol.permisos
      .filter((p) => !conHorario.has(claveDe(p)))
      .map((p): OpcionBuscador<string> => ({
        item: claveDe(p),
        label: `${nombrePantalla(p.submodulo)} · ${nombreAccion(p.accion)}`,
        // El módulo debajo: hay pantallas con el mismo nombre en módulos distintos ("Resumen").
        detalle: resolveNav(p.submodulo).group?.label,
      }))
      .sort((a, b) => a.label.localeCompare(b.label))
  }, [rol.permisos, horarios])

  const guardar = async (lista: HorarioPermiso[], mensaje: string) => {
    setGuardando(true)
    try {
      await permisoApi.guardarHorariosRol(rol.id, lista)
      setHorarios(lista)
      toast.exito(mensaje)
      return true
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos guardar el horario.')
      return false
    } finally {
      setGuardando(false)
    }
  }

  const agregar = async () => {
    if (!elegido || !hasta) return
    const corte = elegido.lastIndexOf(':')
    const nuevo: HorarioPermiso = {
      submodulo: elegido.slice(0, corte),
      accion: elegido.slice(corte + 1),
      desde: null,
      hasta: hasta || null,
    }
    const ok = await guardar(
      [...horarios, nuevo],
      `${nombrePantalla(nuevo.submodulo)} · ${nombreAccion(nuevo.accion)}: ${leerHorario(nuevo).toLowerCase()}`,
    )
    if (ok) setElegido('')
  }

  const quitar = (h: HorarioPermiso) =>
    void guardar(
      horarios.filter((x) => claveDe(x) !== claveDe(h)),
      `${nombrePantalla(h.submodulo)} · ${nombreAccion(h.accion)}: a cualquier hora`,
    )

  if (rol.protegido) return null

  return (
    <div>
      <p className="mb-3 flex items-start gap-2 text-xs text-ink-muted">
        <Clock size={14} className="mt-px shrink-0" />
        Todos los días, en hora de Perú. Al día siguiente se puede de nuevo. Quien lo necesite más tarde puede pedir un
        permiso suelto en la pestaña Por persona.
      </p>

      {cargando ? (
        <div className="h-12 animate-pulse rounded-field bg-surface-alt" />
      ) : horarios.length === 0 ? (
        <p className="rounded-field border border-dashed border-line px-3 py-3 text-sm text-ink-soft">
          Sin horarios: todo lo que tiene {rol.nombre} vale a cualquier hora.
        </p>
      ) : (
        <ul className="divide-y divide-line rounded-field border border-line">
          {horarios.map((h) => {
            const activo = dentroAhora(h)
            return (
              <li key={claveDe(h)} className="flex items-center gap-3 px-3 py-2.5">
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-semibold text-ink">
                    {nombrePantalla(h.submodulo)} · {nombreAccion(h.accion)}
                  </span>
                  <span className="block text-xs text-ink-muted">{leerHorario(h)}</span>
                </span>
                <span
                  className={
                    activo
                      ? 'rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-semibold text-emerald-700'
                      : 'rounded-full bg-red-50 px-2 py-0.5 text-[11px] font-semibold text-red-700'
                  }
                >
                  {activo ? 'Vale ahora' : 'Fuera de horario ahora'}
                </span>
                {puedeEditar && (
                  <button
                    type="button"
                    onClick={() => quitar(h)}
                    disabled={guardando}
                    aria-label="Quitar horario"
                    title="Quitar horario (vale a cualquier hora)"
                    className="cursor-pointer rounded-md p-1.5 text-ink-soft transition-colors hover:bg-red-50 hover:text-red-600 disabled:opacity-50"
                  >
                    <Trash2 size={15} />
                  </button>
                )}
              </li>
            )
          })}
        </ul>
      )}

      {puedeEditar && (
        <div className="mt-3 grid items-end gap-2 sm:grid-cols-[minmax(0,1fr)_13rem_auto]">
          <BuscadorCampo
            label="Permiso"
            value={elegido || null}
            onChange={(v) => setElegido(v ?? '')}
            opciones={opciones}
            placeholder={opciones.length ? 'Busca qué limitar…' : 'Nada más que limitar (guarda la matriz primero)'}
            disabled={!opciones.length}
            vacio="Ningún permiso se llama así"
          />
          {/* Una sola hora de corte: desde esa hora ya no se puede, hasta el día siguiente. */}
          {/* Input y Select del sistema: misma altura y etiqueta alineada. */}
          <Input
            label="Ya no se puede desde las"
            type="time"
            value={hasta}
            onChange={(e) => setHasta(e.target.value)}
          />
          <Button onClick={() => void agregar()} disabled={!elegido || !hasta || guardando}>
            <Plus size={15} />
            Poner horario
          </Button>
        </div>
      )}
    </div>
  )
}
