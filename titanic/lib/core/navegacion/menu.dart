import 'package:flutter/material.dart';

import '../tema/colores.dart';

/// Una vista del menu.
class MenuItem {
  const MenuItem({
    required this.id,
    required this.titulo,
    required this.icono,
    this.pendiente = true,
    this.incluye = const [],
  });

  /// Mismo id que en el panel web: 'maestros.clientes'.
  final String id;
  final String titulo;
  final IconData icono;

  /// Todavia no tiene pantalla en la app.
  final bool pendiente;

  /// Otros submodulos que viven DENTRO de esta pantalla, como pestañas: Metodos
  /// de pago dentro de Bancos. Cada uno conserva su permiso, asi que la entrada
  /// se muestra y se abre si se puede ver este o cualquiera de esos.
  final List<String> incluye;

  /// Ruta del navegador: 'maestros.clientes' -> '/maestros/clientes'.
  String get ruta => '/${id.split('.').join('/')}';
}

/// Un modulo con sus vistas.
class MenuGrupo {
  const MenuGrupo({
    required this.id,
    required this.titulo,
    required this.icono,
    required this.items,
  });

  final String id;
  final String titulo;
  final IconData icono;
  final List<MenuItem> items;

  /// Acento del modulo, el mismo del panel web.
  Color get color => Colores.modulos[id] ?? Colores.marca;
}

/// Modulos de la app.
///
/// Espejo de `Frontend/src/components/layout/navigation.ts`: mismos modulos, en
/// el mismo orden y con los mismos nombres, para que quien usa el panel web
/// encuentre lo mismo en el telefono. Las unicas ausentes son las vistas
/// marcadas como ocultas alla (series de comprobantes y parametros) y las que
/// son solo del panel web: el Catalogo (maestros.catalogo), porque los clientes
/// tienen su propia aplicacion.
///
/// Si el menu del web cambia, este archivo se actualiza detras.
///
/// `pendiente` marca las vistas que aun no tienen pantalla en la app: en el
/// menu salen con un punto gris.
const menuGrupos = <MenuGrupo>[
  // Los indicadores que cruzan módulos; el tablero de cada módulo va primero dentro de su grupo.
  MenuGrupo(
    id: 'dashboard',
    titulo: 'Dashboard',
    icono: Icons.dashboard_outlined,
    items: [
      MenuItem(
        id: 'dashboard.rentabilidad',
        pendiente: false,
        titulo: 'Rentabilidad',
        icono: Icons.trending_up,
      ),
      MenuItem(
        id: 'dashboard.sinventas',
        pendiente: false,
        titulo: 'Productos sin ventas',
        icono: Icons.inventory_2_outlined,
      ),
      MenuItem(
        id: 'dashboard.zonas',
        pendiente: false,
        titulo: 'Mercados y rutas',
        icono: Icons.bar_chart,
      ),
    ],
  ),
  MenuGrupo(
    id: 'maestros',
    titulo: 'Maestros',
    icono: Icons.grid_view_outlined,
    items: [
      MenuItem(
        id: 'dashboard.maestros',
        // El tablero del módulo: por ahora solo en el panel web.
        pendiente: true,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'maestros.clientes',
        pendiente: false,
        titulo: 'Clientes',
        icono: Icons.contacts_outlined,
      ),
      MenuItem(
        id: 'maestros.proveedores',
        pendiente: false,
        titulo: 'Proveedores',
        icono: Icons.business_outlined,
      ),
      MenuItem(
        id: 'maestros.productos',
        pendiente: false,
        titulo: 'Productos',
        icono: Icons.inventory_2_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'compras',
    titulo: 'Compras',
    icono: Icons.shopping_cart_outlined,
    items: [
      // El tablero del modulo va primero, como en el panel web.
      MenuItem(
        id: 'dashboard.compras',
        pendiente: false,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      // El almacenero pide desde aquí lo que hace falta comprar; Compras arma con ella la orden de compra.
      MenuItem(
        id: 'compras.solicitudes',
        pendiente: false,
        titulo: 'Solicitudes de compra',
        icono: Icons.edit_note_outlined,
      ),
      MenuItem(
        id: 'compras.ordenes',
        pendiente: false,
        titulo: 'Órdenes de compra',
        icono: Icons.list_alt_outlined,
      ),
      MenuItem(
        id: 'compras.compras',
        pendiente: false,
        titulo: 'Mis compras',
        icono: Icons.shopping_bag_outlined,
      ),
      MenuItem(
        id: 'compras.recepciones',
        pendiente: false,
        titulo: 'Recepciones',
        icono: Icons.check_box_outlined,
      ),
      MenuItem(
        id: 'compras.devoluciones',
        pendiente: false,
        titulo: 'Devoluciones a proveedor',
        icono: Icons.assignment_return_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'inv',
    titulo: 'Inventario',
    icono: Icons.inventory_outlined,
    items: [
      // El tablero del modulo va primero, como en el panel web.
      MenuItem(
        id: 'dashboard.inventario',
        pendiente: false,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'inv.almacenes',
        pendiente: false,
        titulo: 'Almacenes',
        icono: Icons.warehouse_outlined,
      ),
      MenuItem(
        id: 'inv.ubicaciones',
        pendiente: false,
        titulo: 'Ubicación de productos',
        icono: Icons.place_outlined,
      ),
      MenuItem(
        id: 'inv.plano',
        pendiente: false,
        titulo: 'Plano del almacén',
        icono: Icons.grid_on_outlined,
      ),
      MenuItem(
        id: 'inv.stock',
        pendiente: false,
        titulo: 'Stock por almacén',
        icono: Icons.inventory_outlined,
      ),
      MenuItem(
        id: 'inv.kardex',
        pendiente: false,
        titulo: 'Kardex',
        icono: Icons.move_to_inbox_outlined,
      ),
      MenuItem(
        id: 'inv.ajustes',
        pendiente: false,
        titulo: 'Ajustes de inventario',
        icono: Icons.fact_check_outlined,
      ),
      MenuItem(
        id: 'inv.transferencias',
        pendiente: false,
        titulo: 'Transferencias',
        icono: Icons.local_shipping_outlined,
      ),
      MenuItem(
        id: 'inv.prestamos',
        pendiente: false,
        titulo: 'Préstamos',
        icono: Icons.handshake_outlined,
      ),
      MenuItem(
        id: 'inv.lotes',
        pendiente: false,
        titulo: 'Lotes y vencimientos',
        icono: Icons.event_outlined,
      ),
      MenuItem(
        id: 'inv.conteos',
        pendiente: false,
        titulo: 'Conteos cíclicos',
        icono: Icons.fact_check_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'fact',
    titulo: 'Facturación',
    icono: Icons.receipt_long_outlined,
    items: [
      // El tablero del modulo va primero, como en el panel web.
      MenuItem(
        id: 'dashboard.ventas',
        pendiente: false,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'fact.pedidos',
        pendiente: false,
        titulo: 'Pedidos',
        icono: Icons.list_alt_outlined,
      ),
      // Lo que mandan los clientes desde el portal web: se atienden jalandolas
      // al crear el pedido.
      MenuItem(
        id: 'fact.cotizaciones',
        pendiente: false,
        titulo: 'Cotizaciones',
        icono: Icons.request_quote_outlined,
      ),
      MenuItem(
        id: 'fact.notaventa',
        pendiente: false,
        titulo: 'Notas de venta',
        icono: Icons.description_outlined,
      ),
      MenuItem(
        id: 'fact.precios',
        pendiente: false,
        titulo: 'Listas de precios',
        icono: Icons.payments_outlined,
      ),
      MenuItem(
        id: 'fact.facturas',
        pendiente: false,
        titulo: 'Facturas',
        icono: Icons.receipt_outlined,
      ),
      MenuItem(
        id: 'fact.boletas',
        pendiente: false,
        titulo: 'Boletas',
        icono: Icons.confirmation_number_outlined,
      ),
      MenuItem(
        id: 'fact.notascredito',
        pendiente: false,
        titulo: 'Notas de crédito',
        icono: Icons.remove_circle_outline,
      ),
      MenuItem(
        id: 'fact.notasdebito',
        pendiente: false,
        titulo: 'Notas de débito',
        icono: Icons.add_circle_outline,
      ),
    ],
  ),
  MenuGrupo(
    id: 'finanzas',
    titulo: 'Finanzas',
    icono: Icons.account_balance_outlined,
    items: [
      // El tablero del modulo va primero, como en el panel web.
      MenuItem(
        id: 'dashboard.cobranza',
        pendiente: false,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'finanzas.caja',
        pendiente: false,
        titulo: 'Mi Caja',
        icono: Icons.point_of_sale_outlined,
      ),
      MenuItem(
        id: 'finanzas.cajas',
        pendiente: false,
        titulo: 'Cajas',
        icono: Icons.groups_outlined,
      ),
      MenuItem(
        id: 'finanzas.cierres',
        pendiente: false,
        titulo: 'Cierres de caja',
        icono: Icons.lock_clock_outlined,
      ),
      // Metodos de pago es una pestaña de Bancos, igual que en el web: no va
      // en el menu, pero sigue siendo un submodulo con su permiso.
      MenuItem(
        id: 'finanzas.bancos',
        pendiente: false,
        titulo: 'Bancos',
        icono: Icons.account_balance_outlined,
        incluye: ['finanzas.metodospago'],
      ),
      MenuItem(
        id: 'finanzas.cobrar',
        pendiente: false,
        titulo: 'Cuentas por cobrar',
        icono: Icons.account_balance_wallet_outlined,
      ),
      MenuItem(
        id: 'finanzas.pagar',
        pendiente: false,
        titulo: 'Cuentas por pagar',
        icono: Icons.credit_card_outlined,
      ),
      MenuItem(
        id: 'finanzas.deudasanteriores',
        // Lo que quedó por cobrar del sistema anterior: el vendedor ve y cobra las de sus rutas. Subir el respaldo y lo
        // de proveedores quedan en el panel web.
        pendiente: false,
        titulo: 'Deudas anteriores',
        icono: Icons.history,
      ),
      MenuItem(
        id: 'finanzas.ganancias',
        pendiente: false,
        titulo: 'Mis ganancias',
        icono: Icons.trending_up,
      ),
      MenuItem(
        id: 'finanzas.resultados',
        pendiente: false,
        titulo: 'Estado de resultados',
        icono: Icons.assessment_outlined,
      ),
      MenuItem(
        id: 'finanzas.movimientos',
        pendiente: false,
        titulo: 'Movimientos',
        icono: Icons.swap_horiz,
      ),
      MenuItem(
        id: 'finanzas.operativos',
        pendiente: false,
        titulo: 'Ingresos y egresos',
        icono: Icons.repeat,
      ),
      MenuItem(
        id: 'finanzas.financiamiento',
        pendiente: false,
        titulo: 'Préstamos recibidos',
        icono: Icons.savings_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'tms',
    titulo: 'TMS',
    icono: Icons.local_shipping_outlined,
    items: [
      // El tablero del modulo va primero, como en el panel web.
      MenuItem(
        id: 'dashboard.reparto',
        pendiente: false,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'tms.mercados',
        pendiente: false,
        titulo: 'Mercados',
        icono: Icons.storefront_outlined,
      ),
      MenuItem(
        id: 'tms.rutas',
        pendiente: false,
        titulo: 'Rutas',
        icono: Icons.route_outlined,
      ),
      MenuItem(
        id: 'tms.flota',
        pendiente: false,
        titulo: 'Flota',
        icono: Icons.local_shipping_outlined,
      ),
      MenuItem(
        id: 'tms.conductores',
        pendiente: false,
        titulo: 'Conductores',
        icono: Icons.badge_outlined,
      ),
      MenuItem(
        id: 'tms.despachos',
        pendiente: false,
        titulo: 'Despachos',
        icono: Icons.local_shipping,
      ),
      MenuItem(
        id: 'tms.novedades',
        pendiente: false,
        titulo: 'Novedades',
        icono: Icons.inventory_2_outlined,
      ),
      MenuItem(
        id: 'tms.motivos',
        pendiente: false,
        titulo: 'Motivos de novedad',
        icono: Icons.label_outline,
      ),
    ],
  ),
  MenuGrupo(
    id: 'dms',
    titulo: 'DMS',
    icono: Icons.storefront_outlined,
    items: [
      MenuItem(
        id: 'dashboard.visitas',
        // El tablero del módulo: por ahora solo en el panel web.
        pendiente: true,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'dms.visitas',
        titulo: 'Visitas',
        icono: Icons.storefront_outlined,
        pendiente: false,
      ),
      MenuItem(
        id: 'dms.devoluciones',
        titulo: 'Devoluciones',
        icono: Icons.undo,
        pendiente: false,
      ),
    ],
  ),
  MenuGrupo(
    id: 'crm',
    titulo: 'CRM',
    icono: Icons.handshake_outlined,
    items: [
      MenuItem(
        id: 'dashboard.crm',
        // El tablero del módulo: por ahora solo en el panel web.
        pendiente: true,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'crm.seguimiento',
        pendiente: false,
        titulo: 'Gestión y seguimiento',
        icono: Icons.person_search_outlined,
      ),
      MenuItem(
        id: 'crm.caida',
        pendiente: false,
        titulo: 'Clientes con caída',
        icono: Icons.trending_down,
      ),
      MenuItem(
        id: 'crm.vendedores',
        pendiente: false,
        titulo: 'Vendedores con caída',
        icono: Icons.groups_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'rrhh',
    titulo: 'RR. HH.',
    icono: Icons.people_outline,
    items: [
      MenuItem(
        id: 'dashboard.rrhh',
        // El tablero del módulo: por ahora solo en el panel web.
        pendiente: true,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'rrhh.empleados',
        pendiente: false,
        titulo: 'Empleados',
        icono: Icons.people_outline,
      ),
      MenuItem(
        id: 'rrhh.asistencia',
        pendiente: false,
        titulo: 'Asistencia',
        icono: Icons.event_available_outlined,
      ),
      MenuItem(
        id: 'rrhh.planilla',
        pendiente: false,
        titulo: 'Planilla semanal',
        icono: Icons.account_balance_wallet_outlined,
      ),
      MenuItem(
        id: 'rrhh.adelantos',
        pendiente: false,
        titulo: 'Adelantos',
        icono: Icons.payments_outlined,
      ),
    ],
  ),
  MenuGrupo(
    id: 'config',
    titulo: 'Configuración',
    icono: Icons.settings_outlined,
    items: [
      MenuItem(
        id: 'dashboard.config',
        // El tablero del módulo: por ahora solo en el panel web.
        pendiente: true,
        titulo: 'Resumen',
        icono: Icons.dashboard_outlined,
      ),
      MenuItem(
        id: 'config.usuarios',
        pendiente: false,
        titulo: 'Usuarios',
        icono: Icons.manage_accounts_outlined,
      ),
      MenuItem(
        id: 'config.roles',
        pendiente: false,
        titulo: 'Roles',
        icono: Icons.badge_outlined,
      ),
      MenuItem(
        id: 'config.accesos',
        pendiente: false,
        titulo: 'Accesos',
        icono: Icons.verified_user_outlined,
      ),
      MenuItem(
        id: 'config.empresa',
        pendiente: false,
        titulo: 'Empresa',
        icono: Icons.business_outlined,
      ),
      MenuItem(
        id: 'config.auditoria',
        pendiente: false,
        titulo: 'Auditoría',
        icono: Icons.history_outlined,
      ),
    ],
  ),
];

/// Busca la vista por su id ('fact.precios'), que es como la nombra el backend.
MenuItem? vistaPorId(String id) {
  for (final grupo in menuGrupos) {
    for (final item in grupo.items) {
      if (item.id == id) return item;
    }
  }
  return null;
}

/// Busca la vista y su modulo a partir de la ruta del navegador.
({MenuGrupo? grupo, MenuItem? item}) resolverRuta(String ruta) {
  for (final grupo in menuGrupos) {
    for (final item in grupo.items) {
      if (item.ruta == ruta) return (grupo: grupo, item: item);
    }
  }
  return (grupo: null, item: null);
}
