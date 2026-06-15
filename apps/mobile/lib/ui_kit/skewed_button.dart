// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import '../core/theme/overtake_colors.dart';
import '../core/theme/overtake_typography.dart';

class SkewedButton extends StatefulWidget {
  final String text;
  final VoidCallback? onPressed;
  final bool isSecondary;
  final double skewAngle; // in degrees, default is -12

  const SkewedButton({
    super.key,
    required this.text,
    this.onPressed,
    this.isSecondary = false,
    this.skewAngle = -12,
  });

  @override
  State<SkewedButton> createState() => _SkewedButtonState();
}

class _SkewedButtonState extends State<SkewedButton> with SingleTickerProviderStateMixin {
  late AnimationController _controller;
  late Animation<double> _scaleAnimation;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 100),
    );
    _scaleAnimation = Tween<double>(begin: 1.0, end: 0.95).animate(
      CurvedAnimation(parent: _controller, curve: Curves.easeOut),
    );
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _handleTapDown(TapDownDetails details) {
    if (widget.onPressed != null) {
      _controller.forward();
    }
  }

  void _handleTapUp(TapUpDetails details) {
    if (widget.onPressed != null) {
      _controller.reverse();
      widget.onPressed!();
    }
  }

  void _handleTapCancel() {
    if (widget.onPressed != null) {
      _controller.reverse();
    }
  }

  @override
  Widget build(BuildContext context) {
    final double rad = widget.skewAngle * 3.1415926535897932 / 180.0;
    final bool isEnabled = widget.onPressed != null;

    final Color bgColor = widget.isSecondary
        ? Colors.transparent
        : (isEnabled ? OvertakeColors.primaryContainer : OvertakeColors.surfaceVariant);

    final Color textColor = widget.isSecondary
        ? (isEnabled ? OvertakeColors.primary : OvertakeColors.onSurfaceVariant)
        : (isEnabled ? OvertakeColors.onPrimary : OvertakeColors.onSurface.withOpacity(0.5));

    final Border? border = widget.isSecondary
        ? Border.all(
            color: isEnabled ? OvertakeColors.primaryContainer : OvertakeColors.surfaceVariant,
            width: 1.5,
          )
        : null;

    final List<BoxShadow>? glow = (isEnabled && !widget.isSecondary)
        ? [
            BoxShadow(
              color: OvertakeColors.primaryContainer.withOpacity(0.3),
              blurRadius: 15.0,
              spreadRadius: 1.0,
            ),
          ]
        : null;

    return GestureDetector(
      onTapDown: _handleTapDown,
      onTapUp: _handleTapUp,
      onTapCancel: _handleTapCancel,
      child: AnimatedBuilder(
        animation: _scaleAnimation,
        builder: (BuildContext context, Widget? child) {
          return Transform.scale(
            scale: _scaleAnimation.value,
            child: child,
          );
        },
        child: Container(
          decoration: BoxDecoration(
            boxShadow: glow,
          ),
          child: Transform(
            transform: Matrix4.skewX(rad),
            alignment: Alignment.center,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 12),
              decoration: BoxDecoration(
                color: bgColor,
                border: border,
              ),
              child: Transform(
                transform: Matrix4.skewX(-rad),
                alignment: Alignment.center,
                child: Text(
                  widget.text.toUpperCase(),
                  style: OvertakeTypography.headlineSpeed(
                    fontSize: 16,
                    fontWeight: FontWeight.w800,
                    fontStyle: FontStyle.italic,
                    color: textColor,
                  ),
                  textAlign: TextAlign.center,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
