import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/navegacion/formato_navegacion.dart';
import '../../core/navegacion/menu.dart';
import '../../core/permisos/permisos.dart';
import '../../core/tema/colores.dart';
import '../../core/tema/tema_controlador.dart';
import '../../features/auth/estado/auth_controlador.dart';
import '../../features/inicio/vistas/inicio_pagina.dart';

/// Los módulos que esta persona puede abrir, cada uno solo con las vistas que tiene permitidas. Mientras los
/// permisos cargan no hay ninguno: si no, la pantalla parpadearía con todo para quien no lo tiene.
List<MenuGrupo> gruposVisibles(WidgetRef ref) {
  if (ref.watch(misPermisosProvider).valueOrNull == null) return const [];
  return [
    for (final g in menuGrupos)
      if (g.items
              .where(
                (i) =>
                    puedeVer(ref, i.id) ||
                    i.incluye.any((s) => puedeVer(ref, s)),
              )
              .toList()
          case final items when items.isNotEmpty)
        MenuGrupo(id: g.id, titulo: g.titulo, icono: g.icono, items: items),
  ];
}

/// Lo que siempre está a mano abajo: lo que más se usa en la calle. Cada uno sale solo si la persona lo puede ver.
const _fijos = [
  (
    id: 'fact.notaventa',
    icono: Icons.receipt_long_outlined,
    activo: Icons.receipt_long,
    nombre: 'Ventas',
  ),
  (
    id: 'fact.pedidos',
    icono: Icons.assignment_outlined,
    activo: Icons.assignment,
    nombre: 'Pedidos',
  ),
  (
    id: 'inv.stock',
    icono: Icons.warehouse_outlined,
    activo: Icons.warehouse,
    nombre: 'Stock',
  ),
];

String _rutaDe(String id) => '/${id.split('.').join('/')}';

/// La barra de abajo: Inicio, Ventas, Pedidos, Stock y «Más», que abre todas las pantallas como aplicaciones
/// agrupadas por módulo (con buscador). Es la forma que toma la app con la navegación "Barra inferior".
class AppBarraInferior extends ConsumerWidget {
  const AppBarraInferior({super.key, required this.rutaActual});

  final String rutaActual;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final cargados = ref.watch(misPermisosProvider).valueOrNull != null;
    final fijos = [
      for (final f in _fijos)
        if (cargados && puedeVer(ref, f.id)) f,
    ];
    final enInicio = rutaActual == InicioPagina.ruta;
    final enFijo = enInicio || fijos.any((f) => _rutaDe(f.id) == rutaActual);

    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colores.superficie,
        border: Border(top: BorderSide(color: Colores.linea)),
        boxShadow: const [
          BoxShadow(
            color: Color(0x0F000000),
            blurRadius: 16,
            offset: Offset(0, -4),
          ),
        ],
      ),
      child: SafeArea(
        top: false,
        child: SizedBox(
          height: 62,
          child: Row(
            children: [
              _Boton(
                icono: enInicio ? Icons.home_rounded : Icons.home_outlined,
                nombre: 'Inicio',
                activo: enInicio,
                onTap: () {
                  if (!enInicio) context.go(InicioPagina.ruta);
                },
              ),
              for (final f in fijos)
                _Boton(
                  icono: _rutaDe(f.id) == rutaActual ? f.activo : f.icono,
                  nombre: f.nombre,
                  activo: _rutaDe(f.id) == rutaActual,
                  onTap: () {
                    if (_rutaDe(f.id) != rutaActual) context.go(_rutaDe(f.id));
                  },
                ),
              // Resaltado cuando se está en una pantalla que no es de las fijas: de ahí se llegó.
              _Boton(
                icono: Icons.apps_rounded,
                nombre: 'Más',
                activo: !enFijo,
                lleno: !enFijo,
                onTap: () => abrirAplicaciones(context, rutaActual),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Boton extends StatelessWidget {
  const _Boton({
    required this.icono,
    required this.nombre,
    required this.activo,
    required this.onTap,
    this.lleno = false,
  });

  final IconData icono;
  final String nombre;
  final bool activo;
  final bool lleno;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = lleno
        ? Colors.white
        : (activo ? Colores.marca : Colores.tintaSuave);

    return Expanded(
      child: Semantics(
        selected: activo,
        button: true,
        label: nombre,
        child: InkResponse(
          onTap: onTap,
          radius: 36,
          // Con la letra grande del teléfono se achica entera en vez de desbordarse.
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                AnimatedContainer(
                  duration: const Duration(milliseconds: 200),
                  width: 52,
                  height: 30,
                  decoration: BoxDecoration(
                    color: lleno
                        ? Colores.marca
                        : (activo
                              ? Colores.marca.withValues(alpha: 0.14)
                              : Colors.transparent),
                    borderRadius: BorderRadius.circular(15),
                  ),
                  child: Icon(icono, size: 22, color: color),
                ),
                const SizedBox(height: 3),
                Text(
                  nombre,
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: activo ? FontWeight.w700 : FontWeight.w500,
                    color: activo ? Colores.marca : Colores.tintaSuave,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Todas las pantallas como aplicaciones: un ícono de color por vista, agrupadas por módulo.
Future<void> abrirAplicaciones(BuildContext context, String rutaActual) {
  return Navigator.of(context).push(
    PageRouteBuilder<void>(
      transitionDuration: const Duration(milliseconds: 260),
      reverseTransitionDuration: const Duration(milliseconds: 200),
      pageBuilder: (_, _, _) => AppAplicaciones(rutaActual: rutaActual),
      transitionsBuilder: (_, anim, _, child) {
        final curva = CurvedAnimation(parent: anim, curve: Curves.easeOutCubic);
        return FadeTransition(
          opacity: curva,
          child: SlideTransition(
            position: Tween(
              begin: const Offset(0, 0.06),
              end: Offset.zero,
            ).animate(curva),
            child: child,
          ),
        );
      },
    ),
  );
}

/// Minúsculas y sin tildes: "configuracion" encuentra "Configuración".
String _normalizar(String t) {
  const con = 'áéíóúüñ';
  const sin = 'aeiouun';
  var r = t.toLowerCase();
  for (var i = 0; i < con.length; i++) {
    r = r.replaceAll(con[i], sin[i]);
  }
  return r;
}

class AppAplicaciones extends ConsumerStatefulWidget {
  const AppAplicaciones({super.key, required this.rutaActual});

  final String rutaActual;

  @override
  ConsumerState<AppAplicaciones> createState() => _AppAplicacionesState();
}

class _AppAplicacionesState extends ConsumerState<AppAplicaciones> {
  String _busqueda = '';

  void _ir(String ruta) {
    final router = GoRouter.of(context);
    Navigator.of(context).pop();
    if (ruta != widget.rutaActual) router.go(ruta);
  }

  /// Al tocar un módulo se despliega, desde su ícono, la lista de sus vistas.
  Future<void> _abrirModulo(BuildContext icono, MenuGrupo grupo) async {
    final caja = icono.findRenderObject()! as RenderBox;
    final fondo =
        Navigator.of(context).overlay!.context.findRenderObject()! as RenderBox;
    final rect = Rect.fromPoints(
      caja.localToGlobal(Offset.zero, ancestor: fondo),
      caja.localToGlobal(caja.size.bottomRight(Offset.zero), ancestor: fondo),
    );

    final elegido = await showMenu<MenuItem>(
      context: context,
      position: RelativeRect.fromRect(rect, Offset.zero & fondo.size),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
      color: Colores.superficie,
      elevation: 8,
      constraints: const BoxConstraints(minWidth: 230, maxWidth: 290),
      items: [
        PopupMenuItem<MenuItem>(
          enabled: false,
          height: 34,
          child: Text(
            grupo.titulo.toUpperCase(),
            style: TextStyle(
              fontSize: 11,
              fontWeight: FontWeight.w800,
              letterSpacing: 0.8,
              color: grupo.color,
            ),
          ),
        ),
        for (final item in grupo.items)
          PopupMenuItem<MenuItem>(
            value: item,
            height: 44,
            child: _VistaDelModulo(
              item: item,
              color: grupo.color,
              activa: item.ruta == widget.rutaActual,
            ),
          ),
      ],
    );
    if (elegido != null && mounted) _ir(elegido.ruta);
  }

  @override
  Widget build(BuildContext context) {
    final usuario = ref.watch(authProvider).usuario;
    final q = _normalizar(_busqueda.trim());

    final grupos = gruposVisibles(ref);
    final activo = resolverRuta(widget.rutaActual).grupo?.id;

    // Al buscar sí salen las pantallas sueltas: "caja" lleva directo a Mi caja. Sin texto, un ícono por módulo.
    final encontradas = q.isEmpty
        ? const <({String titulo, Color color, List<MenuItem> items})>[]
        : [
            for (final g in grupos)
              (
                titulo: g.titulo,
                color: g.color,
                items: g.items
                    .where(
                      (i) => _normalizar('${i.titulo} ${g.titulo}').contains(q),
                    )
                    .toList(),
              ),
          ].where((s) => s.items.isNotEmpty).toList();

    return Scaffold(
      backgroundColor: Colores.fondo,
      body: SafeArea(
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 12, 12, 8),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      'Aplicaciones',
                      style: TextStyle(
                        fontSize: 22,
                        fontWeight: FontWeight.w800,
                        color: Colores.tinta,
                      ),
                    ),
                  ),
                  IconButton.filledTonal(
                    onPressed: () => Navigator.of(context).pop(),
                    icon: const Icon(Icons.close),
                    tooltip: 'Cerrar',
                  ),
                ],
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
              child: TextField(
                onChanged: (v) => setState(() => _busqueda = v),
                decoration: const InputDecoration(
                  hintText: 'Buscar pantalla…',
                  prefixIcon: Icon(Icons.search),
                  isDense: true,
                ),
              ),
            ),
            Expanded(
              child: ListView(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 24),
                children: [
                  if (q.isEmpty) ...[
                    _Seccion('Módulos'),
                    GridView(
                      shrinkWrap: true,
                      physics: const NeverScrollableScrollPhysics(),
                      gridDelegate:
                          const SliverGridDelegateWithFixedCrossAxisCount(
                            crossAxisCount: 4,
                            mainAxisSpacing: 8,
                            crossAxisSpacing: 6,
                            mainAxisExtent: 104,
                          ),
                      children: [
                        _App(
                          icono: Icons.home_outlined,
                          titulo: 'Inicio',
                          color: Colores.marca,
                          actual: widget.rutaActual == InicioPagina.ruta,
                          onTap: (_) => _ir(InicioPagina.ruta),
                        ),
                        for (final g in grupos)
                          _App(
                            icono: g.icono,
                            titulo: g.titulo,
                            color: g.color,
                            actual: g.id == activo,
                            onTap: (ctx) => _abrirModulo(ctx, g),
                          ),
                      ],
                    ),
                  ] else if (encontradas.isEmpty)
                    Padding(
                      padding: const EdgeInsets.symmetric(vertical: 40),
                      child: Center(
                        child: Text(
                          'Ninguna pantalla se llama así',
                          style: TextStyle(color: Colores.tintaSuave),
                        ),
                      ),
                    )
                  else
                    for (final s in encontradas) ...[
                      _Seccion(s.titulo),
                      GridView(
                        shrinkWrap: true,
                        physics: const NeverScrollableScrollPhysics(),
                        gridDelegate:
                            const SliverGridDelegateWithFixedCrossAxisCount(
                              crossAxisCount: 4,
                              mainAxisSpacing: 8,
                              crossAxisSpacing: 6,
                              mainAxisExtent: 104,
                            ),
                        children: [
                          for (final item in s.items)
                            _App(
                              icono: item.icono,
                              titulo: item.titulo,
                              color: s.color,
                              actual: item.ruta == widget.rutaActual,
                              onTap: (_) => _ir(item.ruta),
                            ),
                        ],
                      ),
                      const SizedBox(height: 10),
                    ],
                  if (q.isEmpty) ...[
                    const SizedBox(height: 8),
                    _Cuenta(
                      nombre: usuario?.nombre,
                      email: usuario?.email,
                      onSalir: () {
                        Navigator.of(context).pop();
                        ref.read(authProvider.notifier).salir();
                      },
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Seccion extends StatelessWidget {
  const _Seccion(this.titulo);

  final String titulo;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 8, bottom: 10, left: 4),
    child: Text(
      titulo.toUpperCase(),
      style: TextStyle(
        fontSize: 11,
        fontWeight: FontWeight.w800,
        letterSpacing: 1.1,
        color: Colores.tintaSuave,
      ),
    ),
  );
}

/// Un ícono de aplicación: el color del módulo en degradé, y el nombre debajo.
class _App extends StatelessWidget {
  const _App({
    required this.icono,
    required this.titulo,
    required this.color,
    required this.actual,
    required this.onTap,
  });

  final IconData icono;
  final String titulo;
  final Color color;
  final bool actual;

  /// Recibe el contexto del ícono: de ahí se despliega la lista del módulo.
  final void Function(BuildContext icono) onTap;

  @override
  Widget build(BuildContext context) {
    // El segundo tono del degradé: el mismo color, más oscuro y corrido hacia el cálido.
    final hsl = HSLColor.fromColor(color);
    final otro = hsl
        .withHue((hsl.hue + 18) % 360)
        .withLightness((hsl.lightness * 0.85).clamp(0.0, 1.0))
        .toColor();

    return InkWell(
      onTap: () => onTap(context),
      borderRadius: BorderRadius.circular(16),
      child: Column(
        children: [
          Container(
            width: 58,
            height: 58,
            decoration: BoxDecoration(
              gradient: LinearGradient(
                colors: [color, otro],
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
              ),
              borderRadius: BorderRadius.circular(18),
              border: actual
                  ? Border.all(color: Colores.tinta, width: 2.5)
                  : null,
              boxShadow: [
                BoxShadow(
                  color: color.withValues(alpha: 0.35),
                  blurRadius: 12,
                  offset: const Offset(0, 6),
                ),
              ],
            ),
            child: Icon(icono, color: Colors.white, size: 27),
          ),
          const SizedBox(height: 6),
          Text(
            titulo,
            textAlign: TextAlign.center,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 11,
              height: 1.15,
              fontWeight: FontWeight.w500,
              color: Colores.tinta,
            ),
          ),
        ],
      ),
    );
  }
}

/// Al pie de Aplicaciones: quién está conectado, el tema, la navegación y cerrar sesión.
class _Cuenta extends ConsumerWidget {
  const _Cuenta({this.nombre, this.email, required this.onSalir});

  final String? nombre;
  final String? email;
  final VoidCallback onSalir;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final tema = ref.watch(modoTemaProvider);
    final navegacion = ref.watch(formatoNavegacionProvider);
    final titulo = TextStyle(
      fontSize: 12,
      fontWeight: FontWeight.w700,
      color: Colores.tintaSuave,
    );

    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: Colores.superficie,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: Colores.linea),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (nombre != null) ...[
            Row(
              children: [
                CircleAvatar(
                  backgroundColor: Colores.marca,
                  foregroundColor: Colors.white,
                  child: Text(
                    nombre!.isNotEmpty ? nombre![0].toUpperCase() : '?',
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        nombre!,
                        style: TextStyle(
                          fontWeight: FontWeight.w700,
                          color: Colores.tinta,
                        ),
                      ),
                      if (email != null)
                        Text(
                          email!,
                          style: TextStyle(
                            fontSize: 12,
                            color: Colores.tintaSuave,
                          ),
                        ),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
          ],
          Text('Tema', style: titulo),
          const SizedBox(height: 6),
          SegmentedButton<ModoTema>(
            showSelectedIcon: false,
            segments: [
              for (final m in ModoTema.values)
                ButtonSegment(
                  value: m,
                  label: Text(m.texto),
                  icon: Icon(switch (m) {
                    ModoTema.claro => Icons.light_mode_outlined,
                    ModoTema.oscuro => Icons.dark_mode_outlined,
                    ModoTema.sistema => Icons.phone_android_outlined,
                  }, size: 18),
                ),
            ],
            selected: {tema},
            onSelectionChanged: (s) =>
                ref.read(modoTemaProvider.notifier).cambiar(s.first),
          ),
          const SizedBox(height: 12),
          Text('Navegación', style: titulo),
          const SizedBox(height: 6),
          SegmentedButton<FormatoNavegacion>(
            showSelectedIcon: false,
            segments: [
              for (final f in FormatoNavegacion.values)
                ButtonSegment(
                  value: f,
                  label: Text(f.texto),
                  icon: Icon(iconoNavegacion(f), size: 18),
                ),
            ],
            selected: {navegacion},
            onSelectionChanged: (s) {
              ref.read(formatoNavegacionProvider.notifier).cambiar(s.first);
              // Con el menú lateral la barra (y esta pantalla) ya no van: se vuelve a la vista.
              if (s.first == FormatoNavegacion.lateral) {
                Navigator.of(context).pop();
              }
            },
          ),
          const SizedBox(height: 8),
          TextButton.icon(
            onPressed: onSalir,
            style: TextButton.styleFrom(foregroundColor: Colores.peligro),
            icon: const Icon(Icons.logout),
            label: const Text('Cerrar sesión'),
          ),
        ],
      ),
    );
  }
}

class _VistaDelModulo extends StatelessWidget {
  const _VistaDelModulo({
    required this.item,
    required this.color,
    required this.activa,
  });

  final MenuItem item;
  final Color color;
  final bool activa;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Icon(item.icono, size: 18, color: activa ? color : Colores.tintaSuave),
        const SizedBox(width: 12),
        Expanded(
          child: Text(
            item.titulo,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 13.5,
              fontWeight: activa ? FontWeight.w700 : FontWeight.w400,
              color: activa ? color : Colores.tinta,
            ),
          ),
        ),
        // Punto tenue: la vista todavía no tiene pantalla en la app, igual que en el menú.
        if (item.pendiente)
          Container(
            width: 6,
            height: 6,
            margin: const EdgeInsets.only(right: 6),
            decoration: BoxDecoration(
              color: Colores.lineaFuerte,
              shape: BoxShape.circle,
            ),
          ),
        Icon(Icons.chevron_right, size: 18, color: Colores.tintaTenue),
      ],
    );
  }
}

IconData iconoNavegacion(FormatoNavegacion f) => switch (f) {
  FormatoNavegacion.barra => Icons.call_to_action_outlined,
  FormatoNavegacion.lateral => Icons.view_sidebar_outlined,
};
