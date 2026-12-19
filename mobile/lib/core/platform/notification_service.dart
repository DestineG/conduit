import 'dart:convert';

import 'package:flutter/services.dart';

/// User-configurable notification preferences persisted in `SharedPreferences`.
class NotificationSettings {
  const NotificationSettings({
    this.enabled = false,
    this.onTaskComplete = true,
    this.onApprovalRequired = true,
    this.onError = true,
    this.sound = true,
    this.vibrate = true,
  });

  final bool enabled;
  final bool onTaskComplete;
  final bool onApprovalRequired;
  final bool onError;
  final bool sound;
  final bool vibrate;

  NotificationSettings copyWith({
    bool? enabled,
    bool? onTaskComplete,
    bool? onApprovalRequired,
    bool? onError,
    bool? sound,
    bool? vibrate,
  }) {
    return NotificationSettings(
      enabled: enabled ?? this.enabled,
      onTaskComplete: onTaskComplete ?? this.onTaskComplete,
      onApprovalRequired: onApprovalRequired ?? this.onApprovalRequired,
      onError: onError ?? this.onError,
      sound: sound ?? this.sound,
      vibrate: vibrate ?? this.vibrate,
    );
  }

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'onTaskComplete': onTaskComplete,
    'onApprovalRequired': onApprovalRequired,
    'onError': onError,
    'sound': sound,
    'vibrate': vibrate,
  };

  static NotificationSettings fromJsonString(String? raw) {
    if (raw == null || raw.trim().isEmpty) return const NotificationSettings();
    try {
      final m = jsonDecode(raw);
      if (m is! Map<String, dynamic>) return const NotificationSettings();
      return NotificationSettings(
        enabled: m['enabled'] == true,
        onTaskComplete: m['onTaskComplete'] != false,
        onApprovalRequired: m['onApprovalRequired'] != false,
        onError: m['onError'] != false,
        sound: m['sound'] != false,
        vibrate: m['vibrate'] != false,
      );
    } catch (_) {
      return const NotificationSettings();
    }
  }
}

/// Lightweight Android native notification bridge (`dev.conduit/notifications`)
/// using platform `NotificationManager` with zero third-party notification plugins.
class NotificationService {
  NotificationService({MethodChannel? channel})
    : _channel = channel ?? const MethodChannel(channelName);

  static const String channelName = 'dev.conduit/notifications';
  static const String channelApprovals = 'conduit_approvals';
  static const String channelTasks = 'conduit_tasks_v2';

  final MethodChannel _channel;

  /// Requests Android 13+ `POST_NOTIFICATIONS` runtime permission.
  /// Returns `true` if granted or on older Android versions.
  Future<bool> requestPermission() async {
    try {
      final granted = await _channel.invokeMethod<bool>('requestPermission');
      return granted ?? false;
    } catch (_) {
      return false;
    }
  }

  Future<bool> setBackgroundKeepAlive(bool enabled) async {
    try {
      return await _channel.invokeMethod<bool>('setBackgroundKeepAlive', {
            'enabled': enabled,
          }) ??
          false;
    } on PlatformException {
      return false;
    } on MissingPluginException {
      return false;
    }
  }

  Future<bool> openBatteryOptimizationSettings() async {
    try {
      return await _channel.invokeMethod<bool>(
            'openBatteryOptimizationSettings',
          ) ??
          false;
    } on PlatformException {
      return false;
    } on MissingPluginException {
      return false;
    }
  }

  Future<void> openNotificationSettings() async {
    try {
      await _channel.invokeMethod<void>('openNotificationSettings');
    } on PlatformException {
      // The settings page also includes manual recovery directions.
    } on MissingPluginException {
      // No Android settings available.
    }
  }

  Future<String> permissionStatus() async {
    try {
      return await _channel.invokeMethod<String>('permissionStatus') ??
          'unknown';
    } catch (_) {
      return 'unknown';
    }
  }

  Future<void> cancelNotification(String tag) async {
    try {
      await _channel.invokeMethod<void>('cancelNotification', {'tag': tag});
    } on PlatformException {
      // A dismissal can race Android shutdown.
    } on MissingPluginException {
      // Non-Android platform.
    }
  }

  Future<void> showNotification({
    required String hostId,
    required String notificationId,
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    String? channelId,
    bool sound = true,
    bool vibrate = true,
  }) async {
    try {
      await _channel.invokeMethod<void>('showNotification', {
        'host_id': hostId,
        'notification_id': notificationId,
        'session_id': sessionId,
        'title': title,
        'body': body,
        'channel_id':
            channelId ?? (highPriority ? channelApprovals : channelTasks),
        'high_priority': highPriority,
        'sound': sound,
        'vibrate': vibrate,
      });
    } on MissingPluginException {
      throw StateError('系统通知不可用');
    }
  }
}
