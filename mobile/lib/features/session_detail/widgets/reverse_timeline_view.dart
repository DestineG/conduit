import 'package:material_ui/material_ui.dart';

import '../../../core/intent/intent_ledger.dart';
import '../../../core/mirror/session_mirror.dart';
import '../../../gen/proto/conduit/v3/approval.pb.dart';
import '../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_scrollbar.dart';
import 'approval_card.dart';
import 'live_activity_bar.dart';
import 'timeline_widgets.dart';

/// Natural bottom-anchored chat viewport (`CustomScrollView(reverse: true)`).
/// `offset == 0.0` is always the exact bottom: zero auto-scroll jank, zero
/// false "回到底部" pill when anchored at bottom. Renders L3 [pendingIntents]
/// ghost bubbles right above the live activity bar without mutating L2 mirrors.
class ReverseTimelineView extends StatefulWidget {
  const ReverseTimelineView({
    super.key,
    required this.mirror,
    required this.detail,
    required this.pendingIntents,
    required this.validSlashCommands,
    required this.isSubmittingApproval,
    required this.onDecideApproval,
    required this.onOpenSubagent,
    required this.onFetchBlob,
    this.onRestoreDraft,
    required this.onOpenFileLink,
    required this.onPreviewImagePath,
    this.onPreviewImageGallery,
    required this.onFetchThumbnail,
    required this.onFetchOlderHistory,
    required this.onRetryIntent,
    required this.onRestoreIntentToDraft,
    required this.nowMsProvider,
    this.onOpenSwarm,
    this.readOnly = false,
    this.external = false,
  });

  final bool readOnly, external;
  final SessionMirror mirror;
  final SessionDetail? detail;
  final List<PendingSubmitIntent> pendingIntents;
  final Set<String> validSlashCommands;
  final bool Function(String approvalId) isSubmittingApproval;
  final Future<void> Function(Approval approval, ApprovalAction action)
  onDecideApproval;
  final SubagentTapCallback onOpenSubagent;
  final FetchBlobCallback onFetchBlob;
  final ValueChanged<String>? onRestoreDraft;
  final FileLinkTapCallback onOpenFileLink;
  final ImagePreviewCallback onPreviewImagePath;
  final ImageGalleryCallback? onPreviewImageGallery;
  final ThumbnailFetchCallback onFetchThumbnail;
  final VoidCallback onFetchOlderHistory;
  final ValueChanged<PendingSubmitIntent> onRetryIntent;
  final ValueChanged<PendingSubmitIntent> onRestoreIntentToDraft;
  final int Function() nowMsProvider;
  final VoidCallback? onOpenSwarm;

  @override
  State<ReverseTimelineView> createState() => _ReverseTimelineViewState();
}

class _ReverseTimelineViewState extends State<ReverseTimelineView> {
  final ScrollController _scrollController = ScrollController();
  bool _showBackToBottom = false;

  @override
  void initState() {
    super.initState();
    _scrollController.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollController.removeListener(_onScroll);
    _scrollController.dispose();
    super.dispose();
  }

  void _onScroll() {
    if (!_scrollController.hasClients) return;
    final pos = _scrollController.position;
    final shouldShow = pos.pixels > 72.0;
    if (shouldShow != _showBackToBottom) {
      setState(() => _showBackToBottom = shouldShow);
    }
    if (pos.maxScrollExtent > 0 && pos.pixels >= pos.maxScrollExtent - 240.0) {
      final m = widget.mirror;
      if (m.supportsHistoryPagination &&
          m.hasOlderHistory &&
          !m.isLoadingOlder &&
          m.olderLoadError == null) {
        widget.onFetchOlderHistory();
      }
    }
  }

  void _scrollToBottom() {
    if (!_scrollController.hasClients) return;
    _scrollController.animateTo(
      0.0,
      duration: const Duration(milliseconds: 220),
      curve: Curves.easeOutCubic,
    );
  }

  @override
  Widget build(BuildContext context) {
    final m = widget.mirror;
    final detail = widget.detail;
    final row = detail?.hasRow() == true ? detail!.row : null;
    final caps = detail?.hasCapabilities() == true
        ? detail!.capabilities
        : null;

    final showActivityBar = row != null && row.phase.showElapsed;
    final hasSwarmEntry =
        detail != null &&
        (detail.collaboration.hasSubagentGraph ||
            (row?.activeChildren ?? 0) > 0 ||
            (row?.activeRuns ?? 0) > 1 ||
            (row?.phase.showCollaboration ?? false));

    final groupedLive = groupTimelineItems(m.liveItems);
    final groupedOlder = groupTimelineItems(m.olderItems);
    final approvals = widget.external ? const <Approval>[] : m.pendingApprovals;
    final ghosts = widget.pendingIntents;

    final isEmpty =
        groupedLive.isEmpty &&
        groupedOlder.isEmpty &&
        approvals.isEmpty &&
        ghosts.isEmpty &&
        !showActivityBar;

    if (isEmpty) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.terminal_rounded,
              size: 36,
              color: context.palette.textMuted,
            ),
            SizedBox(height: 10),
            Text(
              '等待会话事件流...',
              style: TextStyle(
                color: context.palette.textSecondary,
                fontSize: 14,
              ),
            ),
          ],
        ),
      );
    }

    final totalVisualItems =
        groupedLive.length +
        groupedOlder.length +
        approvals.length +
        ghosts.length;
    final useTopAlignedShortLayout =
        totalVisualItems <= 12 && !m.hasOlderHistory && m.olderItems.isEmpty;

    final scrollView = CustomScrollView(
      key: const Key('session_timeline_list'),
      controller: _scrollController,
      reverse: true,
      shrinkWrap: useTopAlignedShortLayout,
      slivers: [
        // Visual bottom (offset 0.0): slim 24dp borderless live activity strip
        if (showActivityBar)
          SliverPadding(
            padding: const EdgeInsets.fromLTRB(16, 2, 16, 6),
            sliver: SliverToBoxAdapter(
              child: LiveActivityBar(
                key: const Key('live_activity_bar'),
                activityLabel: row.phaseLabel,
                phaseReason: row.phaseReason,
                startedAtMs: row.phaseSinceMs.toInt(),
                nowMsProvider: widget.nowMsProvider,
                onTap: hasSwarmEntry ? widget.onOpenSwarm : null,
                actionHint: hasSwarmEntry ? '查看协作 ›' : null,
                accentColor: row.phase.showStopping
                    ? context.palette.amber
                    : (row.activeChildren > 0
                          ? context.palette.cyan
                          : context.palette.emerald),
                isSubagentOnly:
                    row.activeChildren > 0 && row.phaseLabel.contains('子代理'),
              ),
            ),
          ),

        // L3 ghost bubbles for in-flight/failed submissions
        if (ghosts.isNotEmpty)
          SliverPadding(
            padding: EdgeInsets.fromLTRB(14, 0, 14, showActivityBar ? 10 : 18),
            sliver: SliverList(
              delegate: SliverChildBuilderDelegate((_, revIdx) {
                final g = ghosts[ghosts.length - 1 - revIdx];
                return Padding(
                  padding: EdgeInsets.only(bottom: revIdx == 0 ? 0 : 8),
                  child: GhostSubmitBubble(
                    intent: g,
                    validSlashCommands: widget.validSlashCommands,
                    onRetry: () => widget.onRetryIntent(g),
                    onRestoreToDraft: () => widget.onRestoreIntentToDraft(g),
                    onPreviewImageGallery: widget.external
                        ? null
                        : widget.onPreviewImageGallery,
                    onOpenFileLink: widget.external
                        ? null
                        : widget.onOpenFileLink,
                    onFetchThumbnail: widget.external
                        ? null
                        : widget.onFetchThumbnail,
                  ),
                );
              }, childCount: ghosts.length),
            ),
          ),

        // Pending approvals right above activity bar / ghosts
        if (approvals.isNotEmpty)
          SliverPadding(
            padding: EdgeInsets.fromLTRB(
              14,
              0,
              14,
              (showActivityBar || ghosts.isNotEmpty) ? 10 : 18,
            ),
            sliver: SliverList(
              delegate: SliverChildBuilderDelegate((_, revIdx) {
                final approval = approvals[approvals.length - 1 - revIdx];
                return Padding(
                  padding: EdgeInsets.only(bottom: revIdx == 0 ? 0 : 10),
                  child: ApprovalCard(
                    approval: approval,
                    capabilities: widget.readOnly
                        ? Capabilities(
                            interactiveApproval:
                                ApprovalCapability.APPROVAL_CAPABILITY_NONE,
                          )
                        : caps,
                    isSubmitting: widget.isSubmittingApproval(
                      approval.approvalId,
                    ),
                    onDecide: widget.onDecideApproval,
                  ),
                );
              }, childCount: approvals.length),
            ),
          ),

        // Hot-zone live items (reversed: index 0 == newest item at bottom!)
        if (groupedLive.isNotEmpty)
          SliverPadding(
            padding: EdgeInsets.fromLTRB(
              14,
              10,
              14,
              (approvals.isEmpty && !showActivityBar && ghosts.isEmpty)
                  ? 18
                  : 10,
            ),
            sliver: SliverList(
              delegate: SliverChildBuilderDelegate((_, revIdx) {
                final entry = groupedLive[groupedLive.length - 1 - revIdx];
                return Padding(
                  padding: EdgeInsets.only(bottom: revIdx == 0 ? 0 : 10),
                  child: _buildEntry(entry, 'live'),
                );
              }, childCount: groupedLive.length),
            ),
          ),

        // Cold older history items
        if (groupedOlder.isNotEmpty)
          SliverPadding(
            padding: const EdgeInsets.fromLTRB(14, 10, 14, 0),
            sliver: SliverList(
              delegate: SliverChildBuilderDelegate((_, revIdx) {
                final entry = groupedOlder[groupedOlder.length - 1 - revIdx];
                return Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: _buildEntry(entry, 'older'),
                );
              }, childCount: groupedOlder.length),
            ),
          ),

        // Visual top: cold history pagination header (only when needed)
        SliverToBoxAdapter(child: _buildHistoryHeader(m)),
      ],
    );

    return Stack(
      children: [
        ConduitScrollbar(
          controller: _scrollController,
          child: useTopAlignedShortLayout
              ? Align(alignment: Alignment.topCenter, child: scrollView)
              : scrollView,
        ),
        if (_showBackToBottom)
          Positioned(
            right: 16,
            bottom: 14,
            child: FilledButton.icon(
              key: const Key('scroll_to_bottom_button'),
              onPressed: _scrollToBottom,
              icon: const Icon(Icons.arrow_downward_rounded, size: 16),
              label: const Text('回到底部', style: TextStyle(fontSize: 12.5)),
              style: FilledButton.styleFrom(
                backgroundColor: context.palette.surfaceElevated,
                foregroundColor: context.palette.cyan,
                side: BorderSide(
                  color: context.palette.cyan.withValues(alpha: 0.6),
                ),
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 8,
                ),
              ),
            ),
          ),
      ],
    );
  }

  Widget _buildEntry(TimelineDisplayEntry entry, String zone) {
    if (entry.isGroup) {
      return StepGroupBlock(
        key: ValueKey('${zone}_${entry.stableKey}'),
        items: entry.groupItems!,
        onFetchBlob: widget.external ? null : widget.onFetchBlob,
      );
    }
    final item = entry.item!;
    if (zone == 'live') {
      return LiveTimelineItemView(
        key: ValueKey('live_${item.itemId}'),
        itemListenable: widget.mirror.notifierForItem(item),
        onRestoreDraft: widget.onRestoreDraft,
        onOpenSubagent: widget.external ? null : widget.onOpenSubagent,
        onFetchBlob: widget.external ? null : widget.onFetchBlob,
        onOpenFileLink: widget.external ? null : widget.onOpenFileLink,
        onPreviewImagePath: widget.external ? null : widget.onPreviewImagePath,
        onPreviewImageGallery: widget.external
            ? null
            : widget.onPreviewImageGallery,
        onFetchThumbnail: widget.external ? null : widget.onFetchThumbnail,
        validSlashCommands: widget.validSlashCommands,
      );
    }
    return TimelineItemView(
      key: ValueKey('older_${item.itemId}'),
      item: item,
      onRestoreDraft: widget.onRestoreDraft,
      onOpenSubagent: widget.external ? null : widget.onOpenSubagent,
      onFetchBlob: widget.external ? null : widget.onFetchBlob,
      onOpenFileLink: widget.external ? null : widget.onOpenFileLink,
      onPreviewImagePath: widget.external ? null : widget.onPreviewImagePath,
      onPreviewImageGallery: widget.external
          ? null
          : widget.onPreviewImageGallery,
      onFetchThumbnail: widget.external ? null : widget.onFetchThumbnail,
      validSlashCommands: widget.validSlashCommands,
    );
  }

  Widget _buildHistoryHeader(SessionMirror m) {
    if (!m.supportsHistoryPagination) return const SizedBox(height: 8);
    if (m.isLoadingOlder) {
      return Padding(
        padding: EdgeInsets.symmetric(vertical: 14),
        child: Center(
          child: SizedBox(
            width: 18,
            height: 18,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: context.palette.cyan,
            ),
          ),
        ),
      );
    }
    if (m.olderLoadError != null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Center(
          child: TextButton.icon(
            onPressed: widget.onFetchOlderHistory,
            icon: const Icon(Icons.refresh_rounded, size: 15),
            label: Text(
              '加载失败，点击重试 (${m.olderLoadError})',
              style: const TextStyle(fontSize: 12),
            ),
          ),
        ),
      );
    }
    if (m.hasOlderHistory) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Center(
          child: TextButton(
            onPressed: widget.onFetchOlderHistory,
            child: Text(
              '向上滚动或点击加载更早历史',
              style: TextStyle(fontSize: 12, color: context.palette.textMuted),
            ),
          ),
        ),
      );
    }
    if (m.olderItems.isNotEmpty) {
      return Padding(
        padding: EdgeInsets.symmetric(vertical: 12),
        child: Center(
          child: Text(
            '已到达会话起点',
            style: TextStyle(fontSize: 11.5, color: context.palette.textMuted),
          ),
        ),
      );
    }
    return const SizedBox(height: 8);
  }
}
