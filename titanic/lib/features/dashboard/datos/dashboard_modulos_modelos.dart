// Modelos de los tableros ("Resumen") de Maestros, DMS, CRM, RR. HH. y
// Configuración.
//
// Espejo de `Backend/Dtos/Responses/DashboardModulosResponses.cs`. Igual que
// los otros tableros, todo se lee con tolerancia. Un bloque que sale de otro
// módulo llega en null cuando quien mira no tiene permiso para ese módulo: se
// conserva el null para no pintar ese gráfico (no es lo mismo que "cero").

import 'dashboard_modelos.dart';

double _num(Object? v) => (v as num?)?.toDouble() ?? 0;
double? _numOpc(Object? v) => (v as num?)?.toDouble();
int _entero(Object? v) => (v as num?)?.toInt() ?? 0;
int? _enteroOpc(Object? v) => (v as num?)?.toInt();

List<T> _lista<T>(Object? v, T Function(Map<String, dynamic>) desdeJson) =>
    ((v as List?) ?? const [])
        .map((e) => desdeJson(e as Map<String, dynamic>))
        .toList();

List<T>? _listaOpc<T>(Object? v, T Function(Map<String, dynamic>) desdeJson) =>
    v == null ? null : _lista(v, desdeJson);

List<DashItem> _items(Object? v) => _lista(v, DashItem.desdeJson);
List<DashItem>? _itemsOpc(Object? v) => _listaOpc(v, DashItem.desdeJson);

// ---------------------------------------------------------------- Maestros

class DashboardMaestros {
  const DashboardMaestros({
    this.soloPropio = false,
    this.clientesActivos = 0,
    this.clientesInactivos = 0,
    this.clientesNuevos = 0,
    this.clientesSinRuta = 0,
    this.nuevosPorMes = const [],
    this.clientesPorRuta = const [],
    this.clientesPorDia = const [],
    this.completitud = const [],
    this.productosActivos,
    this.presentaciones,
    this.productosSinPrecio,
    this.productosSinFoto,
    this.productosPorCategoria,
    this.productosPorMarca,
    this.proveedoresActivos,
  });

  /// Quien mira solo ve los clientes de sus rutas.
  final bool soloPropio;
  final int clientesActivos;
  final int clientesInactivos;
  final int clientesNuevos;
  final int clientesSinRuta;

  /// Clientes dados de alta, mes a mes (los últimos doce).
  final List<DashItem> nuevosPorMes;
  final List<DashItem> clientesPorRuta;
  final List<DashItem> clientesPorDia;

  /// % de clientes activos con cada dato; cantidad = cuántos lo tienen.
  final List<DashItem> completitud;

  // Null si quien mira no puede ver Productos / Proveedores.
  final int? productosActivos;
  final int? presentaciones;
  final int? productosSinPrecio;
  final int? productosSinFoto;
  final List<DashItem>? productosPorCategoria;
  final List<DashItem>? productosPorMarca;
  final int? proveedoresActivos;

  factory DashboardMaestros.desdeJson(Map<String, dynamic> j) =>
      DashboardMaestros(
        soloPropio: j['soloPropio'] as bool? ?? false,
        clientesActivos: _entero(j['clientesActivos']),
        clientesInactivos: _entero(j['clientesInactivos']),
        clientesNuevos: _entero(j['clientesNuevos']),
        clientesSinRuta: _entero(j['clientesSinRuta']),
        nuevosPorMes: _items(j['nuevosPorMes']),
        clientesPorRuta: _items(j['clientesPorRuta']),
        clientesPorDia: _items(j['clientesPorDia']),
        completitud: _items(j['completitud']),
        productosActivos: _enteroOpc(j['productosActivos']),
        presentaciones: _enteroOpc(j['presentaciones']),
        productosSinPrecio: _enteroOpc(j['productosSinPrecio']),
        productosSinFoto: _enteroOpc(j['productosSinFoto']),
        productosPorCategoria: _itemsOpc(j['productosPorCategoria']),
        productosPorMarca: _itemsOpc(j['productosPorMarca']),
        proveedoresActivos: _enteroOpc(j['proveedoresActivos']),
      );
}

// --------------------------------------------------------------------- DMS

class DashDiaVisitas {
  const DashDiaVisitas({
    required this.fecha,
    this.programadas = 0,
    this.atendidas = 0,
  });

  final DateTime fecha;
  final int programadas;
  final int atendidas;

  factory DashDiaVisitas.desdeJson(Map<String, dynamic> j) => DashDiaVisitas(
    fecha: diaDeJson(j['fecha']),
    programadas: _entero(j['programadas']),
    atendidas: _entero(j['atendidas']),
  );
}

class DashboardVisitas {
  const DashboardVisitas({
    this.soloPropio = false,
    this.programadas = 0,
    this.atendidas = 0,
    this.importe = 0,
    this.serie = const [],
    this.porRuta = const [],
    this.porDiaSemana = const [],
    this.devolucionesAprobadas,
    this.cantidadAprobadas,
    this.porAprobar,
    this.devolucionesPorMotivo,
    this.devolucionesDestino,
  });

  final bool soloPropio;
  final int programadas;
  final int atendidas;

  /// Lo que sumaron los pedidos tomados en las visitas.
  final double importe;
  final List<DashDiaVisitas> serie;

  /// % de visitas atendidas por ruta; cantidad = programadas.
  final List<DashItem> porRuta;

  /// % de visitas atendidas por día de la semana; cantidad = programadas.
  final List<DashItem> porDiaSemana;

  // Null si quien mira no puede ver Devoluciones.
  final double? devolucionesAprobadas;
  final int? cantidadAprobadas;
  final int? porAprobar;
  final List<DashItem>? devolucionesPorMotivo;
  final List<DashItem>? devolucionesDestino;

  /// % de lo programado que se atendió, o null sin visitas.
  double? get cumplimiento =>
      programadas == 0 ? null : atendidas / programadas * 100;

  factory DashboardVisitas.desdeJson(Map<String, dynamic> j) =>
      DashboardVisitas(
        soloPropio: j['soloPropio'] as bool? ?? false,
        programadas: _entero(j['programadas']),
        atendidas: _entero(j['atendidas']),
        importe: _num(j['importe']),
        serie: _lista(j['serie'], DashDiaVisitas.desdeJson),
        porRuta: _items(j['porRuta']),
        porDiaSemana: _items(j['porDiaSemana']),
        devolucionesAprobadas: _numOpc(j['devolucionesAprobadas']),
        cantidadAprobadas: _enteroOpc(j['cantidadAprobadas']),
        porAprobar: _enteroOpc(j['porAprobar']),
        devolucionesPorMotivo: _itemsOpc(j['devolucionesPorMotivo']),
        devolucionesDestino: _itemsOpc(j['devolucionesDestino']),
      );
}

// --------------------------------------------------------------------- CRM

class DashDiaGestiones {
  const DashDiaGestiones({
    required this.fecha,
    this.gestiones = 0,
    this.oportunidades = 0,
  });

  final DateTime fecha;
  final int gestiones;
  final int oportunidades;

  factory DashDiaGestiones.desdeJson(Map<String, dynamic> j) =>
      DashDiaGestiones(
        fecha: diaDeJson(j['fecha']),
        gestiones: _entero(j['gestiones']),
        oportunidades: _entero(j['oportunidades']),
      );
}

/// Un valor con su color propio: la categoría de un cliente trae el suyo.
class DashItemColor {
  const DashItemColor({required this.nombre, required this.valor, this.color});

  final String nombre;
  final double valor;

  /// "#22c55e", o null.
  final String? color;

  factory DashItemColor.desdeJson(Map<String, dynamic> j) => DashItemColor(
    nombre: j['nombre'] as String? ?? '',
    valor: _num(j['valor']),
    color: j['color'] as String?,
  );
}

class DashboardCrm {
  const DashboardCrm({
    this.soloPropio = false,
    this.gestiones = 0,
    this.clientesGestionados = 0,
    this.serie = const [],
    this.porResultado = const [],
    this.porTipo = const [],
    this.seguimientosVencidos = 0,
    this.seguimientosHoy = 0,
    this.estadosCaida,
    this.clientesEnCaida,
    this.montoEnRiesgo,
    this.vendedoresCaida,
    this.porCategoria,
    this.subieron,
    this.bajaron,
  });

  final bool soloPropio;
  final int gestiones;
  final int clientesGestionados;
  final List<DashDiaGestiones> serie;
  final List<DashItem> porResultado;
  final List<DashItem> porTipo;
  final int seguimientosVencidos;
  final int seguimientosHoy;

  // Null si quien mira no puede ver Clientes con caída.
  final List<DashItem>? estadosCaida;
  final int? clientesEnCaida;
  final double? montoEnRiesgo;

  /// Null si quien mira no puede ver Vendedores.
  final List<DashItem>? vendedoresCaida;

  // Null si quien mira no puede ver Categorización.
  final List<DashItemColor>? porCategoria;
  final int? subieron;
  final int? bajaron;

  factory DashboardCrm.desdeJson(Map<String, dynamic> j) => DashboardCrm(
    soloPropio: j['soloPropio'] as bool? ?? false,
    gestiones: _entero(j['gestiones']),
    clientesGestionados: _entero(j['clientesGestionados']),
    serie: _lista(j['serie'], DashDiaGestiones.desdeJson),
    porResultado: _items(j['porResultado']),
    porTipo: _items(j['porTipo']),
    seguimientosVencidos: _entero(j['seguimientosVencidos']),
    seguimientosHoy: _entero(j['seguimientosHoy']),
    estadosCaida: _itemsOpc(j['estadosCaida']),
    clientesEnCaida: _enteroOpc(j['clientesEnCaida']),
    montoEnRiesgo: _numOpc(j['montoEnRiesgo']),
    vendedoresCaida: _itemsOpc(j['vendedoresCaida']),
    porCategoria: _listaOpc(j['porCategoria'], DashItemColor.desdeJson),
    subieron: _enteroOpc(j['subieron']),
    bajaron: _enteroOpc(j['bajaron']),
  );
}

// ----------------------------------------------------------------- RR. HH.

class DashDiaAsistencia {
  const DashDiaAsistencia({
    required this.fecha,
    this.presentes = 0,
    this.tardanzas = 0,
    this.faltas = 0,
    this.permisos = 0,
  });

  final DateTime fecha;
  final int presentes;
  final int tardanzas;
  final int faltas;
  final int permisos;

  factory DashDiaAsistencia.desdeJson(Map<String, dynamic> j) =>
      DashDiaAsistencia(
        fecha: diaDeJson(j['fecha']),
        presentes: _entero(j['presentes']),
        tardanzas: _entero(j['tardanzas']),
        faltas: _entero(j['faltas']),
        permisos: _entero(j['permisos']),
      );
}

/// Una persona en la matriz de asistencia: su marca de cada día (P, T, F, E =
/// permiso) o null si no marcó.
class DashFilaAsistencia {
  const DashFilaAsistencia({required this.empleado, this.marcas = const []});

  final String empleado;
  final List<String?> marcas;

  factory DashFilaAsistencia.desdeJson(Map<String, dynamic> j) =>
      DashFilaAsistencia(
        empleado: j['empleado'] as String? ?? '',
        marcas: ((j['marcas'] as List?) ?? const [])
            .map((m) => m as String?)
            .toList(),
      );
}

class DashboardRrhh {
  const DashboardRrhh({
    this.empleadosActivos = 0,
    this.ingresos = 0,
    this.ceses = 0,
    this.serie,
    this.porEstado,
    this.matrizFechas,
    this.matriz,
    this.asistencia,
    this.puntualidad,
    this.incidencias,
    this.porArea = const [],
    this.planillaPorSemana,
    this.planillaPagada,
    this.planillaCascada,
    this.adelantosPendientes,
    this.empleadosConAdelanto,
  });

  final int empleadosActivos;
  final int ingresos;
  final int ceses;

  // Null si quien mira no puede ver Asistencia.
  final List<DashDiaAsistencia>? serie;
  final List<DashItem>? porEstado;
  final List<DateTime>? matrizFechas;
  final List<DashFilaAsistencia>? matriz;

  /// % de presentes y tardanzas sobre las marcas; null si no hay marcas.
  final double? asistencia;

  /// % de las asistencias que llegaron a tiempo; null si no hay asistencias.
  final double? puntualidad;

  /// Valor = faltas + tardanzas, cantidad = faltas.
  final List<DashItem>? incidencias;
  final List<DashItem> porArea;

  // Null si quien mira no puede ver Planilla.
  final List<DashItem>? planillaPorSemana;
  final double? planillaPagada;

  /// Sueldos, extras, descuentos y neto, sumando las planillas del período.
  final List<DashItem>? planillaCascada;

  // Null si quien mira no puede ver Adelantos.
  final double? adelantosPendientes;
  final int? empleadosConAdelanto;

  factory DashboardRrhh.desdeJson(Map<String, dynamic> j) => DashboardRrhh(
    empleadosActivos: _entero(j['empleadosActivos']),
    ingresos: _entero(j['ingresos']),
    ceses: _entero(j['ceses']),
    serie: _listaOpc(j['serie'], DashDiaAsistencia.desdeJson),
    porEstado: _itemsOpc(j['porEstado']),
    matrizFechas: (j['matrizFechas'] as List?)?.map(diaDeJson).toList(),
    matriz: _listaOpc(j['matriz'], DashFilaAsistencia.desdeJson),
    asistencia: _numOpc(j['asistencia']),
    puntualidad: _numOpc(j['puntualidad']),
    incidencias: _itemsOpc(j['incidencias']),
    porArea: _items(j['porArea']),
    planillaPorSemana: _itemsOpc(j['planillaPorSemana']),
    planillaPagada: _numOpc(j['planillaPagada']),
    planillaCascada: _itemsOpc(j['planillaCascada']),
    adelantosPendientes: _numOpc(j['adelantosPendientes']),
    empleadosConAdelanto: _enteroOpc(j['empleadosConAdelanto']),
  );
}

// ----------------------------------------------------------- Configuración

class DashDiaCambios {
  const DashDiaCambios({required this.fecha, this.cambios = 0});

  final DateTime fecha;
  final int cambios;

  factory DashDiaCambios.desdeJson(Map<String, dynamic> j) => DashDiaCambios(
    fecha: diaDeJson(j['fecha']),
    cambios: _entero(j['cambios']),
  );
}

class DashboardConfig {
  const DashboardConfig({
    this.usuariosActivos = 0,
    this.usuariosInactivos = 0,
    this.roles = 0,
    this.usuariosPorRol = const [],
    this.solicitudesPendientes,
    this.solicitudesAprobadas,
    this.solicitudesRechazadas,
    this.permisosSueltos,
    this.cambios,
    this.eliminaciones,
    this.cambiosPorDia,
    this.porAccion,
    this.porEntidad,
    this.porUsuario,
  });

  final int usuariosActivos;
  final int usuariosInactivos;
  final int roles;
  final List<DashItem> usuariosPorRol;

  // Null si quien mira no puede ver Accesos.
  final int? solicitudesPendientes;
  final int? solicitudesAprobadas;
  final int? solicitudesRechazadas;

  /// Permisos dados a una persona suelta (no por su rol) que todavía sirven.
  final int? permisosSueltos;

  // Null si quien mira no puede ver Auditoría.
  final int? cambios;
  final int? eliminaciones;
  final List<DashDiaCambios>? cambiosPorDia;
  final List<DashItem>? porAccion;
  final List<DashItem>? porEntidad;
  final List<DashItem>? porUsuario;

  factory DashboardConfig.desdeJson(Map<String, dynamic> j) => DashboardConfig(
    usuariosActivos: _entero(j['usuariosActivos']),
    usuariosInactivos: _entero(j['usuariosInactivos']),
    roles: _entero(j['roles']),
    usuariosPorRol: _items(j['usuariosPorRol']),
    solicitudesPendientes: _enteroOpc(j['solicitudesPendientes']),
    solicitudesAprobadas: _enteroOpc(j['solicitudesAprobadas']),
    solicitudesRechazadas: _enteroOpc(j['solicitudesRechazadas']),
    permisosSueltos: _enteroOpc(j['permisosSueltos']),
    cambios: _enteroOpc(j['cambios']),
    eliminaciones: _enteroOpc(j['eliminaciones']),
    cambiosPorDia: _listaOpc(j['cambiosPorDia'], DashDiaCambios.desdeJson),
    porAccion: _itemsOpc(j['porAccion']),
    porEntidad: _itemsOpc(j['porEntidad']),
    porUsuario: _itemsOpc(j['porUsuario']),
  );
}
