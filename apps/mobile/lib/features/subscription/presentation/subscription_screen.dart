// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'subscription_notifier.dart';
import '../../../core/network/providers.dart';
import '../../../ui_kit/skewed_button.dart';
import '../../../ui_kit/glass_card.dart';
import '../../../ui_kit/glow_badge.dart';
import '../../../ui_kit/technical_grid_background.dart';
import '../../../core/theme/overtake_colors.dart';
import '../../../core/theme/overtake_typography.dart';
import '../../../core/theme/overtake_effects.dart';

class SubscriptionScreen extends ConsumerWidget {
  const SubscriptionScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final String tier = ref.watch(currentUserTierProvider);
    final SubscriptionState state = ref.watch(subscriptionProvider);
    final isPremium = tier == 'premium';

    return Scaffold(
      appBar: AppBar(
        title: const Text('OVERTAKE PREMIUM'),
      ),
      body: TechnicalGridBackground(
        showBlueprint: true,
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Current tier status
              GlassCard(
                child: Column(
                  children: [
                    Text(
                      'YOUR CURRENT LEVEL',
                      style: OvertakeTypography.labelTelemetry(fontSize: 10),
                    ),
                    const SizedBox(height: 8),
                    if (isPremium) ...[
                      const VerifiedBadge(),
                      const SizedBox(height: 8),
                      Text(
                        'UNLIMITED SPEED ACCESS',
                        style: OvertakeTypography.headlineSpeed(
                          fontSize: 20,
                          color: OvertakeColors.secondaryContainer,
                        ),
                      ),
                    ] else ...[
                      Text(
                        'FREE ACCESS (5 TRIPS / DAY)',
                        style: OvertakeTypography.headlineSpeed(
                          fontSize: 20,
                          color: OvertakeColors.primary,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const SizedBox(height: 24),

              // Premium features details
              Expanded(
                child: SingleChildScrollView(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'PREMIUM PERKS',
                        style: OvertakeTypography.labelTelemetry(fontSize: 12, fontWeight: FontWeight.bold),
                      ),
                      const SizedBox(height: 12),
                      _buildPerkItem(Icons.speed, 'UNLIMITED RECORDINGS', 'No 5-trip daily limit. Run as much as you want.'),
                      _buildPerkItem(Icons.verified, 'VERIFIED DRIVER BADGE', 'Displays verified icon next to your name.'),
                      _buildPerkItem(Icons.people, 'CRUISE TOGETHER', 'Real-time group rides with location synchronizations.'),
                      _buildPerkItem(Icons.map, 'UNLIMITED COMMUNITY CREATIONS', 'Create carmeets and street racing events without restrictions.'),
                    ],
                  ),
                ),
              ),

              // Status messages
              if (state.errorMessage != null) ...[
                Text(
                  state.errorMessage!,
                  style: OvertakeTypography.bodyDefault(fontSize: 12, color: OvertakeColors.primaryContainer),
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 12),
              ],
              if (state.successMessage != null) ...[
                Text(
                  state.successMessage!,
                  style: OvertakeTypography.bodyDefault(fontSize: 12, color: OvertakeColors.secondaryContainer),
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 12),
              ],

              // Purchase buttons
              if (state.isLoading) ...[
                const Center(child: CircularProgressIndicator(color: OvertakeColors.primaryContainer)),
              ] else ...[
                if (!isPremium) ...[
                  SkewedButton(
                    text: 'Unlock Premium',
                    onPressed: () {
                      // Trigger a mock purchase token verification
                      ref.read(subscriptionProvider.notifier).verifyPurchase(
                            'mock_token_success_${DateTime.now().millisecondsSinceEpoch}',
                            'premium_monthly',
                          );
                    },
                  ),
                  const SizedBox(height: 12),
                ],
                
                // Dev options
                Row(
                  children: [
                    Expanded(
                      child: SkewedButton(
                        text: isPremium ? 'Dev Demote' : 'Dev Grant',
                        isSecondary: true,
                        onPressed: () {
                          if (isPremium) {
                            ref.read(subscriptionProvider.notifier).devReset();
                          } else {
                            ref.read(subscriptionProvider.notifier).devForcePremium();
                          }
                        },
                      ),
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildPerkItem(IconData icon, String title, String subtitle) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 16.0),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, color: OvertakeColors.secondaryContainer, size: 24),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: OvertakeTypography.bodyDefault(fontWeight: FontWeight.bold, fontSize: 14),
                ),
                const SizedBox(height: 4),
                Text(
                  subtitle,
                  style: OvertakeTypography.bodyDefault(fontSize: 12, color: OvertakeColors.onSurfaceVariant),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
