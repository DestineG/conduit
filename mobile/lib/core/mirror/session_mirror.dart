import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/approval.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';

export 'session_mirror_hub.dart';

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

  int _historyEpoch = 0;
  int get historyEpoch => _historyEpoch;
  final List<Item> _olderItems = [];
  final Set<String> _olderIds = {};
  bool _hasOlderHistory = false;
  bool _paginationOwnedBySnapshot = false;
  String _oldestCursor = '';
  bool _isLoadingOlder = false;
  String? _olderLoadError;

  final Map<String, Approval> _approvalsById = {};
  Int64 _lastAckedSeq = Int64.ZERO;
  bool _isReplaying = false;
  bool _hasSnapshot = false;
  bool _completedReplay = false;
  bool get canResume =>
      _hasSnapshot &&
      _completedReplay &&
      !isReplaying &&
      _baseline == null &&
      _lastAckedSeq > Int64.ZERO;
  void invalidateResume() {
    _hasSnapshot = false;
    _completedReplay = false;
  }

  bool _disposed = false;
  bool _outOfSync = false;
  bool get outOfSync => _outOfSync;
  String? _attachError;
  String? get attachError => _attachError;

  void attachFailed(String message) {
    invalidateResume();
    revokeBaseline();
    _outOfSync = true;
    _isReplaying = false;
    _attachError = message;
    _notify();
  }

  void attachAccepted() {
    if (_attachError == null) return;
    _attachError = null;
    _notify();
  }

  VoidCallback? onSequenceGap;

  // A crash can lose the last uncommitted events without changing host epoch.
  // Superseding a promise must leave the first actual snapshot free to roll back.
  int? _appliedGeneration;
  ({int generation, Int64? head})? _baseline;

  void authorizeBaseline(int generation, Int64? head) {
    if (_disposed || _appliedGeneration == generation) return;
    _baseline = (generation: generation, head: head);
  }

  void revokeBaseline() => _baseline = null;

  void _requireSnapshot() {
    if (_outOfSync) return;
    _outOfSync = true;
    _isReplaying = true;
    _notify();
    onSequenceGap?.call();
  }

  // Preserve the notifier identity held by a mounted session page.
  bool removed = false;
  void resetEpoch() {
    invalidateResume();
    _historyEpoch++;
    revokeBaseline();
    _detail = null;
    _queue = null;
    _draft = null;
    _subagentGraph = null;
    _liveItems.clear();
    _liveIndexById.clear();
    for (final notifier in _itemNotifiers.values) {
      notifier.dispose();
    }
    _itemNotifiers.clear();
    _approvalsById.clear();
    _olderItems.clear();
    _olderIds.clear();
    _hasOlderHistory = false;
    _paginationOwnedBySnapshot = false;
    _oldestCursor = '';
    _isLoadingOlder = false;
    _olderLoadError = null;
    _lastAckedSeq = Int64.ZERO;
    _attachError = null;
    _outOfSync = true;
    _isReplaying = true;
    _notify();
  }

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
  bool get isReplaying => _isReplaying || _outOfSync;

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
    if (replaying) _completedReplay = false;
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
    if (row?.sourceReadOnly == true) return;
    if (_draft != null && draft.rev < _draft!.rev) return;
    _draft = draft.deepCopy();
    onServerDraftUpdated?.call(_draft!);
    _notify();
  }

  bool applyDetail(SessionDetail detail) {
    if (_disposed || _outOfSync || _isStale(detail)) return false;
    _replaceDetail(detail);
    _notify();
    return true;
  }

  void _replaceDetail(SessionDetail detail, {bool fromSnapshot = false}) {
    _detail = detail.deepCopy();
    // Actor details describe the original window, which may differ from
    // the trimmed snapshot or the pages already loaded on this device.
    if (detail.hasHistory() && (fromSnapshot || !_paginationOwnedBySnapshot)) {
      _hasOlderHistory = detail.history.hasOlder;
      _oldestCursor = detail.history.oldestCursor;
    }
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

  Item _readItem(Item raw) {
    final copy = raw.deepCopy();
    if (row?.sourceReadOnly == true) copy.attachments.clear();
    return copy;
  }

  bool applySnapshot(SessionSnapshot snap) {
    if (_disposed || _attachError != null) return false;
    final baseline = _baseline;
    if (baseline?.head != null && snap.snapshotSeq != baseline!.head) {
      return false;
    }
    final rollback =
        snap.snapshotSeq < _lastAckedSeq ||
        snap.snapshotSeq < (_detail?.headSeq ?? Int64.ZERO) ||
        (snap.hasDetail() && _isStale(snap.detail));
    if (rollback) {
      if (baseline == null ||
          !snap.hasDetail() ||
          snap.detail.headSeq != snap.snapshotSeq ||
          (snap.detail.hasRow() && snap.detail.row.sessionId != sessionId)) {
        return false;
      }
      _subagentGraph = null;
    }
    _historyEpoch++;
    // A page cursor belongs to the older items being discarded. Only a
    // retained live window can carry its cursor across an omitted history.
    if (rollback || _olderItems.isNotEmpty) {
      _oldestCursor = '';
      _hasOlderHistory = false;
    }
    _olderItems.clear();
    _olderIds.clear();
    _olderLoadError = null;
    _isLoadingOlder = false;

    revokeBaseline();
    _outOfSync = false;
    _paginationOwnedBySnapshot = true;
    if (snap.hasDetail()) _replaceDetail(snap.detail, fromSnapshot: true);
    _queue = snap.hasQueue() ? snap.queue.deepCopy() : null;
    _draft = null;
    if (row?.sourceReadOnly != true && snap.hasDraft()) {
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
      final copy = _readItem(raw);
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

    _approvalsById.clear();
    for (final a in snap.pendingApprovals) {
      _approvalsById[a.approvalId] = a.deepCopy();
    }

    _hasSnapshot = snap.hasDetail() && snap.detail.row.sessionId == sessionId;
    _completedReplay = false;
    _lastAckedSeq = snap.snapshotSeq;
    if (baseline != null) _appliedGeneration = baseline.generation;
    _notify();
    return true;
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
        fresh.add(_readItem(raw));
      }
    }
    if (fresh.isNotEmpty) {
      _olderItems.insertAll(0, fresh);
    }
    _paginationOwnedBySnapshot = true;
    _hasOlderHistory = hasMore;
    _oldestCursor = nextCursor;
    _isLoadingOlder = false;
    _olderLoadError = null;
    _notify();
  }

  bool markReplayComplete(Int64 replayToSeq, {SessionDetail? authoritative}) {
    if (_baseline != null || _outOfSync || replayToSeq < _lastAckedSeq) {
      return false;
    }
    if (replayToSeq > _lastAckedSeq) {
      _requireSnapshot();
      return false;
    }
    if (authoritative != null && !_isStale(authoritative)) {
      _replaceDetail(authoritative);
    }
    _isReplaying = false;
    _completedReplay = true;
    _notify();
    return true;
  }

  /// Applies a live or replayed `SessionEvent`. Returns whether state changed
  /// and whether the change was structural (list-level) vs delta-only (item-level).
  ({bool changed, bool structural}) applyEvent(SessionEvent ev) {
    if (_disposed ||
        _outOfSync ||
        (ev.seq > Int64.ZERO && ev.seq <= _lastAckedSeq)) {
      return (changed: false, structural: false);
    }
    if (ev.seq > _lastAckedSeq + Int64.ONE) {
      _requireSnapshot();
      return (changed: false, structural: false);
    }
    if (ev.hasDetailPatch() &&
        ((ev.detailPatch.hasDetail() && _isStale(ev.detailPatch.detail)) ||
            ev.seq < (_detail?.headSeq ?? Int64.ZERO))) {
      return (changed: false, structural: false);
    }
    if (ev.seq > _lastAckedSeq) {
      revokeBaseline();
      _lastAckedSeq = ev.seq;
    }

    switch (ev.whichPayload()) {
      case SessionEvent_Payload.itemUpsert:
        final structural = _upsertLiveItem(_readItem(ev.itemUpsert.item));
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

  // Preserve accumulated content when a partial live update promotes a row.
  bool _promoteOlder(String id) {
    if (!_olderIds.contains(id)) return false;
    final index = _olderItems.indexWhere((item) => item.itemId == id);
    // Promote the suffix together so every established neighbour stays in order.
    _liveItems.insertAll(0, _olderItems.getRange(index, _olderItems.length));
    _olderIds.removeAll(_olderItems.skip(index).map((item) => item.itemId));
    _olderItems.removeRange(index, _olderItems.length);
    for (var i = 0; i < _liveItems.length; i++) {
      _liveIndexById[_liveItems[i].itemId] = i;
    }
    return true;
  }

  bool _upsertLiveItem(Item incoming) {
    final promoted = _promoteOlder(incoming.itemId);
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
      return promoted || statusChanged || retryChanged;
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
    final promoted = _promoteOlder(delta.itemId);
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
    return promoted;
  }

  bool _isStale(SessionDetail next) =>
      next.headSeq < (_detail?.headSeq ?? Int64.ZERO) ||
      next.headSeq < _lastAckedSeq;

  void _applyDetailPatch(SessionDetailPatch patch) {
    if (patch.hasDetail()) {
      _replaceDetail(patch.detail);
    }
    if (patch.hasQueue()) {
      applyQueueState(patch.queue);
    }
    if (row?.sourceReadOnly != true && patch.hasDraft()) {
      _draft = patch.draft.deepCopy();
      onServerDraftUpdated?.call(_draft!);
    }
    if (patch.hasConfig()) {
      _detail ??= SessionDetail();
      _detail!.config = patch.config.deepCopy();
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
