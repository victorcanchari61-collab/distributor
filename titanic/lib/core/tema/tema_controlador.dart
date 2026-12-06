import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Lo que elige la persona: claro, oscuro, o lo que tenga el teléfono.
enum ModoTema {
  claro('Claro'),
  oscuro('Oscuro'),
  sistema('Sistema');

  const ModoTema(this.texto);
  final String texto;
}

/// El tema elegido, recordado en este teléfono (como en el panel web, que lo recuerda en el navegador).
class ModoTemaControlador extends Notifier<ModoTema> {
  static const _almacen = FlutterSecureStorage();
  static const _clave = 'tema';

  @override
  ModoTema build() {
    _cargar();
    return ModoTema.claro;
  }

  Future<void> _cargar() async {
    try {
      final guardado = await _almacen.read(key: _clave);
      for (final m in ModoTema.values) {
        if (m.name == guardado) state = m;
      }
    } catch (_) {
      // Sin almacén (pruebas, permisos): se queda en claro.
    }
  }

  Future<void> cambiar(ModoTema modo) async {
    state = modo;
    try {
      await _almacen.write(key: _clave, value: modo.name);
    } catch (_) {
      // Rige igual en esta sesión; solo no se recuerda.
    }
  }
}

final modoTemaProvider = NotifierProvider<ModoTemaControlador, ModoTema>(
  ModoTemaControlador.new,
);
