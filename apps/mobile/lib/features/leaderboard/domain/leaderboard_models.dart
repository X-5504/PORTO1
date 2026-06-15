// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

class LeaderboardEntry {
  final String userId;
  final String username;
  final double bestTopSpeedKmh;
  final double totalDistanceKm;
  final int rank;
  final bool isVerified;

  const LeaderboardEntry({
    required this.userId,
    required this.username,
    required this.bestTopSpeedKmh,
    required this.totalDistanceKm,
    required this.rank,
    required this.isVerified,
  });

  factory LeaderboardEntry.fromJson(Map<String, dynamic> json) {
    return LeaderboardEntry(
      userId: json['user_id'] as String,
      username: json['username'] as String? ?? 'Driver',
      bestTopSpeedKmh: double.parse((json['best_top_speed_kmh'] ?? 0.0).toString()),
      totalDistanceKm: double.parse((json['total_distance_km'] ?? 0.0).toString()),
      rank: int.parse((json['rank'] ?? 0).toString()),
      isVerified: json['is_verified'] as bool? ?? false,
    );
  }
}
