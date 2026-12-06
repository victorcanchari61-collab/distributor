import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:titanic/core/tema/colores.dart';
import 'package:titanic/core/tema/tema.dart';

void main() {
  tearDown(() => Colores.oscuro = false);

  test('en oscuro cambian los neutros; la marca y los estados se quedan', () {
    Colores.oscuro = false;
    final fondoClaro = Colores.fondo;
    final tintaClara = Colores.tinta;

    Colores.oscuro = true;
    expect(Colores.fondo, isNot(fondoClaro));
    expect(Colores.tinta, isNot(tintaClara));
    // El texto pasa a claro sobre la superficie oscura.
    expect(
      Colores.tinta.computeLuminance(),
      greaterThan(Colores.superficie.computeLuminance()),
    );
    expect(Colores.marca, const Color(0xFF2563EB));
    expect(Colores.peligro, const Color(0xFFDC2626));
  });

  test('el tema de Material sigue al modo', () {
    Colores.oscuro = true;
    expect(Tema.actual().brightness, Brightness.dark);
    expect(Tema.actual().scaffoldBackgroundColor, Colores.fondo);

    expect(Tema.claro().brightness, Brightness.light);
    expect(Colores.oscuro, isFalse);
  });
}
