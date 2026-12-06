import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:titanic/compartido/widgets/app_barra_inferior.dart';
import 'package:titanic/core/almacenamiento/sesion_almacen.dart';
import 'package:titanic/core/navegacion/formato_navegacion.dart';
import 'package:titanic/core/navegacion/menu.dart';
import 'package:titanic/core/permisos/permisos.dart' show misPermisosProvider;
import 'package:titanic/core/tema/tema.dart';
import 'package:titanic/features/auth/estado/auth_controlador.dart';
import 'package:titanic/features/inicio/vistas/inicio_pagina.dart';

/// Sesion ya iniciada, para pintar las pantallas internas.
class _AlmacenConSesion extends SesionAlmacen {
  const _AlmacenConSesion();

  @override
  Future<String?> token() async => 'token-de-prueba';

  @override
  Future<Map<String, dynamic>?> usuario() async => {
    'id': 1,
    'nombre': 'Admin',
    'email': 'admin@distributor.com',
    'rolId': 1,
    'rol': 'Administrador',
    'activo': true,
  };

  @override
  Future<bool> recordar() async => true;
}

/// La navegación con el menú lateral (el ☰), en vez de la barra de abajo.
class _ConMenuLateral extends FormatoNavegacionControlador {
  @override
  FormatoNavegacion build() => FormatoNavegacion.lateral;
}

Future<void> _montar(
  WidgetTester tester, {
  Size pantalla = const Size(375, 812),
  bool lateral = false,
}) async {
  // Tamano de un telefono comun: los desbordamientos aparecen en pantallas
  // angostas, no en la ventana grande del escritorio.
  tester.view.physicalSize = pantalla;
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        sesionAlmacenProvider.overrideWithValue(const _AlmacenConSesion()),
        if (lateral)
          formatoNavegacionProvider.overrideWith(_ConMenuLateral.new),
        // El menú lateral esconde lo que el rol no puede ver: aquí se ven todas las vistas.
        misPermisosProvider.overrideWith(
          (ref) async => {
            for (final grupo in menuGrupos)
              for (final item in grupo.items) '${item.id}:ver',
          },
        ),
      ],
      child: MaterialApp(theme: Tema.claro(), home: const InicioPagina()),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('el inicio muestra los modulos sin desbordarse', (tester) async {
    await _montar(tester);

    expect(find.text('Módulos'), findsOneWidget);
    for (final grupo in menuGrupos) {
      expect(
        find.text(grupo.titulo),
        findsWidgets,
        reason: 'falta ${grupo.titulo}',
      );
    }
  });

  testWidgets('el inicio se ve bien tambien en una pantalla angosta', (
    tester,
  ) async {
    // 320 de ancho es lo mas angosto que se ve todavia en telefonos viejos.
    await _montar(tester, pantalla: const Size(320, 640));

    expect(find.text('Módulos'), findsOneWidget);
  });

  testWidgets('el menu lateral abre y lista los modulos, sin datos de usuario', (
    tester,
  ) async {
    await _montar(tester, lateral: true);

    await tester.tap(find.byTooltip('Open navigation menu'));
    await tester.pumpAndSettle();

    expect(find.text('Inicio'), findsWidgets);

    // Cerrar sesión y el correo del usuario viven en el menú del avatar de la barra superior, no en el menú lateral.
    expect(
      find.descendant(
        of: find.byType(Drawer),
        matching: find.text('Cerrar sesión'),
      ),
      findsNothing,
    );
    expect(find.text('admin@distributor.com'), findsNothing);
  });

  testWidgets('al elegir un modulo se despliegan sus vistas', (tester) async {
    await _montar(tester, lateral: true);

    await tester.tap(find.byTooltip('Open navigation menu'));
    await tester.pumpAndSettle();

    // Todos los modulos arrancan contraidos: no se ve ninguna vista del primero.
    expect(
      find.descendant(
        of: find.byType(Drawer),
        matching: find.text(menuGrupos.first.items.first.titulo),
      ),
      findsNothing,
    );

    // El titulo del modulo esta dos veces en pantalla (tarjeta del inicio y
    // menu), asi que se busca dentro del propio menu.
    final enMenu = find.descendant(
      of: find.byType(Drawer),
      matching: find.text('Finanzas'),
    );

    await tester.tap(enMenu);
    await tester.pumpAndSettle();

    // Se despliegan las vistas de Finanzas: su primera vista aparece en el menú.
    expect(
      find.descendant(of: find.byType(Drawer), matching: find.text('Mi Caja')),
      findsOneWidget,
    );
  });

  testWidgets(
    'la barra de abajo abre Aplicaciones: un ícono por módulo y, al tocarlo, sus vistas',
    (tester) async {
      await _montar(tester);

      // Las fijas de abajo y «Más».
      // Con la barra de abajo no hay menú lateral.
      expect(find.byTooltip('Open navigation menu'), findsNothing);

      // Inicio, todos los módulos (no vistas sueltas) y «Más».
      final barra = find.byType(AppBarraInferior);
      for (final f in ['Inicio', ...menuGrupos.map((g) => g.titulo), 'Más']) {
        expect(
          find.descendant(of: barra, matching: find.text(f)),
          findsOneWidget,
          reason: 'falta $f',
        );
      }
      expect(
        find.descendant(of: barra, matching: find.text('Pedidos')),
        findsNothing,
      );

      // No caben todos: la barra se desliza a los lados y «Más» se queda quieto.
      final ultimo = find.descendant(
        of: barra,
        matching: find.text(menuGrupos.last.titulo),
      );
      final mas = find.descendant(of: barra, matching: find.text('Más'));
      final masAntes = tester.getCenter(mas);
      expect(tester.getCenter(ultimo).dx, greaterThan(375));
      await tester.drag(
        find.descendant(
          of: barra,
          matching: find.byType(SingleChildScrollView),
        ),
        const Offset(-2000, 0),
      );
      await tester.pumpAndSettle();
      expect(tester.getCenter(ultimo).dx, lessThan(375 - 76));
      expect(tester.getCenter(mas), masAntes);

      // Tocar un módulo de la barra despliega sus vistas.
      final inventario = menuGrupos.firstWhere((g) => g.id == 'inv');
      final botonInventario = find.descendant(
        of: barra,
        matching: find.text('Inventario'),
      );
      await tester.ensureVisible(botonInventario);
      await tester.pumpAndSettle();
      await tester.tap(botonInventario);
      await tester.pumpAndSettle();
      expect(find.text('INVENTARIO'), findsOneWidget);
      for (final item in inventario.items) {
        expect(
          find.text(item.titulo),
          findsWidgets,
          reason: 'falta ${item.titulo}',
        );
      }
      await tester.tapAt(const Offset(10, 10));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Más'));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.text('Aplicaciones'), findsOneWidget);

      // Sin buscar: módulos, no vistas sueltas.
      final compras = menuGrupos.firstWhere((g) => g.id == 'compras');
      expect(find.text(compras.titulo), findsOneWidget);
      expect(find.text('Solicitudes de compra'), findsNothing);

      await tester.tap(find.text(compras.titulo));
      await tester.pumpAndSettle();
      expect(find.text(compras.titulo.toUpperCase()), findsOneWidget);
      for (final item in compras.items) {
        expect(
          find.text(item.titulo),
          findsWidgets,
          reason: 'falta ${item.titulo}',
        );
      }
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets('en Aplicaciones, buscar muestra las pantallas que coinciden', (
    tester,
  ) async {
    await _montar(tester);
    await tester.tap(find.text('Más'));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField), 'solicitudes de compra');
    await tester.pumpAndSettle();
    expect(find.text('Solicitudes de compra'), findsOneWidget);

    await tester.enterText(find.byType(TextField), 'zzzz');
    await tester.pumpAndSettle();
    expect(find.text('Ninguna pantalla se llama así'), findsOneWidget);
  });
}
