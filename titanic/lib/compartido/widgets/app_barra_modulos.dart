import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/navegacion/menu.dart';
import '../../core/permisos/permisos.dart';
import '../../core/tema/colores.dart';
import '../../features/inicio/vistas/inicio_pagina.dart';

/// Los módulos que esta persona puede abrir, cada uno solo con las vistas que tiene permitidas. Mientras los
/// permisos cargan no hay ninguno: si no, la barra parpadearía con todo para quien no lo tiene.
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

/// La barra de abajo: un ícono por MÓDULO (no por vista suelta), igual que el panel web en el celular. Se desliza
/// a la derecha hasta el último módulo, sin botón "Más"; el módulo abierto lleva su nombre, y al tocar uno se
/// despliega la lista de sus vistas para ir a la que se quiera.
class AppBarraModulos extends ConsumerStatefulWidget {
  const AppBarraModulos({super.key, required this.rutaActual});

  final String rutaActual;

  @override
  ConsumerState<AppBarraModulos> createState() => _AppBarraModulosState();
}

class _AppBarraModulosState extends ConsumerState<AppBarraModulos> {
  final _llaveActiva = GlobalKey();
  String? _ultimaActiva;

  /// Que el módulo abierto quede a la vista: si es de los últimos, la barra se desliza sola hasta él.
  void _mostrarActiva(String? activa) {
    if (activa == _ultimaActiva) return;
    _ultimaActiva = activa;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final ctx = _llaveActiva.currentContext;
      if (ctx != null && mounted) {
        Scrollable.ensureVisible(
          ctx,
          alignment: 0.5,
          duration: const Duration(milliseconds: 250),
        );
      }
    });
  }

  Future<void> _abrirModulo(BuildContext botonContext, MenuGrupo grupo) async {
    final boton = botonContext.findRenderObject()! as RenderBox;
    final fondo =
        Navigator.of(context).overlay!.context.findRenderObject()! as RenderBox;
    final rect = Rect.fromPoints(
      boton.localToGlobal(Offset.zero, ancestor: fondo),
      boton.localToGlobal(boton.size.bottomRight(Offset.zero), ancestor: fondo),
    );

    final elegido = await showMenu<MenuItem>(
      context: context,
      // Se abre hacia arriba, desde el ícono: la barra está pegada al borde de abajo.
      position: RelativeRect.fromRect(
        rect.shift(Offset(0, -rect.height - 8)),
        Offset.zero & fondo.size,
      ),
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
    if (elegido != null && mounted && elegido.ruta != widget.rutaActual) {
      context.go(elegido.ruta);
    }
  }

  @override
  Widget build(BuildContext context) {
    final grupos = gruposVisibles(ref);
    final enInicio = widget.rutaActual == InicioPagina.ruta;
    final activa = enInicio ? null : resolverRuta(widget.rutaActual).grupo?.id;
    _mostrarActiva(activa ?? '__inicio');

    return SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(12, 4, 12, 8),
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: Colores.superficie,
            borderRadius: BorderRadius.circular(999),
            border: Border.all(color: Colores.linea),
            boxShadow: const [
              BoxShadow(
                color: Color(0x1F0F172A),
                blurRadius: 18,
                offset: Offset(0, 6),
              ),
            ],
          ),
          child: SizedBox(
            height: 56,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(999),
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(horizontal: 6),
                child: Row(
                  children: [
                    _BotonModulo(
                      key: enInicio ? _llaveActiva : null,
                      icono: Icons.home_outlined,
                      titulo: 'Inicio',
                      color: Colores.marca,
                      activo: enInicio,
                      onTap: (_) {
                        if (!enInicio) context.go(InicioPagina.ruta);
                      },
                    ),
                    for (final g in grupos)
                      _BotonModulo(
                        key: g.id == activa ? _llaveActiva : null,
                        icono: g.icono,
                        titulo: g.titulo,
                        color: g.color,
                        activo: g.id == activa,
                        onTap: (ctx) => _abrirModulo(ctx, g),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _BotonModulo extends StatelessWidget {
  const _BotonModulo({
    super.key,
    required this.icono,
    required this.titulo,
    required this.color,
    required this.activo,
    required this.onTap,
  });

  final IconData icono;
  final String titulo;
  final Color color;
  final bool activo;
  final void Function(BuildContext botonContext) onTap;

  @override
  Widget build(BuildContext context) {
    return Builder(
      builder: (botonContext) => Tooltip(
        message: titulo,
        child: InkWell(
          borderRadius: BorderRadius.circular(999),
          onTap: () => onTap(botonContext),
          child: AnimatedContainer(
            duration: const Duration(milliseconds: 220),
            curve: Curves.easeOut,
            margin: const EdgeInsets.symmetric(horizontal: 2, vertical: 6),
            padding: EdgeInsets.symmetric(horizontal: activo ? 14 : 12),
            decoration: BoxDecoration(
              color: activo
                  ? color.withValues(alpha: 0.12)
                  : Colors.transparent,
              borderRadius: BorderRadius.circular(999),
              border: activo
                  ? Border(left: BorderSide(color: color, width: 3))
                  : null,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(icono, size: 21, color: color),
                // El módulo abierto dice su nombre; los demás, solo el ícono (el nombre sale al mantenerlo).
                if (activo) ...[
                  const SizedBox(width: 6),
                  Text(
                    titulo,
                    style: TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w700,
                      color: color,
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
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
