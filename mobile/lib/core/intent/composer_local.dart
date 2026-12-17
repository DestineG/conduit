import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../link/conduit_connection.dart';

/// Represents a local or server-restored attachment staged in the composer.
class LocalPendingAttachment {
  LocalPendingAttachment({
    required this.id,
    required this.filename,
    required this.mimeType,
    required this.sizeBytes,
    required this.isImage,
    this.file,
    this.uploadedBlobId,
    this.remoteFilePath,
    this.sha256Hex,
    this.uploading = false,
    this.uploadProgress = 0,
    this.uploadError,
  });

  final String id;
  final String filename;
  final String mimeType;
  final int sizeBytes;
  final bool isImage;
  final File? file;
  String? uploadedBlobId;
  String? remoteFilePath;
  String? sha256Hex;
  bool uploading;
  double uploadProgress;
  String? uploadError;
  Future<void>? uploadFuture;

  bool get isUploaded => uploadedBlobId != null && uploadedBlobId!.isNotEmpty;

  AttachmentRef toAttachmentRef() => AttachmentRef(
    blobId: uploadedBlobId ?? '',
    filename: filename,
    mimeType: mimeType,
    sizeBytes: Int64(sizeBytes),
    sha256Hex: sha256Hex ?? '',
    filePath: remoteFilePath ?? '',
    isImage: isImage,
  );
}

class _SessionComposerState {
  String text = '';
  final List<LocalPendingAttachment> attachments = [];
  int editGen = 0;
  Int64 adoptedBaseRev = Int64.ZERO;
  Int64 seenRev = Int64.ZERO;
  bool dirty = false;
  bool composingIme = false;
  Timer? debounceTimer;
  int clearEpoch = 0;
  bool submitting = false;
  Future<PutDraftResponse?>? inFlightPut;
}

/// L3 ephemeral composer manager: 120fps local typing + IME composition guard
/// + 800ms debounced `PutDraft` sync + non-destructive merge adoption +
/// one-time migration of legacy `conduit.ui.drafts.v1` SharedPreferences drafts.
class ComposerLocal extends ChangeNotifier {
  ComposerLocal({
    required ConduitConnection? Function() connectionGetter,
    this.selfDeviceIdGetter,
    this.debounceDuration = const Duration(milliseconds: 800),
  }) : _getConn = connectionGetter;

  static const String legacyDraftsPrefKey = 'conduit.ui.drafts.v1';

  final ConduitConnection? Function() _getConn;
  final String? Function()? selfDeviceIdGetter;
  final Duration debounceDuration;

  final Map<String, _SessionComposerState> _states = {};
  bool _disposed = false;
  bool _legacyMigrated = false;

  /// Callback fired when a remote draft or merge updates [sessionId]'s text so
  /// an attached `TextEditingController` can sync without fighting IME.
  void Function(String sessionId, String newText, {bool merged})?
  onTextSyncedFromServer;

  _SessionComposerState _stateFor(String sessionId) =>
      _states.putIfAbsent(sessionId, _SessionComposerState.new);

  String textFor(String sessionId) => _states[sessionId]?.text ?? '';

  Int64 draftRevFor(String sessionId) =>
      _states[sessionId]?.seenRev ?? Int64.ZERO;

  Int64 adoptedBaseRevFor(String sessionId) =>
      _states[sessionId]?.adoptedBaseRev ?? Int64.ZERO;

  int editGenFor(String sessionId) => _states[sessionId]?.editGen ?? 0;

  bool isDirtyFor(String sessionId) => _states[sessionId]?.dirty ?? false;

  List<LocalPendingAttachment> attachmentsFor(String sessionId) =>
      List.unmodifiable(_states[sessionId]?.attachments ?? const []);

  bool hasContentFor(String sessionId) {
    final s = _states[sessionId];
    if (s == null) return false;
    return s.text.trim().isNotEmpty || s.attachments.isNotEmpty;
  }

  void setComposingIme(String sessionId, bool composing) {
    _stateFor(sessionId).composingIme = composing;
  }

  /// Called on every keystroke in the composer. Schedules an 800ms debounced
  /// `PutDraft` sync to the gateway.
  void setLocalText(String sessionId, String text, {bool scheduleSync = true}) {
    final s = _stateFor(sessionId);
    if (s.text == text) return;
    s.editGen++;
    s.text = text;
    s.dirty = true;
    if (scheduleSync) {
      _schedulePutDraft(sessionId);
    }
    _notify();
  }

  void addAttachments(
    String sessionId,
    List<LocalPendingAttachment> items, {
    bool scheduleSync = true,
  }) {
    if (items.isEmpty) return;
    final s = _stateFor(sessionId);
    s.editGen++;
    s.attachments.addAll(items);
    s.dirty = true;
    if (scheduleSync) {
      _schedulePutDraft(sessionId);
    }
    _notify();
  }

  void removeAttachment(String sessionId, String attachmentId) {
    final s = _states[sessionId];
    if (s == null) return;
    s.editGen++;
    s.attachments.removeWhere((a) => a.id == attachmentId);
    s.dirty = true;
    _schedulePutDraft(sessionId);
    _notify();
  }

  void notifyAttachmentProgress() => _notify();

  /// Pause writes and briefly wait for the last confirmed server revision.
  Future<void> prepareForSubmit(String sessionId) async {
    final s = _stateFor(sessionId);
    s.debounceTimer?.cancel();
    s.submitting = true;
    await s.inFlightPut?.timeout(
      const Duration(milliseconds: 600),
      onTimeout: () => null,
    );
  }

  void finishSubmit(String sessionId) {
    final s = _states[sessionId];
    if (s == null || !s.submitting) return;
    s.submitting = false;
    if (s.dirty) _schedulePutDraft(sessionId);
  }

  void reconcileSubmittedDraft(
    String sessionId,
    SessionDraft draft, {
    required String submittedText,
  }) {
    finishSubmit(sessionId);
    final s = _stateFor(sessionId);
    if (draft.rev < s.seenRev) return;
    s.seenRev = draft.rev;
    if (draft.text.isEmpty && draft.attachments.isEmpty) {
      // A successful submit confirms the empty editor as the next save base.
      if (!s.dirty &&
          !s.composingIme &&
          s.text.isEmpty &&
          s.attachments.isEmpty) {
        s.adoptedBaseRev = draft.rev;
      }
      return;
    }
    if ((draft.updatedByDevice.isEmpty && draft.attachments.isEmpty) ||
        draft.updatedByDevice == selfDeviceIdGetter?.call() ||
        (draft.text.trim() == submittedText.trim() &&
            draft.attachments.isEmpty) ||
        s.dirty ||
        s.composingIme ||
        s.text.isNotEmpty) {
      return;
    }
    applyServerDraft(draft.deepCopy()..sessionId = sessionId);
  }

  void clearLocal(String sessionId, {Int64? nextServerRev}) {
    final s = _states[sessionId];
    if (s == null) return;
    s.debounceTimer?.cancel();
    s.debounceTimer = null;
    s.editGen++;
    s.clearEpoch++;
    s.adoptedBaseRev = Int64.ZERO;
    s.inFlightPut = null;
    s.composingIme = false;
    s.text = '';
    s.attachments.clear();
    s.dirty = false;
    if (nextServerRev != null && nextServerRev > s.seenRev) {
      s.seenRev = nextServerRev;
    }
    _notify();
  }

  void applyPulledDraft(String sessionId, SessionDraft draft, int editGen) {
    final s = _stateFor(sessionId);
    if (draft.rev < s.seenRev) return;
    if (s.editGen != editGen || s.composingIme || s.dirty) {
      // Keep the old base so the next save merges with the pulled content.
      s.seenRev = draft.rev;
      return;
    }
    applyServerDraft(draft, forceAdopt: true);
  }

  /// Adopts a server-pushed `SessionDraft` from `SessionSnapshot` or
  /// `SessionDetailPatch`. Silently applies when clean and not IME-composing.
  void applyServerDraft(
    SessionDraft draft, {
    bool forceAdopt = false,
    bool merged = false,
  }) {
    if (draft.sessionId.isEmpty) return;
    final s = _stateFor(draft.sessionId);
    if (draft.rev < s.seenRev && !forceAdopt) return;
    if (draft.rev > s.seenRev) s.seenRev = draft.rev;
    if (s.submitting) return;

    // Filter self-device echo: advance rev only without disturbing local cursor.
    final selfId = selfDeviceIdGetter?.call();
    if (!forceAdopt &&
        selfId != null &&
        selfId.isNotEmpty &&
        draft.updatedByDevice == selfId) {
      return;
    }

    if (!forceAdopt && (s.dirty || s.composingIme)) {
      // Keep local text while user is typing; next PutDraft will perform
      // gateway-side non-destructive merge.
      return;
    }

    s.debounceTimer?.cancel();
    s.debounceTimer = null;
    s.adoptedBaseRev = draft.rev;
    s.text = draft.text;
    s.dirty = false;

    // Reconcile server attachments while preserving any local File handles
    final existingByBlob = <String, LocalPendingAttachment>{
      for (final a in s.attachments)
        if (a.uploadedBlobId != null && a.uploadedBlobId!.isNotEmpty)
          a.uploadedBlobId!: a,
    };
    s.attachments
      ..clear()
      ..addAll(
        draft.attachments.map((ref) {
          final existing = existingByBlob[ref.blobId];
          if (existing != null) return existing;
          return LocalPendingAttachment(
            id: 'srv_${ref.blobId}_${ref.filename}',
            filename: ref.filename.isNotEmpty ? ref.filename : '附件',
            mimeType: ref.mimeType.isNotEmpty
                ? ref.mimeType
                : 'application/octet-stream',
            sizeBytes: ref.sizeBytes.toInt(),
            isImage: ref.isImage,
            uploadedBlobId: ref.blobId,
            remoteFilePath: ref.filePath.isNotEmpty ? ref.filePath : null,
            sha256Hex: ref.sha256Hex.isNotEmpty ? ref.sha256Hex : null,
          );
        }),
      );

    onTextSyncedFromServer?.call(draft.sessionId, s.text, merged: merged);
    _notify();
  }

  void _schedulePutDraft(String sessionId) {
    final s = _stateFor(sessionId);
    s.debounceTimer?.cancel();
    s.debounceTimer = Timer(debounceDuration, () {
      unawaited(flushDraft(sessionId));
    });
  }

  /// Immediately flushes any pending dirty draft to the gateway via `PutDraft`.
  Future<PutDraftResponse?> flushDraft(String sessionId) async {
    final s = _states[sessionId];
    if (s == null || !s.dirty || s.submitting || _disposed) return null;
    if (s.inFlightPut != null) return s.inFlightPut;
    final pending = s.inFlightPut = _put(sessionId, s);
    try {
      return await pending;
    } finally {
      if (identical(s.inFlightPut, pending)) s.inFlightPut = null;
    }
  }

  Future<PutDraftResponse?> _put(
    String sessionId,
    _SessionComposerState s,
  ) async {
    final epochAtStart = s.clearEpoch;
    s.debounceTimer?.cancel();
    s.debounceTimer = null;

    final conn = _getConn();
    if (conn == null || !conn.isConnected) return null;

    final blobIds = s.attachments
        .where((a) => a.isUploaded)
        .map((a) => a.uploadedBlobId!)
        .toList();
    final sentText = s.text;
    final baseRev = s.adoptedBaseRev;

    try {
      final res = await conn.sendCommand(
        Command(
          putDraft: PutDraftRequest(
            sessionId: sessionId,
            baseRev: baseRev,
            text: sentText,
            attachmentBlobIds: blobIds,
          ),
        ),
      );
      if (!res.ok || !res.hasPutDraft() || _disposed) return null;
      final resp = res.putDraft;
      if (resp.hasDraft()) {
        final serverDraft = resp.draft;
        // Late acknowledgements still advance the revision, including merges.
        if (serverDraft.rev > s.seenRev) {
          s.seenRev = serverDraft.rev;
        }
        if (s.clearEpoch != epochAtStart ||
            serverDraft.rev < s.seenRev ||
            _states[sessionId] != s) {
          return resp;
        }
        final unchanged =
            s.text == sentText &&
            listEquals(
              blobIds,
              s.attachments.map((a) => a.uploadedBlobId).toList(),
            );
        if (!unchanged) {
          if (!s.submitting && s.attachments.every((a) => a.isUploaded)) {
            _schedulePutDraft(sessionId);
          }
        } else if (!resp.merged &&
            serverDraft.text == sentText &&
            listEquals(
              blobIds,
              serverDraft.attachments.map((a) => a.blobId).toList(),
            )) {
          s.adoptedBaseRev = serverDraft.rev;
          s.dirty = false;
          _notify();
        } else if (resp.merged &&
            !s.submitting &&
            !s.composingIme &&
            serverDraft.text.isNotEmpty) {
          applyServerDraft(
            serverDraft.deepCopy()..sessionId = sessionId,
            forceAdopt: true,
            merged: true,
          );
        }
      }
      return resp;
    } catch (_) {
      return null;
    }
  }

  Future<void> flushAllDirty() async {
    final ids = _states.entries
        .where((e) => e.value.dirty)
        .map((e) => e.key)
        .toList();
    for (final sid in ids) {
      await flushDraft(sid);
    }
  }

  /// One-time migration of legacy v1/v2 SharedPreferences drafts
  /// (`conduit.ui.drafts.v1`) to the v3 gateway via `PutDraft(baseRev: 0)`.
  Future<void> migrateLegacyDraftsOnce() async {
    if (_legacyMigrated || _disposed) return;
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    _legacyMigrated = true;

    try {
      final prefs = await SharedPreferences.getInstance();
      final raw = prefs.getString(legacyDraftsPrefKey);
      if (raw == null || raw.isEmpty) return;
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) {
        await prefs.remove(legacyDraftsPrefKey);
        return;
      }
      var allMigrated = true;
      for (final entry in decoded.entries) {
        final sid = entry.key.trim();
        final text = entry.value?.toString() ?? '';
        if (sid.isEmpty || text.trim().isEmpty) continue;
        try {
          await conn.sendCommand(
            Command(
              putDraft: PutDraftRequest(
                sessionId: sid,
                baseRev: Int64.ZERO,
                text: text,
              ),
            ),
          );
        } catch (_) {
          allMigrated = false;
        }
      }
      if (allMigrated) {
        await prefs.remove(legacyDraftsPrefKey);
      }
    } catch (_) {
      // Non-fatal in headless tests without SharedPreferences binding.
    }
  }

  void clearAll() {
    for (final s in _states.values) {
      s.debounceTimer?.cancel();
    }
    _states.clear();
    _notify();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    for (final s in _states.values) {
      s.debounceTimer?.cancel();
    }
    _states.clear();
    super.dispose();
  }
}
