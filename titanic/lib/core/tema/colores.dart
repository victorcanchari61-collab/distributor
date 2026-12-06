import 'package:flutter/material.dart';

/// Colores del sistema.
///
/// Son los mismos tokens del panel web (Frontend/src/styles/theme.css) para que
/// la app y el escritorio se vean como un solo producto. Si un color cambia
/// alla, se cambia aqui.
class Colores {
  const Colores._();

  // --- Identidad Titanic D ---
  static const navy = Color(0xFF14497F);
  static const navyProfundo = Color(0xFF0E3560);
  static const dorado = Color(0xFFF7CB84);
  static const bronce = Color(0xFFB5700B);

  // --- Marca (el azul del boton de login) ---
  static const marca = Color(0xFF2563EB);
  static const marcaHover = Color(0xFF1D4ED8);
  static const marcaSuave = Color(0x142563EB);
  static const sobreMarca = Colors.white;

  // --- Modo oscuro ---
  /// Lo pone el controlador del tema (core/tema/tema_controlador.dart) antes de pintar. Los colores de abajo que
  /// dependen de él son getters y no constantes: por eso no pueden ir dentro de un `const`.
  static bool oscuro = false;

  // --- Superficies y texto (cambian con el tema; los mismos valores que el web en modo oscuro) ---
  static Color get fondo =>
      oscuro ? const Color(0xFF0B1120) : const Color(0xFFF8FAFC);
  static Color get superficie =>
      oscuro ? const Color(0xFF111827) : Colors.white;
  static Color get tinta =>
      oscuro ? const Color(0xFFE5E7EB) : const Color(0xFF0F172A);
  static Color get tintaSuave =>
      oscuro ? const Color(0xFF9CA3AF) : const Color(0xFF64748B);
  static Color get tintaTenue =>
      oscuro ? const Color(0xFF6B7280) : const Color(0xFF94A3B8);
  static Color get linea =>
      oscuro ? const Color(0xFF1F2937) : const Color(0xFFE2E8F0);

  /// Un gris apenas más fuerte que el fondo: chips y casillas inactivas (slate-100 en el web).
  static Color get fondoSuave =>
      oscuro ? const Color(0xFF1F2937) : const Color(0xFFF1F5F9);
  static Color get lineaFuerte =>
      oscuro ? const Color(0xFF374151) : const Color(0xFFCBD5E1);

  // --- Estados (el color se queda; el fondo suave se oscurece) ---
  static const exito = Color(0xFF16A34A);
  static Color get exitoSuave =>
      oscuro ? const Color(0xFF0B2A1C) : const Color(0xFFECFDF5);
  static const advertencia = Color(0xFFD97706);
  static const peligro = Color(0xFFDC2626);
  static Color get peligroSuave =>
      oscuro ? const Color(0xFF3A1214) : const Color(0xFFFEF2F2);

  /// Acento de cada modulo, igual que `data-sys` en el web.
  static const modulos = <String, Color>{
    'dashboard': Color(0xFF4F46E5),
    'maestros': navy,
    'compras': Color(0xFF7C3AED),
    'inv': Color(0xFF0E9F6E),
    'fact': marca,
    'finanzas': Color(0xFF0D9488),
    'tms': Color(0xFF0891B2),
    'dms': Color(0xFFDB2777),
    'crm': Color(0xFFEA580C),
    'rrhh': Color(0xFFD97706),
    'config': Color(0xFF475569),
  };
}
