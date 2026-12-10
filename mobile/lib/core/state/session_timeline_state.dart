import 'package:fixnum/fixnum.dart';

import '../../gen/proto/conduit/v1/approval.pb.dart';
import '../../gen/proto/conduit/v1/event.pb.dart';
import '../../gen/proto/conduit/v1/session.pb.dart';
import 'session_metadata.dart';

/// Pure, deterministic timeline state for a single Conduit [Session].
///
/// Strictly separates cold paginated history ([olderItems]) from the live
/// hot-zone timeline ([liveItems]) so loading older history never triggers
/// live-tail auto-scroll or alters `lastAckedSeq`.
class SessionTimelineState {
  SessionTimelineState({
    required this.sessionId,
    Session? session,
    Int64? initialLastSeq,
  })  : _session = session?.deepCopy(),
        _lastAckedSeq = initialLastSeq ?? Int64.ZERO {
    if (_session != null) {
      _syncHistoryCursorFromMetadata(
        SessionMetadata.parse(_session!.metadataJson),
        forceOverwrite: true,
      );
    }
  }

  static const String historyExtensionNamespace = 'conduit.history.v1';

  final String sessionId;
  Session? _session;
  Int64 _lastAckedSeq;
  bool _isReplaying = false;

  /// Chronological cold history items (oldest at index 0, closest to hot zone at end).
  final List<Item> _olderItems = [];
  final Set<String> _olderItemIds = {};
  bool _hasOlderHistory = false;
  String _oldestCursor = '';
  bool _isLoadingOlder = false;
  String? _olderLoadError;

  /// Hot-zone live/snapshot items (below `_centerKey` in CustomScrollView).
  final List<Item> _liveItems = [];
  final Map<String, int> _itemIndexById = {};
  final List<Approval> _pendingApprovals = [];
  final List<Approval> _resolvedApprovals = [];

  Session? get session => _session;
  Int64 get lastAckedSeq => _lastAckedSeq;
  bool get isReplaying => _isReplaying;

  /// Cold paginated history in chronological order (oldest first).
  List<Item> get olderItems => List.unmodifiable(_olderItems);

  /// Live hot-zone timeline items in chronological order.
  List<Item> get liveItems => List.unmodifiable(_liveItems);

  /// Backwards-compatible alias for [liveItems].
  List<Item> get items => liveItems;

  bool get hasOlderHistory => _hasOlderHistory;
  String get oldestCursor => _oldestCursor;
  bool get isLoadingOlder => _isLoadingOlder;
  String? get olderLoadError => _olderLoadError;

  bool get supportsHistoryPagination {
    final s = _session;
    if (s == null || !s.hasCapabilities()) return false;
    return s.capabilities.extensions.contains(historyExtensionNamespace);
  }

  List<Approval> get pendingApprovals => List.unmodifiable(_pendingApprovals);
  List<Approval> get resolvedApprovals => List.unmodifiable(_resolvedApprovals);

  void updateSessionMeta(Session session) {
    _session = session.deepCopy();
    _syncHistoryCursorFromMetadata(
      SessionMetadata.parse(_session!.metadataJson),
      forceOverwrite: false,
    );
  }

  void setReplaying(bool value) {
    _isReplaying = value;
  }

  void setLoadingOlder(bool value) {
    _isLoadingOlder = value;
    if (value) {
      _olderLoadError = null;
    }
  }

  void setOlderLoadError(String? error) {
    _isLoadingOlder = false;
    _olderLoadError = error;
  }

  /// Clears local replay cursor & older history before a forced full resync
  /// (e.g. when gateway DB was reset and `headSeq < lastAckedSeq`).
  void resetForResync() {
    _lastAckedSeq = Int64.ZERO;
    _olderItems.clear();
    _olderItemIds.clear();
    _hasOlderHistory = false;
    _oldestCursor = '';
    _olderLoadError = null;
    _isLoadingOlder = false;
    _liveItems.clear();
    _itemIndexById.clear();
    _pendingApprovals.clear();
  }

  /// Replaces hot-zone timeline with a gateway-materialized [SessionSnapshot].
  ///
  /// Unconditionally sets `_lastAckedSeq = snapshot.snapshotSeq` (P0-2) so
  /// cursor rollbacks after gateway DB rebuilds never drop subsequent events.
  /// Preserves already-loaded [olderItems] unless [resetOlderHistory] is true.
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
    }

    _liveItems.clear();
    _itemIndexById.clear();
    for (final item in snapshot.items) {
      final copy = item.deepCopy();
      _itemIndexById[copy.itemId] = _liveItems.length;
      _liveItems.add(copy);
    }

    // Deduplicate any cold history items that now appear in the hot snapshot.
    if (_olderItems.isNotEmpty) {
      _olderItems.removeWhere((it) {
        if (_itemIndexById.containsKey(it.itemId)) {
          _olderItemIds.remove(it.itemId);
          return true;
        }
        return false;
      });
    }

    _pendingApprovals.clear();
    for (final approval in snapshot.pendingApprovals) {
      if (approval.state == ApprovalState.APPROVAL_STATE_PENDING) {
        _pendingApprovals.add(approval.deepCopy());
      }
    }

    // P0-2: Unconditional assignment handles both forward catch-up and DB reset.
    _lastAckedSeq = snapshot.snapshotSeq;

    if (_session != null) {
      _syncHistoryCursorFromMetadata(
        SessionMetadata.parse(_session!.metadataJson),
        forceOverwrite: shouldResetOlder || _olderItems.isEmpty,
      );
    }
  }

  /// Prepends a chronologically-ordered page of older items (oldest first,
  /// closest to hot zone last) without modifying `lastAckedSeq`.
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
              _itemIndexById.containsKey(id))) {
        continue;
      }
      if (id.isNotEmpty) {
        seenInPage.add(id);
        _olderItemIds.add(id);
      }
      filtered.add(item.deepCopy());
    }

    if (filtered.isNotEmpty) {
      _olderItems.insertAll(0, filtered);
    }
    _hasOlderHistory = hasMore;
    _oldestCursor = nextCursor;
    _isLoadingOlder = false;
    _olderLoadError = null;
  }

  /// Applies a single ordered [SessionEvent].
  /// Returns `true` if the event mutated state, `false` if deduplicated.
  bool applyEvent(SessionEvent event) {
    if (event.seq > Int64.ZERO && event.seq <= _lastAckedSeq) {
      return false;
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
          _session!.status = changed.currentStatus;
        }
        return true;

      case SessionEvent_Payload.turnStarted:
        if (_session != null) {
          _session!.status = SessionStatus.SESSION_STATUS_RUNNING;
        }
        return true;

      case SessionEvent_Payload.turnCompleted:
        final completed = event.turnCompleted;
        if (_session != null) {
          if (completed.hasUsage()) {
            _session!.usage = completed.usage.deepCopy();
          }
          if (completed.errorMessage.isNotEmpty) {
            _session!.status = SessionStatus.SESSION_STATUS_ERROR;
            _upsertItem(
              Item(
                itemId: 'turn-err-${event.seq}',
                turnId: completed.turnId,
                kind: ItemKind.ITEM_KIND_SYSTEM_NOTICE,
                status: ItemStatus.ITEM_STATUS_FAILED,
                text: completed.errorMessage,
                startedAtMs: event.tsMs,
                updatedAtMs: event.tsMs,
                lastSeq: event.seq,
              ),
            );
          }
        }
        return true;

      case SessionEvent_Payload.itemStarted:
        final started = event.itemStarted.item.deepCopy();
        if (started.lastSeq == Int64.ZERO) {
          started.lastSeq = event.seq;
        }
        _upsertItem(started);
        return true;

      case SessionEvent_Payload.itemDelta:
        final delta = event.itemDelta;
        final existingIdx = _itemIndexById[delta.itemId];
        if (existingIdx != null) {
          final existing = _liveItems[existingIdx];
          if (delta.textDelta.isNotEmpty) {
            existing.text = '${existing.text}${delta.textDelta}';
          }
          if (delta.terminalChunk.isNotEmpty) {
            if (!existing.hasTerminal()) {
              existing.terminal = TerminalOutputData();
            }
            existing.terminal.chunkText =
                '${existing.terminal.chunkText}${delta.terminalChunk}';
          }
          existing.updatedAtMs = event.tsMs;
          existing.lastSeq = event.seq;
        } else {
          final created = Item(
            itemId: delta.itemId,
            turnId: event.turnId,
            kind: delta.kind == ItemKind.ITEM_KIND_UNSPECIFIED
                ? ItemKind.ITEM_KIND_MARKDOWN
                : delta.kind,
            status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
            text: delta.textDelta,
            startedAtMs: event.tsMs,
            updatedAtMs: event.tsMs,
            lastSeq: event.seq,
          );
          if (delta.terminalChunk.isNotEmpty) {
            created.terminal = TerminalOutputData(
              chunkText: delta.terminalChunk,
            );
          }
          _upsertItem(created);
        }
        return true;

      case SessionEvent_Payload.itemCompleted:
        final done = event.itemCompleted.item.deepCopy();
        if (done.lastSeq == Int64.ZERO) {
          done.lastSeq = event.seq;
        }
        // Preserve accumulated text/terminal if completed payload omitted it.
        final existingIdx = _itemIndexById[done.itemId];
        if (existingIdx != null) {
          final prev = _liveItems[existingIdx];
          if (done.text.isEmpty && prev.text.isNotEmpty) {
            done.text = prev.text;
          }
          if (done.hasTerminal() &&
              prev.hasTerminal() &&
              done.terminal.chunkText.isEmpty &&
              prev.terminal.chunkText.isNotEmpty) {
            done.terminal.chunkText = prev.terminal.chunkText;
          }
        }
        _upsertItem(done);
        return true;

      case SessionEvent_Payload.approvalRequested:
        final approval = event.approvalRequested.approval.deepCopy();
        _upsertPendingApproval(approval);
        if (_session != null) {
          _session!.status = SessionStatus.SESSION_STATUS_WAITING_APPROVAL;
          _session!.pendingApprovalCount = _pendingApprovals.length;
        }
        return true;

      case SessionEvent_Payload.approvalResolved:
        final resolved = event.approvalResolved.approval.deepCopy();
        applyApprovalResolution(resolved);
        return true;

      case SessionEvent_Payload.extension_18:
        final ext = event.extension_18;
        if (ext.fallbackMarkdown.isNotEmpty) {
          _upsertItem(
            Item(
              itemId: 'ext-${event.seq}',
              turnId: event.turnId,
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              status: ItemStatus.ITEM_STATUS_COMPLETED,
              text: ext.fallbackMarkdown,
              startedAtMs: event.tsMs,
              updatedAtMs: event.tsMs,
              lastSeq: event.seq,
            ),
          );
        }
        return true;

      case SessionEvent_Payload.sessionControlsChanged:
        final ctrlEv = event.sessionControlsChanged;
        if (ctrlEv.hasSession()) {
          updateSessionMeta(ctrlEv.session);
        } else if (_session != null) {
          if (ctrlEv.hasActiveModel()) {
            _session!.activeModel = ctrlEv.activeModel.deepCopy();
            if (ctrlEv.activeModel.displayLabel.isNotEmpty) {
              _session!.modelName = ctrlEv.activeModel.displayLabel;
            } else if (ctrlEv.activeModel.modelId.isNotEmpty) {
              _session!.modelName = ctrlEv.activeModel.modelId;
            }
          }
          if (ctrlEv.activeSettings.isNotEmpty) {
            _session!.activeSettings
              ..clear()
              ..addAll(ctrlEv.activeSettings.map((e) => e.deepCopy()));
          }
          if (ctrlEv.controlRevision.isNotEmpty) {
            _session!.controlRevision = ctrlEv.controlRevision;
          }
        }
        return true;

      case SessionEvent_Payload.notSet:
        return false;
    }
  }

  /// Removes a resolved approval from pending and records it in recent resolutions.
  void applyApprovalResolution(Approval resolved) {
    _pendingApprovals.removeWhere((a) => a.approvalId == resolved.approvalId);
    _resolvedApprovals.removeWhere((a) => a.approvalId == resolved.approvalId);
    _resolvedApprovals.insert(0, resolved.deepCopy());
    if (_resolvedApprovals.length > 20) {
      _resolvedApprovals.removeLast();
    }
    if (_session != null) {
      _session!.pendingApprovalCount = _pendingApprovals.length;
      if (_pendingApprovals.isEmpty &&
          _session!.status == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        _session!.status = SessionStatus.SESSION_STATUS_RUNNING;
      }
    }
  }

  void markReplayComplete(Int64 replayToSeq) {
    _isReplaying = false;
    if (replayToSeq > _lastAckedSeq) {
      _lastAckedSeq = replayToSeq;
    }
  }

  void _syncHistoryCursorFromMetadata(
    SessionMetadata meta, {
    required bool forceOverwrite,
  }) {
    if (forceOverwrite || (_olderItems.isEmpty && _oldestCursor.isEmpty)) {
      _hasOlderHistory = meta.hasOlderHistory;
      _oldestCursor = meta.oldestCursor;
    }
  }

  void _upsertItem(Item item) {
    final idx = _itemIndexById[item.itemId];
    if (idx != null) {
      _liveItems[idx] = item;
    } else {
      _itemIndexById[item.itemId] = _liveItems.length;
      _liveItems.add(item);
    }
  }

  void _upsertPendingApproval(Approval approval) {
    if (approval.state != ApprovalState.APPROVAL_STATE_PENDING) {
      applyApprovalResolution(approval);
      return;
    }
    final idx = _pendingApprovals
        .indexWhere((a) => a.approvalId == approval.approvalId);
    if (idx >= 0) {
      _pendingApprovals[idx] = approval;
    } else {
      _pendingApprovals.add(approval);
    }
  }
}
