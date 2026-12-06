import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'core/config/entorno.dart';
import 'core/permisos/hoja_permiso_negado.dart';
import 'core/red/tiempo_real_provider.dart';
import 'core/router/router.dart';
import 'core/tema/colores.dart';
import 'core/tema/tema.dart';
import 'core/tema/tema_controlador.dart';
import 'compartido/widgets/app_hoja.dart' show altoMaximoHoja;

void main() {
  runApp(const ProviderScope(child: TitanicApp()));
}

class TitanicApp extends ConsumerStatefulWidget {
  const TitanicApp({super.key});

  @override
  ConsumerState<TitanicApp> createState() => _TitanicAppState();
}

class _TitanicAppState extends ConsumerState<TitanicApp>
    with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  /// Con "Sistema", el teléfono pasó a modo oscuro (o volvió al claro): se repinta.
  @override
  void didChangePlatformBrightness() => setState(() {});

  @override
  Widget build(BuildContext context) {
    final modo = ref.watch(modoTemaProvider);
    final oscuro =
        modo == ModoTema.oscuro ||
        (modo == ModoTema.sistema &&
            WidgetsBinding.instance.platformDispatcher.platformBrightness ==
                Brightness.dark);
    if (Colores.oscuro != oscuro) {
      Colores.oscuro = oscuro;
      // Los colores neutros son de la clase Colores (no del Theme): una pantalla que no depende del tema no se
      // enteraría del cambio. Se marca toda la app para repintar, sin perder la pantalla ni lo escrito.
      WidgetsBinding.instance.addPostFrameCallback(
        (_) => WidgetsBinding.instance.reassembleApplication(),
      );
    }

    // El vigilante envuelve TODA la app y no una pantalla: la conexion y los
    // permisos tienen que vivir tanto como la sesion, no tanto como la vista
    // que este abierta.
    return VigilanteDeSesion(
      // Dentro del MaterialApp no: la hoja del permiso negado necesita un
      // Navigator, y el de la app todavia no existe una capa mas arriba.
      child: MaterialApp.router(
        title: Entorno.nombreApp,
        debugShowCheckedModeBanner: false,
        theme: Tema.actual(),
        routerConfig: ref.watch(routerProvider),
        // Todas las hojas que suben desde abajo llegan, como mucho, hasta
        // debajo de la barra de arriba: así se sigue viendo en qué pantalla se
        // está. Va en el tema y no en cada hoja para alcanzar también a las que
        // se abren con showModalBottomSheet directo.
        builder: (context, child) => Theme(
          data: Theme.of(context).copyWith(
            bottomSheetTheme: Theme.of(context).bottomSheetTheme.copyWith(
              constraints: BoxConstraints(
                maxWidth: 640,
                maxHeight: altoMaximoHoja(context),
              ),
            ),
          ),
          child: VigilantePermisos(child: child ?? const SizedBox.shrink()),
        ),
      ),
    );
  }
}
