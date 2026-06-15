// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import '../core/theme/overtake_colors.dart';
import '../core/theme/overtake_effects.dart';
import '../core/theme/overtake_typography.dart';

class GlowBadge extends StatelessWidget {
  final String text;
  final IconData? icon;
  final bool isLime; // True for Lime, False for Red
  final double skewAngle; // in degrees, default is -12

  const GlowBadge({
    super.key,
    required this.text,
    this.icon,
    this.isLime = true,
    this.skewAngle = -12,
  });

  @override
  Widget build(BuildContext context) {
    final double rad = skewAngle * 3.1415926535897932 / 180.0;
    final Color badgeColor = isLime ? OvertakeColors.secondaryContainer : OvertakeColors.primaryContainer;
    final Color textColor = isLime ? OvertakeColors.onSecondary : OvertakeColors.onPrimary;

    final List<BoxShadow> glowShadows = isLime 
        ? OvertakeEffects.glowLime(blurRadius: 10) 
        : OvertakeEffects.glowRed(blurRadius: 10);

    return Container(
      decoration: BoxDecoration(
        boxShadow: glowShadows,
      ),
      child: Transform(
        transform: Matrix4.skewX(rad),
        alignment: Alignment.center,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          decoration: BoxDecoration(
            color: badgeColor,
            borderRadius: BorderRadius.circular(2.0), // Keep it slightly technical / square
          ),
          child: Transform(
            transform: Matrix4.skewX(-rad),
            alignment: Alignment.center,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (icon != null) ...[
                  Icon(
                    icon,
                    size: 12,
                    color: textColor,
                  ),
                  const SizedBox(width: 4),
                ],
                Text(
                  text.toUpperCase(),
                  style: OvertakeTypography.labelTelemetry(
                    fontSize: 10,
                    fontWeight: FontWeight.bold,
                    color: textColor,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class VerifiedBadge extends StatelessWidget {
  const VerifiedBadge({super.key});

  @override
  Widget build(BuildContext context) {
    return const GlowBadge(
      text: 'VERIFIED',
      icon: Icons.verified,
      isLime: true,
    );
  }
}
