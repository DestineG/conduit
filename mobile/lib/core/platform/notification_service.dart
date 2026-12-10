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
  static const String channelTasks = 'conduit_tasks';

  final MethodChannel _channel;

  /// Requests Android 13+ `POST_NOTIFICATIONS` runtime permission.
  /// Returns `true` if granted or on older Android versions / test environments.
  Future<bool> requestPermission() async {
    try {
      final granted = await _channel.invokeMethod<bool>('requestPermission');
      return granted ?? true;
    } catch (_) {
      return true;
    }
  }

  /// Displays a native system notification that deep-links to `conduit://session/<id>`.
  Future<void> showNotification({
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    bool sound = true,
    bool vibrate = true,
  }) async {
    try {
      await _channel.invokeMethod<void>('showNotification', {
        'session_id': sessionId,
        'title': title,
        'body': body,
        'channel_id': highPriority ? channelApprovals : channelTasks,
        'high_priority': highPriority,
        'sound': sound,
        'vibrate': vibrate,
      });
    } catch (_) {
      // Ignore MissingPluginException in widget tests / non-Android platforms.
    }
  }
}
