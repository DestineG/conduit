import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/approval.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../link/link_store.dart';

/// Per-session L2 mirror: holds hot live timeline items with per-item
/// `ValueNotifier<Item>` (20 Hz `ItemDelta` updates repaint ONLY that single
/// widget with zero list rebuild), cold older history pages, authoritative
/// `SessionDetail`, `QueueState`, `SessionDraft`, `Approval`s, and `SubagentGraph`.
class SessionMirror extends ChangeNotifier {
  SessionMirror(this.sessionId);

  final String sessionId;

  SessionDetail? _detail;
  QueueState? _queue;
  SessionDraft? _draft;
  SubagentGraph? _subagentGraph;

  final List<Item> _liveItems = [];
  final Map<String, int> _liveIndexById = {};
  final Map<String, ValueNotifier<Item>> _itemNotifiers = {};

  final List<Item> _olderItems = [];
  final Set<String> _olderIds = {};
  bool _hasOlderHistory = false;
  String _oldestCursor = '';
  bool _isLoadingOlder = false;
  String? _olderLoadError;

  final Map<String, Approval> _approvalsById = {};
  Int64 _lastAckedSeq = Int64.ZERO;
  bool _isReplaying = false;
  bool _disposed = false;

  /// Optional callback fired whenever the server pushes an updated `SessionDraft`.
  void Function(SessionDraft draft)? onServerDraftUpdated;

  SessionDetail? get detail => _detail;
  SessionRow? get row => _detail?.hasRow() == true ? _detail!.row : null;
  QueueState? get queue => _queue;
  SessionDraft? get draft => _draft;
  SubagentGraph? get subagentGraph => _subagentGraph;

  List<Item> get liveItems => List.unmodifiable(_liveItems);
  List<Item> get olderItems => List.unmodifiable(_olderItems);
  bool get hasOlderHistory => _hasOlderHistory;
  String get oldestCursor => _oldestCursor;
  bool get isLoadingOlder => _isLoadingOlder;
  String? get olderLoadError => _olderLoadError;
  bool get supportsHistoryPagination =>
      _detail?.capabilities.historyPagination == true;

  Int64 get lastAckedSeq => _lastAckedSeq;
  bool get isReplaying => _isReplaying;

  List<Approval> get pendingApprovals {
    final list =
        _approvalsById.values
            .where((a) => a.state == ApprovalState.APPROVAL_STATE_PENDING)
            .toList()
          ..sort((a, b) => a.requestSeq.compareTo(b.requestSeq));
    return list;
  }

  ValueListenable<Item> notifierForItem(Item item) {
    final existing = _itemNotifiers[item.itemId];
    if (existing != null) return existing;
    final notifier = ValueNotifier<Item>(item);
    _itemNotifiers[item.itemId] = notifier;
    return notifier;
  }

  void setReplaying(bool replaying) {
    if (_isReplaying == replaying) return;
    _isReplaying = replaying;
    _notify();
  }

  void setLoadingOlder(bool loading, {String? error}) {
    _isLoadingOlder = loading;
    _olderLoadError = error;
    _notify();
  }

  void updateRowFromDirectory(SessionRow row) {
    if (_detail == null) {
      _detail = SessionDetail(row: row.deepCopy());
    } else {
      _detail!.row = row.deepCopy();
    }
    _notify();
  }

  void applyQueueState(QueueState queue) {
    if (_queue != null &&
        queue.version > Int64.ZERO &&
        _queue!.version > Int64.ZERO &&
        queue.version < _queue!.version) {
      return;
    }
    _queue = queue.deepCopy();
    _notify();
  }

  void applyDraft(SessionDraft draft) {
    if (_draft != null && draft.rev < _draft!.rev) return;
    _draft = draft.deepCopy();
    onServerDraftUpdated?.call(_draft!);
    _notify();
  }

  void applyDetail(SessionDetail detail) {
    if (_isStale(detail)) return;
    _detail = detail.deepCopy();
    if (_detail!.hasHistory()) {
      _hasOlderHistory = _detail!.history.hasOlder;
      _oldestCursor = _detail!.history.oldestCursor;
    }
    _notify();
  }

  void applyApproval(Approval approval) {
    if (approval.approvalId.isEmpty) return;
    _approvalsById[approval.approvalId] = approval.deepCopy();
    _notify();
  }

  void applySubagentGraph(SubagentGraph graph) {
    _subagentGraph = graph.deepCopy();
    _notify();
  }

  void notifyApprovalSubmittingChanged() => _notify();

  void applySnapshot(SessionSnapshot snap) {
    if (snap.hasDetail() && !_isStale(snap.detail)) {
      _detail = snap.detail.deepCopy();
      if (_detail!.hasHistory()) {
        _hasOlderHistory = _detail!.history.hasOlder;
        _oldestCursor = _detail!.history.oldestCursor;
      }
    }
    if (snap.hasQueue()) {
      _queue = snap.queue.deepCopy();
    }
    if (snap.hasDraft()) {
      _draft = snap.draft.deepCopy();
      onServerDraftUpdated?.call(_draft!);
    }
    if (snap.hasSubagentGraph()) {
      _subagentGraph = snap.subagentGraph.deepCopy();
    }

    _liveItems.clear();
    _liveIndexById.clear();
    final keepIds = <String>{};
    for (final raw in snap.items) {
      final copy = raw.deepCopy();
      keepIds.add(copy.itemId);
      _liveIndexById[copy.itemId] = _liveItems.length;
      _liveItems.add(copy);
      final existing = _itemNotifiers[copy.itemId];
      if (existing != null) {
        existing.value = copy;
      }
    }
    final staleIds = _itemNotifiers.keys
        .where((id) => !keepIds.contains(id))
        .toList();
    for (final id in staleIds) {
      _itemNotifiers.remove(id)?.dispose();
    }

    // Reset cold pages if snapshot seq rolled back (e.g. fresh session replay)
    if (snap.snapshotSeq < _lastAckedSeq) {
      _olderItems.clear();
      _olderIds.clear();
      _olderLoadError = null;
    }

    _approvalsById.clear();
    for (final a in snap.pendingApprovals) {
      _approvalsById[a.approvalId] = a.deepCopy();
    }

    _lastAckedSeq = snap.snapshotSeq;
    _notify();
  }

  void prependOlderItems(
    List<Item> items, {
    required bool hasMore,
    required String nextCursor,
  }) {
    final fresh = <Item>[];
    for (final raw in items) {
      if (_liveIndexById.containsKey(raw.itemId)) continue;
      if (_olderIds.add(raw.itemId)) {
        fresh.add(raw.deepCopy());
      }
    }
    if (fresh.isNotEmpty) {
      _olderItems.insertAll(0, fresh);
    }
    _hasOlderHistory = hasMore;
    _oldestCursor = nextCursor;
    _isLoadingOlder = false;
    _olderLoadError = null;
    _notify();
  }

  void markReplayComplete(Int64 replayToSeq) {
    if (replayToSeq > _lastAckedSeq) {
      _lastAckedSeq = replayToSeq;
    }
    _isReplaying = false;
    _notify();
  }

  /// Applies a live or replayed `SessionEvent`. Returns whether state changed
  /// and whether the change was structural (list-level) vs delta-only (item-level).
  ({bool changed, bool structural}) applyEvent(SessionEvent ev) {
    if (ev.seq > Int64.ZERO && ev.seq <= _lastAckedSeq) {
      return (changed: false, structural: false);
    }
    if (ev.seq > _lastAckedSeq) {
      _lastAckedSeq = ev.seq;
    }

    switch (ev.whichPayload()) {
      case SessionEvent_Payload.itemUpsert:
        final structural = _upsertLiveItem(ev.itemUpsert.item.deepCopy());
        if (structural) _notify();
        return (changed: true, structural: structural);

      case SessionEvent_Payload.itemDelta:
        final delta = ev.itemDelta;
        final structural = _applyItemDelta(delta, ev.seq);
        if (structural) _notify();
        return (changed: true, structural: structural);

      case SessionEvent_Payload.approvalRequested:
        final a = ev.approvalRequested.approval;
        _approvalsById[a.approvalId] = a.deepCopy();
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.approvalResolved:
        final a = ev.approvalResolved.approval;
        _approvalsById[a.approvalId] = a.deepCopy();
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.detailPatch:
        _applyDetailPatch(ev.detailPatch);
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.turnStarted:
      case SessionEvent_Payload.turnCompleted:
      case SessionEvent_Payload.vendorExtension:
        _notify();
        return (changed: true, structural: true);

      case SessionEvent_Payload.notSet:
        return (changed: false, structural: false);
    }
  }

  bool _upsertLiveItem(Item incoming) {
    final idx = _liveIndexById[incoming.itemId];
    if (idx != null) {
      final prev = _liveItems[idx];
      // Preserve accumulated streaming text/terminal/attachments when a lightweight
      // terminal upsert omits them.
      if (incoming.text.isEmpty && prev.text.isNotEmpty) {
        incoming.text = prev.text;
      }
      if (incoming.hasTerminal() &&
          incoming.terminal.chunkText.isEmpty &&
          prev.hasTerminal() &&
          prev.terminal.chunkText.isNotEmpty) {
        incoming.terminal.chunkText = prev.terminal.chunkText;
      }
      if (incoming.startedAtMs == Int64.ZERO &&
          prev.startedAtMs != Int64.ZERO) {
        incoming.startedAtMs = prev.startedAtMs;
      }
      if (incoming.attachments.isEmpty && prev.attachments.isNotEmpty) {
        incoming.attachments.addAll(prev.attachments);
      }
      final statusChanged = prev.status != incoming.status;
      final retryChanged =
          prev.hasRetryInfo() != incoming.hasRetryInfo() ||
          (prev.hasRetryInfo() &&
              incoming.hasRetryInfo() &&
              (prev.retryInfo.isRetrying != incoming.retryInfo.isRetrying ||
                  prev.retryInfo.retryingAttempt !=
                      incoming.retryInfo.retryingAttempt ||
                  prev.retryInfo.recoveredAttempts !=
                      incoming.retryInfo.recoveredAttempts));
      _liveItems[idx] = incoming;
      final notifier = _itemNotifiers[incoming.itemId];
      if (notifier != null) {
        notifier.value = incoming;
      }
      // Status change (e.g. IN_PROGRESS -> COMPLETED) may allow step grouping!
      return statusChanged || retryChanged;
    }

    _liveIndexById[incoming.itemId] = _liveItems.length;
    _liveItems.add(incoming);
    final notifier = _itemNotifiers[incoming.itemId];
    if (notifier != null) {
      notifier.value = incoming;
    }
    return true;
  }

  bool _applyItemDelta(ItemDeltaEvent delta, Int64 seq) {
    final idx = _liveIndexById[delta.itemId];
    if (idx == null) {
      final created = Item(
        itemId: delta.itemId,
        kind: delta.kind,
        status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
        text: delta.textDelta,
        lastSeq: seq,
      );
      if (delta.terminalChunk.isNotEmpty) {
        created.terminal = TerminalOutputData(chunkText: delta.terminalChunk);
      }
      _liveIndexById[created.itemId] = _liveItems.length;
      _liveItems.add(created);
      return true;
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
    updated.lastSeq = seq;
    _liveItems[idx] = updated;

    final notifier = _itemNotifiers[delta.itemId];
    if (notifier != null) {
      notifier.value = updated;
    }
    // Zero list-level rebuilds for pure streaming deltas!
    return false;
  }

  bool _isStale(SessionDetail next) =>
      next.headSeq < (_detail?.headSeq ?? Int64.ZERO);

  void _applyDetailPatch(SessionDetailPatch patch) {
    if (patch.hasDetail() && _isStale(patch.detail)) return;
    if (patch.hasDetail()) {
      _detail = patch.detail.deepCopy();
      if (_detail!.hasHistory()) {
        _hasOlderHistory = _detail!.history.hasOlder;
        _oldestCursor = _detail!.history.oldestCursor;
      }
    }
    if (patch.hasQueue()) {
      applyQueueState(patch.queue);
    }
    if (patch.hasDraft()) {
      _draft = patch.draft.deepCopy();
      onServerDraftUpdated?.call(_draft!);
    }
    if (patch.hasConfig()) {
      _detail ??= SessionDetail();
      _detail!.config = patch.config.deepCopy();
    }
    if (patch.pendingAccountSwitchCleared) {
      _detail?.clearPendingAccountSwitch();
    } else if (patch.hasPendingAccountSwitch()) {
      _detail ??= SessionDetail();
      _detail!.pendingAccountSwitch = patch.pendingAccountSwitch.deepCopy();
    }
    if (patch.replaceRuns || patch.runs.isNotEmpty) {
      _detail ??= SessionDetail();
      _detail!.runs
        ..clear()
        ..addAll(patch.runs.map((r) => r.deepCopy()));
    }
    if (patch.hasCapabilities()) {
      _detail ??= SessionDetail();
      _detail!.capabilities = patch.capabilities.deepCopy();
    }
    if (patch.activeAccountId.isNotEmpty) {
      _detail ??= SessionDetail();
      if (!_detail!.hasRow()) _detail!.row = SessionRow(sessionId: sessionId);
      _detail!.row.accountId = patch.activeAccountId;
    }
    if (patch.hasContextUsage()) {
      _detail ??= SessionDetail();
      _detail!.contextUsage = patch.contextUsage.deepCopy();
    }
    if (patch.hasSubagentGraph()) {
      _subagentGraph = patch.subagentGraph.deepCopy();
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

/// Manages up to 24 LRU [SessionMirror] instances, `AttachSession`/`DetachSession`
/// subscriptions, upward history pagination, and debounced `EventAck`.
class SessionMirrorHub {
  SessionMirrorHub({required this.linkStore});

  static const int maxCachedMirrors = 24;

  final LinkStore linkStore;

  final Map<String, SessionMirror> _mirrors = {};
  final Set<String> _attachedIds = {};
  final Map<String, Timer> _ackTimers = {};
  final Set<String> _submittingApprovalIds = {};
  bool _disposed = false;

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
    final created = SessionMirror(sessionId);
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
      _mirrors.remove(oldestKey)?.dispose();
    }
  }

  Future<void> attachSession(
    String sessionId, {
    bool preferSnapshot = true,
  }) async {
    _attachedIds.add(sessionId);
    final mirror = mirrorFor(sessionId);
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) return;

    final hostId = linkStore.activeHost?.hostId ?? '';
    var afterSeq = mirror.lastAckedSeq;
    if (afterSeq == Int64.ZERO && hostId.isNotEmpty) {
      afterSeq = await linkStore.store.loadLastAckedSeq(hostId, sessionId);
    }

    mirror.setReplaying(true);
    try {
      final res = await conn.sendCommand(
        Command(
          attachSession: AttachSessionRequest(
            sessionId: sessionId,
            afterSeq: afterSeq,
            preferSnapshot: preferSnapshot,
          ),
        ),
      );
      if (!res.ok) {
        mirror.setReplaying(false);
        return;
      }
      final resp = res.attachSession;
      if (resp.hasDetail()) {
        mirror.applyDetail(resp.detail);
      }
      if (!resp.willSendSnapshot &&
          (resp.replayToSeq == Int64.ZERO ||
              resp.replayFromSeq > resp.replayToSeq)) {
        mirror.setReplaying(false);
      }
    } catch (_) {
      mirror.setReplaying(false);
    }
  }

  Future<void> detachSession(String sessionId) async {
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
    final ids = List<String>.of(_attachedIds);
    for (final sid in ids) {
      if (_disposed) return;
      await attachSession(sid, preferSnapshot: true);
    }
  }

  Future<void> fetchOlderHistory(String sessionId, {int limit = 60}) async {
    final mirror = existingFor(sessionId);
    if (mirror == null || !mirror.hasOlderHistory || mirror.isLoadingOlder) {
      return;
    }
    final conn = linkStore.activeConnection;
    if (conn == null || !conn.isConnected) return;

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
      final page = res.fetchHistoryPage;
      mirror.prependOlderItems(
        page.items,
        hasMore: page.hasMore,
        nextCursor: page.nextCursor,
      );
    } catch (e) {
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
      if (resp.hasApproval()) {
        existingFor(approval.sessionId)?.applyApproval(resp.approval);
      }
      return resp;
    } finally {
      _submittingApprovalIds.remove(approval.approvalId);
      existingFor(approval.sessionId)?.notifyApprovalSubmittingChanged();
    }
  }

  void scheduleAckAndPersist(String sessionId, Int64 seq) {
    if (seq <= Int64.ZERO) return;
    _ackTimers[sessionId]?.cancel();
    _ackTimers[sessionId] = Timer(const Duration(milliseconds: 500), () {
      if (_disposed) return;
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
    for (final t in _ackTimers.values) {
      t.cancel();
    }
    _ackTimers.clear();
    for (final m in _mirrors.values) {
      m.dispose();
    }
    _mirrors.clear();
    _attachedIds.clear();
    _submittingApprovalIds.clear();
  }

  void dispose() {
    _disposed = true;
    clearAll();
  }
}
