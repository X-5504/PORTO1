// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:math' as math;
import 'package:flutter/material.dart';
import 'overtake_colors.dart';

abstract final class OvertakeEffects {
  // Cyber Glows
  static List<BoxShadow> glowRed({double blurRadius = 15.0}) {
    return [
      BoxShadow(
        color: OvertakeColors.primaryContainer.withOpacity(0.3),
        blurRadius: blurRadius,
        spreadRadius: 1.0,
      ),
    ];
  }

  static List<BoxShadow> glowLime({double blurRadius = 15.0}) {
    return [
      BoxShadow(
        color: OvertakeColors.secondaryContainer.withOpacity(0.2),
        blurRadius: blurRadius,
        spreadRadius: 1.0,
      ),
    ];
  }

  // Skew Transform matrices
  static Matrix4 skewMatrix(double degrees) {
    final double radians = degrees * math.pi / 180.0;
    return Matrix4.skewX(radians);
  }
}

// Technical grid custom painter (radial dot pattern 24x24)
class TechnicalGridPainter extends CustomPainter {
  final Color dotColor;
  final double dotRadius;
  final double spacing;

  const TechnicalGridPainter({
    this.dotColor = const Color(0x1AFFFFFF),
    this.dotRadius = 1.0,
    this.spacing = 24.0,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final Paint paint = Paint()
      ..color = dotColor
      ..style = PaintingStyle.fill;

    for (double x = 0; x < size.width; x += spacing) {
      for (double y = 0; y < size.height; y += spacing) {
        canvas.drawCircle(Offset(x, y), dotRadius, paint);
      }
    }
  }

  @override
  bool shouldRepaint(covariant TechnicalGridPainter oldDelegate) {
    return oldDelegate.dotColor != dotColor ||
        oldDelegate.dotRadius != dotRadius ||
        oldDelegate.spacing != spacing;
  }
}

// Blueprint cross line pattern painter (20x20)
class BlueprintPatternPainter extends CustomPainter {
  final Color lineColor;
  final double spacing;

  const BlueprintPatternPainter({
    this.lineColor = const Color(0x0DFFFFFF),
    this.spacing = 20.0,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final Paint paint = Paint()
      ..color = lineColor
      ..strokeWidth = 0.5
      ..style = PaintingStyle.stroke;

    for (double x = 0; x < size.width; x += spacing) {
      canvas.drawLine(Offset(x, 0), Offset(x, size.height), paint);
    }
    for (double y = 0; y < size.height; y += spacing) {
      canvas.drawLine(Offset(0, y), Offset(size.width, y), paint);
    }
  }

  @override
  bool shouldRepaint(covariant BlueprintPatternPainter oldDelegate) {
    return oldDelegate.lineColor != lineColor || oldDelegate.spacing != spacing;
  }
}
