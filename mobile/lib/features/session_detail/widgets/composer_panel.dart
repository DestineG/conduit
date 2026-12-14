import 'dart:async';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import '../../../core/conduit_scope.dart';
import '../../../core/intent/composer_local.dart';
import '../../../core/link/rpc_exception.dart';
import '../../../core/mirror/session_mirror.dart';
import '../../../gen/proto/conduit/v3/account.pb.dart';
import '../../../gen/proto/conduit/v3/approval.pbenum.dart';
import '../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import '../../accounts/account_switch_sheet.dart';
import '../../controls/control_bar.dart';
import 'file_preview_page.dart';
import 'queue_bar.dart';
import 'remote_image_gallery_page.dart';

/// Active slash command token located immediately before the collapsed cursor.
class ActiveSlashToken {
  const ActiveSlashToken({
    required this.start,
    required this.end,
    required this.query,
  });

  /// Inclusive index of the leading `/` or `／`.
  final int start;

  /// Exclusive end index (current collapsed cursor offset).
  final int end;

  /// Lowercased query substring after `/` up to [end].
  final String query;

  @override
  bool operator ==(Object other) =>
      other is ActiveSlashToken &&
      other.start == start &&
      other.end == end &&
      other.query == query;

  @override
  int get hashCode => Object.hash(start, end, query);
}

bool _isSlashQueryCodeUnit(int cu) {
  return (cu >= 0x30 && cu <= 0x39) || // 0-9
      (cu >= 0x41 && cu <= 0x5A) || // A-Z
      (cu >= 0x61 && cu <= 0x7A) || // a-z
      cu == 0x5F || // _
      cu == 0x2D; // -
}

bool _isBlockedSlashPrefixCodeUnit(int cu) {
  return (cu >= 0x30 && cu <= 0x39) || // 0-9
      (cu >= 0x41 && cu <= 0x5A) || // A-Z
      (cu >= 0x61 && cu <= 0x7A) || // a-z
      cu == 0x5F || // _
      cu == 0x2E || // .
      cu == 0x3A || // :
      cu == 0x2F || // /
      cu == 0x5C || // \
      cu == 0x7E || // ~
      cu == 0x2D; // -
}

/// Detects an active `/token` (half-width `/` or full-width `／`) ending at the
/// collapsed cursor in [text]. Returns `null` when the selection is expanded or
/// when the preceding character indicates a path/URL (`https://`, `file:///`,
/// `/usr/bin`, `D:/path`, `a/b`, `./foo`, `~/bar`).
ActiveSlashToken? detectActiveSlashToken(String text, TextSelection selection) {
  if (text.isEmpty) return null;
  if (selection.isValid && !selection.isCollapsed) return null;
  final cursor =
      selection.isValid ? selection.baseOffset.clamp(0, text.length) : text.length;
  if (cursor == 0) return null;

  var i = cursor - 1;
  while (i >= 0 && _isSlashQueryCodeUnit(text.codeUnitAt(i))) {
    i--;
  }
  if (i < 0) return null;
  final slashCu = text.codeUnitAt(i);
  if (slashCu != 0x2F && slashCu != 0xFF0F) return null; // '/' or '／'
  if (i > 0 && _isBlockedSlashPrefixCodeUnit(text.codeUnitAt(i - 1))) {
    return null;
  }
  return ActiveSlashToken(
    start: i,
    end: cursor,
    query: text.substring(i + 1, cursor).toLowerCase(),
  );
}

/// Thin L3 Session Composer Panel:
/// - **NEVER** branches send vs enqueue on `phase == ...`! Primary send tap
///   ALWAYS sends `SubmitInput(SUBMIT_INPUT_MODE_AUTO)` so the gateway actor
///   atomically arbitrates execution vs queueing.
/// - Long-press send button opens explicit intent sheet (`ENQUEUE`, `STEER`
///   when `caps.steer == true`, `INTERRUPT_AND_SEND`).
/// - 800ms debounced `PutDraft` sync via [ComposerLocal] with IME composition
///   guard & non-destructive merge.
/// - Quota Exhausted one-tap switch recovery bar above the composer.
/// - Slash command autocomplete (Enter selects first match without sending).
/// - Multi-image & file upload with full-screen preview on pending/queued items.
class SessionComposerPanel extends StatefulWidget {
  const SessionComposerPanel({
    super.key,
    required this.scope,
    required this.sessionId,
    required this.mirror,
    required this.catalog,
    required this.promptController,
    required this.promptFocusNode,
    this.onEnsureCatalog,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final SessionMirror mirror;
  final ControlCatalog? catalog;
  final TextEditingController promptController;
  final FocusNode promptFocusNode;
  final VoidCallback? onEnsureCatalog;

  @override
  State<SessionComposerPanel> createState() => _SessionComposerPanelState();
}

class _SessionComposerPanelState extends State<SessionComposerPanel> {
  static const _uuid = Uuid();
  final ImagePicker _imagePicker = ImagePicker();

  bool _slashMenuOpen = false;
  String _slashQuery = '';
  ActiveSlashToken? _activeSlashToken;
  TextEditingValue _prevTextValue = TextEditingValue.empty;
  bool _handlingSlashReplace = false;
  bool _queueExpanded = false;
  int _lastQueueCount = 0;
  bool _submitting = false;
  bool _cancellingRequest = false;
  bool _switchingSuggestedAccount = false;
  final Set<String> _busyCommands = <String>{};

  Future<void> _runCommand(
    String lockKey,
    Future<void> Function() action, {
    String? errorPrefix,
  }) async {
    if (_busyCommands.contains(lockKey)) return;
    _busyCommands.add(lockKey);
    final messenger = ScaffoldMessenger.of(context);
    try {
      await action();
    } catch (e) {
      if (mounted) {
        final detailMsg = e is ConduitRpcException ? e.message : '$e';
        showConduitSnackBar(
          messenger,
          errorPrefix != null ? '$errorPrefix: $detailMsg' : detailMsg,
        );
      }
    } finally {
      _busyCommands.remove(lockKey);
    }
  }

  @override
  void initState() {
    super.initState();
    widget.promptController.addListener(_onTextChanged);
    widget.promptFocusNode.addListener(_onFocusChanged);
    widget.scope.composer.onTextSyncedFromServer = _onServerTextSynced;
    final initial = widget.scope.composer.textFor(widget.sessionId);
    if (initial.isNotEmpty && widget.promptController.text != initial) {
      widget.promptController.text = initial;
    }
    _prevTextValue = widget.promptController.value;
  }

  @override
  void dispose() {
    if (widget.scope.composer.onTextSyncedFromServer == _onServerTextSynced) {
      widget.scope.composer.onTextSyncedFromServer = null;
    }
    widget.promptController.removeListener(_onTextChanged);
    widget.promptFocusNode.removeListener(_onFocusChanged);
    unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    super.dispose();
  }

  void _onServerTextSynced(
    String sessionId,
    String newText, {
    bool merged = false,
  }) {
    if (!mounted || sessionId != widget.sessionId) return;
    if (widget.promptController.text != newText) {
      widget.promptController.value = TextEditingValue(
        text: newText,
        selection: TextSelection.collapsed(offset: newText.length),
      );
    }
    if (merged) {
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '已合并来自其他设备的最新草稿',
      );
    }
  }

  void _onFocusChanged() {
    if (!widget.promptFocusNode.hasFocus) {
      unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    }
  }

  void _onTextChanged() {
    final val = widget.promptController.value;
    final prevVal = _prevTextValue;
    _prevTextValue = val;

    final isComposing = val.composing.isValid && !val.composing.isCollapsed;
    widget.scope.composer.setComposingIme(widget.sessionId, isComposing);
    widget.scope.composer.setLocalText(widget.sessionId, val.text);

    if (_handlingSlashReplace) return;

    // Android soft keyboard Enter (`TextInputAction.newline`): when the slash
    // menu is open and the user inserts a single `\n` right at the end of the
    // active slash token (outside IME composition), select the first candidate
    // instead of inserting a newline.
    final prevToken = _activeSlashToken;
    if (!isComposing &&
        _slashMenuOpen &&
        prevToken != null &&
        val.text.length == prevVal.text.length + 1 &&
        val.selection.isValid &&
        val.selection.isCollapsed &&
        val.selection.baseOffset == prevToken.end + 1 &&
        prevToken.end <= prevVal.text.length &&
        val.text.codeUnitAt(prevToken.end) == 0x0A &&
        val.text.substring(0, prevToken.end) ==
            prevVal.text.substring(0, prevToken.end) &&
        val.text.substring(prevToken.end + 1) ==
            prevVal.text.substring(prevToken.end)) {
      final candidates = _filteredSlashCommandsFor(prevToken.query);
      if (candidates.isNotEmpty) {
        unawaited(
          _selectSlashCommand(
            candidates.first,
            tokenOverride: ActiveSlashToken(
              start: prevToken.start,
              end: prevToken.end + 1,
              query: prevToken.query,
            ),
          ),
        );
        return;
      }
    }

    // Slash command detection at collapsed cursor (supports start, mid-line,
    // after newline, or directly after CJK/punctuation, while ignoring paths/URLs).
    final token = detectActiveSlashToken(val.text, val.selection);
    if (token != null) {
      if (widget.catalog == null) {
        widget.onEnsureCatalog?.call();
      }
      if (!_slashMenuOpen ||
          _slashQuery != token.query ||
          _activeSlashToken != token) {
        setState(() {
          _slashMenuOpen = true;
          _slashQuery = token.query;
          _activeSlashToken = token;
        });
      }
    } else if (_slashMenuOpen || _activeSlashToken != null) {
      setState(() {
        _slashMenuOpen = false;
        _slashQuery = '';
        _activeSlashToken = null;
      });
    }
  }

  void _dismissSlashMenu() {
    if (!_slashMenuOpen && _activeSlashToken == null) return;
    setState(() {
      _slashMenuOpen = false;
      _slashQuery = '';
      _activeSlashToken = null;
    });
  }

  List<SlashCommand> _filteredSlashCommandsFor(String query) {
    final cmds = widget.catalog?.slashCommands ?? const <SlashCommand>[];
    final available = cmds.where((c) => c.available).toList();
    if (query.isEmpty) return available;
    return available
        .where(
          (c) =>
              c.name.toLowerCase().contains(query) ||
              c.description.toLowerCase().contains(query),
        )
        .toList();
  }

  List<SlashCommand> _filteredSlashCommands() =>
      _filteredSlashCommandsFor(_slashQuery);

  Future<void> _selectSlashCommand(
    SlashCommand cmd, {
    ActiveSlashToken? tokenOverride,
  }) async {
    final curVal = widget.promptController.value;
    final token = tokenOverride ??
        _activeSlashToken ??
        detectActiveSlashToken(curVal.text, curVal.selection);
    final before = token != null
        ? curVal.text.substring(0, token.start.clamp(0, curVal.text.length))
        : '';
    final after = token != null
        ? curVal.text.substring(token.end.clamp(0, curVal.text.length))
        : '';
    final isSoleToken = before.trim().isEmpty && after.trim().isEmpty;

    setState(() {
      _slashMenuOpen = false;
      _slashQuery = '';
      _activeSlashToken = null;
    });

    if (isSoleToken &&
        cmd.executionMode ==
            SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION &&
        cmd.behavior ==
            SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND) {
      _handlingSlashReplace = true;
      try {
        widget.promptController.clear();
        _prevTextValue = widget.promptController.value;
      } finally {
        _handlingSlashReplace = false;
      }
      widget.scope.composer.clearLocal(widget.sessionId);
      final messenger = ScaffoldMessenger.of(context);
      try {
        final resp = await widget.scope.commands.executeSlashCommand(
          sessionId: widget.sessionId,
          commandName: cmd.name,
        );
        if (mounted && resp.message.isNotEmpty) {
          showConduitSnackBar(messenger, resp.message);
        }
      } catch (e) {
        if (mounted) showConduitSnackBar(messenger, '执行命令失败: $e');
      }
      return;
    }

    final insertion = '/${cmd.name} ';
    final nextText = '$before$insertion$after';
    final nextOffset = before.length + insertion.length;
    _handlingSlashReplace = true;
    try {
      widget.promptController.value = TextEditingValue(
        text: nextText,
        selection: TextSelection.collapsed(offset: nextOffset),
      );
      _prevTextValue = widget.promptController.value;
    } finally {
      _handlingSlashReplace = false;
    }
    widget.promptFocusNode.requestFocus();
  }

  Future<void> _pickImages() async {
    try {
      final images = await _imagePicker.pickMultiImage(imageQuality: 90);
      if (images.isEmpty || !mounted) return;
      final staged = <LocalPendingAttachment>[];
      for (final x in images) {
        final f = File(x.path);
        final size = await f.length();
        staged.add(
          LocalPendingAttachment(
            id: _uuid.v4(),
            filename: x.name,
            mimeType: _guessMime(x.name, fallback: 'image/jpeg'),
            sizeBytes: size,
            isImage: true,
            file: f,
          ),
        );
      }
      widget.scope.composer.addAttachments(widget.sessionId, staged);
      for (final att in staged) {
        unawaited(_uploadStagedAttachment(att));
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '选择图片失败: $e');
      }
    }
  }

  Future<void> _pickFiles() async {
    try {
      final files = await FilePicker.pickFiles();
      if (files.isEmpty || !mounted) return;
      final staged = <LocalPendingAttachment>[];
      for (final pf in files) {
        if (pf.path == null) continue;
        final f = File(pf.path!);
        final size = await f.length();
        final mime = _guessMime(pf.name);
        staged.add(
          LocalPendingAttachment(
            id: _uuid.v4(),
            filename: pf.name,
            mimeType: mime,
            sizeBytes: size,
            isImage: mime.startsWith('image/'),
            file: f,
          ),
        );
      }
      if (staged.isEmpty) return;
      widget.scope.composer.addAttachments(widget.sessionId, staged);
      for (final att in staged) {
        unawaited(_uploadStagedAttachment(att));
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '选择文件失败: $e');
      }
    }
  }

  Future<void> _uploadStagedAttachment(LocalPendingAttachment att) {
    if (att.file == null || att.isUploaded) return Future<void>.value();
    if (att.uploadFuture != null) return att.uploadFuture!;
    final future = _doUploadStagedAttachment(att);
    att.uploadFuture = future;
    return future;
  }

  Future<void> _doUploadStagedAttachment(LocalPendingAttachment att) async {
    att.uploading = true;
    att.uploadError = null;
    widget.scope.composer.notifyAttachmentProgress();
    try {
      final ref = await widget.scope.vfs.uploadFileChunked(
        sessionId: widget.sessionId,
        file: att.file!,
        filename: att.filename,
        mimeType: att.mimeType,
        onProgress: (p) {
          att.uploadProgress = p;
          widget.scope.composer.notifyAttachmentProgress();
        },
      );
      att.uploadedBlobId = ref.blobId;
      att.remoteFilePath = ref.filePath.isNotEmpty ? ref.filePath : null;
      att.sha256Hex = ref.sha256Hex.isNotEmpty ? ref.sha256Hex : null;
      att.uploading = false;
      att.uploadProgress = 1.0;
      widget.scope.composer.notifyAttachmentProgress();
      unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    } catch (e) {
      att.uploading = false;
      att.uploadError = e.toString();
      widget.scope.composer.notifyAttachmentProgress();
    } finally {
      att.uploadFuture = null;
    }
  }

  Future<void> _submitWithMode(SubmitInputMode mode) async {
    if (_submitting) return;
    final text = widget.promptController.text.trim();
    final atts = widget.scope.composer.attachmentsFor(widget.sessionId);
    if (text.isEmpty && atts.isEmpty) return;

    final originalRawText = widget.promptController.text;
    final originalAtts = List<LocalPendingAttachment>.from(atts);

    setState(() => _submitting = true);
    final messenger = ScaffoldMessenger.of(context);
    var clearedLocal = false;
    try {
      // Ensure all pending files are uploaded before submitting (awaiting any in-flight uploadFuture).
      for (final att in atts) {
        if (!att.isUploaded) {
          if (att.uploadFuture != null) {
            await att.uploadFuture;
          }
          if (!att.isUploaded && att.file != null) {
            await _uploadStagedAttachment(att);
          }
          if (!att.isUploaded) {
            throw StateError('附件「${att.filename}」上传失败，请重试');
          }
        }
      }

      final refs = atts.map((a) => a.toAttachmentRef()).toList();
      final localPreviewFiles = <String, File>{};
      for (final a in atts) {
        final f = a.file;
        if (f == null) continue;
        if (a.uploadedBlobId != null && a.uploadedBlobId!.isNotEmpty) {
          localPreviewFiles[a.uploadedBlobId!] = f;
        }
        if (a.remoteFilePath != null && a.remoteFilePath!.isNotEmpty) {
          localPreviewFiles[a.remoteFilePath!] = f;
        }
        if (a.filename.isNotEmpty) {
          localPreviewFiles.putIfAbsent(a.filename, () => f);
        }
      }
      final baseRev = widget.scope.composer.draftRevFor(widget.sessionId);

      // Clear local composer immediately so user feels instant responsiveness;
      // IntentLedger renders the ghost bubble while RPC completes.
      widget.promptController.clear();
      widget.scope.composer.clearLocal(widget.sessionId);
      clearedLocal = true;

      final resp = await widget.scope.commands.submitToSession(
        sessionId: widget.sessionId,
        text: text,
        attachments: refs,
        localPreviewFiles: localPreviewFiles,
        mode: mode,
        baseDraftRev: baseRev,
        clearDraft: true,
      );
      if (mounted) {
        if (resp.downgraded) {
          if (resp.disposition == SubmitDisposition.SUBMIT_DISPOSITION_QUEUED) {
            showConduitSnackBar(
              messenger,
              '原轮次已变更，已转为排入队列第 #${resp.queuePosition + 1} 位',
            );
          } else if (resp.disposition ==
              SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING) {
            showConduitSnackBar(messenger, '原轮次已结束，已转为直接发送');
          }
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_QUEUED) {
          if (mode == SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND) {
            final headFlush = resp.hasQueue() &&
                resp.queue.items.isNotEmpty &&
                resp.queue.items.first.flushOnIdle &&
                resp.queuePosition == 0;
            showConduitSnackBar(
              messenger,
              headFlush
                  ? '正在中断当前回复，停止后将立即发出'
                  : '正在中断上一轮，本条已排在第 #${resp.queuePosition + 1} 位',
            );
          } else {
            showConduitSnackBar(
              messenger,
              '已排入队列第 #${resp.queuePosition + 1} 位',
            );
          }
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_STEERED) {
          showConduitSnackBar(messenger, '已直接发送至当前对话');
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_INPUT_ANSWERED) {
          showConduitSnackBar(messenger, '已提交回复');
        }
      }
    } catch (e) {
      if (mounted) {
        if (clearedLocal) {
          if (widget.promptController.text.isEmpty &&
              originalRawText.isNotEmpty) {
            widget.promptController.value = TextEditingValue(
              text: originalRawText,
              selection: TextSelection.collapsed(offset: originalRawText.length),
            );
          }
          if (originalAtts.isNotEmpty &&
              widget.scope.composer
                  .attachmentsFor(widget.sessionId)
                  .isEmpty) {
            widget.scope.composer
                .addAttachments(widget.sessionId, originalAtts);
          }
        }
        final msg = e is ConduitRpcException ? e.message : '$e';
        showConduitSnackBar(messenger, '发送失败: $msg');
      }
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  Future<void> _showAttachPickerSheet() async {
    FocusManager.instance.primaryFocus?.unfocus();
    final choice = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surface,
      barrierColor: Colors.black.withValues(alpha: 0.65),
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (ctx) => SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 36,
              height: 4,
              margin: const EdgeInsets.only(top: 10, bottom: 8),
              decoration: BoxDecoration(
                color: ConduitColors.borderStrong,
                borderRadius: BorderRadius.circular(999),
              ),
            ),
            ListTile(
              key: const Key('attach_pick_images'),
              leading: const Icon(
                Icons.photo_library_outlined,
                color: ConduitColors.cyan,
              ),
              title: const Text('选择图片（支持多选）'),
              onTap: () => Navigator.of(ctx).pop('images'),
            ),
            ListTile(
              key: const Key('attach_pick_files'),
              leading: const Icon(
                Icons.attach_file_rounded,
                color: ConduitColors.accent,
              ),
              title: const Text('选择任意文件'),
              onTap: () => Navigator.of(ctx).pop('files'),
            ),
            const SizedBox(height: 6),
          ],
        ),
      ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
    if (!mounted || choice == null) return;
    if (choice == 'images') {
      await _pickImages();
    } else if (choice == 'files') {
      await _pickFiles();
    }
  }

  Future<void> _showExplicitSubmitModeSheet({
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
  }) async {
    FocusManager.instance.primaryFocus?.unfocus();

    final mode = await showModalBottomSheet<SubmitInputMode>(
      context: context,
      backgroundColor: ConduitColors.surface,
      barrierColor: Colors.black.withValues(alpha: 0.65),
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (ctx) => SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 10, 12, 12),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 36,
                height: 4,
                margin: const EdgeInsets.only(bottom: 10),
                decoration: BoxDecoration(
                  color: ConduitColors.borderStrong,
                  borderRadius: BorderRadius.circular(999),
                ),
              ),
              if (canDispatchNow)
                ListTile(
                  key: const Key('submit_mode_dispatch_now'),
                  leading: const Icon(
                    Icons.send_rounded,
                    color: ConduitColors.accent,
                  ),
                  title: const Text('立即发送（跳过排队 / 不等子代理）'),
                  subtitle: const Text(
                    '主对话当前空闲，直接向主会话发出本条指令',
                    style: TextStyle(fontSize: 12),
                  ),
                  onTap: () => Navigator.of(ctx)
                      .pop(SubmitInputMode.SUBMIT_INPUT_MODE_DISPATCH_NOW),
                ),
              if (canSteer)
                ListTile(
                  key: const Key('submit_mode_steer'),
                  leading: const Icon(
                    Icons.bolt_rounded,
                    color: ConduitColors.emerald,
                  ),
                  title: const Text('运行中直接发送'),
                  subtitle: const Text(
                    '不中断当前轮次，直接向正在执行的对话补充指令',
                    style: TextStyle(fontSize: 12),
                  ),
                  onTap: () => Navigator.of(ctx)
                      .pop(SubmitInputMode.SUBMIT_INPUT_MODE_STEER),
                ),
              if (canInterruptAndSend)
                ListTile(
                  key: const Key('submit_mode_interrupt'),
                  leading: const Icon(
                    Icons.flash_on_rounded,
                    color: ConduitColors.amber,
                  ),
                  title: const Text('中断当前并立即发送'),
                  subtitle: const Text(
                    '立即取消当前运行轮次并执行本条指令',
                    style: TextStyle(fontSize: 12),
                  ),
                  onTap: () => Navigator.of(ctx)
                      .pop(SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND),
                ),
              ListTile(
                key: const Key('submit_mode_enqueue'),
                leading: const Icon(
                  Icons.playlist_add_rounded,
                  color: ConduitColors.cyan,
                ),
                title: const Text('暂存到待发队列'),
                subtitle: const Text(
                  '固定排入待发队列，按顺序执行',
                  style: TextStyle(fontSize: 12),
                ),
                onTap: () => Navigator.of(ctx)
                    .pop(SubmitInputMode.SUBMIT_INPUT_MODE_ENQUEUE),
              ),
            ],
          ),
        ),
      ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
    if (!mounted || mode == null) return;
    await _submitWithMode(mode);
  }

  Future<void> _handleFlushQueueItem(
    QueueItem item, {
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
    required String actionBlockReason,
  }) async {
    if (canDispatchNow) {
      await _runCommand(
        'flush_${item.itemId}',
        () async {
          await widget.scope.commands.flushQueueItem(
            sessionId: widget.sessionId,
            itemId: item.itemId,
            mode: SubmitInputMode.SUBMIT_INPUT_MODE_DISPATCH_NOW,
          );
        },
        errorPrefix: '立即发送失败',
      );
      return;
    }

    if (canSteer) {
      await _runCommand(
        'flush_${item.itemId}',
        () async {
          final messenger = ScaffoldMessenger.of(context);
          await widget.scope.commands.flushQueueItem(
            sessionId: widget.sessionId,
            itemId: item.itemId,
            mode: SubmitInputMode.SUBMIT_INPUT_MODE_STEER,
          );
          if (mounted) {
            showConduitSnackBar(messenger, '已直接发送至当前对话');
          }
        },
        errorPrefix: '直接发送失败',
      );
      return;
    }

    if (canInterruptAndSend) {
      FocusManager.instance.primaryFocus?.unfocus();
      final confirmed = await showModalBottomSheet<bool>(
        context: context,
        backgroundColor: ConduitColors.surface,
        barrierColor: Colors.black.withValues(alpha: 0.65),
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
          side: BorderSide(color: ConduitColors.borderStrong),
        ),
        builder: (ctx) => SafeArea(
          top: false,
          child: Padding(
            key: const Key('confirm_interrupt_flush_sheet'),
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Center(
                  child: Container(
                    width: 36,
                    height: 4,
                    margin: const EdgeInsets.only(bottom: 12),
                    decoration: BoxDecoration(
                      color: ConduitColors.borderStrong,
                      borderRadius: BorderRadius.circular(999),
                    ),
                  ),
                ),
                const Text(
                  '主对话正在回复中',
                  style: TextStyle(
                    fontSize: 15.5,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.textPrimary,
                  ),
                ),
                const SizedBox(height: 6),
                const Text(
                  '是否中断当前回复并在停止后立即发送这条排队消息？队列中的附件与顺序不会丢失。',
                  style: TextStyle(
                    fontSize: 12.5,
                    color: ConduitColors.textSecondary,
                    height: 1.4,
                  ),
                ),
                const SizedBox(height: 14),
                Row(
                  children: [
                    Expanded(
                      child: OutlinedButton(
                        onPressed: () => Navigator.of(ctx).pop(false),
                        child: const Text('继续排队'),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: FilledButton(
                        key: const Key('confirm_interrupt_flush_button'),
                        style: FilledButton.styleFrom(
                          backgroundColor: ConduitColors.amber,
                          foregroundColor: Colors.black,
                        ),
                        onPressed: () => Navigator.of(ctx).pop(true),
                        child: const Text(
                          '中断当前回复并立即发送',
                          style: TextStyle(fontWeight: FontWeight.w700),
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      );
      if (confirmed != true || !mounted) return;
      await _runCommand(
        'flush_${item.itemId}',
        () async {
          final messenger = ScaffoldMessenger.of(context);
          final resp = await widget.scope.commands.flushQueueItem(
            sessionId: widget.sessionId,
            itemId: item.itemId,
            mode: SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND,
          );
          if (mounted) {
            showConduitSnackBar(
              messenger,
              resp.disposition ==
                      SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING
                  ? '已立即发送'
                  : '正在中断当前回复，停止后将立即发出',
            );
          }
        },
        errorPrefix: '中断并发送失败',
      );
      return;
    }

    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      actionBlockReason.isNotEmpty
          ? actionBlockReason
          : '当前状态暂无法立即发送，恢复后将自动按序发出',
    );
  }

  Future<void> _handleCancelTurn() async {
    if (_cancellingRequest) return;
    setState(() => _cancellingRequest = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.cancelTurn(widget.sessionId);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(messenger, '停止失败: $e');
      }
    } finally {
      if (mounted) setState(() => _cancellingRequest = false);
    }
  }

  Future<void> _oneTapSwitchAccount(AccountSwitchSuggestion suggestion) async {
    if (_switchingSuggestedAccount) return;
    setState(() => _switchingSuggestedAccount = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      final resp = await widget.scope.commands.switchSessionAccount(
        sessionId: widget.sessionId,
        targetAccountId: suggestion.targetAccountId,
        mode: SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
        autoResumeQueue: true,
      );
      if (mounted) {
        showConduitSnackBar(
          messenger,
          resp.notice.isNotEmpty
              ? resp.notice
              : '已切至「${suggestion.targetAccountLabel}」继续执行',
        );
      }
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '一键切号失败: $e');
    } finally {
      if (mounted) setState(() => _switchingSuggestedAccount = false);
    }
  }

  static bool _isSessionEditableScope(ControlScope scope) {
    return scope == ControlScope.CONTROL_SCOPE_SESSION_LIVE ||
        scope == ControlScope.CONTROL_SCOPE_NEXT_TURN;
  }

  static String _effectiveModelLabel({
    required ControlCatalog? catalog,
    required ModelSelection? activeModel,
    required String fallbackModelName,
  }) {
    if (activeModel != null &&
        (activeModel.displayLabel.isNotEmpty ||
            activeModel.modelId.isNotEmpty)) {
      if (activeModel.displayLabel.isNotEmpty) return activeModel.displayLabel;
      if (activeModel.reasoningEffort.isNotEmpty) {
        return '${activeModel.modelId} · ${activeModel.reasoningEffort}';
      }
      return activeModel.modelId;
    }
    if (fallbackModelName.isNotEmpty) return fallbackModelName;
    if (catalog != null && catalog.models.isNotEmpty) {
      for (final m in catalog.models) {
        if (m.isDefault) {
          return m.displayName.isNotEmpty ? m.displayName : m.modelId;
        }
      }
      final first = catalog.models.first;
      return first.displayName.isNotEmpty ? first.displayName : first.modelId;
    }
    return '';
  }

  static Color _primaryPermissionColor(
    List<SettingDescriptor> visibleSettings,
    List<SettingValue> activeSettings,
  ) {
    if (visibleSettings.isEmpty) return ConduitColors.textSecondary;
    SettingDescriptor primary = visibleSettings.first;
    for (final s in visibleSettings) {
      if (s.category == SettingCategory.SETTING_CATEGORY_PERMISSION) {
        primary = s;
        break;
      }
    }
    SettingValue? val;
    for (final v in activeSettings) {
      if (v.key == primary.key) {
        val = v;
        break;
      }
    }
    if (val == null && primary.defaultValue.isNotEmpty) {
      for (final o in primary.options) {
        if (o.value == primary.defaultValue) {
          val = SettingValue(
            key: primary.key,
            value: o.value,
            riskLevel: o.riskLevel,
          );
          break;
        }
      }
    }
    if (val == null) return ConduitColors.textSecondary;
    switch (val.riskLevel) {
      case RiskLevel.RISK_LEVEL_CRITICAL:
      case RiskLevel.RISK_LEVEL_HIGH:
        return ConduitColors.rose;
      case RiskLevel.RISK_LEVEL_MEDIUM:
        return ConduitColors.amber;
      case RiskLevel.RISK_LEVEL_LOW:
        return ConduitColors.emerald;
      default:
        return ConduitColors.textSecondary;
    }
  }

  Future<void> _openModelPicker({
    required ControlCatalog? cat,
    required ModelSelection? activeModel,
    required bool modelEditable,
    required ControlScope modelScope,
    required String footerNote,
    required String agentId,
    required SessionRow? row,
    required SessionDetail? detail,
  }) async {
    FocusManager.instance.primaryFocus?.unfocus();
    final displayQuotas = cat?.quotaWindows
            .where(
              (w) =>
                  (w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                      w.hasOfficialQuota) ||
                  w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
            )
            .toList() ??
        const <QuotaWindow>[];
    final hasTelemetry = cat != null &&
        (cat.hasContextUsage() || displayQuotas.isNotEmpty);
    if (!modelEditable && !hasTelemetry && (cat?.models.isEmpty ?? true)) {
      final reason = (cat?.modelReadOnlyReason ?? '').isNotEmpty
          ? cat!.modelReadOnlyReason
          : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
              ? '当前适配器仅支持在新建会话时选择模型'
              : '当前会话的模型设置仅支持只读查看');
      showConduitSnackBar(ScaffoldMessenger.of(context), reason);
      return;
    }
    final readOnlyReason = (cat?.modelReadOnlyReason ?? '').isNotEmpty
        ? cat!.modelReadOnlyReason
        : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
            ? '当前适配器仅支持在新建会话时选择模型'
            : '当前会话的模型设置仅支持只读查看');
    await showModelPickerSheet(
      context: context,
      models: cat?.models ?? const [],
      current: activeModel,
      isNextTurn: modelScope == ControlScope.CONTROL_SCOPE_NEXT_TURN,
      contextUsage: (cat?.hasContextUsage() ?? false) ? cat!.contextUsage : null,
      quotaWindows: displayQuotas,
      readOnly: !modelEditable,
      readOnlyReason: readOnlyReason,
      footerNote: footerNote,
      onApply: (sel) async {
        final messenger = ScaffoldMessenger.of(context);
        final resp = await widget.scope.commands.setSessionConfig(
          sessionId: widget.sessionId,
          model: sel,
          expectedConfigRev: detail?.config.configRev,
        );
        if (mounted) {
          showConduitSnackBar(
            messenger,
            resp.notice.isNotEmpty
                ? resp.notice
                : '已更新模型：${sel.displayLabel}',
          );
        }
      },
      onRefreshCatalog: agentId.isEmpty
          ? null
          : () => widget.scope.controls.getControlCatalog(
                agentId,
                sessionId: widget.sessionId,
                accountId: row?.accountId ?? '',
                workspaceId: row?.workspaceId ?? '',
                forceRefresh: true,
              ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        widget.mirror,
        widget.scope.composer,
        widget.scope.accounts,
        widget.scope.notifications,
      ]),
      builder: (context, _) {
        final detail = widget.mirror.detail;
        final row = detail?.hasRow() == true ? detail!.row : null;
        final caps =
            detail?.hasCapabilities() == true ? detail!.capabilities : null;
        final queue = widget.mirror.queue;
        final queueItems = queue?.items ?? const <QueueItem>[];
        if (queueItems.length > _lastQueueCount) {
          _queueExpanded = true;
        }
        _lastQueueCount = queueItems.length;

        final stagedAtts = widget.scope.composer.attachmentsFor(widget.sessionId);
        final hasContent = widget.promptController.text.trim().isNotEmpty ||
            stagedAtts.isNotEmpty;

        // Authoritative server-computed 6-bit action_mask: zero phase== business branching!
        final actionMask = row?.actionMask ?? 0;
        final actionBlockReason = row?.actionBlockReason ?? '';
        final canInterrupt = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value) !=
            0;
        final canSteer = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_STEER.value) !=
            0;
        final canSendNow = row == null ||
            (actionMask &
                    SessionActionFlag.SESSION_ACTION_FLAG_SEND_NOW.value) !=
                0;
        final canDispatchNow = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_DISPATCH_NOW.value) !=
            0;
        final canInterruptAndSend = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT_AND_SEND.value) !=
            0;
        final isReadOnlySession = (caps != null && !caps.sendMessage) ||
            (row != null &&
                row.section == DirectorySection.DIRECTORY_SECTION_READONLY) ||
            actionBlockReason.contains('只读');
        final hasPendingInput = (row?.pendingInputCount ?? 0) > 0;
        final isCancelling =
            row?.phase == SessionPhase.SESSION_PHASE_CANCELLING;
        final isUnknown = row?.phase == SessionPhase.SESSION_PHASE_UNKNOWN;
        final queuePaused = queue?.paused ?? false;
        final willDirectSteer =
            !canSendNow && canSteer && queueItems.isEmpty && !queuePaused;
        final showStopBtn = canInterrupt && !hasContent && !isCancelling;

        // Quota exhaustion suggestion bar
        final suggestion = detail?.hasAccountSwitchSuggestion() == true
            ? detail!.accountSwitchSuggestion
            : widget.scope.notifications
                .latestQuotaSuggestionForSession(widget.sessionId)
                ?.switchAccountSuggestion;
        final hasQuotaAttention = row != null &&
            (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_QUOTA.value) != 0;

        // Model & permission controls (zero dead/read-only pills!)
        final cat = widget.catalog;
        final activeModel =
            detail?.config.hasModel() == true ? detail!.config.model : null;
        final activeSettings = detail?.config.settings ?? const <SettingValue>[];
        final modelScope =
            cat?.modelScope ?? ControlScope.CONTROL_SCOPE_UNSPECIFIED;
        final modelLabel = _effectiveModelLabel(
          catalog: cat,
          activeModel: activeModel,
          fallbackModelName: row?.activeModelLabel ?? '',
        );
        final showModel = modelScope != ControlScope.CONTROL_SCOPE_UNSUPPORTED &&
            ((cat != null && cat.models.isNotEmpty) || modelLabel.isNotEmpty);
        final modelEditable = cat != null &&
            cat.models.isNotEmpty &&
            _isSessionEditableScope(modelScope);

        final visibleSettings = cat == null
            ? const <SettingDescriptor>[]
            : cat.settings
                .where((s) => s.scope != ControlScope.CONTROL_SCOPE_UNSUPPORTED)
                .toList();
        final anySettingEditable =
            visibleSettings.any((s) => _isSessionEditableScope(s.scope));
        final permIconColor =
            _primaryPermissionColor(visibleSettings, activeSettings);
        String readOnlyPermFooterNote = '';
        if (!anySettingEditable && visibleSettings.isNotEmpty) {
          for (final s in visibleSettings) {
            if (s.readOnlyReason.isNotEmpty) {
              readOnlyPermFooterNote = s.readOnlyReason;
              break;
            }
          }
          if (readOnlyPermFooterNote.isEmpty) {
            readOnlyPermFooterNote = '权限与运行策略由桌面端托管（只读）';
          }
        }

        // Account chip: ONLY shown when switchable (>=2 accounts & not host-managed)
        final agentId = row?.agentId ?? '';
        final agentAccounts = agentId.isNotEmpty
            ? widget.scope.accounts.accountsForAgent(agentId)
            : const <AccountRow>[];
        final canSwitchAccount = caps != null &&
            caps.accountSwitchMode !=
                AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOST_MANAGED &&
            caps.accountSwitchMode !=
                AccountSwitchMode.ACCOUNT_SWITCH_MODE_UNSPECIFIED &&
            agentAccounts.length > 1;
        final pendingSwitch = detail?.hasPendingAccountSwitch() == true
            ? detail!.pendingAccountSwitch
            : null;
        final currentAccountLabel = row?.accountLabel ?? '';
        final sessionBusyForSwitch = canInterrupt || canSteer;

        final slashCandidates =
            _slashMenuOpen ? _filteredSlashCommands() : const <SlashCommand>[];

        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_slashMenuOpen && widget.catalog == null)
              _SlashCommandLoadingBar(onDismiss: _dismissSlashMenu)
            else if (_slashMenuOpen && slashCandidates.isNotEmpty)
              _SlashCommandDropdown(
                commands: slashCandidates,
                onSelect: _selectSlashCommand,
                onDismiss: _dismissSlashMenu,
              ),
            SafeArea(
              top: false,
              child: Container(
                color: ConduitColors.canvas,
                padding: const EdgeInsets.fromLTRB(12, 4, 12, 10),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (suggestion != null &&
                        suggestion.targetAccountId.isNotEmpty &&
                        (hasQuotaAttention ||
                            suggestion.summary.isNotEmpty)) ...[
                      _QuotaRecoveryBanner(
                        suggestion: suggestion,
                        loading: _switchingSuggestedAccount,
                        onTap: () => _oneTapSwitchAccount(suggestion),
                      ),
                      const SizedBox(height: 8),
                    ],
                    if (queueItems.isNotEmpty) ...[
                      MessageQueueBar(
                        items: queueItems,
                        paused: queue?.paused ?? false,
                        pausedReason: queue?.pausedReason ?? '',
                        expanded: _queueExpanded,
                        actionMask: actionMask,
                        actionBlockReason: actionBlockReason,
                        onToggleExpand: () =>
                            setState(() => _queueExpanded = !_queueExpanded),
                        onTogglePause: () {
                          unawaited(
                            _runCommand(
                              'queue_pause',
                              () async {
                                await widget.scope.commands.setQueuePaused(
                                  sessionId: widget.sessionId,
                                  paused: !(queue?.paused ?? false),
                                );
                              },
                              errorPrefix: (queue?.paused ?? false)
                                  ? '恢复队列失败'
                                  : '暂停队列失败',
                            ),
                          );
                        },
                        onPullToDraft: (item) {
                          unawaited(
                            _runCommand(
                              'pull_${item.itemId}',
                              () async {
                                await widget.scope.commands
                                    .pullQueueItemToDraft(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                );
                              },
                              errorPrefix: '拉回编辑失败',
                            ),
                          );
                        },
                        onMoveUp: (item) {
                          final idx = queueItems
                              .indexWhere((e) => e.itemId == item.itemId);
                          if (idx > 0 && queue != null) {
                            unawaited(
                              _runCommand(
                                'move_${item.itemId}',
                                () async {
                                  await widget.scope.commands.moveQueueItem(
                                    sessionId: widget.sessionId,
                                    itemId: item.itemId,
                                    targetIndex: idx - 1,
                                    expectedQueueVersion: queue.version,
                                  );
                                },
                                errorPrefix: '调整顺序失败',
                              ),
                            );
                          }
                        },
                        onMoveDown: (item) {
                          final idx = queueItems
                              .indexWhere((e) => e.itemId == item.itemId);
                          if (idx >= 0 &&
                              idx < queueItems.length - 1 &&
                              queue != null) {
                            unawaited(
                              _runCommand(
                                'move_${item.itemId}',
                                () async {
                                  await widget.scope.commands.moveQueueItem(
                                    sessionId: widget.sessionId,
                                    itemId: item.itemId,
                                    targetIndex: idx + 1,
                                    expectedQueueVersion: queue.version,
                                  );
                                },
                                errorPrefix: '调整顺序失败',
                              ),
                            );
                          }
                        },
                        onFlushNow: (item) {
                          unawaited(
                            _handleFlushQueueItem(
                              item,
                              canDispatchNow: canDispatchNow,
                              canSteer: canSteer,
                              canInterruptAndSend: canInterruptAndSend,
                              actionBlockReason: actionBlockReason,
                            ),
                          );
                        },
                        onRemove: (item) {
                          if (queue != null) {
                            unawaited(
                              _runCommand(
                                'remove_${item.itemId}',
                                () async {
                                  await widget.scope.commands.removeQueueItem(
                                    sessionId: widget.sessionId,
                                    itemId: item.itemId,
                                    expectedQueueVersion: queue.version,
                                  );
                                },
                                errorPrefix: '删除队列项失败',
                              ),
                            );
                          }
                        },
                        onConfirmResend: (item) {
                          unawaited(
                            _runCommand(
                              'confirm_${item.itemId}',
                              () async {
                                await widget.scope.commands
                                    .resolveDispatchConfirmation(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                  action: DispatchConfirmAction
                                      .DISPATCH_CONFIRM_ACTION_RESEND,
                                );
                              },
                              errorPrefix: '重发失败',
                            ),
                          );
                        },
                        onConfirmDiscard: (item) {
                          unawaited(
                            _runCommand(
                              'confirm_${item.itemId}',
                              () async {
                                await widget.scope.commands
                                    .resolveDispatchConfirmation(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                  action: DispatchConfirmAction
                                      .DISPATCH_CONFIRM_ACTION_DISCARD,
                                );
                              },
                              errorPrefix: '丢弃失败',
                            ),
                          );
                        },
                        onPreviewAttachments: (atts, initialIndex) {
                          final imgs = atts.where((a) => a.isImage).toList();
                          if (imgs.isNotEmpty) {
                            Navigator.of(context).push(
                              MaterialPageRoute<void>(
                                builder: (_) => RemoteImageGalleryPage(
                                  media: widget.scope.vfs,
                                  sessionId: widget.sessionId,
                                  images: imgs
                                      .map(GalleryImageItem.fromAttachmentRef)
                                      .toList(),
                                  initialIndex: initialIndex.clamp(
                                    0,
                                    imgs.length - 1,
                                  ),
                                ),
                              ),
                            );
                            return;
                          }
                          final first = atts.first;
                          final target = first.filePath.isNotEmpty
                              ? first.filePath
                              : first.filename;
                          if (target.isEmpty) return;
                          Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => FilePreviewPage(
                                media: widget.scope.vfs,
                                sessionId: widget.sessionId,
                                filePath: target,
                              ),
                            ),
                          );
                        },
                      ),
                      const SizedBox(height: 6),
                    ],
                    // Unified Rounded-20 Dark Composer Card
                    Container(
                      key: const Key('unified_composer_card'),
                      decoration: BoxDecoration(
                        color: ConduitColors.surfaceElevated,
                        borderRadius: BorderRadius.circular(20),
                        border: Border.all(
                          color: ConduitColors.border,
                          width: 1,
                        ),
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (stagedAtts.isNotEmpty)
                            Padding(
                              padding: const EdgeInsets.fromLTRB(10, 10, 10, 2),
                              child: SizedBox(
                                height: 60,
                                child: ListView.separated(
                                  scrollDirection: Axis.horizontal,
                                  itemCount: stagedAtts.length,
                                  separatorBuilder: (_, _) =>
                                      const SizedBox(width: 8),
                                  itemBuilder: (_, idx) {
                                    final att = stagedAtts[idx];
                                    return _PendingAttachmentChip(
                                      attachment: att,
                                      onTap: () =>
                                          _previewPendingAttachment(att),
                                      onRemove: () => widget.scope.composer
                                          .removeAttachment(
                                        widget.sessionId,
                                        att.id,
                                      ),
                                    );
                                  },
                                ),
                              ),
                            ),
                          Focus(
                            onKeyEvent: (_, event) {
                              if (event is KeyDownEvent &&
                                  event.logicalKey ==
                                      LogicalKeyboardKey.enter &&
                                  _slashMenuOpen &&
                                  slashCandidates.isNotEmpty) {
                                unawaited(
                                  _selectSlashCommand(slashCandidates.first),
                                );
                                return KeyEventResult.handled;
                              }
                              return KeyEventResult.ignored;
                            },
                            child: TextField(
                              key: const Key('prompt_input_field'),
                              controller: widget.promptController,
                              focusNode: widget.promptFocusNode,
                              enabled: !isReadOnlySession,
                              maxLines: 6,
                              minLines: 1,
                              textInputAction: TextInputAction.newline,
                              style: const TextStyle(
                                fontSize: 14.5,
                                color: ConduitColors.textPrimary,
                                height: 1.4,
                              ),
                              decoration: InputDecoration(
                                hintText: isReadOnlySession
                                    ? (actionBlockReason.isNotEmpty
                                        ? actionBlockReason
                                        : '当前会话仅支持只读查看')
                                    : (hasPendingInput
                                        ? '正在等待你的回答，点击直接回复…'
                                        : (isUnknown
                                            ? '桌面端未连接，消息将自动排队…'
                                            : (willDirectSteer
                                                ? '对话运行中，点击直接补充发送（长按可暂存队列）'
                                                : '输入指令，或输入 / 查看命令...'))),
                                hintStyle: TextStyle(
                                  color: hasPendingInput
                                      ? ConduitColors.cyan
                                      : (isUnknown
                                          ? ConduitColors.amber
                                              .withValues(alpha: 0.75)
                                          : (willDirectSteer
                                              ? ConduitColors.emerald
                                                  .withValues(alpha: 0.8)
                                              : ConduitColors.textMuted)),
                                  fontSize: 14,
                                ),
                                filled: false,
                                isDense: true,
                                border: InputBorder.none,
                                enabledBorder: InputBorder.none,
                                focusedBorder: InputBorder.none,
                                contentPadding: const EdgeInsets.fromLTRB(
                                  14,
                                  11,
                                  14,
                                  5,
                                ),
                              ),
                            ),
                          ),
                          Padding(
                            padding: const EdgeInsets.fromLTRB(4, 0, 7, 6),
                            child: SizedBox(
                              height: 36,
                              child: Row(
                                children: [
                                  SizedBox(
                                    width: 40,
                                    height: 36,
                                    child: IconButton(
                                      key: const Key('composer_attach_button'),
                                      padding: EdgeInsets.zero,
                                      tooltip: '添加图片或文件',
                                      icon: Icon(
                                        Icons.add_circle_outline_rounded,
                                        size: 22,
                                        color: isReadOnlySession
                                            ? ConduitColors.textMuted
                                            : ConduitColors.textSecondary,
                                      ),
                                      onPressed: isReadOnlySession
                                          ? null
                                          : _showAttachPickerSheet,
                                    ),
                                  ),
                                  Expanded(
                                    child: Align(
                                      alignment: Alignment.centerLeft,
                                      child: showModel
                                          ? InkWell(
                                              key: const Key(
                                                'control_model_pill',
                                              ),
                                              borderRadius:
                                                  BorderRadius.circular(14),
                                              onTap: () => _openModelPicker(
                                                cat: cat,
                                                activeModel: activeModel,
                                                modelEditable: modelEditable,
                                                modelScope: modelScope,
                                                footerNote:
                                                    readOnlyPermFooterNote,
                                                agentId: agentId,
                                                row: row,
                                                detail: detail,
                                              ),
                                              child: Container(
                                                height: 28,
                                                padding:
                                                    const EdgeInsets.symmetric(
                                                  horizontal: 6,
                                                ),
                                                child: Row(
                                                  mainAxisSize:
                                                      MainAxisSize.min,
                                                  children: [
                                                    Icon(
                                                      Icons
                                                          .auto_awesome_outlined,
                                                      size: 13.5,
                                                      color: modelEditable
                                                          ? ConduitColors.accent
                                                          : ConduitColors
                                                              .textSecondary,
                                                    ),
                                                    const SizedBox(width: 4),
                                                    Flexible(
                                                      child: Text(
                                                        modelLabel.isNotEmpty
                                                            ? modelLabel
                                                            : '模型',
                                                        maxLines: 1,
                                                        overflow: TextOverflow
                                                            .ellipsis,
                                                        style: TextStyle(
                                                          fontSize: 12,
                                                          fontWeight:
                                                              FontWeight.w600,
                                                          color: modelEditable
                                                              ? ConduitColors
                                                                  .textPrimary
                                                              : ConduitColors
                                                                  .textSecondary,
                                                        ),
                                                      ),
                                                    ),
                                                    const SizedBox(width: 2),
                                                    const Icon(
                                                      Icons
                                                          .keyboard_arrow_down_rounded,
                                                      size: 15,
                                                      color: ConduitColors
                                                          .textMuted,
                                                    ),
                                                  ],
                                                ),
                                              ),
                                            )
                                          : const SizedBox.shrink(),
                                    ),
                                  ),
                                  if (canSwitchAccount)
                                    SizedBox(
                                      width: 36,
                                      height: 36,
                                      child: IconButton(
                                        key: const Key('control_account_pill'),
                                        padding: EdgeInsets.zero,
                                        tooltip: pendingSwitch != null
                                            ? '下轮切至 ${pendingSwitch.targetAccountLabel}'
                                            : (currentAccountLabel.isNotEmpty
                                                ? '切换账号（$currentAccountLabel）'
                                                : '切换账号'),
                                        icon: Stack(
                                          clipBehavior: Clip.none,
                                          children: [
                                            Icon(
                                              Icons.person_outline_rounded,
                                              size: 19,
                                              color: pendingSwitch != null
                                                  ? ConduitColors.cyan
                                                  : ConduitColors.textSecondary,
                                            ),
                                            if (pendingSwitch != null)
                                              Positioned(
                                                right: -2,
                                                top: -2,
                                                child: Container(
                                                  width: 6,
                                                  height: 6,
                                                  decoration:
                                                      const BoxDecoration(
                                                    color: ConduitColors.cyan,
                                                    shape: BoxShape.circle,
                                                  ),
                                                ),
                                              ),
                                          ],
                                        ),
                                        onPressed: () => showAccountSwitchSheet(
                                          context: context,
                                          scope: widget.scope,
                                          sessionId: widget.sessionId,
                                          agentId: agentId,
                                          currentAccountId:
                                              row?.accountId ?? '',
                                          sessionBusy: sessionBusyForSwitch,
                                          pendingSwitch: pendingSwitch,
                                        ),
                                      ),
                                    ),
                                  if (anySettingEditable)
                                    SizedBox(
                                      width: 36,
                                      height: 36,
                                      child: IconButton(
                                        key: const Key(
                                          'control_permission_pill',
                                        ),
                                        padding: EdgeInsets.zero,
                                        tooltip: '权限与运行策略',
                                        icon: Icon(
                                          Icons.shield_outlined,
                                          size: 18,
                                          color: permIconColor,
                                        ),
                                        onPressed: () async {
                                          FocusManager.instance.primaryFocus
                                              ?.unfocus();
                                          await showPermissionSettingsSheet(
                                            context: context,
                                            settings: visibleSettings,
                                            isCreateMode: false,
                                            currentValues: activeSettings,
                                            onSelect: (
                                              val, {
                                              required confirmed,
                                            }) async {
                                              await _runCommand(
                                                'setting_${val.key}',
                                                () async {
                                                  final messenger =
                                                      ScaffoldMessenger.of(
                                                    context,
                                                  );
                                                  final resp = await widget
                                                      .scope.commands
                                                      .setSessionConfig(
                                                    sessionId: widget.sessionId,
                                                    settings: [val],
                                                    expectedConfigRev: detail
                                                        ?.config.configRev,
                                                    confirmed: confirmed,
                                                  );
                                                  if (mounted) {
                                                    showConduitSnackBar(
                                                      messenger,
                                                      resp.notice.isNotEmpty
                                                          ? resp.notice
                                                          : '已更新策略设置',
                                                    );
                                                  }
                                                },
                                                errorPrefix: '更新策略失败',
                                              );
                                            },
                                          );
                                          FocusManager.instance.primaryFocus
                                              ?.unfocus();
                                        },
                                      ),
                                    ),
                                  const SizedBox(width: 4),
                                  _buildPrimaryActionButton(
                                    isCancelling: isCancelling,
                                    showStopBtn: showStopBtn,
                                    hasContent: hasContent,
                                    isReadOnly: isReadOnlySession,
                                    hasPendingInput: hasPendingInput,
                                    canSendNow: canSendNow,
                                    willDirectSteer: willDirectSteer,
                                    canDispatchNow: canDispatchNow,
                                    canSteer: canSteer,
                                    canInterruptAndSend: canInterruptAndSend,
                                  ),
                                ],
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        );
      },
    );
  }

  Widget _buildPrimaryActionButton({
    required bool isCancelling,
    required bool showStopBtn,
    required bool hasContent,
    required bool isReadOnly,
    required bool hasPendingInput,
    required bool canSendNow,
    required bool willDirectSteer,
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
  }) {
    if (isCancelling) {
      return SizedBox(
        width: 36,
        height: 36,
        child: Center(
          child: Container(
            key: const Key('composer_cancelling_button'),
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              color: ConduitColors.amber.withValues(alpha: 0.16),
              shape: BoxShape.circle,
            ),
            child: const Center(
              child: SizedBox(
                width: 16,
                height: 16,
                child: CircularProgressIndicator(
                  strokeWidth: 2,
                  color: ConduitColors.amber,
                ),
              ),
            ),
          ),
        ),
      );
    }

    if (showStopBtn) {
      return SizedBox(
        width: 36,
        height: 36,
        child: Center(
          child: SizedBox(
            width: 34,
            height: 34,
            child: Material(
              color: ConduitColors.rose,
              shape: const CircleBorder(),
              child: InkWell(
                key: const Key('composer_stop_button'),
                customBorder: const CircleBorder(),
                onTap: _cancellingRequest ? null : _handleCancelTurn,
                child: Center(
                  child: _cancellingRequest
                      ? const SizedBox(
                          width: 15,
                          height: 15,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: Colors.white,
                          ),
                        )
                      : const Icon(
                          Icons.stop_rounded,
                          size: 18,
                          color: Colors.white,
                        ),
                ),
              ),
            ),
          ),
        ),
      );
    }

    final enabled = !isReadOnly && !_submitting && hasContent;
    final directSteerActive = enabled && !hasPendingInput && willDirectSteer;
    final willEnqueueOnAuto =
        enabled && !hasPendingInput && !canSendNow && !willDirectSteer;
    final bgColor = !enabled
        ? ConduitColors.border.withValues(alpha: 0.7)
        : (directSteerActive
            ? ConduitColors.emerald
            : (willEnqueueOnAuto ? ConduitColors.cyan : ConduitColors.accent));

    return SizedBox(
      width: 36,
      height: 36,
      child: Center(
        child: Stack(
          clipBehavior: Clip.none,
          children: [
            SizedBox(
              width: 34,
              height: 34,
              child: Material(
                key: const Key('prompt_send_button_bg'),
                color: bgColor,
                shape: const CircleBorder(),
                child: InkWell(
                  key: const Key('prompt_send_button'),
                  customBorder: const CircleBorder(),
                  onTap: enabled
                      ? () =>
                          _submitWithMode(SubmitInputMode.SUBMIT_INPUT_MODE_AUTO)
                      : null,
                  onLongPress: enabled
                      ? () => _showExplicitSubmitModeSheet(
                            canDispatchNow: canDispatchNow,
                            canSteer: canSteer,
                            canInterruptAndSend: canInterruptAndSend,
                          )
                      : null,
                  child: Center(
                    child: _submitting
                        ? const SizedBox(
                            width: 16,
                            height: 16,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                              color: Colors.white,
                            ),
                          )
                        : Icon(
                            directSteerActive
                                ? Icons.bolt_rounded
                                : (willEnqueueOnAuto
                                    ? Icons.schedule_send_rounded
                                    : Icons.arrow_upward_rounded),
                            size: willEnqueueOnAuto ? 17 : 19,
                            color: enabled
                                ? ((willEnqueueOnAuto || directSteerActive)
                                    ? Colors.black
                                    : Colors.white)
                                : ConduitColors.textMuted,
                          ),
                  ),
                ),
              ),
            ),
            if (willEnqueueOnAuto)
              Positioned(
                key: const Key('prompt_send_queue_badge'),
                right: -2,
                bottom: -2,
                child: Container(
                  width: 13,
                  height: 13,
                  decoration: BoxDecoration(
                    color: ConduitColors.surfaceElevated,
                    shape: BoxShape.circle,
                    border: Border.all(color: ConduitColors.cyan, width: 1.2),
                  ),
                  child: const Center(
                    child: Icon(
                      Icons.queue_rounded,
                      size: 8,
                      color: ConduitColors.cyan,
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  void _previewPendingAttachment(LocalPendingAttachment att) {
    if (att.isImage) {
      final allImages = widget.scope.composer
          .attachmentsFor(widget.sessionId)
          .where((a) => a.isImage)
          .toList();
      final idx = allImages.indexWhere((a) => a.id == att.id);
      final initialIndex = idx >= 0 ? idx : 0;

      if (allImages.isNotEmpty) {
        Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => RemoteImageGalleryPage(
              media: widget.scope.vfs,
              sessionId: widget.sessionId,
              images: allImages
                  .map(
                    (img) => GalleryImageItem(
                      filename: img.filename,
                      mimeType: img.mimeType,
                      localFile: img.file,
                      filePath: img.remoteFilePath ?? '',
                      blobId: img.uploadedBlobId ?? '',
                      sizeBytes: img.sizeBytes,
                    ),
                  )
                  .toList(),
              initialIndex: initialIndex,
              onDeleteAt: (delIdx) {
                if (delIdx >= 0 && delIdx < allImages.length) {
                  final removed = allImages.removeAt(delIdx);
                  widget.scope.composer.removeAttachment(
                    widget.sessionId,
                    removed.id,
                  );
                }
              },
            ),
          ),
        );
        return;
      }
    }
    if (att.file != null) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => LocalFilePreviewPage(
            item: LocalPreviewItem(
              filename: att.filename,
              mimeType: att.mimeType,
              file: att.file,
              sizeBytes: att.sizeBytes,
            ),
          ),
        ),
      );
      return;
    }
    if (att.remoteFilePath != null && att.remoteFilePath!.isNotEmpty) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            media: widget.scope.vfs,
            sessionId: widget.sessionId,
            filePath: att.remoteFilePath!,
          ),
        ),
      );
    }
  }

  static String _guessMime(
    String filename, {
    String fallback = 'application/octet-stream',
  }) {
    final lower = filename.toLowerCase();
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.jpg') || lower.endsWith('.jpeg')) return 'image/jpeg';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    if (lower.endsWith('.md')) return 'text/markdown';
    if (lower.endsWith('.json')) return 'application/json';
    if (lower.endsWith('.txt') || lower.endsWith('.log')) return 'text/plain';
    return fallback;
  }
}

class _QuotaRecoveryBanner extends StatelessWidget {
  const _QuotaRecoveryBanner({
    required this.suggestion,
    required this.loading,
    required this.onTap,
  });

  final AccountSwitchSuggestion suggestion;
  final bool loading;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('quota_recovery_banner'),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: ConduitColors.amber.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.amber.withValues(alpha: 0.5)),
      ),
      child: Row(
        children: [
          const Icon(
            Icons.bolt_rounded,
            size: 16,
            color: ConduitColors.amber,
          ),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              suggestion.summary.isNotEmpty
                  ? suggestion.summary
                  : '当前账号额度受限 · 一键切至 ${suggestion.targetAccountLabel} 继续',
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: ConduitColors.amber,
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ),
          ),
          const SizedBox(width: 8),
          FilledButton(
            key: const Key('quota_recovery_switch_button'),
            onPressed: loading ? null : onTap,
            style: FilledButton.styleFrom(
              backgroundColor: ConduitColors.amber,
              foregroundColor: Colors.black,
              visualDensity: VisualDensity.compact,
              padding: const EdgeInsets.symmetric(horizontal: 10),
            ),
            child: loading
                ? const SizedBox(
                    width: 13,
                    height: 13,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: Colors.black,
                    ),
                  )
                : const Text(
                    '一键切换',
                    style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w700),
                  ),
          ),
        ],
      ),
    );
  }
}

class _SlashCommandLoadingBar extends StatelessWidget {
  const _SlashCommandLoadingBar({required this.onDismiss});

  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('slash_command_loading'),
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      padding: const EdgeInsets.fromLTRB(12, 8, 6, 8),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Row(
        children: [
          const SizedBox(
            width: 13,
            height: 13,
            child: CircularProgressIndicator(
              strokeWidth: 1.8,
              color: ConduitColors.cyan,
            ),
          ),
          const SizedBox(width: 8),
          const Expanded(
            child: Text(
              '加载命令中...',
              style: TextStyle(
                fontSize: 12,
                color: ConduitColors.textSecondary,
              ),
            ),
          ),
          IconButton(
            key: const Key('slash_command_dismiss_button'),
            tooltip: '关闭',
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 26, minHeight: 26),
            iconSize: 16,
            onPressed: onDismiss,
            icon: const Icon(
              Icons.close_rounded,
              color: ConduitColors.textMuted,
            ),
          ),
        ],
      ),
    );
  }
}

class _SlashCommandDropdown extends StatelessWidget {
  const _SlashCommandDropdown({
    required this.commands,
    required this.onSelect,
    required this.onDismiss,
  });

  final List<SlashCommand> commands;
  final ValueChanged<SlashCommand> onSelect;
  final VoidCallback onDismiss;

  static String _sourceLabel(SlashCommandSource source) {
    switch (source) {
      case SlashCommandSource.SLASH_COMMAND_SOURCE_WORKSPACE_SKILL:
        return '工作区技能';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_USER_SKILL:
        return '用户技能';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_PLUGIN:
        return '插件命令';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN:
        return '内置';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN:
        return '网关';
      default:
        return '命令';
    }
  }

  static Color _sourceColor(SlashCommandSource source) {
    switch (source) {
      case SlashCommandSource.SLASH_COMMAND_SOURCE_WORKSPACE_SKILL:
        return ConduitColors.emerald;
      case SlashCommandSource.SLASH_COMMAND_SOURCE_USER_SKILL:
        return ConduitColors.accent;
      case SlashCommandSource.SLASH_COMMAND_SOURCE_PLUGIN:
        return ConduitColors.amber;
      case SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN:
      case SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN:
      default:
        return ConduitColors.cyan;
    }
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('slash_command_overlay'),
      constraints: const BoxConstraints(maxHeight: 230),
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
        boxShadow: const [
          BoxShadow(
            color: Colors.black45,
            blurRadius: 10,
            offset: Offset(0, -3),
          ),
        ],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 5, 6, 4),
            child: Row(
              children: [
                const Text(
                  '斜杠命令',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.textSecondary,
                  ),
                ),
                const Spacer(),
                IconButton(
                  key: const Key('slash_command_dismiss_button'),
                  tooltip: '关闭',
                  padding: EdgeInsets.zero,
                  constraints:
                      const BoxConstraints(minWidth: 26, minHeight: 26),
                  iconSize: 16,
                  onPressed: onDismiss,
                  icon: const Icon(
                    Icons.close_rounded,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
          ),
          const Divider(height: 1, color: ConduitColors.border),
          Flexible(
            child: ListView.separated(
              shrinkWrap: true,
              padding: const EdgeInsets.symmetric(vertical: 4),
              itemCount: commands.length,
              separatorBuilder: (_, _) =>
                  const Divider(height: 1, color: ConduitColors.border),
              itemBuilder: (_, idx) {
                final cmd = commands[idx];
                final isFirst = idx == 0;
                final srcColor = _sourceColor(cmd.source);
                return InkWell(
                  key: Key('slash_cmd_${cmd.name}'),
                  onTap: () => onSelect(cmd),
                  child: Container(
                    color: isFirst
                        ? ConduitColors.cyan.withValues(alpha: 0.08)
                        : null,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 7,
                    ),
                    child: Row(
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Text(
                                    '/${cmd.name}',
                                    style: ConduitTheme.monoStyle.copyWith(
                                      fontSize: 13,
                                      fontWeight: FontWeight.w700,
                                      color: ConduitColors.cyan,
                                    ),
                                  ),
                                  if (cmd.usageHint.isNotEmpty) ...[
                                    const SizedBox(width: 6),
                                    Flexible(
                                      child: Text(
                                        cmd.usageHint,
                                        style: ConduitTheme.monoStyle.copyWith(
                                          fontSize: 11,
                                          color: ConduitColors.textMuted,
                                        ),
                                        overflow: TextOverflow.ellipsis,
                                      ),
                                    ),
                                  ],
                                ],
                              ),
                              if (cmd.description.isNotEmpty) ...[
                                const SizedBox(height: 2),
                                Text(
                                  cmd.description,
                                  style: const TextStyle(
                                    fontSize: 11.5,
                                    color: ConduitColors.textSecondary,
                                  ),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ],
                            ],
                          ),
                        ),
                        if (isFirst) ...[
                          const SizedBox(width: 6),
                          Text(
                            '↵',
                            key: const Key('slash_first_enter_hint'),
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 11.5,
                              color: ConduitColors.textMuted,
                            ),
                          ),
                        ],
                        const SizedBox(width: 6),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 6,
                            vertical: 2,
                          ),
                          decoration: BoxDecoration(
                            color: srcColor.withValues(alpha: 0.14),
                            borderRadius: BorderRadius.circular(5),
                          ),
                          child: Text(
                            _sourceLabel(cmd.source),
                            style: TextStyle(
                              fontSize: 10,
                              fontWeight: FontWeight.w600,
                              color: srcColor,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _PendingAttachmentChip extends StatelessWidget {
  const _PendingAttachmentChip({
    required this.attachment,
    required this.onTap,
    required this.onRemove,
  });

  final LocalPendingAttachment attachment;
  final VoidCallback onTap;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(10),
      child: Container(
        padding: const EdgeInsets.fromLTRB(6, 6, 4, 6),
        decoration: BoxDecoration(
          color: ConduitColors.surfaceElevated,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(
            color: attachment.uploadError != null
                ? ConduitColors.rose
                : ConduitColors.border,
          ),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (attachment.isImage && attachment.file != null)
              ClipRRect(
                borderRadius: BorderRadius.circular(6),
                child: Image.file(
                  attachment.file!,
                  width: 46,
                  height: 46,
                  fit: BoxFit.cover,
                ),
              )
            else
              const Padding(
                padding: EdgeInsets.symmetric(horizontal: 6),
                child: Icon(
                  Icons.insert_drive_file_outlined,
                  size: 20,
                  color: ConduitColors.cyan,
                ),
              ),
            const SizedBox(width: 6),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 110),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    attachment.filename,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.textPrimary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  if (attachment.uploading)
                    Text(
                      '上传 ${(attachment.uploadProgress * 100).toStringAsFixed(0)}%',
                      style: const TextStyle(
                        fontSize: 10,
                        color: ConduitColors.cyan,
                      ),
                    )
                  else if (attachment.uploadError != null)
                    const Text(
                      '上传失败',
                      style: TextStyle(fontSize: 10, color: ConduitColors.rose),
                    ),
                ],
              ),
            ),
            IconButton(
              icon: const Icon(Icons.close_rounded, size: 15),
              visualDensity: VisualDensity.compact,
              padding: EdgeInsets.zero,
              constraints: const BoxConstraints(minWidth: 26, minHeight: 26),
              onPressed: onRemove,
            ),
          ],
        ),
      ),
    );
  }
}
