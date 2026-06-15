// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import '../core/theme/overtake_effects.dart';

class TechnicalGridBackground extends StatelessWidget {
  final Widget? child;
  final bool showBlueprint; // true: blueprint lines, false: radial dots
  final Color? patternColor;

  const TechnicalGridBackground({
    super.key,
    this.child,
    this.showBlueprint = false,
    this.patternColor,
  });

  @override
  Widget build(BuildContext context) {
    final Color color = patternColor ?? (showBlueprint ? const Color(0x0AFFFFFF) : const Color(0x12FFFFFF));

    return Stack(
      children: [
        Positioned.fill(
          child: CustomPaint(
            painter: showBlueprint
                ? BlueprintPatternPainter(lineColor: color)
                : TechnicalGridPainter(dotColor: color),
          ),
        ),
        if (child != null) Positioned.fill(child: child!),
      ],
    );
  }
}
