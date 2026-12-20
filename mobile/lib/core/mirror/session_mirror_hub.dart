import 'dart:async';

import 'package:fixnum/fixnum.dart';

import '../../gen/proto/conduit/v3/approval.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../link/link_store.dart';

import 'session_mirror.dart';

// The wire completion carries only session ID and sequence. The current
// request object owns its response until that sequence is reached.
class _AttachRequest {
  _AttachRequest(this.generation, this.alertWatermark);
  final int generation;
  final int alertWatermark;
  Int64? snapshotHead;
  Int64? replayTo;
  SessionDetail? detail;
}

/// Manages up to 24 LRU [SessionMirror] instances, `AttachSession`/`DetachSession`
/// subscriptions, upward history pagination, and debounced `EventAck`.
class SessionMirrorHub {
  SessionMirrorHub({required this.linkStore, this.alertWatermark});

  final int Function()? alertWatermark;
  int? attachWatermark(String sessionId) =>
      _requests[sessionId]?.alertWatermark;

  static const int maxCachedMirrors = 24;

  final LinkStore linkStore;

  final Map<String, SessionMirror> _mirrors = {};
  final Set<String> _attachedIds = {};
  final Map<String, Timer> _ackTimers = {};
  final Set<String> _submittingApprovalIds = {};
  bool _disposed = false;
  int _generation = 0;
  bool get isReplaying =>
      _attachedIds.any((id) => _mirrors[id]?.isReplaying ?? false);
  bool get hasPendingApprovals =>
      _submittingApprovalIds.isNotEmpty ||
      _mirrors.values.any((m) => m.pendingApprovals.isNotEmpty);
  int get generation => _generation;
  String _connectedHostEpoch = '';
  String _connectedHostId = '';
  String _connectedBootId = '';
  String get connectedHostId => _connectedHostId;
  String get connectedHostEpoch => _connectedHostEpoch;
  String get connectedBootId => _connectedBootId;
  final _requests = <String, _AttachRequest>{};

  void beginConnection(String epoch, {String hostId = '', String bootId = ''}) {
    final sameHost = hostId.isNotEmpty && hostId == _connectedHostId;
    final compatible =
        sameHost &&
        epoch.isNotEmpty &&
        epoch == _connectedHostEpoch &&
        bootId.isNotEmpty &&
        bootId == _connectedBootId;
    final switched = _connectedHostId.isNotEmpty && hostId != _connectedHostId;
    _connectedHostId = hostId;
    _connectedBootId = bootId;
    _generation++;
    _requests.clear();
    for (final timer in _ackTimers.values) {
      timer.cancel();
    }
    _ackTimers.clear();
    final changed =
        epoch.isNotEmpty &&
        _connectedHostEpoch.isNotEmpty &&
        epoch != _connectedHostEpoch;
    _connectedHostEpoch = epoch;
    for (final mirror in _mirrors.values) {
      mirror.revokeBaseline();
      if (!compatible) mirror.invalidateResume();
      if (changed || switched) {
        if (mirror.row?.sourceId.isNotEmpty == true) {
          _priorSourceSessions.add(mirror.sessionId);
        }
        mirror.resetEpoch();
      } else {
        mirror.setLoadingOlder(false);
      }
    }
  }

  bool observeEpoch(String epoch) {
    if (epoch.isEmpty || epoch == _connectedHostEpoch) return false;
    if (_connectedHostEpoch.isEmpty) {
      _connectedHostEpoch = epoch;
      return false;
    }
    beginConnection(epoch, hostId: _connectedHostId, bootId: _connectedBootId);
    return true;
  }

  final _priorSourceSessions = <String>{};
  Iterable<String> get sourceSessions => {
    ..._priorSourceSessions,
    ..._mirrors.values
        .where((m) => m.row?.sourceId.isNotEmpty == true)
        .map((m) => m.sessionId),
  };
  void removeSession(String id) {
    _priorSourceSessions.remove(id);
    _requests.remove(id);
    _attachedIds.remove(id);
    _ackTimers.remove(id)?.cancel();
    final mirror = _mirrors.remove(id);
    if (mirror == null) return;
    mirror.removed = true;
    mirror.resetEpoch();
    mirror.dispose();
  }

  void _recover(String sid) {
    _ackTimers.remove(sid)?.cancel();
    if (!_disposed && _attachedIds.contains(sid)) {
      unawaited(attachSession(sid, preferSnapshot: true));
    }
  }

  bool isSubmittingApproval(String approvalId) =>
      _submittingApprovalIds.contains(approvalId);

  /// Read-only lookup without allocating or evicting LRU entries.
  SessionMirror? existingFor(String sessionId) => _mirrors[sessionId];

  /// Gets or creates a [SessionMirror] and marks it most-recently-used.
  SessionMirror mirrorFor(String sessionId) {
    final existing = _mirrors.remove(sessionId);
    if (existing != null) {
      _mirrors[sessionId] = existing;
      return existing;
    }
    final created = SessionMirror(sessionId)
      ..onSequenceGap = () => _recover(sessionId);
    _mirrors[sessionId] = created;
    _evictIfNeeded();
    return created;
  }

  void _evictIfNeeded() {
    while (_mirrors.length > maxCachedMirrors) {
      final oldestKey = _mirrors.keys.firstWhere(
        (k) => !_attachedIds.contains(k),
        orElse: () => _mirrors.keys.first,
      );
      _ackTimers.remove(oldestKey)?.cancel();
      _requests.remove(oldestKey);
      _priorSourceSessions.remove(oldestKey);
      _mirrors.remove(oldestKey)?.dispose();
    }
  }

  Future<void> attachSession(
    String sessionId, {
    bool preferSnapshot = true,
  }) async {
    _requests.remove(sessionId);
    _attachedIds.add(sessionId);
    final mirror = mirrorFor(sessionId);
    mirror.revokeBaseline();
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) return;

    final generation = _generation;
    final token = _AttachRequest(generation, alertWatermark?.call() ?? 0);
    _requests[sessionId] = token;
    bool current() =>
        !_disposed &&
        generation == _generation &&
        identical(_requests[sessionId], token) &&
        identical(conn, linkStore.activeConnection);
    // A persisted cursor alone is not a baseline. Rehydrate an empty mirror
    // from a snapshot before accepting any incrementals in the new epoch.
    final incremental =
        !preferSnapshot &&
        mirror.canResume &&
        _connectedHostId.isNotEmpty &&
        _connectedHostEpoch.isNotEmpty &&
        _connectedBootId.isNotEmpty;
    final afterSeq = incremental ? mirror.lastAckedSeq : Int64.ZERO;
    if (!incremental) mirror.invalidateResume();
    mirror.setReplaying(true);
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          attachSession: AttachSessionRequest(
            sessionId: sessionId,
            afterSeq: afterSeq,
            preferSnapshot: !incremental,
            maxReplayEvents: incremental ? 500 : null,
          ),
        ),
        fallbackError: '无法同步会话',
      );
      if (!current()) return;
      final resp = res.attachSession;
      if (resp.willSendSnapshot) {
        final head = resp.hasHeadSeq()
            ? resp.headSeq
            : resp.detail.hasHeadSeq()
            ? resp.detail.headSeq
            : null;
        token.snapshotHead = head ?? Int64.ZERO;
        token.replayTo = resp.hasReplayToSeq()
            ? resp.replayToSeq
            : head ?? Int64.ZERO;
        mirror.authorizeBaseline(generation, head);
      } else {
        token.replayTo = resp.hasReplayToSeq() ? resp.replayToSeq : afterSeq;
        if (resp.hasDetail()) token.detail = resp.detail.deepCopy();
      }
      mirror.attachAccepted();
    } catch (e) {
      if (!current()) return;
      _requests.remove(sessionId);
      _ackTimers.remove(sessionId)?.cancel();
      if (e is ConduitRpcException &&
          e.isNotFound &&
          sourceSessions.contains(sessionId)) {
        removeSession(sessionId);
        return;
      }
      mirror.attachFailed(e is ConduitRpcException ? e.message : '无法同步会话，请重试');
    }
  }

  /// Consume the current attach's snapshot once and return its original
  /// notification boundary. A stale frame must never get an unbounded one.
  int? applyAcceptedSnapshot(SessionSnapshot snap) {
    final sid = snap.detail.row.sessionId;
    final request = _requests[sid];
    final mirror = existingFor(sid);
    if (request == null ||
        request.generation != _generation ||
        request.snapshotHead != snap.snapshotSeq ||
        snap.detail.headSeq != snap.snapshotSeq ||
        mirror == null ||
        !mirror.applySnapshot(snap)) {
      return null;
    }
    request.snapshotHead = null;
    return request.alertWatermark;
  }

  bool completeReplay(String sessionId, Int64 replayToSeq) {
    final request = _requests[sessionId];
    final mirror = existingFor(sessionId);
    if (request == null ||
        request.snapshotHead != null ||
        mirror == null ||
        request.replayTo != replayToSeq) {
      return false;
    }
    _requests.remove(sessionId);
    return mirror.markReplayComplete(
      replayToSeq,
      authoritative: request.detail,
    );
  }

  Future<void> detachSession(String sessionId) async {
    _requests.remove(sessionId);
    existingFor(sessionId)?.revokeBaseline();
    _attachedIds.remove(sessionId);
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) return;
    try {
      await conn.sendCommand(
        Command(detachSession: DetachSessionRequest(sessionId: sessionId)),
      );
    } catch (_) {}
  }

  Future<void> reattachAll() async {
    final generation = _generation;
    final ids = List<String>.of(_attachedIds);
    for (final sid in ids) {
      if (_disposed || generation != _generation) return;
      if (!_attachedIds.contains(sid)) continue;
      await attachSession(sid, preferSnapshot: false);
    }
  }

  Future<void> fetchOlderHistory(String sessionId, {int limit = 60}) async {
    final mirror = existingFor(sessionId);
    if (mirror == null || !mirror.hasOlderHistory || mirror.isLoadingOlder) {
      return;
    }
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) return;

    final generation = _generation;
    final epoch = mirror.historyEpoch;
    mirror.setLoadingOlder(true);
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          fetchHistoryPage: FetchHistoryPageRequest(
            sessionId: sessionId,
            beforeCursor: mirror.oldestCursor,
            limit: limit,
          ),
        ),
        fallbackError: '加载更早历史失败',
      );
      if (epoch != mirror.historyEpoch ||
          generation != _generation ||
          !identical(conn, linkStore.activeConnection)) {
        return;
      }
      final page = res.fetchHistoryPage;
      mirror.prependOlderItems(
        page.items,
        hasMore: page.hasMore,
        nextCursor: page.nextCursor,
      );
    } catch (e) {
      if (epoch != mirror.historyEpoch || generation != _generation) return;
      mirror.setLoadingOlder(false, error: e.toString());
    }
  }

  Future<DecideApprovalResponse> decideApproval({
    required Approval approval,
    required ApprovalAction action,
    String reason = '',
    String overwriteArgsJson = '',
  }) async {
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '未连接到主机',
        retryable: true,
      );
    }
    final generation = _generation;
    _submittingApprovalIds.add(approval.approvalId);
    existingFor(approval.sessionId)?.notifyApprovalSubmittingChanged();
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          decideApproval: DecideApprovalRequest(
            decision: ApprovalDecision(
              approvalId: approval.approvalId,
              sessionId: approval.sessionId,
              action: action,
              expectedVersion: approval.version,
              reason: reason,
              overwriteArgsJson: overwriteArgsJson,
            ),
          ),
        ),
        fallbackError: '审批提交失败',
      );
      final resp = res.decideApproval;
      if (generation == _generation && resp.hasApproval()) {
        existingFor(approval.sessionId)?.applyApproval(resp.approval);
      }
      return resp;
    } finally {
      _submittingApprovalIds.remove(approval.approvalId);
      existingFor(approval.sessionId)?.notifyApprovalSubmittingChanged();
    }
  }

  void scheduleAckAndPersist(String sessionId, Int64 seq) {
    if (seq <= Int64.ZERO || existingFor(sessionId)?.outOfSync == true) return;
    final source = linkStore.activeConnection;
    _ackTimers[sessionId]?.cancel();
    _ackTimers[sessionId] = Timer(const Duration(milliseconds: 500), () {
      if (_disposed || !identical(source, linkStore.activeConnection)) return;
      final conn = linkStore.activeConnection;
      if (conn != null && conn.isConnected) {
        unawaited(conn.sendEventAck(sessionId: sessionId, ackedSeq: seq));
      }
      final hostId = linkStore.activeHost?.hostId;
      if (hostId != null && hostId.isNotEmpty) {
        unawaited(linkStore.store.saveLastAckedSeq(hostId, sessionId, seq));
      }
    });
  }

  void clearAll() {
    _connectedHostEpoch = '';
    _connectedHostId = '';
    _connectedBootId = '';
    _generation++;
    _requests.clear();
    for (final t in _ackTimers.values) {
      t.cancel();
    }
    _ackTimers.clear();
    for (final m in _mirrors.values) {
      m.dispose();
    }
    _mirrors.clear();
    _attachedIds.clear();
    _priorSourceSessions.clear();
    _submittingApprovalIds.clear();
  }

  void dispose() {
    _disposed = true;
    clearAll();
  }
}
