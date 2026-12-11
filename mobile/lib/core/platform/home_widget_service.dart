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
  String? _pendingJson;

  /// Pushes the very first snapshot (or any snapshot with `immediate: true`,
  /// such as the first real gateway `HostSummary`) immediately at 0ms so home
  /// widgets update before the user backgrounds the app; subsequent rapid
  /// updates are debounced by 500ms while skipping identical payloads.
  void scheduleUpdate(
    Map<String, dynamic> snapshot, {
    bool immediate = false,
  }) {
    final encoded = jsonEncode(snapshot);
    if (encoded == _lastJson && _pendingJson == null) return;
    if (immediate || _lastJson == null) {
      _debounce?.cancel();
      _debounce = null;
      _pendingJson = null;
      _lastJson = encoded;
      unawaited(pushNow(encoded));
      return;
    }
    _pendingJson = encoded;
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 500), () {
      final toPush = _pendingJson;
      _debounce = null;
      _pendingJson = null;
      if (toPush == null || toPush == _lastJson) return;
      _lastJson = toPush;
      unawaited(pushNow(toPush));
    });
  }

  /// Immediately flushes any pending debounced snapshot (0ms), typically
  /// invoked when the app transitions to background.
  Future<void> flushPending() async {
    final toPush = _pendingJson;
    _debounce?.cancel();
    _debounce = null;
    _pendingJson = null;
    if (toPush == null || toPush == _lastJson) return;
    _lastJson = toPush;
    await pushNow(toPush);
  }

  /// Syncs native Android widget background-sync configuration into
  /// `conduit_widget_prefs`.
  Future<void> syncNativeConfig({
    required String hostId,
    required String hostName,
    required String deviceId,
    String? widgetSecretB64,
    bool clearSecret = false,
    required List<String> endpoints,
    required int clockOffsetMs,
    required bool notificationsEnabled,
    required bool keepAliveEnabled,
  }) async {
    final payload = <String, dynamic>{
      'host_id': hostId,
      'host_name': hostName,
      'device_id': deviceId,
      'endpoints_json': jsonEncode(endpoints),
      'clock_offset_ms': clockOffsetMs,
      'notifications_enabled': notificationsEnabled,
      'keep_alive_enabled': keepAliveEnabled,
    };
    if (clearSecret) {
      payload['widget_secret_b64'] = '';
    } else if (widgetSecretB64 != null && widgetSecretB64.isNotEmpty) {
      payload['widget_secret_b64'] = widgetSecretB64;
    }
    try {
      await _channel.invokeMethod<void>('updateConfig', payload);
    } catch (_) {
      // Ignore MissingPluginException in widget tests / non-Android platforms.
    }
  }

  /// Notifies the native Android layer whether the Flutter UI is currently in
  /// the foreground so background sync services yield to E2EE WebSocket.
  Future<void> setAppInForeground(bool inForeground) async {
    try {
      await _channel.invokeMethod<void>('setAppInForeground', {
        'in_foreground': inForeground,
      });
    } catch (_) {
      // Ignore MissingPluginException in widget tests / non-Android platforms.
    }
  }

  /// Marks notification IDs already received in Flutter as seen by the native
  /// background poller so they are never re-fired after backgrounding.
  /// When [forceInit] is true, initializes the native seen baseline even if
  /// [notifIds] is empty so the very first future background notification fires.
  Future<void> markNotificationsSeen(
    List<String> notifIds, {
    bool forceInit = false,
  }) async {
    final clean = notifIds.where((id) => id.trim().isNotEmpty).toList();
    if (!forceInit && clean.isEmpty) return;
    try {
      await _channel.invokeMethod<void>('markNotificationsSeen', {
        'notif_ids': clean,
      });
    } catch (_) {
      // Ignore MissingPluginException in widget tests / non-Android platforms.
    }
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
    _pendingJson = null;
  }
}
