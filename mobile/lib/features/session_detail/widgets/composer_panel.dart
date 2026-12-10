import 'dart:async';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/services.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import '../../../core/conduit_scope.dart';
import '../../../core/intent/composer_local.dart';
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
  });

  final ConduitAppScope scope;
  final String sessionId;
  final SessionMirror mirror;
  final ControlCatalog? catalog;
  final TextEditingController promptController;
  final FocusNode promptFocusNode;

  @override
  State<SessionComposerPanel> createState() => _SessionComposerPanelState();
}

class _SessionComposerPanelState extends State<SessionComposerPanel> {
  static const _uuid = Uuid();
  final ImagePicker _imagePicker = ImagePicker();

  bool _slashMenuOpen = false;
  String _slashQuery = '';
  bool _queueExpanded = false;
  int _lastQueueCount = 0;
  bool _submitting = false;
  bool _cancellingRequest = false;
  bool _switchingSuggestedAccount = false;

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
    widget.scope.composer.setComposingIme(
      widget.sessionId,
      val.composing.isValid && !val.composing.isCollapsed,
    );
    widget.scope.composer.setLocalText(widget.sessionId, val.text);

    // Slash command detection (only when text starts with `/` or `／`)
    final trimmedLeft = val.text.trimLeft();
    if ((trimmedLeft.startsWith('/') || trimmedLeft.startsWith('／')) &&
        !trimmedLeft.contains(' ') &&
        !trimmedLeft.contains('\n')) {
      final q = trimmedLeft.substring(1).toLowerCase();
      if (!_slashMenuOpen || _slashQuery != q) {
        setState(() {
          _slashMenuOpen = true;
          _slashQuery = q;
        });
      }
    } else if (_slashMenuOpen) {
      setState(() {
        _slashMenuOpen = false;
        _slashQuery = '';
      });
    }
  }

  List<SlashCommand> _filteredSlashCommands() {
    final cmds = widget.catalog?.slashCommands ?? const <SlashCommand>[];
    final available = cmds.where((c) => c.available).toList();
    if (_slashQuery.isEmpty) return available;
    return available
        .where(
          (c) =>
              c.name.toLowerCase().contains(_slashQuery) ||
              c.description.toLowerCase().contains(_slashQuery),
        )
        .toList();
  }

  Future<void> _selectSlashCommand(SlashCommand cmd) async {
    setState(() {
      _slashMenuOpen = false;
      _slashQuery = '';
    });
    if (cmd.executionMode ==
            SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION &&
        cmd.behavior ==
            SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND) {
      widget.promptController.clear();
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

    final filled = '/${cmd.name} ';
    widget.promptController.value = TextEditingValue(
      text: filled,
      selection: TextSelection.collapsed(offset: filled.length),
    );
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

  Future<void> _uploadStagedAttachment(LocalPendingAttachment att) async {
    if (att.file == null || att.isUploaded || att.uploading) return;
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
    }
  }

  Future<void> _submitWithMode(SubmitInputMode mode) async {
    if (_submitting) return;
    final text = widget.promptController.text.trim();
    final atts = widget.scope.composer.attachmentsFor(widget.sessionId);
    if (text.isEmpty && atts.isEmpty) return;

    setState(() => _submitting = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      // Ensure all pending files are uploaded before submitting
      for (final att in atts) {
        if (!att.isUploaded && att.file != null) {
          await _uploadStagedAttachment(att);
          if (!att.isUploaded) {
            throw StateError('附件「${att.filename}」上传失败，请重试');
          }
        }
      }

      final refs = atts.map((a) => a.toAttachmentRef()).toList();
      final baseRev = widget.scope.composer.draftRevFor(widget.sessionId);

      // Clear local composer immediately so user feels instant responsiveness;
      // IntentLedger renders the ghost bubble while RPC completes.
      widget.promptController.clear();
      widget.scope.composer.clearLocal(widget.sessionId);

      final resp = await widget.scope.commands.submitToSession(
        sessionId: widget.sessionId,
        text: text,
        attachments: refs,
        mode: mode,
        baseDraftRev: baseRev,
        clearDraft: true,
      );
      if (mounted &&
          resp.disposition == SubmitDisposition.SUBMIT_DISPOSITION_QUEUED) {
        showConduitSnackBar(
          messenger,
          '已排入队列第 #${resp.queuePosition > 0 ? resp.queuePosition : 1} 位',
        );
      } else if (mounted &&
          resp.disposition == SubmitDisposition.SUBMIT_DISPOSITION_STEERED) {
        showConduitSnackBar(messenger, '已向当前运行轮次插话');
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(messenger, '发送失败: $e');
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
    required bool canSteer,
    required bool canInterrupt,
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
              ListTile(
                key: const Key('submit_mode_enqueue'),
                leading: const Icon(
                  Icons.playlist_add_rounded,
                  color: ConduitColors.cyan,
                ),
                title: const Text('加入排队'),
                subtitle: const Text(
                  '固定排入待发队列，按顺序执行',
                  style: TextStyle(fontSize: 12),
                ),
                onTap: () => Navigator.of(ctx)
                    .pop(SubmitInputMode.SUBMIT_INPUT_MODE_ENQUEUE),
              ),
              if (canSteer)
                ListTile(
                  key: const Key('submit_mode_steer'),
                  leading: const Icon(
                    Icons.bolt_rounded,
                    color: ConduitColors.emerald,
                  ),
                  title: const Text('运行中插话 (Steer)'),
                  subtitle: const Text(
                    '不中断当前轮次，直接向正在执行的 Agent 补充指令',
                    style: TextStyle(fontSize: 12),
                  ),
                  onTap: () => Navigator.of(ctx)
                      .pop(SubmitInputMode.SUBMIT_INPUT_MODE_STEER),
                ),
              if (canInterrupt)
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
            ],
          ),
        ),
      ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
    if (!mounted || mode == null) return;
    await _submitWithMode(mode);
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
    final picked = await showModelPickerSheet(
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
    if (picked != null && mounted) {
      final messenger = ScaffoldMessenger.of(context);
      final resp = await widget.scope.commands.setSessionConfig(
        sessionId: widget.sessionId,
        model: picked,
        expectedConfigRev: detail?.config.configRev,
      );
      if (mounted) {
        showConduitSnackBar(
          messenger,
          resp.notice.isNotEmpty
              ? resp.notice
              : '已更新模型：${picked.displayLabel}',
        );
      }
    }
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

        // Authoritative server-computed action_mask: zero phase== business branching!
        final actionMask = row?.actionMask ?? 0;
        final canInterrupt = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value) !=
            0;
        final canSteer = (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_STEER.value) !=
            0;
        final isCancelling =
            row?.phase == SessionPhase.SESSION_PHASE_CANCELLING;
        final isUnknown = row?.phase == SessionPhase.SESSION_PHASE_UNKNOWN;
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
        final sessionBusyForSwitch =
            canInterrupt || canSteer || (row?.activeChildren ?? 0) > 0;

        final slashCandidates =
            _slashMenuOpen ? _filteredSlashCommands() : const <SlashCommand>[];

        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_slashMenuOpen && slashCandidates.isNotEmpty)
              _SlashCommandDropdown(
                commands: slashCandidates,
                onSelect: _selectSlashCommand,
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
                        onToggleExpand: () =>
                            setState(() => _queueExpanded = !_queueExpanded),
                        onTogglePause: () => widget.scope.commands
                            .setQueuePaused(
                              sessionId: widget.sessionId,
                              paused: !(queue?.paused ?? false),
                            ),
                        onPullToDraft: (item) => widget.scope.commands
                            .pullQueueItemToDraft(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                            ),
                        onMoveUp: (item) {
                          final idx = queueItems
                              .indexWhere((e) => e.itemId == item.itemId);
                          if (idx > 0 && queue != null) {
                            widget.scope.commands.moveQueueItem(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                              targetIndex: idx - 1,
                              expectedQueueVersion: queue.version,
                            );
                          }
                        },
                        onMoveDown: (item) {
                          final idx = queueItems
                              .indexWhere((e) => e.itemId == item.itemId);
                          if (idx >= 0 &&
                              idx < queueItems.length - 1 &&
                              queue != null) {
                            widget.scope.commands.moveQueueItem(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                              targetIndex: idx + 1,
                              expectedQueueVersion: queue.version,
                            );
                          }
                        },
                        onFlushNow: (item) => widget.scope.commands
                            .flushQueueItem(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                            ),
                        onRemove: (item) {
                          if (queue != null) {
                            widget.scope.commands.removeQueueItem(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                              expectedQueueVersion: queue.version,
                            );
                          }
                        },
                        onConfirmResend: (item) => widget.scope.commands
                            .resolveDispatchConfirmation(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                              action: DispatchConfirmAction
                                  .DISPATCH_CONFIRM_ACTION_RESEND,
                            ),
                        onConfirmDiscard: (item) => widget.scope.commands
                            .resolveDispatchConfirmation(
                              sessionId: widget.sessionId,
                              itemId: item.itemId,
                              action: DispatchConfirmAction
                                  .DISPATCH_CONFIRM_ACTION_DISCARD,
                            ),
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
                              maxLines: 6,
                              minLines: 1,
                              textInputAction: TextInputAction.newline,
                              style: const TextStyle(
                                fontSize: 14.5,
                                color: ConduitColors.textPrimary,
                                height: 1.4,
                              ),
                              decoration: InputDecoration(
                                hintText: isUnknown
                                    ? '桌面端未连接，消息将自动排队…'
                                    : '输入指令，或输入 / 查看命令...',
                                hintStyle: TextStyle(
                                  color: isUnknown
                                      ? ConduitColors.amber
                                          .withValues(alpha: 0.75)
                                      : ConduitColors.textMuted,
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
                                      icon: const Icon(
                                        Icons.add_circle_outline_rounded,
                                        size: 22,
                                        color: ConduitColors.textSecondary,
                                      ),
                                      onPressed: _showAttachPickerSheet,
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
                                              final messenger =
                                                  ScaffoldMessenger.of(context);
                                              final resp = await widget
                                                  .scope.commands
                                                  .setSessionConfig(
                                                sessionId: widget.sessionId,
                                                settings: [val],
                                                expectedConfigRev:
                                                    detail?.config.configRev,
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
                                    canSteer: canSteer,
                                    canInterrupt: canInterrupt,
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
    required bool canSteer,
    required bool canInterrupt,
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

    final enabled = !_submitting && hasContent;
    return SizedBox(
      width: 36,
      height: 36,
      child: Center(
        child: SizedBox(
          width: 34,
          height: 34,
          child: Material(
            color: enabled
                ? ConduitColors.accent
                : ConduitColors.border.withValues(alpha: 0.7),
            shape: const CircleBorder(),
            child: InkWell(
              key: const Key('prompt_send_button'),
              customBorder: const CircleBorder(),
              onTap: enabled
                  ? () => _submitWithMode(SubmitInputMode.SUBMIT_INPUT_MODE_AUTO)
                  : null,
              onLongPress: enabled
                  ? () => _showExplicitSubmitModeSheet(
                        canSteer: canSteer,
                        canInterrupt: canInterrupt,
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
                        Icons.arrow_upward_rounded,
                        size: 19,
                        color: enabled ? Colors.white : ConduitColors.textMuted,
                      ),
              ),
            ),
          ),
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

class _SlashCommandDropdown extends StatelessWidget {
  const _SlashCommandDropdown({
    required this.commands,
    required this.onSelect,
  });

  final List<SlashCommand> commands;
  final ValueChanged<SlashCommand> onSelect;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('slash_command_overlay'),
      constraints: const BoxConstraints(maxHeight: 200),
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: ListView.separated(
        shrinkWrap: true,
        padding: const EdgeInsets.symmetric(vertical: 4),
        itemCount: commands.length,
        separatorBuilder: (_, _) =>
            const Divider(height: 1, color: ConduitColors.border),
        itemBuilder: (_, idx) {
          final cmd = commands[idx];
          return ListTile(
            dense: true,
            title: Text(
              '/${cmd.name}',
              style: ConduitTheme.monoStyle.copyWith(
                fontSize: 13,
                fontWeight: FontWeight.w700,
                color: ConduitColors.cyan,
              ),
            ),
            subtitle: cmd.description.isNotEmpty
                ? Text(
                    cmd.description,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.textSecondary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  )
                : null,
            onTap: () => onSelect(cmd),
          );
        },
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
