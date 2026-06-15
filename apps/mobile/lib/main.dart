// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'core/theme/overtake_theme.dart';
import 'core/theme/overtake_colors.dart';
import 'features/trip/presentation/trip_screen.dart';
import 'features/leaderboard/presentation/leaderboard_screen.dart';
import 'features/garage/presentation/garage_screen.dart';
import 'features/subscription/presentation/subscription_screen.dart';

void main() {
  runApp(
    const ProviderScope(
      child: OvertakeApp(),
    ),
  );
}

class OvertakeApp extends StatelessWidget {
  const OvertakeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'OVERTAKE',
      theme: OvertakeTheme.darkTheme,
      darkTheme: OvertakeTheme.darkTheme,
      themeMode: ThemeMode.dark,
      home: const MainShell(),
      debugShowCheckedModeBanner: false,
    );
  }
}

class MainShell extends StatefulWidget {
  const MainShell({super.key});

  @override
  State<MainShell> createState() => _MainShellState();
}

class _MainShellState extends State<MainShell> {
  int _currentIndex = 0;

  final List<Widget> _screens = const [
    TripScreen(),
    LeaderboardScreen(),
    GarageScreen(),
    SubscriptionScreen(),
  ];

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Stack(
        children: [
          // Content
          Positioned.fill(
            child: IndexedStack(
              index: _currentIndex,
              children: _screens,
            ),
          ),
          
          // Floating Bottom Navigation Bar with Glassmorphic blur
          Positioned(
            left: 16,
            right: 16,
            bottom: 24,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(16.0),
              child: BackdropFilter(
                filter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
                child: Container(
                  height: 64,
                  decoration: BoxDecoration(
                    color: OvertakeColors.surfaceContainerLow.withOpacity(0.9),
                    borderRadius: BorderRadius.circular(16.0),
                    border: Border.all(
                      color: Colors.white.withOpacity(0.05),
                      width: 1.0,
                    ),
                  ),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceAround,
                    children: [
                      _buildNavItem(0, Icons.speed, 'LOGGER'),
                      _buildNavItem(1, Icons.leaderboard, 'LEADERBOARD'),
                      _buildNavItem(2, Icons.directions_car, 'GARAGE'),
                      _buildNavItem(3, Icons.stars, 'PREMIUM'),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildNavItem(int index, IconData icon, String label) {
    final bool isActive = _currentIndex == index;

    return GestureDetector(
      onTap: () {
        setState(() {
          _currentIndex = index;
        });
      },
      child: AnimatedScale(
        scale: isActive ? 0.95 : 1.0,
        duration: const Duration(milliseconds: 150),
        child: Container(
          color: Colors.transparent,
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                icon,
                color: isActive ? OvertakeColors.secondaryContainer : OvertakeColors.onSurfaceVariant,
                size: 24,
                shadows: isActive
                    ? const [
                        Shadow(
                          color: Color(0x33D2F000), // Lime glow shadow
                          blurRadius: 10,
                        ),
                      ]
                    : null,
              ),
              const SizedBox(height: 2),
              Text(
                label,
                style: TextStyle(
                  fontFamily: 'Geist',
                  fontSize: 9,
                  fontWeight: FontWeight.bold,
                  color: isActive ? OvertakeColors.secondaryContainer : OvertakeColors.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
