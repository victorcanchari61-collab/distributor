import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/tema/colores.dart';
import '../../../core/tema/dimensiones.dart';
import '../datos/dashboard_modelos.dart';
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

/// Los colores de cada marca de asistencia, los mismos del panel web.
const _colorPresente = PaletaDash.bien;
const _colorTardanza = PaletaDash.alerta;
const _colorFalta = PaletaDash.mal;
const _colorPermiso = Color(0xFF6366F1);

/// Resumen de RR. HH.: cuánta gente hay, cómo viene la asistencia (día por
/// día y persona por persona) y lo que cuesta la planilla.
class RrhhDashboardPagina extends ConsumerWidget {
  const RrhhDashboardPagina({super.key});

  static const ruta = '/dashboard/rrhh';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final periodo = ref.watch(periodoRrhhProvider);
    final b = bloqueDe(ref.watch(rrhhDashboardProvider));
    final r = b.datos;
    final serie = r?.serie ?? const <DashDiaAsistencia>[];

    return TableroPagina(
      ruta: ruta,
      conReporte: false,
      descripcion:
          'La gente, su asistencia día por día y lo que cuesta la planilla.',
      periodo: periodo,
      onPeriodo: (p) => ref.read(periodoRrhhProvider.notifier).state = p,
      onRecargar: () => ref.read(rrhhDashboardProvider.notifier).recargar(),
      hijos: [
        FilaKpi(
          cargando: b.cargando,
          tarjetas: [
            if (r != null) ...[
              TarjetaKpi(
                titulo: 'Empleados activos',
                valor: numeroEs(r.empleadosActivos.toDouble()),
                color: PaletaDash.serie[0],
                icono: Icons.badge_outlined,
                nota: '${r.ingresos} ingresos · ${r.ceses} ceses',
              ),
              if (r.serie != null) ...[
                TarjetaKpi(
                  titulo: 'Asistencia',
                  valor: r.asistencia == null
                      ? '—'
                      : porcentaje(r.asistencia!, 0),
                  color: _colorPresente,
                  icono: Icons.fact_check_outlined,
                  nota: 'Presentes y tardanzas sobre las marcas',
                ),
                TarjetaKpi(
                  titulo: 'Puntualidad',
                  valor: r.puntualidad == null
                      ? '—'
                      : porcentaje(r.puntualidad!, 0),
                  color: _colorTardanza,
                  icono: Icons.schedule_outlined,
                  nota: 'Llegaron a tiempo',
                ),
              ],
              if (r.planillaPagada != null)
                TarjetaKpi(
                  titulo: 'Planilla',
                  valor: moneda(r.planillaPagada!),
                  color: PaletaDash.serie[2],
                  icono: Icons.payments_outlined,
                  nota: 'Neto del período',
                ),
              if (r.adelantosPendientes != null)
                TarjetaKpi(
                  titulo: 'Adelantos pendientes',
                  valor: moneda(r.adelantosPendientes!),
                  bajarEsBueno: true,
                  color: PaletaDash.alerta,
                  icono: Icons.request_quote_outlined,
                  nota: '${r.empleadosConAdelanto ?? 0} empleados',
                ),
            ],
          ],
        ),

        if (r == null || r.serie != null) ...[
          MarcoGrafico(
            titulo: 'Asistencia por día',
            cargando: b.cargando,
            error: b.error,
            vacio: serie.every(
              (d) => d.presentes + d.tardanzas + d.faltas + d.permisos == 0,
            ),
            mensajeVacio: 'Sin marcas en el período',
            alto: 240,
            contenido: () => GraficoBarras(
              alto: 240,
              apilado: true,
              etiquetas: serie.map((d) => diaCorto(d.fecha)).toList(),
              etiquetasLargas: serie.map((d) => diaLargo(d.fecha)).toList(),
              series: [
                SerieBarra(
                  id: 'p',
                  nombre: 'Presentes',
                  color: _colorPresente,
                  valores: serie.map((d) => d.presentes.toDouble()).toList(),
                ),
                SerieBarra(
                  id: 't',
                  nombre: 'Tardanzas',
                  color: _colorTardanza,
                  valores: serie.map((d) => d.tardanzas.toDouble()).toList(),
                ),
                SerieBarra(
                  id: 'f',
                  nombre: 'Faltas',
                  color: _colorFalta,
                  valores: serie.map((d) => d.faltas.toDouble()).toList(),
                ),
                SerieBarra(
                  id: 'e',
                  nombre: 'Permisos',
                  color: _colorPermiso,
                  valores: serie.map((d) => d.permisos.toDouble()).toList(),
                ),
              ],
              formato: (n) => numeroEs(n),
              formatoEje: (n) => numeroEs(n),
            ),
          ),

          MarcoGrafico(
            titulo: 'Asistencia de cada persona',
            subtitulo: 'Un cuadro por día · desliza a los lados',
            cargando: b.cargando,
            error: b.error,
            vacio: r == null || (r.matriz ?? const []).isEmpty,
            mensajeVacio: 'Sin empleados activos',
            alto: 220,
            contenido: () => _MatrizAsistencia(
              fechas: r!.matrizFechas ?? const [],
              filas: r.matriz!,
            ),
          ),

          MarcoGrafico(
            titulo: 'Faltas y tardanzas',
            subtitulo: 'Quiénes tienen más',
            cargando: b.cargando,
            error: b.error,
            vacio: r == null || (r.incidencias ?? const []).isEmpty,
            mensajeVacio: 'Nadie faltó ni llegó tarde',
            alto: 200,
            contenido: () => GraficoBarrasH(
              formato: (n) => numeroEs(n),
              items: [
                for (final x in r!.incidencias!)
                  ItemBarraH(
                    nombre: x.nombre,
                    valor: x.valor,
                    color: x.cantidad > 0 ? _colorFalta : _colorTardanza,
                    detalle:
                        '${x.cantidad} ${x.cantidad == 1 ? 'falta' : 'faltas'}',
                  ),
              ],
            ),
          ),
        ],

        MarcoGrafico(
          titulo: 'Empleados por área',
          cargando: b.cargando,
          error: b.error,
          vacio: r == null || r.porArea.isEmpty,
          mensajeVacio: 'Sin empleados activos',
          alto: 180,
          contenido: () => GraficoDona(
            formato: (n) => numeroEs(n),
            centro: (
              titulo: 'Empleados',
              valor: numeroEs(r!.empleadosActivos.toDouble()),
            ),
            porciones: [
              for (final x in r.porArea)
                PorcionDona(nombre: x.nombre, valor: x.valor),
            ],
          ),
        ),

        if (r == null || r.planillaPorSemana != null) ...[
          MarcoGrafico(
            titulo: 'Planilla por semana',
            cargando: b.cargando,
            error: b.error,
            vacio: r == null || r.planillaPorSemana!.every((x) => x.valor == 0),
            mensajeVacio: 'Sin planillas en el período',
            alto: 200,
            contenido: () => GraficoBarras(
              alto: 200,
              etiquetas: r!.planillaPorSemana!.map((x) => x.nombre).toList(),
              series: [
                SerieBarra(
                  id: 'neto',
                  nombre: 'Planilla',
                  color: PaletaDash.serie[2],
                  valores: r.planillaPorSemana!.map((x) => x.valor).toList(),
                ),
              ],
              formato: (n) => moneda(n),
            ),
          ),
          MarcoGrafico(
            titulo: 'Del sueldo al neto',
            subtitulo: 'Sumando las planillas del período',
            cargando: b.cargando,
            error: b.error,
            vacio:
                r == null ||
                (r.planillaCascada ?? const []).every((x) => x.valor == 0),
            mensajeVacio: 'Sin planillas en el período',
            alto: 200,
            contenido: () => _Cascada(pasos: r!.planillaCascada!),
          ),
        ],
      ],
    );
  }
}

/// Una fila por persona y un cuadro por día, del color de su marca: se ve de
/// un vistazo quién falta seguido. Los nombres quedan fijos a la izquierda y
/// los días se deslizan.
class _MatrizAsistencia extends StatelessWidget {
  const _MatrizAsistencia({required this.fechas, required this.filas});

  final List<DateTime> fechas;
  final List<DashFilaAsistencia> filas;

  static const _lado = 18.0;
  static const _separacion = 3.0;
  static const _anchoNombre = 110.0;

  Color _color(String? marca) => switch (marca) {
    'P' => _colorPresente,
    'T' => _colorTardanza,
    'F' => _colorFalta,
    'E' => _colorPermiso,
    _ => Colores.fondoSuave,
  };

  String _texto(String? marca) => switch (marca) {
    'P' => 'Presente',
    'T' => 'Tardanza',
    'F' => 'Falta',
    'E' => 'Permiso',
    _ => 'Sin marca',
  };

  @override
  Widget build(BuildContext context) {
    final estiloNombre = TextStyle(fontSize: 11.5, color: Colores.tinta);
    final altoFila = _lado + _separacion;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              width: _anchoNombre,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(height: altoFila),
                  for (final f in filas)
                    SizedBox(
                      height: altoFila,
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: Text(
                          f.empleado,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: estiloNombre,
                        ),
                      ),
                    ),
                ],
              ),
            ),
            Expanded(
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                reverse: true, // Arranca en los días más recientes.
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        for (final d in fechas)
                          SizedBox(
                            width: _lado + _separacion,
                            height: altoFila,
                            child: Center(
                              child: Text('${d.day}', style: estiloEje),
                            ),
                          ),
                      ],
                    ),
                    for (final f in filas)
                      Row(
                        children: [
                          for (var i = 0; i < fechas.length; i++)
                            Tooltip(
                              message:
                                  '${f.empleado} · ${diaLargo(fechas[i])}: '
                                  '${_texto(i < f.marcas.length ? f.marcas[i] : null)}',
                              child: Container(
                                width: _lado,
                                height: _lado,
                                margin: const EdgeInsets.only(
                                  right: _separacion,
                                  bottom: _separacion,
                                ),
                                decoration: BoxDecoration(
                                  color: _color(
                                    i < f.marcas.length ? f.marcas[i] : null,
                                  ),
                                  borderRadius: BorderRadius.circular(4),
                                ),
                              ),
                            ),
                        ],
                      ),
                  ],
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: Dimen.espacio3),
        Wrap(
          spacing: Dimen.espacio3,
          runSpacing: Dimen.espacio1,
          children: [
            for (final m in ['P', 'T', 'F', 'E', null])
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Container(
                    width: 10,
                    height: 10,
                    decoration: BoxDecoration(
                      color: _color(m),
                      borderRadius: BorderRadius.circular(3),
                    ),
                  ),
                  const SizedBox(width: 4),
                  Text(_texto(m), style: estiloEje),
                ],
              ),
          ],
        ),
      ],
    );
  }
}

/// Del sueldo al neto: lo que suma (sueldos, feriados y bonos), lo que resta
/// (inasistencias, faltantes, adelantos) y lo que queda.
class _Cascada extends StatelessWidget {
  const _Cascada({required this.pasos});

  final List<DashItem> pasos;

  @override
  Widget build(BuildContext context) {
    final tope = maximoDe(pasos.map((p) => p.valor.abs()), 1);

    return Column(
      children: [
        for (var i = 0; i < pasos.length; i++)
          Builder(
            builder: (context) {
              final p = pasos[i];
              final esNeto = i == pasos.length - 1;
              final resta = !esNeto && i >= 2;
              final color = esNeto
                  ? PaletaDash.serie[0]
                  : resta
                  ? PaletaDash.mal
                  : PaletaDash.bien;
              return Padding(
                padding: const EdgeInsets.symmetric(vertical: 5),
                child: Row(
                  children: [
                    SizedBox(
                      width: 118,
                      child: Text(
                        p.nombre,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: esNeto
                              ? FontWeight.w700
                              : FontWeight.w400,
                          color: Colores.tinta,
                        ),
                      ),
                    ),
                    Expanded(
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(4),
                        child: LinearProgressIndicator(
                          value: (p.valor.abs() / tope).clamp(0.0, 1.0),
                          minHeight: 10,
                          color: color,
                          backgroundColor: Colores.fondoSuave,
                        ),
                      ),
                    ),
                    const SizedBox(width: Dimen.espacio2),
                    SizedBox(
                      width: 84,
                      child: Text(
                        '${resta
                            ? '− '
                            : esNeto
                            ? '= '
                            : '+ '}${moneda(p.valor.abs())}',
                        textAlign: TextAlign.right,
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: esNeto
                              ? FontWeight.w800
                              : FontWeight.w600,
                          color: color,
                        ),
                      ),
                    ),
                  ],
                ),
              );
            },
          ),
      ],
    );
  }
}
