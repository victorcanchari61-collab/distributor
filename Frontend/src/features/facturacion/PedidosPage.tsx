import { useCallback, useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { idUnico } from '../../lib/ids'
import { fechaCorta } from '../../lib/fechas'
import { ArrowLeft, CheckCircle2, ClipboardList, MessageSquareQuote, PackageX, Plus, X } from 'lucide-react'
import { FaBagShopping, FaClockRotateLeft, FaEye, FaPencil, FaRotateLeft, FaTrash } from 'react-icons/fa6'
import {
  AccionPdf,
  AgregarProductoPanel,
  Alert,
  Badge,
  Button,
  Checkbox,
  Desplegable,
  SelectorPresentacion,
  HistorialCambios,
  Input,
  ListPage,
  Modal,
  PageHeader,
  PageSection,
  ResumenDocumento,
  RowAction,
  StatCard,
  SysDataTable,
  TablaProductosDetalle,
  useConfirmacion,
  useToast,
} from '../../components/ui'
import type {
  ColumnaDetalleProducto,
  ConsultaTabla,
  DataTableColumn,
  LineaProductoNueva,
} from '../../components/ui'
import { ApiError } from '../../lib/apiClient'
import { presentacionInicialDe } from '../../lib/presentaciones'
import { usePermisos } from '../../lib/permisos'
import { useRealtime } from '../../lib/realtime'
import { productoApi, SelectorCliente } from '../maestros'
import type { ClienteOpcion, ProductoResponse } from '../maestros'
import { almacenApi, stockApi } from '../inventario'
import type { AlmacenOpcion } from '../inventario'
import { listaPrecioApi } from './listaPrecioApi'
import type { ListaPrecioResponse } from './listaPrecioApi'
import { pedidoApi } from './ventasApi'
import { EntregaPedidoModal, NoEntregadoModal } from './EntregaPedidoModal'
import { JalarCotizacionModal } from './JalarCotizacionModal'
import { cotizacionApi } from './cotizacionApi'
import type { Cotizacion } from './cotizacionApi'
import type { AuditoriaResponse } from '../config'
import type { CrearPedidoRequest, FormaPagoVenta, LineaVentaResponse, OpcionesFiltroVentas, PedidoFila, PedidoResponse, ResumenPedidos } from './ventasApi'

import { opcional } from '../../lib/apoyo'
function estadoPedidoBadge(estado: PedidoResponse['estado']) {
  const tono = estado === 'CONFIRMADO' ? 'success' : estado === 'ANULADO' ? 'danger' : 'warning'
  const texto = estado === 'CONFIRMADO' ? 'Confirmado' : estado === 'ANULADO' ? 'Anulado' : 'Pendiente'
  return <Badge tone={tono}>{texto}</Badge>
}

type FilaPedido = LineaProductoNueva

/**
 * Pedidos: lo que pidió un cliente, antes de que exista una venta firme.
 *
 * Confirmarlo es despacharlo: ahí recién se elige el almacén y se crea la
 * NotaVenta correspondiente, que es la que descuenta el stock — el pedido
 * nunca lo toca.
 */
/** Los días de visita como los guarda el backend, en orden de semana. */
const DIAS_VISITA = [
  { id: 'LUNES', label: 'Lunes' },
  { id: 'MARTES', label: 'Martes' },
  { id: 'MIERCOLES', label: 'Miércoles' },
  { id: 'JUEVES', label: 'Jueves' },
  { id: 'VIERNES', label: 'Viernes' },
  { id: 'SABADO', label: 'Sábado' },
  { id: 'DOMINGO', label: 'Domingo' },
]

export function PedidosPage() {
  const { puede } = usePermisos()
  const toast = useToast()
  const [vista, setVista] = useState<'lista' | 'form'>('lista')
  const [pedidos, setPedidos] = useState<PedidoFila[]>([])
  // El padrón no se descarga: el selector busca en el servidor, y los filtros
  // ofrecen solo los clientes que aparecen en esta tabla.
  const [opcionesFiltro, setOpcionesFiltro] = useState<OpcionesFiltroVentas>({ clientes: [], rutas: [], mercados: [] })
  const [clienteNombre, setClienteNombre] = useState('')
  const [productos, setProductos] = useState<ProductoResponse[]>([])
  const [almacenes, setAlmacenes] = useState<AlmacenOpcion[]>([])
  const [listas, setListas] = useState<ListaPrecioResponse[]>([])
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState('')

  const [editando, setEditando] = useState<PedidoResponse | null>(null)
  const [detalleAbierto, setDetalleAbierto] = useState<PedidoResponse | null>(null)
  const [historialAbierto, setHistorialAbierto] = useState<PedidoFila | null>(null)
  const [historial, setHistorial] = useState<AuditoriaResponse[]>([])
  const [historialCargando, setHistorialCargando] = useState(false)
  const [guardando, setGuardando] = useState(false)

  const [clienteId, setClienteId] = useState(0)
  const [listaPrecioId, setListaPrecioId] = useState(0)
  /* Lo que el vendedor acordo con el cliente: lo lee el repartidor. */
  const [condicionPago, setCondicionPago] = useState<FormaPagoVenta>('CONTADO')
  const [observacion, setObservacion] = useState('')
  const [reservaStock, setReservaStock] = useState(false)
  const [almacenReservaId, setAlmacenReservaId] = useState(0)
  const [filas, setFilas] = useState<FilaPedido[]>([])
  /** La cotización del portal que se jaló para este pedido nuevo: al guardarlo queda atendida. */
  const [cotizacion, setCotizacion] = useState<Pick<Cotizacion, 'id' | 'numero'> | null>(null)
  const [jalarAbierto, setJalarAbierto] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const [stockMap, setStockMap] = useState<Record<number, number>>({})
  /** Lo que apartan otros pedidos pendientes, por producto: el panel lo muestra como aviso. */
  const [reservadoMap, setReservadoMap] = useState<Record<number, number>>({})

  // --- Convertir en venta (con lo que de verdad se entregó) y "no entregado" ---
  const [confirmando, setConfirmando] = useState<PedidoResponse | null>(null)
  const [noEntregando, setNoEntregando] = useState<PedidoResponse | null>(null)

  const { confirmar, dialogo } = useConfirmacion()

  /*
   * Los pedidos se acumulan con la operacion, asi que la tabla pide solo la
   * pagina que muestra. Los contadores de arriba vienen del resumen: contarlos
   * sobre las filas cargadas diria "20 pedidos".
   */
  const [consulta, setConsulta] = useState<ConsultaTabla | null>(null)
  const [totalRegistros, setTotalRegistros] = useState(0)
  const [resumen, setResumen] = useState<ResumenPedidos | null>(null)

  // Las tarjetas de arriba llevan a lo que cuentan: "Ver los 7" pone ese filtro en Estado.
  const [filtroPedido, setFiltroPedido] = useState<{ column: string; value: string; vez: number }>()
  const verEstado = (value: string) => setFiltroPedido((f) => ({ column: 'estado', value, vez: (f?.vez ?? 0) + 1 }))

  const cargarPagina = useCallback(async (q: ConsultaTabla) => {
    setCargando(true)
    try {
      const pagina = await pedidoApi.listar(q)
      setPedidos(pagina.items)
      setTotalRegistros(pagina.total)
      setError('')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'No pudimos cargar los pedidos.')
    } finally {
      setCargando(false)
    }
  }, [])

  /** Catalogos del formulario y contadores: no cambian al paginar. */
  const cargarApoyo = useCallback(async () => {
    try {
      const [res, opciones, prods, alms, lis] = await Promise.all([
        pedidoApi.resumen(),
        pedidoApi.opciones(),
        opcional(productoApi.getAll(), []),
        opcional(almacenApi.opciones(), []),
        opcional(listaPrecioApi.getAll(), []),
      ])
      setResumen(res)
      setOpcionesFiltro(opciones)
      setProductos(prods.filter((p) => p.activo && p.controlaStock))
      setAlmacenes(alms.filter((a) => a.activo))
      setListas(lis.filter((l) => l.activo))
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'No pudimos cargar los datos de apoyo.')
    }
  }, [])

  const cargar = useCallback(async () => {
    await Promise.all([consulta ? cargarPagina(consulta) : Promise.resolve(), cargarApoyo()])
  }, [consulta, cargarPagina, cargarApoyo])

  useEffect(() => {
    void cargarApoyo()
  }, [cargarApoyo])

  useRealtime(['pedidos', 'notasventa', 'stock'], cargar)

  // El buscador de productos muestra el stock disponible del almacén elegido,
  // no el total: es lo que de verdad se puede prometer desde ahí.
  useEffect(() => {
    if (!almacenReservaId) return
    let cancelado = false
    void stockApi.disponible(almacenReservaId).then((stock) => {
      if (!cancelado) {
        setStockMap(Object.fromEntries(stock.map((s) => [s.productoId, s.disponible])))
        setReservadoMap(Object.fromEntries(stock.map((s) => [s.productoId, s.reservado])))
      }
    })
    return () => {
      cancelado = true
    }
  }, [almacenReservaId, pedidos])

  // El almacén principal (marcado en Almacenes); si no hubiera, el más antiguo.
  const primerAlmacenId =
    almacenes.find((a) => a.esPrincipal)?.id ??
    (almacenes.length ? almacenes.reduce((min, a) => (a.id < min ? a.id : min), almacenes[0].id) : 0)

  const abrirNuevo = () => {
    setEditando(null)
    setCotizacion(null)
    setClienteId(0)
    setClienteNombre('')
    setListaPrecioId(0)
    setCondicionPago('CONTADO')
    setObservacion('')
    setReservaStock(false)
    setAlmacenReservaId(primerAlmacenId)
    setFilas([])
    setVista('form')
  }

  const abrirEdicion = (pedido: PedidoResponse) => {
    setEditando(pedido)
    setCotizacion(null)
    setClienteId(pedido.clienteId)
    setClienteNombre(pedido.cliente)
    setListaPrecioId(pedido.listaPrecioId ?? 0)
    setCondicionPago(pedido.condicionPago)
    setObservacion(pedido.observacion ?? '')
    setReservaStock(pedido.reservaStock)
    setAlmacenReservaId(pedido.almacenId ?? primerAlmacenId)
    setFilas(
      pedido.detalle
        .filter((l) => !l.anulado)
        .map((l) => ({
          id: idUnico(),
          lineaId: l.id,
          productoId: l.productoId,
          presentacionId: l.presentacionId ?? 0,
          cantidad: String(l.cantidadPresentacion),
          // El precio pactado, tal cual se guardo: multiplicar el de unidad
          // base por el factor devolvia 13.5999 donde se habia puesto 13.60.
          costo: String(l.precioPresentacion),
          lote: '',
          fechaVencimiento: '',
        })),
    )
    setVista('form')
  }

  /*
   * Jalar una cotización del portal: el pedido nuevo queda con su cliente, sus productos, los precios que vio el
   * cliente y su nota. Todo se puede corregir antes de guardar; al guardar, la cotización queda atendida.
   */
  const jalarCotizacion = (c: Cotizacion) => {
    setEditando(null)
    setCotizacion({ id: c.id, numero: c.numero })
    setClienteId(c.clienteId)
    setClienteNombre(c.cliente)
    setListaPrecioId(c.listaPrecioId ?? 0)
    setCondicionPago('CONTADO')
    setObservacion(c.nota ? `${c.numero}: ${c.nota}`.slice(0, 250) : '')
    setReservaStock(false)
    setAlmacenReservaId(primerAlmacenId)
    setFilas(
      c.detalle.map((l) => ({
        id: idUnico(),
        productoId: l.productoId,
        presentacionId: l.presentacionId,
        cantidad: String(l.cantidad),
        costo: String(l.precioPresentacion),
        lote: '',
        fechaVencimiento: '',
      })),
    )
    setJalarAbierto(false)
    setVista('form')
  }

  // Desde la bandeja de Cotizaciones ("Crear pedido"): se abre el formulario ya jalado.
  const desdeCotizacionId = (location.state as { desdeCotizacionId?: number } | null)?.desdeCotizacionId
  useEffect(() => {
    if (!desdeCotizacionId) return
    navigate(location.pathname, { replace: true, state: null })
    cotizacionApi
      .getById(desdeCotizacionId)
      .then((c) =>
        c.estado === 'EN_ESPERA'
          ? jalarCotizacion(c)
          : toast.error(`${c.numero} ya no está en espera: no se puede jalar.`),
      )
      .catch((e) => toast.error(e instanceof ApiError ? e.message : 'No pudimos abrir la cotización.'))
    // Solo cuando llega desde la bandeja: el resto de lo que usa no debe volver a dispararlo.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [desdeCotizacionId])

  // La fila del listado no trae las líneas: el pedido completo se pide al abrirlo.
  const conPedidoCompleto = async (id: number, abrir: (pedido: PedidoResponse) => void) => {
    try {
      abrir(await pedidoApi.getById(id))
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'No pudimos abrir el pedido.')
    }
  }

  const abrirHistorial = (pedido: PedidoFila) => {
    setHistorialAbierto(pedido)
    setHistorial([])
    setHistorialCargando(true)
    void pedidoApi
      .historial(pedido.id)
      .then(setHistorial)
      .catch(() => setHistorial([]))
      .finally(() => setHistorialCargando(false))
  }

  const actualizarFila = (id: string, cambio: Partial<FilaPedido>) =>
    setFilas((prev) => prev.map((f) => (f.id === id ? { ...f, ...cambio } : f)))

  // Lo que suma el pedido hasta ahora, con lo agregado en Productos.
  const total = filas.reduce((n, f) => n + (Number(f.cantidad) || 0) * (Number(f.costo) || 0), 0)


  /*
   * La lista con la que se cobra.
   *
   * Vacio en el formulario significa "la predeterminada", que es la que el
   * backend aplica a un cliente sin lista propia: para resolver precios hay
   * que resolver ese vacio a un id de verdad.
   */
  const listaEfectiva = listaPrecioId || listas.find((l) => l.esPredeterminada)?.id || 0

  /**
   * El precio de una presentación por esa cantidad.
   *
   * Sale de la lista elegida; si la lista no tiene cargada esa presentación —o no hay lista— cae al
   * precio de referencia del producto, para que nada salga en cero por una lista a medio armar. El
   * panel avisa de cuál de los dos vino.
   */
  const precioDeLista = async (presentacionId: number, cantidad: number) =>
    await listaPrecioApi.precioVenta(presentacionId, cantidad, listaEfectiva || undefined)


  /*
   * Elegir al cliente trae su lista.
   *
   * El mayorista tiene la suya guardada en su ficha: sin esto habia que
   * acordarse de cambiarla a mano en cada pedido, y basta olvidarlo una vez
   * para cobrarle precio de menudeo. Si el cliente no tiene lista propia se
   * vuelve a "la predeterminada", no se queda la del cliente anterior.
   */
  const elegirCliente = (cliente: ClienteOpcion | null) => {
    // La cotización es de un cliente: cambiarlo la suelta (sus productos se quedan, por si sirven).
    if (cotizacion && cliente?.id !== clienteId) setCotizacion(null)
    setClienteId(cliente?.id ?? 0)
    setClienteNombre(cliente?.nombre ?? '')
    setListaPrecioId(cliente?.listaPrecioId ?? 0)
  }

  const guardar = async () => {
    if (!clienteId) return toast.error('Elige el cliente.')

    const validas = filas.filter((f) => f.productoId && f.cantidad && f.costo)
    if (validas.length === 0) return toast.error('Agrega al menos un producto con su precio.')

    // Una linea sin precio se caia del pedido sin decir nada: el documento se
    // guardaba con un producto menos y nadie se enteraba.
    const sinPrecio = filas.find((f) => f.productoId && !Number(f.costo))
    if (sinPrecio) {
      const nombre = productos.find((p) => p.id === sinPrecio.productoId)?.nombre ?? 'Un producto'
      return toast.error(`${nombre} no tiene precio. Ponlo o quita la línea.`)
    }
    if (reservaStock && !almacenReservaId) return toast.error('Elige el almacén para reservar el stock.')

    const body: CrearPedidoRequest = {
      clienteId,
      listaPrecioId: listaPrecioId || null,
      condicionPago,
      observacion: observacion.trim() || null,
      reservaStock,
      almacenId: reservaStock ? almacenReservaId : null,
      cotizacionId: editando ? null : (cotizacion?.id ?? null),
      detalle: validas.map((f) => ({
        id: f.lineaId ?? null,
        productoId: f.productoId,
        presentacionId: f.presentacionId || null,
        cantidad: Number(f.cantidad),
        precioUnitario: Number(f.costo),
      })),
    }

    setGuardando(true)
    try {
      if (editando) {
        await pedidoApi.update(editando.id, body)
      } else {
        await pedidoApi.create(body)
      }
      setVista('lista')
      await cargar()
      toast.exito(editando ? 'Pedido actualizado' : cotizacion ? `Pedido creado: ${cotizacion.numero} quedó atendida` : 'Pedido creado')
    } catch (e) {
      toast.error(
        e instanceof ApiError ? (e.errors.length ? e.errors.join(' ') : e.message) : 'No pudimos guardar el pedido.',
      )
    } finally {
      setGuardando(false)
    }
  }

  const anularPedido = (pedido: PedidoFila) =>
    confirmar({
      titulo: `Anular ${pedido.numero}`,
      mensaje: 'Se anula el pedido. No se puede deshacer.',
      confirmar: 'Anular',
      tono: 'danger',
      accion: async () => {
        try {
          await pedidoApi.anular(pedido.id)
          await cargar()
          toast.exito(`${pedido.numero} anulado`)
        } catch (e) {
          toast.error(e instanceof ApiError ? e.message : 'No pudimos anular el pedido.')
        }
      },
    })

  const quitarNoEntregado = (pedido: PedidoFila) =>
    confirmar({
      titulo: `Quitar la marca de ${pedido.numero}`,
      mensaje: 'El pedido deja de figurar como no entregado y vuelve a quedar solo pendiente.',
      confirmar: 'Quitar marca',
      tono: 'warning',
      accion: async () => {
        try {
          await pedidoApi.quitarNoEntregado(pedido.id)
          await cargar()
          toast.exito(`${pedido.numero} ya no figura como no entregado`)
        } catch (e) {
          toast.error(e instanceof ApiError ? e.message : 'No pudimos quitar la marca.')
        }
      },
    })

  /** A cuántas unidades base equivale la presentación de esa línea. */
  const factorDeFila = (fila: { productoId: number; presentacionId: number }) =>
    productos
      .find((p) => p.id === fila.productoId)
      ?.presentaciones.find((x) => x.id === fila.presentacionId)?.factor ?? 1


  /**
   * El selector de presentacion de una linea: se usa en dos sitios.
   *
   * Al cambiar de unidad se vuelve a pedir el precio: si no, la linea se
   * quedaba con el precio de la presentacion anterior (el del saco) puesto
   * ahora sobre la nueva (la bolsa), y nadie se daba cuenta hasta cobrar mal.
   */
  const presentacionDeFila = (fila: {
    id: string
    productoId: number
    presentacionId: number
    cantidad: string
  }) => {
    const producto = productos.find((p) => p.id === fila.productoId)
    return (
      <SelectorPresentacion
        value={fila.presentacionId}
        onChange={(v) => {
          actualizarFila(fila.id, { presentacionId: v })
          const real = v || producto?.presentaciones.find((x) => x.esBase)?.id || 0
          if (!real) return
          void precioDeLista(real, Number(fila.cantidad) || 1).then((precio) => {
            if (precio != null) actualizarFila(fila.id, { costo: String(precio.precio) })
          })
        }}
        placeholder={producto?.unidadBase ?? 'Elegir'}
        disabled={!producto}
        producto={producto}
        uso="venta"
        actual={fila.presentacionId}
        resolverPrecio={precioDeLista}
        claveLista={listaEfectiva}
      />
    )
  }

  const columnasFilas: DataTableColumn<FilaPedido>[] = [
    {
      key: 'producto',
      label: 'Producto',
      // La cabecera de la tarjeta es un desplegable, no el nombre de la fila:
      // sin su etiqueta es el unico dato sin rotular de la tarjeta.
      etiquetaEnTarjeta: true,
      value: (fila) => productos.find((p) => p.id === fila.productoId)?.nombre ?? '',
      render: (fila) => (
        <Desplegable
          value={fila.productoId}
          onChange={(v) => actualizarFila(fila.id, { productoId: Number(v), presentacionId: presentacionInicialDe(productos, Number(v), 'venta') })}
          options={productos.map((p) => ({ value: p.id, label: p.nombre, detalle: p.codigo }))}
        />
      ),
    },
    {
      key: 'presentacion',
      label: 'Presentación',
      width: 190,
      render: presentacionDeFila,
    },
    {
      key: 'cantidad',
      label: 'Cantidad',
      align: 'right',
      width: 100,
      value: (fila) => Number(fila.cantidad) || 0,
      render: (fila) => (
        <Input
          type="number"
          step="0.0001"
          value={fila.cantidad}
          onChange={(e) => actualizarFila(fila.id, { cantidad: e.target.value })}
        />
      ),
    },
    {
      key: 'costo',
      label: 'Precio de venta',
      align: 'right',
      width: 130,
      value: (fila) => Number(fila.costo) || 0,
      render: (fila) => (
        <Input
          type="number"
          step="0.01"
          value={fila.costo}
          onChange={(e) => actualizarFila(fila.id, { costo: e.target.value })}
        />
      ),
    },
    {
      /*
       * Lo que sale la unidad base.
       *
       * El precio de la fila es el de la presentacion —S/ 226.67 el saco—, y
       * asi no se puede comparar una linea en sacos contra otra en kilos ni
       * ver si el descuento por volumen quedo al derecho.
       */
      key: 'precioUnitario',
      label: 'P. unit.',
      align: 'right',
      width: 140,
      value: (fila) => {
        const factor = factorDeFila(fila)
        return factor > 0 ? (Number(fila.costo) || 0) / factor : 0
      },
      render: (fila) => {
        const producto = productos.find((p) => p.id === fila.productoId)
        const factor = factorDeFila(fila)
        const precio = Number(fila.costo) || 0
        return precio > 0 && factor > 0 ? (
          <span className="font-medium text-ink">
            S/ {(precio / factor).toFixed(2)} × {producto?.unidadBase}
          </span>
        ) : (
          <span className="text-ink-soft">—</span>
        )
      },
    },
    {
      key: 'subtotal',
      label: 'Subtotal',
      align: 'right',
      width: 120,
      value: (fila) => (Number(fila.cantidad) || 0) * (Number(fila.costo) || 0),
      render: (fila) => `S/ ${((Number(fila.cantidad) || 0) * (Number(fila.costo) || 0)).toFixed(2)}`,
    },
  ]

  const columns: DataTableColumn<PedidoFila>[] = [
    // El número se busca con el buscador de arriba, no en el panel.
    { key: 'numero', label: 'Número', filterable: false, render: (row) => <Badge>{row.numero}</Badge> },
    {
      key: 'cliente',
      label: 'Cliente',
      filterType: 'select',
      filterOptions: [...opcionesFiltro.clientes]
        .sort((a, b) => a.localeCompare(b, 'es'))
        .map((n) => ({ value: n, label: n })),
    },
    {
      // La ruta del cliente: sale de los clientes que este usuario puede vender, asi que quien solo tiene su
      // ruta ve solo esa en el filtro.
      key: 'ruta',
      label: 'Ruta',
      width: 90,
      filterType: 'select',
      filterOptions: [...opcionesFiltro.rutas]
        .sort((a, b) => a.localeCompare(b, 'es', { numeric: true }))
        .map((n) => ({ value: n, label: `Ruta ${n}` })),
      render: (row) => row.ruta ?? <span className="text-ink-soft">—</span>,
    },
    {
      key: 'diaVisita',
      label: 'Día de visita',
      filterType: 'select',
      filterOptions: DIAS_VISITA.map((d) => ({ value: d.id, label: d.label })),
      render: (row) =>
        DIAS_VISITA.find((d) => d.id === row.diaVisita)?.label ?? <span className="text-ink-soft">—</span>,
    },
    {
      key: 'fecha',
      label: 'Fecha',
      filterType: 'date',
      render: (row) => fechaCorta(row.fecha),
    },
    {
      key: 'total',
      label: 'Total',
      align: 'right',
      // Sin control numerico en el panel, buscar "9" contra "S/ 9.00" no
      // encuentra lo que la persona espera.
      filterable: false,
      render: (row) => `S/ ${row.total.toFixed(2)}`,
    },
    {
      // El otro lado del vinculo: la nota de venta ya muestra de que pedido
      // salio, y aqui se ve en que venta termino.
      key: 'notaVentaNumero',
      label: 'Venta',
      filterType: 'select',
      filterOptions: [
        { value: 'Convertido', label: 'Convertido' },
        { value: 'Sin convertir', label: 'Sin convertir' },
      ],
      render: (row) =>
        row.notaVentaNumero ? (
          <Badge tone="success">{row.notaVentaNumero}</Badge>
        ) : (
          <span className="text-ink-soft">—</span>
        ),
    },
    {
      /*
       * Lo que el repartidor necesita ver de un vistazo antes de salir: a
       * cuales hay que cobrarles al entregar.
       */
      key: 'condicionPago',
      label: 'Condición',
      width: 120,
      filterType: 'select',
      filterOptions: [
        { value: 'CONTADO', label: 'Contado' },
        { value: 'CREDITO', label: 'Crédito' },
      ],
      render: (row) =>
        row.condicionPago === 'CREDITO' ? (
          <Badge tone="warning">Crédito</Badge>
        ) : (
          <Badge tone="success">Contado</Badge>
        ),
    },
    {
      key: 'estado',
      label: 'Estado',
      filterType: 'select',
      filterOptions: [
        { value: 'PENDIENTE', label: 'Pendiente' },
        { value: 'CONFIRMADO', label: 'Confirmado' },
        { value: 'ANULADO', label: 'Anulado' },
      ],
      render: (row) => (
        <span className="inline-flex flex-wrap items-center gap-1">
          {estadoPedidoBadge(row.estado)}
          {row.noEntregadoMotivo && (
            <span title={row.noEntregadoObservacion ?? undefined}>
              <Badge tone="danger">No entregado: {row.noEntregadoMotivo}</Badge>
            </span>
          )}
        </span>
      ),
    },
  ]

  if (vista === 'form') {
    return (
      <div className="space-y-5">
        <PageHeader
          icon={<ClipboardList size={20} />}
          title={editando ? `Editar ${editando.numero}` : 'Nuevo pedido'}
          description="Lo que pide el cliente."
          actions={
            <div className="flex flex-wrap items-center gap-2">
              {/* Lo que el cliente mandó desde el portal: arma el pedido con eso. */}
              {!editando && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setJalarAbierto(true)}
                  iconRight={<MessageSquareQuote size={15} />}
                >
                  Jalar cotización
                </Button>
              )}
              <Button variant="secondary" size="sm" onClick={() => setVista('lista')}>
                <ArrowLeft size={15} />
                Volver
              </Button>
            </div>
          }
        />

        {cotizacion && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[rgb(var(--sys-rgb)/0.35)] bg-[rgb(var(--sys-rgb)/0.06)] px-4 py-2.5 text-sm">
            <span className="text-ink">
              Armado con la cotización <strong>{cotizacion.numero}</strong>: al guardar el pedido queda atendida. Revisa
              precios y cantidades antes.
            </span>
            <button
              type="button"
              onClick={() => setCotizacion(null)}
              className="inline-flex items-center gap-1 rounded-full px-2 py-1 text-xs font-medium text-ink-muted hover:bg-surface hover:text-ink"
            >
              <X size={13} /> Soltar cotización
            </button>
          </div>
        )}

        <JalarCotizacionModal
          abierto={jalarAbierto}
          clienteId={clienteId}
          clienteNombre={clienteNombre}
          onCerrar={() => setJalarAbierto(false)}
          onElegir={jalarCotizacion}
        />


        {/* Mismo layout que Mis compras / Nueva venta: Productos a la
            izquierda porque es lo que más espacio pide (buscador y tabla);
            los datos del pedido y el total van en una columna angosta a la
            derecha, como un resumen de pedido. */}
        <div className="grid grid-cols-1 gap-5 xl:grid-cols-[1fr_360px] xl:items-start">
          <PageSection
            title="Productos"
            description={`${filas.length} producto${filas.length === 1 ? '' : 's'} agregado${filas.length === 1 ? '' : 's'}`}
          >
            <AgregarProductoPanel
              productos={productos}
              stock={stockMap}
              reservado={reservadoMap}
              uso="venta"
              costoLabel="Precio de venta"
              resolverPrecio={precioDeLista}
              claveLista={listaEfectiva}
              onAgregar={(linea: LineaProductoNueva) => setFilas((f) => [...f, linea])}
            />

            <div className="mt-4">
              <SysDataTable
                columns={columnasFilas}
                rows={filas}
                rowKey="id"
                toolbar={false}
                empty="Agrega productos con el buscador de arriba."
                // Una papelera no necesita 140px, que es lo que ocupa la
                // columna de acciones de un listado con tres botones.
                actionsWidth={64}
                actions={(fila) => (
                  <RowAction
                    label={`Quitar ${productos.find((p) => p.id === fila.productoId)?.nombre ?? 'línea'}`}
                    tone="danger"
                    onClick={() => setFilas((f) => f.filter((x) => x.id !== fila.id))}
                  >
                    <FaTrash size={15} />
                  </RowAction>
                )}
              />
            </div>
          </PageSection>

          <div className="flex flex-col gap-5">
            <PageSection title="Pedido">
              <SelectorCliente
                para="pedidos"
                value={clienteId || null}
                nombre={clienteNombre}
                onChange={elegirCliente}
              />

              {/*
                La lista de precios no se elige aqui: el vendedor toma el pedido con la lista del
                cliente (o la predeterminada) y el precio sale solo. Sigue existiendo por dentro
                —el cliente la trae en su ficha— y se ve en la nota de venta.
              */}

              {/*
                Lo que se acordo, no lo que se cobro.
                El repartidor llega con el pedido y tiene que saber si deja la
                mercaderia solo contra el dinero o si va fiada; el cobro se
                registra despues, al entregar.
              */}
              <Desplegable
                className="mt-4"
                label="Condición de pago"
                value={condicionPago}
                onChange={(v) => setCondicionPago(v as FormaPagoVenta)}
                options={[
                  { value: 'CONTADO', label: 'Contado', nota: 'se cobra al entregar' },
                  { value: 'CREDITO', label: 'Crédito', nota: 'se deja fiado' },
                ]}
              />

              <Input
                className="mt-4"
                label="Observación"
                optional
                placeholder="Referencia..."
                value={observacion}
                onChange={(e) => setObservacion(e.target.value)}
              />

              <Desplegable
                className="mt-4"
                label="Almacén"
                value={almacenReservaId}
                onChange={(v) => setAlmacenReservaId(Number(v))}
                options={almacenes.map((a) => ({
                  value: a.id,
                  label: a.nombre,
                  detalle: a.codigo,
                  nota: a.esPrincipal ? 'principal' : undefined,
                }))}
              />
              <p className="mt-1 text-xs text-ink-soft">
                El buscador de productos muestra el stock disponible de este almacén.
              </p>

              <Checkbox
                className="mt-4"
                label="Reservar stock"
                checked={reservaStock}
                onChange={(e) => setReservaStock(e.target.checked)}
              />
              <p className="mt-1 text-xs text-ink-soft">
                Aparta el stock de ese almacén mientras el pedido esté pendiente, para que no se
                pueda prometer dos veces. Se libera solo al confirmar o anular el pedido.
              </p>
            </PageSection>

            <PageSection title="Resumen">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-ink-soft uppercase tracking-wide">
                  Total del pedido
                </span>
                <span className="text-xl font-bold text-[rgb(var(--sys-rgb))]">
                  S/ {total.toFixed(2)}
                </span>
              </div>
            </PageSection>
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <Button variant="secondary" size="sm" onClick={() => setVista('lista')}>
            Cancelar
          </Button>
          <Button size="sm" loading={guardando} onClick={() => void guardar()}>
            {editando ? 'Guardar cambios' : 'Registrar pedido'}
          </Button>
        </div>

        {dialogo}
      </div>
    )
  }

  return (
    <ListPage
      icon={<ClipboardList size={20} />}
      title="Pedidos"
      description="Lo que pide un cliente; al convertirlo nace su venta."
      actions={
        <Button size="sm" onClick={abrirNuevo} iconRight={<Plus size={15} />} sinPermiso={!puede('fact.pedidos', 'crear')}>
          Nuevo pedido
        </Button>
      }
      alert={error ? <Alert>{error}</Alert> : undefined}
      filtroPedido={filtroPedido}
      stats={
        <>
          <StatCard
            label="Pedidos"
            value={String(resumen?.total ?? 0)}
            icon={<ClipboardList size={18} />}
            progreso={(resumen?.total ?? 0) > 0 ? 1 : 0}
            accion={{ label: 'Ver todos', onClick: () => verEstado('') }}
          />
          <StatCard
            label="Pendientes"
            value={String(resumen?.pendientes ?? 0)}
            icon={<ClipboardList size={18} />}
            tono="warning"
            progreso={(resumen?.total ?? 0) > 0 ? (resumen?.pendientes ?? 0) / (resumen?.total ?? 0) : 0}
            accion={{
              label: (resumen?.pendientes ?? 0) > 0 ? `Ver los ${resumen?.pendientes}` : 'Ver',
              onClick: () => verEstado('PENDIENTE'),
            }}
          />
          <StatCard
            label="Confirmados"
            value={String(resumen?.confirmados ?? 0)}
            icon={<CheckCircle2 size={18} />}
            tono="success"
            progreso={(resumen?.total ?? 0) > 0 ? (resumen?.confirmados ?? 0) / (resumen?.total ?? 0) : 0}
            accion={{
              label: (resumen?.confirmados ?? 0) > 0 ? `Ver los ${resumen?.confirmados}` : 'Ver',
              onClick: () => verEstado('CONFIRMADO'),
            }}
          />
        </>
      }
      columns={columns}
      // 6 íconos por fila (Ver, Historial, Editar, Confirmar, No entregado, Anular): el
      // ancho por defecto de Acciones se queda corto y fuerza scroll horizontal.
      actionsWidth={235}
      rows={pedidos}
      servidor={{
        total: totalRegistros,
        cargando,
        onConsulta: (q) => {
          setConsulta(q)
          void cargarPagina(q)
        },
      }}
      cardIcon={ClipboardList}
      searchPlaceholder="Buscar por número, cliente..."
      empty={cargando ? 'Cargando pedidos...' : 'Todavía no hay pedidos registrados.'}
      rowActions={(row) => (
        <>
          <RowAction label={`Ver ${row.numero}`} tone="view" onClick={() => void conPedidoCompleto(row.id, setDetalleAbierto)}>
            <FaEye size={15} />
          </RowAction>
          <RowAction tone="view" label={`Ver historial de ${row.numero}`} onClick={() => abrirHistorial(row)}>
            <FaClockRotateLeft size={15} />
          </RowAction>
          {puede('fact.pedidos', 'exportar') && (
            <AccionPdf documento="pedido" id={row.id} numero={row.numero} />
          )}
          <RowAction
            label={`Editar ${row.numero}`}
            disabled={row.estado !== 'PENDIENTE'}
            disabledReason="Solo se edita un pedido pendiente"
            onClick={() => void conPedidoCompleto(row.id, abrirEdicion)}
            sinPermiso={!puede('fact.pedidos', 'editar')}>
            <FaPencil size={15} />
          </RowAction>
          <RowAction
            label={`Convertir ${row.numero} en venta`}
            tone="success"
            disabled={row.estado !== 'PENDIENTE'}
            // El motivo nombra la venta: "ya fue convertido" deja buscandola.
            disabledReason={
              row.notaVentaNumero
                ? `Ya es la venta ${row.notaVentaNumero}. Anúlala para rehacerla.`
                : 'Está anulado'
            }
            onClick={() => void conPedidoCompleto(row.id, setConfirmando)}
            sinPermiso={!puede('fact.pedidos', 'confirmar')}>
            <FaBagShopping size={15} />
          </RowAction>
          <RowAction
            label={
              row.noEntregadoMotivo
                ? `Quitar la marca de no entregado de ${row.numero}`
                : `Marcar ${row.numero} como no entregado`
            }
            tone="warning"
            disabled={row.estado !== 'PENDIENTE'}
            disabledReason="Solo un pedido pendiente puede marcarse como no entregado"
            onClick={() => (row.noEntregadoMotivo ? quitarNoEntregado(row) : void conPedidoCompleto(row.id, setNoEntregando))}
            sinPermiso={!puede('fact.pedidos', 'confirmar')}>
            <PackageX size={15} />
          </RowAction>
          <RowAction
            label={`Anular ${row.numero}`}
            tone="danger"
            disabled={row.estado !== 'PENDIENTE'}
            disabledReason={row.estado === 'CONFIRMADO' ? 'Ya generó su venta: anula esa' : 'Ya está anulado'}
            onClick={() => anularPedido(row)}
            sinPermiso={!puede('fact.pedidos', 'anular')}>
            <FaRotateLeft size={15} />
          </RowAction>
        </>
      )}
    >
      <Modal
        open={detalleAbierto !== null}
        title={detalleAbierto ? `${detalleAbierto.numero} · ${detalleAbierto.cliente}` : ''}
        description={
          detalleAbierto ? `Emisión ${fechaCorta(detalleAbierto.fecha)}` : undefined
        }
        onClose={() => setDetalleAbierto(null)}
        size="lg"
      >
        {detalleAbierto && (
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
              {detalleAbierto.estado !== 'PENDIENTE' && estadoPedidoBadge(detalleAbierto.estado)}
              {detalleAbierto.condicionPago === 'CREDITO' ? (
                <Badge tone="warning">Crédito · se deja fiado</Badge>
              ) : (
                <Badge tone="success">Contado · se cobra al entregar</Badge>
              )}
            </div>

            {detalleAbierto.detalle.some((l) => l.anulado) && (
              <p className="text-xs text-ink-soft">
                Se quitaron productos al editar este pedido — quedan solo en "Ver historial".
              </p>
            )}

            {detalleAbierto.noEntregadoMotivo && (
              <Alert tone="warning">
                No se entregó: {detalleAbierto.noEntregadoMotivo}
                {detalleAbierto.noEntregadoObservacion && ` — ${detalleAbierto.noEntregadoObservacion}`}
              </Alert>
            )}

            {detalleAbierto.reservaStock && (
              <p className="rounded-field bg-brand-soft px-3 py-2 text-xs font-medium text-brand">
                Stock reservado en {detalleAbierto.almacen}
              </p>
            )}

            <TablaProductosDetalle<LineaVentaResponse>
              filas={detalleAbierto.detalle.filter((l) => !l.anulado)}
              rowKey={(l) => l.id}
              titulo={(l) => l.producto}
              subtitulo={(l) => `${l.codigo} · ${l.presentacion ?? l.unidadBase}`}
              grupos={[
                [
                  { key: 'cant', label: 'Cant.', render: (l) => `${l.cantidadPresentacion}` },
                  // El pactado por presentacion, que es el que se cobro y el
                  // que sale en el papel; el de unidad base es derivado.
                  {
                    key: 'precio',
                    label: 'Precio',
                    render: (l) => `S/ ${l.precioPresentacion.toFixed(2)}`,
                  },
                  { key: 'subtotal', label: 'Subtotal', render: (l) => `S/ ${l.subtotal.toFixed(2)}` },
                ] satisfies ColumnaDetalleProducto<LineaVentaResponse>[],
              ]}
            />

            <ResumenDocumento total={detalleAbierto.total} />

            {detalleAbierto.notaVentaNumero && (
              <p className="text-sm text-ink-soft">
                <span className="font-semibold text-ink-muted">Nota de venta: </span>
                {detalleAbierto.notaVentaNumero}
              </p>
            )}

            {detalleAbierto.observacion && (
              <p className="text-sm text-ink-soft">
                <span className="font-semibold text-ink-muted">Observación: </span>
                {detalleAbierto.observacion}
              </p>
            )}
          </div>
        )}
      </Modal>

      <Modal
        open={historialAbierto !== null}
        title={historialAbierto ? `Historial de ${historialAbierto.numero}` : ''}
        description={historialAbierto ? historialAbierto.cliente : undefined}
        onClose={() => setHistorialAbierto(null)}
        size="xl"
      >
        <HistorialCambios registros={historial} cargando={historialCargando} />
      </Modal>

      <EntregaPedidoModal
        pedido={confirmando}
        almacenes={almacenes}
        productos={productos}
        onClose={() => setConfirmando(null)}
        onHecho={(mensaje) => {
          setConfirmando(null)
          void cargar()
          toast.exito(mensaje)
        }}
      />

      <NoEntregadoModal
        pedido={noEntregando}
        onClose={() => setNoEntregando(null)}
        onHecho={() => {
          setNoEntregando(null)
          void cargar()
          toast.exito('Pedido marcado como no entregado.')
        }}
      />

      {dialogo}
    </ListPage>
  )
}
