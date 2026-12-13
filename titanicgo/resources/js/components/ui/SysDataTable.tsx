import { useCallback, useContext, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { DentroDeModal } from './contextoModal'
import { createPortal } from 'react-dom'
import type { ComponentType, ReactNode } from 'react'
import {
  ArrowDown,
  ArrowUp,
  ChevronLeft,
  ChevronRight,
  ChevronsUpDown,
  GripVertical,
  Search,
  X,
} from 'lucide-react'
import { FaTableColumns } from 'react-icons/fa6'
import { cn } from './cn'
import { claseBuscador } from './Input'
import { useDismiss } from './useDismiss'
import { instanteMs } from '../../lib/fechas'
import { FiltersButton } from './FiltersButton'
import { BotonHerramienta } from './BotonHerramienta'
import { describeFilter } from './dataTableFilters'
import type { DataTableFilter, FilterType, OperatorId } from './dataTableFilters'

/**
 * Tabla de listado con columnas movibles y ocultables, orden y busqueda por
 * columna, buscador general y filtros acumulables.
 *
 * Se pinta con el color de sistema activo (--sys-rgb y compañía, definidos en
 * styles/systems.css). Envuelve la tabla en un `data-sys="tms"` y cambia
 * entera de color; sin envolver hereda el azul del boton de login.
 *
 * Por defecto todo el trabajo (filtrar, ordenar, paginar) se hace en cliente
 * sobre `rows`, que es lo que sirve para un listado chico. Un listado grande
 * pasa `servidor`: ahí la tabla deja de recortar nada y solo avisa qué está
 * pidiendo, para que la vista traiga esa página del backend.
 */

/** Ancho fijo de la columna de acciones: no se redimensiona ni se reparte. */
const ACTIONS_WIDTH = 140
/** Ancho de la columna "#" con el número de fila. */
const NUMERO_WIDTH = 46

/**
 * Filas por pagina en TODO el sistema. Es una regla, no un default suelto:
 * los listados se ven iguales en todas las pantallas. Una vista solo deberia
 * pasar `pageSize` si tiene una razon de verdad para salirse de la regla.
 */
const PAGE_SIZE = 20

/**
 * Lo minimo que mide una columna sin ancho propio, en pixeles.
 *
 * Es lo que necesita una cabecera corta ("SUBTOTAL") con un importe debajo ("S/ 3000.00"). Menos
 * que esto y las dos se recortan a la vez.
 */
const MIN_COLUMNA = 120

export interface DataTableColumn<T> {
  key: string
  label: string
  align?: 'left' | 'right'
  sortable?: boolean
  searchable?: boolean
  filterable?: boolean
  /** Tipo de control que arma el panel de filtros para esta columna. */
  filterType?: FilterType
  /** Opciones del `<select>` cuando `filterType: 'select'`. */
  filterOptions?: { value: string; label: string }[]
  /** Lo que dice la opción vacía del `<select>` cuando no es "Todos" (por ejemplo, "Predeterminada"). */
  filterVacio?: string
  /**
   * No se pinta en la tabla, ni en las tarjetas, ni en el menú de columnas: solo existe en el
   * panel de Filtros. Es para el filtro que decide QUÉ se trae y no es un dato de cada fila —la
   * semana de la planilla, el cliente de un reporte agrupado por producto—.
   *
   * La tabla no filtra sus filas con él: lo aplica la vista al pedir los datos (con `onConsulta`).
   */
  soloFiltro?: boolean
  /** Escape hatch: valor a usar para buscar, ordenar y filtrar. */
  value?: (row: T) => string | number
  /**
   * Para una fila con VARIOS valores en la columna (una persona con varias rutas): el filtro
   * "es igual a" acierta si alguno coincide. Sin esto, un select solo encuentra la combinación exacta.
   */
  valores?: (row: T) => string[]
  render?: (row: T) => ReactNode

  /**
   * En la tarjeta del movil, la cabecera lleva su etiqueta encima.
   *
   * Por defecto no: en un listado la primera columna es el nombre de la cosa
   * —el cliente, el documento— y ponerle "Producto:" delante sobra. Hace
   * falta cuando la cabecera es un campo que se edita, porque ahi si es un
   * dato mas y el resto de la tarjeta si los rotula.
   */
  etiquetaEnTarjeta?: boolean

  /**
   * Ancho de arranque en pixeles. Sin esto todas las columnas se reparten el
   * espacio por igual, que sobra en las cortas —una equivalencia, un costo— y
   * falta en las largas. El usuario sigue pudiendo arrastrar el borde, y el
   * doble clic vuelve a este ancho.
   */
  width?: number
}

/** Lo que la tabla está pidiendo: el espejo de su estado, para mandarlo al backend. */
export interface ConsultaTabla {
  pagina: number
  porPagina: number
  buscar: string
  /** Columna por la que ordena, o null si no hay orden elegido. */
  orden: string | null
  sentido: 'asc' | 'desc' | null
  filtros: { columna: string; operador: string; valor: string; valorHasta?: string }[]
}

/**
 * Modo servidor: la tabla no filtra ni pagina en memoria, solo avisa qué
 * necesita. Se usa cuando el listado es grande y traerlo entero no tiene
 * sentido.
 */
export interface SysDataTableServidor {
  /** Cuántas filas hay en todo el listado ya filtrado, no en esta página. */
  total: number
  /** Se llama cada vez que cambia la búsqueda, un filtro, el orden o la página. */
  onConsulta: (consulta: ConsultaTabla) => void
  cargando?: boolean
}

export interface SysDataTableProps<T> {
  columns: DataTableColumn<T>[]
  rows: T[]
  /** Si se pasa, la tabla trabaja contra el backend en vez de en memoria. */
  servidor?: SysDataTableServidor
  /**
   * Avisa de la consulta actual SIN ceder el filtrado.
   *
   * Es para la tabla que filtra en memoria pero cuyo conjunto de datos depende
   * de un filtro — un rango de fechas que decide qué se trae. Así ese filtro
   * vive en el panel con los demás, en vez de en un bloque aparte encima de la
   * tabla, y la vista sigue sin tener que reimplementar búsqueda y orden.
   */
  onConsulta?: (consulta: ConsultaTabla) => void
  /**
   * Filtros con los que la tabla arranca, a la vista en el panel y como chip.
   *
   * Es para el filtro que la vista aplica igual aunque nadie lo toque —el
   * rango de fechas de hoy, por ejemplo—: sin esto los datos salían filtrados
   * pero el panel decía "sin filtros". Restablecer y quitar el chip vuelven a
   * estos, no a vacío.
   */
  filtrosIniciales?: Omit<DataTableFilter, 'id'>[]
  /**
   * Un filtro que se pide desde fuera de la tabla: una tarjeta de arriba con "Ver los 29". Cada vez que cambia
   * `vez` se pone en su columna, reemplazando el que hubiera ahí, y queda a la vista en el panel y como chip igual
   * que uno elegido a mano. Con `value` vacío la columna queda sin filtro.
   */
  filtroPedido?: { column: string; value: string; operator?: OperatorId; vez: number }
  /** Propiedad que identifica cada fila. */
  rowKey?: keyof T & string
  searchPlaceholder?: string
  empty?: string
  pageSize?: number
  /** Icono de la tarjeta en la vista movil. */
  cardIcon?: ComponentType<{ size?: number; className?: string; 'aria-hidden'?: boolean }>
  /** Columna de acciones en la tabla y botones de cada tarjeta en movil. */
  actions?: (row: T) => ReactNode
  /**
   * Ancho de la columna de Acciones, en px. El valor por defecto (140) alcanza
   * para 3-4 íconos; una vista con más botones por fila (ej. Ver, Historial,
   * Editar, Confirmar, Anular) necesita declarar uno mayor, o esos íconos
   * fuerzan un scroll horizontal aunque el resto de columnas sean pocas.
   */
  actionsWidth?: number
  /** Si se pasa, toda la fila (y la tarjeta en movil) queda clickeable. */
  onRowClick?: (row: T) => void
  /** Oculta el buscador general y los botones de filtros/columnas — para tablas chicas (ej. líneas de un documento) donde solo estorban. */
  toolbar?: boolean
  /**
   * Oculta el pie de "1–N de M · Por página" y los botones de página.
   *
   * Para una tabla que de verdad es chica y acotada —no una lista que se
   * filtra de un conjunto grande— ese pie no informa nada, solo repite el
   * conteo de filas que ya se ve a simple vista.
   */
  paginacion?: boolean
  /**
   * La tabla mide siempre lo mismo, haya una fila, veinte o ninguna: el cuerpo tiene alto fijo y, si hay más filas de
   * las que caben, se desplaza por dentro. Así la pantalla no salta ni se encoge al filtrar o cuando todavía hay poco
   * cargado. Por defecto aplica a los listados (con buscador y paginación); una tabla chica de un formulario, como las
   * líneas de un documento, sigue creciendo con su contenido.
   *
   * El alto es lo que quede de la ventana: la tabla llega casi hasta el pie de la pantalla, en un monitor grande y en uno
   * chico por igual. Dentro de una ventana emergente cae a un 55% de la altura.
   */
  alturaFija?: boolean
  /**
   * Muestra el Id de cada registro: una columna "#" al inicio de la tabla y, en el celular, en la esquina de cada
   * tarjeta (en el color del módulo). Es el mismo Id de la base de datos, no la posición en la lista. Por defecto sí.
   */
  numerar?: boolean
  className?: string
}

type Row = Record<string, unknown>

/** Lo que se le deja a la pantalla debajo del cuerpo de la tabla: el pie de paginación, el margen de la página y un respiro. */
const RESERVA_INFERIOR = 68

/** Una tabla de alto fijo nunca baja de aquí, por chica que sea la ventana. */
const ALTO_MINIMO_CUERPO = 140

/** Lo mínimo que tiene que quedar entre la paginación y la barra de navegación de abajo para ponerla a su costado. */
const SEPARACION_BARRA = 12

/**
 * Texto comparable de un valor: sin acentos y en minusculas, para que buscar
 * "razon" encuentre "Razón" y las mayusculas den igual.
 */
const asText = (value: unknown) =>
  (value == null ? '' : String(value))
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()

/**
 * Texto plano de lo que una columna pinta. Recorre elementos de React para
 * sacar su contenido legible, de modo que una celda con `render` siga siendo
 * buscable sin que la tabla que la usa tenga que declarar nada.
 */
function plainText(node: unknown, depth = 0): string {
  if (node == null || typeof node === 'boolean' || depth > 6) return ''
  if (typeof node === 'string' || typeof node === 'number') return String(node)
  if (Array.isArray(node)) return node.map((n) => plainText(n, depth + 1)).join(' ')

  const props = (node as { props?: Record<string, unknown> }).props
  if (!props) return ''

  // Los componentes propios suelen recibir su texto en `children`, `value` o
  // `label` (badges, tags de estado y similares).
  return [props.children, props.value, props.label]
    .map((p) => plainText(p, depth + 1))
    .filter(Boolean)
    .join(' ')
}

/** Propiedades habituales cuando una celda apunta a un objeto relacionado. */
const TEXT_KEYS = ['name', 'nombre', 'label', 'razon_social', 'descripcion', 'title', 'codigo']

/**
 * Valor de una celda para buscar, ordenar y filtrar. Se deduce sola:
 *
 *   1. `col.value(row)` si la columna lo declara (escape hatch opcional).
 *   2. el campo `row[col.key]`, si es un valor simple.
 *   3. la propiedad textual del objeto, si el campo es una relacion.
 *   4. lo que devuelva `render`, incluso si es JSX.
 *
 * Asi una columna calculada funciona sin configuracion extra.
 */
function cellValue<T>(col: DataTableColumn<T> | undefined, row: T): string | number {
  if (!col || !row) return ''
  if (col.value) return col.value(row)

  const raw = (row as Row)[col.key]

  if (raw !== null && raw !== undefined && typeof raw !== 'object') {
    return raw as string | number
  }

  if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
    const source = raw as Row
    const key = TEXT_KEYS.find((k) => typeof source[k] === 'string')
    if (key) return source[key] as string
  }

  // Ultimo recurso: lo que se ve en pantalla.
  if (col.render) {
    const painted = col.render(row)
    if (typeof painted === 'string' || typeof painted === 'number') return painted
    return plainText(painted)
  }

  return (raw as unknown as string | number) ?? ''
}

function matchesFilter<T>(row: T, filter: DataTableFilter, col?: DataTableColumn<T>) {
  const raw = cellValue(col ?? ({ key: filter.column, label: '' } as DataTableColumn<T>), row)
  const value = asText(raw)
  const term = asText(filter.value)

  switch (filter.operator) {
    case 'equals':
      if (col?.valores) return col.valores(row).some((v) => asText(v) === term)
      return value === term
    case 'between': {
      // Sin column.value() llega el texto del servidor: se lee como instante
      // (o como día suelto) y se compara contra los días LOCALES del filtro.
      // Antes Number() de ese texto daba NaN y el rango vaciaba la tabla.
      if (typeof raw === 'string') {
        const ms = raw ? instanteMs(raw) : Number.NaN
        const desdeLocal = filter.value ? new Date(`${filter.value}T00:00:00`).getTime() : -Infinity
        const hastaLocal = filter.valueTo
          ? new Date(`${filter.valueTo}T00:00:00`).getTime() + 86_400_000 - 1
          : Infinity
        return ms >= desdeLocal && ms <= hastaLocal
      }
      // Fecha, guardada como epoch por column.value(): el filtro llega como
      // fecha (yyyy-mm-dd) de un <input type="date">, así que "hasta" se
      // extiende al final de ese día para que incluya todo lo del dia elegido.
      const num = Number(raw)
      const desde = filter.value ? new Date(filter.value).getTime() : -Infinity
      const hasta = filter.valueTo ? new Date(filter.valueTo).getTime() + 86_400_000 - 1 : Infinity
      return num >= desde && num <= hasta
    }
    default:
      return value.includes(term)
  }
}

export function SysDataTable<T>({
  columns = [],
  rows = [],
  rowKey = 'id' as keyof T & string,
  searchPlaceholder = 'Buscar...',
  empty = 'No hay registros para mostrar.',
  pageSize = PAGE_SIZE,
  cardIcon: CardIcon,
  actions,
  actionsWidth: actionsWidthBase = ACTIONS_WIDTH,
  servidor,
  onConsulta,
  filtrosIniciales,
  filtroPedido,
  onRowClick,
  className,
  toolbar = true,
  paginacion = true,
  alturaFija: alturaFijaPedida,
  numerar = true,
}: SysDataTableProps<T>) {
  // Dentro de una ventana emergente la tabla crece con sus filas en vez de reservar un alto fijo (dejaba un hueco
  // vacío).
  const enModal = useContext(DentroDeModal)
  const alturaFija = alturaFijaPedida ?? (!enModal && toolbar && paginacion)
  // Las acciones son píldoras de color, más anchas que los íconos sueltos de antes: el ancho que pide cada pantalla se ensancha.
  const actionsWidth = Math.round(actionsWidthBase * 1.2)

  // Las de solo filtro no entran al orden: de él salen la tabla, la búsqueda, las tarjetas y el menú de columnas.
  const [order, setOrder] = useState<string[]>(() => columns.filter((c) => !c.soloFiltro).map((c) => c.key))
  const [hidden, setHidden] = useState<string[]>([])
  const [sort, setSort] = useState<{ key: string | null; dir: 'asc' | 'desc' | null }>({
    key: null,
    dir: null,
  })
  const [search, setSearch] = useState('')
  const [columnSearch, setColumnSearch] = useState<Record<string, string>>({})
  const [openSearch, setOpenSearch] = useState<string | null>(null)
  // Celda desde la que se abrio el buscador de columna: el popover se pinta en
  // un portal anclado a ella, porque la cabecera lleva overflow-hidden y ahi
  // dentro quedaria recortado.
  const [anchorSearch, setAnchorSearch] = useState<HTMLElement | null>(null)
  // Se fijan al montar: la vista suele pasarlos inline y cambiarían en cada render.
  const [iniciales] = useState<DataTableFilter[]>(() =>
    (filtrosIniciales ?? []).map((f) => ({ ...f, id: f.column })),
  )
  const [filters, setFilters] = useState<DataTableFilter[]>(iniciales)
  const inicialDe = (column: string) => iniciales.find((f) => f.column === column)
  const igual = (a: DataTableFilter, b?: DataTableFilter) =>
    !!b && a.operator === b.operator && a.value === b.value && (a.valueTo ?? '') === (b.valueTo ?? '')
  const enInicio = filters.length === iniciales.length && filters.every((f) => igual(f, inicialDe(f.column)))
  const vezPedida = filtroPedido?.vez
  // El pedido que ya estaba al montar no se repite: al volver a una pestaña la tabla se monta de nuevo, y volver a
  // poner el último filtro pedido revivía un chip que la persona ya había quitado.
  const vezAlMontar = useRef(vezPedida)
  useEffect(() => {
    if (!filtroPedido || vezPedida === vezAlMontar.current) return
    const { column, value, operator = 'equals' } = filtroPedido
    setFilters((prev) => [
      ...prev.filter((f) => f.column !== column),
      ...(value ? [{ id: column, column, operator, value }] : []),
    ])
    // Solo cuando se pide otra vez: el objeto llega nuevo en cada render de la vista.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [vezPedida])
  const [panel, setPanel] = useState<'columns' | 'filters' | null>(null)
  const [dragging, setDragging] = useState<string | null>(null)
  const [dragOver, setDragOver] = useState<string | null>(null)
  // anchos fijados por el usuario al arrastrar el borde de una cabecera
  const [widths, setWidths] = useState<Record<string, number>>({})
  const [resizingKey, setResizingKey] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  // Fijo: el pie ya no ofrece cambiarlo (no aportaba), cada vista declara el suyo.
  const perPage = pageSize

  const byKey = useMemo(
    () => Object.fromEntries(columns.map((c) => [c.key, c])) as Record<string, DataTableColumn<T>>,
    [columns],
  )

  // El orden se guarda en estado para poder arrastrar las cabeceras, pero
  // entonces hay que sincronizarlo cuando la vista agrega o quita columnas:
  // sin esto, una columna nueva nunca llegaria a pintarse.
  useEffect(() => {
    setOrder((prev) => {
      const vigentes = prev.filter((k) => k in byKey && !byKey[k].soloFiltro)
      const nuevas = columns
        .filter((c) => !c.soloFiltro)
        .map((c) => c.key)
        .filter((k) => !vigentes.includes(k))
      if (nuevas.length === 0 && vigentes.length === prev.length) return prev
      return [...vigentes, ...nuevas]
    })
  }, [columns, byKey])

  // Columnas en el orden elegido y sin las ocultas.
  const visible = useMemo(
    () => order.map((k) => byKey[k]).filter((c) => c && !hidden.includes(c.key)),
    [order, byKey, hidden],
  )

  const toggleSort = (key: string) =>
    setSort((prev) =>
      prev.key !== key
        ? { key, dir: 'asc' }
        : prev.dir === 'asc'
          ? { key, dir: 'desc' }
          : { key: null, dir: null },
    )

  const toggleColumn = (key: string) =>
    setHidden((prev) => (prev.includes(key) ? prev.filter((k) => k !== key) : [...prev, key]))

  const handleDrop = (targetKey: string) => {
    if (!dragging || dragging === targetKey) return
    setOrder((prev) => {
      const next = prev.filter((k) => k !== dragging)
      next.splice(next.indexOf(targetKey), 0, dragging)
      return next
    })
    setDragging(null)
    setDragOver(null)
  }

  const startResize = (e: React.MouseEvent<HTMLSpanElement>, key: string) => {
    e.preventDefault()
    e.stopPropagation()
    const th = e.currentTarget.closest('th')
    if (!th) return
    const startX = e.clientX
    const startWidth = th.getBoundingClientRect().width
    setResizingKey(key)
    document.body.style.userSelect = 'none'
    document.body.style.cursor = 'col-resize'

    const onMove = (ev: MouseEvent) =>
      setWidths((prev) => ({ ...prev, [key]: Math.max(90, startWidth + ev.clientX - startX) }))

    const onUp = () => {
      setResizingKey(null)
      document.body.style.userSelect = ''
      document.body.style.cursor = ''
      document.removeEventListener('mousemove', onMove)
      document.removeEventListener('mouseup', onUp)
    }

    document.addEventListener('mousemove', onMove)
    document.addEventListener('mouseup', onUp)
  }

  /** Doble clic en el borde: la columna vuelve a su ancho automatico. */
  const resetWidth = (key: string) =>
    setWidths((prev) => {
      const next = { ...prev }
      delete next[key]
      return next
    })

  const data = useMemo(() => {
    // En modo servidor las filas ya vienen buscadas, filtradas, ordenadas y
    // recortadas por el backend: volver a tocarlas acá filtraría la página
    // contra sí misma y escondería resultados que sí existen.
    if (servidor) return rows

    let result = rows

    // buscador general
    if (search.trim()) {
      const term = asText(search)
      result = result.filter((row) =>
        visible.some((col) => asText(cellValue(col, row)).includes(term)),
      )
    }

    // busqueda por columna
    for (const [key, term] of Object.entries(columnSearch)) {
      if (!term?.trim()) continue
      const col = byKey[key]
      result = result.filter((row) => asText(cellValue(col, row)).includes(asText(term)))
    }

    // filtros acumulados (los de solo filtro los resuelve la vista al traer los datos)
    for (const filter of filters) {
      if (byKey[filter.column]?.soloFiltro) continue
      result = result.filter((row) => matchesFilter(row, filter, byKey[filter.column]))
    }

    // orden
    if (sort.key) {
      const factor = sort.dir === 'desc' ? -1 : 1
      const col = byKey[sort.key]
      result = [...result].sort((a, b) => {
        const x = cellValue(col, a)
        const y = cellValue(col, b)
        if (typeof x === 'number' && typeof y === 'number') return (x - y) * factor
        return String(x ?? '').localeCompare(String(y ?? ''), 'es', { numeric: true }) * factor
      })
    }

    return result
  }, [rows, search, columnSearch, filters, sort, visible, byKey, servidor])

  const enServidor = servidor !== undefined

  // Cualquier cambio en el filtrado devuelve el listado a la primera pagina.
  //
  // `rows` entra en la lista solo en modo cliente: contra el servidor las
  // filas cambian justamente PORQUE se pidio otra pagina, asi que volver a la
  // primera dispararia otra peticion y se quedaria dando vueltas.
  useEffect(() => {
    irAlFondoRef.current = false
    setPage(1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [perPage, search, columnSearch, filters, sort, ...(enServidor ? [] : [rows])])

  /*
   * Lo que la tabla necesita del backend.
   *
   * Escribir espera 300ms, para no disparar una peticion por tecla. Todo lo
   * demas — cambiar de pagina, ordenar, filtrar — sale al instante: son
   * acciones de un clic, y hacerlas esperar da la sensacion de que el clic no
   * registro. Con el retardo parejo pasaba justo eso: el usuario volvia a
   * hacer clic, la pagina avanzaba dos veces y la peticion intermedia se
   * cancelaba, asi que parecia que el listado se saltaba una pagina.
   *
   * `onConsulta` se guarda en una ref y NO entra en las dependencias: la vista
   * normalmente la pasa como funcion inline, que cambia en cada render — si
   * estuviera en la lista, el efecto se repetiria sin parar.
   */
  const onConsultaRef = useRef(servidor?.onConsulta ?? onConsulta)
  onConsultaRef.current = servidor?.onConsulta ?? onConsulta

  // Firma de lo que se escribe a mano, para distinguirlo de un clic.
  const textoRef = useRef<string | null>(null)

  useEffect(() => {
    if (!enServidor && !onConsulta) return

    const pedir = () =>
      onConsultaRef.current?.({
        pagina: page,
        porPagina: perPage,
        buscar: search.trim(),
        orden: sort.key,
        sentido: sort.dir,
        filtros: [
          ...filters.map((f) => ({
            columna: f.column,
            operador: f.operator,
            valor: f.value ?? '',
            valorHasta: f.valueTo,
          })),
          // La busqueda por columna es un filtro mas, solo que escrito desde
          // la cabecera en vez del panel de filtros.
          ...Object.entries(columnSearch)
            .filter(([, texto]) => texto?.trim())
            .map(([columna, texto]) => ({
              columna,
              operador: 'contains',
              valor: texto.trim(),
            })),
        ],
      })

    // Solo se espera cuando lo que cambio fue texto tecleado.
    const texto = `${search}|${JSON.stringify(columnSearch)}`
    const tecleo = textoRef.current !== null && textoRef.current !== texto
    textoRef.current = texto

    const id = setTimeout(pedir, tecleo ? 300 : 0)
    return () => clearTimeout(id)
  }, [enServidor, onConsulta, page, perPage, search, columnSearch, filters, sort])

  // Contra el servidor el total lo dice el backend, y las filas que llegaron
  // YA son la pagina: recortarlas otra vez dejaria la tabla vacia.
  const total = enServidor ? servidor.total : data.length
  const pageCount = Math.max(1, Math.ceil(total / perPage))
  const from = (page - 1) * perPage
  /*
   * El número de la columna "#" y de la esquina de la tarjeta: el Id del registro en la base (CP-0001 es el 1, CP-0014
   * el 14), igual que en la tabla de la base de datos. No la posición en la lista: esa cambiaba al ordenar o filtrar,
   * y CP-0014 salía como "1" por ser el más nuevo. Solo si la fila no tiene un Id numérico se cae a la posición.
   */
  const numeroDe = (row: T, i: number) => {
    const id = (row as Row)[rowKey]
    return typeof id === 'number' ? id : from + i + 1
  }
  const pageRows = useMemo(
    // Sin pie de paginación no hay como pasar de página: recortar dejaria
    // filas invisibles sin aviso, asi que sin `paginacion` se muestran todas.
    () => (enServidor || !paginacion ? data : data.slice(from, from + perPage)),
    [enServidor, paginacion, data, from, perPage],
  )

  const headRef = useRef<HTMLDivElement>(null)
  const bodyRef = useRef<HTMLDivElement>(null)
  const pieRef = useRef<HTMLDivElement>(null)

  /** Al retroceder se cae al final de la pagina anterior, no a su principio. */
  const irAlFondoRef = useRef(false)


  /*
   * La cabecera va fuera del area con scroll, para que la barra aparezca solo
   * junto a las filas. Ambas tablas usan `table-layout: fixed` con los mismos
   * anchos declarados, asi que quedan alineadas sin medir nada del DOM.
   *
   * El ancho de la barra se descuenta a la tabla de la cabecera; ese hueco lo
   * cubre el fondo de su contenedor, que lleva el mismo degradado, de modo que
   * la franja de color llega hasta el borde sin dejar blanco.
   */
  const [scrollbar, setScrollbar] = useState(0)

  /*
   * La columna de Acciones se queda fija a la derecha (sticky): con muchas columnas la tabla se desplaza de
   * lado, y los botones no deben irse con ella. La sombra que la separa solo se pinta cuando hay filas
   * tapadas por debajo, y entra y sale con una transicion para que no parpadee al desplazar.
   */
  const [sombra, setSombra] = useState(false)

  const medirSombra = useCallback((el: HTMLDivElement) => {
    setSombra(el.scrollWidth - el.clientWidth - el.scrollLeft > 1)
  }, [])

  /*
   * Alto fijo que llena la pantalla.
   *
   * El cuerpo ocupa todo lo que queda de la ventana desde donde empieza hasta el pie de paginación: en un monitor
   * grande cubre casi toda la pantalla y en un portátil se ajusta a lo que hay, siempre con el mismo criterio. Se
   * mide donde está de verdad (no se adivina un porcentaje) para que sirva igual con o sin tarjetas de resumen,
   * avisos o notas arriba, y se vuelve a medir al cambiar el tamaño de la ventana o crecer la página.
   *
   * Dentro de una ventana emergente no se aplica: ahí manda el alto de la ventana y se cae al 55% de siempre.
   */
  const [altoCuerpo, setAltoCuerpo] = useState<number | null>(null)
  /*
   * Con la barra de navegación abajo, <main> le deja todo su alto debajo para que nada quede tapado. Pero si la
   * paginación (que va a la derecha) entra al costado de la barra, no hace falta subirla encima: baja hasta la altura
   * de la barra (margen negativo sobre ese hueco) y la tabla se queda con ese alto. Se decide midiendo, no por ancho de
   * pantalla: depende de cuánto mide la barra (con un grupo desplegado crece) y la paginación (más páginas, más ancha).
   */
  const [pieBajado, setPieBajado] = useState(0)
  useLayoutEffect(() => {
    if (!alturaFija) return
    const el = bodyRef.current
    if (!el) return

    const calcular = () => {
      const caja = el.getBoundingClientRect()
      // Oculta (vista móvil de tarjetas): no hay nada que medir.
      if (caja.width === 0 || el.closest('[role="dialog"]')) {
        setAltoCuerpo(null)
        return
      }
      // Lo que va debajo del cuerpo (el pie de paginación, lo que la vista ponga después y el margen de la página) se
      // MIDE: con una reserva fija, un pie más alto que ella dejaba la página unos píxeles más alta que la ventana y
      // salía la barra de desplazamiento de la página. El fondo del contenido es el del último bloque de <main> (main
      // se estira hasta el pie de la ventana; sus hijos no) más su margen inferior.
      // Con pestañas de trabajo, <main> tiene un panel por pestaña (los ocultos miden 0): se mira el de esta tabla.
      const main = el.closest('main')
      const ultimo = (el.closest('[role="tabpanel"]') ?? main)?.lastElementChild
      const debajo =
        main && ultimo
          ? ultimo.getBoundingClientRect().bottom -
            caja.bottom +
            (parseFloat(getComputedStyle(ultimo).marginBottom) || 0) +
            (parseFloat(getComputedStyle(main).paddingBottom) || 0)
          : RESERVA_INFERIOR

      // ¿Entra la paginación al costado de la barra de abajo? Solo si es lo último de la página (si la vista pone algo
      // después, bajarla lo taparía). Bajada o no, el último bloque termina donde ella: el margen negativo no lo encoge
      // (lo absorbe <main>), así que `debajo` mide lo mismo en los dos casos y no hay que descontar nada.
      const barra = document.querySelector<HTMLElement>('[data-barra-inferior]')
      const pie = pieRef.current
      const botones = pie?.querySelector('nav')
      let bajar = 0
      if (barra && pie && botones && main && ultimo) {
        const esLoUltimo = Math.abs(pie.getBoundingClientRect().bottom - ultimo.getBoundingClientRect().bottom) < 2
        const alCostado = botones.getBoundingClientRect().left > barra.getBoundingClientRect().right + SEPARACION_BARRA
        // Queda con el mismo margen inferior que el resto de páginas (el pb-4 de <main>).
        if (esLoUltimo && alCostado) bajar = Math.max(0, (parseFloat(getComputedStyle(main).paddingBottom) || 0) - 16)
        // El hueco que gana (o pierde) va al cuerpo de la tabla.
        setPieBajado((actual) => (actual === bajar ? actual : bajar))
        const alto = Math.max(
          ALTO_MINIMO_CUERPO,
          Math.floor(window.innerHeight - caja.top - window.scrollY - debajo - 1 + bajar),
        )
        setAltoCuerpo((actual) => (actual === alto ? actual : alto))
        return
      }
      setPieBajado(0)

      const alto = Math.max(ALTO_MINIMO_CUERPO, Math.floor(window.innerHeight - caja.top - window.scrollY - debajo - 1))
      setAltoCuerpo((actual) => (actual === alto ? actual : alto))
    }

    calcular()
    window.addEventListener('resize', calcular)
    // La página crece o se encoge cuando llegan las tarjetas de resumen o un aviso: ahí se vuelve a medir. Se mira
    // también el panel de la pestaña: <main> mide al menos la pantalla, así que si la vista pierde sus tarjetas (al
    // pasar de "Semana" a "Historial" la tabla se reutiliza) el body no cambia, pero el panel sí.
    const observador = new ResizeObserver(calcular)
    observador.observe(document.body)
    const panel = el.closest('[role="tabpanel"]')
    if (panel) observador.observe(panel)
    // La barra de abajo crece al desplegar un grupo, y la paginación con la cantidad de páginas: cambia si entra al costado.
    const barra = document.querySelector('[data-barra-inferior]')
    if (barra) observador.observe(barra)
    const botones = pieRef.current?.querySelector('nav')
    if (botones) observador.observe(botones)
    return () => {
      window.removeEventListener('resize', calcular)
      observador.disconnect()
    }
  }, [alturaFija, pageRows.length, pageCount])

  useEffect(() => {
    const el = bodyRef.current
    if (!el) return

    const medir = () => {
      setScrollbar(el.offsetWidth - el.clientWidth)
      medirSombra(el)
    }
    medir()

    // El contenedor cambia con la ventana; la tabla, cuando cambian los anchos de las columnas.
    const ro = new ResizeObserver(medir)
    ro.observe(el)
    if (el.firstElementChild) ro.observe(el.firstElementChild)
    return () => ro.disconnect()
  }, [medirSombra])

  // Anchos de columna: los arrastrados mandan; el resto se reparte por igual.
  /*
   * El reparto del ancho.
   *
   * Las columnas automaticas se reparten lo que queda DESPUES de descontar la
   * de Acciones. Antes se repartian el 100% y la de Acciones se sumaba encima
   * en pixeles, asi que la tabla medía siempre mas que su contenedor y
   * aparecia un scroll horizontal aunque hubiera cuatro columnas.
   */
  /*
   * El ancho MINIMO que puede tener la tabla.
   *
   * Con `table-fixed` y anchos en porcentaje, un contenedor angosto —una pantalla de 1024px, o
   * esta misma tabla dentro de un formulario que comparte la fila con el panel de resumen—
   * repartia lo poco que habia entre TODAS las columnas: la cabecera quedaba en "P. | C. | S." y
   * las celdas en "S...". Por debajo de este minimo la tabla ya no se encoge, se desplaza de lado:
   * asi lo que no entra queda fuera de vista un momento, en vez de ilegible siempre.
   */
  const minTabla = useMemo(() => {
    const suma = visible.reduce(
      (total, col) => total + (widths[col.key] ?? col.width ?? MIN_COLUMNA),
      0,
    )
    return suma + (actions ? actionsWidth : 0) + (numerar ? NUMERO_WIDTH : 0)
  }, [visible, widths, actions, actionsWidth, numerar])

  const colTemplate = useMemo(() => {
    // Las que tienen ancho propio —fijado en la columna o arrastrado por el
    // usuario— salen del reparto: lo que ocupan se descuenta antes de dividir
    // el resto entre las que quedan.
    const fijas = visible.map((col) => widths[col.key] ?? col.width ?? null)
    const px = fijas.reduce<number>((suma, ancho) => suma + (ancho ?? 0), 0)
    const sueltas = fijas.filter((ancho) => ancho === null).length

    const reservado = `${px + (actions ? actionsWidth : 0) + (numerar ? NUMERO_WIDTH : 0)}px`
    const auto = `calc((100% - ${reservado}) / ${Math.max(1, sueltas)})`
    const cols: (string | number)[] = fijas.map((ancho) => ancho ?? auto)
    if (numerar) cols.unshift(NUMERO_WIDTH)
    if (actions) cols.push(actionsWidth)
    return cols
  }, [visible, widths, actions, actionsWidth, numerar])

  /*
   * Paginacion con la rueda: al fondo se avanza, al tope se retrocede.
   *
   * Va colgada de `wheel` y NO de `scroll`, por dos razones:
   *
   *   1. `scroll` no sabe hacia donde iba el usuario, solo donde quedo. Un
   *      gesto hacia ARRIBA que empieza con el contenedor tocando el fondo
   *      dispara un evento "estoy en el fondo" y avanzaba de pagina, justo lo
   *      contrario de lo que se pedia.
   *
   *   2. En el tope, girar hacia arriba no genera ningun `scroll` — no hay
   *      nada que desplazar — asi que la vuelta atras era imposible de
   *      detectar. `wheel` llega igual, con o sin desplazamiento.
   *
   * El freno es por tiempo porque un golpe de rueda dispara decenas de
   * eventos: sin el, cada uno sumaba una pagina y bajar una vez saltaba de la
   * 1 a la 3, y el siguiente golpe a la 5.
   */
  const ultimoSaltoRef = useRef(0)

  const saltarPagina = (delta: 1 | -1) => {
    ultimoSaltoRef.current = performance.now()
    irAlFondoRef.current = delta === -1
    setPage((p) => Math.min(pageCount, Math.max(1, p + delta)))
  }

  /** La cabecera sigue el desplazamiento horizontal de las filas. */
  const onBodyScroll = (e: React.UIEvent<HTMLDivElement>) => {
    if (headRef.current) headRef.current.scrollLeft = e.currentTarget.scrollLeft
    medirSombra(e.currentTarget)
  }

  const onBodyWheel = (e: React.WheelEvent<HTMLDivElement>) => {
    const el = e.currentTarget

    // Un salto por gesto: los eventos que siguen al primero se ignoran.
    if (performance.now() - ultimoSaltoRef.current < 500) return

    // Si las filas entran sin desbordar (la última página, o una pantalla alta) se está en el tope y en el fondo a la
    // vez: manda el sentido de la rueda. Antes ahí no se paginaba y desde la última página no se podía volver subiendo.
    const sinDesborde = el.scrollHeight <= el.clientHeight + 4
    const alFondo = sinDesborde || el.scrollTop + el.clientHeight >= el.scrollHeight - 4
    const alTope = sinDesborde || el.scrollTop <= 4

    if (e.deltaY > 0 && alFondo && page < pageCount) saltarPagina(1)
    else if (e.deltaY < 0 && alTope && page > 1) saltarPagina(-1)
  }

  /** Ir a una pagina desde los botones: siempre se aterriza en la primera fila. */
  const irAPagina = (n: number) => {
    irAlFondoRef.current = false
    setPage(Math.min(pageCount, Math.max(1, n)))
  }

  /*
   * Donde queda la vista al cambiar de pagina: al avanzar, en la primera
   * fila; al retroceder, en la ultima — para que leer hacia atras sea
   * continuo y no haya que bajar de nuevo hasta el final.
   *
   * Depende tambien de las filas visibles porque contra el servidor la pagina
   * cambia ANTES de que lleguen los datos: si solo mirara `page`, colocaria la
   * vista sobre el contenido viejo y la fila nueva apareceria en otro lugar.
   *
   * La bandera no se limpia aca a proposito: la fija quien provoca el cambio
   * (la rueda o los botones), asi las dos fases de una misma vuelta atras la
   * ven igual.
   */
  useEffect(() => {
    const el = bodyRef.current
    if (!el) return

    el.scrollTop = irAlFondoRef.current ? el.scrollHeight : 0
  }, [page, pageRows])

  const activeColumnSearches = Object.values(columnSearch).filter((v) => v?.trim()).length

  return (
    <div className={className}>
      {toolbar && (
        <>
          {/*
            Barra de herramientas, suelta, sin tarjeta que la envuelva. Los
            filtros activos van a la izquierda en la MISMA fila del buscador:
            en una fila propia gastaban una altura entera para dos chips. En el
            celular no entran al lado del buscador y bajan a su propia línea.
          */}
          <div className="mb-2 flex flex-wrap items-center justify-end gap-2">
            {(filters.length > 0 || activeColumnSearches > 0) && (
              <div className="order-last flex w-full min-w-0 flex-wrap items-center gap-1.5 sm:order-none sm:w-auto sm:flex-1">
                {filters.map((f) => (
                  <span
                    key={f.id}
                    className="inline-flex animate-[fadeIn_150ms_ease-out] items-center gap-1.5 rounded-full border border-[rgb(var(--sys-rgb)/0.3)] bg-[rgb(var(--sys-rgb)/0.1)] py-1 pr-1.5 pl-2.5 text-[11px] text-[rgb(var(--sys-ink-rgb))]"
                  >
                    <span className="font-medium">{byKey[f.column]?.label}</span>
                    <span>{describeFilter(f, byKey[f.column]?.filterOptions)}</span>
                    {/* El de inicio no se quita: quitarlo volvería a él mismo. */}
                    {!igual(f, inicialDe(f.column)) && (
                      <button
                        type="button"
                        onClick={() => {
                          const inicial = inicialDe(f.column)
                          setFilters((prev) =>
                            inicial ? prev.map((x) => (x.id === f.id ? inicial : x)) : prev.filter((x) => x.id !== f.id),
                          )
                        }}
                        aria-label="Quitar filtro"
                        className="rounded-full p-0.5 transition-colors hover:bg-[rgb(var(--sys-rgb)/0.2)]"
                      >
                        <X size={11} />
                      </button>
                    )}
                  </span>
                ))}

                {Object.entries(columnSearch)
                  .filter(([, v]) => v?.trim())
                  .map(([key, value]) => (
                    <span
                      key={key}
                      className="inline-flex items-center gap-1.5 rounded-full border border-zinc-200 bg-surface py-1 pr-1.5 pl-2.5 text-[11px] text-zinc-600"
                    >
                      <Search size={10} />
                      <span className="font-medium">{byKey[key]?.label}</span>
                      <span>{value}</span>
                      <button
                        type="button"
                        onClick={() => setColumnSearch((prev) => ({ ...prev, [key]: '' }))}
                        aria-label="Quitar busqueda de columna"
                        className="rounded-full p-0.5 transition-colors hover:bg-zinc-100"
                      >
                        <X size={11} />
                      </button>
                    </span>
                  ))}

                {(!enInicio || activeColumnSearches > 0) && (
                  <button
                    type="button"
                    onClick={() => {
                      setFilters(iniciales)
                      setColumnSearch({})
                    }}
                    className="ml-1 text-[11px] font-medium text-zinc-500 transition-colors hover:text-zinc-800"
                  >
                    Limpiar todo
                  </button>
                )}
              </div>
            )}

            <div className="relative min-w-0 flex-1 sm:max-w-xs sm:flex-none sm:basis-80">
              <Search
                size={15}
                className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[rgb(var(--sys-rgb))]"
              />
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder={searchPlaceholder}
                className={cn(
                  'w-full rounded-lg py-2 pr-8 pl-9 text-sm text-zinc-900 outline-none placeholder:text-zinc-400',
                  claseBuscador('propio'),
                )}
              />
              {search && (
                <button
                  type="button"
                  onClick={() => setSearch('')}
                  aria-label="Limpiar busqueda"
                  className="absolute top-1/2 right-2.5 -translate-y-1/2 text-zinc-400 transition-colors hover:text-zinc-700"
                >
                  <X size={14} />
                </button>
              )}
            </div>

            {/* iconos junto al buscador, en el extremo derecho */}
            <div className="flex items-center gap-2">
              <FiltersButton
                columns={columns}
                filters={filters}
                setFilters={setFilters}
                iniciales={iniciales}
                open={panel === 'filters'}
                onToggle={() => setPanel((p) => (p === 'filters' ? null : 'filters'))}
                onClose={() => setPanel(null)}
              />

              <ColumnsButton
                order={order}
                byKey={byKey}
                hidden={hidden}
                onToggle={toggleColumn}
                onShowAll={() => setHidden([])}
                open={panel === 'columns'}
                onOpen={() => setPanel((p) => (p === 'columns' ? null : 'columns'))}
                onClose={() => setPanel(null)}
              />
            </div>
          </div>
        </>
      )}

      {/* tabla */}
      <div className="hidden overflow-hidden rounded-lg shadow-sm ring-1 ring-zinc-200 sm:block">
        {/* el degradado va en el contenedor: cubre tambien el hueco que deja
            la barra de scroll, asi la franja llega hasta el borde */}
        <div className="relative">
        <div
          ref={headRef}
          className="overflow-hidden bg-linear-to-br from-[rgb(var(--sys-rgb))] to-[rgb(var(--sys-dark-rgb))]"
        >
          <table
            className="border-collapse text-sm"
            style={{ tableLayout: 'fixed', width: `calc(100% - ${scrollbar}px)`, minWidth: minTabla }}
          >
            <colgroup>
              {colTemplate.map((w, i) => (
                <col key={i} style={{ width: w }} />
              ))}
            </colgroup>

            <thead>
              <tr className="text-[var(--sys-on)]">
                {numerar && (
                  <th
                    scope="col"
                    className="px-2 py-1.5 text-center text-[11px] font-semibold tracking-wider uppercase"
                  >
                    #
                  </th>
                )}
                {visible.map((col) => {
                  const isSorted = sort.key === col.key
                  const isDragged = dragging === col.key
                  const isTarget = dragOver === col.key && dragging !== col.key

                  return (
                    <th
                      key={col.key}
                      scope="col"
                      draggable={resizingKey === null}
                      onDragStart={() => setDragging(col.key)}
                      onDragEnd={() => {
                        setDragging(null)
                        setDragOver(null)
                      }}
                      onDragOver={(e) => {
                        e.preventDefault()
                        setDragOver(col.key)
                      }}
                      onDrop={() => handleDrop(col.key)}
                      className={cn(
                        'group relative overflow-hidden px-3 py-1.5',
                        // sin transicion mientras se arrastra el borde: debe seguir al cursor
                        resizingKey === col.key
                          ? 'select-none'
                          : 'transition-[width,background-color,opacity] duration-200',
                        isDragged && 'opacity-40',
                        isTarget && 'bg-[rgb(var(--sys-on-rgb)/0.15)]',
                      )}
                    >
                      {isTarget && (
                        <span className="absolute inset-y-0 left-0 w-0.5 bg-[var(--sys-on)]" />
                      )}

                      <div
                        className={cn(
                          'flex min-w-0 items-center gap-1',
                          col.align === 'right' && 'justify-end',
                        )}
                      >
                        {/*
                          Los controles se esconden cuando la columna es angosta
                          y vuelven al pasar el mouse: antes se desbordaban sobre
                          la columna vecina. Los que estan en uso (orden activo o
                          busqueda escrita) se quedan siempre visibles.
                        */}
                        <GripVertical
                          size={13}
                          className="hidden shrink-0 cursor-grab text-[var(--sys-on)] opacity-40 transition-opacity group-hover:inline-block hover:opacity-100 active:cursor-grabbing"
                          aria-hidden="true"
                        />

                        <span className="min-w-0 truncate text-[11px] font-semibold tracking-wider uppercase">
                          {col.label}
                        </span>

                        {col.sortable !== false && (
                          <button
                            type="button"
                            onClick={() => toggleSort(col.key)}
                            aria-label={`Ordenar por ${col.label}`}
                            className={cn(
                              'shrink-0 rounded p-0.5 text-[var(--sys-on)] transition-opacity hover:opacity-100',
                              isSorted ? 'opacity-100' : 'hidden opacity-50 group-hover:block',
                            )}
                          >
                            {isSorted && sort.dir === 'asc' ? (
                              <ArrowUp size={13} />
                            ) : isSorted ? (
                              <ArrowDown size={13} />
                            ) : (
                              <ChevronsUpDown size={13} />
                            )}
                          </button>
                        )}

                        {col.searchable !== false && (
                          <button
                            type="button"
                            onClick={(e) => {
                              const th = e.currentTarget.closest('th') as HTMLElement | null
                              setAnchorSearch(th)
                              setOpenSearch((k) => (k === col.key ? null : col.key))
                            }}
                            aria-label={`Buscar en ${col.label}`}
                            className={cn(
                              'shrink-0 rounded p-0.5 text-[var(--sys-on)] transition-opacity hover:opacity-100',
                              columnSearch[col.key]?.trim()
                                ? 'opacity-100'
                                : 'hidden opacity-50 group-hover:block',
                            )}
                          >
                            <Search size={13} />
                          </button>
                        )}
                      </div>

                      {/* tirador para agrandar o reducir la columna */}
                      <span
                        role="separator"
                        aria-orientation="vertical"
                        aria-label={`Redimensionar ${col.label}`}
                        onMouseDown={(e) => startResize(e, col.key)}
                        onDoubleClick={() => resetWidth(col.key)}
                        onDragStart={(e) => e.preventDefault()}
                        className={cn(
                          'absolute top-0 right-0 z-10 flex h-full w-2 cursor-col-resize items-center justify-center',
                          'after:h-1/2 after:w-0.5 after:rounded-full after:bg-[var(--sys-on)] after:transition-opacity',
                          resizingKey === col.key
                            ? 'after:opacity-100'
                            : 'after:opacity-40 hover:after:opacity-100',
                        )}
                      />

                    </th>
                  )
                })}

                {/* columna fija: no se mueve, no se oculta ni se ordena */}
                {actions && (
                  <th
                    scope="col"
                    // Fija a la derecha, a la altura de las filas: la cabecera ocupa todo el ancho y el
                    // cuerpo pierde el de su barra vertical, de ahi el desplazamiento.
                    style={{ right: scrollbar }}
                    className={cn(
                      'sticky z-20 bg-[rgb(var(--sys-dark-rgb))] px-3 py-1.5 text-center text-[11px] font-semibold tracking-wider whitespace-nowrap uppercase',
                      'transition-shadow duration-300',
                      sombra && 'shadow-[-6px_0_8px_-4px_rgba(0,0,0,0.35)]',
                    )}
                  >
                    Acciones
                  </th>
                )}
              </tr>
            </thead>
          </table>
        </div>
        {/*
          Tapa el hueco de la barra vertical. Con la tabla desplazada de lado, la cabecera es más ancha que la vista y
          en ese hueco (a la derecha de Acciones, que se fija antes de él) asomaba el texto de la columna de atrás.
          Va fuera del contenedor que se desplaza para quedarse quieta en el borde.
        */}
        {scrollbar > 0 && (
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-y-0 right-0 z-30 bg-[rgb(var(--sys-dark-rgb))]"
            style={{ width: scrollbar }}
          />
        )}
        </div>

        {/*
          solo las filas se desplazan: la barra queda por debajo de la cabecera. Con alto fijo el lugar de la barra
          vertical se reserva siempre (scrollbar-gutter), aunque las filas entren (última página, pantalla grande): sin
          eso aparecía y desaparecía al cambiar de página y la tabla se movía de ancho. Se reserva el lugar y no la barra
          (overflow-y-scroll): con las filas entrando, esa pintaba un carril vacío con sus flechas y parecía rota.
        */}
        <div
          ref={bodyRef}
          onScroll={onBodyScroll}
          onWheel={onBodyWheel}
          className={cn(
            alturaFija ? 'overflow-auto [scrollbar-gutter:stable]' : 'overflow-auto',
            alturaFija ? 'min-h-[140px] bg-surface' : 'max-h-[55vh]',
            alturaFija && altoCuerpo === null && 'h-[55vh]',
          )}
          style={alturaFija && altoCuerpo !== null ? { height: altoCuerpo } : undefined}
        >
          <table
            className={cn(
              'w-full border-collapse bg-surface text-sm',
              // Sin filas, el aviso queda en el medio del espacio fijo y no pegado arriba.
              alturaFija && pageRows.length === 0 && 'h-full',
            )}
            style={{ tableLayout: 'fixed', minWidth: minTabla }}
          >
            <colgroup>
              {colTemplate.map((w, i) => (
                <col key={i} style={{ width: w }} />
              ))}
            </colgroup>

            <tbody>
              {pageRows.length === 0 ? (
                <tr>
                  <td
                    colSpan={(visible.length || 1) + (actions ? 1 : 0) + (numerar ? 1 : 0)}
                    className="px-4 py-12 text-center text-sm text-zinc-500"
                  >
                    {empty}
                  </td>
                </tr>
              ) : (
                pageRows.map((row, i) => (
                  <tr
                    key={String((row as Row)[rowKey])}
                    onClick={onRowClick ? () => onRowClick(row) : undefined}
                    className={cn(
                      'group/fila border-b border-zinc-100 transition-colors last:border-b-0 hover:bg-[rgb(var(--sys-rgb)/0.05)]',
                      onRowClick && 'cursor-pointer',
                    )}
                  >
                    {numerar && (
                      <td className="px-2 py-1 text-center text-xs font-semibold text-[rgb(var(--sys-ink-rgb))] tabular-nums">
                        {numeroDe(row, i)}
                      </td>
                    )}
                    {visible.map((col) => (
                      <td
                        key={col.key}
                        className={cn(
                          // con `table-fixed` el contenido no puede ensanchar la
                          // columna: lo que no cabe se recorta
                          'truncate px-3 py-1 text-zinc-700',
                          col.align === 'right' && 'text-right tabular-nums',
                        )}
                      >
                        {col.render ? col.render(row) : (((row as Row)[col.key] as ReactNode) ?? null)}
                      </td>
                    ))}

                    {actions && (
                      <td
                        className={cn(
                          // Opaca para tapar lo que pasa por debajo; el tinte del hover se superpone con un degradado
                          // de un solo color, porque un fondo translucido dejaria ver las celdas.
                          'sticky right-0 z-10 bg-surface px-3 py-1 whitespace-nowrap',
                          'transition-[box-shadow,background-image] duration-300',
                          'group-hover/fila:bg-[linear-gradient(rgb(var(--sys-rgb)/0.05),rgb(var(--sys-rgb)/0.05))]',
                          sombra && 'shadow-[-6px_0_8px_-4px_rgba(0,0,0,0.12)]',
                        )}
                      >
                        <div className="flex items-center justify-center gap-1.5">{actions(row)}</div>
                      </td>
                    )}
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* movil: cada fila se convierte en una tarjeta */}
      <div className="space-y-2 sm:hidden">
        {pageRows.length === 0 ? (
          <p className="rounded-xl bg-surface px-4 py-10 text-center text-sm text-zinc-500 ring-1 ring-zinc-200">
            {empty}
          </p>
        ) : (
          pageRows.map((row, i) => {
            const [head, ...rest] = visible
            const numero = numeroDe(row, i)
            return (
              <div
                key={String((row as Row)[rowKey])}
                onClick={onRowClick ? () => onRowClick(row) : undefined}
                className={cn(
                  'relative overflow-hidden rounded-xl bg-surface p-3 shadow-sm ring-1 ring-zinc-200 transition-colors',
                  onRowClick && 'cursor-pointer active:bg-[rgb(var(--sys-rgb)/0.05)]',
                )}
              >
                {/* El número de fila en la esquina, en el color del módulo (igual que en la app). */}
                {numerar && (
                  <span
                    aria-label={`Fila ${numero}`}
                    className="absolute top-0 left-0 grid h-6 min-w-6 place-items-center rounded-br-lg bg-[rgb(var(--sys-rgb))] px-1.5 text-[11px] font-bold text-[var(--sys-on)] tabular-nums"
                  >
                    {numero}
                  </span>
                )}
                {head && (
                  <div className={cn('mb-2.5 flex items-start justify-between gap-2', numerar && 'pl-6')}>
                    {/* La etiqueta al costado y no encima: en la tarjeta cada
                        dato es una fila de "nombre — valor", y la cabecera no
                        tiene por que leerse distinto del resto. */}
                    <div className="flex min-w-0 flex-1 items-center justify-between gap-3">
                      {head.etiquetaEnTarjeta && (
                        <span className="shrink-0 text-[12px] text-zinc-500">{head.label}</span>
                      )}
                      <div className="flex min-w-0 items-center gap-2">
                        {CardIcon && !numerar && (
                          <CardIcon
                            size={16}
                            className="shrink-0 text-[rgb(var(--sys-rgb))]"
                            aria-hidden={true}
                          />
                        )}
                        <p className="truncate text-sm font-semibold text-zinc-900">
                          {head.render
                            ? head.render(row)
                            : (((row as Row)[head.key] as ReactNode) ?? null)}
                        </p>
                      </div>
                    </div>
                  </div>
                )}

                {/* Las acciones en su propia fila: en la misma que el número del documento le quitaban lugar y
                    "PD-0039" se cortaba en "PD-". */}
                {actions && (
                  <div className="mb-2.5 flex flex-wrap items-center gap-1.5">{actions(row)}</div>
                )}

                <dl className="space-y-1.5">
                  {rest.map((col) => {
                    const value = col.render
                      ? col.render(row)
                      : (((row as Row)[col.key] as ReactNode) ?? null)
                    const isEmpty = value === null || value === undefined || value === ''
                    return (
                      <div key={col.key} className="flex items-center justify-between gap-3">
                        <dt className="shrink-0 text-[12px] text-zinc-500">{col.label}</dt>
                        <dd className="min-w-0 truncate text-right text-[12px] text-zinc-800">
                          {isEmpty ? <span className="text-zinc-300">—</span> : value}
                        </dd>
                      </div>
                    )
                  })}
                </dl>
              </div>
            )
          })
        )}
      </div>

      {/* buscador de columna: fuera del arbol de la tabla para que nada lo recorte */}
      {openSearch && byKey[openSearch] && (
        <ColumnSearchPopover
          column={byKey[openSearch]}
          anchor={anchorSearch}
          value={columnSearch[openSearch] ?? ''}
          onChange={(v) => setColumnSearch((prev) => ({ ...prev, [openSearch]: v }))}
          onClose={() => setOpenSearch(null)}
        />
      )}

      {/* Solo los botones de página, y solo si hay más de una: el "Mostrando 1–20 de 22 · 20 por página" no aportaba. */}
      {paginacion && pageCount > 1 && (
        <div
          ref={pieRef}
          className="mt-3 flex justify-end text-[13px] text-ink-muted"
          style={alturaFija && pieBajado > 0 ? { marginBottom: -pieBajado } : undefined}
        >
          {/* Los números van en una caja, igual que las pestañas: la página actual se rellena con el color del módulo.
              Sin « »: los números ya traen siempre la primera y la última, y sin ellos entra al costado de la barra. */}
          <nav
            aria-label="Paginación"
            className="flex items-center gap-1 rounded-xl border border-line bg-slate-200/70 p-1"
          >
            <PageButton
              onClick={() => irAPagina(page - 1)}
              disabled={page === 1}
              label="Anterior"
            >
              <ChevronLeft size={15} />
            </PageButton>

            {pageNumbers(page, pageCount).map((n, i) =>
              n === '...' ? (
                <span key={`gap${i}`} className="inline-flex h-8 min-w-6 items-end justify-center pb-1.5 text-ink-soft">
                  …
                </span>
              ) : (
                <button
                  key={n}
                  type="button"
                  onClick={() => irAPagina(n as number)}
                  aria-current={n === page ? 'page' : undefined}
                  className={cn(
                    'inline-flex h-8 min-w-8 cursor-pointer items-center justify-center rounded-lg border px-2 text-[13px] tabular-nums transition-colors',
                    n === page
                      ? 'border-[rgb(var(--sys-rgb))] bg-[rgb(var(--sys-rgb)/0.12)] font-semibold text-[rgb(var(--sys-ink-rgb))] ring-1 ring-[rgb(var(--sys-rgb))]'
                      : 'border-line bg-surface font-medium text-ink-muted hover:border-line-strong hover:text-ink',
                  )}
                >
                  {n}
                </button>
              ),
            )}

            <PageButton
              onClick={() => irAPagina(page + 1)}
              disabled={page === pageCount}
              label="Siguiente"
            >
              <ChevronRight size={15} />
            </PageButton>
          </nav>
        </div>
      )}
    </div>
  )
}

/* ------------------------------- paginacion ------------------------------- */

/**
 * Numeros de pagina a mostrar, con elipsis cuando hay muchas.
 *
 * Con muchas paginas SIEMPRE devuelve 7 casillas, aunque algunas sean "...".
 * Que la cantidad cambiara al navegar corria los botones de lugar: el que
 * estaba bajo el cursor pasaba a ser otro, y un segundo clic en el mismo
 * punto caia en una pagina distinta de la que se veia.
 */
function pageNumbers(current: number, total: number): (number | string)[] {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)

  // Cerca del principio: se ven las primeras y el salto al final.
  if (current <= 4) return [1, 2, 3, 4, 5, '...', total]

  // Cerca del final: el salto va al principio.
  if (current >= total - 3) {
    return [1, '...', total - 4, total - 3, total - 2, total - 1, total]
  }

  // En el medio: la pagina actual con una vecina de cada lado.
  return [1, '...', current - 1, current, current + 1, '...', total]
}

function PageButton({
  onClick,
  disabled,
  label,
  children,
}: {
  onClick: () => void
  disabled?: boolean
  label: string
  children: ReactNode
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      aria-label={label}
      title={label}
      className={cn(
        'inline-flex size-8 cursor-pointer items-center justify-center rounded-lg border border-line bg-surface text-ink-muted transition-colors',
        'hover:border-line-strong hover:text-ink',
        'disabled:cursor-not-allowed disabled:bg-transparent disabled:opacity-40 disabled:hover:border-line disabled:hover:text-ink-muted',
      )}
    >
      {children}
    </button>
  )
}

/* ------------------------ buscador flotante de columna --------------------- */

function ColumnSearchPopover<T>({
  column,
  anchor,
  value,
  onChange,
  onClose,
}: {
  column: DataTableColumn<T>
  /** Celda de cabecera bajo la que se coloca la ventana. */
  anchor: HTMLElement | null
  value: string
  onChange: (value: string) => void
  onClose: () => void
}) {
  const ref = useDismiss(onClose)
  const inputRef = useRef<HTMLInputElement>(null)
  const [shown, setShown] = useState(false)
  const [pos, setPos] = useState<{ top: number; left: number } | null>(null)

  // Se pinta con position:fixed en coordenadas de pantalla, calculadas desde la
  // celda. Asi flota sobre la tabla en vez de quedar recortado por la cabecera,
  // que necesita overflow-hidden para sincronizar su scroll con las filas.
  useEffect(() => {
    if (!anchor) return

    const colocar = () => {
      const r = anchor.getBoundingClientRect()
      const ancho = Math.min(224, window.innerWidth - 32)
      setPos({
        top: r.bottom + 4,
        // Si la columna esta pegada al borde derecho, se alinea hacia dentro.
        left: Math.min(Math.max(8, r.left), window.innerWidth - ancho - 8),
      })
    }

    colocar()
    inputRef.current?.focus()
    const id = requestAnimationFrame(() => setShown(true))

    window.addEventListener('resize', colocar)
    window.addEventListener('scroll', colocar, true)
    return () => {
      cancelAnimationFrame(id)
      window.removeEventListener('resize', colocar)
      window.removeEventListener('scroll', colocar, true)
    }
  }, [anchor])

  if (!pos) return null

  return createPortal(
    <div
      ref={ref}
      style={{ top: pos.top, left: pos.left }}
      className={cn(
        'fixed z-50 w-[min(14rem,calc(100vw-2rem))] origin-top rounded-lg bg-surface p-2 shadow-xl shadow-zinc-900/20 ring-1 ring-zinc-200 transition-all duration-150',
        shown ? 'translate-y-0 scale-100 opacity-100' : '-translate-y-1 scale-95 opacity-0',
      )}
    >
      <div className="relative">
        <Search
          size={13}
          className="pointer-events-none absolute top-1/2 left-2 -translate-y-1/2 text-zinc-400"
        />
        <input
          ref={inputRef}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && onClose()}
          placeholder={`Buscar ${column.label.toLowerCase()}`}
          className={cn(
            'w-full rounded-md py-1.5 pr-6 pl-7 text-[12px] font-normal tracking-normal normal-case text-zinc-900 outline-none',
            claseBuscador('propio'),
          )}
        />
        {value && (
          <button
            type="button"
            onClick={() => onChange('')}
            aria-label="Limpiar"
            className="absolute top-1/2 right-1.5 -translate-y-1/2 rounded p-0.5 text-zinc-400 transition-colors hover:text-zinc-700"
          >
            <X size={12} />
          </button>
        )}
      </div>
    </div>,
    document.body,
  )
}

/* ---------------------------- menu de columnas ---------------------------- */

function ColumnsButton<T>({
  order,
  byKey,
  hidden,
  onToggle,
  onShowAll,
  open,
  onOpen,
  onClose,
}: {
  order: string[]
  byKey: Record<string, DataTableColumn<T>>
  hidden: string[]
  onToggle: (key: string) => void
  onShowAll: () => void
  open: boolean
  onOpen: () => void
  onClose: () => void
}) {
  const ref = useDismiss(() => open && onClose())

  return (
    <div ref={ref} className="relative">
      <BotonHerramienta etiqueta="Ver columnas" onClick={onOpen} activo={open} contador={hidden.length}>
        <FaTableColumns />
      </BotonHerramienta>

      <div
        className={cn(
          // z-40: la franja oscura de la cabecera sobre la barra de desplazamiento es z-30 y viene después en la
          // página; con la misma capa se dibujaba encima del menú y le tapaba la esquina (y el botón "Todas").
          'absolute right-0 z-40 mt-2 w-[min(15rem,calc(100vw-2rem))] origin-top-right rounded-xl bg-surface shadow-xl shadow-zinc-900/10 ring-1 ring-zinc-200 transition-all duration-150',
          open ? 'scale-100 opacity-100' : 'pointer-events-none scale-95 opacity-0',
        )}
      >
        <div className="flex items-center justify-between border-b border-zinc-100 px-3 py-2">
          <p className="text-[12px] font-semibold text-zinc-900">Mostrar columnas</p>
          <button
            type="button"
            onClick={onShowAll}
            className="text-[11px] font-medium text-[rgb(var(--sys-ink-rgb))] hover:underline"
          >
            Todas
          </button>
        </div>
        <div className="max-h-72 overflow-y-auto p-1">
          {order.map((key) => {
            const col = byKey[key]
            if (!col) return null
            const isVisible = !hidden.includes(key)
            return (
              <label
                key={key}
                className="flex cursor-pointer items-center gap-2.5 rounded-lg px-2 py-1.5 text-[13px] text-zinc-700 transition-colors hover:bg-zinc-50"
              >
                <input
                  type="checkbox"
                  checked={isVisible}
                  onChange={() => onToggle(key)}
                  className="h-3.5 w-3.5 rounded border-zinc-300 text-[rgb(var(--sys-rgb))] focus:ring-[rgb(var(--sys-rgb)/0.3)]"
                />
                <span className="truncate">{col.label}</span>
              </label>
            )
          })}
        </div>
        <p className="border-t border-zinc-100 px-3 py-2 text-[10px] leading-relaxed text-zinc-400">
          Arrastra las cabeceras de la tabla para cambiar su orden.
        </p>
      </div>
    </div>
  )
}
