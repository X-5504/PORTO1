// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'dart:convert';
import 'package:dio/dio.dart';
import '../../garage/domain/vehicle_model.dart';
import '../../../core/isolates/telemetry_parser.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/ws_client.dart';

class TripSummary {
  final double distanceKm;
  final double avgSpeedKmh;
  final double topSpeedKmh;
  final bool isFlagged;

  const TripSummary({
    required this.distanceKm,
    required this.avgSpeedKmh,
    required this.topSpeedKmh,
    required this.isFlagged,
  });
}

abstract interface class TelemetryRepository {
  Stream<GpsPoint> get liveFixes;
  bool get isRecording;
  bool get isCruiseAttached;
  
  Future<void> startTrip(Vehicle? vehicle);
  Future<void> pauseTrip();
  Future<void> resumeTrip();
  Future<TripSummary> stopTrip();
  
  Future<void> attachCruise(String groupId, String token, String userId);
  void detachCruise();
}

class TelemetryRepositoryImpl implements TelemetryRepository {
  final ApiClient _apiClient;
  final CruiseWsClient _wsClient;

  final StreamController<GpsPoint> _liveFixesController = StreamController<GpsPoint>.broadcast();
  Timer? _simTimer;
  int _secondsElapsed = 0;
  bool _isRecording = false;
  bool _isPaused = false;
  
  Vehicle? _activeVehicle;
  final List<GpsPoint> _recordedPoints = [];
  
  String? _cruiseGroupId;
  String? _cruiseUserId;

  TelemetryRepositoryImpl({
    required ApiClient apiClient,
    required CruiseWsClient wsClient,
  })  : _apiClient = apiClient,
        _wsClient = wsClient;

  @override
  Stream<GpsPoint> get liveFixes => _liveFixesController.stream;

  @override
  bool get isRecording => _isRecording;

  @override
  bool get isCruiseAttached => _wsClient.isConnected;

  @override
  Future<void> startTrip(Vehicle? vehicle) async {
    _simTimer?.cancel();
    _recordedPoints.clear();
    _secondsElapsed = 0;
    _isRecording = true;
    _isPaused = false;
    _activeVehicle = vehicle;

    _startSimulation();
  }

  @override
  Future<void> pauseTrip() async {
    if (!_isRecording || _isPaused) return;
    _simTimer?.cancel();
    _isPaused = true;
  }

  @override
  Future<void> resumeTrip() async {
    if (!_isRecording || !_isPaused) return;
    _isPaused = false;
    _startSimulation();
  }

  @override
  Future<TripSummary> stopTrip() async {
    _simTimer?.cancel();
    _isRecording = false;
    _isPaused = false;

    if (_recordedPoints.isEmpty) {
      throw Exception('No GPS data recorded.');
    }

    // Douglas-Peucker decimation on background isolate
    final String rawJson = jsonEncode(_recordedPoints.map((p) => p.toJson()).toList());
    final TripPath tripPath = await parseTelemetry(rawJson);

    final Map<String, dynamic> requestPayload = {
      'vehicle_id': _activeVehicle?.id,
      'started_at': DateTime.now().subtract(Duration(seconds: _secondsElapsed)).toUtc().toIso8601String(),
      'ended_at': DateTime.now().toUtc().toIso8601String(),
      'distance_km': tripPath.distanceKm.toStringAsFixed(3),
      'avg_speed_kmh': tripPath.avgSpeedKmh.toStringAsFixed(2),
      'top_speed_kmh': tripPath.topSpeedKmh.toStringAsFixed(2),
      'start_lat': tripPath.points.first.lat.toStringAsFixed(6),
      'start_lng': tripPath.points.first.lng.toStringAsFixed(6),
      'end_lat': tripPath.points.last.lat.toStringAsFixed(6),
      'end_lng': tripPath.points.last.lng.toStringAsFixed(6),
      'telemetry': rawJson,
    };

    final Response response = await _apiClient.dio.post(
      '/api/v1/trips',
      data: requestPayload,
    );

    final Map<String, dynamic> responseData = response.data as Map<String, dynamic>;
    final bool isFlagged = responseData['flagged'] as bool? ?? false;

    return TripSummary(
      distanceKm: tripPath.distanceKm,
      avgSpeedKmh: tripPath.avgSpeedKmh,
      topSpeedKmh: tripPath.topSpeedKmh,
      isFlagged: isFlagged,
    );
  }

  @override
  Future<void> attachCruise(String groupId, String token, String userId) async {
    _cruiseGroupId = groupId;
    _cruiseUserId = userId;
    _wsClient.connect(groupId, token);
  }

  @override
  void detachCruise() {
    _wsClient.disconnect();
    _cruiseGroupId = null;
    _cruiseUserId = null;
  }

  void _startSimulation() {
    _simTimer = Timer.periodic(const Duration(seconds: 1), (timer) {
      _secondsElapsed++;
      
      // Simulating GPS fixes moving around Jakarta
      final double startLat = -6.173127;
      final double startLng = 106.829249;
      final double latOffset = _secondsElapsed * 0.0001;
      
      // Speed values fluctuating
      double speed = 50.0 + (_secondsElapsed % 10 * 5);
      if (speed > 180.0) speed = 180.0;

      final GpsPoint newPoint = GpsPoint(
        lat: startLat + latOffset,
        lng: startLng,
        speedKmh: speed,
        timestamp: DateTime.now().millisecondsSinceEpoch,
        heading: 0.0,
      );

      _recordedPoints.add(newPoint);
      _liveFixesController.add(newPoint);

      // Stream live to Cruise WebSocket if active
      if (_wsClient.isConnected && _cruiseGroupId != null && _cruiseUserId != null) {
        _wsClient.sendLocation(
          userId: _cruiseUserId!,
          groupId: _cruiseGroupId!,
          lat: newPoint.lat,
          lng: newPoint.lng,
          speedKmh: newPoint.speedKmh,
          headingDeg: newPoint.heading ?? 0.0,
        );
      }
    });
  }
}
