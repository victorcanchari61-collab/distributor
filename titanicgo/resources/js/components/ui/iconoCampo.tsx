import {
  AlignLeft,
  AtSign,
  Banknote,
  Barcode,
  BadgeCheck,
  Building2,
  CalendarDays,
  Car,
  Clock,
  FolderTree,
  Globe,
  Hash,
  IdCard,
  KeyRound,
  Landmark,
  Layers,
  ListChecks,
  Lock,
  Map as Mapa,
  MapPin,
  MessageSquareText,
  Package,
  Palette,
  PenLine,
  Percent,
  Phone,
  Receipt,
  Route,
  Ruler,
  Search,
  Store,
  Tag,
  Truck,
  UserRound,
  Warehouse,
  Weight,
} from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import type { FieldSize } from './Input'

/** Sin tildes ni mayúsculas, para que "Teléfono" y "telefono" caigan en la misma regla. */
const normalizar = (texto: string) =>
  texto
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()

/*
 * Qué ícono lleva un campo según lo que dice su etiqueta. El orden importa: gana la primera regla que calza, así que
 * las más específicas van arriba ("razón social" antes que "nombre", "descuento" antes que "monto").
 */
const REGLAS: [RegExp, LucideIcon][] = [
  [/contrasen|clave|password/, Lock],
  [/token|api key|secreto/, KeyRound],
  [/correo|e-?mail/, AtSign],
  [/telefono|celular|whatsapp|movil/, Phone],
  [/hora\b|horario/, Clock],
  [/fecha|vence|vencimiento|nacimiento|desde|hasta|dia\b/, CalendarDays],
  [/buscar/, Search],
  [/razon social|empresa|negocio|proveedor|banco emisor/, Building2],
  [/\bbanco|cuenta|cci\b|interbancari/, Landmark],
  [/usuario|apellido|conductor|chofer|contacto|responsable|vendedor|cliente|persona|empleado|titular/, UserRound],
  [/documento|dni|ruc\b|\bce\b|pasaporte/, IdCard],
  [/licencia|brevete|certificado/, BadgeCheck],
  [/placa|vehiculo|camion/, Car],
  [/flota|transporte|reparto/, Truck],
  [/direccion|domicilio|ubicacion|lugar|referencia/, MapPin],
  [/distrito|provincia|departamento|ciudad|zona|ubigeo|pais/, Mapa],
  [/ruta/, Route],
  [/mercado|tienda|local|sucursal/, Store],
  [/almacen|deposito|bodega/, Warehouse],
  [/descuento|porcentaje|igv|tasa|interes|comision|margen|%/, Percent],
  [/precio|monto|total|costo|importe|pago|sueldo|salario|soles|adelanto|saldo|efectivo|deuda|valor|tarifa|cuota|abono/, Banknote],
  [/serie|correlativo|comprobante|factura|boleta|recibo|voucher|operacion/, Receipt],
  [/codigo|sku|barra/, Barcode],
  [/peso|kilo|\bkg\b/, Weight],
  [/medida|largo|ancho|alto|capacidad|volumen|litro/, Ruler],
  [/cantidad|stock|unidades|minimo|maximo|piso|nivel/, Package],
  [/factor|presentacion|contenido|equivale/, Layers],
  [/categoria|grupo|familia|tipo/, FolderTree],
  [/marca|nombre|titulo|etiqueta|alias/, Tag],
  [/color/, Palette],
  [/web|url|enlace|link|sitio/, Globe],
  [/descripcion|detalle/, AlignLeft],
  [/observacion|nota|comentario|motivo|mensaje|asunto|glosa|concepto/, MessageSquareText],
  [/numero|nro|n°|orden|posicion|anio|ano\b|mes\b|dias|meses|plazo/, Hash],
  [/item|lista|paso/, ListChecks],
]

const TAMANO: Record<FieldSize, number> = { sm: 14, md: 15, lg: 18 }

/**
 * El ícono que le toca a un campo por su etiqueta (o su placeholder) y su tipo. Siempre devuelve uno: lo que no calza
 * con ninguna regla lleva un lápiz, que dice "aquí se escribe". Así todos los campos del sistema tienen ícono sin
 * tocar cada pantalla; la que quiera otro lo pasa con `icon` (o `icon={null}` para ninguno).
 */
export function iconoDeCampo(texto: string | undefined, tipo: string | undefined, size: FieldSize = 'md') {
  const t = normalizar(texto ?? '')
  let Icono: LucideIcon | undefined
  if (tipo === 'password') Icono = Lock
  else if (tipo === 'email') Icono = AtSign
  else if (tipo === 'tel') Icono = Phone
  else if (tipo === 'date' || tipo === 'datetime-local' || tipo === 'month') Icono = CalendarDays
  else if (tipo === 'time') Icono = Clock
  else if (tipo === 'search') Icono = Search
  Icono ??= REGLAS.find(([regla]) => regla.test(t))?.[1]
  Icono ??= tipo === 'number' ? Hash : PenLine
  return <Icono size={TAMANO[size]} aria-hidden />
}
