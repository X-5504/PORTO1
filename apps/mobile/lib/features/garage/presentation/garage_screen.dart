// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'garage_notifier.dart';
import '../domain/vehicle_model.dart';
import '../../../ui_kit/skewed_button.dart';
import '../../../ui_kit/glass_card.dart';
import '../../../ui_kit/technical_grid_background.dart';
import '../../../core/theme/overtake_colors.dart';
import '../../../core/theme/overtake_typography.dart';

class GarageScreen extends ConsumerStatefulWidget {
  const GarageScreen({super.key});

  @override
  ConsumerState<GarageScreen> createState() => _GarageScreenState();
}

class _GarageScreenState extends ConsumerState<GarageScreen> {
  final _formKey = GlobalKey<FormState>();
  final _makeController = TextEditingController();
  final _modelController = TextEditingController();
  final _yearController = TextEditingController();
  final _nicknameController = TextEditingController();

  @override
  void dispose() {
    _makeController.dispose();
    _modelController.dispose();
    _yearController.dispose();
    _nicknameController.dispose();
    super.dispose();
  }

  void _showAddVehicleDialog() {
    showDialog<void>(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          backgroundColor: OvertakeColors.surfaceContainer,
          title: Text(
            'ADD NEW VEHICLE',
            style: OvertakeTypography.headlineSpeed(fontSize: 18),
          ),
          content: Form(
            key: _formKey,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextFormField(
                    controller: _makeController,
                    decoration: const InputDecoration(
                      labelText: 'MAKE (e.g. Porsche)',
                      labelStyle: TextStyle(color: OvertakeColors.onSurfaceVariant),
                    ),
                    validator: (v) => v == null || v.isEmpty ? 'Required' : null,
                  ),
                  TextFormField(
                    controller: _modelController,
                    decoration: const InputDecoration(
                      labelText: 'MODEL (e.g. 911 GT3)',
                      labelStyle: TextStyle(color: OvertakeColors.onSurfaceVariant),
                    ),
                    validator: (v) => v == null || v.isEmpty ? 'Required' : null,
                  ),
                  TextFormField(
                    controller: _yearController,
                    decoration: const InputDecoration(
                      labelText: 'YEAR',
                      labelStyle: TextStyle(color: OvertakeColors.onSurfaceVariant),
                    ),
                    keyboardType: TextInputType.number,
                  ),
                  TextFormField(
                    controller: _nicknameController,
                    decoration: const InputDecoration(
                      labelText: 'NICKNAME',
                      labelStyle: TextStyle(color: OvertakeColors.onSurfaceVariant),
                    ),
                  ),
                ],
              ),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: Text('CANCEL', style: TextStyle(color: OvertakeColors.primary)),
            ),
            ElevatedButton(
              style: ElevatedButton.styleFrom(backgroundColor: OvertakeColors.primaryContainer),
              onPressed: () {
                if (_formKey.currentState?.validate() ?? false) {
                  ref.read(garageProvider.notifier).addVehicle(
                        make: _makeController.text,
                        model: _modelController.text,
                        year: int.tryParse(_yearController.text),
                        nickname: _nicknameController.text.isEmpty ? null : _nicknameController.text,
                      );
                  _makeController.clear();
                  _modelController.clear();
                  _yearController.clear();
                  _nicknameController.clear();
                  Navigator.of(context).pop();
                }
              },
              child: Text('ADD', style: TextStyle(color: OvertakeColors.onPrimary)),
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final garageState = ref.watch(garageProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('MY GARAGE'),
      ),
      body: TechnicalGridBackground(
        showBlueprint: true,
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Column(
            children: [
              Expanded(
                child: garageState.when(
                  data: (vehicles) {
                    if (vehicles.isEmpty) {
                      return Center(
                        child: Text(
                          'YOUR GARAGE IS EMPTY',
                          style: OvertakeTypography.headlineSpeed(
                            fontSize: 16,
                            color: OvertakeColors.onSurfaceVariant,
                          ),
                        ),
                      );
                    }
                    return ListView.builder(
                      itemCount: vehicles.length,
                      itemBuilder: (BuildContext context, int index) {
                        final vehicle = vehicles[index];
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 12),
                          child: GlassCard(
                            child: Row(
                              children: [
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment: CrossAxisAlignment.start,
                                    children: [
                                      Row(
                                        children: [
                                          Text(
                                            vehicle.displayName.toUpperCase(),
                                            style: OvertakeTypography.headlineSpeed(
                                              fontSize: 16,
                                              fontWeight: FontWeight.bold,
                                            ),
                                          ),
                                          if (vehicle.isPrimary) ...[
                                            const SizedBox(width: 8),
                                            Container(
                                              padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                                              color: OvertakeColors.secondaryContainer,
                                              child: Text(
                                                'PRIMARY',
                                                style: OvertakeTypography.labelTelemetry(
                                                  fontSize: 8,
                                                  fontWeight: FontWeight.bold,
                                                  color: OvertakeColors.onSecondary,
                                                ),
                                              ),
                                            ),
                                          ],
                                        ],
                                      ),
                                      const SizedBox(height: 4),
                                      Text(
                                        'TOP SPEED: ${vehicle.topSpeedKmh.toStringAsFixed(1)} KM/H',
                                        style: OvertakeTypography.labelTelemetry(
                                          fontSize: 12,
                                          color: OvertakeColors.primary,
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                                if (!vehicle.isPrimary)
                                  IconButton(
                                    icon: const Icon(Icons.star_border, color: OvertakeColors.onSurfaceVariant),
                                    onPressed: () {
                                      ref.read(garageProvider.notifier).setPrimary(vehicle.id);
                                    },
                                  ),
                              ],
                            ),
                          ),
                        );
                      },
                    );
                  },
                  loading: () => const Center(child: CircularProgressIndicator(color: OvertakeColors.primaryContainer)),
                  error: (err, _) => Center(child: Text('ERROR LOADING GARAGE: $err')),
                ),
              ),
              const SizedBox(height: 16),
              SizedBox(
                width: double.infinity,
                child: SkewedButton(
                  text: 'Add New Ride',
                  onPressed: _showAddVehicleDialog,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
