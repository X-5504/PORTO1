// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:dio/dio.dart';
import 'package:mobile/core/network/providers.dart';
import 'package:mobile/core/network/api_client.dart';
import 'package:mobile/core/isolates/telemetry_parser.dart';
import 'package:mobile/features/trip/presentation/trip_notifier.dart';
import 'package:mobile/features/trip/domain/trip_models.dart';
import 'package:mobile/features/trip/data/telemetry_repository.dart';
import 'package:mobile/features/subscription/presentation/subscription_notifier.dart';
import 'package:mobile/features/garage/presentation/garage_notifier.dart';
import 'package:mobile/features/garage/domain/vehicle_model.dart';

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

class MockTelemetryRepository implements TelemetryRepository {
  final StreamController<GpsPoint> _liveFixesController = StreamController<GpsPoint>.broadcast();
  @override
  bool isRecording = false;
  @override
  bool isCruiseAttached = false;
  
  TripSummary? stopTripResult;
  Object? stopTripError;

  @override
  Stream<GpsPoint> get liveFixes => _liveFixesController.stream;

  @override
  Future<void> startTrip(Vehicle? vehicle) async {
    isRecording = true;
  }

  @override
  Future<void> pauseTrip() async {
    isRecording = false;
  }

  @override
  Future<void> resumeTrip() async {
    isRecording = true;
  }

  @override
  Future<TripSummary> stopTrip() async {
    isRecording = false;
    if (stopTripError != null) {
      throw stopTripError!;
    }
    return stopTripResult ?? const TripSummary(distanceKm: 0.0, avgSpeedKmh: 0.0, topSpeedKmh: 0.0, isFlagged: false);
  }

  @override
  Future<void> attachCruise(String groupId, String token, String userId) async {
    isCruiseAttached = true;
  }

  @override
  void detachCruise() {
    isCruiseAttached = false;
  }

  void emitGpsPoint(GpsPoint fix) {
    _liveFixesController.add(fix);
  }
}

void main() {
  late ProviderContainer container;
  late MockHttpClientAdapter mockAdapter;
  late MockTelemetryRepository mockRepo;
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

    mockRepo = MockTelemetryRepository();

    container = ProviderContainer(
      overrides: [
        apiClientProvider.overrideWith((ref) {
          return ApiClient(dioClient: dio);
        }),
        telemetryRepositoryProvider.overrideWithValue(mockRepo),
      ],
    );
  });

  tearDown(() {
    container.dispose();
  });

  group('TripNotifier Tests', () {
    test('Initial state is idle', () {
      final state = container.read(tripRecordingProvider);
      expect(state.status, equals(RecordingStatus.idle));
      expect(state.points, isEmpty);
      expect(state.distanceKm, equals(0.0));
    });

    test('startTrip transitions to recording', () {
      final notifier = container.read(tripRecordingProvider.notifier);
      const mockVehicle = Vehicle(
        id: '123',
        userId: 'user1',
        make: 'Porsche',
        model: 'GT3',
        topSpeedKmh: 310,
        isPrimary: true,
      );

      notifier.startTrip(mockVehicle);

      final state = container.read(tripRecordingProvider);
      expect(state.status, equals(RecordingStatus.recording));
      expect(state.activeVehicle, equals(mockVehicle));
      expect(mockRepo.isRecording, isTrue);
    });

    test('stopTrip logs trip and clears state on success', () async {
      mockRepo.stopTripResult = const TripSummary(
        distanceKm: 0.1,
        avgSpeedKmh: 62.0,
        topSpeedKmh: 65.0,
        isFlagged: false,
      );

      final notifier = container.read(tripRecordingProvider.notifier);
      notifier.startTrip(null);
      
      // Manually set points on state to satisfy empty check
      notifier.state = notifier.state.copyWith(
        points: [
          const GpsPoint(lat: 0.0, lng: 0.0, speedKmh: 60.0, timestamp: 1718010000000),
        ],
      );

      await notifier.stopTrip();

      final state = container.read(tripRecordingProvider);
      expect(state.isSubmitting, isFalse);
      expect(state.points, isEmpty);
      expect(state.errorMessage, isNull);
    });

    test('stopTrip handles 429 and displays quota banner', () async {
      mockRepo.stopTripError = DioException(
        requestOptions: RequestOptions(path: '/api/v1/trips'),
        response: Response(
          requestOptions: RequestOptions(path: '/api/v1/trips'),
          statusCode: 429,
          data: {'error': {'message': 'Quota exceeded'}},
        ),
      );

      final notifier = container.read(tripRecordingProvider.notifier);
      notifier.startTrip(null);
      
      notifier.state = notifier.state.copyWith(
        points: [
          const GpsPoint(lat: 0.0, lng: 0.0, speedKmh: 60.0, timestamp: 1718010000000),
        ],
      );

      await notifier.stopTrip();

      final state = container.read(tripRecordingProvider);
      expect(state.showQuotaBanner, isTrue);
      expect(state.errorMessage, contains('quota exceeded'));
    });
  });

  group('SubscriptionNotifier Tests', () {
    test('devForcePremium grants premium tier', () {
      final notifier = container.read(subscriptionProvider.notifier);
      notifier.devForcePremium();

      expect(container.read(currentUserTierProvider), equals('premium'));
      expect(container.read(subscriptionProvider).isPremium, isTrue);
    });

    test('verifyPurchase handles valid purchase response', () async {
      mockStatusCode = 200;
      mockResponseData = {'status': 'active'};

      final notifier = container.read(subscriptionProvider.notifier);
      await notifier.verifyPurchase('token', 'product');

      expect(callCount, equals(1));
      expect(container.read(currentUserTierProvider), equals('premium'));
      expect(container.read(subscriptionProvider).isPremium, isTrue);
      expect(container.read(subscriptionProvider).successMessage, isNotNull);
    });

    test('verifyPurchase handles 402 invalid receipt', () async {
      mockStatusCode = 402;
      mockResponseData = {'error': {'message': 'Invalid receipt'}};

      final notifier = container.read(subscriptionProvider.notifier);
      await notifier.verifyPurchase('token', 'product');

      expect(container.read(currentUserTierProvider), equals('free'));
      expect(container.read(subscriptionProvider).isPremium, isFalse);
      expect(container.read(subscriptionProvider).errorMessage, contains('402'));
    });
  });
}
