import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../datos/dashboard_modulos_modelos.dart';
import '../estado/dashboard_controlador.dart';
import '../estado/dashboard_modulos_controlador.dart';
import '../widgets/grafico_barras.dart';
import '../widgets/grafico_barras_h.dart';
import '../widgets/grafico_dona.dart';
import '../widgets/grafico_medidor.dart';
import '../widgets/grafico_util.dart';
import '../widgets/marco_grafico.dart';
import '../widgets/tablero_pagina.dart';
import '../widgets/tarjeta_kpi.dart';

/// Color del % de visitas atendidas: verde desde el 90%, ámbar desde el 70%.
Color colorCumplimiento(double pct) => pct >= 90
    ? PaletaDash.bien
    : pct >= 70
    ? PaletaDash.alerta
    : PaletaDash.mal;

/// Resumen de DMS: cuánto de lo programado se visitó, por ruta y por día, y
/// lo que volvió en devoluciones.
class VisitasDashboardPagina extends ConsumerWidget {
  const VisitasDashboardPagina({super.key});

  static const ruta = '/dashboard/visitas';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final periodo = ref.watch(periodoVisitasProvider);
    final b = bloqueDe(ref.watch(visitasDashboardProvider));
    final v = b.datos;
    final serie = v?.serie ?? const <DashDiaVisitas>[];

    return TableroPagina(
      ruta: ruta,
      conReporte: false,
      descripcion: v?.soloPropio == true
          ? 'Tus rutas: cuánto de lo programado se visitó y lo que se devolvió.'
          : 'Cuánto de lo programado se visitó, por ruta y por día, y lo que se devolvió.',
      periodo: periodo,
      onPeriodo: (p) => ref.read(periodoVisitasProvider.notifier).state = p,
      onRecargar: () => ref.read(visitasDashboardProvider.notifier).recargar(),
      hijos: [
        FilaKpi(
          cargando: b.cargando,
          tarjetas: [
            if (v != null) ...[
              TarjetaKpi(
                titulo: 'Visitas programadas',
                valor: numeroEs(v.programadas.toDouble()),
                color: PaletaDash.serie[0],
                icono: Icons.event_note_outlined,
                serie: serie.map((d) => d.programadas.toDouble()).toList(),
              ),
              TarjetaKpi(
                titulo: 'Atendidas',
                valor: numeroEs(v.atendidas.toDouble()),
                color: PaletaDash.bien,
                icono: Icons.how_to_reg_outlined,
                nota: v.cumplimiento == null
                    ? 'Sin visitas'
                    : '${porcentaje(v.cumplimiento!, 0)} de lo programado',
              ),
              TarjetaKpi(
                titulo: 'Pedidos en visitas',
                valor: moneda(v.importe),
                color: PaletaDash.serie[2],
                icono: Icons.shopping_cart_outlined,
                nota: 'Lo que sumaron los pedidos tomados',
              ),
              if (v.devolucionesAprobadas != null)
                TarjetaKpi(
                  titulo: 'Devoluciones',
                  valor: moneda(v.devolucionesAprobadas!),
                  bajarEsBueno: true,
                  color: PaletaDash.mal,
                  icono: Icons.assignment_return_outlined,
                  nota:
                      '${v.cantidadAprobadas ?? 0} aprobadas'
                      '${(v.porAprobar ?? 0) > 0 ? ' · ${v.porAprobar} por aprobar' : ''}',
                ),
            ],
          ],
        ),

        // Sin `vacio`: sin visitas el medidor dice "—", que ya es la respuesta.
        MarcoGrafico(
          titulo: 'Cumplimiento',
          subtitulo: 'De las visitas programadas, las que se atendieron',
          cargando: b.cargando,
          error: b.error,
          alto: 190,
          contenido: () => Center(
            child: GraficoMedidor(
              valor: v?.cumplimiento,
              titulo: 'visitas atendidas',
              meta: 90,
            ),
          ),
        ),

        MarcoGrafico(
          titulo: 'Visitas por día',
          subtitulo: 'Programadas frente a atendidas',
          cargando: b.cargando,
          error: b.error,
          vacio: serie.every((d) => d.programadas == 0 && d.atendidas == 0),
          mensajeVacio: 'Sin visitas en el período',
          alto: 240,
          contenido: () => GraficoBarras(
            alto: 240,
            etiquetas: serie.map((d) => diaCorto(d.fecha)).toList(),
            etiquetasLargas: serie.map((d) => diaLargo(d.fecha)).toList(),
            series: [
              SerieBarra(
                id: 'programadas',
                nombre: 'Programadas',
                color: PaletaDash.neutro,
                valores: serie.map((d) => d.programadas.toDouble()).toList(),
              ),
              SerieBarra(
                id: 'atendidas',
                nombre: 'Atendidas',
                color: PaletaDash.bien,
                valores: serie.map((d) => d.atendidas.toDouble()).toList(),
              ),
            ],
            formato: (n) => numeroEs(n),
            formatoEje: (n) => numeroEs(n),
          ),
        ),

        MarcoGrafico(
          titulo: 'Cumplimiento por ruta',
          subtitulo: 'Verde desde el 90%',
          cargando: b.cargando,
          error: b.error,
          vacio: v == null || v.porRuta.isEmpty,
          mensajeVacio: 'Sin visitas programadas',
          alto: 220,
          contenido: () => GraficoBarrasH(
            maximo: 100,
            formato: (n) => porcentaje(n, 0),
            items: [
              for (final x in v!.porRuta)
                ItemBarraH(
                  nombre: x.nombre,
                  valor: x.valor,
                  color: colorCumplimiento(x.valor),
                  detalle: '${x.cantidad} prog.',
                ),
            ],
          ),
        ),

        MarcoGrafico(
          titulo: 'Cumplimiento por día de la semana',
          cargando: b.cargando,
          error: b.error,
          vacio: v == null || v.porDiaSemana.isEmpty,
          alto: 200,
          contenido: () => GraficoBarras(
            alto: 200,
            etiquetas: v!.porDiaSemana
                .map(
                  (x) =>
                      x.nombre.length > 3 ? x.nombre.substring(0, 3) : x.nombre,
                )
                .toList(),
            etiquetasLargas: v.porDiaSemana
                .map((x) => '${x.nombre} · ${x.cantidad} programadas')
                .toList(),
            series: [
              SerieBarra(
                id: 'pct',
                nombre: 'Atendidas',
                color: PaletaDash.bien,
                valores: v.porDiaSemana.map((x) => x.valor).toList(),
              ),
            ],
            colorDe: (valor, _) => colorCumplimiento(valor),
            formato: (n) => porcentaje(n, 0),
            formatoEje: (n) => porcentaje(n, 0),
          ),
        ),

        if (v == null || v.devolucionesPorMotivo != null)
          MarcoGrafico(
            titulo: 'Por qué se devuelve',
            subtitulo: 'Devoluciones aprobadas, por motivo',
            cargando: b.cargando,
            error: b.error,
            vacio: v == null || v.devolucionesPorMotivo!.isEmpty,
            mensajeVacio: 'Sin devoluciones en el período',
            alto: 180,
            contenido: () => GraficoDona(
              formato: (n) => moneda(n),
              centro: (
                titulo: 'Devuelto',
                valor: moneda(v!.devolucionesAprobadas ?? 0),
              ),
              porciones: [
                for (final x in v.devolucionesPorMotivo!)
                  PorcionDona(nombre: x.nombre, valor: x.valor),
              ],
            ),
          ),

        if (v == null || v.devolucionesDestino != null)
          MarcoGrafico(
            titulo: 'A dónde fue lo devuelto',
            subtitulo: 'Lo que volvió al stock y lo que fue merma',
            cargando: b.cargando,
            error: b.error,
            vacio:
                v == null || v.devolucionesDestino!.every((x) => x.valor == 0),
            mensajeVacio: 'Sin devoluciones en el período',
            alto: 160,
            contenido: () => GraficoBarrasH(
              formato: (n) => moneda(n),
              items: [
                for (final x in v!.devolucionesDestino!)
                  ItemBarraH(
                    nombre: x.nombre,
                    valor: x.valor,
                    color: x.nombre.toLowerCase().contains('merma')
                        ? PaletaDash.mal
                        : PaletaDash.bien,
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
