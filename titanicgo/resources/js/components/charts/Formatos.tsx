import { useMemo } from 'react'
import { cn } from '../ui/cn'
import { PALETA, SEMAFORO, colorMeta, compacto, diaCorto, diaLargo, useAncho } from './util'

/*
 * Formatos de tablero que no son barras ni donas: calendario de calor, matriz de estados, cascada, mosaico y barras de
 * meta. Son HTML (no SVG) para que los textos se recorten solos y el navegador ponga el globo con `title`.
 */

const DIAS_CORTOS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom']

/** Lunes = 0 … domingo = 6, de un "2026-11-03T00:00:00" (día de calle, sin zona). */
function diaSemana(iso: string): number {
  const [y, m, d] = iso.slice(0, 10).split('-').map(Number)
  return (new Date(y, m - 1, d).getDay() + 6) % 7
}

// ------------------------------------------------------- Calendario de calor

export interface DiaCalor {
  fecha: string
  /** Null: ese día no había nada que medir (se pinta gris). */
  valor: number | null
  /** Lo que dice el globo además de la fecha. */
  detalle?: string
}

/**
 * Un cuadro por día, como una hoja de calendario: los días de la semana en columnas y las semanas en filas. Sirve para
 * ver de un vistazo qué días fallan. El color sale de `colorDe` o, si no se da, de la intensidad sobre el máximo.
 */
export function CalendarioCalor({
  dias,
  colorDe,
  color = PALETA[0],
  leyenda,
}: {
  dias: DiaCalor[]
  colorDe?: (valor: number) => string
  color?: string
  /** Lo que se explica debajo; por defecto, "Menos … Más". */
  leyenda?: { nombre: string; color: string }[]
}) {
  const maximo = Math.max(1, ...dias.map((d) => d.valor ?? 0))
  const pintar = (v: number) =>
    colorDe ? colorDe(v) : `color-mix(in srgb, ${color} ${Math.round(12 + (88 * v) / maximo)}%, white)`

  // El primer día cae en su columna y los huecos antes de él quedan vacíos.
  const desfase = dias.length ? diaSemana(dias[0].fecha) : 0
  const celdas: (DiaCalor | null)[] = [...Array(desfase).fill(null), ...dias]
  const semanas = Math.max(1, Math.ceil(celdas.length / 7))
  // Domingo solo si alguno tiene dato: la mayoría no trabaja ese día.
  const conDomingo = dias.some((d) => diaSemana(d.fecha) === 6 && d.valor !== null)
  const columnas = conDomingo ? 7 : 6
  // Con pocas semanas, cuadros altos con el número del día; con muchas, tiras finas para que quepa el trimestre.
  const alto = semanas <= 6 ? 30 : semanas <= 9 ? 22 : 13
  const conNumero = alto >= 22

  return (
    <div className="flex flex-col gap-3">
      <div className="grid gap-1" style={{ gridTemplateColumns: `repeat(${columnas}, minmax(0, 1fr))` }}>
        {DIAS_CORTOS.slice(0, columnas).map((d) => (
          <span key={d} className="text-center text-[10px] font-semibold text-ink-soft">
            {d}
          </span>
        ))}

        {Array.from({ length: semanas }, (_, s) =>
          Array.from({ length: columnas }, (_, c) => {
            const d = celdas[s * 7 + c]
            if (!d) return <span key={`${s}-${c}`} />
            const dia = Number(d.fecha.slice(8, 10))
            return (
              <span
                key={`${s}-${c}`}
                title={`${diaLargo(d.fecha)}${d.detalle ? ` · ${d.detalle}` : ''}`}
                className={cn(
                  'anim-celda flex items-start justify-end rounded-[5px] px-1 pt-0.5 text-[10px] leading-none font-semibold tabular-nums ring-1 ring-black/5 transition-transform hover:scale-105',
                  d.valor === null ? 'bg-surface-alt text-ink-soft' : 'text-white',
                )}
                style={{
                  height: alto,
                  background: d.valor === null ? undefined : pintar(d.valor),
                  animationDelay: `${Math.min((s * columnas + c) * 12, 600)}ms`,
                }}
              >
                {conNumero && (dia === 1 ? diaCorto(d.fecha) : dia)}
              </span>
            )
          }),
        )}
      </div>

      <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-[11px] text-ink-muted">
        {leyenda ? (
          leyenda.map((l) => (
            <span key={l.nombre} className="flex items-center gap-1.5">
              <span className="size-2.5 rounded-[3px]" style={{ background: l.color }} />
              {l.nombre}
            </span>
          ))
        ) : (
          <span className="flex items-center gap-1">
            Menos
            {[0.15, 0.4, 0.7, 1].map((p) => (
              <span key={p} className="size-2.5 rounded-[3px]" style={{ background: pintar(p * maximo) }} />
            ))}
            Más
          </span>
        )}
      </div>
    </div>
  )
}

// --------------------------------------------------------- Matriz de estados

export interface FilaMatriz {
  nombre: string
  /** Un código de estado por columna, o null si ese día no hay marca. */
  celdas: (string | null)[]
}

/**
 * Filas (personas) por columnas (días), cada cuadro del color de su estado. Muestra patrones que un total esconde:
 * quién falta siempre el lunes, qué semana se llenó de tardanzas.
 */
export function MatrizEstados({
  columnas,
  filas,
  estados,
}: {
  /** Las fechas de las columnas. */
  columnas: string[]
  filas: FilaMatriz[]
  estados: Record<string, { nombre: string; color: string }>
}) {
  const conteo = useMemo(() => {
    const c: Record<string, number> = {}
    for (const f of filas) for (const e of f.celdas) if (e) c[e] = (c[e] ?? 0) + 1
    return c
  }, [filas])
  const cadaN = columnas.length > 20 ? 5 : columnas.length > 10 ? 2 : 1

  return (
    <div className="space-y-3">
      <div
        className="grid items-center gap-[3px]"
        style={{ gridTemplateColumns: `minmax(6rem, 9rem) repeat(${columnas.length}, minmax(0, 1fr))` }}
      >
        <span />
        {columnas.map((c, i) => (
          <span key={c} className="text-center text-[10px] leading-none text-ink-soft">
            {i % cadaN === 0 ? Number(c.slice(8, 10)) : ''}
          </span>
        ))}

        {filas.map((f, fi) => (
          <div key={f.nombre + fi} className="contents">
            <span className="truncate pr-2 text-xs text-ink-muted" title={f.nombre}>
              {f.nombre}
            </span>
            {f.celdas.map((e, ci) => (
              <span
                key={ci}
                title={`${f.nombre} · ${diaLargo(columnas[ci])} · ${e ? estados[e]?.nombre : 'Sin marca'}`}
                className={cn('anim-celda h-4 rounded-[3px]', !e && 'bg-surface-alt')}
                style={{
                  background: e ? estados[e]?.color : undefined,
                  animationDelay: `${Math.min(ci * 14 + fi * 30, 650)}ms`,
                }}
              />
            ))}
          </div>
        ))}
      </div>

      <div className="flex flex-wrap gap-x-3 gap-y-1 text-[11px] text-ink-muted">
        {Object.entries(estados).map(([codigo, e]) => (
          <span key={codigo} className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-[3px]" style={{ background: e.color }} />
            {e.nombre}
            <span className="font-semibold text-ink tabular-nums">{conteo[codigo] ?? 0}</span>
          </span>
        ))}
      </div>
    </div>
  )
}

// ------------------------------------------------------------------ Cascada

export interface PasoCascada {
  nombre: string
  valor: number
  /** "total" se dibuja desde cero; "resta" y "suma" bajan o suben desde donde quedó el anterior. */
  tipo: 'total' | 'resta' | 'suma'
}

/**
 * De un total a otro, paso por paso: ventas menos costo es ganancia; sueldo menos descuentos es neto. Cada barra
 * flota donde terminó la anterior, así se ve qué se come más.
 */
export function Cascada({
  pasos,
  formato = compacto,
  alto = 220,
}: {
  pasos: PasoCascada[]
  formato?: (n: number) => string
  alto?: number
}) {
  // Dónde termina cada paso: el siguiente arranca ahí.
  const finales = pasos.reduce<number[]>((acc, p) => {
    const antes = acc.length ? acc[acc.length - 1] : 0
    return [...acc, p.tipo === 'total' ? p.valor : p.tipo === 'resta' ? antes - p.valor : antes + p.valor]
  }, [])
  const barras = pasos.map((p, i) => {
    const desde = p.tipo === 'total' ? 0 : i > 0 ? finales[i - 1] : 0
    const hasta = finales[i]
    return { ...p, bajo: Math.min(desde, hasta), arriba: Math.max(desde, hasta), final: hasta }
  })
  const min = Math.min(0, ...barras.map((b) => b.bajo))
  const max = Math.max(1, ...barras.map((b) => b.arriba))
  const rango = max - min || 1
  const y = (v: number) => ((v - min) / rango) * 100
  // Abajo los nombres; arriba, aire para la cifra de la barra más alta.
  const area = alto - 64

  return (
    <div style={{ height: alto }} className="flex flex-col">
      <div className="relative mt-5 flex items-stretch gap-2" style={{ height: area }}>
        {/* La línea del cero: con pérdida, lo que queda debajo se lee como negativo. */}
        <span className="absolute inset-x-0 border-t border-dashed border-line" style={{ bottom: `${y(0)}%` }} />
        {barras.map((b, i) => {
          const color =
            b.tipo === 'total'
              ? b.final < 0
                ? SEMAFORO.mal
                : PALETA[0]
              : b.tipo === 'resta'
                ? SEMAFORO.mal
                : SEMAFORO.bien
          return (
            <div key={b.nombre} className="relative min-w-0 flex-1">
              <span
                className="anim-barra absolute inset-x-[12%] rounded-md"
                style={{
                  bottom: `${y(b.bajo)}%`,
                  height: `max(2px, ${y(b.arriba) - y(b.bajo)}%)`,
                  background: color,
                  opacity: b.tipo === 'total' ? 1 : 0.85,
                  animationDelay: `${i * 110}ms`,
                }}
                title={`${b.nombre}: ${formato(b.tipo === 'resta' ? -b.valor : b.valor)}`}
              />
              <span
                className="anim-funde absolute inset-x-0 text-center text-[11px] font-semibold whitespace-nowrap text-ink tabular-nums"
                style={{ bottom: `calc(${y(b.arriba)}% + 3px)` }}
              >
                {b.tipo === 'resta' || (b.tipo === 'total' && b.final < 0) ? '−' : b.tipo === 'suma' ? '+' : ''}
                {formato(Math.abs(b.tipo === 'total' ? b.final : b.valor))}
              </span>
            </div>
          )
        })}
      </div>
      <div className="mt-2 flex gap-2">
        {barras.map((b) => (
          <span
            key={b.nombre}
            className="line-clamp-2 min-w-0 flex-1 text-center text-[11px] leading-tight text-ink-muted"
          >
            {b.nombre}
          </span>
        ))}
      </div>
    </div>
  )
}

// ------------------------------------------------------------------ Mosaico

export interface ItemMosaico {
  nombre: string
  valor: number
  color?: string
}

interface Rect {
  x: number
  y: number
  w: number
  h: number
}

/** Treemap "squarified": reparte el área en rectángulos lo más cuadrados posible, del mayor al menor. */
function cuadricular(valores: number[], caja: Rect): Rect[] {
  const total = valores.reduce((s, v) => s + v, 0)
  if (total <= 0) return valores.map(() => ({ x: 0, y: 0, w: 0, h: 0 }))
  const escala = (caja.w * caja.h) / total
  const areas = valores.map((v) => v * escala)
  const salida: Rect[] = []
  let libre = { ...caja }
  let i = 0

  const peor = (fila: number[], lado: number) => {
    const s = fila.reduce((a, b) => a + b, 0)
    const mx = Math.max(...fila)
    const mn = Math.min(...fila)
    return Math.max((lado * lado * mx) / (s * s), (s * s) / (lado * lado * mn))
  }

  while (i < areas.length) {
    const lado = Math.min(libre.w, libre.h)
    const fila = [areas[i]]
    let j = i + 1
    while (j < areas.length && peor([...fila, areas[j]], lado) <= peor(fila, lado)) fila.push(areas[j++])

    const suma = fila.reduce((a, b) => a + b, 0)
    if (libre.w >= libre.h) {
      const ancho = suma / libre.h
      let yy = libre.y
      for (const a of fila) {
        const h = a / ancho
        salida.push({ x: libre.x, y: yy, w: ancho, h })
        yy += h
      }
      libre = { x: libre.x + ancho, y: libre.y, w: libre.w - ancho, h: libre.h }
    } else {
      const altoFila = suma / libre.w
      let xx = libre.x
      for (const a of fila) {
        const w = a / altoFila
        salida.push({ x: xx, y: libre.y, w, h: altoFila })
        xx += w
      }
      libre = { x: libre.x, y: libre.y + altoFila, w: libre.w, h: libre.h - altoFila }
    }
    i = j
  }
  return salida
}

/**
 * Rectángulos del tamaño de cada parte: muestra cómo se reparte un total cuando hay muchas partes (categorías, rutas)
 * sin la ronda ilegible de una dona con diez porciones.
 */
export function Mosaico({
  items,
  formato = compacto,
  alto = 220,
}: {
  items: ItemMosaico[]
  formato?: (n: number) => string
  alto?: number
}) {
  const [ref, ancho] = useAncho<HTMLDivElement>()
  const orden = items.filter((i) => i.valor > 0).sort((a, b) => b.valor - a.valor)
  const total = orden.reduce((s, i) => s + i.valor, 0)
  const rects = cuadricular(
    orden.map((i) => i.valor),
    { x: 0, y: 0, w: ancho, h: alto },
  )

  return (
    <div ref={ref} className="relative w-full" style={{ height: alto }}>
      {orden.map((it, i) => {
        const r = rects[i]
        const color = it.color ?? PALETA[i % PALETA.length]
        const cabe = r.w > 64 && r.h > 34
        return (
          <div
            key={it.nombre}
            title={`${it.nombre}: ${formato(it.valor)} (${Math.round((it.valor / total) * 100)}%)`}
            className="anim-celda absolute p-[2px]"
            style={{ left: r.x, top: r.y, width: r.w, height: r.h, animationDelay: `${Math.min(i * 45, 500)}ms` }}
          >
            <div
              className="flex size-full flex-col justify-between overflow-hidden rounded-md p-2 text-white transition hover:brightness-110"
              style={{ background: color }}
            >
              {cabe && (
                <>
                  <span className="truncate text-xs leading-tight font-semibold">{it.nombre}</span>
                  <span className="text-sm leading-none font-extrabold tabular-nums">
                    {formato(it.valor)}
                    <span className="ml-1 text-[10px] font-semibold opacity-80">
                      {Math.round((it.valor / total) * 100)}%
                    </span>
                  </span>
                </>
              )}
            </div>
          </div>
        )
      })}
    </div>
  )
}

// ----------------------------------------------------------- Barras de meta

export interface ItemMeta {
  nombre: string
  valor: number
  /** A la derecha, en pequeño: "1,164 visitas". */
  detalle?: string
}

/**
 * Barras contra una meta (bullet chart): la raya oscura es la meta, la barra se pinta verde si la pasa, ámbar si va
 * por más de la mitad y rojo si no. Dice "quién cumple" sin tener que leer números.
 */
export function BarrasMeta({
  items,
  meta,
  maximo = 100,
  formato = (n) => `${Math.round(n)}%`,
}: {
  items: ItemMeta[]
  meta: number
  maximo?: number
  formato?: (n: number) => string
}) {
  const pos = (v: number) => `${Math.min(100, Math.max(0, (v / maximo) * 100))}%`

  return (
    <div className="space-y-2">
      {items.map((it, i) => (
        // Nombre y cifra arriba, la barra debajo a todo el ancho: así se lee igual en una tarjeta angosta.
        <div key={it.nombre} className="space-y-1">
          <div className="flex items-baseline justify-between gap-3">
            <span className="truncate text-xs text-ink-muted" title={it.nombre}>
              {it.nombre}
            </span>
            <span className="flex shrink-0 items-baseline gap-1.5">
              <span className="text-xs font-bold text-ink tabular-nums">{formato(it.valor)}</span>
              {it.detalle && <span className="text-[10px] text-ink-soft tabular-nums">{it.detalle}</span>}
            </span>
          </div>
          <span className="relative block h-2.5 rounded-full bg-surface-alt">
            <span
              className="anim-barra-h absolute inset-y-0 left-0 rounded-full"
              style={{
                width: pos(it.valor),
                minWidth: it.valor > 0 ? 6 : 0,
                background: colorMeta(it.valor, meta),
                animationDelay: `${Math.min(i * 60, 480)}ms`,
              }}
            />
            <span
              className="absolute -inset-y-1 w-0.5 rounded-full bg-ink/70"
              style={{ left: pos(meta) }}
              title={`Meta: ${formato(meta)}`}
            />
          </span>
        </div>
      ))}
      <p className="flex items-center gap-1.5 pt-1 text-[11px] text-ink-soft">
        <span className="inline-block h-3 w-0.5 rounded-full bg-ink/70" /> Meta: {formato(meta)}
      </p>
    </div>
  )
}
