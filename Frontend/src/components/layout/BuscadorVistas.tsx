import { useEffect, useId, useMemo, useRef, useState } from 'react'
import type { LucideIcon } from 'lucide-react'
import { Home, Search, X } from 'lucide-react'
import { cn } from '../ui'
import { usePermisos } from '../../lib/permisos'
import { NAV_GROUPS, puedeAbrir } from './navigation'
import type { SysKey } from './navigation'

/** Minúsculas y sin tildes: "configuracion" encuentra "Configuración". */
const normalizar = (texto: string) => texto.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

interface Vista {
  id: string
  label: string
  modulo: string
  icon: LucideIcon
  sys: SysKey
}

/**
 * Buscar una pantalla por su nombre y abrirla (Ctrl+K o "/" desde cualquier lado). Busca en el menú de la persona
 * —solo lo que puede abrir— por el nombre de la vista o de su módulo: "pedidos", "caja", "rutas"… Las flechas
 * mueven la selección y Enter la abre. En el celular es una lupa que despliega el buscador arriba.
 */
export function BuscadorVistas({ onIr }: { onIr: (id: string) => void }) {
  const { puedeVer, cargando } = usePermisos()
  const [texto, setTexto] = useState('')
  const [abierto, setAbierto] = useState(false)
  const [activo, setActivo] = useState(0)
  const [enCelular, setEnCelular] = useState(false)
  const entrada = useRef<HTMLInputElement>(null)
  const caja = useRef<HTMLDivElement>(null)
  const lista = useRef<HTMLUListElement>(null)
  const idLista = useId()

  const vistas = useMemo<Vista[]>(() => {
    if (cargando) return []
    return [
      { id: '', label: 'Inicio', modulo: 'Escritorio', icon: Home, sys: 'brand' },
      ...NAV_GROUPS.flatMap((g) =>
        g.items
          .filter((i) => !i.hidden && puedeAbrir(i.id, puedeVer))
          .map((i) => ({ id: i.id, label: i.label, modulo: g.label, icon: i.icon, sys: g.sys })),
      ),
    ]
  }, [cargando, puedeVer])

  const resultados = useMemo(() => {
    const q = normalizar(texto.trim())
    // Sin texto, todas las pantallas que puede abrir (la lista se desplaza): así sirve también para recorrerlas.
    if (!q) return vistas
    // Primero las que empiezan con lo escrito, luego las que tienen una palabra que empieza así, luego las que lo
    // contienen, y al final las de un módulo que se llama así ("finanzas" lista las de Finanzas).
    const puntaje = (v: Vista) => {
      const nombre = normalizar(v.label)
      if (nombre.startsWith(q)) return 0
      if (nombre.split(/\s+/).some((p) => p.startsWith(q))) return 1
      if (nombre.includes(q)) return 2
      if (normalizar(v.modulo).includes(q)) return 3
      return null
    }
    return vistas
      .map((v) => ({ v, p: puntaje(v) }))
      .filter((x): x is { v: Vista; p: number } => x.p !== null)
      .sort((a, b) => a.p - b.p)
      .map((x) => x.v)
  }, [texto, vistas])

  const cerrar = () => {
    setAbierto(false)
    setEnCelular(false)
    setTexto('')
    setActivo(0)
  }

  const abrir = () => {
    setEnCelular(true)
    setAbierto(true)
    requestAnimationFrame(() => entrada.current?.focus())
  }

  // Ctrl+K (o Cmd+K) siempre; "/" cuando no se está escribiendo en otro campo.
  useEffect(() => {
    const atajo = (e: KeyboardEvent) => {
      const el = document.activeElement as HTMLElement | null
      const escribiendo = /input|textarea|select/i.test(el?.tagName ?? '') || el?.isContentEditable
      if ((e.key.toLowerCase() === 'k' && (e.ctrlKey || e.metaKey)) || (e.key === '/' && !escribiendo)) {
        e.preventDefault()
        abrir()
      }
    }
    document.addEventListener('keydown', atajo)
    return () => document.removeEventListener('keydown', atajo)
  }, [])

  useEffect(() => {
    if (!abierto) return
    const fuera = (e: MouseEvent) => {
      if (!caja.current?.contains(e.target as Node)) cerrar()
    }
    document.addEventListener('mousedown', fuera)
    return () => document.removeEventListener('mousedown', fuera)
  }, [abierto])

  // La opción marcada con las flechas siempre a la vista dentro de la lista.
  useEffect(() => {
    lista.current?.querySelector<HTMLElement>('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
  }, [activo])

  const ir = (vista: Vista) => {
    cerrar()
    entrada.current?.blur()
    onIr(vista.id)
  }

  const teclas = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActivo((i) => Math.min(i + 1, resultados.length - 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActivo((i) => Math.max(i - 1, 0))
    } else if (e.key === 'Enter' && resultados[activo]) {
      e.preventDefault()
      ir(resultados[activo])
    } else if (e.key === 'Escape') {
      cerrar()
      entrada.current?.blur()
    }
  }

  return (
    <div ref={caja} className="relative">
      {/* En el celular solo va la lupa: al tocarla, el buscador se despliega arriba a todo el ancho. */}
      <button
        type="button"
        aria-label="Buscar pantalla"
        onClick={abrir}
        className={cn(
          'inline-flex size-7 cursor-pointer items-center justify-center rounded-full border border-line bg-surface text-ink-muted shadow-sm sm:hidden',
          enCelular && 'hidden',
        )}
      >
        <Search size={14} />
      </button>

      <div
        className={cn(
          'items-center gap-1.5 rounded-full border border-line bg-surface pr-1.5 pl-2.5 shadow-sm transition focus-within:border-[rgb(var(--sys-rgb))] focus-within:ring-2 focus-within:ring-[rgb(var(--sys-rgb)/0.2)]',
          enCelular ? 'fixed inset-x-3 top-2 z-50 flex h-9 sm:static sm:h-7' : 'hidden h-7 sm:flex',
        )}
      >
        <Search size={14} className="shrink-0 text-ink-soft" aria-hidden />
        <input
          ref={entrada}
          type="search"
          role="combobox"
          aria-expanded={abierto}
          aria-controls={idLista}
          aria-activedescendant={abierto && resultados[activo] ? `${idLista}-${activo}` : undefined}
          aria-label="Buscar pantalla"
          placeholder="Buscar pantalla…"
          value={texto}
          onFocus={() => setAbierto(true)}
          onChange={(e) => {
            setTexto(e.target.value)
            setActivo(0)
            setAbierto(true)
          }}
          onKeyDown={teclas}
          className="w-full min-w-0 bg-transparent text-xs text-ink outline-none placeholder:text-ink-soft sm:w-40 lg:w-52 [&::-webkit-search-cancel-button]:hidden"
        />
        {enCelular ? (
          <button
            type="button"
            aria-label="Cerrar búsqueda"
            onClick={cerrar}
            className="cursor-pointer p-0.5 text-ink-soft sm:hidden"
          >
            <X size={14} />
          </button>
        ) : (
          <kbd className="hidden shrink-0 rounded border border-line px-1 font-sans text-[10px] text-ink-soft lg:block">
            Ctrl K
          </kbd>
        )}
      </div>

      {abierto && (
        <ul
          ref={lista}
          id={idLista}
          role="listbox"
          aria-label="Pantallas"
          className={cn(
            'z-50 max-h-80 overflow-y-auto rounded-2xl border border-line bg-surface p-1.5 shadow-panel',
            enCelular
              ? 'fixed inset-x-3 top-12 sm:absolute sm:inset-x-auto sm:top-full sm:right-0 sm:mt-2 sm:w-72'
              : 'absolute top-full right-0 mt-2 w-72',
          )}
        >
          {resultados.length === 0 ? (
            <li className="px-3 py-6 text-center text-xs text-ink-muted">Ninguna pantalla se llama así</li>
          ) : (
            resultados.map((v, i) => (
              <li
                key={v.id || 'inicio'}
                id={`${idLista}-${i}`}
                role="option"
                aria-selected={i === activo}
                data-sys={v.sys}
                onMouseEnter={() => setActivo(i)}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => ir(v)}
                className={cn(
                  'flex cursor-pointer items-center gap-3 rounded-xl px-2.5 py-2',
                  i === activo ? 'bg-[rgb(var(--sys-rgb)/0.1)]' : 'hover:bg-surface-alt',
                )}
              >
                <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-[rgb(var(--sys-rgb)/0.1)] text-[rgb(var(--sys-ink-rgb))]">
                  <v.icon size={16} aria-hidden />
                </span>
                <span className="min-w-0">
                  <span className="block truncate text-sm font-semibold text-ink">{v.label}</span>
                  <span className="block truncate text-[11px] text-ink-muted">{v.modulo}</span>
                </span>
              </li>
            ))
          )}
        </ul>
      )}
    </div>
  )
}
