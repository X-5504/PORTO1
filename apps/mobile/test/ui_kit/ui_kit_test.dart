// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:mobile/ui_kit/skewed_button.dart';
import 'package:mobile/ui_kit/glass_card.dart';
import 'package:mobile/ui_kit/glow_badge.dart';
import 'package:mobile/ui_kit/technical_grid_background.dart';
import 'package:mobile/ui_kit/telemetry_gauge.dart';

void main() {
  setUpAll(() {
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  testWidgets('SkewedButton renders with text and responds to gestures', (WidgetTester tester) async {
    bool pressed = false;

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SkewedButton(
            text: 'Test Button',
            onPressed: () {
              pressed = true;
            },
          ),
        ),
      ),
    );

    // Verify text is uppercase
    expect(find.text('TEST BUTTON'), findsOneWidget);

    // Verify gesture trigger
    await tester.tap(find.text('TEST BUTTON'));
    await tester.pumpAndSettle();
    expect(pressed, isTrue);
  });

  testWidgets('GlassCard renders child widget', (WidgetTester tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: GlassCard(
            child: Text('Inside Glass'),
          ),
        ),
      ),
    );

    expect(find.text('Inside Glass'), findsOneWidget);
  });

  testWidgets('GlowBadge and VerifiedBadge render correctly', (WidgetTester tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: Column(
            children: [
              GlowBadge(text: 'Alert', isLime: false),
              VerifiedBadge(),
            ],
          ),
        ),
      ),
    );

    expect(find.text('ALERT'), findsOneWidget);
    expect(find.text('VERIFIED'), findsOneWidget);
    expect(find.byIcon(Icons.verified), findsOneWidget);
  });

  testWidgets('TechnicalGridBackground renders canvas', (WidgetTester tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: TechnicalGridBackground(
            showBlueprint: true,
            child: Text('Content'),
          ),
        ),
      ),
    );

    expect(find.text('Content'), findsOneWidget);
    expect(find.byType(CustomPaint), findsAtLeastNWidgets(1));
  });

  testWidgets('TelemetryGauge displays correct values and labels', (WidgetTester tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: TelemetryGauge(
            value: 120.0,
            max: 200.0,
            label: 'Current Speed',
            unit: 'km/h',
          ),
        ),
      ),
    );

    expect(find.text('120'), findsOneWidget);
    expect(find.text('KM/H'), findsOneWidget);
    expect(find.text('CURRENT SPEED'), findsOneWidget);
  });
}
