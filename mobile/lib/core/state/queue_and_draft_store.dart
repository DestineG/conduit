import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../gen/proto/conduit/v2/event.pb.dart';
import '../transport/conduit_connection.dart';

typedef QueueConnGetter = ConduitConnection? Function();

/// Local unsent attachment staged in a session's composer tray.
class PendingAttachment {
  const PendingAttachment({
    required this.filename,
    required this.mimeType,
    this.bytes,
    this.file,
    this.sizeBytes = 0,
    required this.isImage,
    this.uploadedBlobId,
    this.remoteFilePath,
  });

  final String filename;
  final String mimeType;
  final Uint8List? bytes;
  final File? file;
  final int sizeBytes;
  final bool isImage;
  final String? uploadedBlobId;
  final String? remoteFilePath;
}

/// Manages first-class v2 message queues (`ListQueuedTurns`/`EnqueueTurn`/
/// `RemoveQueuedTurn`/`FlushQueueNow`/`ResumeQueue`) with monotonic
/// `queue_version` anti-overwrite, persisted text drafts, and per-session
/// staged attachments / model / setting overrides.
class QueueAndDraftStore extends ChangeNotifier {
  QueueAndDraftStore({required QueueConnGetter connectionGetter})
      : _getConn = connectionGetter;

  static const _uuid = Uuid();
  static const String _prefDraftsKey = 'conduit.ui.drafts.v1';
  static const int _maxDraftEntries = 50;
  static const int _maxDraftLength = 16384;
  static const int maxAttachmentsPerTurn = 9;

  final QueueConnGetter _getConn;
  bool _disposed = false;

  final Map<String, QueueState> _queues = {};
  final Map<String, Int64> _queueVersions = {};
  final Map<String, String> _drafts = {};
  final Map<String, List<PendingAttachment>> _pendingAttachments = {};
  final Map<String, ModelSelection?> _pendingNextTurnModel = {};
  final Map<String, List<SettingValue>> _pendingNextTurnSettings = {};

  QueueState? queueStateFor(String sessionId) => _queues[sessionId];
  List<QueuedTurn> queuedTurnsFor(String sessionId) =>
      List.unmodifiable(_queues[sessionId]?.items ?? const <QueuedTurn>[]);
  bool isQueuePaused(String sessionId) => _queues[sessionId]?.paused ?? false;
  String draftFor(String sessionId) => _drafts[sessionId] ?? '';
  bool hasDraft(String sessionId) =>
      (_drafts[sessionId] ?? '').trim().isNotEmpty;

  List<PendingAttachment> pendingAttachmentsFor(String sessionId) =>
      List.unmodifiable(_pendingAttachments[sessionId] ?? const []);
  ModelSelection? pendingNextTurnModelFor(String sessionId) =>
      _pendingNextTurnModel[sessionId];
  List<SettingValue> pendingNextTurnSettingsFor(String sessionId) =>
      List.unmodifiable(_pendingNextTurnSettings[sessionId] ?? const []);

  Future<void> loadDrafts() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final raw = prefs.getString(_prefDraftsKey);
      if (raw == null || raw.isEmpty) return;
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return;
      _drafts.clear();
      decoded.forEach((k, v) {
        if (v is String && v.trim().isNotEmpty) {
          _drafts[k] =
              v.length > _maxDraftLength ? v.substring(0, _maxDraftLength) : v;
        }
      });
      _notify();
    } catch (e) {
      debugPrint('[QueueAndDraftStore] loadDrafts skipped: $e');
    }
  }

  /// Persists draft text for [sessionId]. Never calls `notifyListeners()` when
  /// [notify] is false (safe to invoke from `State.dispose()`!).
  void setDraft(String sessionId, String text, {bool notify = false}) {
    final trimmed = text.trim();
    if (trimmed.isEmpty) {
      if (_drafts.remove(sessionId) != null) {
        if (notify) _notify();
        unawaited(_saveDrafts());
      }
      return;
    }
    final bounded = text.length > _maxDraftLength
        ? text.substring(0, _maxDraftLength)
        : text;
    if (_drafts[sessionId] == bounded) return;
    _drafts.remove(sessionId);
    _drafts[sessionId] = bounded;
    while (_drafts.length > _maxDraftEntries) {
      _drafts.remove(_drafts.keys.first);
    }
    if (notify) _notify();
    unawaited(_saveDrafts());
  }

  void clearDraft(String sessionId) => setDraft(sessionId, '', notify: true);

  void addPendingAttachments(
    String sessionId,
    Iterable<PendingAttachment> items,
  ) {
    final list = _pendingAttachments.putIfAbsent(sessionId, () => []);
    for (final item in items) {
      if (list.length >= maxAttachmentsPerTurn) break;
      if (item.uploadedBlobId != null &&
          item.uploadedBlobId!.isNotEmpty &&
          list.any((p) => p.uploadedBlobId == item.uploadedBlobId)) {
        continue;
      }
      list.add(item);
    }
    _notify();
  }

  void removePendingAttachmentAt(String sessionId, int index) {
    final list = _pendingAttachments[sessionId];
    if (list == null || index < 0 || index >= list.length) return;
    list.removeAt(index);
    _notify();
  }

  void clearPendingAttachments(String sessionId) {
    if ((_pendingAttachments[sessionId] ?? const []).isEmpty) return;
    _pendingAttachments.remove(sessionId);
    _notify();
  }

  void setPendingNextTurnModel(String sessionId, ModelSelection? model) {
    if (model == null) {
      _pendingNextTurnModel.remove(sessionId);
    } else {
      _pendingNextTurnModel[sessionId] = model;
    }
    _notify();
  }

  void putPendingNextTurnSetting(String sessionId, SettingValue val) {
    final list = _pendingNextTurnSettings.putIfAbsent(sessionId, () => []);
    list.removeWhere((e) => e.key == val.key);
    list.add(val);
    _notify();
  }

  void clearPendingOverrides(String sessionId) {
    _pendingNextTurnModel.remove(sessionId);
    _pendingNextTurnSettings.remove(sessionId);
    _notify();
  }

  /// Applies an authoritative [QueueState] respecting monotonic `queue_version`.
  void applyQueueState(QueueState state) {
    final sid = state.sessionId;
    if (sid.isEmpty) return;
    final current = _queueVersions[sid] ?? Int64.ZERO;
    if (state.queueVersion < current) return;
    _queueVersions[sid] = state.queueVersion;
    _queues[sid] = state.deepCopy();
    _notify();
  }

  void resetVersionsOnReconnect() {
    _queueVersions.clear();
  }

  void clearHostState() {
    _queues.clear();
    _queueVersions.clear();
    _notify();
  }

  Future<QueueState?> listQueuedTurns(String sessionId) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return _queues[sessionId];
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        listQueuedTurns: ListQueuedTurnsRequest(sessionId: sessionId),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (!res.ok || !res.hasListQueuedTurns()) return _queues[sessionId];
    applyQueueState(res.listQueuedTurns.queue);
    return _queues[sessionId];
  }

  Future<QueueState> enqueueTurn(
    String sessionId,
    String prompt, {
    List<String>? attachmentBlobIds,
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        enqueueTurn: EnqueueTurnRequest(
          sessionId: sessionId,
          prompt: prompt.trim(),
          attachmentBlobIds: attachmentBlobIds,
          modelOverride: modelOverride,
          settingOverrides: settingOverrides,
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasEnqueueTurn()) {
      throw StateError(res.hasError() ? res.error.message : '加入队列失败');
    }
    applyQueueState(res.enqueueTurn.queue);
    return res.enqueueTurn.queue;
  }

  Future<void> removeQueuedTurn(String sessionId, String queueId) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        removeQueuedTurn: RemoveQueuedTurnRequest(
          sessionId: sessionId,
          queueId: queueId,
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (res.ok && res.hasRemoveQueuedTurn()) {
      applyQueueState(res.removeQueuedTurn.queue);
    }
  }

  Future<void> flushQueueNow(String sessionId, {String queueId = ''}) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        flushQueueNow: FlushQueueNowRequest(
          sessionId: sessionId,
          queueId: queueId,
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok) {
      throw StateError(res.hasError() ? res.error.message : '立即发送失败');
    }
    if (res.hasFlushQueueNow()) {
      applyQueueState(res.flushQueueNow.queue);
    }
  }

  Future<void> resumeQueue(String sessionId) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        resumeQueue: ResumeQueueRequest(sessionId: sessionId),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (res.ok && res.hasResumeQueue()) {
      applyQueueState(res.resumeQueue.queue);
    }
  }

  Future<void> _saveDrafts() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString(_prefDraftsKey, jsonEncode(_drafts));
    } catch (e) {
      debugPrint('[QueueAndDraftStore] saveDrafts skipped: $e');
    }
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
