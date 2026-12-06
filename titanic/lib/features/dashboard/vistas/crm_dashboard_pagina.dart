import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../datos/dashboard_modulos_modelos.dart';
import '../estado/dashboard_controlador.dart';
import '../estado/dashboard_modulos_controlador.dart';
import '../widgets/grafico_barras_h.dart';
import '../widgets/grafico_dona.dart';
import '../widgets/grafico_linea.dart';
import '../widgets/grafico_util.dart';
import '../widgets/marco_grafico.dart';
import '../widgets/tablero_pagina.dart';
import '../widgets/tarjeta_kpi.dart';

/// "#22c55e" → color; null si no se entiende.
Color? colorDeHex(String? hex) {
  final limpio = hex?.replaceFirst('#', '') ?? '';
  final n = int.tryParse(limpio, radix: 16);
  if (n == null || (limpio.length != 6 && limpio.length != 8)) return null;
  return Color(limpio.length == 6 ? 0xFF000000 | n : n);
}

/// Resumen de CRM: cuánto se gestiona y con qué resultado, lo que quedó por
/// seguir, y los clientes que están dejando de comprar.
class CrmDashboardPagina extends ConsumerWidget {
  const CrmDashboardPagina({super.key});

  static const ruta = '/dashboard/crm';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final periodo = ref.watch(periodoCrmProvider);
    final b = bloqueDe(ref.watch(crmDashboardProvider));
    final c = b.datos;
    final serie = c?.serie ?? const <DashDiaGestiones>[];

    return TableroPagina(
      ruta: ruta,
      conReporte: false,
      descripcion: c?.soloPropio == true
          ? 'Tus gestiones, lo que te queda por seguir y tus clientes que dejan de comprar.'
          : 'Las gestiones con clientes, lo que quedó por seguir y quién está dejando de comprar.',
      periodo: periodo,
      onPeriodo: (p) => ref.read(periodoCrmProvider.notifier).state = p,
      onRecargar: () => ref.read(crmDashboardProvider.notifier).recargar(),
      hijos: [
        FilaKpi(
          cargando: b.cargando,
          tarjetas: [
            if (c != null) ...[
              TarjetaKpi(
                titulo: 'Gestiones',
                valor: numeroEs(c.gestiones.toDouble()),
                color: PaletaDash.serie[0],
                icono: Icons.support_agent_outlined,
                serie: serie.map((d) => d.gestiones.toDouble()).toList(),
              ),
              TarjetaKpi(
                titulo: 'Clientes gestionados',
                valor: numeroEs(c.clientesGestionados.toDouble()),
                color: PaletaDash.serie[1],
                icono: Icons.people_outline,
                nota: 'Al menos una gestión en el período',
              ),
              TarjetaKpi(
                titulo: 'Seguimientos vencidos',
                valor: numeroEs(c.seguimientosVencidos.toDouble()),
                bajarEsBueno: true,
                color: c.seguimientosVencidos > 0
                    ? PaletaDash.mal
                    : PaletaDash.bien,
                icono: Icons.alarm_outlined,
                nota: '${c.seguimientosHoy} para hoy',
              ),
              if (c.clientesEnCaida != null)
                TarjetaKpi(
                  titulo: 'Clientes en caída',
                  valor: numeroEs(c.clientesEnCaida!.toDouble()),
                  bajarEsBueno: true,
                  color: PaletaDash.alerta,
                  icono: Icons.trending_down,
                  nota: c.montoEnRiesgo == null
                      ? null
                      : '${moneda(c.montoEnRiesgo!)} en riesgo',
                ),
            ],
          ],
        ),

        MarcoGrafico(
          titulo: 'Gestiones por día',
          subtitulo: 'Y las que abrieron una oportunidad',
          cargando: b.cargando,
          error: b.error,
          vacio: serie.every((d) => d.gestiones == 0),
          mensajeVacio: 'Sin gestiones en el período',
          alto: 220,
          contenido: () => GraficoLinea(
            alto: 220,
            etiquetas: serie.map((d) => diaCorto(d.fecha)).toList(),
            etiquetasLargas: serie.map((d) => diaLargo(d.fecha)).toList(),
            formato: (n) => numeroEs(n),
            formatoEje: (n) => numeroEs(n),
            series: [
              SerieLinea(
                id: 'gestiones',
                nombre: 'Gestiones',
                color: PaletaDash.serie[0],
                area: true,
                valores: serie.map((d) => d.gestiones.toDouble()).toList(),
              ),
              SerieLinea(
                id: 'oportunidades',
                nombre: 'Oportunidades',
                color: PaletaDash.bien,
                valores: serie.map((d) => d.oportunidades.toDouble()).toList(),
              ),
            ],
          ),
        ),

        MarcoGrafico(
          titulo: 'Cómo terminaron',
          subtitulo: 'Gestiones por resultado',
          cargando: b.cargando,
          error: b.error,
          vacio: c == null || c.porResultado.isEmpty,
          mensajeVacio: 'Sin gestiones en el período',
          alto: 180,
          contenido: () => GraficoDona(
            formato: (n) => numeroEs(n),
            centro: (
              titulo: 'Gestiones',
              valor: numeroEs(c!.gestiones.toDouble()),
            ),
            porciones: [
              for (final x in c.porResultado)
                PorcionDona(nombre: x.nombre, valor: x.valor),
            ],
          ),
        ),

        MarcoGrafico(
          titulo: 'Por tipo de gestión',
          cargando: b.cargando,
          error: b.error,
          vacio: c == null || c.porTipo.isEmpty,
          mensajeVacio: 'Sin gestiones en el período',
          alto: 180,
          contenido: () => GraficoBarrasH(
            formato: (n) => numeroEs(n),
            items: [
              for (final x in c!.porTipo)
                ItemBarraH(nombre: x.nombre, valor: x.valor),
            ],
          ),
        ),

        if (c == null || c.estadosCaida != null)
          MarcoGrafico(
            titulo: 'Clientes con caída de compras',
            subtitulo: 'En qué estado está cada uno',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || c.estadosCaida!.every((x) => x.valor == 0),
            mensajeVacio: 'Ningún cliente en caída',
            alto: 180,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              items: [
                for (final x in c!.estadosCaida!)
                  ItemBarraH(nombre: x.nombre, valor: x.valor),
              ],
            ),
          ),

        if (c == null || c.vendedoresCaida != null)
          MarcoGrafico(
            titulo: 'Caída por vendedor',
            subtitulo: 'Clientes en caída en la cartera de cada uno',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || c.vendedoresCaida!.isEmpty,
            mensajeVacio: 'Sin vendedores con cartera',
            alto: 200,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              unColor: PaletaDash.alerta,
              items: [
                for (final x in c!.vendedoresCaida!)
                  ItemBarraH(
                    nombre: x.nombre,
                    valor: x.valor,
                    detalle: x.cantidad > 0 ? 'de ${x.cantidad}' : null,
                  ),
              ],
            ),
          ),

        if (c == null || c.porCategoria != null)
          MarcoGrafico(
            titulo: 'Clientes por categoría',
            subtitulo: c == null || (c.subieron == null && c.bajaron == null)
                ? null
                : '${c.subieron ?? 0} subieron y ${c.bajaron ?? 0} bajaron en el último cálculo',
            cargando: b.cargando,
            error: b.error,
            vacio: c == null || c.porCategoria!.isEmpty,
            mensajeVacio: 'Sin categorías calculadas',
            alto: 180,
            contenido: () => GraficoDona(
              formato: (n) => numeroEs(n),
              porciones: [
                for (final x in c!.porCategoria!)
                  PorcionDona(
                    nombre: x.nombre,
                    valor: x.valor,
                    color: colorDeHex(x.color),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
