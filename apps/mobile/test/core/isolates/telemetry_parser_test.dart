// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:mobile/core/isolates/telemetry_parser.dart';

void main() {
  group('Telemetry Parser Isolate Tests', () {
    test('Douglas-Peucker decimation reduces redundant collinear points', () {
      // 5 collinear points along the equator
      final List<Map<String, dynamic>> rawPoints = [
        {'lat': '0.0', 'lng': '0.0', 'speed_kmh': '50.0', 'ts': '1718010000000'},
        {'lat': '0.0', 'lng': '0.00005', 'speed_kmh': '50.0', 'ts': '1718010001000'},
        {'lat': '0.0', 'lng': '0.00010', 'speed_kmh': '50.0', 'ts': '1718010002000'},
        {'lat': '0.0', 'lng': '0.00015', 'speed_kmh': '50.0', 'ts': '1718010003000'},
        {'lat': '0.0', 'lng': '0.00020', 'speed_kmh': '50.0', 'ts': '1718010004000'},
      ];

      final String jsonPayload = jsonEncode(rawPoints);
      final TripPath result = decodeAndDecimatePath(jsonPayload);

      // Collinear points should be simplified to just start and end (2 points)
      expect(result.points.length, equals(2));
      expect(result.points.first.lng, equals(0.0));
      expect(result.points.last.lng, equals(0.00020));
      expect(result.topSpeedKmh, equals(50.0));
      expect(result.distanceKm, greaterThan(0.0)); // Distance should be computed
    });

    test('Douglas-Peucker decimation retains shape-defining sharp turns', () {
      // A path with a sharp turn in the middle that exceeds epsilon
      final List<Map<String, dynamic>> rawPoints = [
        {'lat': '0.0', 'lng': '0.0', 'speed_kmh': '60.0', 'ts': '1718010000000'},
        // Sharp turn point (large lateral deviation)
        {'lat': '0.001', 'lng': '0.0005', 'speed_kmh': '65.0', 'ts': '1718010001000'},
        {'lat': '0.0', 'lng': '0.0010', 'speed_kmh': '60.0', 'ts': '1718010002000'},
      ];

      final String jsonPayload = jsonEncode(rawPoints);
      final TripPath result = decodeAndDecimatePath(jsonPayload);

      // Should keep all 3 points because the middle point deviates significantly
      expect(result.points.length, equals(3));
      expect(result.topSpeedKmh, equals(65.0));
    });

    test('Calculates metrics correctly', () {
      // 100 meters in 10 seconds -> approx 36 km/h
      // Coordinates approx 100m apart
      final List<Map<String, dynamic>> rawPoints = [
        {'lat': '-6.173127', 'lng': '106.829249', 'speed_kmh': '30.0', 'ts': '1718010000000'},
        {'lat': '-6.174000', 'lng': '106.829249', 'speed_kmh': '40.0', 'ts': '1718010010000'},
      ];

      final String jsonPayload = jsonEncode(rawPoints);
      final TripPath result = decodeAndDecimatePath(jsonPayload);

      expect(result.topSpeedKmh, equals(40.0));
      expect(result.distanceKm, closeTo(0.097, 0.01)); // Approx 97-100m
      expect(result.avgSpeedKmh, closeTo(35.0, 5.0)); // Approx 35 km/h
    });
  });
}
