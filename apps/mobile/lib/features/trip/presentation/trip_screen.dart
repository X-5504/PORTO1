// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'trip_notifier.dart';
import '../domain/trip_models.dart';
import '../../garage/presentation/garage_notifier.dart';
import '../../../ui_kit/skewed_button.dart';
import '../../../ui_kit/glass_card.dart';
import '../../../ui_kit/telemetry_gauge.dart';
import '../../../ui_kit/technical_grid_background.dart';
import '../../../core/theme/overtake_colors.dart';
import '../../../core/theme/overtake_typography.dart';
import '../../../core/theme/overtake_effects.dart';

class TripScreen extends ConsumerWidget {
  const TripScreen({super.key});

  String _formatDuration(Duration d) {
    final String minutes = d.inMinutes.remainder(60).toString().padLeft(2, '0');
    final String seconds = d.inSeconds.remainder(60).toString().padLeft(2, '0');
    return '$minutes:$seconds';
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final TripRecordingState recordingState = ref.watch(tripRecordingProvider);
    final garageState = ref.watch(garageProvider);
    final activeVehicle = recordingState.activeVehicle;

    return Scaffold(
      appBar: AppBar(
        title: const Text('TELEMETRY LOGGER'),
      ),
      body: TechnicalGridBackground(
        showBlueprint: false,
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Column(
            children: [
              // Quota banner
              if (recordingState.showQuotaBanner) ...[
                Container(
                  margin: const EdgeInsets.only(bottom: 16),
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: OvertakeColors.primaryContainer.withOpacity(0.9),
                    borderRadius: BorderRadius.circular(4),
                    boxShadow: OvertakeEffects.glowRed(blurRadius: 10),
                  ),
                  child: Row(
                    children: [
                      const Icon(Icons.warning_amber_rounded, color: OvertakeColors.onPrimary),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          'DAILY TRIP LIMIT REACHED (5/5). UPGRADE TO PREMIUM FOR UNLIMITED TRACKING!',
                          style: OvertakeTypography.bodyDefault(
                            fontSize: 12,
                            fontWeight: FontWeight.bold,
                            color: OvertakeColors.onPrimary,
                          ),
                        ),
                      ),
                      IconButton(
                        icon: const Icon(Icons.close, color: OvertakeColors.onPrimary, size: 18),
                        onPressed: () {
                          ref.read(tripRecordingProvider.notifier).dismissQuotaBanner();
                        },
                      ),
                    ],
                  ),
                ),
              ],

              // Vehicle selector (Only if not recording)
              if (recordingState.status == RecordingStatus.idle) ...[
                GlassCard(
                  child: Row(
                    children: [
                      const Icon(Icons.directions_car, color: OvertakeColors.primary),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              'ACTIVE VEHICLE',
                              style: OvertakeTypography.labelTelemetry(fontSize: 10),
                            ),
                            garageState.when(
                              data: (vehicles) {
                                if (vehicles.isEmpty) {
                                  return Text(
                                    'No vehicles in garage',
                                    style: OvertakeTypography.bodyDefault(
                                      fontSize: 14,
                                      color: OvertakeColors.onSurfaceVariant,
                                    ),
                                  );
                                }
                                final selected = activeVehicle ??
                                    (vehicles.any((v) => v.isPrimary)
                                        ? vehicles.firstWhere((v) => v.isPrimary)
                                        : vehicles.first);
                                return Text(
                                  selected.displayName.toUpperCase(),
                                  style: OvertakeTypography.bodyDefault(
                                    fontSize: 16,
                                    fontWeight: FontWeight.bold,
                                  ),
                                );
                              },
                              loading: () => const Text('Loading garage...'),
                              error: (_, __) => const Text('Error loading garage'),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 24),
              ],

              // Speedometer
              Expanded(
                child: Center(
                  child: TelemetryGauge(
                    value: recordingState.currentSpeedKmh,
                    label: recordingState.status == RecordingStatus.recording
                        ? 'CURRENT SPEED'
                        : 'LOGGER READY',
                    unit: 'km/h',
                  ),
                ),
              ),

              // Metrics panel
              GlassCard(
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.spaceAround,
                  children: [
                    _buildMetricCol('DISTANCE', '${recordingState.distanceKm.toStringAsFixed(2)} km'),
                    _buildMetricCol('DURATION', _formatDuration(recordingState.duration)),
                    _buildMetricCol('PEAK SPEED', '${recordingState.topSpeedKmh.toStringAsFixed(0)} km/h'),
                  ],
                ),
              ),
              const SizedBox(height: 24),

              // Action buttons
              if (recordingState.isSubmitting) ...[
                const CircularProgressIndicator(color: OvertakeColors.primaryContainer),
              ] else ...[
                Row(
                  children: [
                    if (recordingState.status == RecordingStatus.idle) ...[
                      Expanded(
                        child: SkewedButton(
                          text: 'Start Logging',
                          onPressed: () {
                            garageState.whenData((vehicles) {
                              final selectedVehicle = vehicles.isEmpty
                                  ? null
                                  : (vehicles.any((v) => v.isPrimary)
                                      ? vehicles.firstWhere((v) => v.isPrimary)
                                      : vehicles.first);
                              ref.read(tripRecordingProvider.notifier).startTrip(selectedVehicle);
                            });
                          },
                        ),
                      ),
                    ] else ...[
                      if (recordingState.status == RecordingStatus.recording) ...[
                        Expanded(
                          child: SkewedButton(
                            text: 'Pause',
                            isSecondary: true,
                            onPressed: () {
                              ref.read(tripRecordingProvider.notifier).pauseTrip();
                            },
                          ),
                        ),
                      ] else ...[
                        Expanded(
                          child: SkewedButton(
                            text: 'Resume',
                            onPressed: () {
                              ref.read(tripRecordingProvider.notifier).resumeTrip();
                            },
                          ),
                        ),
                      ],
                      const SizedBox(width: 12),
                      Expanded(
                        child: SkewedButton(
                          text: 'Finish',
                          onPressed: () {
                            ref.read(tripRecordingProvider.notifier).stopTrip();
                          },
                        ),
                      ),
                    ],
                  ],
                ),
              ],

              // Error messages
              if (recordingState.errorMessage != null) ...[
                const SizedBox(height: 12),
                Text(
                  recordingState.errorMessage!,
                  style: OvertakeTypography.bodyDefault(
                    fontSize: 12,
                    color: OvertakeColors.primaryContainer,
                  ),
                  textAlign: TextAlign.center,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildMetricCol(String label, String value) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          label,
          style: OvertakeTypography.labelTelemetry(fontSize: 10),
        ),
        const SizedBox(height: 4),
        Text(
          value.toUpperCase(),
          style: OvertakeTypography.headlineSpeed(
            fontSize: 18,
            fontWeight: FontWeight.bold,
          ),
        ),
      ],
    );
  }
}
