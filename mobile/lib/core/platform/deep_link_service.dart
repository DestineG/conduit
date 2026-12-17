import 'dart:async';

import 'package:flutter/services.dart';

/// Receives pairing and session links through the Android intent bridge.
/// Session links are navigation requests only. They never select a host.
class DeepLinkService {
  /// Uri.pathSegments already decodes each segment. A leftover percent sign
  /// would permit another decoder to change the target.
  static ({String sessionId, String? hostId})? parseSession(String raw) {
    // Check the raw path first, since Uri normalizes dot segments.
    if (!RegExp(r'^conduit://session/[^/?#]+(?:\?host=[^&#]+)?$')
        .hasMatch(raw)) {
      return null;
    }
    try {
      final uri = Uri.parse(raw);
      final parts = uri.pathSegments;
      if (parts.length != 1) return null;
      final sid = parts.single;
      if (!RegExp(r'^[a-zA-Z0-9_:@.-]{1,256}$').hasMatch(sid) ||
          sid == '.' ||
          sid == '..') {
        return null;
      }
      return (sessionId: sid, hostId: uri.queryParameters['host']);
    } on FormatException {
      return null;
    }
  }

  static const MethodChannel _methodChannel = MethodChannel(
    'dev.conduit/deep_links',
  );
  static const EventChannel _eventChannel = EventChannel(
    'dev.conduit/deep_link_events',
  );

  final StreamController<String> _controller =
      StreamController<String>.broadcast();
  StreamSubscription<dynamic>? _sub;
  bool _started = false;

  Stream<String> get links => _controller.stream;

  Future<void> start() async {
    if (_started) return;
    _started = true;

    try {
      final initial = await _methodChannel.invokeMethod<String>(
        'getInitialLink',
      );
      if (initial != null && initial.isNotEmpty) {
        _controller.add(initial);
      }
    } on MissingPluginException {
      // Running in widget tests or non-Android platform.
    } catch (_) {
      // Ignore platform errors safely.
    }

    try {
      _sub = _eventChannel.receiveBroadcastStream().listen((dynamic event) {
        if (event is String && event.isNotEmpty) {
          _controller.add(event);
        }
      }, onError: (_) {});
    } on MissingPluginException {
      // Ignore in tests.
    } catch (_) {
      // Ignore.
    }
  }

  Future<void> dispose() async {
    await _sub?.cancel();
    await _controller.close();
  }
}
