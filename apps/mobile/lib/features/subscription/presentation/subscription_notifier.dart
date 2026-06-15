// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:dio/dio.dart';
import '../../../core/network/providers.dart';

class SubscriptionState {
  final bool isLoading;
  final bool isPremium;
  final String? errorMessage;
  final String? successMessage;

  const SubscriptionState({
    this.isLoading = false,
    this.isPremium = false,
    this.errorMessage,
    this.successMessage,
  });

  SubscriptionState copyWith({
    bool? isLoading,
    bool? isPremium,
    String? errorMessage,
    String? successMessage,
  }) {
    return SubscriptionState(
      isLoading: isLoading ?? this.isLoading,
      isPremium: isPremium ?? this.isPremium,
      errorMessage: errorMessage ?? this.errorMessage,
      successMessage: successMessage ?? this.successMessage,
    );
  }
}

final subscriptionProvider = StateNotifierProvider<SubscriptionNotifier, SubscriptionState>((ref) {
  return SubscriptionNotifier(ref);
});

class SubscriptionNotifier extends StateNotifier<SubscriptionState> {
  final Ref _ref;

  SubscriptionNotifier(this._ref) : super(const SubscriptionState());

  Future<void> verifyPurchase(String purchaseToken, String productId) async {
    state = state.copyWith(isLoading: true, errorMessage: null, successMessage: null);

    try {
      final client = _ref.read(apiClientProvider);
      
      final response = await client.dio.post(
        '/api/v1/subscriptions/verify',
        data: {
          'purchase_token': purchaseToken,
          'product_id': productId,
        },
      );

      if (response.statusCode == 200 || response.statusCode == 201) {
        // Update user state locally
        _ref.read(currentUserTierProvider.notifier).state = 'premium';
        
        state = state.copyWith(
          isLoading: false,
          isPremium: true,
          successMessage: 'PREMIUM STATUS SUCCESSFULLY ACTIVATED!',
        );
      }
    } on DioException catch (e) {
      String msg = 'Verification failed.';
      if (e.response?.statusCode == 402) {
        msg = 'INVALID OR EXPIRED RECEIPT STATE (402).';
      } else if (e.response?.statusCode == 409) {
        msg = 'DUPLICATE RECEIPT PROCESSING: TOKEN ALREADY USED (409).';
      } else if (e.response?.statusCode == 503) {
        msg = 'GOOGLE PLAY VERIFICATION SERVICES TEMPORARILY UNAVAILABLE (503).';
      } else if (e.response?.data != null && e.response?.data is Map) {
        final Map<String, dynamic> body = e.response!.data as Map<String, dynamic>;
        if (body['error'] != null && body['error']['message'] != null) {
          msg = body['error']['message'].toString();
        }
      }
      
      state = state.copyWith(
        isLoading: false,
        errorMessage: msg,
      );
    } catch (e) {
      state = state.copyWith(
        isLoading: false,
        errorMessage: 'An unexpected error occurred: $e',
      );
    }
  }

  void devForcePremium() {
    _ref.read(currentUserTierProvider.notifier).state = 'premium';
    state = state.copyWith(isPremium: true, successMessage: 'DEV MODE: PREMIUM GRANTED.');
  }

  void devReset() {
    _ref.read(currentUserTierProvider.notifier).state = 'free';
    state = const SubscriptionState();
  }
}
