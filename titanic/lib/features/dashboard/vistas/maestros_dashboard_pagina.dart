import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../estado/dashboard_controlador.dart';
import '../estado/dashboard_modulos_controlador.dart';
import '../widgets/grafico_barras.dart';
import '../widgets/grafico_barras_h.dart';
import '../widgets/grafico_dona.dart';
import '../widgets/grafico_util.dart';
import '../widgets/marco_grafico.dart';
import '../widgets/tablero_pagina.dart';
import '../widgets/tarjeta_kpi.dart';

/// Resumen de Maestros: cuántos clientes hay y cómo están repartidos, qué tan
/// completas están sus fichas, y lo que falta en el catálogo de productos.
class MaestrosDashboardPagina extends ConsumerWidget {
  const MaestrosDashboardPagina({super.key});

  static const ruta = '/dashboard/maestros';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final periodo = ref.watch(periodoMaestrosProvider);
    final b = bloqueDe(ref.watch(maestrosDashboardProvider));
    final m = b.datos;

    String clientes(int n) =>
        '${numeroEs(n.toDouble())} ${n == 1 ? 'cliente' : 'clientes'}';

    return TableroPagina(
      ruta: ruta,
      conReporte: false,
      descripcion: m?.soloPropio == true
          ? 'Los clientes de tus rutas: cuántos hay, dónde están y qué tan completas están sus fichas.'
          : 'Clientes, productos y proveedores: cuántos hay y qué les falta.',
      periodo: periodo,
      onPeriodo: (p) => ref.read(periodoMaestrosProvider.notifier).state = p,
      onRecargar: () => ref.read(maestrosDashboardProvider.notifier).recargar(),
      hijos: [
        FilaKpi(
          cargando: b.cargando,
          tarjetas: [
            if (m != null) ...[
              TarjetaKpi(
                titulo: 'Clientes activos',
                valor: numeroEs(m.clientesActivos.toDouble()),
                color: PaletaDash.serie[0],
                icono: Icons.people_outline,
                nota: '${numeroEs(m.clientesInactivos.toDouble())} inactivos',
              ),
              TarjetaKpi(
                titulo: 'Clientes nuevos',
                valor: numeroEs(m.clientesNuevos.toDouble()),
                color: PaletaDash.bien,
                icono: Icons.person_add_alt,
                nota: 'Dados de alta en el período',
              ),
              TarjetaKpi(
                titulo: 'Sin ruta',
                valor: numeroEs(m.clientesSinRuta.toDouble()),
                bajarEsBueno: true,
                color: m.clientesSinRuta > 0
                    ? PaletaDash.alerta
                    : PaletaDash.bien,
                icono: Icons.wrong_location_outlined,
                nota: m.clientesSinRuta > 0
                    ? 'Nadie los visita'
                    : 'Todos tienen ruta',
              ),
              if (m.productosActivos != null)
                TarjetaKpi(
                  titulo: 'Productos activos',
                  valor: numeroEs(m.productosActivos!.toDouble()),
                  color: PaletaDash.serie[2],
                  icono: Icons.inventory_2_outlined,
                  nota: [
                    if (m.presentaciones != null)
                      '${numeroEs(m.presentaciones!.toDouble())} presentaciones',
                    if (m.proveedoresActivos != null)
                      '${numeroEs(m.proveedoresActivos!.toDouble())} proveedores',
                  ].join(' · '),
                ),
              if (m.productosSinPrecio != null)
                TarjetaKpi(
                  titulo: 'Sin precio',
                  valor: numeroEs(m.productosSinPrecio!.toDouble()),
                  bajarEsBueno: true,
                  color: m.productosSinPrecio! > 0
                      ? PaletaDash.mal
                      : PaletaDash.bien,
                  icono: Icons.money_off_outlined,
                  nota: 'Productos que no se pueden vender',
                ),
              if (m.productosSinFoto != null)
                TarjetaKpi(
                  titulo: 'Sin foto',
                  valor: numeroEs(m.productosSinFoto!.toDouble()),
                  bajarEsBueno: true,
                  color: PaletaDash.neutro,
                  icono: Icons.hide_image_outlined,
                  nota: 'Productos sin imagen',
                ),
            ],
          ],
        ),

        MarcoGrafico(
          titulo: 'Clientes nuevos por mes',
          subtitulo: 'Los últimos doce meses',
          cargando: b.cargando,
          error: b.error,
          vacio: m == null || m.nuevosPorMes.every((x) => x.valor == 0),
          mensajeVacio: 'Sin clientes nuevos',
          alto: 220,
          contenido: () => GraficoBarras(
            alto: 220,
            etiquetas: m!.nuevosPorMes.map((x) => x.nombre).toList(),
            series: [
              SerieBarra(
                id: 'nuevos',
                nombre: 'Clientes nuevos',
                color: PaletaDash.bien,
                valores: m.nuevosPorMes.map((x) => x.valor).toList(),
              ),
            ],
            formato: (n) => numeroEs(n),
            formatoEje: (n) => numeroEs(n),
          ),
        ),

        MarcoGrafico(
          titulo: 'Qué tan completas están las fichas',
          subtitulo: 'De los clientes activos, cuántos tienen cada dato',
          cargando: b.cargando,
          error: b.error,
          vacio: m == null || m.completitud.isEmpty,
          alto: 200,
          contenido: () => GraficoBarrasH(
            maximo: 100,
            formato: (n) => porcentaje(n, 0),
            items: [
              for (final x in m!.completitud)
                ItemBarraH(
                  nombre: x.nombre,
                  valor: x.valor,
                  color: x.valor >= 90
                      ? PaletaDash.bien
                      : x.valor >= 60
                      ? PaletaDash.alerta
                      : PaletaDash.mal,
                  detalle: clientes(x.cantidad),
                ),
            ],
          ),
        ),

        MarcoGrafico(
          titulo: 'Clientes por ruta',
          cargando: b.cargando,
          error: b.error,
          vacio: m == null || m.clientesPorRuta.isEmpty,
          mensajeVacio: 'Sin rutas con clientes',
          alto: 220,
          contenido: () => GraficoBarrasH(
            formato: (n) => numeroEs(n),
            unColor: PaletaDash.serie[0],
            items: [
              for (final x in m!.clientesPorRuta)
                ItemBarraH(nombre: x.nombre, valor: x.valor),
            ],
          ),
        ),

        MarcoGrafico(
          titulo: 'Clientes por día de visita',
          subtitulo: 'Cuántos toca visitar cada día',
          cargando: b.cargando,
          error: b.error,
          vacio: m == null || m.clientesPorDia.isEmpty,
          alto: 200,
          contenido: () => GraficoBarras(
            alto: 200,
            etiquetas: m!.clientesPorDia
                .map(
                  (x) =>
                      x.nombre.length > 3 ? x.nombre.substring(0, 3) : x.nombre,
                )
                .toList(),
            etiquetasLargas: m.clientesPorDia.map((x) => x.nombre).toList(),
            series: [
              SerieBarra(
                id: 'clientes',
                nombre: 'Clientes',
                color: PaletaDash.serie[1],
                valores: m.clientesPorDia.map((x) => x.valor).toList(),
              ),
            ],
            formato: (n) => numeroEs(n),
            formatoEje: (n) => numeroEs(n),
          ),
        ),

        if (m == null || m.productosPorCategoria != null)
          MarcoGrafico(
            titulo: 'Productos por categoría',
            cargando: b.cargando,
            error: b.error,
            vacio: m == null || m.productosPorCategoria!.isEmpty,
            alto: 180,
            contenido: () => GraficoDona(
              formato: (n) => numeroEs(n),
              centro: (
                titulo: 'Productos',
                valor: numeroEs((m!.productosActivos ?? 0).toDouble()),
              ),
              porciones: [
                for (final x in m.productosPorCategoria!)
                  PorcionDona(
                    nombre: x.nombre,
                    valor: x.valor,
                    color: x.nombre.startsWith('Sin ')
                        ? PaletaDash.neutro
                        : null,
                  ),
              ],
            ),
          ),

        if (m == null || m.productosPorMarca != null)
          MarcoGrafico(
            titulo: 'Productos por marca',
            cargando: b.cargando,
            error: b.error,
            vacio: m == null || m.productosPorMarca!.isEmpty,
            alto: 200,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              items: [
                for (final x in m!.productosPorMarca!)
                  ItemBarraH(nombre: x.nombre, valor: x.valor),
              ],
            ),
          ),
      ],
    );
  }
}
