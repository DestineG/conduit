import 'dart:async';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/state/conduit_scope.dart';
import '../../../core/state/queue_and_draft_store.dart';
import '../../../gen/proto/conduit/v2/control.pb.dart';
import '../../../gen/proto/conduit/v2/event.pb.dart';
import '../../../gen/proto/conduit/v2/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import '../../controls/control_bar.dart';
import 'file_preview_page.dart';
import 'queue_bar.dart';
import 'timeline_widgets.dart';

/// Modular bottom composer housing:
/// - Slash command autocomplete overlay + Enter/Tab top-candidate interceptor
/// - Gateway-persisted `MessageQueueBar` with lossless pull-to-edit
/// - Multi-select (up to 9) pending attachments tray + streaming upload progress
/// - Stop / Queue / Send button + schema-driven `ComposerControlBar`
class ComposerPanel extends StatefulWidget {
  const ComposerPanel({
    super.key,
    required this.scope,
    required this.sessionId,
    required this.session,
    required this.catalog,
    required this.promptController,
    required this.onFetchThumbnail,
    required this.onOpenCreatedSession,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final Session? session;
  final ControlCatalog? catalog;
  final TextEditingController promptController;
  final ThumbnailFetchCallback onFetchThumbnail;
  final ValueChanged<String> onOpenCreatedSession;

  @override
  State<ComposerPanel> createState() => _ComposerPanelState();
}

class _ComposerPanelState extends State<ComposerPanel> {
  static final RegExp _slashTokenPattern =
      RegExp(r'(?:^|[\s\n])([/／][^\s\n]*)$');

  final ImagePicker _imagePicker = ImagePicker();
  late final FocusNode _promptFocusNode;
  Timer? _draftDebounce;

  bool _slashMenuOpen = false;
  String _slashQuery = '';
  int? _slashTokenStart;
  int? _slashTokenEnd;
  bool _suppressNextSlashTrigger = false;
  bool _sending = false;
  String? _uploadProgressLabel;
  bool _queueExpanded = false;
  bool _queueManuallyCollapsed = false;

  @override
  void initState() {
    super.initState();
    _promptFocusNode = FocusNode(onKeyEvent: _handleKeyEvent);
    final saved = widget.scope.queues.draftFor(widget.sessionId);
    if (saved.isNotEmpty && widget.promptController.text.isEmpty) {
      _suppressNextSlashTrigger = true;
      widget.promptController.text = saved;
    }
    widget.promptController.addListener(_onTextChanged);
  }

  @override
  void dispose() {
    _draftDebounce?.cancel();
    // Safe in dispose(): notify: false NEVER triggers notifyListeners() during unmount.
    widget.scope.queues.setDraft(
      widget.sessionId,
      widget.promptController.text,
      notify: false,
    );
    widget.promptController.removeListener(_onTextChanged);
    _promptFocusNode.dispose();
    super.dispose();
  }

  void _unfocus() => FocusManager.instance.primaryFocus?.unfocus();

  void _onTextChanged() {
    _draftDebounce?.cancel();
    _draftDebounce = Timer(const Duration(milliseconds: 300), () {
      if (!mounted) return;
      widget.scope.queues.setDraft(
        widget.sessionId,
        widget.promptController.text,
        notify: false,
      );
    });
    _syncSlashOverlay();
  }

  List<SlashCommand> _currentSlashCandidates() {
    if (!_slashMenuOpen) return const [];
    final cmds = widget.catalog?.slashCommands ?? const <SlashCommand>[];
    if (cmds.isEmpty) return const [];
    return SlashCommandOverlay.filterCommands(cmds, _slashQuery);
  }

  KeyEventResult _handleKeyEvent(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    final isEnter = event.logicalKey == LogicalKeyboardKey.enter ||
        event.logicalKey == LogicalKeyboardKey.numpadEnter;
    final isTab = event.logicalKey == LogicalKeyboardKey.tab;
    if ((isEnter || isTab) && !HardwareKeyboard.instance.isShiftPressed) {
      final candidates = _currentSlashCandidates();
      if (candidates.isNotEmpty) {
        unawaited(_handleSlashSelected(candidates.first));
        return KeyEventResult.handled;
      }
    }
    return KeyEventResult.ignored;
  }

  void _syncSlashOverlay() {
    if (_suppressNextSlashTrigger) {
      _suppressNextSlashTrigger = false;
      return;
    }
    final text = widget.promptController.text;
    final cursor = widget.promptController.selection.baseOffset;
    if (cursor < 0 || cursor > text.length) {
      if (_slashMenuOpen) setState(() => _slashMenuOpen = false);
      return;
    }
    final prefix = text.substring(0, cursor);
    final match = _slashTokenPattern.firstMatch(prefix);
    if (match != null && (widget.catalog?.slashCommands.isNotEmpty ?? false)) {
      final token = match.group(1)!;
      final start = match.end - token.length;
      final query = token.substring(1);
      setState(() {
        _slashMenuOpen = true;
        _slashQuery = query;
        _slashTokenStart = start;
        _slashTokenEnd = cursor;
      });
    } else if (_slashMenuOpen) {
      setState(() {
        _slashMenuOpen = false;
        _slashQuery = '';
        _slashTokenStart = null;
        _slashTokenEnd = null;
      });
    }
  }

  Future<void> _handleSlashSelected(SlashCommand cmd) async {
    final name = cmd.name.trim().replaceFirst(RegExp(r'^/'), '');
    setState(() {
      _slashMenuOpen = false;
      _slashQuery = '';
    });

    if (cmd.executionMode ==
        SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION) {
      _unfocus();
      final messenger = ScaffoldMessenger.of(context);
      try {
        final resp = await widget.scope.controls.executeSlashCommand(
          widget.sessionId,
          name,
        );
        if (!mounted) return;
        _suppressNextSlashTrigger = true;
        widget.promptController.clear();
        widget.scope.queues.clearDraft(widget.sessionId);
        if (resp.hasCreatedSession() &&
            resp.createdSession.sessionId.isNotEmpty) {
          widget.onOpenCreatedSession(resp.createdSession.sessionId);
        } else if (resp.outputMarkdown.trim().isNotEmpty) {
          await showDialog<void>(
            context: context,
            builder: (ctx) => AlertDialog(
              title: Text('/$name'),
              content: SingleChildScrollView(
                child: SelectionArea(child: Text(resp.outputMarkdown)),
              ),
              actions: [
                TextButton(
                  onPressed: () => Navigator.of(ctx).pop(),
                  child: const Text('关闭'),
                ),
              ],
            ),
          );
        } else if (resp.message.isNotEmpty) {
          showConduitSnackBar(messenger, resp.message);
        }
      } catch (e) {
        if (mounted) {
          showConduitSnackBar(
            messenger,
            '执行 /$name 失败: ${e.toString().replaceFirst('Bad state: ', '')}',
          );
        }
      }
      return;
    }

    final text = widget.promptController.text;
    final start = _slashTokenStart ?? 0;
    final end = _slashTokenEnd ?? text.length;
    final replacement = '/$name ';
    final safeStart = start.clamp(0, text.length);
    final safeEnd = end.clamp(safeStart, text.length);
    final nextText =
        '${text.substring(0, safeStart)}$replacement${text.substring(safeEnd)}';
    _suppressNextSlashTrigger = true;
    widget.promptController.value = TextEditingValue(
      text: nextText,
      selection: TextSelection.collapsed(offset: safeStart + replacement.length),
    );
    setState(() {});
  }

  Future<List<String>> _uploadStagedAttachments() async {
    final staged = widget.scope.queues.pendingAttachmentsFor(widget.sessionId);
    if (staged.isEmpty) return const <String>[];
    final ids = <String>[];
    final total = staged.length;
    try {
      for (var i = 0; i < total; i++) {
        final att = staged[i];
        if (att.uploadedBlobId != null && att.uploadedBlobId!.isNotEmpty) {
          ids.add(att.uploadedBlobId!);
          continue;
        }
        if (mounted) {
          setState(() => _uploadProgressLabel = '正在上传 ${i + 1}/$total · 0%');
        }
        final AttachmentRef ref;
        if (att.file != null) {
          ref = await widget.scope.media.uploadFileStream(
            sessionId: widget.sessionId,
            filename: att.filename,
            mimeType: att.mimeType,
            file: att.file!,
            onProgress: (sent, totalBytes) {
              if (!mounted || totalBytes <= 0) return;
              final pct = ((sent * 100) ~/ totalBytes).clamp(0, 100);
              setState(
                () => _uploadProgressLabel = '正在上传 ${i + 1}/$total · $pct%',
              );
            },
          );
        } else {
          ref = await widget.scope.media.uploadBytes(
            sessionId: widget.sessionId,
            filename: att.filename,
            mimeType: att.mimeType,
            bytes: att.bytes!,
          );
        }
        ids.add(ref.blobId);
      }
      return ids;
    } finally {
      if (mounted && _uploadProgressLabel != null) {
        setState(() => _uploadProgressLabel = null);
      }
    }
  }

  Future<void> _sendNow() async {
    final text = widget.promptController.text.trim();
    final hasAtts =
        widget.scope.queues.pendingAttachmentsFor(widget.sessionId).isNotEmpty;
    if ((text.isEmpty && !hasAtts) || _sending) return;
    setState(() {
      _sending = true;
      _slashMenuOpen = false;
    });
    final messenger = ScaffoldMessenger.of(context);
    try {
      final blobIds =
          hasAtts ? await _uploadStagedAttachments() : const <String>[];
      final modelOverride =
          widget.scope.queues.pendingNextTurnModelFor(widget.sessionId);
      final settingOverrides =
          widget.scope.queues.pendingNextTurnSettingsFor(widget.sessionId);
      await widget.scope.timelines.sendTurn(
        widget.sessionId,
        text,
        attachmentBlobIds: blobIds.isNotEmpty ? blobIds : null,
        modelOverride: modelOverride,
        settingOverrides: settingOverrides.isNotEmpty ? settingOverrides : null,
      );
      _draftDebounce?.cancel();
      _suppressNextSlashTrigger = true;
      widget.promptController.clear();
      widget.scope.queues.clearDraft(widget.sessionId);
      widget.scope.queues.clearPendingAttachments(widget.sessionId);
      widget.scope.queues.clearPendingOverrides(widget.sessionId);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          messenger,
          '发送失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _enqueue() async {
    final text = widget.promptController.text.trim();
    final hasAtts =
        widget.scope.queues.pendingAttachmentsFor(widget.sessionId).isNotEmpty;
    if ((text.isEmpty && !hasAtts) || _sending) return;
    setState(() {
      _sending = true;
      _slashMenuOpen = false;
    });
    final messenger = ScaffoldMessenger.of(context);
    try {
      final blobIds =
          hasAtts ? await _uploadStagedAttachments() : const <String>[];
      final modelOverride =
          widget.scope.queues.pendingNextTurnModelFor(widget.sessionId);
      final settingOverrides =
          widget.scope.queues.pendingNextTurnSettingsFor(widget.sessionId);
      final queueState = await widget.scope.queues.enqueueTurn(
        widget.sessionId,
        text,
        attachmentBlobIds: blobIds.isNotEmpty ? blobIds : null,
        modelOverride: modelOverride,
        settingOverrides: settingOverrides.isNotEmpty ? settingOverrides : null,
      );
      if (queueState.items.length >= 2 && !_queueManuallyCollapsed) {
        _queueExpanded = true;
      }
      _draftDebounce?.cancel();
      _suppressNextSlashTrigger = true;
      widget.promptController.clear();
      widget.scope.queues.clearDraft(widget.sessionId);
      widget.scope.queues.clearPendingAttachments(widget.sessionId);
      widget.scope.queues.clearPendingOverrides(widget.sessionId);
      if (mounted) {
        showConduitSnackBar(messenger, '已加入队列，当前任务完成后自动发送');
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          messenger,
          '加入队列失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _openAttachmentSheet() async {
    _unfocus();
    final current = widget.scope.queues.pendingAttachmentsFor(widget.sessionId);
    final remaining = QueueAndDraftStore.maxAttachmentsPerTurn - current.length;
    if (remaining <= 0) {
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '单条消息最多附加 ${QueueAndDraftStore.maxAttachmentsPerTurn} 个文件',
      );
      return;
    }

    final action = await showModalBottomSheet<String>(
      context: context,
      builder: (ctx) => SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              key: const Key('attach_opt_camera'),
              leading: const Icon(
                Icons.photo_camera_outlined,
                color: ConduitColors.cyan,
              ),
              title: const Text('拍照'),
              onTap: () => Navigator.of(ctx).pop('camera'),
            ),
            ListTile(
              key: const Key('attach_opt_gallery'),
              leading: const Icon(
                Icons.photo_library_outlined,
                color: ConduitColors.emerald,
              ),
              title: const Text('相册选图（支持多选）'),
              onTap: () => Navigator.of(ctx).pop('gallery'),
            ),
            ListTile(
              key: const Key('attach_opt_file'),
              leading: const Icon(
                Icons.attach_file_rounded,
                color: ConduitColors.accent,
              ),
              title: const Text('选择文件（支持多选）'),
              onTap: () => Navigator.of(ctx).pop('file'),
            ),
            const SizedBox(height: 6),
          ],
        ),
      ),
    );
    _unfocus();
    if (!mounted || action == null) return;

    try {
      final toAdd = <PendingAttachment>[];
      if (action == 'camera') {
        final picked = await _imagePicker.pickImage(
          source: ImageSource.camera,
          maxWidth: 2048,
          maxHeight: 2048,
        );
        if (picked != null) {
          final file = picked.path.isNotEmpty ? File(picked.path) : null;
          final size = file != null ? await file.length() : 0;
          final name = picked.name.isNotEmpty ? picked.name : 'image.jpg';
          toAdd.add(
            PendingAttachment(
              filename: name,
              mimeType: _guessMime(name, fallback: 'image/jpeg'),
              file: file,
              sizeBytes: size,
              isImage: true,
            ),
          );
        }
      } else if (action == 'gallery') {
        final List<XFile> pickedList;
        if (remaining >= 2) {
          pickedList = await _imagePicker.pickMultiImage(
            maxWidth: 2048,
            maxHeight: 2048,
            limit: remaining,
          );
        } else {
          final single = await _imagePicker.pickImage(
            source: ImageSource.gallery,
            maxWidth: 2048,
            maxHeight: 2048,
          );
          pickedList = single != null ? [single] : const [];
        }
        for (final picked in pickedList.take(remaining)) {
          final file = picked.path.isNotEmpty ? File(picked.path) : null;
          final size = file != null ? await file.length() : 0;
          final name = picked.name.isNotEmpty ? picked.name : 'image.jpg';
          toAdd.add(
            PendingAttachment(
              filename: name,
              mimeType: _guessMime(name, fallback: 'image/jpeg'),
              file: file,
              sizeBytes: size,
              isImage: true,
            ),
          );
        }
      } else if (action == 'file') {
        final files = await FilePicker.pickFiles();
        for (final f in files.take(remaining)) {
          if (f.path == null || f.path!.isEmpty) continue;
          final localFile = File(f.path!);
          final size = await localFile.length();
          if (size <= 0) continue;
          final mime = _guessMime(f.name);
          toAdd.add(
            PendingAttachment(
              filename: f.name,
              mimeType: mime,
              file: localFile,
              sizeBytes: size,
              isImage: mime.startsWith('image/'),
            ),
          );
        }
      }
      if (toAdd.isNotEmpty && mounted) {
        widget.scope.queues.addPendingAttachments(widget.sessionId, toAdd);
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '选择附件失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
    }
  }

  void _openPendingPreview(int idx) {
    final list = widget.scope.queues.pendingAttachmentsFor(widget.sessionId);
    if (idx < 0 || idx >= list.length) return;
    _unfocus();
    final target = list[idx];
    if (target.file == null &&
        target.bytes == null &&
        target.remoteFilePath != null &&
        target.remoteFilePath!.isNotEmpty) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            media: widget.scope.media,
            sessionId: widget.sessionId,
            filePath: target.remoteFilePath!,
          ),
        ),
      );
      return;
    }
    if (target.isImage && (target.file != null || target.bytes != null)) {
      final imageIndices = <int>[];
      final images = <LocalPreviewItem>[];
      for (var i = 0; i < list.length; i++) {
        final a = list[i];
        if (a.isImage && (a.file != null || a.bytes != null)) {
          imageIndices.add(i);
          images.add(
            LocalPreviewItem(
              filename: a.filename,
              mimeType: a.mimeType,
              file: a.file,
              bytes: a.bytes,
              sizeBytes: a.sizeBytes,
            ),
          );
        }
      }
      if (images.isEmpty) return;
      final initPos = imageIndices.indexOf(idx).clamp(0, images.length - 1);
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => LocalImagePreviewPage(
            images: images,
            initialIndex: initPos,
            onDeleteAt: (imgPos) {
              if (imgPos < 0 || imgPos >= imageIndices.length) return;
              final origIdx = imageIndices.removeAt(imgPos);
              for (var j = imgPos; j < imageIndices.length; j++) {
                if (imageIndices[j] > origIdx) imageIndices[j]--;
              }
              widget.scope.queues
                  .removePendingAttachmentAt(widget.sessionId, origIdx);
            },
          ),
        ),
      );
      return;
    }
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => LocalFilePreviewPage(
          item: LocalPreviewItem(
            filename: target.filename,
            mimeType: target.mimeType,
            file: target.file,
            bytes: target.bytes,
            sizeBytes: target.sizeBytes,
          ),
          onDelete: () => widget.scope.queues
              .removePendingAttachmentAt(widget.sessionId, idx),
        ),
      ),
    );
  }

  Future<void> _pullQueuedToEdit(QueuedTurn item) async {
    final messenger = ScaffoldMessenger.of(context);
    final existing = widget.promptController.text;
    final nextText = existing.trim().isNotEmpty
        ? (item.prompt.isNotEmpty ? '$existing\n${item.prompt}' : existing)
        : item.prompt;
    _suppressNextSlashTrigger = true;
    widget.promptController.text = nextText;
    widget.promptController.selection =
        TextSelection.collapsed(offset: nextText.length);

    final restored = <PendingAttachment>[];
    for (final a in item.attachments) {
      final cachedFile = widget.scope.media.cachedLocalFileForBlob(a.blobId);
      restored.add(
        PendingAttachment(
          filename: a.filename.isNotEmpty ? a.filename : '附件',
          mimeType: a.mimeType.isNotEmpty
              ? a.mimeType
              : 'application/octet-stream',
          file: cachedFile,
          sizeBytes: a.sizeBytes.toInt(),
          isImage: a.isImage,
          uploadedBlobId: a.blobId,
          remoteFilePath: a.filePath.isNotEmpty ? a.filePath : null,
        ),
      );
    }
    if (restored.isNotEmpty) {
      widget.scope.queues.addPendingAttachments(widget.sessionId, restored);
    }
    if (item.hasModelOverride()) {
      widget.scope.queues
          .setPendingNextTurnModel(widget.sessionId, item.modelOverride);
    }
    for (final sv in item.settingOverrides) {
      widget.scope.queues.putPendingNextTurnSetting(widget.sessionId, sv);
    }

    await widget.scope.queues.removeQueuedTurn(widget.sessionId, item.queueId);
    if (existing.trim().isNotEmpty && mounted) {
      showConduitSnackBar(messenger, '已追加到当前草稿末尾');
    }
  }

  Future<void> _handleModelSelected(ModelSelection sel) async {
    final messenger = ScaffoldMessenger.of(context);
    final scope = widget.catalog?.modelScope ?? ControlScope.CONTROL_SCOPE_NEXT_TURN;
    final resp = await widget.scope.controls.updateSessionConfig(
      widget.sessionId,
      model: sel,
    );
    if (!mounted) return;
    if (resp.effectiveNextTurn || scope == ControlScope.CONTROL_SCOPE_NEXT_TURN) {
      widget.scope.queues.setPendingNextTurnModel(widget.sessionId, sel);
    } else {
      widget.scope.queues.setPendingNextTurnModel(widget.sessionId, null);
    }
    final notice = resp.notice.isNotEmpty
        ? resp.notice
        : (resp.effectiveNextTurn
            ? '已设置下轮模型：${sel.displayLabel}'
            : '已切换模型：${sel.displayLabel}');
    showConduitSnackBar(messenger, notice);
  }

  Future<void> _handleSettingSelected(
    SettingValue val, {
    required bool confirmed,
  }) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      final resp = await widget.scope.controls.updateSessionConfig(
        widget.sessionId,
        settings: [val],
        confirmed: confirmed,
      );
      if (!mounted) return;
      if (resp.effectiveNextTurn) {
        widget.scope.queues.putPendingNextTurnSetting(widget.sessionId, val);
      }
      showConduitSnackBar(
        messenger,
        resp.notice.isNotEmpty ? resp.notice : '已更新策略设置',
      );
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          messenger,
          '更新策略失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
    }
  }

  Future<void> _showSendActionSheet() async {
    final action = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surfaceElevated,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
      ),
      builder: (ctx) => SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 10, 12, 14),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 36,
                height: 4,
                margin: const EdgeInsets.only(bottom: 10),
                decoration: BoxDecoration(
                  color: ConduitColors.border,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
              ListTile(
                key: const Key('composer_action_enqueue'),
                leading: const Icon(
                  Icons.playlist_add_rounded,
                  color: ConduitColors.cyan,
                ),
                title: const Text(
                  '加入队列',
                  style: TextStyle(
                    color: ConduitColors.textPrimary,
                    fontSize: 15,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                subtitle: const Text(
                  '排入待发队列，按序自动执行或随时拉回编辑',
                  style: TextStyle(
                    color: ConduitColors.textMuted,
                    fontSize: 12,
                  ),
                ),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12),
                ),
                onTap: () => Navigator.of(ctx).pop('enqueue'),
              ),
              const SizedBox(height: 4),
              ListTile(
                key: const Key('composer_action_send_now'),
                leading: const Icon(
                  Icons.send_rounded,
                  color: ConduitColors.accent,
                ),
                title: const Text(
                  '立即发送',
                  style: TextStyle(
                    color: ConduitColors.textPrimary,
                    fontSize: 15,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                subtitle: const Text(
                  '跳过队列直接发送给当前会话',
                  style: TextStyle(
                    color: ConduitColors.textMuted,
                    fontSize: 12,
                  ),
                ),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12),
                ),
                onTap: () => Navigator.of(ctx).pop('send_now'),
              ),
            ],
          ),
        ),
      ),
    );
    if (!mounted || action == null) return;
    if (action == 'enqueue') {
      await _enqueue();
    } else if (action == 'send_now') {
      await _sendNow();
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

  @override
  Widget build(BuildContext context) {
    final session = widget.session;
    final caps = session?.hasCapabilities() == true ? session!.capabilities : null;
    final isRunning =
        session?.activity.status == SessionStatus.SESSION_STATUS_RUNNING;
    final canInterrupt = caps != null &&
        caps.interrupt != InterruptCapability.INTERRUPT_CAPABILITY_NONE &&
        caps.interrupt != InterruptCapability.INTERRUPT_CAPABILITY_UNSPECIFIED &&
        isRunning;
    final supportsQueue = caps == null || caps.messageQueue;
    final supportsAttachments =
        caps != null && caps.supportedAttachments.isNotEmpty;
    final hasSlashSupport = widget.catalog != null &&
        widget.catalog!.slashCommandScope !=
            ControlScope.CONTROL_SCOPE_UNSUPPORTED;

    return ListenableBuilder(
      listenable: widget.scope.queues,
      builder: (context, _) {
        final queuedItems = widget.scope.queues.queuedTurnsFor(widget.sessionId);
        final queueCount = queuedItems.isNotEmpty
            ? queuedItems.length
            : (session?.queue.count ?? 0);
        final queuePaused = widget.scope.queues.isQueuePaused(widget.sessionId);
        if (queuedItems.length >= 2 &&
            !_queueExpanded &&
            !_queueManuallyCollapsed) {
          _queueExpanded = true;
        } else if (queuedItems.length < 2 && _queueManuallyCollapsed) {
          _queueManuallyCollapsed = false;
        }

        final pendingAtts =
            widget.scope.queues.pendingAttachmentsFor(widget.sessionId);
        final pendingModel =
            widget.scope.queues.pendingNextTurnModelFor(widget.sessionId);
        final pendingSettings =
            widget.scope.queues.pendingNextTurnSettingsFor(widget.sessionId);

        final isBusy = isRunning ||
            session?.activity.status ==
                SessionStatus.SESSION_STATUS_WAITING_APPROVAL ||
            (session?.activity.activeSubagents ?? 0) > 0;
        final hasContent = widget.promptController.text.trim().isNotEmpty ||
            pendingAtts.isNotEmpty;
        final showStopBtn = canInterrupt && !hasContent;
        final showQueueBtn = !showStopBtn && isBusy && supportsQueue;

        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_slashMenuOpen &&
                widget.catalog != null &&
                widget.catalog!.slashCommands.isNotEmpty)
              SlashCommandOverlay(
                commands: widget.catalog!.slashCommands,
                query: _slashQuery,
                onSelect: _handleSlashSelected,
                onDismiss: () => setState(() {
                  _slashMenuOpen = false;
                  _slashQuery = '';
                }),
              ),
            SafeArea(
              top: false,
              child: Container(
                padding: const EdgeInsets.fromLTRB(12, 8, 12, 10),
                decoration: const BoxDecoration(
                  color: ConduitColors.surface,
                  border: Border(top: BorderSide(color: ConduitColors.border)),
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (queueCount > 0) ...[
                      MessageQueueBar(
                        count: queueCount,
                        paused: queuePaused,
                        expanded: _queueExpanded,
                        items: queuedItems,
                        onToggleExpand: () => setState(() {
                          _queueExpanded = !_queueExpanded;
                          _queueManuallyCollapsed = !_queueExpanded;
                        }),
                        onResume: () =>
                            widget.scope.queues.resumeQueue(widget.sessionId),
                        onFlushNow: (it) => widget.scope.queues.flushQueueNow(
                          widget.sessionId,
                          queueId: it.queueId,
                        ),
                        onPullToEdit: _pullQueuedToEdit,
                        onRemove: (it) => widget.scope.queues.removeQueuedTurn(
                          widget.sessionId,
                          it.queueId,
                        ),
                      ),
                      const SizedBox(height: 8),
                    ],
                    if (_uploadProgressLabel != null) ...[
                      Padding(
                        padding: const EdgeInsets.only(bottom: 6),
                        child: Row(
                          children: [
                            const SizedBox(
                              width: 12,
                              height: 12,
                              child: CircularProgressIndicator(
                                strokeWidth: 1.8,
                                color: ConduitColors.cyan,
                              ),
                            ),
                            const SizedBox(width: 8),
                            Text(
                              _uploadProgressLabel!,
                              style: const TextStyle(
                                fontSize: 11.5,
                                color: ConduitColors.cyan,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                    if (pendingAtts.isNotEmpty) ...[
                      SizedBox(
                        key: const Key('pending_attachments_strip'),
                        height: 54,
                        child: ListView.separated(
                          scrollDirection: Axis.horizontal,
                          itemCount: pendingAtts.length,
                          separatorBuilder: (_, _) => const SizedBox(width: 8),
                          itemBuilder: (_, idx) {
                            final att = pendingAtts[idx];
                            return Container(
                              padding: const EdgeInsets.fromLTRB(6, 4, 4, 4),
                              decoration: BoxDecoration(
                                color: ConduitColors.surfaceElevated,
                                borderRadius: BorderRadius.circular(10),
                                border: Border.all(
                                  color: ConduitColors.borderStrong,
                                ),
                              ),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  InkWell(
                                    key: Key('pending_attachment_preview_$idx'),
                                    borderRadius: BorderRadius.circular(8),
                                    onTap: () => _openPendingPreview(idx),
                                    child: Row(
                                      mainAxisSize: MainAxisSize.min,
                                      children: [
                                        if (att.isImage && att.file != null)
                                          ClipRRect(
                                            borderRadius:
                                                BorderRadius.circular(6),
                                            child: Image.file(
                                              att.file!,
                                              width: 40,
                                              height: 40,
                                              cacheWidth: 160,
                                              fit: BoxFit.cover,
                                            ),
                                          )
                                        else if (att.isImage &&
                                            att.bytes != null)
                                          ClipRRect(
                                            borderRadius:
                                                BorderRadius.circular(6),
                                            child: Image.memory(
                                              att.bytes!,
                                              width: 40,
                                              height: 40,
                                              cacheWidth: 160,
                                              fit: BoxFit.cover,
                                            ),
                                          )
                                        else if (att.isImage &&
                                            att.remoteFilePath != null &&
                                            att.remoteFilePath!.isNotEmpty)
                                          _PendingRemoteThumb(
                                            path: att.remoteFilePath!,
                                            onFetch: widget.onFetchThumbnail,
                                          )
                                        else
                                          Icon(
                                            att.isImage
                                                ? Icons.image_outlined
                                                : Icons
                                                    .insert_drive_file_outlined,
                                            size: 20,
                                            color: ConduitColors.cyan,
                                          ),
                                        const SizedBox(width: 6),
                                        ConstrainedBox(
                                          constraints: const BoxConstraints(
                                            maxWidth: 110,
                                          ),
                                          child: Text(
                                            att.filename,
                                            overflow: TextOverflow.ellipsis,
                                            style: const TextStyle(
                                              fontSize: 11.5,
                                            ),
                                          ),
                                        ),
                                      ],
                                    ),
                                  ),
                                  IconButton(
                                    padding: EdgeInsets.zero,
                                    constraints: const BoxConstraints(
                                      minWidth: 24,
                                      minHeight: 24,
                                    ),
                                    iconSize: 15,
                                    onPressed: () => widget.scope.queues
                                        .removePendingAttachmentAt(
                                      widget.sessionId,
                                      idx,
                                    ),
                                    icon: const Icon(
                                      Icons.close_rounded,
                                      color: ConduitColors.textMuted,
                                    ),
                                  ),
                                ],
                              ),
                            );
                          },
                        ),
                      ),
                      const SizedBox(height: 8),
                    ],
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        if (supportsAttachments) ...[
                          SizedBox(
                            height: 44,
                            width: 38,
                            child: IconButton(
                              key: const Key('composer_attach_button'),
                              tooltip: '添加图片或文件',
                              padding: EdgeInsets.zero,
                              onPressed: _sending ? null : _openAttachmentSheet,
                              icon: const Icon(
                                Icons.add_circle_outline_rounded,
                                size: 23,
                                color: ConduitColors.textSecondary,
                              ),
                            ),
                          ),
                          const SizedBox(width: 4),
                        ],
                        Expanded(
                          child: TextField(
                            key: const Key('prompt_composer_input'),
                            controller: widget.promptController,
                            focusNode: _promptFocusNode,
                            minLines: 1,
                            maxLines: 5,
                            keyboardType: TextInputType.multiline,
                            textInputAction: TextInputAction.newline,
                            inputFormatters: [
                              _SlashEnterInterceptorFormatter(
                                getCandidates: _currentSlashCandidates,
                                onSelectFirst: (cmd) =>
                                    unawaited(_handleSlashSelected(cmd)),
                              ),
                            ],
                            onChanged: (_) => setState(() {}),
                            decoration: InputDecoration(
                              hintText: hasSlashSupport
                                  ? '输入消息，输入 / 唤起命令'
                                  : '输入消息...',
                              isDense: true,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        SizedBox(
                          height: 44,
                          width: 44,
                          child: showStopBtn
                              ? FilledButton(
                                  key: const Key('composer_stop_button'),
                                  onPressed: () => widget.scope.timelines
                                      .cancelTurn(widget.sessionId),
                                  style: FilledButton.styleFrom(
                                    backgroundColor: ConduitColors.rose,
                                    foregroundColor: Colors.white,
                                    padding: EdgeInsets.zero,
                                    shape: RoundedRectangleBorder(
                                      borderRadius: BorderRadius.circular(10),
                                    ),
                                  ),
                                  child: const Icon(
                                    Icons.stop_rounded,
                                    size: 22,
                                  ),
                                )
                              : FilledButton(
                                  key: Key(
                                    showQueueBtn
                                        ? 'composer_queue_button'
                                        : 'prompt_send_button',
                                  ),
                                  onPressed: _sending
                                      ? null
                                      : (showQueueBtn ? _enqueue : _sendNow),
                                  onLongPress:
                                      (supportsQueue && hasContent && !_sending)
                                          ? _showSendActionSheet
                                          : null,
                                  style: FilledButton.styleFrom(
                                    backgroundColor: showQueueBtn
                                        ? ConduitColors.cyan
                                        : null,
                                    foregroundColor:
                                        showQueueBtn ? Colors.black : null,
                                    padding: EdgeInsets.zero,
                                    shape: RoundedRectangleBorder(
                                      borderRadius: BorderRadius.circular(10),
                                    ),
                                  ),
                                  child: _sending
                                      ? const SizedBox(
                                          width: 18,
                                          height: 18,
                                          child: CircularProgressIndicator(
                                            strokeWidth: 2,
                                            color: Colors.white,
                                          ),
                                        )
                                      : Icon(
                                          showQueueBtn
                                              ? Icons.playlist_add_rounded
                                              : Icons.send_rounded,
                                          size: showQueueBtn ? 22 : 19,
                                        ),
                                ),
                        ),
                      ],
                    ),
                    ComposerControlBar(
                      catalog: widget.catalog,
                      isCreateMode: false,
                      activeModel: session?.hasActiveModel() == true
                          ? session!.activeModel
                          : null,
                      pendingNextTurnModel: pendingModel,
                      activeSettings: session?.activeSettings ?? const [],
                      pendingSettings: pendingSettings,
                      onModelSelected: _handleModelSelected,
                      onSettingSelected: _handleSettingSelected,
                      onRefreshCatalog: session == null ||
                              session.agentId.isEmpty
                          ? null
                          : () => widget.scope.controls.getControlCatalog(
                                session.agentId,
                                sessionId: session.sessionId,
                                workspaceRoot: session.project.workspaceRoot,
                                forceRefresh: true,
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
}

class _SlashEnterInterceptorFormatter extends TextInputFormatter {
  _SlashEnterInterceptorFormatter({
    required this.getCandidates,
    required this.onSelectFirst,
  });

  final List<SlashCommand> Function() getCandidates;
  final ValueChanged<SlashCommand> onSelectFirst;

  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    final candidates = getCandidates();
    if (candidates.isEmpty) return newValue;
    if (oldValue.composing.isValid && !oldValue.composing.isCollapsed) {
      return newValue;
    }
    if (newValue.text.length != oldValue.text.length + 1) return newValue;
    final cursor = newValue.selection.baseOffset;
    final insertedIdx = cursor > 0 && cursor <= newValue.text.length
        ? cursor - 1
        : newValue.text.length - 1;
    if (insertedIdx < 0 || newValue.text[insertedIdx] != '\n') return newValue;
    final first = candidates.first;
    scheduleMicrotask(() => onSelectFirst(first));
    return oldValue;
  }
}

class _PendingRemoteThumb extends StatefulWidget {
  const _PendingRemoteThumb({
    required this.path,
    required this.onFetch,
  });

  final String path;
  final ThumbnailFetchCallback onFetch;

  @override
  State<_PendingRemoteThumb> createState() => _PendingRemoteThumbState();
}

class _PendingRemoteThumbState extends State<_PendingRemoteThumb> {
  Uint8List? _bytes;
  int _loadGen = 0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant _PendingRemoteThumb oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.path != widget.path) {
      _bytes = null;
      _load();
    }
  }

  void _load() {
    final gen = ++_loadGen;
    widget.onFetch(widget.path).then((data) {
      if (!mounted || gen != _loadGen) return;
      if (data != null && data.isNotEmpty) setState(() => _bytes = data);
    }).catchError((_) {});
  }

  @override
  Widget build(BuildContext context) {
    if (_bytes != null) {
      return ClipRRect(
        borderRadius: BorderRadius.circular(6),
        child: Image.memory(
          _bytes!,
          width: 40,
          height: 40,
          cacheWidth: 160,
          fit: BoxFit.cover,
        ),
      );
    }
    return const Icon(
      Icons.image_outlined,
      size: 20,
      color: ConduitColors.cyan,
    );
  }
}
