// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'overtake_colors.dart';
import 'overtake_typography.dart';

abstract final class OvertakeTheme {
  static ThemeData get darkTheme {
    return ThemeData(
      brightness: Brightness.dark,
      scaffoldBackgroundColor: OvertakeColors.background,
      colorScheme: const ColorScheme.dark(
        background: OvertakeColors.background,
        primary: OvertakeColors.primary,
        primaryContainer: OvertakeColors.primaryContainer,
        onPrimary: OvertakeColors.onPrimary,
        secondary: OvertakeColors.secondaryContainer,
        secondaryContainer: OvertakeColors.secondaryContainer,
        onSecondary: OvertakeColors.onSecondary,
        surface: OvertakeColors.surfaceContainer,
        onSurface: OvertakeColors.onSurface,
        surfaceVariant: OvertakeColors.surfaceVariant,
        onSurfaceVariant: OvertakeColors.onSurfaceVariant,
      ),
      textTheme: OvertakeTypography.buildTextTheme(),
      appBarTheme: AppBarTheme(
        backgroundColor: OvertakeColors.background.withOpacity(0.8),
        elevation: 0,
        centerTitle: true,
        titleTextStyle: OvertakeTypography.headlineSpeed(fontSize: 20, fontStyle: FontStyle.italic),
        iconTheme: const IconThemeData(color: OvertakeColors.onSurface),
      ),
      cardTheme: const CardTheme(
        color: OvertakeColors.surfaceContainer,
        elevation: 0,
        margin: EdgeInsets.zero,
      ),
      dividerTheme: const DividerThemeData(
        color: OvertakeColors.surfaceVariant,
        thickness: 1.0,
        space: 1.0,
      ),
    );
  }
}
