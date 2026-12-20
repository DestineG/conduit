import 'widgets/input/pending_input_panel.dart';

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/conduit_scope.dart';
import '../../../core/intent/composer_local.dart';
import '../../../core/intent/intent_ledger.dart';
import '../../../core/mirror/session_mirror.dart';
import '../../../gen/proto/conduit/v3/approval.pb.dart';
import '../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import '../swarm/swarm_panel_page.dart';
import 'widgets/composer_panel.dart';
import 'widgets/file_preview_page.dart';
import 'widgets/live_activity_bar.dart';
import 'widgets/remote_image_gallery_page.dart';
import 'widgets/reverse_timeline_view.dart';

RouteSettings sessionRouteSettings(ConduitAppScope scope, String sessionId) =>
    RouteSettings(name: 'session/${scope.link.activeHost?.hostId}/$sessionId');

/// Thin Conduit v3 Session Detail page wiring [ReverseTimelineView] and
/// [SessionComposerPanel] to L2 [SessionMirror] and L3 [IntentLedger]/[ComposerLocal].
class SessionDetailPage extends StatefulWidget {
  const SessionDetailPage({
    super.key,
    required this.scope,
    required this.sessionId,
    this.forceReadOnly = false,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final bool forceReadOnly;

  @override
  State<SessionDetailPage> createState() => _SessionDetailPageState();
}

class _SessionDetailPageState extends State<SessionDetailPage> {
  final _slash = SlashOverlayController();
  final TextEditingController _promptController = TextEditingController();
  final FocusNode _promptFocusNode = FocusNode();
  late final SessionMirror _mirror;

  bool get _external =>
      _mirror.row?.sourceReadOnly == true ||
      widget.scope.directory.sessionById(widget.sessionId)?.sourceReadOnly ==
          true;
  bool get _readOnly =>
      _mirror.removed ||
      _external ||
      widget.forceReadOnly ||
      _mirror.row?.kind == SessionKind.SESSION_KIND_SUBAGENT ||
      widget.scope.directory.sessionById(widget.sessionId)?.kind ==
          SessionKind.SESSION_KIND_SUBAGENT;

  @override
  void initState() {
    super.initState();
    _mirror = widget.scope.sessions.mirrorFor(widget.sessionId);

    widget.scope.link.addListener(_onCatalogDepsChanged);
    widget.scope.controls.addListener(_onCatalogDepsChanged);
    widget.scope.directory.addListener(_onCatalogDepsChanged);
    _mirror.addListener(_onCatalogDepsChanged);
    unawaited(_attachAndLoadCatalog());
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final current = ModalRoute.isCurrentOf(context) ?? true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      final inbox = widget.scope.notifications;
      if (current) {
        inbox.setForegroundSessionId(widget.sessionId);
      } else {
        inbox.leaveSession(widget.sessionId);
      }
    });
  }

  bool _closing = false;
  void _onCatalogDepsChanged() {
    if (_mirror.removed && !_closing) {
      _closing = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        final route = ModalRoute.of(context);
        final messenger = ScaffoldMessenger.of(context);
        if (route != null && !route.isFirst) {
          Navigator.of(context).removeRoute(route);
        }
        showConduitSnackBar(messenger, '来源已停用或会话已移除');
      });
    }
    _ensureCatalogLoaded();
  }

  void _ensureCatalogLoaded({bool force = false}) {
    if (!mounted || _readOnly || !widget.scope.link.isConnected) return;
    final detail = _mirror.detail;
    final row = detail?.hasRow() == true
        ? detail!.row
        : widget.scope.directory.sessionById(widget.sessionId);
    if (row == null || row.agentId.isEmpty) return;
    if (!force &&
        widget.scope.controls.cachedCatalog(
              row.agentId,
              sessionId: widget.sessionId,
              workspaceId: row.workspaceId,
            ) !=
            null) {
      return;
    }
    unawaited(
      widget.scope.controls.getControlCatalog(
        row.agentId,
        sessionId: widget.sessionId,
        workspaceId: row.workspaceId,
        forceRefresh: force,
      ),
    );
  }

  Future<void> _attachAndLoadCatalog() async {
    await widget.scope.sessions.attachSession(widget.sessionId);
    if (!mounted) return;
    _ensureCatalogLoaded();
  }

  @override
  void dispose() {
    widget.scope.link.removeListener(_onCatalogDepsChanged);
    widget.scope.controls.removeListener(_onCatalogDepsChanged);
    widget.scope.directory.removeListener(_onCatalogDepsChanged);
    _mirror.removeListener(_onCatalogDepsChanged);
    widget.scope.notifications.leaveSession(widget.sessionId);
    unawaited(widget.scope.sessions.detachSession(widget.sessionId));
    _slash.dispose();
    _promptController.dispose();
    _promptFocusNode.dispose();
    super.dispose();
  }

  Future<void> _handleDecideApproval(
    Approval approval,
    ApprovalAction action,
  ) async {
    if (_readOnly) return;
    final messenger = ScaffoldMessenger.of(context);
    try {
      final resp = await widget.scope.sessions.decideApproval(
        approval: approval,
        action: action,
      );
      if (!mounted) return;
      if (resp.conflict) {
        showConduitSnackBar(messenger, '该审批已在其他设备处理');
      } else {
        showConduitSnackBar(messenger, '已提交审批决定');
      }
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '审批提交失败: $e');
    }
  }

  Future<void> _handleOpenFileLink(String rawHref) async {
    if (_external || _mirror.removed) return;
    final parsed = ParsedTimelineLink.parse(rawHref);
    if (parsed.isHttp) {
      await Clipboard.setData(ClipboardData(text: parsed.raw));
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '已复制链接地址');
      }
      return;
    }
    if (parsed.conversationId != null && parsed.conversationId!.isNotEmpty) {
      if (!mounted) return;
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          settings: sessionRouteSettings(widget.scope, parsed.conversationId!),
          builder: (_) => SessionDetailPage(
            scope: widget.scope,
            sessionId: parsed.conversationId!,
          ),
        ),
      );
      return;
    }
    if (!parsed.isFile || !mounted) return;
    await showFileActionBottomSheet(
      context: context,
      media: widget.scope.vfs,
      sessionId: widget.sessionId,
      link: parsed,
      onQuoteIntoComposer: _readOnly
          ? null
          : (quoted) {
              if (_readOnly || !mounted) return;
              final cur = _promptController.text;
              _promptController.text = cur.isEmpty ? quoted : '$cur $quoted';
              _promptFocusNode.requestFocus();
            },
    );
  }

  Future<void> _handleRetryIntent(PendingSubmitIntent intent) async {
    try {
      await widget.scope.commands.submitToSession(
        sessionId: intent.sessionId,
        text: intent.text,
        attachments: intent.attachments,
        localPreviewFiles: intent.localPreviewFiles,
        mode: intent.mode,
        baseDraftRev: intent.baseDraftRev,
        clearDraft: intent.clearDraft,
        cmdId: intent.cmdId,
      );
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '重试失败: $e');
      }
    }
  }

  void _appendToDraft(String text) {
    final cur = _promptController.text;
    if (text.trim().isEmpty || cur.trim() == text.trim()) return;
    final next = cur.isEmpty ? text : '$cur\n$text';
    _promptController.value = TextEditingValue(
      text: next,
      selection: TextSelection.collapsed(offset: next.length),
    );
  }

  void _restoreMessage(String text) {
    if (_readOnly) return;
    _appendToDraft(text);
    _promptFocusNode.requestFocus();
    showConduitSnackBar(ScaffoldMessenger.of(context), '已恢复到输入框');
  }

  void _handleRestoreIntentToDraft(PendingSubmitIntent intent) {
    widget.scope.intents.dismiss(intent.cmdId);
    _appendToDraft(intent.text);
    if (intent.attachments.isNotEmpty) {
      widget.scope.composer.addAttachments(
        widget.sessionId,
        intent.attachments
            .map(
              (ref) => LocalPendingAttachment(
                id: 'restored_${ref.blobId}_${ref.filename}',
                filename: ref.filename.isNotEmpty ? ref.filename : '附件',
                mimeType: ref.mimeType.isNotEmpty
                    ? ref.mimeType
                    : 'application/octet-stream',
                sizeBytes: ref.sizeBytes.toInt(),
                isImage: ref.isImage,
                uploadedBlobId: ref.blobId,
                remoteFilePath: ref.filePath.isNotEmpty ? ref.filePath : null,
                sha256Hex: ref.sha256Hex.isNotEmpty ? ref.sha256Hex : null,
              ),
            )
            .toList(),
      );
    }
    _promptFocusNode.requestFocus();
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        _mirror,
        widget.scope.expandInputs,
        widget.scope.directory,
        widget.scope.controls,
        widget.scope.intents,
      ]),
      builder: (context, _) {
        if (_mirror.removed) {
          return const Scaffold(body: Center(child: Text('来源已停用或会话已移除')));
        }
        final detail = _mirror.detail;
        final row = detail?.hasRow() == true
            ? detail!.row
            : widget.scope.directory.sessionById(widget.sessionId);
        final title = (row?.title.isNotEmpty == true) ? row!.title : '会话详情';
        final phaseMeta = sessionPhaseIconMeta(
          row?.phase ?? SessionPhase.SESSION_PHASE_IDLE,
          context.palette,
        );
        final agentId = row?.agentId ?? '';
        final catalog = !_readOnly && agentId.isNotEmpty
            ? widget.scope.controls.cachedCatalogWithFallback(
                agentId,
                sessionId: widget.sessionId,
                workspaceId: row?.workspaceId ?? '',
              )
            : null;
        final validSlashes = !_readOnly && agentId.isNotEmpty
            ? widget.scope.controls.validSlashCommandsFor(
                agentId,
                sessionId: widget.sessionId,
                workspaceId: row?.workspaceId ?? '',
              )
            : const <String>{};
        final hasSwarm =
            detail?.collaboration.hasSubagentGraph == true ||
            (row?.activeChildren ?? 0) > 0;
        final isActiveElapsed =
            row != null && row.phaseSinceMs > 0 && row.phase.showElapsed;
        final phaseLabelText = row?.phaseLabel.isNotEmpty == true
            ? row!.phaseLabel
            : phaseMeta.label;
        final secondaryText = row?.phaseReason.isNotEmpty == true
            ? row!.phaseReason
            : (row?.workspaceName ?? '');

        return Scaffold(
          appBar: AppBar(
            titleSpacing: 0,
            title: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: const TextStyle(
                    fontSize: 15.5,
                    fontWeight: FontWeight.w700,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                Row(
                  children: [
                    SessionPhaseDot(
                      phase: row?.phase ?? SessionPhase.SESSION_PHASE_IDLE,
                      color: phaseMeta.color,
                      size: 7,
                    ),
                    const SizedBox(width: 5),
                    Text(
                      phaseLabelText,
                      style: TextStyle(
                        fontSize: 11,
                        fontWeight: FontWeight.w600,
                        color: phaseMeta.color,
                      ),
                    ),
                    if (isActiveElapsed) ...[
                      const SizedBox(width: 4),
                      _LiveElapsedLabel(
                        startedAtMs: row.phaseSinceMs.toInt(),
                        nowMsProvider: widget.scope.link.serverNowMs,
                        color: phaseMeta.color,
                      ),
                    ],
                    if (secondaryText.isNotEmpty) ...[
                      Text(
                        ' · ',
                        style: TextStyle(
                          fontSize: 11,
                          color: context.palette.textMuted,
                        ),
                      ),
                      Flexible(
                        child: Text(
                          secondaryText,
                          style: TextStyle(
                            fontSize: 11,
                            color: context.palette.textMuted,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ],
                ),
              ],
            ),
            actions: [
              if (!_external && hasSwarm)
                IconButton(
                  tooltip: '多代理协作面板',
                  icon: const Icon(Icons.hub_outlined, size: 20),
                  onPressed: () => Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => SwarmPanelPage(
                        scope: widget.scope,
                        parentSessionId: widget.sessionId,
                      ),
                    ),
                  ),
                ),
            ],
          ),
          body: LayoutBuilder(
            builder: (context, bounds) => Column(
              children: [
                if (_mirror.attachError case final message?)
                  MaterialBanner(
                    content: Text(
                      '会话未同步：$message',
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    actions: [
                      TextButton(
                        onPressed: _attachAndLoadCatalog,
                        child: const Text('重试'),
                      ),
                    ],
                  ),
                Expanded(
                  child: LayoutBuilder(
                    builder: (context, area) => Stack(
                      fit: StackFit.expand,
                      children: [
                        ReverseTimelineView(
                          mirror: _mirror,
                          detail: detail,
                          readOnly: _readOnly,
                          external: _external,
                          pendingIntents: _readOnly
                              ? const []
                              : widget.scope.intents.pendingForSession(
                                  widget.sessionId,
                                ),
                          validSlashCommands: validSlashes,
                          isSubmittingApproval:
                              widget.scope.sessions.isSubmittingApproval,
                          onDecideApproval: _handleDecideApproval,
                          onOpenSubagent: (childId) =>
                              Navigator.of(context).push(
                                MaterialPageRoute<void>(
                                  settings: sessionRouteSettings(
                                    widget.scope,
                                    childId,
                                  ),
                                  builder: (_) => SessionDetailPage(
                                    scope: widget.scope,
                                    sessionId: childId,
                                    forceReadOnly: true,
                                  ),
                                ),
                              ),
                          onFetchBlob: (blobId) => widget.scope.vfs
                              .fetchBlobText(widget.sessionId, blobId),
                          onOpenFileLink: _handleOpenFileLink,
                          onPreviewImagePath: (path) =>
                              Navigator.of(context).push(
                                MaterialPageRoute<void>(
                                  builder: (_) => RemoteImageGalleryPage(
                                    media: widget.scope.vfs,
                                    sessionId: widget.sessionId,
                                    images: [
                                      GalleryImageItem(
                                        filename: ParsedTimelineLink.parse(path)
                                            .displayName,
                                        filePath: path,
                                      ),
                                    ],
                                  ),
                                ),
                              ),
                          onPreviewImageGallery: (images, initialIndex) =>
                              Navigator.of(context).push(
                                MaterialPageRoute<void>(
                                  builder: (_) => RemoteImageGalleryPage(
                                    media: widget.scope.vfs,
                                    sessionId: widget.sessionId,
                                    images: images
                                        .map(GalleryImageItem.fromAttachmentRef)
                                        .toList(),
                                    initialIndex: initialIndex,
                                  ),
                                ),
                              ),
                          onFetchThumbnail: (path) => widget.scope.vfs
                              .getImageThumbnail(widget.sessionId, path),
                          onFetchOlderHistory: () => widget.scope.sessions
                              .fetchOlderHistory(widget.sessionId),
                          onRestoreDraft: _readOnly ? null : _restoreMessage,
                          onRetryIntent: _handleRetryIntent,
                          onRestoreIntentToDraft: _handleRestoreIntentToDraft,
                          nowMsProvider: widget.scope.link.serverNowMs,
                          onOpenSwarm: _external
                              ? null
                              : () => Navigator.of(context).push(
                                  MaterialPageRoute<void>(
                                    builder: (_) => SwarmPanelPage(
                                      scope: widget.scope,
                                      parentSessionId: widget.sessionId,
                                    ),
                                  ),
                                ),
                        ),
                        if (!_readOnly)
                          Positioned(
                            left: 0,
                            right: 0,
                            bottom: 0,
                            child: SlashOverlay(
                              controller: _slash,
                              catalog: catalog,
                              loading: widget.scope.controls.isCatalogInFlight(
                                agentId,
                                sessionId: widget.sessionId,
                                workspaceId: row?.workspaceId ?? '',
                              ),
                              retry: () => _ensureCatalogLoaded(force: true),
                              height: (area.maxHeight - 8).clamp(0.0, 230.0),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
                if (!_external && row != null)
                  ConstrainedBox(
                    constraints: BoxConstraints(
                      maxHeight: bounds.maxHeight * .45,
                    ),
                    child: PendingInputPanel(
                      readOnly: _readOnly,
                      inputs: detail?.pendingInputs ?? const [],
                      pendingCount: row.pendingInputCount,
                      expandSignal: widget.scope.expandInputs.value,
                      onReply: (id, text) async {
                        if (_readOnly) return;
                        if (_mirror.isReplaying) {
                          throw StateError("正在同步，请稍后重试");
                        }
                        await widget.scope.commands.respondInput(
                          sessionId: widget.sessionId,
                          requestId: id,
                          text: text,
                        );
                      },
                    ),
                  ),
                if (_external)
                  SafeArea(
                    top: false,
                    child: Padding(
                      padding: const EdgeInsets.all(8),
                      child: Text(
                        [
                          '外部只读',
                          if (row?.sourceLabel.isNotEmpty == true)
                            row!.sourceLabel,
                        ].join(' · '),
                        key: const Key('source_read_only'),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  )
                else if (_readOnly)
                  const ReadOnlySubagentBar()
                else if (row != null)
                  ConstrainedBox(
                    constraints: BoxConstraints(
                      maxHeight: bounds.maxHeight * .4,
                    ),
                    child: SingleChildScrollView(
                      child: SessionComposerPanel(
                        slashOverlay: _slash,
                        scope: widget.scope,
                        sessionId: widget.sessionId,
                        mirror: _mirror,
                        catalog: catalog,
                        promptController: _promptController,
                        promptFocusNode: _promptFocusNode,
                        onEnsureCatalog: _ensureCatalogLoaded,
                      ),
                    ),
                  ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _LiveElapsedLabel extends StatefulWidget {
  const _LiveElapsedLabel({
    required this.startedAtMs,
    required this.nowMsProvider,
    required this.color,
  });

  final int startedAtMs;
  final int Function() nowMsProvider;
  final Color color;

  @override
  State<_LiveElapsedLabel> createState() => _LiveElapsedLabelState();
}

class _LiveElapsedLabelState extends State<_LiveElapsedLabel> {
  Timer? _timer;
  int _secs = 0;

  int _compute() {
    final d = (widget.nowMsProvider() - widget.startedAtMs) ~/ 1000;
    return d > 0 ? d : 0;
  }

  @override
  void initState() {
    super.initState();
    _secs = _compute();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      final next = _compute();
      if (next != _secs) setState(() => _secs = next);
    });
  }

  @override
  void didUpdateWidget(covariant _LiveElapsedLabel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.startedAtMs != oldWidget.startedAtMs) {
      _secs = _compute();
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Text(
      LiveActivityBar.formatElapsed(_secs),
      style: ConduitTheme.tabularMonoStyle.copyWith(
        fontSize: 10.5,
        color: widget.color.withValues(alpha: 0.9),
      ),
    );
  }
}
