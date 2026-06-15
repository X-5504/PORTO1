// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/painting.dart';

abstract final class OvertakeColors {
  // Primary Accents (Aggressive/Speed)
  static const Color primaryContainer = Color(0xFFFF535B); // Aggressive red for CTA / glows
  static const Color primary = Color(0xFFFFB3B1); // Pale/pastel pinkish-red
  static const Color onPrimary = Color(0xFF680011); // Dark contrast for text on primary

  // Secondary Accents (Tech/Telemetry)
  static const Color secondaryContainer = Color(0xFFD2F000); // Neon Lime/Yellow
  static const Color secondaryFixed = Color(0xFFD2F000); // Same as secondaryContainer
  static const Color onSecondary = Color(0xFF2C3400); // Dark contrast for text on lime

  // Surface & Background (Dark Theme)
  static const Color background = Color(0xFF131313); // Main app background
  static const Color surfaceContainerLow = Color(0xFF1C1B1B); // Base layers / section dividers
  static const Color surfaceContainer = Color(0xFF201F1F); // General surfaces (cards, panels)
  static const Color surfaceVariant = Color(0xFF353534); // Secondary UI (inactive borders, tracks)
  static const Color onSurface = Color(0xFFE5E2E1); // Primary text (Off-white)
  static const Color onSurfaceVariant = Color(0xFFE4BEBC); // Secondary text
}
