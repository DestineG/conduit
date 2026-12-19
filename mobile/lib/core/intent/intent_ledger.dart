import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';

enum PendingIntentState { inFlight, applied, failed }

/// Overlay record for an in-flight or failed user submission (`SubmitInput`),
/// allowing instant ghost-bubble feedback without optimistically mutating L2 mirrors.
class PendingSubmitIntent {
  PendingSubmitIntent({
    required this.cmdId,
    required this.sessionId,
    required this.text,
    required this.mode,
    required this.createdAtMs,
    List<AttachmentRef> attachments = const [],
    Map<String, File> localPreviewFiles = const {},
    this.baseDraftRev = Int64.ZERO,
    this.clearDraft = true,
    this.state = PendingIntentState.inFlight,
    this.appliedRev = Int64.ZERO,
    this.turnId = '',
    this.disposition = SubmitDisposition.SUBMIT_DISPOSITION_UNSPECIFIED,
    this.errorMessage,
  }) : attachments = List.unmodifiable(
         attachments.map((a) => a.deepCopy()..freeze()),
       ),
       localPreviewFiles = Map.unmodifiable(localPreviewFiles);

  final Int64 baseDraftRev;
  final bool clearDraft;
  Command toCommand() => Command(
    cmdId: cmdId,
    sentAtMs: Int64(createdAtMs),
    submitInput: SubmitInputRequest(
      sessionId: sessionId,
      text: text,
      mode: mode,
      blobIds: attachments.map((a) => a.blobId).where((id) => id.isNotEmpty),
      baseDraftRev: baseDraftRev,
      clearDraft: clearDraft,
    ),
  );

  final String cmdId;
  final String sessionId;
  final String text;
  final SubmitInputMode mode;
  final int createdAtMs;
  final List<AttachmentRef> attachments;
  final Map<String, File> localPreviewFiles;
  PendingIntentState state;
  Int64 appliedRev;
  String turnId;
  SubmitDisposition disposition;
  String? errorMessage;
}

/// L3 ephemeral overlay ledger tracking in-flight `cmd_id` intents and
/// seamlessly retiring them once the authoritative L2 mirror receives the
/// corresponding `USER_MESSAGE` event, `turnId`, or `applied_rev`.
class IntentLedger extends ChangeNotifier {
  static const int _maxSeenTurnIdsPerSession = 32;

  final Map<String, PendingSubmitIntent> _byCmdId = {};
  final Map<String, List<String>> _seenTurnIdsBySession = {};
  bool _disposed = false;

  List<PendingSubmitIntent> pendingForSession(String sessionId) {
    final list = _byCmdId.values.where((i) => i.sessionId == sessionId).toList()
      ..sort((a, b) => a.createdAtMs.compareTo(b.createdAtMs));
    return list;
  }

  PendingSubmitIntent addInFlight(PendingSubmitIntent intent) {
    final original = _byCmdId[intent.cmdId];
    if (original != null &&
        (original.sessionId != intent.sessionId ||
            original.state != PendingIntentState.failed)) {
      throw StateError('此指令已提交');
    }
    final current = original ?? intent;
    current.state = PendingIntentState.inFlight;
    current.errorMessage = null;
    _byCmdId[current.cmdId] = current;
    _notify();
    return current;
  }

  void _recordSeenTurnId(String sessionId, String turnId) {
    if (sessionId.isEmpty || turnId.isEmpty) return;
    final list = _seenTurnIdsBySession.putIfAbsent(sessionId, () => []);
    if (list.contains(turnId)) return;
    list.add(turnId);
    while (list.length > _maxSeenTurnIdsPerSession) {
      list.removeAt(0);
    }
  }

  bool _hasSeenTurnId(String sessionId, String turnId) {
    if (sessionId.isEmpty || turnId.isEmpty) return false;
    return _seenTurnIdsBySession[sessionId]?.contains(turnId) ?? false;
  }

  void markApplied(
    String cmdId, {
    required Int64 appliedRev,
    required SubmitDisposition disposition,
    String turnId = '',
    Int64? currentHostRev,
  }) {
    final intent = _byCmdId[cmdId];
    if (intent == null) return;
    intent.state = PendingIntentState.applied;
    intent.appliedRev = appliedRev;
    intent.turnId = turnId;
    intent.disposition = disposition;

    final alreadySeenTurn = _hasSeenTurnId(intent.sessionId, turnId);
    final revReached =
        currentHostRev != null &&
        appliedRev > Int64.ZERO &&
        currentHostRev >= appliedRev;
    if (disposition == SubmitDisposition.SUBMIT_DISPOSITION_QUEUED ||
        disposition == SubmitDisposition.SUBMIT_DISPOSITION_INPUT_ANSWERED ||
        alreadySeenTurn ||
        revReached) {
      _byCmdId.remove(cmdId);
    }
    _notify();
  }

  void markFailed(String cmdId, String errorMessage) {
    final intent = _byCmdId[cmdId];
    if (intent == null) return;
    intent.state = PendingIntentState.failed;
    intent.errorMessage = errorMessage;
    _notify();
  }

  void dismiss(String cmdId) {
    if (_byCmdId.remove(cmdId) != null) {
      _notify();
    }
  }

  /// Retires any `applied` intents whose `appliedRev <= hostRev`.
  void reconcileHostRev(Int64 hostRev) {
    final toRemove = <String>[];
    for (final entry in _byCmdId.entries) {
      final i = entry.value;
      if (i.state == PendingIntentState.applied &&
          (i.appliedRev == Int64.ZERO || i.appliedRev <= hostRev)) {
        toRemove.add(entry.key);
      }
    }
    if (toRemove.isEmpty) return;
    for (final id in toRemove) {
      _byCmdId.remove(id);
    }
    _notify();
  }

  /// Reconciles an incoming authoritative `USER_MESSAGE` item (from either a
  /// live `SessionEvent` or a `SessionSnapshot`) against both `inFlight` and
  /// `applied` intents (never `failed`):
  /// 1. Records `turnId` in the per-session ring buffer (32 cap).
  /// 2. First attempts exact `turnId` match.
  /// 3. Otherwise retires AT MOST ONE earliest FIFO intent matching trimmed
  ///    text (or matching non-zero attachment count for image-only messages).
  void reconcileUserMessageEvent({
    required String sessionId,
    String turnId = '',
    String text = '',
    int attachmentCount = 0,
  }) {
    _recordSeenTurnId(sessionId, turnId);

    final candidates =
        _byCmdId.values
            .where(
              (i) =>
                  i.sessionId == sessionId &&
                  i.state != PendingIntentState.failed,
            )
            .toList()
          ..sort((a, b) => a.createdAtMs.compareTo(b.createdAtMs));
    if (candidates.isEmpty) return;

    if (turnId.isNotEmpty) {
      for (final c in candidates) {
        if (c.turnId == turnId) {
          _byCmdId.remove(c.cmdId);
          _notify();
          return;
        }
      }
    }

    final normText = text.trim();
    for (final c in candidates) {
      final cText = c.text.trim();
      final textMatches =
          normText.isNotEmpty &&
          cText.isNotEmpty &&
          (cText == normText || normText.startsWith(cText));
      final attachOnlyMatches =
          normText.isEmpty &&
          cText.isEmpty &&
          attachmentCount > 0 &&
          c.attachments.length == attachmentCount;
      if (textMatches || attachOnlyMatches) {
        _byCmdId.remove(c.cmdId);
        _notify();
        return;
      }
    }
  }

  /// Retires any `applied` intents for [sessionId] once a queue update arrives.
  void reconcileSessionEvent(String sessionId) {
    final toRemove = <String>[];
    for (final entry in _byCmdId.entries) {
      final i = entry.value;
      if (i.sessionId == sessionId && i.state == PendingIntentState.applied) {
        toRemove.add(entry.key);
      }
    }
    if (toRemove.isEmpty) return;
    for (final id in toRemove) {
      _byCmdId.remove(id);
    }
    _notify();
  }

  void clear() {
    if (_byCmdId.isEmpty && _seenTurnIdsBySession.isEmpty) return;
    _byCmdId.clear();
    _seenTurnIdsBySession.clear();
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
