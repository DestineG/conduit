import 'package:material_ui/material_ui.dart';

import '../../../core/state/session_timeline_store.dart';
import '../../../gen/proto/conduit/v2/approval.pb.dart';
import '../../../gen/proto/conduit/v2/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_scrollbar.dart';
import 'approval_card.dart';
import 'live_activity_bar.dart';
import 'timeline_widgets.dart';

/// Natural bottom-anchored chat viewport (`CustomScrollView(reverse: true)`).
/// `offset == 0.0` is always the exact bottom: zero `Opacity(0)`, zero 350ms
/// timer, zero 8-frame `jumpTo` loop. Scrolling upward near `maxScrollExtent`
/// transparently loads cold history pages via `FetchHistoryPage`.
class ReverseTimelineView extends StatefulWidget {
  const ReverseTimelineView({
    super.key,
    required this.timeline,
    required this.session,
    required this.validSlashCommands,
    required this.isSubmittingApproval,
    required this.onDecideApproval,
    required this.onOpenSubagent,
    required this.onFetchBlob,
    required this.onOpenFileLink,
    required this.onPreviewImagePath,
    required this.onFetchThumbnail,
    required this.onFetchOlderHistory,
    required this.nowMsProvider,
    this.onOpenSwarm,
  });

  final SessionTimelineStore timeline;
  final Session? session;
  final Set<String> validSlashCommands;
  final bool Function(String approvalId) isSubmittingApproval;
  final Future<void> Function(Approval approval, ApprovalAction action)
      onDecideApproval;
  final SubagentTapCallback onOpenSubagent;
  final FetchBlobCallback onFetchBlob;
  final FileLinkTapCallback onOpenFileLink;
  final ImagePreviewCallback onPreviewImagePath;
  final ThumbnailFetchCallback onFetchThumbnail;
  final VoidCallback onFetchOlderHistory;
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
      final tl = widget.timeline;
      if (tl.supportsHistoryPagination &&
          tl.hasOlderHistory &&
          !tl.isLoadingOlder &&
          tl.olderLoadError == null) {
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
    final tl = widget.timeline;
    final session = widget.session;
    final caps = session?.hasCapabilities() == true ? session!.capabilities : null;
    final isRunning =
        session?.activity.status == SessionStatus.SESSION_STATUS_RUNNING;
    final hasSwarmEntry = session != null &&
        (session.collaboration.hasSubagentGraph ||
            session.activity.activeSubagents > 0);
    final groupedLive = groupTimelineItems(tl.liveItems);
    final groupedOlder = groupTimelineItems(tl.olderItems);
    final approvals = tl.pendingApprovals;

    final isEmpty = groupedLive.isEmpty &&
        groupedOlder.isEmpty &&
        approvals.isEmpty &&
        !isRunning;

    if (isEmpty) {
      return const Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.terminal_rounded,
              size: 36,
              color: ConduitColors.textMuted,
            ),
            SizedBox(height: 10),
            Text(
              '等待会话事件流...',
              style: TextStyle(
                color: ConduitColors.textSecondary,
                fontSize: 14,
              ),
            ),
          ],
        ),
      );
    }

    return Stack(
      children: [
        ConduitScrollbar(
          controller: _scrollController,
          child: CustomScrollView(
            key: const Key('session_timeline_list'),
            controller: _scrollController,
            reverse: true,
            slivers: [
              // Visual bottom (offset 0.0): live running activity bar
              if (isRunning)
                SliverPadding(
                  padding: const EdgeInsets.fromLTRB(14, 0, 14, 18),
                  sliver: SliverToBoxAdapter(
                    child: LiveActivityBar(
                      key: const Key('live_activity_bar'),
                      activityLabel: session?.activity.label ?? '',
                      startedAtMs: session?.activity.startedAtMs.toInt() ?? 0,
                      nowMsProvider: widget.nowMsProvider,
                      onTap: hasSwarmEntry ? widget.onOpenSwarm : null,
                      actionHint: hasSwarmEntry ? '查看协作 ›' : null,
                    ),
                  ),
                ),

              // Active pending approvals right above activity bar
              if (approvals.isNotEmpty)
                SliverPadding(
                  padding: EdgeInsets.fromLTRB(
                    14,
                    0,
                    14,
                    isRunning ? 10 : 18,
                  ),
                  sliver: SliverList(
                    delegate: SliverChildBuilderDelegate(
                      (_, revIdx) {
                        final approval =
                            approvals[approvals.length - 1 - revIdx];
                        return Padding(
                          padding: EdgeInsets.only(
                            bottom: revIdx == 0 ? 0 : 10,
                          ),
                          child: ApprovalCard(
                            approval: approval,
                            capabilities: caps,
                            isSubmitting:
                                widget.isSubmittingApproval(approval.approvalId),
                            onDecide: widget.onDecideApproval,
                          ),
                        );
                      },
                      childCount: approvals.length,
                    ),
                  ),
                ),

              // Hot-zone live items (reversed: index 0 == newest item at bottom!)
              if (groupedLive.isNotEmpty)
                SliverPadding(
                  padding: EdgeInsets.fromLTRB(
                    14,
                    10,
                    14,
                    (approvals.isEmpty && !isRunning) ? 18 : 10,
                  ),
                  sliver: SliverList(
                    delegate: SliverChildBuilderDelegate(
                      (_, revIdx) {
                        final entry =
                            groupedLive[groupedLive.length - 1 - revIdx];
                        return Padding(
                          padding: EdgeInsets.only(
                            bottom: revIdx == 0 ? 0 : 10,
                          ),
                          child: _buildEntry(entry, 'live'),
                        );
                      },
                      childCount: groupedLive.length,
                    ),
                  ),
                ),

              // Cold older history items (reversed: newest older right above live)
              if (groupedOlder.isNotEmpty)
                SliverPadding(
                  padding: const EdgeInsets.fromLTRB(14, 10, 14, 0),
                  sliver: SliverList(
                    delegate: SliverChildBuilderDelegate(
                      (_, revIdx) {
                        final entry =
                            groupedOlder[groupedOlder.length - 1 - revIdx];
                        return Padding(
                          padding: const EdgeInsets.only(bottom: 10),
                          child: _buildEntry(entry, 'older'),
                        );
                      },
                      childCount: groupedOlder.length,
                    ),
                  ),
                ),

              // Visual top: cold history pagination header
              SliverToBoxAdapter(child: _buildHistoryHeader(tl)),
            ],
          ),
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
                backgroundColor: ConduitColors.surfaceElevated,
                foregroundColor: ConduitColors.cyan,
                side: BorderSide(
                  color: ConduitColors.cyan.withValues(alpha: 0.6),
                ),
                elevation: 4,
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

  Widget _buildEntry(TimelineDisplayEntry entry, String prefix) {
    if (entry.isGroup) {
      return StepGroupBlock(
        key: ValueKey('${prefix}_${entry.stableKey}'),
        items: entry.groupItems!,
        onOpenSubagent: widget.onOpenSubagent,
        onFetchBlob: widget.onFetchBlob,
      );
    }
    final item = entry.item!;
    return LiveTimelineItemView(
      key: ValueKey('${prefix}_${entry.stableKey}'),
      itemListenable: widget.timeline.notifierForItem(item),
      onOpenSubagent: widget.onOpenSubagent,
      onFetchBlob: widget.onFetchBlob,
      onOpenFileLink: widget.onOpenFileLink,
      onPreviewImagePath: widget.onPreviewImagePath,
      onFetchThumbnail: widget.onFetchThumbnail,
      validSlashCommands: widget.validSlashCommands,
    );
  }

  Widget _buildHistoryHeader(SessionTimelineStore tl) {
    if (!tl.supportsHistoryPagination && tl.olderItems.isEmpty) {
      return const SizedBox(height: 8);
    }
    if (tl.isLoadingOlder) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 14),
        child: Center(
          child: SizedBox(
            width: 18,
            height: 18,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: ConduitColors.cyan,
            ),
          ),
        ),
      );
    }
    if (tl.olderLoadError != null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 16),
        child: Center(
          child: OutlinedButton.icon(
            onPressed: widget.onFetchOlderHistory,
            icon: const Icon(Icons.refresh_rounded, size: 15),
            label: Text(
              '加载失败，点此重试 (${tl.olderLoadError})',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 11.5),
            ),
          ),
        ),
      );
    }
    if (tl.hasOlderHistory) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Center(
          child: TextButton.icon(
            key: const Key('load_older_history_button'),
            onPressed: widget.onFetchOlderHistory,
            icon: const Icon(Icons.history_rounded, size: 15),
            label: const Text('加载更早历史', style: TextStyle(fontSize: 12)),
          ),
        ),
      );
    }
    return const Padding(
      padding: EdgeInsets.symmetric(vertical: 12),
      child: Center(
        child: Text(
          '— 已到对话起点 —',
          style: TextStyle(fontSize: 11.5, color: ConduitColors.textMuted),
        ),
      ),
    );
  }
}
