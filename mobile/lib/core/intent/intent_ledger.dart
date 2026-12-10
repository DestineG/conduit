import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';

enum PendingIntentState {
  inFlight,
  applied,
  failed,
}

/// Overlay record for an in-flight or failed user submission (`SubmitInput`),
/// allowing instant ghost-bubble feedback without optimistically mutating L2 mirrors.
class PendingSubmitIntent {
  PendingSubmitIntent({
    required this.cmdId,
    required this.sessionId,
    required this.text,
    required this.mode,
    required this.createdAtMs,
    this.attachments = const [],
    this.state = PendingIntentState.inFlight,
    this.appliedRev = Int64.ZERO,
    this.disposition = SubmitDisposition.SUBMIT_DISPOSITION_UNSPECIFIED,
    this.errorMessage,
  });

  final String cmdId;
  final String sessionId;
  final String text;
  final SubmitInputMode mode;
  final int createdAtMs;
  final List<AttachmentRef> attachments;
  PendingIntentState state;
  Int64 appliedRev;
  SubmitDisposition disposition;
  String? errorMessage;
}

/// L3 ephemeral overlay ledger tracking in-flight `cmd_id` intents and
/// seamlessly retiring them once the authoritative L2 mirror reaches `applied_rev`.
class IntentLedger extends ChangeNotifier {
  final Map<String, PendingSubmitIntent> _byCmdId = {};
  bool _disposed = false;

  List<PendingSubmitIntent> pendingForSession(String sessionId) {
    final list = _byCmdId.values
        .where((i) => i.sessionId == sessionId)
        .toList()
      ..sort((a, b) => a.createdAtMs.compareTo(b.createdAtMs));
    return list;
  }

  void addInFlight(PendingSubmitIntent intent) {
    _byCmdId[intent.cmdId] = intent;
    _notify();
  }

  void markApplied(
    String cmdId, {
    required Int64 appliedRev,
    required SubmitDisposition disposition,
    Int64? currentMirrorRev,
  }) {
    final intent = _byCmdId[cmdId];
    if (intent == null) return;
    intent.state = PendingIntentState.applied;
    intent.appliedRev = appliedRev;
    intent.disposition = disposition;
    // If queued or mirror already caught up to appliedRev, retire immediately.
    if (disposition == SubmitDisposition.SUBMIT_DISPOSITION_QUEUED ||
        (currentMirrorRev != null &&
            appliedRev > Int64.ZERO &&
            currentMirrorRev >= appliedRev)) {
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
    var removed = false;
    final toRemove = <String>[];
    for (final entry in _byCmdId.entries) {
      final i = entry.value;
      if (i.state == PendingIntentState.applied &&
          (i.appliedRev == Int64.ZERO || i.appliedRev <= hostRev)) {
        toRemove.add(entry.key);
      }
    }
    for (final id in toRemove) {
      _byCmdId.remove(id);
      removed = true;
    }
    if (removed) _notify();
  }

  /// Retires any `applied` intents for [sessionId] once a new user message or
  /// queue update arrives on that session's mirror.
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
    if (_byCmdId.isEmpty) return;
    _byCmdId.clear();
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
