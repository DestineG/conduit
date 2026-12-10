import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v2/approval.pb.dart';
import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../gen/proto/conduit/v2/event.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import 'connection_store.dart';

/// Outcome returned when submitting an approval decision.
class ApprovalOutcome {
  const ApprovalOutcome({
    required this.ok,
    required this.message,
    this.conflict = false,
    this.idempotentReplay = false,
    this.approval,
  });

  final bool ok;
  final String message;
  final bool conflict;
  final bool idempotentReplay;
  final Approval? approval;
}

/// Per-session timeline store with **per-item `ValueNotifier<Item>`** so 20 Hz
/// streaming `ItemDelta` updates repaint ONLY that single item widget without
/// notifying the list structure or any other screen in the app.
class SessionTimelineStore extends ChangeNotifier {
  SessionTimelineStore(this.sessionId);

  final String sessionId;

  bool _disposed = false;
  Session? _session;
  final List<Item> _olderItems = [];
  final Set<String> _olderItemIds = {};
  final List<Item> _liveItems = [];
  final Map<String, int> _liveIndexById = {};
  final Map<String, ValueNotifier<Item>> _itemNotifiers = {};
  final List<Approval> _pendingApprovals = [];

  Int64 _lastAckedSeq = Int64.ZERO;
  bool _isReplaying = false;
  bool _hasOlderHistory = false;
  String _oldestCursor = '';
  bool _isLoadingOlder = false;
  String? _olderLoadError;

  Session? get session => _session;
  List<Item> get olderItems => List.unmodifiable(_olderItems);
  List<Item> get liveItems => List.unmodifiable(_liveItems);
  List<Approval> get pendingApprovals => List.unmodifiable(_pendingApprovals);
  Int64 get lastAckedSeq => _lastAckedSeq;
  bool get isReplaying => _isReplaying;
  bool get hasOlderHistory => _hasOlderHistory;
  String get oldestCursor => _oldestCursor;
  bool get isLoadingOlder => _isLoadingOlder;
  String? get olderLoadError => _olderLoadError;
  bool get supportsHistoryPagination =>
      (_session?.capabilities.historyPagination ?? false) || _hasOlderHistory;

  /// Returns a dedicated [ValueNotifier<Item>] for [item] so streaming deltas
  /// rebuild only that single message card.
  ValueNotifier<Item> notifierForItem(Item item) {
    final existing = _itemNotifiers[item.itemId];
    if (existing != null) return existing;
    final created = ValueNotifier<Item>(item);
    _itemNotifiers[item.itemId] = created;
    return created;
  }

  void updateSessionMeta(Session s) {
    _session = s.deepCopy();
    if (_olderItems.isEmpty) {
      _hasOlderHistory = s.history.hasOlder;
      _oldestCursor = s.history.oldestCursor;
    }
    _notify();
  }

  void seedPersistedSeq(Int64 seq) {
    if (seq > _lastAckedSeq) _lastAckedSeq = seq;
  }

  void setLoadingOlder(bool loading) {
    _isLoadingOlder = loading;
    if (loading) _olderLoadError = null;
    _notify();
  }

  void setOlderLoadError(String? err) {
    _isLoadingOlder = false;
    _olderLoadError = err;
    _notify();
  }

  void markReplayStarted() {
    _isReplaying = true;
    _notify();
  }

  void markReplayComplete(Int64 replayToSeq) {
    if (replayToSeq > _lastAckedSeq) _lastAckedSeq = replayToSeq;
    _isReplaying = false;
    _notify();
  }

  void applySnapshot(
    SessionSnapshot snapshot, {
    bool resetOlderHistory = false,
  }) {
    final seqRegressed = snapshot.snapshotSeq < _lastAckedSeq;
    final shouldResetOlder = resetOlderHistory || seqRegressed;
    if (shouldResetOlder) {
      _olderItems.clear();
      _olderItemIds.clear();
      _olderLoadError = null;
    }

    if (snapshot.hasSession()) {
      _session = snapshot.session.deepCopy();
      if (shouldResetOlder || _olderItems.isEmpty) {
        _hasOlderHistory = _session!.history.hasOlder;
        _oldestCursor = _session!.history.oldestCursor;
      }
    }

    _liveItems.clear();
    _liveIndexById.clear();
    for (final raw in snapshot.items) {
      final copy = raw.deepCopy();
      _liveIndexById[copy.itemId] = _liveItems.length;
      _liveItems.add(copy);
      _syncItemNotifier(copy);
    }

    if (_olderItems.isNotEmpty) {
      _olderItems.removeWhere((it) {
        if (_liveIndexById.containsKey(it.itemId)) {
          _olderItemIds.remove(it.itemId);
          return true;
        }
        return false;
      });
    }

    _pendingApprovals.clear();
    for (final a in snapshot.pendingApprovals) {
      if (a.state == ApprovalState.APPROVAL_STATE_PENDING) {
        _pendingApprovals.add(a.deepCopy());
      }
    }

    _lastAckedSeq = snapshot.snapshotSeq;
    _isReplaying = false;
    // Prune stale per-item notifiers no longer present in live or older history.
    final staleIds = _itemNotifiers.keys
        .where(
          (id) =>
              !_liveIndexById.containsKey(id) && !_olderItemIds.contains(id),
        )
        .toList();
    for (final id in staleIds) {
      _itemNotifiers.remove(id)?.dispose();
    }
    _notify();
  }

  void prependOlderItems(
    List<Item> pageItems, {
    required bool hasMore,
    required String nextCursor,
  }) {
    final filtered = <Item>[];
    final seenInPage = <String>{};
    for (final item in pageItems) {
      final id = item.itemId;
      if (id.isNotEmpty &&
          (seenInPage.contains(id) ||
              _olderItemIds.contains(id) ||
              _liveIndexById.containsKey(id))) {
        continue;
      }
      if (id.isNotEmpty) {
        seenInPage.add(id);
        _olderItemIds.add(id);
      }
      final copy = item.deepCopy();
      filtered.add(copy);
      _syncItemNotifier(copy);
    }
    if (filtered.isNotEmpty) {
      _olderItems.insertAll(0, filtered);
    }
    _hasOlderHistory = hasMore;
    _oldestCursor = nextCursor;
    _isLoadingOlder = false;
    _olderLoadError = null;
    _notify();
  }

  /// Applies a single ordered [SessionEvent].
  /// Returns `(changed, structuralChange)`: when `structuralChange` is `false`
  /// (streaming `ItemDelta` on an existing item), ONLY that item's
  /// `ValueNotifier<Item>` fires — zero list-level rebuild!
  ({bool changed, bool structural}) applyEvent(SessionEvent event) {
    if (event.seq > Int64.ZERO && event.seq <= _lastAckedSeq) {
      return (changed: false, structural: false);
    }
    if (event.seq > _lastAckedSeq) {
      _lastAckedSeq = event.seq;
    }

    switch (event.whichPayload()) {
      case SessionEvent_Payload.sessionStateChanged:
        final changed = event.sessionStateChanged;
        if (changed.hasSession()) {
          updateSessionMeta(changed.session);
        } else if (_session != null) {
          _session!.activity.status = changed.currentStatus;
          _notify();
        }
        return (changed: true, structural: true);

      case SessionEvent_Payload.sessionControlsChanged:
        final ctrl = event.sessionControlsChanged;
        if (ctrl.hasSession()) {
          updateSessionMeta(ctrl.session);
        } else if (_session != null) {
          if (ctrl.hasActiveModel()) {
            _session!.activeModel = ctrl.activeModel.deepCopy();
          }
          _session!.activeSettings
            ..clear()
            ..addAll(ctrl.activeSettings.map((e) => e.deepCopy()));
          if (ctrl.controlRevision.isNotEmpty) {
            _session!.controlRevision = ctrl.controlRevision;
          }
          _notify();
        }
        return (changed: true, structural: true);

      case SessionEvent_Payload.itemStarted:
        _upsertLiveItem(event.itemStarted.item.deepCopy(), event.seq);
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.itemDelta:
        final delta = event.itemDelta;
        final idx = _liveIndexById[delta.itemId];
        if (idx == null) {
          final created = Item(
            itemId: delta.itemId,
            turnId: event.turnId,
            kind: delta.kind,
            status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
            text: delta.textDelta,
            terminal: delta.terminalChunk.isNotEmpty
                ? TerminalOutputData(chunkText: delta.terminalChunk)
                : null,
            startedAtMs: event.tsMs,
            updatedAtMs: event.tsMs,
            lastSeq: event.seq,
          );
          _upsertLiveItem(created, event.seq);
          _notify();
          return (changed: true, structural: true);
        }
        final updated = _liveItems[idx].deepCopy();
        if (delta.textDelta.isNotEmpty) {
          updated.text = '${updated.text}${delta.textDelta}';
        }
        if (delta.terminalChunk.isNotEmpty) {
          if (!updated.hasTerminal()) {
            updated.terminal = TerminalOutputData();
          }
          updated.terminal.chunkText =
              '${updated.terminal.chunkText}${delta.terminalChunk}';
        }
        updated.updatedAtMs = event.tsMs;
        updated.lastSeq = event.seq;
        _liveItems[idx] = updated;
        // Fine-grained notification: ONLY repaint this single Item widget!
        _syncItemNotifier(updated);
        return (changed: true, structural: false);

      case SessionEvent_Payload.itemCompleted:
        _upsertLiveItem(event.itemCompleted.item.deepCopy(), event.seq);
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.approvalRequested:
        _upsertApproval(event.approvalRequested.approval.deepCopy());
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.approvalResolved:
        _upsertApproval(event.approvalResolved.approval.deepCopy());
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.turnCompleted:
        final tc = event.turnCompleted;
        if (_session != null && tc.hasUsage()) {
          _session!.usage = tc.usage.deepCopy();
          _notify();
        }
        return (changed: true, structural: true);

      default:
        return (changed: true, structural: false);
    }
  }

  void applyApproval(Approval approval) {
    _upsertApproval(approval.deepCopy());
    _notify();
  }

  void notifyApprovalSubmittingChanged() => _notify();

  void _upsertLiveItem(Item item, Int64 seq) {
    item.lastSeq = seq;
    final idx = _liveIndexById[item.itemId];
    if (idx == null) {
      _liveIndexById[item.itemId] = _liveItems.length;
      _liveItems.add(item);
    } else {
      final prev = _liveItems[idx];
      // Preserve accumulated streaming fields when lightweight ItemCompleted
      // omits text / terminal chunk / startedAtMs / attachments.
      if (item.text.isEmpty && prev.text.isNotEmpty) {
        item.text = prev.text;
      }
      if (prev.hasTerminal() && prev.terminal.chunkText.isNotEmpty) {
        if (!item.hasTerminal()) {
          item.terminal = prev.terminal.deepCopy();
        } else if (item.terminal.chunkText.isEmpty) {
          item.terminal.chunkText = prev.terminal.chunkText;
        }
      }
      if (item.startedAtMs == Int64.ZERO && prev.startedAtMs > Int64.ZERO) {
        item.startedAtMs = prev.startedAtMs;
      }
      if (item.attachments.isEmpty && prev.attachments.isNotEmpty) {
        item.attachments.addAll(prev.attachments.map((a) => a.deepCopy()));
      }
      _liveItems[idx] = item;
    }
    _syncItemNotifier(item);
  }

  void _upsertApproval(Approval a) {
    _pendingApprovals.removeWhere((e) => e.approvalId == a.approvalId);
    if (a.state == ApprovalState.APPROVAL_STATE_PENDING) {
      _pendingApprovals.add(a);
    }
  }

  void _syncItemNotifier(Item item) {
    final n = _itemNotifiers[item.itemId];
    if (n != null) {
      n.value = item;
    }
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    for (final n in _itemNotifiers.values) {
      n.dispose();
    }
    _itemNotifiers.clear();
    super.dispose();
  }
}

/// Manages bounded LRU `SessionTimelineStore` instances, ref-counted attach /
/// detach, 500ms debounced `EventAck` & `seq` persistence, `FetchHistoryPage`,
/// `SendTurn`, `CancelTurn`, and idempotent `DecideApproval`.
class TimelineHub {
  TimelineHub({required this.connectionStore});

  static const _uuid = Uuid();
  static const int _maxCachedTimelines = 24;

  final ConnectionStore connectionStore;
  final Map<String, SessionTimelineStore> _timelines = {};
  final Map<String, int> _attachRefCounts = {};
  final Set<String> _attachedSessionIds = {};
  final Set<String> _fetchingOlder = {};
  final Map<String, DateTime> _lastOlderFetchAt = {};
  final Map<String, Timer> _ackTimers = {};
  final Map<String, String> _approvalCmdIds = {};
  final Set<String> _submittingApprovalIds = {};

  bool isSubmittingApproval(String approvalId) =>
      _submittingApprovalIds.contains(approvalId);

  /// Read-only lookup returning an already-cached timeline without allocating
  /// or evicting LRU entries (safe for background `HostEvent` updates).
  SessionTimelineStore? existingTimelineFor(String sessionId) =>
      _timelines[sessionId];

  SessionTimelineStore timelineFor(String sessionId) {
    final existing = _timelines.remove(sessionId);
    if (existing != null) {
      _timelines[sessionId] = existing;
      return existing;
    }
    final created = SessionTimelineStore(sessionId);
    _timelines[sessionId] = created;
    _evictIfNeeded();
    return created;
  }

  void _evictIfNeeded() {
    if (_timelines.length <= _maxCachedTimelines) return;
    final victims = _timelines.keys
        .where((id) => !_attachedSessionIds.contains(id))
        .toList();
    for (final id in victims) {
      if (_timelines.length <= _maxCachedTimelines) break;
      _ackTimers.remove(id)?.cancel();
      _timelines.remove(id)?.dispose();
    }
  }

  /// Schedules a 500ms debounced `EventAck` + `lastAckedSeq` persistence.
  void scheduleAckAndPersist(String sessionId, Int64 seq) {
    _ackTimers[sessionId]?.cancel();
    _ackTimers[sessionId] = Timer(const Duration(milliseconds: 500), () {
      _ackTimers.remove(sessionId);
      final hostId = connectionStore.activeHost?.hostId;
      if (hostId != null && seq > Int64.ZERO) {
        unawaited(connectionStore.store.saveLastAckedSeq(hostId, sessionId, seq));
      }
      final conn = connectionStore.activeConnection;
      if (conn != null && conn.isConnected) {
        unawaited(conn.sendEventAck(sessionId: sessionId, ackedSeq: seq));
      }
    });
  }

  Future<void> attachSession(
    String sessionId, {
    bool preferSnapshot = true,
  }) async {
    final nextCount = (_attachRefCounts[sessionId] ?? 0) + 1;
    _attachRefCounts[sessionId] = nextCount;
    _attachedSessionIds.add(sessionId);
    if (nextCount > 1) return;

    final timeline = timelineFor(sessionId);
    final hostId = connectionStore.activeHost?.hostId;
    if (hostId != null && timeline.lastAckedSeq == Int64.ZERO) {
      final saved =
          await connectionStore.store.loadLastAckedSeq(hostId, sessionId);
      timeline.seedPersistedSeq(saved);
    }

    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) return;

    timeline.markReplayStarted();
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          attachSession: AttachSessionRequest(
            sessionId: sessionId,
            afterSeq: timeline.lastAckedSeq,
            preferSnapshot: preferSnapshot || timeline.liveItems.isEmpty,
          ),
        ),
        timeout: const Duration(seconds: 15),
      );
      if (!res.ok || !res.hasAttachSession()) {
        timeline.markReplayComplete(timeline.lastAckedSeq);
        return;
      }
      final resp = res.attachSession;
      if (resp.hasSession()) timeline.updateSessionMeta(resp.session);
      if (!resp.willSendSnapshot &&
          (resp.replayToSeq == Int64.ZERO ||
              resp.replayFromSeq > resp.replayToSeq)) {
        timeline.markReplayComplete(resp.headSeq);
      }
    } catch (_) {
      timeline.markReplayComplete(timeline.lastAckedSeq);
    }
  }

  Future<void> detachSession(String sessionId) async {
    final count = _attachRefCounts[sessionId] ?? 0;
    if (count <= 1) {
      _attachRefCounts.remove(sessionId);
      _attachedSessionIds.remove(sessionId);
      final conn = connectionStore.activeConnection;
      if (conn != null && conn.isConnected) {
        unawaited(
          conn
              .sendCommand(
                Command(
                  cmdId: _uuid.v4(),
                  detachSession: DetachSessionRequest(sessionId: sessionId),
                ),
                timeout: const Duration(seconds: 6),
              )
              .catchError((_) => CommandResult()),
        );
      }
    } else {
      _attachRefCounts[sessionId] = count - 1;
    }
  }

  Future<void> reattachAll() async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) return;
    for (final sid in List<String>.of(_attachedSessionIds)) {
      final timeline = timelineFor(sid);
      timeline.markReplayStarted();
      unawaited(() async {
        try {
          final res = await conn.sendCommand(
            Command(
              cmdId: _uuid.v4(),
              attachSession: AttachSessionRequest(
                sessionId: sid,
                afterSeq: timeline.lastAckedSeq,
                preferSnapshot: timeline.liveItems.isEmpty,
              ),
            ),
            timeout: const Duration(seconds: 15),
          );
          if (!res.ok || !res.hasAttachSession()) {
            timeline.markReplayComplete(timeline.lastAckedSeq);
            return;
          }
          final resp = res.attachSession;
          if (resp.hasSession()) timeline.updateSessionMeta(resp.session);
          if (!resp.willSendSnapshot &&
              (resp.replayToSeq == Int64.ZERO ||
                  resp.replayFromSeq > resp.replayToSeq)) {
            timeline.markReplayComplete(resp.headSeq);
          }
        } catch (_) {
          timeline.markReplayComplete(timeline.lastAckedSeq);
        }
      }());
    }
  }

  Future<bool> fetchHistoryPage(
    String sessionId, {
    int limit = 30,
    bool bypassCooldown = false,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) return false;
    final timeline = timelineFor(sessionId);
    if (!timeline.hasOlderHistory || timeline.oldestCursor.isEmpty) {
      return false;
    }
    if (_fetchingOlder.contains(sessionId)) return false;

    final now = DateTime.now();
    final lastAt = _lastOlderFetchAt[sessionId];
    if (!bypassCooldown &&
        lastAt != null &&
        now.difference(lastAt) < const Duration(milliseconds: 250)) {
      return false;
    }

    _fetchingOlder.add(sessionId);
    timeline.setLoadingOlder(true);
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          fetchHistoryPage: FetchHistoryPageRequest(
            sessionId: sessionId,
            beforeCursor: timeline.oldestCursor,
            limit: limit,
          ),
        ),
        timeout: const Duration(seconds: 15),
      );
      if (!res.ok || !res.hasFetchHistoryPage()) {
        timeline.setOlderLoadError(
          res.hasError() && res.error.message.isNotEmpty
              ? res.error.message
              : '加载更早历史失败',
        );
        return false;
      }
      final resp = res.fetchHistoryPage;
      timeline.prependOlderItems(
        resp.items,
        hasMore: resp.hasMore,
        nextCursor: resp.nextCursor,
      );
      _lastOlderFetchAt[sessionId] = DateTime.now();
      return true;
    } catch (e) {
      timeline.setOlderLoadError(e.toString().replaceFirst('Bad state: ', ''));
      return false;
    } finally {
      _fetchingOlder.remove(sessionId);
    }
  }

  Future<void> sendTurn(
    String sessionId,
    String prompt, {
    List<String>? attachmentBlobIds,
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        sendTurn: SendTurnRequest(
          sessionId: sessionId,
          prompt: prompt,
          attachmentBlobIds: attachmentBlobIds,
          modelOverride: modelOverride,
          settingOverrides: settingOverrides,
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok) {
      throw StateError(res.hasError() ? res.error.message : '发送消息失败');
    }
  }

  Future<void> cancelTurn(String sessionId, {String reason = ''}) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) return;
    await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        cancelTurn: CancelTurnRequest(sessionId: sessionId, reason: reason),
      ),
      timeout: const Duration(seconds: 8),
    );
  }

  Future<ApprovalOutcome> decideApproval({
    required Approval approval,
    required ApprovalAction action,
    String note = '',
  }) async {
    final conn = connectionStore.activeConnection;
    if (conn == null || !conn.isConnected) {
      return const ApprovalOutcome(ok: false, message: '尚未连接到网关');
    }
    final key = '${approval.approvalId}:${action.value}';
    final cmdId = _approvalCmdIds.putIfAbsent(key, () => _uuid.v4());
    _submittingApprovalIds.add(approval.approvalId);
    existingTimelineFor(approval.sessionId)?.notifyApprovalSubmittingChanged();
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: cmdId,
          decideApproval: DecideApprovalRequest(
            decision: ApprovalDecision(
              approvalId: approval.approvalId,
              sessionId: approval.sessionId,
              action: action,
              expectedVersion: approval.version,
              reason: note,
            ),
          ),
        ),
        timeout: const Duration(seconds: 12),
      );
      if (!res.ok || !res.hasDecideApproval()) {
        return ApprovalOutcome(
          ok: false,
          message: res.hasError() ? res.error.message : '审批提交失败',
        );
      }
      final resp = res.decideApproval;
      if (resp.conflict) {
        return ApprovalOutcome(
          ok: false,
          conflict: true,
          approval: resp.hasApproval() ? resp.approval : null,
          message: '该审批已在其他终端处理',
        );
      }
      _approvalCmdIds.remove(key);
      return ApprovalOutcome(
        ok: true,
        idempotentReplay: resp.idempotentReplay,
        approval: resp.hasApproval() ? resp.approval : null,
        message: '已提交审批决定',
      );
    } finally {
      _submittingApprovalIds.remove(approval.approvalId);
      existingTimelineFor(approval.sessionId)
          ?.notifyApprovalSubmittingChanged();
    }
  }

  void clearAll() {
    for (final t in _ackTimers.values) {
      t.cancel();
    }
    _ackTimers.clear();
    for (final tl in _timelines.values) {
      tl.dispose();
    }
    _timelines.clear();
    _attachRefCounts.clear();
    _attachedSessionIds.clear();
    _approvalCmdIds.clear();
    _submittingApprovalIds.clear();
  }

  void dispose() => clearAll();
}
