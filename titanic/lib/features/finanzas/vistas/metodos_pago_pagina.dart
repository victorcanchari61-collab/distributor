import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../compartido/widgets/app_boton.dart';
import '../../../compartido/widgets/app_boton_fila.dart';
import '../../../compartido/widgets/app_confirmacion.dart';
import '../../../compartido/widgets/app_detalle_hoja.dart';
import '../../../compartido/widgets/app_etiqueta.dart';
import '../../../compartido/estado/filtro_estado.dart';
import '../../../compartido/widgets/app_filtros.dart';
import '../../../compartido/widgets/app_lista_pagina.dart';
import '../../../compartido/widgets/app_sin_permiso.dart';
import '../../../compartido/widgets/app_tarjeta_dato.dart';
import '../../../compartido/widgets/app_tarjeta_registro.dart';
import '../../../core/permisos/sin_permiso.dart';
import '../../../core/permisos/permisos.dart';
import '../../../core/navegacion/menu.dart';
import '../../../core/red/excepciones.dart';
import '../../../core/tema/colores.dart';
import '../datos/metodo_pago.dart';
import '../estado/finanzas_controlador.dart';
import 'metodo_pago_formulario.dart';
import '../../../compartido/widgets/app_aviso.dart';

/// Listado de metodos de pago: efectivo, billetera digital, transferencia...
/// el mismo catalogo lo usan Compras, Cuentas por cobrar y por pagar, Mis
/// cobros y Mi Caja.
class MetodosPagoPagina extends ConsumerWidget {
  const MetodosPagoPagina({super.key, this.pestanas});

  /// Vive dentro de Bancos, como pestaña: la ruta es la de Bancos.
  static const ruta = '/finanzas/bancos';

  /// Las pestañas de Bancos (`AppPestanas`), para ir a los bancos o a las
  /// cuentas.
  final Widget? pestanas;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final color = resolverRuta(ruta).grupo?.color ?? Colores.marca;
    final todos =
        ref.watch(metodosPagoProvider).valueOrNull ?? const <MetodoPago>[];
    final activos = todos.where((m) => m.activo).toList();
    int deTipo(String tipo) => activos.where((m) => m.tipo == tipo).length;
    double deActivos(int n) => activos.isNotEmpty ? n / activos.length : 0;
    // Yape o transferencia sin cuenta: el servidor rechaza cobrar con ellos.
    final sinCuenta = activos
        .where(
          (m) =>
              m.tipo != TipoMetodoPago.efectivo && m.cuentaFinancieraId == null,
        )
        .length;

    return AppListaPagina<MetodoPago>(
      titulo: 'Bancos',
      ruta: ruta,
      pestanas: pestanas,
      estado: ref.watch(metodosPagoProvider),
      visibles: ref.watch(metodosPagoFiltradosProvider),
      busqueda: ref.watch(busquedaMetodosPagoProvider),
      onBuscar: (t) => ref.read(busquedaMetodosPagoProvider.notifier).state = t,
      pistaBusqueda: 'Buscar método de pago',
      onRecargar: () => ref.read(metodosPagoProvider.notifier).recargar(),
      onNuevo: permitir(
        puede(ref, 'finanzas.metodospago', Accion.crear),
        () => _abrirFormulario(context, null),
      ),
      textoNuevo: 'Nuevo método',
      iconoVacio: Icons.payments_outlined,
      singular: 'método de pago',
      plural: 'métodos de pago',
      indicadores: [
        AppTarjetaDato(
          etiqueta: 'Métodos activos',
          valor: '${activos.length}',
          icono: Icons.payments_outlined,
          color: color,
          nota: 'De ${todos.length} registrados',
          progreso: todos.isNotEmpty ? activos.length / todos.length : 0,
          accion: AccionDato(
            etiqueta: activos.isNotEmpty ? 'Ver los ${activos.length}' : 'Ver',
            onTap: () => ref.read(estadoFiltroProvider.notifier).state =
                FiltroEstado.activos,
          ),
        ),
        AppTarjetaDato(
          etiqueta: 'Billeteras digitales',
          valor: '${deTipo(TipoMetodoPago.billeteraDigital)}',
          icono: Icons.smartphone_outlined,
          tono: DatoTono.exito,
          nota: 'Yape, Plin...',
          progreso: deActivos(deTipo(TipoMetodoPago.billeteraDigital)),
        ),
        AppTarjetaDato(
          etiqueta: 'Transferencias',
          valor: '${deTipo(TipoMetodoPago.transferencia)}',
          icono: Icons.swap_horiz,
          tono: DatoTono.exito,
          nota: 'A una cuenta bancaria',
          progreso: deActivos(deTipo(TipoMetodoPago.transferencia)),
        ),
        AppTarjetaDato(
          etiqueta: 'Sin cuenta',
          valor: '$sinCuenta',
          icono: Icons.warning_amber_outlined,
          tono: sinCuenta > 0 ? DatoTono.peligro : DatoTono.neutral,
          nota: 'No sirven para cobrar hasta asignarles una cuenta',
          progreso: deActivos(sinCuenta),
        ),
      ],
      filtro: BotonFiltros(
        activos: ref.watch(filtrosMetodosPagoActivosProvider),
        color: color,
        onAbrir: () => _abrirFiltros(context, ref),
      ),
      fila: (context, metodo) => _TarjetaMetodoPago(
        metodo: metodo,
        color: color,
        // Efectivo es fijo: no se edita ni se desactiva.
        onEditar: metodo.tipo != TipoMetodoPago.efectivo
            ? permitir(
                puede(ref, 'finanzas.metodospago', Accion.editar),
                () => _abrirFormulario(context, metodo),
              )
            : null,
        onEstado: metodo.tipo != TipoMetodoPago.efectivo
            ? permitir(
                puede(ref, 'finanzas.metodospago', Accion.editar),
                () => _cambiarEstado(context, ref, metodo),
              )
            : null,
      ),
    );
  }

  Future<void> _abrirFiltros(BuildContext context, WidgetRef ref) {
    return mostrarFiltros(
      context,
      activos: ref.read(filtrosMetodosPagoActivosProvider),
      onLimpiar: () {
        ref.read(estadoFiltroProvider.notifier).state = FiltroEstado.activos;
        ref.read(tipoMetodoPagoFiltroProvider.notifier).state = null;
        ref.read(cuentaMetodoPagoFiltroProvider.notifier).state = null;
      },
      grupos: [
        Consumer(
          builder: (context, ref, _) => GrupoFiltro<FiltroEstado>(
            titulo: 'Estado',
            valor: ref.watch(estadoFiltroProvider),
            opciones: const [
              OpcionFiltro(FiltroEstado.activos, 'Activos'),
              OpcionFiltro(FiltroEstado.inactivos, 'Desactivados'),
              OpcionFiltro(FiltroEstado.todos, 'Todos'),
            ],
            onCambio: (v) => ref.read(estadoFiltroProvider.notifier).state = v,
          ),
        ),
        Consumer(
          builder: (context, ref, _) => GrupoFiltro<String?>(
            titulo: 'Tipo',
            valor: ref.watch(tipoMetodoPagoFiltroProvider),
            opciones: [
              const OpcionFiltro<String?>(null, 'Todos'),
              for (final t in TipoMetodoPago.todos)
                OpcionFiltro<String?>(t, TipoMetodoPago.etiqueta(t)),
            ],
            onCambio: (v) =>
                ref.read(tipoMetodoPagoFiltroProvider.notifier).state = v,
          ),
        ),
        Consumer(
          builder: (context, ref, _) {
            final cuentas = ref.watch(cuentasMetodoPagoProvider);
            if (cuentas.isEmpty) return const SizedBox.shrink();

            return GrupoFiltro<String?>(
              titulo: 'Cuenta',
              valor: ref.watch(cuentaMetodoPagoFiltroProvider),
              opciones: [
                const OpcionFiltro(null, 'Todos'),
                for (final c in cuentas) OpcionFiltro(c, c),
              ],
              onCambio: (v) =>
                  ref.read(cuentaMetodoPagoFiltroProvider.notifier).state = v,
            );
          },
        ),
      ],
    );
  }

  Future<void> _abrirFormulario(BuildContext context, MetodoPago? metodo) {
    return Navigator.of(context).push(
      MaterialPageRoute(builder: (_) => MetodoPagoFormulario(metodo: metodo)),
    );
  }

  Future<void> _cambiarEstado(
    BuildContext context,
    WidgetRef ref,
    MetodoPago metodo,
  ) async {
    final ok = await confirmarAccion(
      context,
      titulo: '${metodo.activo ? 'Desactivar' : 'Activar'} ${metodo.nombre}',
      mensaje: metodo.activo
          ? 'Deja de ofrecerse en compras, cobros y pagos nuevos. Lo ya registrado se conserva.'
          : 'Vuelve a estar disponible para elegirse.',
      textoConfirmar: metodo.activo ? 'Desactivar' : 'Activar',
      tono: metodo.activo ? ConfirmTono.aviso : ConfirmTono.pregunta,
    );
    if (!ok || !context.mounted) return;

    final mensajero = Aviso.de(context);

    try {
      await ref.read(metodosPagoProvider.notifier).cambiarEstado(metodo);
      mensajero.mostrar(
        metodo.activo
            ? '${metodo.nombre} desactivado'
            : '${metodo.nombre} activado',
      );
    } on ApiExcepcion catch (e) {
      mensajero.error(e.texto);
    }
  }
}

class _TarjetaMetodoPago extends StatelessWidget {
  const _TarjetaMetodoPago({
    required this.metodo,
    required this.color,
    this.onEditar,
    this.onEstado,
  });

  final MetodoPago metodo;
  final Color color;
  final VoidCallback? onEditar;
  final VoidCallback? onEstado;

  List<CampoDetalle> get _campos => [
    CampoDetalle(
      'Cuenta',
      metodo.cuentaFinanciera ??
          (metodo.tipo == TipoMetodoPago.efectivo
              ? 'Caja de quien cobra'
              : null),
    ),
    CampoDetalle('Celular', metodo.numero),
    CampoDetalle(
      'Estado',
      metodo.activo ? 'Activo' : 'Inactivo',
      widget: AppEtiqueta(
        metodo.activo ? 'Activo' : 'Inactivo',
        tono: metodo.activo ? EtiquetaTono.exito : EtiquetaTono.aviso,
      ),
    ),
  ];

  @override
  Widget build(BuildContext context) {
    return AppTarjetaRegistro(
      icono: Icons.payments_outlined,
      color: color,
      titulo: metodo.nombre,
      insignia: AppEtiqueta(TipoMetodoPago.etiqueta(metodo.tipo)),
      campos: _campos,
      onTap: () => _abrirDetalle(context),
      acciones: [
        AppBotonFila(
          icono: Icons.edit,
          etiqueta: 'Editar ${metodo.nombre}',
          tono: TonoAccion.editar,
          onPressed: onEditar,
          motivo: 'Efectivo es fijo',
        ),
        AppBotonFila(
          icono: metodo.activo ? Icons.block : Icons.check_circle,
          etiqueta:
              '${metodo.activo ? 'Desactivar' : 'Activar'} ${metodo.nombre}',
          tono: metodo.activo ? TonoAccion.aviso : TonoAccion.exito,
          onPressed: onEstado,
          motivo: 'Efectivo es fijo',
        ),
      ],
    );
  }

  Future<void> _abrirDetalle(BuildContext context) {
    return mostrarDetalle(
      context,
      icono: Icons.payments_outlined,
      color: color,
      titulo: metodo.nombre,
      subtitulo: TipoMetodoPago.etiqueta(metodo.tipo),
      estado: !metodo.activo
          ? const AppEtiqueta('Inactivo', tono: EtiquetaTono.aviso)
          : null,
      campos: _campos,
      acciones: [
        if (onEstado != null)
          AppBoton(
            texto: metodo.activo ? 'Desactivar' : 'Activar',
            variante: BotonVariante.secundario,
            expandido: true,
            onPressed: cerrandoHoja(context, onEstado),
          ),
        if (onEditar != null)
          AppBoton(
            texto: 'Editar',
            expandido: true,
            onPressed: cerrandoHoja(context, onEditar),
          ),
      ],
    );
  }
}
