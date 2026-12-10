import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_scope.dart';
import '../../core/state/session_list_store.dart';
import '../../core/state/session_timeline_store.dart';
import '../../gen/proto/conduit/v2/approval.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import '../swarm/swarm_panel_page.dart';
import 'widgets/composer_panel.dart';
import 'widgets/file_preview_page.dart';
import 'widgets/reverse_timeline_view.dart';

/// Clean, thin Session Detail coordinator (~290 lines) subscribing ONLY to its
/// own `SessionTimelineStore` + `ControlStore` + `SessionListStore` (no global
/// god-controller rebuilds!).
class SessionDetailPage extends StatefulWidget {
  const SessionDetailPage({
    super.key,
    required this.scope,
    required this.sessionId,
  });

  final ConduitAppScope scope;
  final String sessionId;

  @override
  State<SessionDetailPage> createState() => _SessionDetailPageState();
}

class _SessionDetailPageState extends State<SessionDetailPage> {
  final TextEditingController _promptController = TextEditingController();
  late final SessionTimelineStore _timeline;

  @override
  void initState() {
    super.initState();
    _timeline = widget.scope.timelines.timelineFor(widget.sessionId);
    widget.scope.sessions.setForegroundSessionId(widget.sessionId);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      unawaited(widget.scope.timelines.attachSession(widget.sessionId));
      unawaited(widget.scope.queues.listQueuedTurns(widget.sessionId));
      _fetchCatalogIfReady();
    });
  }

  @override
  void dispose() {
    if (widget.scope.sessions.foregroundSessionId == widget.sessionId) {
      widget.scope.sessions.setForegroundSessionId(null);
    }
    unawaited(widget.scope.timelines.detachSession(widget.sessionId));
    _promptController.dispose();
    super.dispose();
  }

  void _fetchCatalogIfReady() {
    final s =
        _timeline.session ?? widget.scope.sessions.sessionById(widget.sessionId);
    if (s == null || s.agentId.isEmpty) return;
    unawaited(
      widget.scope.controls.getControlCatalog(
        s.agentId,
        sessionId: s.sessionId,
        workspaceRoot: s.project.workspaceRoot,
      ),
    );
  }

  Future<String> _fetchBlobText(String blobId) async {
    final bytes = await widget.scope.media.fetchBlob(widget.sessionId, blobId);
    return utf8.decode(bytes, allowMalformed: true);
  }

  Future<Uint8List?> _fetchThumbnail(String path) =>
      widget.scope.media.fetchImageThumbnail(widget.sessionId, path);

  void _openSession(String targetId) {
    if (targetId.isEmpty || targetId == widget.sessionId) return;
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: targetId,
        ),
      ),
    );
  }

  void _openSwarmPanel() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SwarmPanelPage(
          scope: widget.scope,
          parentSessionId: widget.sessionId,
        ),
      ),
    );
  }

  void _handleOpenFileLink(String rawHref) {
    FocusManager.instance.primaryFocus?.unfocus();
    final link = ParsedTimelineLink.parse(rawHref);
    if (link.conversationId != null && link.conversationId!.isNotEmpty) {
      _openSession(link.conversationId!);
      return;
    }
    if (link.isHttp) {
      Clipboard.setData(ClipboardData(text: link.raw));
      showConduitSnackBar(ScaffoldMessenger.of(context), '已复制网页链接');
      return;
    }
    if (!link.isFile) return;
    unawaited(
      showFileActionBottomSheet(
        context: context,
        media: widget.scope.media,
        sessionId: widget.sessionId,
        link: link,
        onQuoteIntoComposer: _insertQuotedPath,
      ),
    );
  }

  void _handlePreviewSentImage(String filePath) {
    FocusManager.instance.primaryFocus?.unfocus();
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => FilePreviewPage(
          media: widget.scope.media,
          sessionId: widget.sessionId,
          filePath: filePath,
        ),
      ),
    );
  }

  void _insertQuotedPath(String quoted) {
    final existing = _promptController.text;
    final rawOffset = _promptController.selection.baseOffset;
    final pos = rawOffset >= 0 && rawOffset <= existing.length
        ? rawOffset
        : existing.length;
    final next = '${existing.substring(0, pos)}$quoted${existing.substring(pos)}';
    _promptController.value = TextEditingValue(
      text: next,
      selection: TextSelection.collapsed(offset: pos + quoted.length),
    );
  }

  Future<void> _decideApproval(Approval approval, ApprovalAction action) async {
    final messenger = ScaffoldMessenger.of(context);
    final outcome = await widget.scope.timelines.decideApproval(
      approval: approval,
      action: action,
    );
    if (!mounted) return;
    showConduitSnackBar(messenger, outcome.message);
  }

  void _openBranchesSheet(List<Session> branches) {
    FocusManager.instance.primaryFocus?.unfocus();
    showModalBottomSheet<void>(
      context: context,
      builder: (ctx) => SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text(
                '会话分支',
                style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 10),
              for (final b in branches)
                ListTile(
                  key: Key('branch_item_${b.sessionId}'),
                  dense: true,
                  leading: Icon(
                    Icons.call_split_rounded,
                    size: 18,
                    color: sessionStatusMeta(b.activity.status).color,
                  ),
                  title: Text(
                    b.title.isNotEmpty ? b.title : b.sessionId,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  trailing: Text(
                    sessionStatusMeta(b.activity.status).label,
                    style: TextStyle(
                      fontSize: 11.5,
                      color: sessionStatusMeta(b.activity.status).color,
                    ),
                  ),
                  onTap: () {
                    Navigator.of(ctx).pop();
                    _openSession(b.sessionId);
                  },
                ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        _timeline,
        widget.scope.controls,
        widget.scope.sessions,
      ]),
      builder: (context, _) {
        final session = _timeline.session ??
            widget.scope.sessions.sessionById(widget.sessionId);
        final statusMeta = sessionStatusMeta(
          session?.activity.status ?? SessionStatus.SESSION_STATUS_IDLE,
        );
        final caps =
            session?.hasCapabilities() == true ? session!.capabilities : null;
        final canSendMessage = caps == null || caps.sendMessage;
        final hasSwarmEntry = session != null &&
            (session.collaboration.hasSubagentGraph ||
                session.activity.activeSubagents > 0);
        final branches = widget.scope.sessions.branchesFor(widget.sessionId);
        final hasActiveBranch =
            branches.any(SessionListStore.isUrgentOrRunning);
        final parentOrigin = session?.kind == SessionKind.SESSION_KIND_BRANCH
            ? (session!.collaboration.parentTitle.isNotEmpty
                ? session.collaboration.parentTitle
                : (widget.scope.sessions
                        .sessionById(session.collaboration.parentSessionId)
                        ?.title ??
                    ''))
            : '';

        final catalog = session != null && session.agentId.isNotEmpty
            ? widget.scope.controls.cachedControlCatalog(
                session.agentId,
                sessionId: session.sessionId,
                workspaceRoot: session.project.workspaceRoot,
              )
            : null;
        final validSlash = session != null && session.agentId.isNotEmpty
            ? widget.scope.controls.validSlashCommandsFor(
                session.agentId,
                sessionId: session.sessionId,
                workspaceRoot: session.project.workspaceRoot,
              )
            : const <String>{};

        return Scaffold(
          appBar: AppBar(
            titleSpacing: 4,
            title: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  session?.title.isNotEmpty == true
                      ? session!.title
                      : widget.sessionId,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(fontSize: 15.5),
                ),
                const SizedBox(height: 2),
                Row(
                  children: [
                    Container(
                      width: 7,
                      height: 7,
                      decoration: BoxDecoration(
                        color: statusMeta.color,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 5),
                    Text(
                      statusMeta.label,
                      style: TextStyle(
                        fontSize: 11.5,
                        color: statusMeta.color,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (parentOrigin.isNotEmpty) ...[
                      const SizedBox(width: 8),
                      Flexible(
                        child: Text(
                          '↳ $parentOrigin',
                          style: const TextStyle(
                            fontSize: 11,
                            color: ConduitColors.violet,
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ] else if (session?.agentId.isNotEmpty == true) ...[
                      const SizedBox(width: 8),
                      Flexible(
                        child: Text(
                          session!.agentId,
                          style: const TextStyle(
                            fontSize: 11,
                            color: ConduitColors.textMuted,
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
              if (branches.isNotEmpty)
                IconButton(
                  key: const Key('session_branches_button'),
                  tooltip: '分支会话 (${branches.length})',
                  onPressed: () => _openBranchesSheet(branches),
                  icon: Badge(
                    isLabelVisible: hasActiveBranch,
                    smallSize: 7,
                    backgroundColor: ConduitColors.cyan,
                    child: const Icon(Icons.call_split_rounded, size: 20),
                  ),
                ),
              if (hasSwarmEntry)
                IconButton(
                  key: const Key('open_swarm_panel_button'),
                  tooltip: '多代理协作面板',
                  onPressed: _openSwarmPanel,
                  icon: const Icon(Icons.hub_outlined, size: 20),
                ),
            ],
          ),
          body: Column(
            children: [
              if (_timeline.isReplaying)
                const LinearProgressIndicator(
                  minHeight: 2,
                  color: ConduitColors.cyan,
                  backgroundColor: ConduitColors.surface,
                ),
              Expanded(
                child: ReverseTimelineView(
                  timeline: _timeline,
                  session: session,
                  validSlashCommands: validSlash,
                  isSubmittingApproval:
                      widget.scope.timelines.isSubmittingApproval,
                  onDecideApproval: _decideApproval,
                  onOpenSubagent: _openSession,
                  onFetchBlob: _fetchBlobText,
                  onOpenFileLink: _handleOpenFileLink,
                  onPreviewImagePath: _handlePreviewSentImage,
                  onFetchThumbnail: _fetchThumbnail,
                  onFetchOlderHistory: () => unawaited(
                    widget.scope.timelines.fetchHistoryPage(widget.sessionId),
                  ),
                  nowMsProvider: widget.scope.connection.nowServerMs,
                  onOpenSwarm: hasSwarmEntry ? _openSwarmPanel : null,
                ),
              ),
              if (canSendMessage)
                ComposerPanel(
                  scope: widget.scope,
                  sessionId: widget.sessionId,
                  session: session,
                  catalog: catalog,
                  promptController: _promptController,
                  onFetchThumbnail: _fetchThumbnail,
                  onOpenCreatedSession: _openSession,
                )
              else
                SafeArea(
                  top: false,
                  child: Container(
                    key: const Key('readonly_session_banner'),
                    width: double.infinity,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 14,
                      vertical: 11,
                    ),
                    decoration: const BoxDecoration(
                      color: ConduitColors.surface,
                      border: Border(
                        top: BorderSide(color: ConduitColors.border),
                      ),
                    ),
                    child: Row(
                      children: [
                        Icon(
                          Icons.visibility_outlined,
                          size: 16,
                          color: ConduitColors.amber.withValues(alpha: 0.9),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            session?.readonlyHint.isNotEmpty == true
                                ? session!.readonlyHint
                                : '当前会话为只读观察模式，请在电脑端操作。',
                            style: const TextStyle(
                              fontSize: 12,
                              color: ConduitColors.textSecondary,
                              height: 1.35,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}
