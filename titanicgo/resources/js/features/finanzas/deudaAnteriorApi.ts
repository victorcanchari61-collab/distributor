import { api } from '../../lib/apiClient'

export type TipoDeudaAnterior = 'COBRAR' | 'PAGAR'

export interface DeudaAnterior {
  id: number
  tipo: TipoDeudaAnterior
  origenId: number
  documento: string
  nombre: string
  fecha: string
  vencimiento: string | null
  total: number
  pagado: number
  saldo: number
  /** La ruta del cliente (solo en las de cobrar). */
  ruta: string | null
  diasVencida: number
  fechaImportacion: string
}

export interface DeudaAnteriorFicha extends DeudaAnterior {
  detalle: { producto: string; unidad: string | null; cantidad: number; precio: number; subtotal: number }[]
  pagos: {
    id: number
    fecha: string
    monto: number
    metodo: string
    delSistemaAnterior: boolean
    anulado: boolean
    usuario: string | null
    nota: string | null
  }[]
}

export interface ResumenDeudasAnteriores {
  porCobrar: number
  deudasPorCobrar: number
  porPagar: number
  deudasPorPagar: number
  /** Quien mira es un vendedor: ve solo las de cobrar de sus rutas. */
  soloMisRutas: boolean
  cobrado: number
  pagado: number
}

/** Una deuda leída del respaldo del sistema anterior, lista para subir. */
export interface DeudaImportada {
  tipo: TipoDeudaAnterior
  origenId: number
  documento: string
  nombre: string
  fecha: string
  vencimiento: string | null
  total: number
  /** DNI/RUC del cliente allá: solo para hallar su ruta de hoy (no se guarda). */
  documentoCliente?: string | null
  /** La ruta que tenía allá ("3"). */
  rutaAnterior?: string | null
  detalle: { producto: string; unidad: string | null; cantidad: number; precio: number; subtotal: number }[]
  pagos: { fecha: string; monto: number; metodo: string }[]
}

export interface ImportarDeudasResultado {
  creadas: number
  yaEstaban: number
  omitidas: number
  rutasActualizadas: number
}

export const deudaAnteriorApi = {
  listar: (tipo: TipoDeudaAnterior, saldadas = false) =>
    api.get<DeudaAnterior[]>(`/deuda-anterior?tipo=${tipo}${saldadas ? '&saldadas=true' : ''}`),
  resumen: () => api.get<ResumenDeudasAnteriores>('/deuda-anterior/resumen'),
  ficha: (id: number) => api.get<DeudaAnteriorFicha>(`/deuda-anterior/${id}`),
  importar: (deudas: DeudaImportada[]) => api.post<ImportarDeudasResultado>('/deuda-anterior/importar', { deudas }),
  registrarPago: (id: number, body: { metodoPagoId: number; monto: number; desdeBoveda: boolean; nota?: string }) =>
    api.post<DeudaAnteriorFicha>(`/deuda-anterior/${id}/pagos`, body),
  anularPago: (pagoId: number) => api.post<DeudaAnteriorFicha>(`/deuda-anterior/pagos/${pagoId}/anular`),
}
