import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/navegacion/formato_navegacion.dart';
import '../../core/tema/acento.dart';
import '../../core/tema/tema_controlador.dart';
import '../../core/tema/colores.dart';
import '../../core/tema/dimensiones.dart';
import '../../features/auth/estado/auth_controlador.dart';
import '../../features/perfil/vistas/perfil_pagina.dart';
import '../../features/tms/datos/flota_api.dart';
import 'app_alertas_boton.dart';
import 'app_barra_inferior.dart';
import 'app_drawer.dart';

/// Armazon de las pantallas internas: barra superior, menu lateral y contenido.
///
/// Toda pantalla dentro de la sesion se monta aqui, asi el menu y la barra se
/// definen una sola vez y no se repiten en cada vista.
class AppShell extends ConsumerWidget {
  const AppShell({
    super.key,
    required this.titulo,
    required this.rutaActual,
    required this.child,
    this.subtitulo,
    this.acentado,
    this.acciones,
    this.accionFlotante,
  });

  final String titulo;

  /// Modulo al que pertenece la vista, en pequeno sobre el titulo.
  final String? subtitulo;

  /// Color del modulo: tine el subtitulo, como en el panel web.
  final Color? acentado;

  final String rutaActual;
  final Widget child;
  final List<Widget>? acciones;

  /// Boton flotante de la pantalla, normalmente el de crear.
  final Widget? accionFlotante;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final usuario = ref.watch(authProvider).usuario;
    final barra =
        ref.watch(formatoNavegacionProvider) == FormatoNavegacion.barra;

    // El acento del modulo baja a TODO lo que cuelga de la pantalla, igual que
    // el `data-sys` del panel web: asi los componentes compartidos se tinen
    // solos y ninguna vista tiene que ir pasandoles el color a mano.
    return Acento(
      color: acentado ?? Colores.marca,
      child: Scaffold(
        // Con la barra de abajo no hay menú lateral: se navega solo desde ella.
        drawer: barra ? null : AppDrawer(rutaActual: rutaActual),
        appBar: AppBar(
          title: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (subtitulo != null)
                Text(
                  subtitulo!.toUpperCase(),
                  style: TextStyle(
                    fontSize: 10,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 1.1,
                    color: acentado ?? Colores.marca,
                  ),
                ),
              Text(
                titulo,
                style: const TextStyle(
                  fontSize: 17,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
          actions: [
            ...?acciones,
            const AppAlertasBoton(),
            // Quien esta conectado va aqui, no en el menu: se ve siempre, sin
            // tener que abrir el drawer. El avatar despliega Ver mi perfil y
            // Cerrar sesión — antes estaban sueltos al fondo del drawer.
            if (usuario != null)
              Padding(
                padding: const EdgeInsets.only(right: Dimen.espacio3),
                child: PopupMenuButton<Object>(
                  tooltip: '${usuario.nombre}\n${usuario.rol}',
                  position: PopupMenuPosition.under,
                  onSelected: (accion) {
                    switch (accion) {
                      case _AccionUsuario.perfil:
                        context.go(PerfilPagina.ruta);
                      case _AccionUsuario.salir:
                        ref.read(authProvider.notifier).salir();
                      // Claro, oscuro o lo del teléfono: se recuerda en este equipo.
                      case final ModoTema modo:
                        ref.read(modoTemaProvider.notifier).cambiar(modo);
                      // Menú lateral o barra de abajo, como en el panel web.
                      case final FormatoNavegacion formato:
                        ref
                            .read(formatoNavegacionProvider.notifier)
                            .cambiar(formato);
                    }
                  },
                  itemBuilder: (context) => [
                    PopupMenuItem<Object>(
                      enabled: false,
                      height: 30,
                      child: Text(
                        'TEMA',
                        style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w700,
                          letterSpacing: 0.8,
                          color: Colores.tintaTenue,
                        ),
                      ),
                    ),
                    for (final modo in ModoTema.values)
                      PopupMenuItem<Object>(
                        value: modo,
                        child: ListTile(
                          leading: Icon(switch (modo) {
                            ModoTema.claro => Icons.light_mode_outlined,
                            ModoTema.oscuro => Icons.dark_mode_outlined,
                            ModoTema.sistema => Icons.phone_android_outlined,
                          }),
                          title: Text(modo.texto),
                          trailing: ref.read(modoTemaProvider) == modo
                              ? const Icon(
                                  Icons.check,
                                  size: 18,
                                  color: Colores.marca,
                                )
                              : null,
                          contentPadding: EdgeInsets.zero,
                        ),
                      ),
                    const PopupMenuDivider(),
                    PopupMenuItem<Object>(
                      enabled: false,
                      height: 30,
                      child: Text(
                        'NAVEGACIÓN',
                        style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w700,
                          letterSpacing: 0.8,
                          color: Colores.tintaTenue,
                        ),
                      ),
                    ),
                    for (final formato in FormatoNavegacion.values)
                      PopupMenuItem<Object>(
                        value: formato,
                        child: ListTile(
                          leading: Icon(iconoNavegacion(formato)),
                          title: Text(formato.texto),
                          trailing:
                              ref.read(formatoNavegacionProvider) == formato
                              ? const Icon(
                                  Icons.check,
                                  size: 18,
                                  color: Colores.marca,
                                )
                              : null,
                          contentPadding: EdgeInsets.zero,
                        ),
                      ),
                    const PopupMenuDivider(),
                    PopupMenuItem(
                      value: _AccionUsuario.perfil,
                      child: ListTile(
                        leading: Icon(Icons.person_outline),
                        title: Text('Ver mi perfil'),
                        contentPadding: EdgeInsets.zero,
                      ),
                    ),
                    PopupMenuItem(
                      value: _AccionUsuario.salir,
                      child: ListTile(
                        leading: Icon(Icons.logout, color: Colores.peligro),
                        title: Text(
                          'Cerrar sesión',
                          style: TextStyle(color: Colores.peligro),
                        ),
                        contentPadding: EdgeInsets.zero,
                      ),
                    ),
                  ],
                  child: CircleAvatar(
                    radius: 15,
                    backgroundColor: Colores.marca,
                    backgroundImage: usuario.foto == null
                        ? null
                        : NetworkImage(ArchivoApi.url(usuario.foto!)),
                    child: usuario.foto == null
                        ? Text(
                            usuario.inicial,
                            style: const TextStyle(
                              color: Colors.white,
                              fontSize: 13,
                              fontWeight: FontWeight.bold,
                            ),
                          )
                        : null,
                  ),
                ),
              ),
          ],
          bottom: const PreferredSize(
            preferredSize: Size.fromHeight(1),
            child: Divider(height: 1),
          ),
        ),
        body: child,
        // Con "Barra inferior": Inicio, Ventas, Pedidos, Stock y «Más» (todas las pantallas como aplicaciones).
        // Con "Menú lateral" se navega solo con el ☰ de arriba.
        bottomNavigationBar: barra
            ? AppBarraInferior(rutaActual: rutaActual)
            : null,
        floatingActionButton: accionFlotante,
      ),
    );
  }
}

enum _AccionUsuario { perfil, salir }
