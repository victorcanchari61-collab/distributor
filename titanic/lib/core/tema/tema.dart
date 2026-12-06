import 'package:flutter/material.dart';

import 'colores.dart';
import 'dimensiones.dart';

/// Tema de la aplicacion.
///
/// Es el unico lugar donde se define como se ven los controles del sistema:
/// campos, botones, tarjetas y tipografia. Las pantallas no repiten estilos,
/// los toman de aqui.
class Tema {
  const Tema._();

  /// El tema claro (lo que había siempre).
  static ThemeData claro() {
    Colores.oscuro = false;
    return actual();
  }

  /// El tema con el modo que esté puesto en [Colores.oscuro]: claro u oscuro. Los colores neutros (fondo,
  /// superficie, texto, líneas) cambian solos; la marca, los módulos y los estados se quedan.
  static ThemeData actual() {
    final oscuro = Colores.oscuro;
    final base = oscuro
        ? ThemeData.dark(useMaterial3: true)
        : ThemeData.light(useMaterial3: true);

    final esquema = ColorScheme.fromSeed(
      brightness: oscuro ? Brightness.dark : Brightness.light,
      seedColor: Colores.marca,
      primary: Colores.marca,
      onPrimary: Colores.sobreMarca,
      surface: Colores.superficie,
      onSurface: Colores.tinta,
      error: Colores.peligro,
    );

    return base.copyWith(
      colorScheme: esquema,
      scaffoldBackgroundColor: Colores.fondo,
      textTheme: _texto(base.textTheme),
      appBarTheme: AppBarTheme(
        backgroundColor: Colores.superficie,
        surfaceTintColor: Colors.transparent,
        foregroundColor: Colores.tinta,
        elevation: 0,
        centerTitle: false,
      ),
      inputDecorationTheme: _campos(),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: Colores.marca,
          foregroundColor: Colores.sobreMarca,
          disabledBackgroundColor: Colores.marca.withValues(alpha: 0.5),
          disabledForegroundColor: Colores.sobreMarca.withValues(alpha: 0.8),
          minimumSize: const Size.fromHeight(Dimen.campoLg),
          textStyle: const TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(Dimen.radioCampo),
          ),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: Colores.tinta,
          side: BorderSide(color: Colores.linea),
          minimumSize: const Size.fromHeight(Dimen.campoMd),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(Dimen.radioCampo),
          ),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: Colores.marca,
          textStyle: const TextStyle(fontWeight: FontWeight.w600),
        ),
      ),
      cardTheme: CardThemeData(
        color: Colores.superficie,
        elevation: 0,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          side: BorderSide(color: Colores.linea),
          borderRadius: BorderRadius.circular(Dimen.radioPanel),
        ),
      ),
      dividerTheme: DividerThemeData(
        color: Colores.linea,
        thickness: 1,
        space: 1,
      ),
      snackBarTheme: SnackBarThemeData(
        behavior: SnackBarBehavior.floating,
        backgroundColor: Colores.tinta,
        contentTextStyle: const TextStyle(color: Colors.white),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(Dimen.radioCampo),
        ),
      ),
    );
  }

  static TextTheme _texto(TextTheme base) => base
      .apply(bodyColor: Colores.tinta, displayColor: Colores.tinta)
      .copyWith(
        headlineSmall: const TextStyle(
          fontSize: 22,
          fontWeight: FontWeight.w800,
          height: 1.2,
        ),
        titleMedium: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
        bodyMedium: TextStyle(fontSize: 14, color: Colores.tinta),
        bodySmall: TextStyle(fontSize: 13, color: Colores.tintaSuave),
        labelLarge: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600),
      );

  /// El foco solo oscurece el borde, sin anillo de color: mismo criterio que el
  /// panel web, donde el anillo llamaba mas la atencion que el propio dato.
  static InputDecorationTheme _campos() {
    OutlineInputBorder borde(Color color) => OutlineInputBorder(
      borderRadius: BorderRadius.circular(Dimen.radioCampo),
      borderSide: BorderSide(color: color),
    );

    return InputDecorationTheme(
      filled: true,
      fillColor: Colores.superficie,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: Dimen.espacio3,
        vertical: Dimen.espacio3,
      ),
      // `border` y `disabledBorder` tambien: sin ellos, un campo deshabilitado
      // cae al subrayado por defecto de Material y aparece como una raya suelta
      // en medio de un formulario de recuadros. Se ve en cuanto un campo espera
      // a que se elija algo antes — la unidad hasta que hay producto.
      border: borde(Colores.linea),
      enabledBorder: borde(Colores.linea),
      disabledBorder: borde(Colores.linea),
      focusedBorder: borde(Colores.tintaTenue),
      errorBorder: borde(Colores.peligro),
      focusedErrorBorder: borde(Colores.peligro),
      hintStyle: TextStyle(color: Colores.tintaTenue, fontSize: 14),
      // La etiqueta vive SIEMPRE en la muesca del borde, tanto con el campo
      // vacio como lleno: asi no salta al escribir y no gasta una linea arriba.
      floatingLabelBehavior: FloatingLabelBehavior.always,
      labelStyle: TextStyle(
        color: Colores.tintaSuave,
        fontSize: 13,
        fontWeight: FontWeight.w500,
      ),
      floatingLabelStyle: TextStyle(
        color: Colores.tintaSuave,
        fontSize: 13,
        fontWeight: FontWeight.w500,
      ),
      errorStyle: const TextStyle(color: Colores.peligro, fontSize: 12),
    );
  }
}
