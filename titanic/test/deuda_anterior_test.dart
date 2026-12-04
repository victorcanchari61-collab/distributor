import 'package:flutter_test/flutter_test.dart';
import 'package:titanic/features/finanzas/datos/deuda_anterior.dart';

Map<String, dynamic> _json({
  double total = 100,
  double pagado = 0,
  String? ruta = '3',
}) => {
  'id': 7,
  'tipo': 'COBRAR',
  'origenId': 136,
  'documento': 'NV01-2945',
  'nombre': 'BODEGA PRUEBA',
  'fecha': '2024-11-17T00:00:00',
  'vencimiento': '2024-11-18T00:00:00',
  'total': total,
  'pagado': pagado,
  'saldo': total - pagado,
  'ruta': ruta,
  'diasVencida': 745,
  'fechaImportacion': '2026-12-03T17:00:00',
};

void main() {
  test('lee la deuda: el día va sin zona y la ruta tal cual', () {
    final d = DeudaAnterior.desdeJson(_json());
    expect(d.documento, 'NV01-2945');
    expect(d.fecha, DateTime(2024, 11, 17));
    expect(d.vencimiento, DateTime(2024, 11, 18));
    expect(d.ruta, '3');
    expect(d.diasVencida, 745);
  });

  test('el estado sale de lo pagado y el saldo', () {
    expect(
      DeudaAnterior.desdeJson(_json()).estado,
      EstadoDeudaAnterior.sinAbono,
    );
    expect(
      DeudaAnterior.desdeJson(_json(pagado: 30)).estado,
      EstadoDeudaAnterior.conAbono,
    );
    expect(
      DeudaAnterior.desdeJson(_json(pagado: 100)).estado,
      EstadoDeudaAnterior.cancelada,
    );
  });

  test(
    'la ficha trae productos y pagos; los pagos del servidor sin zona son UTC',
    () {
      final f = FichaDeudaAnterior.desdeJson({
        ..._json(pagado: 27),
        'detalle': [
          {
            'producto': 'ARROZ',
            'unidad': 'Kilos',
            'cantidad': 2,
            'precio': 10.5,
            'subtotal': 21,
          },
        ],
        'pagos': [
          {
            'id': 1,
            'fecha': '2025-09-11T17:00:00',
            'monto': 27,
            'metodo': 'Yape',
            'delSistemaAnterior': true,
            'anulado': false,
          },
        ],
      });
      expect(f.detalle.single.producto, 'ARROZ');
      expect(f.detalle.single.subtotal, 21);
      expect(f.pagos.single.delSistemaAnterior, isTrue);
      expect(f.pagos.single.fecha.toUtc(), DateTime.utc(2025, 9, 11, 17));
    },
  );
}
