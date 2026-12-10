import 'dart:async';

import 'package:flutter/services.dart';

/// Receives `conduit://pair?...` deep links delivered via Android Intent
/// (ADB `am start` or browser handoff) without heavy third-party native plugins.
class DeepLinkService {
  static const MethodChannel _methodChannel =
      MethodChannel('dev.conduit/deep_links');
  static const EventChannel _eventChannel =
      EventChannel('dev.conduit/deep_link_events');

  final StreamController<String> _controller =
      StreamController<String>.broadcast();
  StreamSubscription<dynamic>? _sub;
  bool _started = false;

  Stream<String> get links => _controller.stream;

  Future<void> start() async {
    if (_started) return;
    _started = true;

    try {
      final initial =
          await _methodChannel.invokeMethod<String>('getInitialLink');
      if (initial != null && initial.isNotEmpty) {
        _controller.add(initial);
      }
    } on MissingPluginException {
      // Running in widget tests or non-Android platform.
    } catch (_) {
      // Ignore platform errors safely.
    }

    try {
      _sub = _eventChannel.receiveBroadcastStream().listen(
        (dynamic event) {
          if (event is String && event.isNotEmpty) {
            _controller.add(event);
          }
        },
        onError: (_) {},
      );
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
