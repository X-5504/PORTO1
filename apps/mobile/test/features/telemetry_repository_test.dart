// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:convert';
import 'dart:typed_data';
import 'package:flutter_test/flutter_test.dart';
import 'package:dio/dio.dart';
import 'package:mobile/core/network/api_client.dart';
import 'package:mobile/core/network/ws_client.dart';
import 'package:mobile/core/isolates/telemetry_parser.dart';
import 'package:mobile/features/trip/data/telemetry_repository.dart';

class MockHttpClientAdapter implements HttpClientAdapter {
  late ResponseBody Function(RequestOptions options) handler;

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    return handler(options);
  }

  @override
  void close({bool force = false}) {}
}

class MockCruiseWsClient extends CruiseWsClient {
  int sendCallCount = 0;
  bool mockIsConnected = false;

  @override
  bool get isConnected => mockIsConnected;

  @override
  void connect(String groupId, String token) {
    mockIsConnected = true;
  }

  @override
  void sendLocation({
    required String userId,
    required String groupId,
    required double lat,
    required double lng,
    required double speedKmh,
    required double headingDeg,
  }) {
    sendCallCount++;
  }

  @override
  void disconnect() {
    mockIsConnected = false;
  }
}

void main() {
  late ApiClient apiClient;
  late MockCruiseWsClient mockWsClient;
  late MockHttpClientAdapter mockAdapter;
  late Dio dio;
  int callCount = 0;
  int mockStatusCode = 200;
  dynamic mockResponseData = {};

  setUp(() {
    callCount = 0;
    mockStatusCode = 200;
    mockResponseData = {};

    dio = Dio(BaseOptions(baseUrl: 'http://localhost:8080'));
    mockAdapter = MockHttpClientAdapter();
    mockAdapter.handler = (RequestOptions options) {
      callCount++;
      return ResponseBody.fromString(
        jsonEncode(mockResponseData),
        mockStatusCode,
        headers: {
          Headers.contentTypeHeader: [Headers.jsonContentType],
        },
      );
    };
    dio.httpClientAdapter = mockAdapter;

    apiClient = ApiClient(dioClient: dio);
    mockWsClient = MockCruiseWsClient();
  });

  group('TelemetryRepository Tests', () {
    test('Simulated GPS fixes stream and recorded points work', () async {
      final repository = TelemetryRepositoryImpl(
        apiClient: apiClient,
        wsClient: mockWsClient,
      );

      expect(repository.isRecording, isFalse);

      await repository.startTrip(null);
      expect(repository.isRecording, isTrue);

      // Listen to fixes
      final List<GpsPoint> fixes = [];
      final subscription = repository.liveFixes.listen((fix) {
        fixes.add(fix);
      });

      // Wait a moment to capture simulated timer triggers
      await Future<void>.delayed(const Duration(milliseconds: 1500));

      await repository.pauseTrip();
      subscription.cancel();

      expect(fixes.isNotEmpty, isTrue);
      expect(fixes.first.lat, isNotNull);
    });

    test('stopTrip decimates coordinates and POSTs to trips API', () async {
      mockResponseData = {'flagged': false};
      mockStatusCode = 200;

      final repository = TelemetryRepositoryImpl(
        apiClient: apiClient,
        wsClient: mockWsClient,
      );

      await repository.startTrip(null);
      
      // Simulate updates and wait to collect points (at least 2 points to compute distance)
      await Future<void>.delayed(const Duration(milliseconds: 2200));

      final TripSummary summary = await repository.stopTrip();

      expect(callCount, equals(1));
      expect(summary.isFlagged, isFalse);
      expect(summary.distanceKm, greaterThan(0.0));
      expect(summary.avgSpeedKmh, greaterThan(0.0));
    });

    test('Forward updates to WebSocket when cruise is attached', () async {
      mockWsClient.mockIsConnected = true;

      final repository = TelemetryRepositoryImpl(
        apiClient: apiClient,
        wsClient: mockWsClient,
      );

      await repository.attachCruise('group123', 'token123', 'user123');
      expect(repository.isCruiseAttached, isTrue);

      await repository.startTrip(null);

      // Wait to verify simulated fixes trigger sendLocation
      await Future<void>.delayed(const Duration(milliseconds: 1500));

      await repository.pauseTrip();
      repository.detachCruise();

      expect(mockWsClient.sendCallCount, greaterThan(0));
    });
  });
}
