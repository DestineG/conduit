import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../gen/proto/conduit/v3/session.pb.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../link/conduit_connection.dart';
import '../platform/notification_service.dart';

final _email = RegExp(r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b');
final _diagnostic = RegExp(
  r'exception|error\b|stack\s*trace|traceback|panic:|#\d+\s+|(?:^|\s)at\s+\S+\s*\(|\.dart:\d+|异常堆栈'
  r'|\bhttp\b|\b[45]\d{2}\b|://|www\.|[a-z]:[\\/]|\\\\|(?:^|[\s:=(])/\S+',
  caseSensitive: false,
);

String lockScreenText(String value, String fallback) {
  if (_diagnostic.hasMatch(value)) return fallback;
  final line = value.split(RegExp(r'[\r\n]')).first.trim();
  return line.isEmpty ? fallback : line.replaceAll(_email, '[邮箱已隐藏]');
}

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
  // Store routing metadata only. Neither question nor banner text is persisted.
  final _inFlight = <String, HostNotification>{};
  final _active = <String, HostNotification>{};
  // Posted objects keep their sequence across the asynchronous OS call.
  // Restored alerts predate every attach in this process (sequence zero).
  final _arrival = Expando<int>();
  int _watermark = 0;
  int get alertWatermark => _watermark;
  static const _activeKey = 'conduit.activeNotifications.v1.';

  void _restoreActive() {
    final prefs = _prefs!;
    for (final key in prefs.getKeys().where((k) => k.startsWith(_activeKey))) {
      final host = key.substring(_activeKey.length);
      for (final record in prefs.getStringList(key) ?? const <String>[]) {
        try {
          final data = jsonDecode(record) as Map;
          final n = HostNotification(
            notifId: data['id'] as String,
            sessionId: data['sid'] as String,
            kind: NotificationKind.valueOf(data['kind'] as int),
            collapseKey: data['key'] as String,
          );
          final tag = '$host|${n.notifId}';
          if (data['tag'] == tag) _active[tag] = n;
        } catch (_) {
          // Ignore a malformed local record without dropping other hosts.
        }
      }
    }
  }

  Future<void> _saveActive(String host) async {
    final records = <String>[
      for (final entry in _active.entries)
        if (entry.key == '$host|${entry.value.notifId}')
          jsonEncode({
            'tag': entry.key,
            'id': entry.value.notifId,
            'sid': entry.value.sessionId,
            'kind': entry.value.kind.value,
            'key': entry.value.collapseKey,
          }),
    ];
    try {
      await _prefs?.setStringList('$_activeKey$host', records);
    } catch (_) {
      // In-memory reconciliation still works when storage is unavailable.
    }
  }

  Iterable<HostNotification> get _posted sync* {
    for (final entry in {..._active, ..._inFlight}.entries) {
      if (entry.key == '$_host|${entry.value.notifId}') yield entry.value;
    }
  }

  List<HostNotification> _postedFor(String sid, int? throughArrival) => _posted
      .where(
        (n) =>
            n.sessionId == sid &&
            (throughArrival == null || (_arrival[n] ?? 0) <= throughArrival),
      )
      .toList();

  /// Only an authoritative count, complete request set or explicit ACK can
  /// resolve an alert. The unread window is bounded and may omit active IDs.
  void reconcileSession(
    String sessionId, {
    int? inputCount,
    int? approvalCount,
    Set<String>? inputIds,
    Set<String>? approvalIds,
    int? throughArrival,
    bool removed = false,
  }) {
    var changed = false;
    for (final n in _postedFor(sessionId, throughArrival)) {
      final input = n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT;
      final count = input ? inputCount : approvalCount;
      final ids = input ? inputIds : approvalIds;
      final prefix = input ? 'input:' : 'approval:';
      final key = n.collapseKey;
      final request = key.startsWith(prefix)
          ? key.substring(prefix.length)
          : '';
      final resolved =
          ids != null &&
          (ids.isEmpty ||
              (request.isNotEmpty &&
                  !ids.contains(request) &&
                  !ids.any((id) => request == '$sessionId:$id')));
      if (removed || (_attention(n) && (count == 0 || resolved))) {
        _cancel(n.notifId);
        _notifications.remove(n.notifId);
        changed = true;
      }
    }
    if (changed) _notify();
  }

  void resolveInputs(String sid, Set<String> resolved) {
    if (resolved.isEmpty) return;
    final keys = {
      for (final id in resolved)
        if (id.isNotEmpty) ...['input:$id', 'input:$sid:$id'],
    };
    var changed = false;
    for (final n in _postedFor(sid, null)) {
      if (n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT &&
          keys.contains(n.collapseKey)) {
        _cancel(n.notifId);
        _notifications.remove(n.notifId);
        changed = true;
      }
    }
    if (changed) _notify();
  }

  void resolveApproval(String sid, String id, {int? throughArrival}) {
    if (id.isEmpty) return;
    for (final n in _postedFor(sid, throughArrival)) {
      if (n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_APPROVAL &&
          n.collapseKey == 'approval:$id') {
        _cancel(n.notifId);
        _notifications.remove(n.notifId);
        _notify();
      }
    }
  }

  // Only an archive-inclusive directory can prove deletion by absence.
  // Patches and the bounded notification window are never complete.
  void reconcileRows(
    Iterable<SessionRow> rows, {
    bool completeDirectory = false,
  }) {
    final byId = {for (final row in rows) row.sessionId: row};
    for (final sid in _posted.map((n) => n.sessionId).toSet()) {
      final row = byId[sid];
      if (row == null && completeDirectory && sid.isNotEmpty) {
        reconcileSession(sid, removed: true);
      } else if (row != null) {
        reconcileSession(
          sid,
          inputCount: row.pendingInputCount,
          approvalCount: row.pendingApprovalCount,
        );
      }
    }
  }

  void _cancelSession(String sid) {
    final ids = <String>{
      for (final n in [..._posted, ..._notifications.values])
        if (n.sessionId == sid && !n.acked) n.notifId,
    };
    for (final id in ids) {
      _cancel(id);
    }
  }

  SharedPreferences? _prefs;
  static const _key = 'conduit.delivered.v1';
  static const _limit = 512;
  Future<void> load() async {
    try {
      _prefs = await SharedPreferences.getInstance();
      _restoreActive();
      _deliveredIds.addAll(_prefs?.getStringList(_key) ?? const []);
    } catch (_) {}
  }

  void _cancel(String id) {
    final tag = '$_host|$id';
    if (_active.remove(tag) != null) unawaited(_saveActive(_host));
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

  void leaveSession(String sessionId) {
    if (_foregroundSessionId == sessionId) _foregroundSessionId = null;
  }

  void setForegroundSessionId(String? sessionId) {
    _foregroundSessionId = sessionId;
    if (_appInForeground && sessionId != null && sessionId.isNotEmpty) {
      final hasUnread = _notifications.values.any(
        (n) => !n.acked && n.sessionId == sessionId,
      );
      if (hasUnread || _posted.any((n) => n.sessionId == sessionId)) {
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
  HostNotification _display(HostNotification n) {
    final copy = n.deepCopy();
    if (n.kind == NotificationKind.NOTIFICATION_KIND_DESKTOP_AUTH_REQUIRED) {
      copy.title = '需要桌面端登录';
      copy.body = '请在桌面端登录';
    }
    return copy;
  }

  void applySnapshot(List<HostNotification> unread) {
    _notifications.clear();
    for (final n in unread) {
      if (n.acked && n.notifId.isNotEmpty) _cancel(n.notifId);
      if (n.notifId.isEmpty ||
          n.acked ||
          _acked.contains('$_host|${n.notifId}')) {
        continue;
      }
      _notifications[n.notifId] = _display(n);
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
    _notifications[notif.notifId] = _display(notif);
    if (notif.acked) {
      _cancel(notif.notifId);
    } else {
      _deliver(_notifications[notif.notifId]!);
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
        _active.containsKey(tag) ||
        _inFlight.containsKey(tag)) {
      return;
    }
    _arrival[n] = ++_watermark;
    _inFlight[tag] = n;
    unawaited(_post(n, _host, tag));
  }

  Future<void> _post(HostNotification n, String host, String tag) async {
    try {
      final input = n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT;
      final failed = n.kind == NotificationKind.NOTIFICATION_KIND_TURN_ERROR;
      await _notificationService.showNotification(
        hostId: host,
        notificationId: n.notifId,
        sessionId: n.sessionId,
        title: input || failed
            ? 'Conduit 提醒'
            : lockScreenText(n.title, 'Conduit 提醒'),
        body: input
            ? '有问题待选择'
            : failed
            ? '请求异常，请打开应用查看详情'
            : lockScreenText(n.body, '打开 Conduit 查看详情'),
        channelId: n.kind == NotificationKind.NOTIFICATION_KIND_TURN_DONE
            ? NotificationService.channelTasks
            : null,
        highPriority:
            n.kind == NotificationKind.NOTIFICATION_KIND_TURN_DONE ||
            n.highPriority ||
            _attention(n) ||
            n.kind == NotificationKind.NOTIFICATION_KIND_QUOTA_EXHAUSTED,
      );
      if (_acked.contains(tag)) {
        await _notificationService.cancelNotification(tag);
      } else {
        _active[tag] = n;
        await _saveActive(host);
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
      _cancelSession(ev.sessionId);
      for (final n in _notifications.values) {
        if (n.sessionId == ev.sessionId && !n.acked) {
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
    _cancelSession(sessionId);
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

  void clear({bool preserveForeground = false}) {
    _notifications.clear();
    if (!preserveForeground) _foregroundSessionId = null;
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
