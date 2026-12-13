import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { CheckCircle2, ChevronRight } from 'lucide-react'
import { cn } from '../../components/ui'
import { SEMAFORO } from '../../components/charts'
import { navPath } from '../../components/layout/navigation'
import { usePermisos } from '../../lib/permisos'

export interface Pendiente {
  icono: ReactNode
  cantidad: number
  /** "productos sin precio": va después de la cantidad. */
  texto: string
  /** Una línea debajo: qué pasa si no se atiende. */
  detalle?: string
  tono: 'mal' | 'alerta'
  /** La pantalla donde se atiende (id de vista, p. ej. "maestros.productos"). */
  destino?: string
}

/**
 * Lo que hay que atender, con un clic a la pantalla donde se resuelve. Lo que está en cero no desaparece: se muestra
 * resuelto (con check), para que "todo al día" también se lea.
 */
export function ListaPendientes({ items }: { items: Pendiente[] }) {
  const navigate = useNavigate()
  const { puedeVer } = usePermisos()
  const orden = [...items].sort((a, b) => Number(b.cantidad > 0) - Number(a.cantidad > 0))

  return (
    <ul className="divide-y divide-line">
      {orden.map((p, i) => {
        const hecho = p.cantidad === 0
        const color = hecho ? SEMAFORO.bien : p.tono === 'mal' ? SEMAFORO.mal : SEMAFORO.alerta
        const puedeIr = !!p.destino && puedeVer(p.destino)
        const contenido = (
          <>
            <span
              className="flex size-8 shrink-0 items-center justify-center rounded-lg"
              style={{ color, background: `color-mix(in srgb, ${color} 12%, transparent)` }}
            >
              {hecho ? <CheckCircle2 size={15} /> : p.icono}
            </span>
            <span className="min-w-0 flex-1">
              <span className={cn('block text-[13px] leading-snug', hecho ? 'text-ink-soft' : 'text-ink')}>
                <span className="font-bold tabular-nums" style={{ color: hecho ? undefined : color }}>
                  {p.cantidad.toLocaleString('es-PE')}
                </span>{' '}
                {p.texto}
              </span>
              {p.detalle && !hecho && <span className="block truncate text-[11px] text-ink-soft">{p.detalle}</span>}
            </span>
            {puedeIr && (
              <ChevronRight size={15} className="shrink-0 text-ink-soft transition group-hover:translate-x-0.5" />
            )}
          </>
        )

        return (
          <li key={p.texto} className="anim-celda" style={{ animationDelay: `${i * 70}ms` }}>
            {puedeIr ? (
              <button
                type="button"
                onClick={() => navigate(navPath(p.destino!))}
                className="group flex w-full cursor-pointer items-center gap-3 rounded-lg px-1 py-2.5 text-left transition-colors hover:bg-surface-alt"
              >
                {contenido}
              </button>
            ) : (
              <div className="flex items-center gap-3 px-1 py-2.5">{contenido}</div>
            )}
          </li>
        )
      })}
    </ul>
  )
}
