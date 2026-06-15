// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:math' as math;
import 'package:flutter/material.dart';
import '../core/theme/overtake_colors.dart';
import '../core/theme/overtake_typography.dart';

class TelemetryGauge extends StatelessWidget {
  final double value;
  final double max;
  final String label;
  final String unit;
  final double size;

  const TelemetryGauge({
    super.key,
    required this.value,
    this.max = 300.0,
    required this.label,
    required this.unit,
    this.size = 180.0,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: size,
      height: size,
      child: Stack(
        alignment: Alignment.center,
        children: [
          CustomPaint(
            size: Size(size, size),
            painter: _GaugeArcPainter(
              percentage: (value / max).clamp(0.0, 1.0),
              activeColor: OvertakeColors.primaryContainer,
              inactiveColor: OvertakeColors.surfaceVariant,
            ),
          ),
          Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                value.toStringAsFixed(0),
                style: OvertakeTypography.headlineSpeed(
                  fontSize: size * 0.24,
                  fontWeight: FontWeight.w900,
                  fontStyle: FontStyle.italic,
                  color: OvertakeColors.onSurface,
                ),
              ),
              Text(
                unit.toUpperCase(),
                style: OvertakeTypography.labelTelemetry(
                  fontSize: size * 0.07,
                  fontWeight: FontWeight.bold,
                  color: OvertakeColors.primary,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                label.toUpperCase(),
                style: OvertakeTypography.labelTelemetry(
                  fontSize: size * 0.06,
                  color: OvertakeColors.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _GaugeArcPainter extends CustomPainter {
  final double percentage;
  final Color activeColor;
  final Color inactiveColor;

  _GaugeArcPainter({
    required this.percentage,
    required this.activeColor,
    required this.inactiveColor,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final double strokeWidth = size.width * 0.08;
    final double center = size.width / 2;
    final double radius = center - strokeWidth / 2;

    final Paint bgPaint = Paint()
      ..color = inactiveColor
      ..strokeWidth = strokeWidth
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.square;

    final Paint activePaint = Paint()
      ..color = activeColor
      ..strokeWidth = strokeWidth
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.square;

    // Start angle: 135 degrees (in radians: 3 * pi / 4)
    // Sweep angle: 270 degrees (in radians: 3 * pi / 2)
    const double startAngle = 135 * math.pi / 180;
    const double totalSweepAngle = 270 * math.pi / 180;

    canvas.drawArc(
      Rect.fromCircle(center: Offset(center, center), radius: radius),
      startAngle,
      totalSweepAngle,
      false,
      bgPaint,
    );

    canvas.drawArc(
      Rect.fromCircle(center: Offset(center, center), radius: radius),
      startAngle,
      totalSweepAngle * percentage,
      false,
      activePaint,
    );
  }

  @override
  bool shouldRepaint(covariant _GaugeArcPainter oldDelegate) {
    return oldDelegate.percentage != percentage ||
        oldDelegate.activeColor != activeColor ||
        oldDelegate.inactiveColor != inactiveColor;
  }
}
