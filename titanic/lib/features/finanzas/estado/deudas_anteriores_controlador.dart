import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../auth/estado/auth_controlador.dart';
import '../datos/deuda_anterior.dart';

final deudasAnterioresApiProvider = Provider(
  (ref) => DeudasAnterioresApi(ref.watch(clienteApiProvider)),
);

/// Las deudas anteriores por cobrar que ve quien usa la app (el servidor ya las acota a sus rutas).
final deudasAnterioresProvider = FutureProvider<List<DeudaAnterior>>(
  (ref) => ref.watch(deudasAnterioresApiProvider).listar(),
);

final resumenDeudasAnterioresProvider = FutureProvider<ResumenDeudasAnteriores>(
  (ref) => ref.watch(deudasAnterioresApiProvider).resumen(),
);

/// Una deuda con sus productos y pagos, para la hoja de detalle.
final fichaDeudaAnteriorProvider = FutureProvider.autoDispose
    .family<FichaDeudaAnterior, int>(
      (ref, id) => ref.watch(deudasAnterioresApiProvider).ficha(id),
    );

final busquedaDeudasAnterioresProvider = StateProvider.autoDispose<String>(
  (ref) => '',
);

/// Qué estados se ven: null = pendientes (sin abonos y con abonos), que es lo que se cobra.
final estadoDeudaAnteriorFiltroProvider =
    StateProvider.autoDispose<EstadoDeudaAnterior?>((ref) => null);

final deudasAnterioresFiltradasProvider =
    Provider.autoDispose<List<DeudaAnterior>>((ref) {
      final todas =
          ref.watch(deudasAnterioresProvider).valueOrNull ??
          const <DeudaAnterior>[];
      final estado = ref.watch(estadoDeudaAnteriorFiltroProvider);
      final q = ref
          .watch(busquedaDeudasAnterioresProvider)
          .trim()
          .toLowerCase();
      return todas.where((d) {
        final pasaEstado = estado == null
            ? d.estado != EstadoDeudaAnterior.cancelada
            : d.estado == estado;
        if (!pasaEstado) return false;
        if (q.isEmpty) return true;
        return d.nombre.toLowerCase().contains(q) ||
            d.documento.toLowerCase().contains(q) ||
            (d.ruta ?? '').toLowerCase().contains(q);
      }).toList();
    });
