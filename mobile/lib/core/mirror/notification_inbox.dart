import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../link/conduit_connection.dart';
import '../platform/notification_service.dart';

/// L2 notification mirror consuming gateway-broadcast `HostNotification` and
/// `NotificationAckedEvent`. Suppresses local OS banners ONLY when the app is
/// actively in the foreground viewing that exact `sessionId`, and synchronizes
/// read state across devices via `AckNotification`.
class NotificationInbox extends ChangeNotifier {
  NotificationInbox({
    required ConduitConnection? Function() connectionGetter,
    required bool Function() notificationsEnabledGetter,
    NotificationService? notificationService,
  })  : _getConn = connectionGetter,
        _notificationsEnabled = notificationsEnabledGetter,
        _notificationService = notificationService ?? NotificationService();

  final ConduitConnection? Function() _getConn;
  final bool Function() _notificationsEnabled;
  final NotificationService _notificationService;

  final Map<String, HostNotification> _notifications = {};
  final Set<String> _deliveredIds = {};

  String? _foregroundSessionId;
  bool _appInForeground = true;
  bool _disposed = false;

  List<HostNotification> get unreadNotifications {
    final list = _notifications.values.where((n) => !n.acked).toList()
      ..sort((a, b) => b.createdAtMs.compareTo(a.createdAtMs));
    return list;
  }

  int get unreadCount => unreadNotifications.length;

  HostNotification? latestQuotaSuggestionForSession(String sessionId) {
    for (final n in unreadNotifications) {
      if (n.sessionId == sessionId && n.hasSwitchAccountSuggestion()) {
        return n;
      }
    }
    return null;
  }

  void setForegroundSessionId(String? sessionId) {
    _foregroundSessionId = sessionId;
    if (sessionId != null && sessionId.isNotEmpty) {
      final hasUnread = _notifications.values
          .any((n) => !n.acked && n.sessionId == sessionId);
      if (hasUnread) {
        unawaited(ackAllForSession(sessionId));
      }
    }
  }

  void setAppInForeground(bool inForeground) {
    _appInForeground = inForeground;
  }

  /// Seeds unread notifications from `DirectorySnapshot` without blasting
  /// historical banners on cold start.
  void applySnapshot(List<HostNotification> unread) {
    _notifications.clear();
    for (final n in unread) {
      _notifications[n.notifId] = n.deepCopy();
      _deliveredIds.add(n.notifId);
    }
    _notify();
  }

  /// Processes a live `HostNotification` delta from the gateway.
  void applyNotification(HostNotification notif) {
    if (notif.notifId.isEmpty) return;
    _notifications[notif.notifId] = notif.deepCopy();
    _notify();

    if (notif.acked || !_deliveredIds.add(notif.notifId)) return;
    final viewingSameSession = _appInForeground &&
        _foregroundSessionId != null &&
        _foregroundSessionId == notif.sessionId;
    if (viewingSameSession) {
      unawaited(ackNotification(notif.notifId, sessionId: notif.sessionId));
      return;
    }
    if (!_notificationsEnabled()) return;

    unawaited(
      _notificationService.showNotification(
        sessionId: notif.sessionId,
        title: notif.title.isNotEmpty ? notif.title : 'Conduit 提醒',
        body: notif.body,
        highPriority: notif.highPriority ||
            notif.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_APPROVAL ||
            notif.kind == NotificationKind.NOTIFICATION_KIND_QUOTA_EXHAUSTED,
      ),
    );
  }

  /// Processes cross-device `NotificationAckedEvent` broadcast.
  void applyAcked(NotificationAckedEvent ev) {
    var changed = false;
    if (ev.ackedAllForSession && ev.sessionId.isNotEmpty) {
      for (final n in _notifications.values) {
        if (n.sessionId == ev.sessionId && !n.acked) {
          n.acked = true;
          changed = true;
        }
      }
    } else if (ev.notifId.isNotEmpty) {
      final n = _notifications[ev.notifId];
      if (n != null && !n.acked) {
        n.acked = true;
        changed = true;
      }
    }
    if (changed) _notify();
  }

  Future<void> ackNotification(
    String notifId, {
    String sessionId = '',
  }) async {
    final existing = _notifications[notifId];
    if (existing != null && !existing.acked) {
      existing.acked = true;
      _notify();
    }
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    try {
      await conn.sendCommand(
        Command(
          ackNotification: AckNotificationRequest(
            notifId: notifId,
            sessionId: sessionId,
          ),
        ),
      );
    } catch (_) {}
  }

  Future<void> ackAllForSession(String sessionId) async {
    var changed = false;
    for (final n in _notifications.values) {
      if (n.sessionId == sessionId && !n.acked) {
        n.acked = true;
        changed = true;
      }
    }
    if (changed) _notify();
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    try {
      await conn.sendCommand(
        Command(
          ackNotification: AckNotificationRequest(
            sessionId: sessionId,
            ackAllForSession: true,
          ),
        ),
      );
    } catch (_) {}
  }

  void clear() {
    _notifications.clear();
    _deliveredIds.clear();
    _notify();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
