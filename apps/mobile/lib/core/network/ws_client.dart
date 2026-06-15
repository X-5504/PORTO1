// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

import 'dart:async';
import 'dart:convert';
import 'package:web_socket_channel/io.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

class CruiseWsClient {
  final String baseUrl;
  WebSocketChannel? _channel;
  StreamController<Map<String, dynamic>>? _streamController;
  StreamSubscription<dynamic>? _subscription;

  CruiseWsClient({this.baseUrl = 'ws://localhost:8080'});

  Stream<Map<String, dynamic>> get stream {
    if (_streamController == null) {
      _streamController = StreamController<Map<String, dynamic>>.broadcast();
    }
    return _streamController!.stream;
  }

  bool get isConnected => _channel != null;

  void connect(String groupId, String token) {
    disconnect(); // Close existing connection if any

    final String url = '$baseUrl/api/v1/cruise/$groupId';
    
    // Using IOWebSocketChannel to support custom headers on mobile/VM platforms
    _channel = IOWebSocketChannel.connect(
      Uri.parse(url),
      headers: {
        'Authorization': 'Bearer $token',
      },
    );

    _streamController ??= StreamController<Map<String, dynamic>>.broadcast();

    _subscription = _channel!.stream.listen(
      (dynamic event) {
        try {
          final Map<String, dynamic> data = jsonDecode(event.toString()) as Map<String, dynamic>;
          _streamController?.add(data);
        } catch (_) {
          // Discard malformed frames
        }
      },
      onError: (dynamic error) {
        _streamController?.addError(error);
        disconnect();
      },
      onDone: () {
        disconnect();
      },
    );
  }

  void sendLocation({
    required String userId,
    required String groupId,
    required double lat,
    required double lng,
    required double speedKmh,
    required double headingDeg,
  }) {
    if (_channel == null) return;

    final Map<String, dynamic> frame = {
      'group_id': groupId,
      'user_id': userId,
      'lat': lat.toStringAsFixed(6),
      'lng': lng.toStringAsFixed(6),
      'speed_kmh': speedKmh.toStringAsFixed(2),
      'heading_deg': headingDeg.toStringAsFixed(2),
      'ts': DateTime.now().millisecondsSinceEpoch,
    };

    _channel!.sink.add(jsonEncode(frame));
  }

  void disconnect() {
    _subscription?.cancel();
    _subscription = null;
    _channel?.sink.close();
    _channel = null;
  }
}
