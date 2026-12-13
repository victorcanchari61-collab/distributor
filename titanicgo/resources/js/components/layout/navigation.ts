import type { LucideIcon } from 'lucide-react'
import {
  History,
  MessageSquareQuote,
  ArrowLeftRight,
  FileBarChart,
  Banknote,
  BookOpen,
  Boxes,
  Building2,
  CalendarCheck,
  CalendarDays,
  ClipboardCheck,
  ClipboardList,
  ClipboardPen,
  Coins,
  Contact,
  CreditCard,
  FileMinus,
  FilePlus,
  FileText,
  HandCoins,
  HeartHandshake,
  TrendingDown,
  TrendingUp,
  LayoutDashboard,
  BarChart3,
  Hash,
  IdCard,
  Landmark,
  LayoutGrid,
  MapPin,
  Package,
  PackageCheck,
  PackageOpen,
  PackageX,
  Tags,
  PackagePlus,
  PackageSearch,
  PiggyBank,
  Receipt,
  Ticket,
  ReceiptText,
  Repeat,
  Route,
  ScrollText,
  Settings,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Sliders,
  Store,
  Undo2,
  Truck,
  UserCog,
  UserSearch,
  UsersRound,
  Users,
  Warehouse,
  Wallet,
} from 'lucide-react'

/** Clave de color: coincide con los `data-sys` de styles/systems.css. */
export type SysKey =
  | 'brand'
  | 'maestros'
  | 'compras'
  | 'inv'
  | 'finanzas'
  | 'fact'
  | 'tms'
  | 'dms'
  | 'crm'
  | 'rrhh'
  | 'config'
  | 'dashboard'

export interface NavItem {
  id: string
  label: string
  icon: LucideIcon
  badge?: string
  /** Marca las vistas que todavia no existen. */
  pending?: boolean
  /** No se pinta en el sider (queda reservada para mas adelante, o vive como pestaña de otra). */
  hidden?: boolean
  /**
   * Otros submodulos que viven DENTRO de esta pantalla, como pestañas: Metodos de pago dentro de
   * Bancos. Cada uno conserva su permiso, asi que la entrada se muestra y se abre si se puede ver
   * este o cualquiera de esos; la pantalla enseña solo las pestañas que tocan.
   */
  incluye?: string[]
}

export interface NavGroup {
  id: string
  label: string
  sys: SysKey
  icon: LucideIcon
  items: NavItem[]
}

/**
 * Modulos y submodulos del sistema.
 *
 * Clientes y Proveedores viven en Maestros porque los consumen varios
 * sistemas: al cliente lo factura Facturacion, lo visita DMS y lo entrega TMS;
 * al proveedor le compra Compras y le recepciona Inventario. Un solo lugar
 * donde crearlos y editarlos, los demas modulos solo los seleccionan.
 */
export const NAV_GROUPS: NavGroup[] = [
  // Cada módulo empieza por su tablero ("Resumen"): lo que se mira antes de entrar a operar. Los indicadores que cruzan
  // módulos (rentabilidad, productos sin ventas, mercados y rutas) se agrupan aparte, en Dashboard.
  {
    id: 'dashboard',
    label: 'Dashboard',
    sys: 'dashboard',
    icon: LayoutDashboard,
    items: [
      { id: 'dashboard.rentabilidad', label: 'Rentabilidad', icon: TrendingUp },
      { id: 'dashboard.sinventas', label: 'Productos sin ventas', icon: PackageX },
      { id: 'dashboard.zonas', label: 'Mercados y rutas', icon: BarChart3 },
    ],
  },
  {
    id: 'maestros',
    label: 'Maestros',
    sys: 'maestros',
    icon: LayoutGrid,
    items: [
      { id: 'dashboard.maestros', label: 'Resumen', icon: LayoutDashboard },
      { id: 'maestros.clientes', label: 'Clientes', icon: Contact },
      { id: 'maestros.proveedores', label: 'Proveedores', icon: Building2 },
      { id: 'maestros.productos', label: 'Productos', icon: Package },
      { id: 'maestros.catalogo', label: 'Catálogo', icon: BookOpen },
    ],
  },
  {
    id: 'compras',
    label: 'Compras',
    sys: 'compras',
    icon: ShoppingCart,
    // El flujo manda el orden: se emite una orden al proveedor, cuando este
    // la confirma se convierte en compra, y al llegar la mercaderia se
    // registra la recepcion.
    items: [
      // El tablero del módulo va primero: lo que se mira antes de entrar a operar.
      { id: 'dashboard.compras', label: 'Resumen', icon: LayoutDashboard },
      { id: 'compras.solicitudes', label: 'Solicitudes de compra', icon: ClipboardPen },
      { id: 'compras.ordenes', label: 'Órdenes de compra', icon: ClipboardList },
      { id: 'compras.compras', label: 'Mis compras', icon: ShoppingBag },
      { id: 'compras.recepciones', label: 'Recepciones', icon: PackageCheck },
      { id: 'compras.devoluciones', label: 'Devoluciones a proveedor', icon: Undo2 },
    ],
  },
  {
    id: 'inv',
    label: 'Inventario',
    sys: 'inv',
    icon: Boxes,
    items: [
      { id: 'dashboard.inventario', label: 'Resumen', icon: LayoutDashboard },
      { id: 'inv.almacenes', label: 'Almacenes', icon: Warehouse },
      { id: 'inv.ubicaciones', label: 'Ubicación de productos', icon: MapPin },
      { id: 'inv.plano', label: 'Plano del almacén', icon: LayoutGrid },
      { id: 'inv.stock', label: 'Stock por almacén', icon: PackageSearch },
      { id: 'inv.kardex', label: 'Kardex', icon: PackagePlus },
      { id: 'inv.ajustes', label: 'Ajustes de inventario', icon: ClipboardCheck },
      { id: 'inv.transferencias', label: 'Transferencias', icon: Truck },
      { id: 'inv.prestamos', label: 'Préstamos', icon: HandCoins },
      { id: 'inv.lotes', label: 'Lotes y vencimientos', icon: CalendarDays },
      { id: 'inv.conteos', label: 'Conteos cíclicos', icon: ClipboardCheck },
    ],
  },
  {
    id: 'fact',
    label: 'Facturación',
    sys: 'fact',
    icon: ReceiptText,
    // Los comprobantes electronicos (factura, boleta, notas de credito y debito) se emiten desde la nota de venta
    // y cada tipo se consulta en su propia vista. Las series se configuran en Configuracion > Empresas.
    items: [
      { id: 'dashboard.ventas', label: 'Resumen', icon: LayoutDashboard },
      { id: 'fact.pedidos', label: 'Pedidos', icon: ClipboardList },
      // Lo que mandan los clientes desde el portal: se atienden jalándolas al crear el pedido.
      { id: 'fact.cotizaciones', label: 'Cotizaciones', icon: MessageSquareQuote },
      { id: 'fact.notaventa', label: 'Notas de venta', icon: FileText },
      { id: 'fact.precios', label: 'Listas de precios', icon: Banknote },
      { id: 'fact.facturas', label: 'Facturas', icon: Receipt },
      { id: 'fact.boletas', label: 'Boletas', icon: Ticket },
      { id: 'fact.notascredito', label: 'Notas de crédito', icon: FileMinus },
      { id: 'fact.notasdebito', label: 'Notas de débito', icon: FilePlus },
    ],
  },
  {
    id: 'finanzas',
    label: 'Finanzas',
    sys: 'finanzas',
    icon: Landmark,
    items: [
      { id: 'dashboard.cobranza', label: 'Resumen', icon: LayoutDashboard },
      { id: 'finanzas.caja', label: 'Mi Caja', icon: HandCoins },
      { id: 'finanzas.cajas', label: 'Cajas', icon: Users },
      { id: 'finanzas.cierres', label: 'Cierres de caja', icon: ClipboardCheck },
      { id: 'finanzas.bancos', label: 'Bancos', icon: Landmark, incluye: ['finanzas.metodospago'] },
      // Es una pestaña de Bancos: no va en el menu, pero sigue siendo un submodulo con su permiso.
      { id: 'finanzas.metodospago', label: 'Métodos de pago', icon: Coins, hidden: true },
      { id: 'finanzas.cobrar', label: 'Cuentas por cobrar', icon: Wallet },
      { id: 'finanzas.pagar', label: 'Cuentas por pagar', icon: CreditCard },
      // Lo que quedó por cobrar y por pagar en el sistema viejo: se sube una vez y se salda aquí.
      { id: 'finanzas.deudasanteriores', label: 'Deudas anteriores', icon: History },
      { id: 'finanzas.ganancias', label: 'Mis ganancias', icon: TrendingUp },
      { id: 'finanzas.resultados', label: 'Estado de resultados', icon: FileBarChart },
      { id: 'finanzas.movimientos', label: 'Movimientos', icon: ArrowLeftRight },
      { id: 'finanzas.operativos', label: 'Ingresos y egresos', icon: Repeat },
      { id: 'finanzas.financiamiento', label: 'Préstamos recibidos', icon: PiggyBank },
    ],
  },
  {
    id: 'tms',
    label: 'TMS',
    sys: 'tms',
    icon: Truck,
    items: [
      { id: 'dashboard.reparto', label: 'Resumen', icon: LayoutDashboard },
      { id: 'tms.mercados', label: 'Mercados', icon: Store },
      { id: 'tms.rutas', label: 'Rutas', icon: Route },
      { id: 'tms.flota', label: 'Flota', icon: Truck },
      { id: 'tms.conductores', label: 'Conductores', icon: IdCard },
      { id: 'tms.despachos', label: 'Despachos', icon: PackageOpen },
      { id: 'tms.novedades', label: 'Novedades', icon: PackageX },
      { id: 'tms.motivos', label: 'Motivos de novedad', icon: Tags },
    ],
  },
  {
    id: 'dms',
    label: 'DMS',
    sys: 'dms',
    icon: Store,
    items: [
      { id: 'dashboard.visitas', label: 'Resumen', icon: LayoutDashboard },
      { id: 'dms.visitas', label: 'Visitas', icon: Store },
      { id: 'dms.devoluciones', label: 'Devoluciones', icon: Undo2 },
      { id: 'dms.evidencias', label: 'Evidencias', icon: ClipboardCheck, pending: true, hidden: true },
    ],
  },
  {
    id: 'crm',
    label: 'CRM',
    sys: 'crm',
    icon: HeartHandshake,
    items: [
      { id: 'dashboard.crm', label: 'Resumen', icon: LayoutDashboard },
      { id: 'crm.seguimiento', label: 'Gestión y seguimiento', icon: UserSearch },
      { id: 'crm.caida', label: 'Clientes con caída', icon: TrendingDown },
      { id: 'crm.vendedores', label: 'Vendedores con caída', icon: UsersRound },
    ],
  },
  {
    id: 'rrhh',
    label: 'RR. HH.',
    sys: 'rrhh',
    icon: Users,
    items: [
      { id: 'dashboard.rrhh', label: 'Resumen', icon: LayoutDashboard },
      { id: 'rrhh.empleados', label: 'Empleados', icon: Users },
      { id: 'rrhh.asistencia', label: 'Asistencia', icon: CalendarCheck },
      { id: 'rrhh.planilla', label: 'Planilla semanal', icon: Wallet },
      { id: 'rrhh.adelantos', label: 'Adelantos', icon: HandCoins },
    ],
  },
  {
    id: 'config',
    label: 'Configuración',
    sys: 'config',
    icon: Settings,
    items: [
      { id: 'dashboard.config', label: 'Resumen', icon: LayoutDashboard },
      { id: 'config.usuarios', label: 'Usuarios', icon: UserCog },
      { id: 'config.roles', label: 'Roles', icon: IdCard },
      { id: 'config.accesos', label: 'Accesos', icon: ShieldCheck },
      { id: 'config.empresa', label: 'Empresa', icon: Building2 },
      { id: 'config.auditoria', label: 'Auditoría', icon: ScrollText },
      // Reservados: se muestran cuando el cliente decida usar facturacion.
      { id: 'config.series', label: 'Series de comprobantes', icon: Hash, pending: true, hidden: true },
      { id: 'config.parametros', label: 'Parámetros', icon: Sliders, pending: true, hidden: true },
    ],
  },
]

/** Color de sistema y titulo de una entrada del menu. */
export function resolveNav(itemId: string): { sys: SysKey; group?: NavGroup; item?: NavItem } {
  const group = NAV_GROUPS.find((g) => g.items.some((i) => i.id === itemId))
  if (!group) return { sys: 'brand' }
  return { sys: group.sys, group, item: group.items.find((i) => i.id === itemId) }
}

/**
 * Si una entrada se puede abrir: porque se puede ver ella, o alguno de los submodulos que lleva
 * dentro como pestañas.
 */
export function puedeAbrir(itemId: string, puedeVer: (submodulo: string) => boolean): boolean {
  if (puedeVer(itemId)) return true
  return (resolveNav(itemId).item?.incluye ?? []).some(puedeVer)
}

/** Primera vista del menu: la que se abre al entrar. */
export const NAV_DEFAULT = NAV_GROUPS[0].items[0].id

/**
 * Ruta de una entrada del menu. El id ya tiene la forma modulo.vista, asi que
 * 'config.usuarios' se convierte en '/config/usuarios' sin declarar nada mas.
 */
export function navPath(itemId: string) {
  return `/${itemId.split('.').join('/')}`
}

/** Id del menu a partir de la ruta del navegador. */
export function navIdFromPath(pathname: string) {
  return pathname.replace(/^\/+|\/+$/g, '').split('/').join('.')
}
