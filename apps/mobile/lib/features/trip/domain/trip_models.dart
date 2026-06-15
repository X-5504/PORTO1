// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import '../../garage/domain/vehicle_model.dart';
import '../../../core/isolates/telemetry_parser.dart';

enum RecordingStatus { idle, recording, paused }

class TripRecordingState {
  final RecordingStatus status;
  final Duration duration;
  final double distanceKm;
  final double currentSpeedKmh;
  final double topSpeedKmh;
  final List<GpsPoint> points;
  final Vehicle? activeVehicle;
  final bool isSubmitting;
  final String? errorMessage;
  final bool showQuotaBanner;

  const TripRecordingState({
    this.status = RecordingStatus.idle,
    this.duration = Duration.zero,
    this.distanceKm = 0.0,
    this.currentSpeedKmh = 0.0,
    this.topSpeedKmh = 0.0,
    this.points = const [],
    this.activeVehicle,
    this.isSubmitting = false,
    this.errorMessage,
    this.showQuotaBanner = false,
  });

  TripRecordingState copyWith({
    RecordingStatus? status,
    Duration? duration,
    double? distanceKm,
    double? currentSpeedKmh,
    double? topSpeedKmh,
    List<GpsPoint>? points,
    Vehicle? activeVehicle,
    bool? isSubmitting,
    String? errorMessage,
    bool? showQuotaBanner,
  }) {
    return TripRecordingState(
      status: status ?? this.status,
      duration: duration ?? this.duration,
      distanceKm: distanceKm ?? this.distanceKm,
      currentSpeedKmh: currentSpeedKmh ?? this.currentSpeedKmh,
      topSpeedKmh: topSpeedKmh ?? this.topSpeedKmh,
      points: points ?? this.points,
      activeVehicle: activeVehicle ?? this.activeVehicle,
      isSubmitting: isSubmitting ?? this.isSubmitting,
      errorMessage: errorMessage ?? this.errorMessage,
      showQuotaBanner: showQuotaBanner ?? this.showQuotaBanner,
    );
  }
}
