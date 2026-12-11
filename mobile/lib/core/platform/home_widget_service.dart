import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';

/// Lightweight MethodChannel bridge pushing compact, debounced JSON snapshots
/// to the native Android `ConduitWidgetProvider` (`dev.conduit/home_widget`).
class HomeWidgetService {
  HomeWidgetService({MethodChannel? channel})
      : _channel = channel ?? const MethodChannel(channelName);

  static const String channelName = 'dev.conduit/home_widget';

  final MethodChannel _channel;
  Timer? _debounce;
  String? _lastJson;

  /// Pushes the very first snapshot (or any snapshot with `immediate: true`,
  /// such as the first real gateway `HostSummary`) immediately at 0ms so home
  /// widgets update before the user backgrounds the app; subsequent rapid
  /// updates are debounced by 500ms while skipping identical payloads.
  void scheduleUpdate(
    Map<String, dynamic> snapshot, {
    bool immediate = false,
  }) {
    final encoded = jsonEncode(snapshot);
    if (encoded == _lastJson) return;
    if (immediate || _lastJson == null) {
      _debounce?.cancel();
      _debounce = null;
      _lastJson = encoded;
      unawaited(pushNow(encoded));
      return;
    }
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 500), () {
      _lastJson = encoded;
      unawaited(pushNow(encoded));
    });
  }

  /// Pushes [encodedJson] immediately over the MethodChannel (best-effort).
  Future<void> pushNow(String encodedJson) async {
    try {
      await _channel.invokeMethod<void>('updateSnapshot', {
        'snapshot_json': encodedJson,
      });
    } catch (_) {
      // Ignore MissingPluginException in widget tests / non-Android platforms.
    }
  }

  void dispose() {
    _debounce?.cancel();
    _debounce = null;
  }
}
