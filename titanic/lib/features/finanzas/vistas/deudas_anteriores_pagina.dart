import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../compartido/widgets/app_alerta.dart';
import '../../../compartido/widgets/app_aviso.dart';
import '../../../compartido/widgets/app_boton.dart';
import '../../../compartido/widgets/app_boton_fila.dart';
import '../../../compartido/widgets/app_campo.dart';
import '../../../compartido/widgets/app_etiqueta.dart';
import '../../../compartido/widgets/app_hoja.dart';
import '../../../compartido/widgets/app_lista_pagina.dart';
import '../../../compartido/widgets/app_pestanas.dart';
import '../../../compartido/widgets/app_selector.dart';
import '../../../compartido/widgets/app_tarjeta_dato.dart';
import '../../../compartido/widgets/app_tarjeta_registro.dart';
import '../../../core/navegacion/menu.dart';
import '../../../core/permisos/permisos.dart';
import '../../../core/permisos/sin_permiso.dart';
import '../../../core/red/excepciones.dart';
import '../../../core/tema/colores.dart';
import '../../../core/tema/dimensiones.dart';
import '../datos/deuda_anterior.dart';
import '../estado/deudas_anteriores_controlador.dart';
import '../estado/finanzas_controlador.dart';

const _sub = 'finanzas.deudasanteriores';

String _soles(double n) => 'S/ ${n.toStringAsFixed(2)}';

String _fecha(DateTime f) =>
    '${f.day.toString().padLeft(2, '0')}/${f.month.toString().padLeft(2, '0')}/${f.year}';

String _fechaHora(DateTime f) =>
    '${_fecha(f)} ${f.hour.toString().padLeft(2, '0')}:${f.minute.toString().padLeft(2, '0')}';

String _cantidad(double n) =>
    n == n.roundToDouble() ? n.toStringAsFixed(0) : n.toStringAsFixed(2);

EtiquetaTono _tono(EstadoDeudaAnterior e) => switch (e) {
  EstadoDeudaAnterior.sinAbono => EtiquetaTono.peligro,
  EstadoDeudaAnterior.conAbono => EtiquetaTono.aviso,
  EstadoDeudaAnterior.cancelada => EtiquetaTono.exito,
};

/// Lo que quedó por cobrar en el sistema anterior, de los clientes de las rutas de quien entra (el vendedor ve solo
/// las suyas). Se ve el detalle de cada venta y se cobra con los métodos de este sistema: eso mueve la caja.
class DeudasAnterioresPagina extends ConsumerWidget {
  const DeudasAnterioresPagina({super.key});

  static const ruta = '/finanzas/deudasanteriores';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final color = resolverRuta(ruta).grupo?.color ?? Colores.marca;
    final todas =
        ref.watch(deudasAnterioresProvider).valueOrNull ??
        const <DeudaAnterior>[];
    final resumen = ref.watch(resumenDeudasAnterioresProvider).valueOrNull;
    final estado = ref.watch(estadoDeudaAnteriorFiltroProvider);
    final puedeCobrar = puede(ref, _sub, Accion.cobrar);

    int contar(EstadoDeudaAnterior? e) => todas
        .where(
          (d) => e == null
              ? d.estado != EstadoDeudaAnterior.cancelada
              : d.estado == e,
        )
        .length;

    return AppListaPagina<DeudaAnterior>(
      titulo: 'Deudas anteriores',
      ruta: ruta,
      estado: ref.watch(deudasAnterioresProvider),
      visibles: ref.watch(deudasAnterioresFiltradasProvider),
      busqueda: ref.watch(busquedaDeudasAnterioresProvider),
      onBuscar: (t) =>
          ref.read(busquedaDeudasAnterioresProvider.notifier).state = t,
      pistaBusqueda: 'Buscar cliente, documento o ruta',
      onRecargar: () async {
        ref.invalidate(resumenDeudasAnterioresProvider);
        ref.invalidate(deudasAnterioresProvider);
        await ref.read(deudasAnterioresProvider.future);
      },
      iconoVacio: Icons.history,
      singular: 'deuda',
      plural: 'deudas',
      tituloVacio: 'Nada pendiente aquí',
      detalleVacio:
          'Las deudas del sistema anterior de tus rutas aparecen aquí.',
      indicadores: [
        AppTarjetaDato(
          etiqueta: 'Por cobrar',
          valor: _soles(resumen?.porCobrar ?? 0),
          icono: Icons.account_balance_wallet_outlined,
          color: color,
          nota: '${resumen?.deudas ?? 0} ventas al crédito',
        ),
        AppTarjetaDato(
          etiqueta: 'Cobrado aquí',
          valor: _soles(resumen?.cobrado ?? 0),
          icono: Icons.payments_outlined,
          tono: DatoTono.exito,
          nota: 'Desde que se importaron',
        ),
      ],
      pestanas: AppPestanas<EstadoDeudaAnterior?>(
        activa: estado,
        onCambio: (v) =>
            ref.read(estadoDeudaAnteriorFiltroProvider.notifier).state = v,
        pestanas: [
          Pestana<EstadoDeudaAnterior?>(
            null,
            'Pendientes',
            icono: Icons.pending_actions_outlined,
            contador: contar(null),
          ),
          for (final e in EstadoDeudaAnterior.values)
            Pestana<EstadoDeudaAnterior?>(e, e.texto, contador: contar(e)),
        ],
      ),
      fila: (context, d) => AppTarjetaRegistro(
        icono: Icons.receipt_long_outlined,
        color: color,
        titulo: d.documento,
        estado: AppEtiqueta(d.estado.texto, tono: _tono(d.estado)),
        onTap: () => _verDetalle(context, d),
        campos: [
          CampoDetalle('Cliente', d.nombre),
          CampoDetalle('Ruta', d.ruta == null ? 'Sin ruta' : 'Ruta ${d.ruta}'),
          CampoDetalle('Fecha', _fecha(d.fecha)),
          CampoDetalle('Total', _soles(d.total)),
          CampoDetalle('Pagado', _soles(d.pagado)),
          CampoDetalle(
            'Saldo',
            _soles(d.saldo),
            widget: Text(
              _soles(d.saldo),
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w700,
                color: d.saldo > 0 ? Colores.advertencia : Colores.exito,
              ),
            ),
          ),
          if (d.saldo > 0 && d.diasVencida > 0)
            CampoDetalle('Atraso', '${d.diasVencida} días'),
        ],
        acciones: [
          AppBotonFila(
            icono: Icons.visibility_outlined,
            etiqueta: 'Ver detalle de ${d.documento}',
            tono: TonoAccion.ver,
            onPressed: () => _verDetalle(context, d),
          ),
          if (d.saldo > 0)
            AppBotonFila(
              icono: Icons.payments,
              etiqueta: 'Registrar cobro de ${d.documento}',
              tono: TonoAccion.exito,
              onPressed: permitir(puedeCobrar, () => _cobrar(context, d)),
            ),
        ],
      ),
    );
  }

  Future<void> _verDetalle(BuildContext context, DeudaAnterior d) =>
      abrirHoja<void>(context, (context) => _HojaDetalle(deuda: d));

  Future<void> _cobrar(BuildContext context, DeudaAnterior d) =>
      abrirHoja<void>(context, (context) => _HojaCobro(deuda: d));
}

/// Total, pagado y saldo, en una fila.
class _Cifras extends StatelessWidget {
  const _Cifras({required this.deuda});

  final DeudaAnterior deuda;

  @override
  Widget build(BuildContext context) {
    Widget cifra(String t, double v, Color c) => Expanded(
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: Dimen.espacio3,
          vertical: Dimen.espacio2,
        ),
        decoration: BoxDecoration(
          border: Border.all(color: Colores.linea),
          borderRadius: BorderRadius.circular(10),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t,
              style: const TextStyle(fontSize: 11, color: Colores.tintaSuave),
            ),
            const SizedBox(height: 2),
            Text(
              _soles(v),
              style: TextStyle(
                fontSize: 14,
                fontWeight: FontWeight.w800,
                color: c,
              ),
            ),
          ],
        ),
      ),
    );

    return Row(
      children: [
        cifra('Total', deuda.total, Colores.tinta),
        const SizedBox(width: Dimen.espacio2),
        cifra('Pagado', deuda.pagado, Colores.exito),
        const SizedBox(width: Dimen.espacio2),
        cifra(
          'Saldo',
          deuda.saldo,
          deuda.saldo > 0 ? Colores.peligro : Colores.exito,
        ),
      ],
    );
  }
}

enum _Pestana { productos, pagos }

/// Solo lectura: los productos de la venta y todos sus pagos (los de allá y los de aquí), en pestañas.
class _HojaDetalle extends ConsumerStatefulWidget {
  const _HojaDetalle({required this.deuda});

  final DeudaAnterior deuda;

  @override
  ConsumerState<_HojaDetalle> createState() => _HojaDetalleState();
}

class _HojaDetalleState extends ConsumerState<_HojaDetalle> {
  _Pestana _pestana = _Pestana.productos;

  @override
  Widget build(BuildContext context) {
    final ficha = ref.watch(fichaDeudaAnteriorProvider(widget.deuda.id));
    final d = ficha.valueOrNull?.deuda ?? widget.deuda;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        EncabezadoHoja(d.documento, subtitulo: d.nombre),
        Flexible(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(Dimen.espacio4),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  'Venta al crédito del ${_fecha(d.fecha)}'
                  '${d.vencimiento != null ? ', vencía el ${_fecha(d.vencimiento!)}' : ''}'
                  '${d.ruta != null ? ' · Ruta ${d.ruta}' : ''}',
                  style: const TextStyle(
                    fontSize: 12,
                    color: Colores.tintaSuave,
                  ),
                ),
                const SizedBox(height: Dimen.espacio3),
                _Cifras(deuda: d),
                const SizedBox(height: Dimen.espacio3),
                ...ficha.when(
                  loading: () => [
                    const Padding(
                      padding: EdgeInsets.all(Dimen.espacio5),
                      child: Center(child: CircularProgressIndicator()),
                    ),
                  ],
                  error: (e, _) => [
                    AppAlerta(
                      e is ApiExcepcion
                          ? e.texto
                          : 'No pudimos abrir la deuda.',
                    ),
                  ],
                  data: (f) => [
                    AppPestanas<_Pestana>(
                      activa: _pestana,
                      onCambio: (v) => setState(() => _pestana = v),
                      pestanas: [
                        Pestana(
                          _Pestana.productos,
                          'Productos',
                          icono: Icons.inventory_2_outlined,
                          contador: f.detalle.length,
                        ),
                        Pestana(
                          _Pestana.pagos,
                          'Pagos',
                          icono: Icons.payments_outlined,
                          contador: f.pagos.length,
                        ),
                      ],
                    ),
                    const SizedBox(height: Dimen.espacio3),
                    if (_pestana == _Pestana.productos)
                      ..._productos(f)
                    else
                      ..._pagos(f),
                  ],
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  List<Widget> _productos(FichaDeudaAnterior f) {
    if (f.detalle.isEmpty) {
      return [const _Vacio('Sin detalle en el sistema anterior.')];
    }
    return [
      for (final l in f.detalle)
        _Renglon(
          titulo: l.producto,
          detalle:
              '${_cantidad(l.cantidad)} ${l.unidad ?? ''} × ${_soles(l.precio)}'
                  .trim(),
          monto: _soles(l.subtotal),
        ),
    ];
  }

  List<Widget> _pagos(FichaDeudaAnterior f) {
    if (f.pagos.isEmpty) return [const _Vacio('Todavía no tiene pagos.')];
    return [
      for (final p in f.pagos)
        _Renglon(
          titulo: p.metodo,
          detalle: [
            _fechaHora(p.fecha),
            if (p.usuario != null) p.usuario!,
            if (p.nota != null) p.nota!,
          ].join(' · '),
          monto: _soles(p.monto),
          tachado: p.anulado,
          etiqueta: p.delSistemaAnterior
              ? const AppEtiqueta('Sistema anterior')
              : p.anulado
              ? const AppEtiqueta('Anulado', tono: EtiquetaTono.peligro)
              : const AppEtiqueta('Registrado aquí', tono: EtiquetaTono.exito),
        ),
    ];
  }
}

class _Renglon extends StatelessWidget {
  const _Renglon({
    required this.titulo,
    required this.detalle,
    required this.monto,
    this.etiqueta,
    this.tachado = false,
  });

  final String titulo;
  final String detalle;
  final String monto;
  final Widget? etiqueta;
  final bool tachado;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: Dimen.espacio2),
      padding: const EdgeInsets.all(Dimen.espacio3),
      decoration: BoxDecoration(
        border: Border.all(color: Colores.linea),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Opacity(
        opacity: tachado ? 0.55 : 1,
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    titulo,
                    style: TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                      color: Colores.tinta,
                      decoration: tachado ? TextDecoration.lineThrough : null,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    detalle,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: Colores.tintaSuave,
                    ),
                  ),
                  if (etiqueta != null) ...[
                    const SizedBox(height: 4),
                    etiqueta!,
                  ],
                ],
              ),
            ),
            const SizedBox(width: Dimen.espacio2),
            Text(
              monto,
              style: TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w800,
                color: Colores.tinta,
                decoration: tachado ? TextDecoration.lineThrough : null,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Vacio extends StatelessWidget {
  const _Vacio(this.texto);

  final String texto;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: Dimen.espacio4),
    child: Text(
      texto,
      textAlign: TextAlign.center,
      style: const TextStyle(fontSize: 12.5, color: Colores.tintaSuave),
    ),
  );
}

/// Cobrar lo que falta con un método de este sistema: el efectivo entra a la caja de quien cobra; Yape o
/// transferencia, a la cuenta del método.
class _HojaCobro extends ConsumerStatefulWidget {
  const _HojaCobro({required this.deuda});

  final DeudaAnterior deuda;

  @override
  ConsumerState<_HojaCobro> createState() => _HojaCobroState();
}

class _HojaCobroState extends ConsumerState<_HojaCobro> {
  int? _metodoId;
  late final _montoCtrl = TextEditingController(
    text: widget.deuda.saldo.toStringAsFixed(2),
  );
  final _notaCtrl = TextEditingController();
  String? _error;
  bool _guardando = false;

  @override
  void dispose() {
    _montoCtrl.dispose();
    _notaCtrl.dispose();
    super.dispose();
  }

  Future<void> _registrar() async {
    final monto = double.tryParse(_montoCtrl.text.trim().replaceAll(',', '.'));
    if (_metodoId == null) {
      return setState(() => _error = 'Elige el método de pago.');
    }
    if (monto == null || monto <= 0) {
      return setState(() => _error = 'Ingresa un monto válido.');
    }
    if (monto > widget.deuda.saldo + 0.001) {
      return setState(
        () => _error = 'Solo falta ${_soles(widget.deuda.saldo)}.',
      );
    }

    final aviso = Aviso.de(context);
    final navegador = Navigator.of(context);
    setState(() {
      _guardando = true;
      _error = null;
    });
    try {
      await ref
          .read(deudasAnterioresApiProvider)
          .registrarCobro(
            widget.deuda.id,
            metodoPagoId: _metodoId!,
            monto: (monto * 100).roundToDouble() / 100,
            nota: _notaCtrl.text.trim().isEmpty ? null : _notaCtrl.text.trim(),
          );
      ref
        ..invalidate(deudasAnterioresProvider)
        ..invalidate(resumenDeudasAnterioresProvider)
        ..invalidate(fichaDeudaAnteriorProvider(widget.deuda.id));
      aviso.mostrar('Cobro de ${_soles(monto)} registrado');
      navegador.pop();
    } on ApiExcepcion catch (e) {
      if (mounted) setState(() => _error = e.texto);
    } finally {
      if (mounted) setState(() => _guardando = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final metodos =
        ref.watch(metodosPagoOpcionesProvider).valueOrNull ?? const [];
    final d = widget.deuda;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        EncabezadoHoja('Registrar cobro · ${d.documento}', subtitulo: d.nombre),
        Flexible(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(Dimen.espacio4),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _Cifras(deuda: d),
                const SizedBox(height: Dimen.espacio3),
                const Text(
                  'Con los métodos de este sistema. El efectivo entra a tu caja; los demás, a la cuenta del método.',
                  style: TextStyle(fontSize: 12, color: Colores.tintaSuave),
                ),
                const SizedBox(height: Dimen.espacio3),
                if (_error != null) ...[
                  AppAlerta(_error!),
                  const SizedBox(height: Dimen.espacio3),
                ],
                AppSelector<int>(
                  valor: _metodoId,
                  etiqueta: 'Método de pago',
                  icono: Icons.payments_outlined,
                  lineasOpcion: 2,
                  opciones: [for (final m in metodos) Opcion(m.id, m.etiqueta)],
                  onCambio: (v) => setState(() => _metodoId = v),
                ),
                const SizedBox(height: Dimen.espacio3),
                AppCampo(
                  controlador: _montoCtrl,
                  etiqueta: 'Monto',
                  icono: Icons.attach_money,
                  tipoTeclado: const TextInputType.numberWithOptions(
                    decimal: true,
                  ),
                ),
                const SizedBox(height: Dimen.espacio3),
                AppCampo(
                  controlador: _notaCtrl,
                  etiqueta: 'Nota',
                  icono: Icons.notes_outlined,
                  opcional: true,
                  maxLargo: 250,
                ),
                const SizedBox(height: Dimen.espacio4),
                AppBoton(
                  texto: 'Registrar cobro',
                  icono: Icons.check_circle_outline,
                  cargando: _guardando,
                  onPressed: _registrar,
                ),
                const SizedBox(height: Dimen.espacio2),
                AppBoton(
                  texto: 'Cancelar',
                  variante: BotonVariante.secundario,
                  onPressed: () => Navigator.of(context).pop(),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
