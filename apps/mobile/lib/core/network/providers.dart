// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'api_client.dart';
import 'ws_client.dart';
import '../../features/trip/data/telemetry_repository.dart';

// Current active auth token
final authTokenProvider = StateProvider<String?>((ref) => null);

// Current user ID (subject claim)
final currentUserIdProvider = StateProvider<String>((ref) => '00000000-0000-0000-0000-000000000001');

// Current user tier ('free' or 'premium')
final currentUserTierProvider = StateProvider<String>((ref) => 'free');

// API client provider that updates when token changes
final apiClientProvider = Provider<ApiClient>((ref) {
  final token = ref.watch(authTokenProvider);
  final client = ApiClient(baseUrl: 'http://localhost:8080');
  client.setToken(token);
  return client;
});

// WebSocket client provider
final cruiseWsClientProvider = Provider<CruiseWsClient>((ref) {
  return CruiseWsClient(baseUrl: 'ws://localhost:8080');
});

// Telemetry repository provider
final telemetryRepositoryProvider = Provider<TelemetryRepository>((ref) {
  final apiClient = ref.watch(apiClientProvider);
  final wsClient = ref.watch(cruiseWsClientProvider);
  return TelemetryRepositoryImpl(apiClient: apiClient, wsClient: wsClient);
});
