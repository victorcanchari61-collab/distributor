import '../../../core/red/cliente_api.dart';

/// En qué va una deuda del sistema anterior: nadie pagó, ya abonó una parte, o está cancelada.
enum EstadoDeudaAnterior {
  sinAbono('Sin abonos'),
  conAbono('Con abonos'),
  cancelada('Cancelada');

  const EstadoDeudaAnterior(this.texto);
  final String texto;
}

/// "2026-12-04T15:20:00" del servidor: sin zona es UTC (así se guarda todo) y se muestra en hora local.
DateTime _instante(String v) => DateTime.parse(
  RegExp(r'(Z|[+-]\d\d:?\d\d)$').hasMatch(v) ? v : '${v}Z',
).toLocal();

/// "2026-12-04T00:00:00": un día de calle, sin pasarlo por la zona horaria.
DateTime _dia(String v) => DateTime.parse(v.substring(0, 10));

double _num(Object? v) => (v as num?)?.toDouble() ?? 0;

/// Una venta al crédito que quedó por cobrar en el sistema anterior. El cliente va como nombre (texto); la ruta
/// es la que tiene hoy, y es lo que decide qué vendedor la ve.
class DeudaAnterior {
  const DeudaAnterior({
    required this.id,
    required this.documento,
    required this.nombre,
    required this.fecha,
    required this.total,
    required this.pagado,
    required this.saldo,
    required this.diasVencida,
    this.vencimiento,
    this.ruta,
  });

  final int id;
  final String documento;
  final String nombre;
  final DateTime fecha;
  final DateTime? vencimiento;
  final double total;
  final double pagado;
  final double saldo;
  final int diasVencida;
  final String? ruta;

  EstadoDeudaAnterior get estado => saldo <= 0.009
      ? EstadoDeudaAnterior.cancelada
      : pagado > 0.009
      ? EstadoDeudaAnterior.conAbono
      : EstadoDeudaAnterior.sinAbono;

  factory DeudaAnterior.desdeJson(Map<String, dynamic> j) => DeudaAnterior(
    id: j['id'] as int,
    documento: j['documento'] as String? ?? '',
    nombre: j['nombre'] as String? ?? '',
    fecha: _dia(j['fecha'] as String),
    vencimiento: j['vencimiento'] == null
        ? null
        : _dia(j['vencimiento'] as String),
    total: _num(j['total']),
    pagado: _num(j['pagado']),
    saldo: _num(j['saldo']),
    diasVencida: j['diasVencida'] as int? ?? 0,
    ruta: j['ruta'] as String?,
  );
}

/// Un producto de la venta original.
class LineaDeudaAnterior {
  const LineaDeudaAnterior({
    required this.producto,
    required this.cantidad,
    required this.precio,
    required this.subtotal,
    this.unidad,
  });

  final String producto;
  final String? unidad;
  final double cantidad;
  final double precio;
  final double subtotal;

  factory LineaDeudaAnterior.desdeJson(Map<String, dynamic> j) =>
      LineaDeudaAnterior(
        producto: j['producto'] as String? ?? '',
        unidad: j['unidad'] as String?,
        cantidad: _num(j['cantidad']),
        precio: _num(j['precio']),
        subtotal: _num(j['subtotal']),
      );
}

/// Un pago: los del sistema anterior son historial fijo; los de aquí movieron caja.
class PagoDeudaAnterior {
  const PagoDeudaAnterior({
    required this.id,
    required this.fecha,
    required this.monto,
    required this.metodo,
    required this.delSistemaAnterior,
    required this.anulado,
    this.usuario,
    this.nota,
  });

  final int id;
  final DateTime fecha;
  final double monto;
  final String metodo;
  final bool delSistemaAnterior;
  final bool anulado;
  final String? usuario;
  final String? nota;

  factory PagoDeudaAnterior.desdeJson(Map<String, dynamic> j) =>
      PagoDeudaAnterior(
        id: j['id'] as int,
        fecha: _instante(j['fecha'] as String),
        monto: _num(j['monto']),
        metodo: j['metodo'] as String? ?? '',
        delSistemaAnterior: j['delSistemaAnterior'] as bool? ?? false,
        anulado: j['anulado'] as bool? ?? false,
        usuario: j['usuario'] as String?,
        nota: j['nota'] as String?,
      );
}

/// Una deuda con sus productos y todos sus pagos.
class FichaDeudaAnterior {
  const FichaDeudaAnterior({
    required this.deuda,
    required this.detalle,
    required this.pagos,
  });

  final DeudaAnterior deuda;
  final List<LineaDeudaAnterior> detalle;
  final List<PagoDeudaAnterior> pagos;

  factory FichaDeudaAnterior.desdeJson(Map<String, dynamic> j) =>
      FichaDeudaAnterior(
        deuda: DeudaAnterior.desdeJson(j),
        detalle: [
          for (final d in (j['detalle'] as List? ?? const []))
            LineaDeudaAnterior.desdeJson(d as Map<String, dynamic>),
        ],
        pagos: [
          for (final p in (j['pagos'] as List? ?? const []))
            PagoDeudaAnterior.desdeJson(p as Map<String, dynamic>),
        ],
      );
}

class ResumenDeudasAnteriores {
  const ResumenDeudasAnteriores({
    required this.porCobrar,
    required this.deudas,
    required this.cobrado,
  });

  final double porCobrar;
  final int deudas;

  /// Lo cobrado aquí (en sus rutas, si es un vendedor).
  final double cobrado;

  factory ResumenDeudasAnteriores.desdeJson(Map<String, dynamic> j) =>
      ResumenDeudasAnteriores(
        porCobrar: _num(j['porCobrar']),
        deudas: j['deudasPorCobrar'] as int? ?? 0,
        cobrado: _num(j['cobrado']),
      );
}

/// Llamadas de Deudas anteriores. La app solo trabaja las de cobrar: lo que se les debe a los proveedores se ve en
/// el panel web. El servidor ya filtra por las rutas de quien pide.
class DeudasAnterioresApi {
  const DeudasAnterioresApi(this._api);

  final ClienteApi _api;

  /// GET /api/deuda-anterior?tipo=COBRAR&saldadas=true: todas, también las canceladas (el estado se filtra aquí).
  Future<List<DeudaAnterior>> listar() async {
    final datos =
        await _api.get('/deuda-anterior?tipo=COBRAR&saldadas=true') as List;
    return datos
        .map((e) => DeudaAnterior.desdeJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<ResumenDeudasAnteriores> resumen() async =>
      ResumenDeudasAnteriores.desdeJson(
        await _api.get('/deuda-anterior/resumen') as Map<String, dynamic>,
      );

  Future<FichaDeudaAnterior> ficha(int id) async =>
      FichaDeudaAnterior.desdeJson(
        await _api.get('/deuda-anterior/$id') as Map<String, dynamic>,
      );

  /// POST /api/deuda-anterior/{id}/pagos: un cobro con un método de este sistema (mueve la caja).
  Future<FichaDeudaAnterior> registrarCobro(
    int id, {
    required int metodoPagoId,
    required double monto,
    String? nota,
  }) async => FichaDeudaAnterior.desdeJson(
    await _api.post(
          '/deuda-anterior/$id/pagos',
          cuerpo: {
            'metodoPagoId': metodoPagoId,
            'monto': monto,
            'desdeBoveda': false,
            'nota': nota,
          },
        )
        as Map<String, dynamic>,
  );
}
