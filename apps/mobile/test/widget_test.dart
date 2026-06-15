// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:mobile/main.dart';

void main() {
  setUpAll(() {
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  testWidgets('App smoke test - mounts MainShell and shows bottom nav tabs', (WidgetTester tester) async {
    // Build our app and trigger a frame.
    await tester.pumpWidget(
      const ProviderScope(
        child: OvertakeApp(),
      ),
    );

    // Verify that the LOGGER tab is selected and displays TELEMETRY LOGGER
    expect(find.text('TELEMETRY LOGGER'), findsOneWidget);

    // Verify that bottom navigation labels are present
    expect(find.text('LOGGER'), findsOneWidget);
    expect(find.text('LEADERBOARD'), findsOneWidget);
    expect(find.text('GARAGE'), findsOneWidget);
    expect(find.text('PREMIUM'), findsOneWidget);

    // Drain all active animation/timer cues before disposal
    await tester.pumpAndSettle();
  });
}
