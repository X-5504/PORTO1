// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:dio/dio.dart';
import '../../garage/domain/vehicle_model.dart';
import '../domain/trip_models.dart';
import '../../../core/isolates/telemetry_parser.dart';
import '../../../core/network/providers.dart';
import '../data/telemetry_repository.dart';

final tripRecordingProvider = StateNotifierProvider<TripNotifier, TripRecordingState>((ref) {
  return TripNotifier(ref);
});

class TripNotifier extends StateNotifier<TripRecordingState> {
  final Ref _ref;
  StreamSubscription<GpsPoint>? _fixesSubscription;
  DateTime? _startTime;
  Duration _pausedDuration = Duration.zero;
  DateTime? _pauseTime;

  TripNotifier(this._ref) : super(const TripRecordingState());

  @override
  void dispose() {
    _fixesSubscription?.cancel();
    super.dispose();
  }

  void startTrip(Vehicle? vehicle) {
    if (state.status != RecordingStatus.idle) return;

    _fixesSubscription?.cancel();
    _startTime = DateTime.now();
    _pausedDuration = Duration.zero;
    _pauseTime = null;

    state = TripRecordingState(
      status: RecordingStatus.recording,
      activeVehicle: vehicle,
      points: [],
    );

    final TelemetryRepository repository = _ref.read(telemetryRepositoryProvider);
    repository.startTrip(vehicle);

    _fixesSubscription = repository.liveFixes.listen((GpsPoint fix) {
      _onNewFix(fix);
    });
  }

  void pauseTrip() {
    if (state.status != RecordingStatus.recording) return;
    
    _ref.read(telemetryRepositoryProvider).pauseTrip();
    _pauseTime = DateTime.now();
    state = state.copyWith(status: RecordingStatus.paused);
  }

  void resumeTrip() {
    if (state.status != RecordingStatus.paused) return;
    
    if (_pauseTime != null) {
      _pausedDuration += DateTime.now().difference(_pauseTime!);
    }
    _pauseTime = null;
    
    _ref.read(telemetryRepositoryProvider).resumeTrip();
    state = state.copyWith(status: RecordingStatus.recording);
  }

  Future<void> stopTrip() async {
    if (state.status == RecordingStatus.idle) return;

    _fixesSubscription?.cancel();
    _fixesSubscription = null;

    state = state.copyWith(
      status: RecordingStatus.idle,
      isSubmitting: true,
      errorMessage: null,
    );

    if (state.points.isEmpty) {
      state = state.copyWith(isSubmitting: false, errorMessage: 'No GPS data recorded.');
      return;
    }

    try {
      final TelemetryRepository repository = _ref.read(telemetryRepositoryProvider);
      final TripSummary summary = await repository.stopTrip();

      state = state.copyWith(
        isSubmitting: false,
        points: [],
        distanceKm: 0.0,
        duration: Duration.zero,
        currentSpeedKmh: 0.0,
        topSpeedKmh: 0.0,
        showQuotaBanner: false,
        errorMessage: summary.isFlagged ? 'Trip logged successfully, but flagged by anti-cheat.' : null,
      );
    } on DioException catch (e) {
      bool isQuotaExceeded = false;
      String errorMsg = 'Failed to submit trip.';

      if (e.response?.statusCode == 429) {
        isQuotaExceeded = true;
        errorMsg = 'Daily trip quota exceeded. Upgrade to Premium for unlimited logging!';
      } else if (e.response?.statusCode == 422) {
        errorMsg = 'Validation error: Telemetry validation failed on the server.';
      } else if (e.response?.data != null && e.response?.data is Map) {
        final Map<String, dynamic> body = e.response!.data as Map<String, dynamic>;
        if (body['error'] != null && body['error']['message'] != null) {
          errorMsg = body['error']['message'].toString();
        }
      }

      state = state.copyWith(
        isSubmitting: false,
        showQuotaBanner: isQuotaExceeded,
        errorMessage: errorMsg,
      );
    } catch (e) {
      state = state.copyWith(
        isSubmitting: false,
        errorMessage: 'An unexpected error occurred: $e',
      );
    }
  }

  void dismissQuotaBanner() {
    state = state.copyWith(showQuotaBanner: false);
  }

  void _onNewFix(GpsPoint fix) {
    if (state.status != RecordingStatus.recording) return;

    final updatedPoints = [...state.points, fix];
    
    double newTopSpeed = state.topSpeedKmh;
    if (fix.speedKmh > newTopSpeed) {
      newTopSpeed = fix.speedKmh;
    }

    // Rough distance calculation
    double totalDistance = 0.0;
    if (updatedPoints.length > 1) {
      totalDistance = state.distanceKm + 0.011; // ~11 meters per fix
    }

    // Calculate duration elapsed, subtracting paused time
    Duration elapsed = Duration.zero;
    if (_startTime != null) {
      elapsed = DateTime.now().difference(_startTime!) - _pausedDuration;
    }

    state = state.copyWith(
      duration: elapsed,
      points: updatedPoints,
      currentSpeedKmh: fix.speedKmh,
      topSpeedKmh: newTopSpeed,
      distanceKm: totalDistance,
    );
  }
}
