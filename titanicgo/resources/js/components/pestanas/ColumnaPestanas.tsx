import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { CSSProperties, KeyboardEvent, PointerEvent as EventoPuntero } from 'react'
import { X } from 'lucide-react'
import { cn } from '../ui'
import type { PestanaTrabajo } from './BarraPestanas'
import { MenuContextual } from './MenuContextual'
import type { OpcionMenu } from './MenuContextual'
import { useMenuContextual } from './useMenuContextual'
import { idPanel, idPestana } from './estadoPestanas'

const UMBRAL_ARRASTRE = 5
const DURACION = 160
const CURVA = 'cubic-bezier(0.2, 0, 0, 1)'

// Pausa antes de esconderla: evita que parpadee si el cursor se desvía un instante.
const PAUSA_OCULTAR = 400
// Al abrir una pestaña nueva la columna se asoma este rato para mostrar dónde quedó.
const ASOMO = 1500

const sinMovimiento = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches

/** Una pestaña que se está arrastrando: dónde estaba cada una al empezar y a qué lugar iría si se suelta ahora. */
interface Arrastre {
  clave: string
  desde: number
  cajas: { top: number; height: number }[]
  dy: number
  hacia: number
}

export interface ColumnaPestanasProps {
  pestanas: PestanaTrabajo[]
  activa: string
  onElegir: (clave: string) => void
  onCerrar: (clave: string) => void
  onMover: (clave: string, hacia: number) => void
  opcionesDe: (clave: string) => OpcionMenu[]
  lado: 'izquierda' | 'derecha'
  /** Se esconde fuera de la pantalla y vuelve al acercar el mouse al borde. */
  autoOcultar?: boolean
}

/**
 * Las pestañas de trabajo en una columna flotante a un costado, para cuando la navegación es la barra de abajo: así
 * la franja de arriba no se come alto de pantalla. Se comporta como la barra de arriba: arrastrar para ordenar, clic
 * derecho, clic central para cerrar y flechas del teclado.
 *
 * Con `autoOcultar` se esconde y vuelve al acercar el mouse al borde; sigue a la vista mientras se arrastra o hay un
 * menú abierto. En pantallas táctiles no se esconde.
 */
export function ColumnaPestanas({
  pestanas,
  activa,
  onElegir,
  onCerrar,
  onMover,
  opcionesDe,
  lado,
  autoOcultar = false,
}: ColumnaPestanasProps) {
  const derecha = lado === 'derecha'
  const lista = useRef<HTMLDivElement>(null)
  const menu = useMenuContextual<string>()
  const [arrastre, setArrastre] = useState<Arrastre | null>(null)

  const [cerca, setCerca] = useState(false)
  const pausa = useRef<number | undefined>(undefined)
  const visible = !autoOcultar || cerca || menu.estado !== null || arrastre !== null
  const mostrar = () => {
    window.clearTimeout(pausa.current)
    setCerca(true)
  }
  const ocultar = (espera = PAUSA_OCULTAR) => {
    window.clearTimeout(pausa.current)
    pausa.current = window.setTimeout(() => setCerca(false), espera)
  }
  useEffect(() => () => window.clearTimeout(pausa.current), [])

  useEffect(() => {
    lista.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
  }, [activa, pestanas.length])

  // La soltada se acomoda desde donde quedó; las nuevas entran deslizándose desde el borde.
  const soltada = useRef<{ clave: string; top: number } | null>(null)
  const anteriores = useRef<string[] | null>(null)
  useLayoutEffect(() => {
    const claves = pestanas.map((p) => p.clave)
    const antes = anteriores.current
    anteriores.current = claves
    const nuevas = antes && claves.length > antes.length ? claves.filter((c) => !antes.includes(c)) : []
    if (nuevas.length > 0 && autoOcultar) {
      setCerca(true)
      ocultar(ASOMO)
    }
    const s = soltada.current
    soltada.current = null
    if (sinMovimiento()) return

    if (s) {
      const el = document.getElementById(idPestana(s.clave))
      const delta = el ? s.top - el.getBoundingClientRect().top : 0
      if (el && Math.abs(delta) > 0.5) {
        el.animate([{ transform: `translateY(${delta}px)` }, { transform: 'none' }], {
          duration: DURACION,
          easing: CURVA,
        })
      }
    }

    for (const clave of nuevas) {
      document
        .getElementById(idPestana(clave))
        ?.animate([{ offset: 0, maxHeight: '0px', opacity: 0, transform: `translateX(${derecha ? 16 : -16}px)` }], {
          duration: 200,
          easing: 'ease-out',
        })
    }
  }, [pestanas, derecha])

  const alApretar = (i: number) => (e: EventoPuntero<HTMLDivElement>) => {
    if (e.button !== 0 || (e.target as HTMLElement).closest('button')) return
    const clave = pestanas[i].clave
    const y0 = e.clientY
    let actual: Arrastre | null = null

    const alMover = (ev: PointerEvent) => {
      const movido = ev.clientY - y0
      if (!actual) {
        if (Math.abs(movido) < UMBRAL_ARRASTRE || !lista.current) return
        const cajas = [...lista.current.querySelectorAll('[role="tab"]')].map((el) => {
          const r = el.getBoundingClientRect()
          return { top: r.top, height: r.height }
        })
        actual = { clave, desde: i, cajas, dy: 0, hacia: i }
      }
      const { cajas } = actual
      const propia = cajas[i]
      const ultima = cajas[cajas.length - 1]
      const dy = Math.max(
        cajas[0].top - propia.top,
        Math.min(ultima.top + ultima.height - propia.top - propia.height, movido),
      )
      const centro = propia.top + dy + propia.height / 2
      const hacia = cajas.filter((c, j) => j !== i && c.top + c.height / 2 < centro).length
      actual = { ...actual, dy, hacia }
      setArrastre(actual)
    }

    const alSoltar = () => {
      window.removeEventListener('pointermove', alMover)
      window.removeEventListener('pointerup', alSoltar)
      window.removeEventListener('pointercancel', alSoltar)
      if (!actual) return
      soltada.current = { clave, top: actual.cajas[i].top + actual.dy }
      setArrastre(null)
      if (actual.hacia !== actual.desde) onMover(clave, actual.hacia)
    }

    window.addEventListener('pointermove', alMover)
    window.addEventListener('pointerup', alSoltar)
    window.addEventListener('pointercancel', alSoltar)
  }

  const estiloDe = (i: number): CSSProperties | undefined => {
    if (!arrastre) return undefined
    if (i === arrastre.desde) return { transform: `translateY(${arrastre.dy}px)`, zIndex: 20 }
    const { desde, hacia } = arrastre
    const alto = arrastre.cajas[desde].height + 2
    const corrida =
      desde < hacia && i > desde && i <= hacia ? -alto : hacia < desde && i >= hacia && i < desde ? alto : 0
    return {
      transform: corrida ? `translateY(${corrida}px)` : undefined,
      transition: `transform ${DURACION}ms ${CURVA}`,
    }
  }

  const ir = (a: number) => {
    const siguiente = pestanas[(a + pestanas.length) % pestanas.length]
    onElegir(siguiente.clave)
    requestAnimationFrame(() => document.getElementById(idPestana(siguiente.clave))?.focus())
  }

  const correr = (i: number, a: number) => {
    if (a < 0 || a >= pestanas.length) return
    const { clave } = pestanas[i]
    onMover(clave, a)
    requestAnimationFrame(() => document.getElementById(idPestana(clave))?.focus())
  }

  const alTeclear = (i: number) => (e: KeyboardEvent<HTMLDivElement>) => {
    const correrla = e.ctrlKey && e.shiftKey
    switch (e.key) {
      case 'ArrowDown':
        e.preventDefault()
        return correrla ? correr(i, i + 1) : ir(i + 1)
      case 'ArrowUp':
        e.preventDefault()
        return correrla ? correr(i, i - 1) : ir(i - 1)
      case 'Home':
        e.preventDefault()
        return ir(0)
      case 'End':
        e.preventDefault()
        return ir(pestanas.length - 1)
      case 'Delete':
        if (pestanas[i].cerrable) onCerrar(pestanas[i].clave)
    }
  }

  return (
    <>
      {autoOcultar && (
        <div
          aria-hidden="true"
          onMouseEnter={mostrar}
          onMouseLeave={() => ocultar()}
          className={cn('fixed inset-y-0 z-40 hidden w-3 [@media(hover:hover)]:block', derecha ? 'right-0' : 'left-0')}
        />
      )}

      <nav
        aria-label="Pestañas abiertas"
        onMouseEnter={autoOcultar ? mostrar : undefined}
        onMouseLeave={autoOcultar ? () => ocultar() : undefined}
        onFocus={autoOcultar ? (e) => (e.target as HTMLElement).matches(':focus-visible') && mostrar() : undefined}
        onBlur={autoOcultar ? () => ocultar() : undefined}
        className={cn(
          'fixed top-1/2 z-40 flex max-h-[calc(100vh-8.5rem)] w-48 -translate-y-1/2 flex-col rounded-2xl border border-line bg-surface p-1.5 shadow-panel',
          'transition-transform duration-200 ease-out',
          derecha ? 'right-3' : 'left-3',
          !visible &&
            (derecha
              ? '[@media(hover:hover)]:translate-x-[calc(100%+1.5rem)]'
              : '[@media(hover:hover)]:-translate-x-[calc(100%+1.5rem)]'),
        )}
      >
        <p className="px-2.5 pt-0.5 pb-1 text-[11px] font-semibold tracking-wide text-ink-soft uppercase">
          Pestañas · {pestanas.length}
        </p>
        <div
          ref={lista}
          role="tablist"
          aria-orientation="vertical"
          className={cn(
            'flex min-h-0 flex-col gap-0.5 overflow-y-auto [scrollbar-width:thin]',
            arrastre && 'cursor-grabbing [&_[role=tab]]:cursor-grabbing',
          )}
        >
          {pestanas.map((p, i) => {
            const esActiva = p.clave === activa
            return (
              <div
                key={p.clave}
                role="tab"
                data-sys={p.sys}
                id={idPestana(p.clave)}
                aria-selected={esActiva}
                aria-controls={idPanel(p.clave)}
                tabIndex={esActiva ? 0 : -1}
                title={p.titulo ?? p.etiqueta}
                style={estiloDe(i)}
                onClick={() => onElegir(p.clave)}
                onKeyDown={alTeclear(i)}
                onContextMenu={(e) => menu.abrir(e, p.clave)}
                onPointerDown={alApretar(i)}
                onMouseDown={(e) => e.preventDefault()}
                onAuxClick={(e) => {
                  if (e.button === 1 && p.cerrable) onCerrar(p.clave)
                }}
                className={cn(
                  'group relative flex h-8 shrink-0 cursor-pointer items-center gap-2 overflow-hidden rounded-lg pr-1 pl-3',
                  'text-[12.5px] text-[rgb(var(--sys-ink-rgb))] outline-none select-none',
                  'focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-[rgb(var(--sys-rgb))]',
                  esActiva ? 'bg-[rgb(var(--sys-rgb)/0.1)] font-semibold' : 'font-medium hover:bg-surface-alt',
                )}
              >
                {esActiva && (
                  <span
                    aria-hidden="true"
                    className={cn(
                      'absolute inset-y-1.5 w-0.5 rounded-full bg-[rgb(var(--sys-rgb))]',
                      derecha ? 'right-0' : 'left-0',
                    )}
                  />
                )}
                <p.icono size={15} className="shrink-0 text-[rgb(var(--sys-rgb))]" />
                <span className="flex-1 truncate">{p.etiqueta}</span>
                {p.cerrable && (
                  <button
                    type="button"
                    tabIndex={-1}
                    aria-label={`Cerrar ${p.etiqueta}`}
                    onClick={(e) => {
                      e.stopPropagation()
                      onCerrar(p.clave)
                    }}
                    className={cn(
                      'inline-flex size-5 shrink-0 cursor-pointer items-center justify-center rounded-full text-ink-soft',
                      'hover:bg-black/10 hover:text-ink',
                      esActiva ? 'opacity-100' : 'opacity-0 group-hover:opacity-100 [@media(hover:none)]:opacity-100',
                    )}
                  >
                    <X size={12} aria-hidden />
                  </button>
                )}
              </div>
            )
          })}
        </div>
      </nav>

      {menu.estado && (
        <MenuContextual
          x={menu.estado.x}
          y={menu.estado.y}
          opciones={opcionesDe(menu.estado.dato)}
          onCerrar={menu.cerrar}
        />
      )}
    </>
  )
}
