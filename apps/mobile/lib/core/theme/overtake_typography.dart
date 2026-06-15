// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'overtake_colors.dart';

abstract final class OvertakeTypography {
  // Headlines and Speed Numbers (Anybody)
  static TextStyle headlineSpeed({
    double fontSize = 32,
    FontWeight fontWeight = FontWeight.w900,
    FontStyle fontStyle = FontStyle.italic,
    Color color = OvertakeColors.onSurface,
  }) {
    return GoogleFonts.anybody(
      fontSize: fontSize,
      fontWeight: fontWeight,
      fontStyle: fontStyle,
      color: color,
    );
  }

  // Telemetry indicators & badges (Geist)
  static TextStyle labelTelemetry({
    double fontSize = 14,
    FontWeight fontWeight = FontWeight.w600,
    Color color = OvertakeColors.onSurfaceVariant,
  }) {
    // If Geist is not statically defined in the SDK, Space Mono provides the exact technical monospace dashboard feel
    try {
      return GoogleFonts.getFont(
        'Geist',
        fontSize: fontSize,
        fontWeight: fontWeight,
        color: color,
      );
    } catch (_) {
      return GoogleFonts.spaceMono(
        fontSize: fontSize,
        fontWeight: fontWeight,
        color: color,
      );
    }
  }

  // Body & General UI text (Inter)
  static TextStyle bodyDefault({
    double fontSize = 16,
    FontWeight fontWeight = FontWeight.normal,
    Color color = OvertakeColors.onSurface,
  }) {
    return GoogleFonts.inter(
      fontSize: fontSize,
      fontWeight: fontWeight,
      color: color,
    );
  }

  // ThemeData integration helper
  static TextTheme buildTextTheme() {
    return TextTheme(
      displayLarge: headlineSpeed(fontSize: 57),
      displayMedium: headlineSpeed(fontSize: 45),
      displaySmall: headlineSpeed(fontSize: 36),
      headlineLarge: headlineSpeed(fontSize: 32),
      headlineMedium: headlineSpeed(fontSize: 28),
      headlineSmall: headlineSpeed(fontSize: 24),
      titleLarge: GoogleFonts.anybody(
        fontSize: 22,
        fontWeight: FontWeight.w700,
        color: OvertakeColors.onSurface,
      ),
      titleMedium: GoogleFonts.anybody(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: OvertakeColors.onSurface,
      ),
      titleSmall: GoogleFonts.anybody(
        fontSize: 14,
        fontWeight: FontWeight.w500,
        color: OvertakeColors.onSurface,
      ),
      labelLarge: labelTelemetry(fontSize: 14),
      labelMedium: labelTelemetry(fontSize: 12),
      labelSmall: labelTelemetry(fontSize: 11),
      bodyLarge: bodyDefault(fontSize: 16),
      bodyMedium: bodyDefault(fontSize: 14),
      bodySmall: bodyDefault(fontSize: 12),
    );
  }
}
