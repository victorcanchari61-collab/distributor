import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../datos/dashboard_modulos_modelos.dart';
import 'dashboard_controlador.dart';
import 'periodo_tablero.dart';

// Los "Resumen" de Maestros, DMS, CRM, RR. HH. y Configuración. Igual que los
// otros tableros: autoDispose y cada uno con su propio período.

final periodoMaestrosProvider = StateProvider.autoDispose<PeriodoTablero>(
  (ref) => PeriodoTablero.predeterminado(),
);
final periodoVisitasProvider = StateProvider.autoDispose<PeriodoTablero>(
  (ref) => PeriodoTablero.predeterminado(),
);
final periodoCrmProvider = StateProvider.autoDispose<PeriodoTablero>(
  (ref) => PeriodoTablero.predeterminado(),
);
final periodoRrhhProvider = StateProvider.autoDispose<PeriodoTablero>(
  (ref) => PeriodoTablero.predeterminado(),
);
final periodoConfigProvider = StateProvider.autoDispose<PeriodoTablero>(
  (ref) => PeriodoTablero.predeterminado(),
);

class MaestrosDashboardControlador
    extends TableroControlador<DashboardMaestros> {
  @override
  Future<DashboardMaestros> build() {
    final p = ref.watch(periodoMaestrosProvider);
    return ref.watch(dashboardApiProvider).maestros(p.desde, p.hasta);
  }
}

final maestrosDashboardProvider =
    AsyncNotifierProvider.autoDispose<
      MaestrosDashboardControlador,
      DashboardMaestros
    >(MaestrosDashboardControlador.new);

class VisitasDashboardControlador extends TableroControlador<DashboardVisitas> {
  @override
  Future<DashboardVisitas> build() {
    final p = ref.watch(periodoVisitasProvider);
    return ref.watch(dashboardApiProvider).visitas(p.desde, p.hasta);
  }
}

final visitasDashboardProvider =
    AsyncNotifierProvider.autoDispose<
      VisitasDashboardControlador,
      DashboardVisitas
    >(VisitasDashboardControlador.new);

class CrmDashboardControlador extends TableroControlador<DashboardCrm> {
  @override
  Future<DashboardCrm> build() {
    final p = ref.watch(periodoCrmProvider);
    return ref.watch(dashboardApiProvider).crm(p.desde, p.hasta);
  }
}

final crmDashboardProvider =
    AsyncNotifierProvider.autoDispose<CrmDashboardControlador, DashboardCrm>(
      CrmDashboardControlador.new,
    );

class RrhhDashboardControlador extends TableroControlador<DashboardRrhh> {
  @override
  Future<DashboardRrhh> build() {
    final p = ref.watch(periodoRrhhProvider);
    return ref.watch(dashboardApiProvider).rrhh(p.desde, p.hasta);
  }
}

final rrhhDashboardProvider =
    AsyncNotifierProvider.autoDispose<RrhhDashboardControlador, DashboardRrhh>(
      RrhhDashboardControlador.new,
    );

class ConfigDashboardControlador extends TableroControlador<DashboardConfig> {
  @override
  Future<DashboardConfig> build() {
    final p = ref.watch(periodoConfigProvider);
    return ref.watch(dashboardApiProvider).config(p.desde, p.hasta);
  }
}

final configDashboardProvider =
    AsyncNotifierProvider.autoDispose<
      ConfigDashboardControlador,
      DashboardConfig
    >(ConfigDashboardControlador.new);
