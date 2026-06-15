// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'leaderboard_notifier.dart';
import '../../../ui_kit/glass_card.dart';
import '../../../ui_kit/glow_badge.dart';
import '../../../ui_kit/technical_grid_background.dart';
import '../../../core/theme/overtake_colors.dart';
import '../../../core/theme/overtake_typography.dart';

class LeaderboardScreen extends ConsumerWidget {
  const LeaderboardScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final LeaderboardFilter filter = ref.watch(leaderboardFilterProvider);
    final leaderboardState = ref.watch(leaderboardProvider(filter));

    return Scaffold(
      appBar: AppBar(
        title: const Text('LEADERBOARD'),
      ),
      body: TechnicalGridBackground(
        showBlueprint: false,
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Column(
            children: [
              // Filter selectors
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                children: [
                  _buildDropdown<String>(
                    value: filter.scope,
                    items: const [
                      DropdownMenuItem(value: 'global', child: Text('GLOBAL')),
                      DropdownMenuItem(value: 'local', child: Text('LOCAL')),
                      DropdownMenuItem(value: 'friends', child: Text('FRIENDS')),
                    ],
                    onChanged: (String? val) {
                      if (val != null) {
                        ref.read(leaderboardFilterProvider.notifier).state = LeaderboardFilter(
                          scope: val,
                          period: filter.period,
                          scopeKey: val == 'local' ? 'Jakarta' : null,
                        );
                      }
                    },
                  ),
                  _buildDropdown<String>(
                    value: filter.period,
                    items: const [
                      DropdownMenuItem(value: 'all_time', child: Text('ALL TIME')),
                      DropdownMenuItem(value: 'weekly', child: Text('WEEKLY')),
                      DropdownMenuItem(value: 'daily', child: Text('DAILY')),
                    ],
                    onChanged: (String? val) {
                      if (val != null) {
                        ref.read(leaderboardFilterProvider.notifier).state = LeaderboardFilter(
                          scope: filter.scope,
                          period: val,
                          scopeKey: filter.scopeKey,
                        );
                      }
                    },
                  ),
                ],
              ),
              const SizedBox(height: 16),

              // Leaderboard entries list
              Expanded(
                child: leaderboardState.when(
                  data: (entries) {
                    if (entries.isEmpty) {
                      return Center(
                        child: Text(
                          'NO ENTRIES FOUND FOR THIS FILTER',
                          style: OvertakeTypography.labelTelemetry(
                            color: OvertakeColors.onSurfaceVariant,
                          ),
                        ),
                      );
                    }
                    return ListView.builder(
                      itemCount: entries.length,
                      itemBuilder: (BuildContext context, int index) {
                        final entry = entries[index];
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 8.0),
                          child: GlassCard(
                            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
                            child: Row(
                              children: [
                                // Rank
                                SizedBox(
                                  width: 36,
                                  child: Text(
                                    '#${entry.rank}',
                                    style: OvertakeTypography.headlineSpeed(
                                      fontSize: 18,
                                      color: entry.rank == 1
                                          ? OvertakeColors.secondaryContainer
                                          : OvertakeColors.primary,
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 8),

                                // Username + Verified badge
                                Expanded(
                                  child: Row(
                                    children: [
                                      Text(
                                        entry.username.toUpperCase(),
                                        style: OvertakeTypography.bodyDefault(
                                          fontWeight: FontWeight.bold,
                                        ),
                                      ),
                                      if (entry.isVerified) ...[
                                        const SizedBox(width: 8),
                                        const VerifiedBadge(),
                                      ],
                                    ],
                                  ),
                                ),

                                // Metrics (Speed / Distance)
                                Column(
                                  crossAxisAlignment: CrossAxisAlignment.end,
                                  children: [
                                    Text(
                                      '${entry.bestTopSpeedKmh.toStringAsFixed(1)} KM/H',
                                      style: OvertakeTypography.headlineSpeed(
                                        fontSize: 16,
                                        color: OvertakeColors.onSurface,
                                      ),
                                    ),
                                    Text(
                                      '${entry.totalDistanceKm.toStringAsFixed(1)} KM',
                                      style: OvertakeTypography.labelTelemetry(
                                        fontSize: 10,
                                        color: OvertakeColors.onSurfaceVariant,
                                      ),
                                    ),
                                  ],
                                ),
                              ],
                            ),
                          ),
                        );
                      },
                    );
                  },
                  loading: () => const Center(child: CircularProgressIndicator(color: OvertakeColors.primaryContainer)),
                  error: (err, _) => Center(child: Text('ERROR LOADING RANKINGS: $err')),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildDropdown<T>({
    required T value,
    required List<DropdownMenuItem<T>> items,
    required ValueChanged<T?> onChanged,
  }) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: OvertakeColors.surfaceContainer,
        border: Border.all(color: OvertakeColors.surfaceVariant, width: 1),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<T>(
          value: value,
          dropdownColor: OvertakeColors.surfaceContainer,
          iconEnabledColor: OvertakeColors.primary,
          style: OvertakeTypography.labelTelemetry(
            fontSize: 12,
            fontWeight: FontWeight.bold,
            color: OvertakeColors.onSurface,
          ),
          items: items,
          onChanged: onChanged,
        ),
      ),
    );
  }
}
