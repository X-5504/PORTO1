// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:dio/dio.dart';
import '../domain/vehicle_model.dart';
import '../../../core/network/providers.dart';

final garageProvider = AsyncNotifierProvider<GarageNotifier, List<Vehicle>>(() {
  return GarageNotifier();
});

class GarageNotifier extends AsyncNotifier<List<Vehicle>> {
  @override
  FutureOr<List<Vehicle>> build() async {
    return _fetchVehicles();
  }

  Future<List<Vehicle>> _fetchVehicles() async {
    final client = ref.read(apiClientProvider);
    final response = await client.dio.get('/api/v1/garage');
    final List<dynamic> data = response.data as List<dynamic>;
    return data.map((dynamic item) => Vehicle.fromJson(item as Map<String, dynamic>)).toList();
  }

  Future<void> addVehicle({
    required String make,
    required String model,
    int? year,
    String? nickname,
  }) async {
    state = const AsyncValue.loading();
    try {
      final client = ref.read(apiClientProvider);
      final response = await client.dio.post(
        '/api/v1/garage/vehicles',
        data: {
          'make': make,
          'model': model,
          if (year != null) 'year': year,
          if (nickname != null) 'nickname': nickname,
        },
      );
      
      final newVehicle = Vehicle.fromJson(response.data as Map<String, dynamic>);
      state = AsyncValue.data([...(state.value ?? []), newVehicle]);
    } catch (e, st) {
      state = AsyncValue.error(e, st);
    }
  }

  Future<void> setPrimary(String vehicleId) async {
    state = const AsyncValue.loading();
    try {
      final client = ref.read(apiClientProvider);
      await client.dio.put('/api/v1/garage/vehicles/$vehicleId/primary');
      
      // Re-fetch vehicles to update statuses
      final vehicles = await _fetchVehicles();
      state = AsyncValue.data(vehicles);
    } catch (e, st) {
      state = AsyncValue.error(e, st);
    }
  }
}
