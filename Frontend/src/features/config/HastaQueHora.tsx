import { useMemo } from 'react'
import { Clock } from 'lucide-react'
import { cn } from '../../components/ui'
import { horaVencida } from './permisoApi'

/** "2026-12-03T20:00": el formato del valor (hora local, como el de un input datetime-local). */
const aTexto = (d: Date) => {
  const dos = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}T${dos(d.getHours())}:${dos(d.getMinutes())}`
}

const horaBonita = (d: Date) =>
  d.toLocaleTimeString('es-PE', { hour: 'numeric', minute: '2-digit', hour12: true }).replace(/\s/g, ' ')

/** Hoy a esa hora; si ya pasó, mañana a esa hora. */
function proximaHora(hora: number, minuto = 0) {
  const d = new Date()
  d.setHours(hora, minuto, 0, 0)
  if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1)
  return d
}

function dentroDe(minutos: number) {
  const d = new Date(Date.now() + minutos * 60_000)
  d.setSeconds(0, 0)
  return d
}

/** "dentro de 2 h 15 min", "mañana a las 8:00 p. m.". */
function cuandoVence(d: Date) {
  const minutos = Math.round((d.getTime() - Date.now()) / 60_000)
  if (minutos <= 0) return 'Esa hora ya pasó'
  const hoy = new Date()
  const manana = new Date(hoy.getFullYear(), hoy.getMonth(), hoy.getDate() + 1)
  const dia =
    d.toDateString() === hoy.toDateString()
      ? 'hoy'
      : d.toDateString() === manana.toDateString()
        ? 'mañana'
        : d.toLocaleDateString('es-PE', { weekday: 'long', day: 'numeric', month: 'short' })
  const h = Math.floor(minutos / 60)
  const m = minutos % 60
  const falta = h > 0 ? `${h} h${m ? ` ${m} min` : ''}` : `${m} min`
  return `Vale hasta ${dia} a las ${horaBonita(d)} (dentro de ${falta})`
}

/**
 * Hasta qué hora vale un permiso: "hasta las 8 de la noche" en un clic. Botones con lo de siempre (una o dos horas,
 * la tarde, la noche) y, si no calza, el día y la hora a mano. Devuelve la hora local en formato datetime-local.
 */
export function HastaQueHora({ valor, onChange }: { valor: string; onChange: (valor: string) => void }) {
  const atajos = useMemo(
    () => [
      { etiqueta: '1 hora', fecha: dentroDe(60) },
      { etiqueta: '2 horas', fecha: dentroDe(120) },
      { etiqueta: `Hasta las ${horaBonita(proximaHora(13))}`, fecha: proximaHora(13) },
      { etiqueta: `Hasta las ${horaBonita(proximaHora(18))}`, fecha: proximaHora(18) },
      { etiqueta: `Hasta las ${horaBonita(proximaHora(20))}`, fecha: proximaHora(20) },
      { etiqueta: 'Fin del día', fecha: proximaHora(23, 59) },
    ],
    // Se recalculan al abrir: "1 hora" es desde ahora.
    [],
  )

  const [dia, hora] = valor ? valor.split('T') : [aTexto(new Date()).slice(0, 10), '']
  const fecha = valor ? new Date(valor) : null
  const vencida = !!fecha && horaVencida(valor)

  return (
    <div className="space-y-2.5">
      <span className="block text-sm font-medium text-ink">¿Hasta qué hora?</span>

      <div className="flex flex-wrap gap-1.5">
        {atajos.map((a) => {
          const elegido = valor === aTexto(a.fecha)
          return (
            <button
              key={a.etiqueta}
              type="button"
              onClick={() => onChange(aTexto(a.fecha))}
              className={cn(
                'cursor-pointer rounded-full border px-3 py-1.5 text-xs font-semibold transition-colors',
                elegido
                  ? 'border-transparent bg-[rgb(var(--sys-rgb))] text-[var(--sys-on)]'
                  : 'border-line bg-surface text-ink-muted hover:bg-surface-alt',
              )}
            >
              {a.etiqueta}
            </button>
          )
        })}
      </div>

      <div className="grid grid-cols-2 gap-2">
        <label className="block">
          <span className="mb-1 block text-xs text-ink-muted">Día</span>
          <input
            type="date"
            value={dia}
            min={aTexto(new Date()).slice(0, 10)}
            onChange={(e) => e.target.value && onChange(`${e.target.value}T${hora || '20:00'}`)}
            className="w-full rounded-field border border-line px-3 py-2 text-sm"
          />
        </label>
        <label className="block">
          <span className="mb-1 block text-xs text-ink-muted">Hora</span>
          <input
            type="time"
            value={hora}
            onChange={(e) => e.target.value && onChange(`${dia}T${e.target.value}`)}
            className="w-full rounded-field border border-line px-3 py-2 text-sm"
          />
        </label>
      </div>

      {fecha && (
        <p className={cn('flex items-center gap-1.5 text-xs font-medium', vencida ? 'text-red-600' : 'text-ink-muted')}>
          <Clock size={13} />
          {cuandoVence(fecha)}
        </p>
      )}
    </div>
  )
}
