import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../compartido/widgets/app_shell.dart';
import '../../features/auth/estado/auth_controlador.dart';
import '../../features/compras/vistas/mis_compras_pagina.dart';
import '../../features/compras/vistas/ordenes_compra_pagina.dart';
import '../../features/compras/vistas/solicitudes_compra_pagina.dart';
import '../../features/compras/vistas/recepciones_pagina.dart';
import '../../features/compras/vistas/devoluciones_proveedor_pagina.dart';
import '../../features/config/vistas/accesos_pagina.dart';
import '../../features/config/vistas/auditoria_pagina.dart';
import '../../features/config/vistas/empresas_pagina.dart';
import '../../features/config/vistas/roles_pagina.dart';
import '../../features/config/vistas/usuarios_pagina.dart';
import '../../features/crm/vistas/caida_pagina.dart';
import '../../features/crm/vistas/seguimiento_pagina.dart';
import '../../features/crm/vistas/vendedores_caida_pagina.dart';
import '../../features/dashboard/vistas/sin_ventas_pagina.dart';
import '../../features/dashboard/vistas/zonas_pagina.dart';
import '../../features/dashboard/vistas/cobranza_dashboard_pagina.dart';
import '../../features/dashboard/vistas/compras_dashboard_pagina.dart';
import '../../features/dashboard/vistas/inventario_dashboard_pagina.dart';
import '../../features/dashboard/vistas/rentabilidad_dashboard_pagina.dart';
import '../../features/dashboard/vistas/reparto_dashboard_pagina.dart';
import '../../features/dashboard/vistas/ventas_dashboard_pagina.dart';
import '../../features/dashboard/vistas/maestros_dashboard_pagina.dart';
import '../../features/dashboard/vistas/visitas_dashboard_pagina.dart';
import '../../features/dashboard/vistas/crm_dashboard_pagina.dart';
import '../../features/dashboard/vistas/rrhh_dashboard_pagina.dart';
import '../../features/dashboard/vistas/config_dashboard_pagina.dart';
import '../../features/facturacion/vistas/listas_precios_pagina.dart';
import '../../features/finanzas/vistas/cuentas_por_cobrar_pagina.dart';
import '../../features/finanzas/vistas/deudas_anteriores_pagina.dart';
import '../../features/finanzas/vistas/cuentas_por_pagar_pagina.dart';
import '../../features/finanzas/vistas/mis_ganancias_pagina.dart';
import '../../features/finanzas/vistas/mi_caja_pagina.dart';
import '../../features/finanzas/vistas/bancos_pagina.dart';
import '../../features/finanzas/vistas/cajas_pagina.dart';
import '../../features/finanzas/vistas/cierres_caja_pagina.dart';
import '../../features/finanzas/vistas/ingresos_egresos_pagina.dart';
import '../../features/finanzas/vistas/estado_resultados_pagina.dart';
import '../../features/finanzas/vistas/movimientos_dinero_pagina.dart';
import '../../features/finanzas/vistas/prestamos_recibidos_pagina.dart';
import '../../features/inicio/vistas/inicio_pagina.dart';
import '../../features/inicio/vistas/pendiente_pagina.dart';
import '../../features/inventario/vistas/ajustes_pagina.dart';
import '../../features/inventario/vistas/almacenes_pagina.dart';
import '../../features/inventario/vistas/ubicacion_productos_pagina.dart';
import '../../features/inventario/vistas/plano_almacen_pagina.dart';
import '../../features/inventario/vistas/conteos_pagina.dart';
import '../../features/inventario/vistas/kardex_pagina.dart';
import '../../features/dms/vistas/devoluciones_pagina.dart';
import '../../features/dms/vistas/visitas_pagina.dart';
import '../../features/inventario/vistas/lotes_pagina.dart';
import '../../features/inventario/vistas/prestamos_pagina.dart';
import '../../features/inventario/vistas/stock_pagina.dart';
import '../../features/inventario/vistas/transferencias_pagina.dart';
import '../../features/maestros/vistas/clientes_pagina.dart';
import '../../features/maestros/vistas/empleados_pagina.dart';
import '../../features/rrhh/vistas/asistencia_pagina.dart';
import '../../features/rrhh/vistas/adelantos_pagina.dart';
import '../../features/rrhh/vistas/planilla_pagina.dart';
import '../../features/maestros/vistas/productos_pagina.dart';
import '../../features/maestros/vistas/proveedores_pagina.dart';
import '../../features/perfil/vistas/perfil_pagina.dart';
import '../../features/tms/vistas/conductores_pagina.dart';
import '../../features/tms/vistas/despachos_pagina.dart';
import '../../features/tms/vistas/flota_pagina.dart';
import '../../features/tms/vistas/mercados_pagina.dart';
import '../../features/tms/vistas/motivos_novedad_pagina.dart';
import '../../features/tms/vistas/novedades_pagina.dart';
import '../../features/tms/vistas/rutas_pagina.dart';
import '../../features/ventas/vistas/notas_venta_pagina.dart';
import '../../features/facturacion/vistas/comprobantes_pagina.dart';
import '../../features/ventas/vistas/pedidos_pagina.dart';
import '../../features/ventas/vistas/cotizaciones_pagina.dart';
import '../navegacion/menu.dart';
import '../permisos/puerta_permiso.dart';
import 'puerta_sesion.dart';

/// Rutas de la app.
///
/// La raiz la resuelve PuertaSesion segun el estado de la sesion, y el
/// `redirect` protege el resto: sin sesion, cualquier ruta vuelve a la raiz.
///
/// Y cada pantalla del menu pasa por `PuertaPermiso`: la sesion dice QUIEN eres,
/// el permiso dice a QUE puedes entrar. Sin eso, una ruta escrita a mano o
/// pegada por chat entraria igual aunque el menu la esconda.
///
/// Las rutas de los modulos se generan desde el menu: agregar una entrada en
/// `menu.dart` crea su ruta sin tocar este archivo.
final routerProvider = Provider<GoRouter>((ref) {
  return GoRouter(
    initialLocation: InicioPagina.ruta,
    redirect: (context, estado) {
      final sesion = ref.read(authProvider).estado;
      final enRaiz = estado.matchedLocation == InicioPagina.ruta;

      // La raiz se resuelve sola con PuertaSesion, que observa el estado: no se
      // redirige desde aqui para no depender de cuando termine la lectura del
      // almacen. El resto de rutas si se protege.
      if (enRaiz || sesion == EstadoSesion.cargando) return null;

      return sesion == EstadoSesion.invitado ? InicioPagina.ruta : null;
    },
    refreshListenable: _EscuchaAuth(ref),
    errorBuilder: (context, estado) => const AppShell(
      titulo: 'No encontrado',
      rutaActual: InicioPagina.ruta,
      child: PendientePagina(titulo: 'Esa pantalla no existe'),
    ),
    routes: [
      // La raiz muestra carga, login o inicio segun el estado de la sesion.
      GoRoute(
        path: InicioPagina.ruta,
        builder: (context, estado) => const PuertaSesion(),
      ),

      // Una ruta por cada vista del menu, generadas de la misma fuente que lo
      // pinta: el menu y la navegacion nunca se desincronizan.
      // Pantallas ya construidas.
      GoRoute(
        path: ClientesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ClientesPagina()),
      ),
      GoRoute(
        path: ProveedoresPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ProveedoresPagina()),
      ),
      GoRoute(
        path: ProductosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ProductosPagina()),
      ),
      GoRoute(
        path: EmpleadosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: EmpleadosPagina()),
      ),
      GoRoute(
        path: AsistenciaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AsistenciaPagina()),
      ),
      GoRoute(
        path: PlanillaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: PlanillaPagina()),
      ),
      GoRoute(
        path: AdelantosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AdelantosPagina()),
      ),
      GoRoute(
        path: AlmacenesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AlmacenesPagina()),
      ),
      GoRoute(
        path: UbicacionProductosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: UbicacionProductosPagina()),
      ),
      GoRoute(
        path: PlanoAlmacenPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: PlanoAlmacenPagina()),
      ),
      GoRoute(
        path: StockPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: StockPagina()),
      ),
      GoRoute(
        path: KardexPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: KardexPagina()),
      ),
      GoRoute(
        path: LotesPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: LotesPagina()),
      ),
      GoRoute(
        path: VisitasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: VisitasPagina()),
      ),
      GoRoute(
        path: DevolucionesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: DevolucionesPagina()),
      ),
      GoRoute(
        path: UsuariosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: UsuariosPagina()),
      ),
      GoRoute(
        path: RolesPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: RolesPagina()),
      ),
      GoRoute(
        path: EmpresasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: EmpresasPagina()),
      ),
      GoRoute(
        path: SolicitudesCompraPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: SolicitudesCompraPagina()),
      ),
      GoRoute(
        path: OrdenesCompraPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: OrdenesCompraPagina()),
      ),
      GoRoute(
        path: MisComprasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MisComprasPagina()),
      ),
      GoRoute(
        path: RecepcionesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: RecepcionesPagina()),
      ),
      GoRoute(
        path: DevolucionesProveedorPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: DevolucionesProveedorPagina()),
      ),
      GoRoute(
        path: AjustesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AjustesPagina()),
      ),
      GoRoute(
        path: TransferenciasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: TransferenciasPagina()),
      ),
      GoRoute(
        path: PrestamosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: PrestamosPagina()),
      ),
      GoRoute(
        path: ConteosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ConteosPagina()),
      ),
      GoRoute(
        path: ListasPreciosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ListasPreciosPagina()),
      ),
      GoRoute(
        path: AccesosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AccesosPagina()),
      ),
      GoRoute(
        path: AuditoriaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: AuditoriaPagina()),
      ),
      GoRoute(
        path: PedidosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: PedidosPagina()),
      ),
      GoRoute(
        path: CotizacionesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CotizacionesPagina()),
      ),
      GoRoute(
        path: NotasVentaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: NotasVentaPagina()),
      ),
      GoRoute(
        path: FacturasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: FacturasPagina()),
      ),
      GoRoute(
        path: BoletasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: BoletasPagina()),
      ),
      GoRoute(
        path: NotasCreditoPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: NotasCreditoPagina()),
      ),
      GoRoute(
        path: NotasDebitoPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: NotasDebitoPagina()),
      ),
      GoRoute(
        path: CuentasPorCobrarPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CuentasPorCobrarPagina()),
      ),
      GoRoute(
        path: DeudasAnterioresPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: DeudasAnterioresPagina()),
      ),
      GoRoute(
        path: MiCajaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MiCajaPagina()),
      ),
      GoRoute(
        path: CajasPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: CajasPagina()),
      ),
      GoRoute(
        path: BancosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: BancosPagina()),
      ),
      GoRoute(
        path: IngresosEgresosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: IngresosEgresosPagina()),
      ),
      GoRoute(
        path: CierresCajaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CierresCajaPagina()),
      ),
      GoRoute(
        path: EstadoResultadosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: EstadoResultadosPagina()),
      ),
      GoRoute(
        path: MovimientosDineroPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MovimientosDineroPagina()),
      ),
      GoRoute(
        path: PrestamosRecibidosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: PrestamosRecibidosPagina()),
      ),
      GoRoute(
        path: CuentasPorPagarPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CuentasPorPagarPagina()),
      ),
      GoRoute(
        path: MisGananciasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MisGananciasPagina()),
      ),
      GoRoute(
        path: MercadosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MercadosPagina()),
      ),
      GoRoute(
        path: RutasPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: RutasPagina()),
      ),
      GoRoute(
        path: FlotaPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: FlotaPagina()),
      ),
      GoRoute(
        path: ConductoresPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ConductoresPagina()),
      ),
      GoRoute(
        path: DespachosPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: DespachosPagina()),
      ),
      GoRoute(
        path: NovedadesPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: NovedadesPagina()),
      ),
      GoRoute(
        path: MotivosNovedadPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MotivosNovedadPagina()),
      ),

      // Los seis dashboards: cada uno con su propio permiso (dashboard.*).
      GoRoute(
        path: VentasDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: VentasDashboardPagina()),
      ),
      GoRoute(
        path: RentabilidadDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: RentabilidadDashboardPagina()),
      ),
      GoRoute(
        path: CobranzaDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CobranzaDashboardPagina()),
      ),
      GoRoute(
        path: ComprasDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ComprasDashboardPagina()),
      ),
      GoRoute(
        path: InventarioDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: InventarioDashboardPagina()),
      ),
      GoRoute(
        path: RepartoDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: RepartoDashboardPagina()),
      ),
      // Los Resumen de los módulos que no tenían tablero.
      GoRoute(
        path: MaestrosDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: MaestrosDashboardPagina()),
      ),
      GoRoute(
        path: VisitasDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: VisitasDashboardPagina()),
      ),
      GoRoute(
        path: CrmDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: CrmDashboardPagina()),
      ),
      GoRoute(
        path: RrhhDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: RrhhDashboardPagina()),
      ),
      GoRoute(
        path: ConfigDashboardPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: ConfigDashboardPagina()),
      ),

      // Las dos vistas del Dashboard que salen del CRM, y el CRM.
      GoRoute(
        path: SinVentasPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: SinVentasPagina()),
      ),
      GoRoute(
        path: ZonasPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: ZonasPagina()),
      ),
      GoRoute(
        path: SeguimientoPagina.ruta,
        // Los reportes la abren con el cliente ya elegido:
        // /crm/seguimiento?cliente=17&pestana=seguimiento
        builder: (context, estado) => PuertaPermiso(
          child: SeguimientoPagina(
            clienteId: int.tryParse(
              estado.uri.queryParameters['cliente'] ?? '',
            ),
            pestana: estado.uri.queryParameters['pestana'],
          ),
        ),
      ),
      GoRoute(
        path: CaidaPagina.ruta,
        builder: (context, estado) => const PuertaPermiso(child: CaidaPagina()),
      ),
      GoRoute(
        path: VendedoresCaidaPagina.ruta,
        builder: (context, estado) =>
            const PuertaPermiso(child: VendedoresCaidaPagina()),
      ),

      // Mi perfil no es una vista del menu: se llega desde el avatar de la
      // barra superior o desde el propio drawer.
      GoRoute(
        path: PerfilPagina.ruta,
        builder: (context, estado) => const PerfilPagina(),
      ),

      for (final grupo in menuGrupos)
        for (final item in grupo.items)
          // Las que ya tienen pantalla propia se declaran arriba.
          if (item.ruta != SinVentasPagina.ruta &&
              item.ruta != ZonasPagina.ruta &&
              item.ruta != SeguimientoPagina.ruta &&
              item.ruta != CaidaPagina.ruta &&
              item.ruta != VendedoresCaidaPagina.ruta &&
              item.ruta != VentasDashboardPagina.ruta &&
              item.ruta != RentabilidadDashboardPagina.ruta &&
              item.ruta != CobranzaDashboardPagina.ruta &&
              item.ruta != ComprasDashboardPagina.ruta &&
              item.ruta != InventarioDashboardPagina.ruta &&
              item.ruta != RepartoDashboardPagina.ruta &&
              item.ruta != MaestrosDashboardPagina.ruta &&
              item.ruta != VisitasDashboardPagina.ruta &&
              item.ruta != CrmDashboardPagina.ruta &&
              item.ruta != RrhhDashboardPagina.ruta &&
              item.ruta != ConfigDashboardPagina.ruta &&
              item.ruta != ClientesPagina.ruta &&
              item.ruta != ProveedoresPagina.ruta &&
              item.ruta != ProductosPagina.ruta &&
              item.ruta != EmpleadosPagina.ruta &&
              item.ruta != AsistenciaPagina.ruta &&
              item.ruta != PlanillaPagina.ruta &&
              item.ruta != AdelantosPagina.ruta &&
              item.ruta != AlmacenesPagina.ruta &&
              item.ruta != UbicacionProductosPagina.ruta &&
              item.ruta != PlanoAlmacenPagina.ruta &&
              item.ruta != StockPagina.ruta &&
              item.ruta != KardexPagina.ruta &&
              item.ruta != LotesPagina.ruta &&
              item.ruta != SolicitudesCompraPagina.ruta &&
              item.ruta != OrdenesCompraPagina.ruta &&
              item.ruta != MisComprasPagina.ruta &&
              item.ruta != RecepcionesPagina.ruta &&
              item.ruta != DevolucionesProveedorPagina.ruta &&
              item.ruta != AjustesPagina.ruta &&
              item.ruta != TransferenciasPagina.ruta &&
              item.ruta != PrestamosPagina.ruta &&
              item.ruta != ConteosPagina.ruta &&
              item.ruta != ListasPreciosPagina.ruta &&
              item.ruta != AccesosPagina.ruta &&
              item.ruta != AuditoriaPagina.ruta &&
              item.ruta != PedidosPagina.ruta &&
              item.ruta != CotizacionesPagina.ruta &&
              item.ruta != NotasVentaPagina.ruta &&
              item.ruta != FacturasPagina.ruta &&
              item.ruta != BoletasPagina.ruta &&
              item.ruta != NotasCreditoPagina.ruta &&
              item.ruta != NotasDebitoPagina.ruta &&
              item.ruta != CuentasPorCobrarPagina.ruta &&
              item.ruta != DeudasAnterioresPagina.ruta &&
              item.ruta != CuentasPorPagarPagina.ruta &&
              item.ruta != MiCajaPagina.ruta &&
              item.ruta != CierresCajaPagina.ruta &&
              item.ruta != CajasPagina.ruta &&
              item.ruta != BancosPagina.ruta &&
              item.ruta != IngresosEgresosPagina.ruta &&
              item.ruta != EstadoResultadosPagina.ruta &&
              item.ruta != MovimientosDineroPagina.ruta &&
              item.ruta != PrestamosRecibidosPagina.ruta &&
              item.ruta != MisGananciasPagina.ruta &&
              item.ruta != MercadosPagina.ruta &&
              item.ruta != RutasPagina.ruta &&
              item.ruta != FlotaPagina.ruta &&
              item.ruta != ConductoresPagina.ruta &&
              item.ruta != DespachosPagina.ruta &&
              item.ruta != NovedadesPagina.ruta &&
              item.ruta != MotivosNovedadPagina.ruta &&
              item.ruta != VisitasPagina.ruta &&
              item.ruta != DevolucionesPagina.ruta)
            GoRoute(
              path: item.ruta,
              builder: (context, estado) => AppShell(
                titulo: item.titulo,
                subtitulo: grupo.titulo,
                acentado: grupo.color,
                rutaActual: item.ruta,
                child: PendientePagina(
                  titulo: item.titulo,
                  modulo: grupo.titulo,
                  color: grupo.color,
                ),
              ),
            ),
    ],
  );
});

/// Vuelve a evaluar las rutas cuando cambia el estado de la sesion.
class _EscuchaAuth extends ChangeNotifier {
  _EscuchaAuth(Ref ref) {
    ref.listen(authProvider, (anterior, actual) {
      if (anterior?.estado != actual.estado) notifyListeners();
    });
  }
}
