// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../domain/leaderboard_models.dart';
import '../../../core/network/providers.dart';

class LeaderboardFilter {
  final String scope;
  final String period;
  final String? scopeKey;

  const LeaderboardFilter({
    required this.scope,
    required this.period,
    this.scopeKey,
  });

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is LeaderboardFilter &&
          runtimeType == other.runtimeType &&
          scope == other.scope &&
          period == other.period &&
          scopeKey == other.scopeKey;

  @override
  int get hashCode => scope.hashCode ^ period.hashCode ^ scopeKey.hashCode;
}

final leaderboardFilterProvider = StateProvider<LeaderboardFilter>((ref) {
  return const LeaderboardFilter(scope: 'global', period: 'all_time');
});

final leaderboardProvider = AsyncNotifierProviderFamily<LeaderboardNotifier, List<LeaderboardEntry>, LeaderboardFilter>(() {
  return LeaderboardNotifier();
});

class LeaderboardNotifier extends FamilyAsyncNotifier<List<LeaderboardEntry>, LeaderboardFilter> {
  @override
  FutureOr<List<LeaderboardEntry>> build(LeaderboardFilter arg) async {
    final client = ref.read(apiClientProvider);
    final queryParams = {
      'scope': arg.scope,
      'period': arg.period,
      if (arg.scopeKey != null) 'scope_key': arg.scopeKey,
    };

    final response = await client.dio.get(
      '/api/v1/leaderboards',
      queryParameters: queryParams,
    );

    final List<dynamic> data = response.data as List<dynamic>;
    return data.map((dynamic item) => LeaderboardEntry.fromJson(item as Map<String, dynamic>)).toList();
  }
}
