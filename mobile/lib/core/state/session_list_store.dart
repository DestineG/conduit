import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../platform/home_widget_service.dart';
import '../transport/conduit_connection.dart';
import 'connection_store.dart';
import 'control_store.dart';
import 'preferences_store.dart';

/// Host-wide session directory driven in real time by `HostEvent` (zero 5s
/// polling blindness when viewing a session detail page). Also owns the
/// anti-spam notification state machine and Android Home Screen Widget sync.
class SessionListStore extends ChangeNotifier {
  SessionListStore({
    required this.connectionStore,
    required this.preferencesStore,
    required this.controlStore,
    HomeWidgetService? homeWidgetService,
  }) : _homeWidgetService = homeWidgetService ?? HomeWidgetService();

  static const _uuid = Uuid();

  final ConnectionStore connectionStore;
  final PreferencesStore preferencesStore;
  final ControlStore controlStore;
  final HomeWidgetService _homeWidgetService;

  bool _disposed = false;
  bool _isLoading = false;
  String? _selectedAgentFilter;
  String? _foregroundSessionId;

  final Map<String, Session> _sessionsById = {};
  final Map<String, SessionStatus> _lastKnownStatus = {};
  final Map<String, DateTime> _lastNotifiedAt = {};
  bool _hasSeededSnapshot = false;

  bool get isLoading => _isLoading;
  String? get selectedAgentFilter => _selectedAgentFilter;
  String? get foregroundSessionId => _foregroundSessionId;

  void setForegroundSessionId(String? sessionId) {
    _foregroundSessionId = sessionId;
  }

  void setSelectedAgentFilter(String? agentId) {
    final normalized = (agentId == null || agentId.isEmpty) ? null : agentId;
    if (_selectedAgentFilter == normalized) return;
    _selectedAgentFilter = normalized;
    _notify();
  }

  Session? sessionById(String sessionId) => _sessionsById[sessionId];

  int get totalPendingApprovals {
    var total = 0;
    for (final s in _sessionsById.values) {
      total += s.pendingApprovalCount;
    }
    return total;
  }

  static bool isUrgentOrRunning(Session s) {
    final st = s.activity.status;
    return s.pendingApprovalCount > 0 ||
        st == SessionStatus.SESSION_STATUS_WAITING_APPROVAL ||
        st == SessionStatus.SESSION_STATUS_RUNNING ||
        st == SessionStatus.SESSION_STATUS_WAITING_INPUT;
  }

  List<Session> branchesFor(String parentSessionId) {
    final result = _sessionsById.values
        .where(
          (s) =>
              s.collaboration.parentSessionId == parentSessionId &&
              s.kind == SessionKind.SESSION_KIND_BRANCH,
        )
        .toList();
    result.sort((a, b) {
      final ua = isUrgentOrRunning(a) ? 0 : 1;
      final ub = isUrgentOrRunning(b) ? 0 : 1;
      if (ua != ub) return ua.compareTo(ub);
      return b.updatedAtMs.compareTo(a.updatedAtMs);
    });
    return result;
  }

  List<Session> get sortedSessions {
    final list = _sessionsById.values.where((s) {
      if (preferencesStore.showArchivedSessions) {
        if (!s.archived) return false;
      } else {
        if (s.archived) return false;
      }
      if (_selectedAgentFilter != null && s.agentId != _selectedAgentFilter) {
        return false;
      }
      if (s.kind == SessionKind.SESSION_KIND_SUBAGENT &&
          s.pendingApprovalCount == 0 &&
          s.activity.status != SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        return false;
      }
      if (s.kind == SessionKind.SESSION_KIND_BRANCH && !isUrgentOrRunning(s)) {
        return false;
      }
      return true;
    }).toList();

    list.sort((a, b) {
      final pa = _priorityRank(a);
      final pb = _priorityRank(b);
      if (pa != pb) return pa.compareTo(pb);
      if (a.pinned != b.pinned) return a.pinned ? -1 : 1;
      return b.updatedAtMs.compareTo(a.updatedAtMs);
    });
    return list;
  }

  int _priorityRank(Session s) {
    final st = s.activity.status;
    if (s.pendingApprovalCount > 0 ||
        st == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
      return 0;
    }
    if (st == SessionStatus.SESSION_STATUS_RUNNING) return 1;
    if (st == SessionStatus.SESSION_STATUS_WAITING_INPUT) return 2;
    if (st == SessionStatus.SESSION_STATUS_ERROR) return 3;
    return 4;
  }

  void markBaselineSeeded(bool seeded) {
    _hasSeededSnapshot = seeded;
  }

  void upsertSession(Session session, {bool notify = true}) {
    final copy = session.deepCopy();
    _sessionsById[copy.sessionId] = copy;
    evaluateSessionNotification(copy);
    if (notify) {
      _notify();
      unawaited(pushHomeWidgetSnapshot());
    }
  }

  void removeSessionLocally(String sessionId) {
    _sessionsById.remove(sessionId);
    _lastKnownStatus.remove(sessionId);
    _lastNotifiedAt.remove(sessionId);
    _notify();
    unawaited(pushHomeWidgetSnapshot());
  }

  void updateSessionQueueSummary(
    String sessionId, {
    required int count,
    required bool paused,
    required String pausedReason,
    required Int64 queueVersion,
  }) {
    final existing = _sessionsById[sessionId];
    if (existing == null) return;
    final copy = existing.deepCopy();
    copy.queue = QueueSummary(
      count: count,
      paused: paused,
      pausedReason: pausedReason,
      queueVersion: queueVersion,
    );
    _sessionsById[sessionId] = copy;
    _notify();
  }

  void updateSessionApprovalCount(String sessionId, int pendingCount) {
    final existing = _sessionsById[sessionId];
    if (existing == null) return;
    final copy = existing.deepCopy();
    copy.pendingApprovalCount = pendingCount;
    _sessionsById[sessionId] = copy;
    _notify();
    unawaited(pushHomeWidgetSnapshot());
  }

  void clear() {
    _sessionsById.clear();
    _lastKnownStatus.clear();
    _lastNotifiedAt.clear();
    _hasSeededSnapshot = false;
    _notify();
    unawaited(pushHomeWidgetSnapshot());
  }

  @visibleForTesting
  void seedSessionsForTest(Iterable<Session> sessions) {
    _sessionsById.clear();
    for (final s in sessions) {
      _sessionsById[s.sessionId] = s.deepCopy();
      _lastKnownStatus[s.sessionId] = s.activity.status;
    }
    _hasSeededSnapshot = true;
    _notify();
  }

  /// Anti-spam notification state machine driven by live `HostEvent` updates
  /// (fires even while viewing a different session detail page!).
  @visibleForTesting
  void evaluateSessionNotification(Session session) {
    final sid = session.sessionId;
    final nextStatus = session.activity.status;
    final prevStatus = _lastKnownStatus[sid];
    _lastKnownStatus[sid] = nextStatus;

    if (!_hasSeededSnapshot || prevStatus == null || prevStatus == nextStatus) {
      return;
    }
    final cfg = preferencesStore.notificationSettings;
    if (!cfg.enabled) return;

    String? title;
    String? body;
    var highPriority = false;
    final label = session.title.isNotEmpty ? session.title : sid;

    if (nextStatus == SessionStatus.SESSION_STATUS_WAITING_APPROVAL &&
        prevStatus != SessionStatus.SESSION_STATUS_WAITING_APPROVAL &&
        cfg.onApprovalRequired) {
      title = '等待你的审批';
      body = label;
      highPriority = true;
    } else if (prevStatus == SessionStatus.SESSION_STATUS_RUNNING &&
        (nextStatus == SessionStatus.SESSION_STATUS_IDLE ||
            nextStatus == SessionStatus.SESSION_STATUS_COMPLETED) &&
        session.activity.activeSubagents == 0 &&
        cfg.onTaskComplete) {
      title = '任务已完成';
      body = label;
    } else if (nextStatus == SessionStatus.SESSION_STATUS_ERROR &&
        prevStatus != SessionStatus.SESSION_STATUS_ERROR &&
        cfg.onError) {
      title = '任务运行出错';
      body = label;
    }
    if (title == null || body == null) return;

    // Suppress notification if user is actively viewing this exact session.
    if (_foregroundSessionId == sid) return;

    // Per-session 3s cooldown to prevent spam on rapid flapping.
    final now = DateTime.now();
    final lastAt = _lastNotifiedAt[sid];
    if (lastAt != null && now.difference(lastAt) < const Duration(seconds: 3)) {
      return;
    }
    _lastNotifiedAt[sid] = now;

    unawaited(
      preferencesStore.notificationService.showNotification(
        sessionId: sid,
        title: title,
        body: body,
        highPriority: highPriority,
        sound: cfg.sound,
        vibrate: cfg.vibrate,
      ),
    );
  }

  Future<void> refreshSessions({
    bool? includeArchived,
    bool silent = false,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) return;
    if (!silent) {
      _isLoading = true;
      _notify();
    }
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          listSessions: ListSessionsRequest(
            includeArchived:
                includeArchived ?? preferencesStore.showArchivedSessions,
          ),
        ),
        timeout: const Duration(seconds: 15),
      );
      if (!res.ok || !res.hasListSessions()) return;
      final resp = res.listSessions;
      if (resp.hostSeq > Int64.ZERO) {
        connectionStore.updateLastHostSeq(resp.hostSeq);
      }
      final seen = <String>{};
      for (final s in resp.sessions) {
        seen.add(s.sessionId);
        upsertSession(s, notify: false);
      }
      _sessionsById.removeWhere((id, _) => !seen.contains(id));
      _hasSeededSnapshot = true;
    } finally {
      _isLoading = false;
      _notify();
      unawaited(pushHomeWidgetSnapshot());
    }
  }

  Future<Session> createSession({
    required String agentId,
    required String workspaceRoot,
    String title = '',
    String initialPrompt = '',
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        createSession: CreateSessionRequest(
          agentId: agentId,
          workspaceRoot: workspaceRoot,
          title: title,
          initialPrompt: initialPrompt,
          modelOverride: modelOverride,
          settingOverrides: settingOverrides,
        ),
      ),
      timeout: const Duration(seconds: 20),
    );
    if (!res.ok || !res.hasCreateSession()) {
      throw StateError(res.hasError() ? res.error.message : '创建会话失败');
    }
    final created = res.createSession.session;
    upsertSession(created);
    return created;
  }

  Future<Session> updateSession(
    String sessionId, {
    String? title,
    bool? pinned,
    bool? starred,
    bool? archived,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final req = UpdateSessionRequest(sessionId: sessionId);
    if (title != null) req.title = title;
    if (pinned != null) req.pinned = pinned;
    if (starred != null) req.starred = starred;
    if (archived != null) req.archived = archived;
    final res = await conn.sendCommand(
      Command(cmdId: _uuid.v4(), updateSession: req),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasUpdateSession()) {
      throw StateError(res.hasError() ? res.error.message : '更新会话失败');
    }
    final updated = res.updateSession.session;
    upsertSession(updated);
    return updated;
  }

  Future<bool> deleteSession(
    String sessionId, {
    bool localOnly = false,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        deleteSession: DeleteSessionRequest(
          sessionId: sessionId,
          localOnly: localOnly,
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasDeleteSession()) {
      throw StateError(res.hasError() ? res.error.message : '删除会话失败');
    }
    removeSessionLocally(sessionId);
    return res.deleteSession.remoteDeleted;
  }

  /// Builds a compact (<1.8 KB) snapshot for the 2x2 / 4x2 / 4x4 Android widgets.
  Map<String, dynamic> buildHomeWidgetSnapshot() {
    final host = connectionStore.activeHost;
    if (host == null) {
      return {
        'paired': false,
        'host_name': 'Conduit',
        'connected': false,
        'status_label': '未配对',
        'quota_line': '',
        'running_count': 0,
        'waiting_approval_count': 0,
        'sessions': const <Map<String, dynamic>>[],
      };
    }

    var runningCount = 0;
    var waitingApprovalCount = 0;
    final sorted = sortedSessions;
    for (final s in sorted) {
      final st = s.activity.status;
      if (s.pendingApprovalCount > 0 ||
          st == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        waitingApprovalCount++;
      } else if (st == SessionStatus.SESSION_STATUS_RUNNING) {
        runningCount++;
      }
    }

    final topSessions = sorted.take(5).map((s) {
      final st = s.activity.status;
      var statusKey = 'idle';
      var badge = '';
      if (s.pendingApprovalCount > 0 ||
          st == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        statusKey = 'waiting_approval';
        badge = '待审批';
      } else if (st == SessionStatus.SESSION_STATUS_RUNNING) {
        statusKey = 'running';
        badge = '运行中';
      } else if (st == SessionStatus.SESSION_STATUS_ERROR) {
        statusKey = 'error';
        badge = '错误';
      } else {
        final ageMin = DateTime.now()
            .difference(
              DateTime.fromMillisecondsSinceEpoch(s.updatedAtMs.toInt()),
            )
            .inMinutes;
        if (ageMin < 1) {
          badge = '刚刚';
        } else if (ageMin < 60) {
          badge = '${ageMin}m前';
        } else if (ageMin < 1440) {
          badge = '${ageMin ~/ 60}h前';
        } else {
          badge = '${ageMin ~/ 1440}d前';
        }
      }
      return {
        'session_id': s.sessionId,
        'title': s.title.isNotEmpty ? s.title : s.sessionId,
        'status': statusKey,
        'badge': badge,
      };
    }).toList();

    return {
      'paired': true,
      'host_name': host.displayName,
      'connected': connectionStore.isConnected,
      'status_label': connectionStore.isConnected
          ? '已连接'
          : (connectionStore.status == ConnectionStatus.reconnecting
              ? '重连中'
              : '未连接'),
      'quota_line': controlStore.buildOfficialQuotaLine(),
      'running_count': runningCount,
      'waiting_approval_count': waitingApprovalCount,
      'sessions': topSessions,
    };
  }

  Future<void> pushHomeWidgetSnapshot() async {
    _homeWidgetService.scheduleUpdate(buildHomeWidgetSnapshot());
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
