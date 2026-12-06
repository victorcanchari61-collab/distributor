import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../datos/dashboard_modulos_modelos.dart';
import '../estado/dashboard_controlador.dart';
import '../estado/dashboard_modulos_controlador.dart';
import '../widgets/grafico_barras.dart';
import '../widgets/grafico_barras_h.dart';
import '../widgets/grafico_dona.dart';
import '../widgets/grafico_util.dart';
import '../widgets/marco_grafico.dart';
import '../widgets/tablero_pagina.dart';
import '../widgets/tarjeta_kpi.dart';

/// Resumen de Configuración: quién usa el sistema y con qué rol, los permisos
/// pedidos, y cuánto se cambia (la auditoría).
class ConfigDashboardPagina extends ConsumerWidget {
  const ConfigDashboardPagina({super.key});

  static const ruta = '/dashboard/config';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final periodo = ref.watch(periodoConfigProvider);
    final b = bloqueDe(ref.watch(configDashboardProvider));
    final c = b.datos;
    final dias = c?.cambiosPorDia ?? const <DashDiaCambios>[];

    return TableroPagina(
      ruta: ruta,
      conReporte: false,
      descripcion:
          'Usuarios y roles, los permisos pedidos y cuánto se cambia en el sistema.',
      periodo: periodo,
      onPeriodo: (p) => ref.read(periodoConfigProvider.notifier).state = p,
      onRecargar: () => ref.read(configDashboardProvider.notifier).recargar(),
      hijos: [
        FilaKpi(
          cargando: b.cargando,
          tarjetas: [
            if (c != null) ...[
              TarjetaKpi(
                titulo: 'Usuarios activos',
                valor: numeroEs(c.usuariosActivos.toDouble()),
                color: PaletaDash.serie[0],
                icono: Icons.manage_accounts_outlined,
                nota: '${c.usuariosInactivos} inactivos · ${c.roles} roles',
              ),
              if (c.solicitudesPendientes != null)
                TarjetaKpi(
                  titulo: 'Permisos por atender',
                  valor: numeroEs(c.solicitudesPendientes!.toDouble()),
                  bajarEsBueno: true,
                  color: c.solicitudesPendientes! > 0
                      ? PaletaDash.alerta
                      : PaletaDash.bien,
                  icono: Icons.key_outlined,
                  nota:
                      '${c.solicitudesAprobadas ?? 0} aprobados · '
                      '${c.solicitudesRechazadas ?? 0} rechazados',
                ),
              if (c.permisosSueltos != null)
                TarjetaKpi(
                  titulo: 'Permisos sueltos',
                  valor: numeroEs(c.permisosSueltos!.toDouble()),
                  color: PaletaDash.serie[3],
                  icono: Icons.person_pin_outlined,
                  nota: 'Dados a una persona, no a su rol',
                ),
              if (c.cambios != null)
                TarjetaKpi(
                  titulo: 'Cambios registrados',
                  valor: numeroEs(c.cambios!.toDouble()),
                  color: PaletaDash.serie[1],
                  icono: Icons.history_outlined,
                  serie: dias.map((d) => d.cambios.toDouble()).toList(),
                  nota: '${c.eliminaciones ?? 0} eliminaciones',
                ),
            ],
          ],
        ),

        MarcoGrafico(
          titulo: 'Usuarios por rol',
          cargando: b.cargando,
          error: b.error,
          vacio: c == null || c.usuariosPorRol.isEmpty,
          mensajeVacio: 'Sin usuarios activos',
          alto: 180,
          contenido: () => GraficoDona(
            formato: (n) => numeroEs(n),
            centro: (
              titulo: 'Usuarios',
              valor: numeroEs(c!.usuariosActivos.toDouble()),
            ),
            porciones: [
              for (final x in c.usuariosPorRol)
                PorcionDona(nombre: x.nombre, valor: x.valor),
            ],
          ),
        ),

        if (c == null || c.cambiosPorDia != null) ...[
          MarcoGrafico(
            titulo: 'Cambios por día',
            subtitulo: 'Lo que registró la auditoría',
            cargando: b.cargando,
            error: b.error,
            vacio: dias.every((d) => d.cambios == 0),
            mensajeVacio: 'Sin cambios en el período',
            alto: 220,
            contenido: () => GraficoBarras(
              alto: 220,
              etiquetas: dias.map((d) => diaCorto(d.fecha)).toList(),
              etiquetasLargas: dias.map((d) => diaLargo(d.fecha)).toList(),
              series: [
                SerieBarra(
                  id: 'cambios',
                  nombre: 'Cambios',
                  color: PaletaDash.serie[1],
                  valores: dias.map((d) => d.cambios.toDouble()).toList(),
                ),
              ],
              formato: (n) => numeroEs(n),
              formatoEje: (n) => numeroEs(n),
            ),
          ),
          MarcoGrafico(
            titulo: 'Qué se hizo',
            subtitulo: 'Cambios por acción',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || (c.porAccion ?? const []).isEmpty,
            mensajeVacio: 'Sin cambios en el período',
            alto: 180,
            contenido: () => GraficoDona(
              formato: (n) => numeroEs(n),
              centro: (
                titulo: 'Cambios',
                valor: numeroEs((c!.cambios ?? 0).toDouble()),
              ),
              porciones: [
                for (final x in c.porAccion!)
                  PorcionDona(
                    nombre: x.nombre,
                    valor: x.valor,
                    color: x.nombre.toLowerCase().startsWith('elimin')
                        ? PaletaDash.mal
                        : null,
                  ),
              ],
            ),
          ),
          MarcoGrafico(
            titulo: 'Qué se cambió',
            subtitulo: 'Los registros más tocados',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || (c.porEntidad ?? const []).isEmpty,
            mensajeVacio: 'Sin cambios en el período',
            alto: 200,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              unColor: PaletaDash.serie[1],
              items: [
                for (final x in c!.porEntidad!)
                  ItemBarraH(nombre: x.nombre, valor: x.valor),
              ],
            ),
          ),
          MarcoGrafico(
            titulo: 'Quién cambió',
            subtitulo: 'Los usuarios con más cambios',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || (c.porUsuario ?? const []).isEmpty,
            mensajeVacio: 'Sin cambios en el período',
            alto: 200,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              items: [
                for (final x in c!.porUsuario!)
                  ItemBarraH(nombre: x.nombre, valor: x.valor),
              ],
            ),
          ),
        ],
      ],
    );
  }
}
