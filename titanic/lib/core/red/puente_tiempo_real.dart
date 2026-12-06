import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../features/compras/estado/compras_controlador.dart';
import '../../features/crm/estado/crm_controlador.dart'
    show
        agendaProvider,
        caidaProvider,
        fichaClienteProvider,
        gestionesClienteProvider,
        sinVentasProvider,
        vendedoresCaidaProvider,
        zonasProvider;
import '../../features/dashboard/estado/dashboard_controlador.dart'
    show
        cobranzaDashboardProvider,
        comprasDashboardProvider,
        inventarioDashboardProvider,
        rentabilidadDashboardProvider,
        repartoDashboardProvider,
        ventasDashboardProvider;
import '../../features/dashboard/estado/dashboard_modulos_controlador.dart';
import '../../features/facturacion/estado/comprobantes_controlador.dart'
    show comprobantesProvider;
import '../../features/tms/estado/despachos_controlador.dart'
    show
        despachosProvider,
        disponiblesProvider,
        recorridoVehiculoProvider,
        resumenDespachosProvider;
import '../../features/tms/estado/novedades_controlador.dart'
    show novedadesProvider, resumenNovedadesProvider;
import '../../features/dms/estado/dms_controlador.dart';
import '../../features/config/estado/config_controlador.dart';
import '../../features/facturacion/estado/facturacion_controlador.dart';
import '../../features/finanzas/estado/deudas_anteriores_controlador.dart';
import '../../features/finanzas/estado/finanzas_controlador.dart';
import '../../features/finanzas/estado/mi_caja_controlador.dart';
import '../../features/finanzas/estado/tesoreria_controlador.dart';
import '../../features/finanzas/estado/ganancia_controlador.dart';
import '../../features/inventario/estado/inventario_controlador.dart';
import '../../features/maestros/estado/maestros_controlador.dart';
import '../../features/rrhh/estado/adelantos_controlador.dart';
import '../../features/rrhh/estado/asistencia_controlador.dart';
import '../../features/rrhh/estado/planilla_controlador.dart';
// Dos modulos declaran rutasProvider —el de clientes y el de reparto—: aqui se
// usa el de TMS con prefijo para no confundirlos.
import '../../features/tms/estado/tms_controlador.dart' as tms;
import '../../features/ventas/estado/ventas_controlador.dart';
import '../../features/alertas/estado/alertas_controlador.dart';
import '../permisos/permisos.dart';

/// Qué hay que volver a pedir cuando cambia cada módulo.
///
/// Está en un solo sitio y no repartido por las pantallas porque son treinta y
/// ocho: con una línea por pantalla, la mitad se habría quedado sin enganchar y
/// nadie lo notaría hasta que un vendedor cobrara con un precio viejo.
///
/// El nombre del módulo es el mismo que emite el backend en `AvisarAsync`, así
/// que agregar uno nuevo es agregar una fila aquí.
///
/// Se invalidan también los derivados que dependen de otro módulo: un precio
/// que cambia afecta a la lista de precios, y un movimiento de stock afecta al
/// kardex y a lo disponible para prometer.
final Map<String, List<ProviderOrFamily>> _providersPorModulo = {
  // --- Lo que un vendedor necesita al día mientras toma un pedido ---
  'productos': [
    maestrosDashboardProvider,
    productosProvider,
    stockProvider,
    stockDisponibleProvider,
  ],
  'listasprecio': [listasPrecioProvider, preciosListaActivaProvider],
  // gananciasProvider: el costo de lo vendido sale de los movimientos de stock.
  'stock': [
    stockProvider,
    stockDisponibleProvider,
    kardexProvider,
    lotesProvider,
    gananciasProvider,
    inventarioDashboardProvider,
    rentabilidadDashboardProvider,
    sinVentasProvider,
  ],
  'kardex': [kardexProvider, stockProvider, stockDisponibleProvider],

  // --- Documentos ---
  // Un pedido nuevo tacha la visita de ese cliente.
  'pedidos': [
    visitasDashboardProvider,
    pedidosProvider,
    stockDisponibleProvider,
    visitasProvider,
    resumenVisitasProvider,
    ventasDashboardProvider,
    repartoDashboardProvider,
    disponiblesProvider,
  ],
  // Las manda el cliente desde el portal web; se atienden al crear el pedido.
  'cotizaciones': [cotizacionesProvider],
  'notasventa': [
    crmDashboardProvider,
    notasVentaProvider,
    cuentasPorCobrarProvider,
    detalleCierreProvider,
    miCajaProvider,
    movimientosMiCajaProvider,
    movimientosDigitalesProvider,
    estadoResultadosProvider,
    gananciasProvider,
    stockProvider,
    kardexProvider,
    comprobantesProvider,
    // Los tableros y el CRM se calculan sobre lo vendido.
    ventasDashboardProvider,
    rentabilidadDashboardProvider,
    cobranzaDashboardProvider,
    repartoDashboardProvider,
    caidaProvider,
    vendedoresCaidaProvider,
    zonasProvider,
    sinVentasProvider,
    fichaClienteProvider,
  ],
  'devoluciones': [
    visitasDashboardProvider,
    devolucionesProvider,
    notasVentaProvider,
    stockProvider,
    kardexProvider,
    ventasDashboardProvider,
    caidaProvider,
  ],
  // Facturas, boletas y notas: el estado ante SUNAT cambia después de emitir.
  'comprobantes': [comprobantesProvider],
  'compras': [
    comprasProvider,
    cuentasPorPagarProvider,
    movimientosDigitalesProvider,
    comprasDashboardProvider,
  ],
  'ordenescompra': [ordenesCompraProvider, comprasProvider],
  // Una solicitud enviada, rechazada o atendida es una alerta para quien la atiende y para quien la pidio.
  'solicitudescompra': [solicitudesCompraProvider, alertasProvider],
  'recepciones': [
    recepcionesProvider,
    comprasProvider,
    stockProvider,
    kardexProvider,
    comprasDashboardProvider,
  ],
  // Una devolucion al proveedor cambia la compra, el stock y puede dejar saldo a favor.
  'devolucionesproveedor': [
    devolucionesProveedorProvider,
    comprasProvider,
    saldosFavorProvider,
    stockProvider,
    kardexProvider,
  ],
  'saldosproveedor': [
    saldosFavorProvider,
    cuentasPorPagarProvider,
    comprasDashboardProvider,
  ],
  'ajustes': [
    ajustesProvider,
    stockProvider,
    kardexProvider,
    inventarioDashboardProvider,
  ],
  // Mover o reubicar mercadería cambia el plano y la ubicación de cada producto.
  'ubicaciones': [ubicacionesProvider, planoAlmacenProvider],
  'transferencias': [transferenciasProvider, stockProvider, kardexProvider],
  'prestamos': [prestamosProvider, stockProvider, kardexProvider],

  // --- Catálogos ---
  // El dia de visita y la ruta salen del cliente: cambiarlos rehace la lista.
  'clientes': [
    maestrosDashboardProvider,
    visitasDashboardProvider,
    clientesProvider,
    visitasProvider,
    resumenVisitasProvider,
    caidaProvider,
    zonasProvider,
  ],
  // --- CRM ---
  // Una gestión registrada mueve la agenda, la ficha del cliente y su estado en Clientes con caída.
  'seguimientos': [
    crmDashboardProvider,
    agendaProvider,
    gestionesClienteProvider,
    fichaClienteProvider,
    caidaProvider,
  ],
  // Recalcular las categorías cambia la letra de cada cliente.
  'categorizacion': [crmDashboardProvider, caidaProvider, fichaClienteProvider],
  'proveedores': [maestrosDashboardProvider, proveedoresProvider],
  // El selector del formulario de usuario sale de `opciones`, no del listado:
  // se invalidan los dos o el que acaban de dar de alta no se podria elegir
  // hasta salir y volver a entrar.
  'empleados': [
    rrhhDashboardProvider,
    empleadosProvider,
    empleadosOpcionesProvider,
    usuariosProvider,
    planillaSemanaProvider,
    empleadosAsistenciaProvider,
  ],

  // --- RR. HH. ---
  'asistencia': [
    rrhhDashboardProvider,
    asistenciasProvider,
    resumenAsistenciaProvider,
  ],
  'feriados': [feriadosProvider],
  'planillas': [
    rrhhDashboardProvider,
    planillaSemanaProvider,
    historialPlanillasProvider,
  ],
  'adelantos': [
    rrhhDashboardProvider,
    adelantosProvider,
    resumenAdelantosProvider,
    adelantoProvider,
    empleadosAdelantoProvider,
  ],
  'categorias': [categoriasProvider, productosProvider],
  'marcas': [marcasProvider, productosProvider],
  'unidades': [unidadesProvider, productosProvider],
  'almacenes': [almacenesProvider, almacenesOpcionesProvider, stockProvider],
  'motivos': [motivosProvider, ajustesProvider],
  'metodospago': [metodosPagoProvider],
  'cuentasfinancieras': [
    miCajaProvider,
    movimientosMiCajaProvider,
    movimientosDineroProvider,
    estadoResultadosProvider,
    cuentasFinancierasProvider,
    // Cuántas cuentas tiene cada banco: cambia al crear o editar una cuenta.
    bancosCatalogoProvider,
  ],
  'gastosoperativos': [
    miCajaProvider,
    movimientosMiCajaProvider,
    movimientosDineroProvider,
    estadoResultadosProvider,
    pendientesProvider,
    recurrentesProvider,
    categoriasFinanzasProvider,
  ],
  'bancos': [bancosCatalogoProvider, cuentasFinancierasProvider],
  // Verificar o rechazar un cobro cambia su estado en Mi Caja.
  'cierrescaja': [
    cierresCajaProvider,
    detalleCierreProvider,
    movimientosDigitalesProvider,
    cobranzaDashboardProvider,
  ],
  'financiamientos': [prestamosRecibidosProvider],
  // Lo que quedó por cobrar del sistema anterior: otro vendedor cobró, o se subió el respaldo.
  'deudasanteriores': [
    deudasAnterioresProvider,
    resumenDeudasAnterioresProvider,
    fichaDeudaAnteriorProvider,
  ],
  'mercados': [tms.mercadosProvider, clientesProvider],
  'rutas': [tms.rutasProvider, rutasProvider, clientesProvider],
  'flota': [
    tms.vehiculosProvider,
    tms.resumenFlotaProvider,
    tms.tiposVehiculoProvider,
  ],
  'conductores': [
    tms.conductoresProvider,
    tms.resumenConductoresProvider,
    tms.vehiculosProvider,
  ],
  // --- Reparto ---
  'despachos': [
    despachosProvider,
    resumenDespachosProvider,
    disponiblesProvider,
    repartoDashboardProvider,
  ],
  'novedades': [
    novedadesProvider,
    resumenNovedadesProvider,
    repartoDashboardProvider,
  ],
  // El recorrido de un vehículo propone las rutas al armar el despacho.
  'recorridos': [recorridoVehiculoProvider],

  // Los datos de la empresa salen en la cabecera de cada papel: si cambian el
  // RUC o la direccion, lo que se imprima despues tiene que decir lo nuevo.
  'empresas': [empresasProvider],

  // --- Quién puede hacer qué ---
  // alertasProvider: un acceso pedido es una alerta mas para quien lo aprueba.
  // solicitudesProvider: alguien pide un permiso desde otro equipo y la
  // bandeja lo muestra sola; sin esto habria que salir y volver a entrar,
  // y quien espera al otro lado no sabe cuanto esperar.
  'permisos': [
    configDashboardProvider,
    misPermisosProvider,
    usuariosProvider,
    rolesProvider,
    alertasProvider,
    solicitudesProvider,
  ],
  'roles': [
    configDashboardProvider,
    misPermisosProvider,
    rolesProvider,
    usuariosProvider,
  ],
  // Enlazar una cuenta a una ficha cambia quien tiene usuario en Empleados, y
  // deja ocupada esa opcion para el resto.
  'usuarios': [
    configDashboardProvider,
    usuariosProvider,
    empleadosProvider,
    empleadosOpcionesProvider,
  ],
};

/// Vuelve a pedir lo que ese módulo dejó viejo.
///
/// Invalidar y no recargar a mano: Riverpod vuelve a pedir solo lo que alguna
/// pantalla esté mirando, así que un cambio de compras no dispara llamadas si
/// nadie tiene compras abierto.
void refrescarPorCambio(WidgetRef ref, String modulo) {
  for (final provider in _providersPorModulo[modulo] ?? const []) {
    ref.invalidate(provider);
  }
}

/// Los módulos que el puente sabe refrescar.
Iterable<String> get modulosEscuchados => _providersPorModulo.keys;
