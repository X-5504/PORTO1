// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

class Vehicle {
  final String id;
  final String userId;
  final String make;
  final String model;
  final int? year;
  final String? nickname;
  final double topSpeedKmh;
  final bool isPrimary;

  const Vehicle({
    required this.id,
    required this.userId,
    required this.make,
    required this.model,
    this.year,
    this.nickname,
    required this.topSpeedKmh,
    required this.isPrimary,
  });

  factory Vehicle.fromJson(Map<String, dynamic> json) {
    return Vehicle(
      id: json['id'] as String,
      userId: json['user_id'] as String,
      make: json['make'] as String,
      model: json['model'] as String,
      year: json['year'] != null ? int.tryParse(json['year'].toString()) : null,
      nickname: json['nickname'] as String?,
      topSpeedKmh: double.parse((json['top_speed_kmh'] ?? 0.0).toString()),
      isPrimary: json['is_primary'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'user_id': userId,
      'make': make,
      'model': model,
      if (year != null) 'year': year,
      if (nickname != null) 'nickname': nickname,
      'top_speed_kmh': topSpeedKmh,
      'is_primary': isPrimary,
    };
  }

  String get displayName => nickname ?? '$make $model';
}
