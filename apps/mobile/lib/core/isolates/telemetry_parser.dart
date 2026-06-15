// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:convert';
import 'dart:math' as math;
import 'package:flutter/foundation.dart';

class GpsPoint {
  final double lat;
  final double lng;
  final double speedKmh;
  final int timestamp; // epoch ms
  final double? heading;
  final double? elevation;

  const GpsPoint({
    required this.lat,
    required this.lng,
    required this.speedKmh,
    required this.timestamp,
    this.heading,
    this.elevation,
  });

  factory GpsPoint.fromJson(Map<String, dynamic> json) {
    return GpsPoint(
      lat: double.parse(json['lat'].toString()),
      lng: double.parse(json['lng'].toString()),
      speedKmh: double.parse(json['speed_kmh'].toString()),
      timestamp: int.parse(json['ts'].toString()),
      heading: json['heading'] != null ? double.parse(json['heading'].toString()) : null,
      elevation: json['elevation'] != null ? double.parse(json['elevation'].toString()) : null,
    );
  }

  Map<String, String> toJson() {
    return {
      'lat': lat.toStringAsFixed(6),
      'lng': lng.toStringAsFixed(6),
      'speed_kmh': speedKmh.toStringAsFixed(2),
      'ts': timestamp.toString(),
      if (heading != null) 'heading': heading!.toStringAsFixed(2),
      if (elevation != null) 'elevation': elevation!.toStringAsFixed(2),
    };
  }
}

class TripPath {
  final List<GpsPoint> points;
  final double distanceKm;
  final double avgSpeedKmh;
  final double topSpeedKmh;

  const TripPath({
    required this.points,
    required this.distanceKm,
    required this.avgSpeedKmh,
    required this.topSpeedKmh,
  });
}

// Global top-level function that runs inside the compute Isolate
TripPath decodeAndDecimatePath(String jsonPayload) {
  final List<dynamic> decodedList = jsonDecode(jsonPayload) as List<dynamic>;
  final List<GpsPoint> rawPoints = decodedList
      .map((dynamic item) => GpsPoint.fromJson(item as Map<String, dynamic>))
      .toList();

  if (rawPoints.isEmpty) {
    return const TripPath(points: [], distanceKm: 0.0, avgSpeedKmh: 0.0, topSpeedKmh: 0.0);
  }

  // Douglas-Peucker decimation (epsilon = ~10 meters in degrees: 0.0001)
  final List<GpsPoint> decimatedPoints = _douglasPeucker(rawPoints, 0.0001);

  // Compute aggregate stats from the raw/decimated points
  double totalDistance = 0.0;
  double topSpeed = 0.0;
  for (int i = 0; i < rawPoints.length; i++) {
    if (rawPoints[i].speedKmh > topSpeed) {
      topSpeed = rawPoints[i].speedKmh;
    }
    if (i > 0) {
      totalDistance += _haversineDistance(
        rawPoints[i - 1].lat,
        rawPoints[i - 1].lng,
        rawPoints[i].lat,
        rawPoints[i].lng,
      );
    }
  }

  final double durationHours = rawPoints.length > 1
      ? (rawPoints.last.timestamp - rawPoints.first.timestamp) / 3600000.0
      : 0.0;

  final double avgSpeed = durationHours > 0 ? (totalDistance / durationHours) : 0.0;

  return TripPath(
    points: decimatedPoints,
    distanceKm: totalDistance,
    avgSpeedKmh: avgSpeed,
    topSpeedKmh: topSpeed,
  );
}

// Background Isolate runner
Future<TripPath> parseTelemetry(String jsonPayload) {
  return compute<String, TripPath>(decodeAndDecimatePath, jsonPayload);
}

// Douglas-Peucker implementation
List<GpsPoint> _douglasPeucker(List<GpsPoint> points, double epsilon) {
  if (points.length < 3) {
    return points;
  }

  int maxIndex = 0;
  double maxDistance = 0.0;

  final GpsPoint startPoint = points.first;
  final GpsPoint endPoint = points.last;

  for (int i = 1; i < points.length - 1; i++) {
    final double dist = _perpendicularDistance(points[i], startPoint, endPoint);
    if (dist > maxDistance) {
      maxIndex = i;
      maxDistance = dist;
    }
  }

  if (maxDistance > epsilon) {
    final List<GpsPoint> firstHalf = _douglasPeucker(points.sublist(0, maxIndex + 1), epsilon);
    final List<GpsPoint> secondHalf = _douglasPeucker(points.sublist(maxIndex), epsilon);

    return [...firstHalf.sublist(0, firstHalf.length - 1), ...secondHalf];
  } else {
    return [startPoint, endPoint];
  }
}

// Perpendicular distance from a point to a line segment
double _perpendicularDistance(GpsPoint p, GpsPoint lineStart, GpsPoint lineEnd) {
  final double x = p.lng;
  final double y = p.lat;
  final double x1 = lineStart.lng;
  final double y1 = lineStart.lat;
  final double x2 = lineEnd.lng;
  final double y2 = lineEnd.lat;

  final double doubleArea = ((y2 - y1) * x - (x2 - x1) * y + x2 * y1 - y2 * x1).abs();
  final double lineLength = math.sqrt(math.pow(y2 - y1, 2) + math.pow(x2 - x1, 2));

  if (lineLength == 0) {
    return math.sqrt(math.pow(y - y1, 2) + math.pow(x - x1, 2));
  }

  return doubleArea / lineLength;
}

// Haversine distance in km
double _haversineDistance(double lat1, double lng1, double lat2, double lng2) {
  const double earthRadius = 6371.0; // km
  final double dLat = _toRadians(lat2 - lat1);
  final double dLng = _toRadians(lng2 - lng1);

  final double a = math.sin(dLat / 2) * math.sin(dLat / 2) +
      math.cos(_toRadians(lat1)) * math.cos(_toRadians(lat2)) *
          math.sin(dLng / 2) * math.sin(dLng / 2);

  final double c = 2 * math.atan2(math.sqrt(a), math.sqrt(1 - a));
  return earthRadius * c;
}

double _toRadians(double degree) {
  return degree * math.pi / 180.0;
}
