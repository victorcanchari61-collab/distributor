import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Cómo navega la persona, igual que en el panel web: con el menú lateral (el ☰ de arriba) o con la barra de abajo.
enum FormatoNavegacion {
  barra('Barra inferior'),
  lateral('Menú lateral');

  const FormatoNavegacion(this.texto);
  final String texto;
}

/// El formato elegido, recordado en este teléfono. Por defecto, la barra de abajo: es lo que se alcanza con el pulgar.
class FormatoNavegacionControlador extends Notifier<FormatoNavegacion> {
  static const _almacen = FlutterSecureStorage();
  static const _clave = 'navegacion';

  @override
  FormatoNavegacion build() {
    _cargar();
    return FormatoNavegacion.barra;
  }

  Future<void> _cargar() async {
    try {
      final guardado = await _almacen.read(key: _clave);
      for (final f in FormatoNavegacion.values) {
        if (f.name == guardado) state = f;
      }
    } catch (_) {
      // Sin almacén (pruebas, permisos): se queda con la barra.
    }
  }

  Future<void> cambiar(FormatoNavegacion formato) async {
    state = formato;
    try {
      await _almacen.write(key: _clave, value: formato.name);
    } catch (_) {
      // Rige igual en esta sesión; solo no se recuerda.
    }
  }
}

final formatoNavegacionProvider =
    NotifierProvider<FormatoNavegacionControlador, FormatoNavegacion>(
      FormatoNavegacionControlador.new,
    );
