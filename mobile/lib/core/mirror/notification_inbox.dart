import 'package:shared_preferences/shared_preferences.dart';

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
    this.hostIdGetter,
    this.isCurrent,
  }) : _getConn = connectionGetter,
       _notificationsEnabled = notificationsEnabledGetter,
       _notificationService = notificationService ?? NotificationService();

  final ConduitConnection? Function() _getConn;
  final bool Function() _notificationsEnabled;
  final NotificationService _notificationService;

  final String Function()? hostIdGetter;
  final bool Function(HostNotification)? isCurrent;
  String get _host => hostIdGetter?.call() ?? '';
  final _acked = <String>{};
  final _inFlight = <String>{};
  SharedPreferences? _prefs;
  static const _key = 'conduit.delivered.v1';
  static const _limit = 512;
  Future<void> load() async {
    try {
      _prefs = await SharedPreferences.getInstance();
      _deliveredIds.addAll(_prefs?.getStringList(_key) ?? const []);
    } catch (_) {}
  }

  void _cancel(String id) {
    final tag = '$_host|$id';
    _acked.add(tag);
    if (_acked.length > _limit) _acked.remove(_acked.first);
    unawaited(_notificationService.cancelNotification(tag));
  }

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

  void leaveSession(String sessionId) {
    if (_foregroundSessionId == sessionId) _foregroundSessionId = null;
  }

  void setForegroundSessionId(String? sessionId) {
    _foregroundSessionId = sessionId;
    if (_appInForeground && sessionId != null && sessionId.isNotEmpty) {
      final hasUnread = _notifications.values.any(
        (n) => !n.acked && n.sessionId == sessionId,
      );
      if (hasUnread) {
        unawaited(ackAllForSession(sessionId));
      }
    }
  }

  void setAppInForeground(bool inForeground) {
    _appInForeground = inForeground;
    if (inForeground) setForegroundSessionId(_foregroundSessionId);
  }

  /// Seeds unread notifications from `DirectorySnapshot` without blasting
  /// historical banners on cold start.
  void applySnapshot(List<HostNotification> unread) {
    final incoming = {
      for (final n in unread)
        if (!n.acked) n.notifId,
    };
    for (final old in _notifications.values) {
      if (!old.acked && !incoming.contains(old.notifId)) _cancel(old.notifId);
    }
    _notifications.clear();
    for (final n in unread) {
      if (n.notifId.isEmpty ||
          n.acked ||
          _acked.contains('$_host|${n.notifId}')) {
        continue;
      }
      _notifications[n.notifId] = n.deepCopy();
      final age = DateTime.now().millisecondsSinceEpoch - n.createdAtMs.toInt();
      final recentDone =
          n.kind == NotificationKind.NOTIFICATION_KIND_TURN_DONE &&
          age >= 0 &&
          age <= const Duration(minutes: 10).inMilliseconds;
      if (recentDone || (_attention(n) && (isCurrent?.call(n) ?? true))) {
        _deliver(n);
      }
    }
    _notify();
  }

  bool _attention(HostNotification n) =>
      n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_APPROVAL ||
      n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT;

  void applyNotification(HostNotification notif) {
    if (notif.notifId.isEmpty || _acked.contains('$_host|${notif.notifId}')) {
      return;
    }
    _notifications[notif.notifId] = notif.deepCopy();
    if (notif.acked) {
      _cancel(notif.notifId);
    } else {
      _deliver(notif);
    }
    _notify();
  }

  void _deliver(HostNotification n) {
    if (_appInForeground && _foregroundSessionId == n.sessionId) {
      unawaited(ackNotification(n.notifId, sessionId: n.sessionId));
      return;
    }
    final tag = '$_host|${n.notifId}';
    if (!_notificationsEnabled() ||
        _deliveredIds.contains(tag) ||
        !_inFlight.add(tag)) {
      return;
    }
    unawaited(_post(n, _host, tag));
  }

  Future<void> _post(HostNotification n, String host, String tag) async {
    try {
      final input = n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT;
      await _notificationService.showNotification(
        hostId: host,
        notificationId: n.notifId,
        sessionId: n.sessionId,
        title: input
            ? 'Conduit 提醒'
            : (n.title.isEmpty ? 'Conduit 提醒' : n.title),
        body: input ? '有问题待选择' : n.body,
        highPriority:
            n.highPriority ||
            _attention(n) ||
            n.kind == NotificationKind.NOTIFICATION_KIND_QUOTA_EXHAUSTED,
      );
      if (_acked.contains(tag)) {
        await _notificationService.cancelNotification(tag);
      }
      _deliveredIds.add(tag);
      while (_deliveredIds.length > _limit) {
        _deliveredIds.remove(_deliveredIds.first);
      }
      await _prefs?.setStringList(_key, _deliveredIds.toList());
    } catch (_) {
      // Leave failed deliveries eligible for the next reconciliation.
    } finally {
      _inFlight.remove(tag);
    }
  }

  /// Processes cross-device `NotificationAckedEvent` broadcast.
  void applyAcked(NotificationAckedEvent ev) {
    var changed = false;
    if (ev.ackedAllForSession && ev.sessionId.isNotEmpty) {
      for (final n in _notifications.values) {
        if (n.sessionId == ev.sessionId && !n.acked) {
          _cancel(n.notifId);
          n.acked = true;
          changed = true;
        }
      }
    } else if (ev.notifId.isNotEmpty) {
      _cancel(ev.notifId);
      final n = _notifications[ev.notifId];
      if (n != null && !n.acked) {
        n.acked = true;
        changed = true;
      }
    }
    if (changed) _notify();
  }

  Future<void> ackNotification(String notifId, {String sessionId = ''}) async {
    final existing = _notifications[notifId];
    if (existing != null && !existing.acked) {
      _cancel(notifId);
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
        _cancel(n.notifId);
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
    _foregroundSessionId = null;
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
