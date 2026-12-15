import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { Monitor, Moon, PanelBottom, PanelLeft, PanelRight, PanelTop, Sun } from 'lucide-react'
import { Modal, cn } from '../ui'
import { useTema } from '../../lib/tema'
import type { Tema } from '../../lib/tema'
import type { FormatoNavegacion, LadoNavegacion, PosicionPestanas, PreferenciasNavegacion } from './formatoNavegacion'

interface Opcion<T extends string> {
  id: T
  etiqueta: string
  icono: LucideIcon
}

const TEMAS: Opcion<Tema>[] = [
  { id: 'claro', etiqueta: 'Claro', icono: Sun },
  { id: 'oscuro', etiqueta: 'Oscuro', icono: Moon },
  { id: 'sistema', etiqueta: 'Sistema', icono: Monitor },
]

const FORMATOS: Opcion<FormatoNavegacion>[] = [
  { id: 'lateral', etiqueta: 'Menú lateral', icono: PanelLeft },
  { id: 'barra', etiqueta: 'Barra inferior', icono: PanelBottom },
  { id: 'superior', etiqueta: 'Barra superior', icono: PanelTop },
]

const LADOS: Opcion<LadoNavegacion>[] = [
  { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
  { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
]

const POSICIONES_PESTANAS: Opcion<PosicionPestanas>[] = [
  { id: 'arriba', etiqueta: 'Arriba', icono: PanelTop },
  { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
  { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
]

function Grupo({ titulo, className, children }: { titulo: string; className?: string; children: ReactNode }) {
  return (
    <section className={cn('space-y-2', className)}>
      <h3 className="text-[11px] font-semibold tracking-wide text-ink-soft uppercase">{titulo}</h3>
      {children}
    </section>
  )
}

/** Tarjetas para elegir una opción; la elegida queda marcada. */
function Opciones<T extends string>({
  opciones,
  valor,
  onElegir,
  etiqueta,
}: {
  opciones: Opcion<T>[]
  valor: T
  onElegir: (valor: T) => void
  etiqueta: string
}) {
  return (
    <div
      role="radiogroup"
      aria-label={etiqueta}
      className={cn('grid gap-2', opciones.length === 2 ? 'grid-cols-2' : 'grid-cols-3')}
    >
      {opciones.map((o) => (
        <button
          key={o.id}
          type="button"
          role="radio"
          aria-checked={valor === o.id}
          onClick={() => onElegir(o.id)}
          className={cn(
            'flex cursor-pointer flex-col items-center gap-1.5 rounded-xl border px-2 py-3 text-xs font-medium transition-colors',
            valor === o.id
              ? 'border-[rgb(var(--sys-rgb))] bg-[rgb(var(--sys-rgb)/0.1)] text-[rgb(var(--sys-ink-rgb))]'
              : 'border-line text-ink-muted hover:bg-surface-alt hover:text-ink',
          )}
        >
          <o.icono size={20} />
          {o.etiqueta}
        </button>
      ))}
    </div>
  )
}

function Interruptor({
  activo,
  onCambiar,
  children,
}: {
  activo: boolean
  onCambiar: (activo: boolean) => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={activo}
      onClick={() => onCambiar(!activo)}
      className="flex w-full cursor-pointer items-center justify-between gap-3 rounded-xl border border-line px-3 py-2.5 text-left text-sm text-ink hover:bg-surface-alt"
    >
      <span>{children}</span>
      <span
        aria-hidden="true"
        className={cn(
          'relative h-5 w-9 shrink-0 rounded-full transition-colors',
          activo ? 'bg-[rgb(var(--sys-rgb))]' : 'bg-line-strong',
        )}
      >
        <span
          className={cn(
            'absolute top-0.5 size-4 rounded-full bg-white shadow transition-[left]',
            activo ? 'left-[1.125rem]' : 'left-0.5',
          )}
        />
      </span>
    </button>
  )
}

/** Cómo se ve el sistema para esta persona. Cada cambio se aplica al instante y se recuerda en este navegador. */
export function Preferencias({
  open,
  onClose,
  preferencias,
}: {
  open: boolean
  onClose: () => void
  preferencias: PreferenciasNavegacion
}) {
  const [tema, setTema] = useTema()
  const p = preferencias

  return (
    <Modal open={open} onClose={onClose} title="Preferencias" size="md">
      <div className="space-y-5">
        <Grupo titulo="Tema">
          <Opciones opciones={TEMAS} valor={tema} onElegir={setTema} etiqueta="Tema" />
        </Grupo>

        <Grupo titulo="Navegación">
          <Opciones opciones={FORMATOS} valor={p.formato} onElegir={p.onFormato} etiqueta="Navegación" />
          {p.formato === 'barra' && (
            <Interruptor activo={p.ocultarBarra} onCambiar={p.onOcultarBarra}>
              Ocultar barra automáticamente
            </Interruptor>
          )}
        </Grupo>

        {p.formato === 'lateral' && (
          <Grupo titulo="Lado del menú">
            <Opciones opciones={LADOS} valor={p.lado} onElegir={p.onLado} etiqueta="Lado del menú" />
          </Grupo>
        )}

        {/* En el celular las pestañas van siempre arriba: no hay espacio para una columna. */}
        {p.formato === 'barra' && (
          <Grupo titulo="Pestañas" className="hidden md:block">
            <Opciones
              opciones={POSICIONES_PESTANAS}
              valor={p.posPestanas}
              onElegir={p.onPosPestanas}
              etiqueta="Pestañas"
            />
            {p.posPestanas !== 'arriba' && (
              <Interruptor activo={p.ocultarPestanas} onCambiar={p.onOcultarPestanas}>
                Ocultar pestañas automáticamente
              </Interruptor>
            )}
          </Grupo>
        )}
      </div>
    </Modal>
  )
}
