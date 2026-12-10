import 'package:fixnum/fixnum.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_controller.dart';
import '../../gen/proto/conduit/v1/control.pb.dart';
import '../../gen/proto/conduit/v1/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../../widgets/conduit_snackbar.dart';
import '../automations/automations_page.dart';
import '../controls/control_bar.dart';
import '../session_detail/session_detail_page.dart';
import '../usage/usage_stats_page.dart';
import 'session_actions_sheet.dart';

/// Sessions overview screen with connection indicator, live search,
/// grouped/flat toggle, recent-active tier, default-collapsed lower categories,
/// custom scrollbar, and `+` create-session sheet.
class SessionsPage extends StatefulWidget {
  const SessionsPage({
    super.key,
    required this.controller,
    required this.onOpenPairing,
  });

  final ConduitController controller;
  final VoidCallback onOpenPairing;

  @override
  State<SessionsPage> createState() => _SessionsPageState();
}

class _SessionsPageState extends State<SessionsPage> {
  final ScrollController _scrollController = ScrollController();
  final TextEditingController _searchController = TextEditingController();
  bool _searchOpen = false;
  String _searchQuery = '';

  ConduitController get controller => widget.controller;
  VoidCallback get onOpenPairing => widget.onOpenPairing;

  @override
  void dispose() {
    _scrollController.dispose();
    _searchController.dispose();
    super.dispose();
  }

  void _toggleSearch() {
    setState(() {
      _searchOpen = !_searchOpen;
      if (!_searchOpen) {
        _searchController.clear();
        _searchQuery = '';
      }
    });
  }

  List<Session> _applySearch(List<Session> sessions) {
    final q = _searchQuery.trim().toLowerCase();
    if (q.isEmpty) return sessions;
    return sessions.where((s) {
      final meta = controller.metadataFor(s.sessionId);
      return s.title.toLowerCase().contains(q) ||
          s.sessionId.toLowerCase().contains(q) ||
          s.workspaceRoot.toLowerCase().contains(q) ||
          s.agentId.toLowerCase().contains(q) ||
          meta.effectiveProjectLabel.toLowerCase().contains(q);
    }).toList();
  }

  void _openSession(BuildContext context, Session session) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          controller: controller,
          sessionId: session.sessionId,
        ),
      ),
    );
  }

  void _openSessionMenu(BuildContext context, Session session) {
    showSessionActionsSheet(
      context: context,
      controller: controller,
      session: session,
    );
  }

  Future<void> _showCreateSessionSheet(BuildContext context) async {
    final created = await showModalBottomSheet<Session>(
      context: context,
      isScrollControlled: true,
      backgroundColor: ConduitColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (_) => _CreateSessionSheet(controller: controller),
    );
    if (created != null && context.mounted) {
      _openSession(context, created);
    }
  }

  static bool _isAttentionOrRunning(Session s) {
    if (s.pendingApprovalCount > 0) return true;
    switch (s.status) {
      case SessionStatus.SESSION_STATUS_WAITING_APPROVAL:
      case SessionStatus.SESSION_STATUS_RUNNING:
      case SessionStatus.SESSION_STATUS_WAITING_INPUT:
      case SessionStatus.SESSION_STATUS_ERROR:
        return true;
      default:
        return false;
    }
  }

  Widget _buildSessionCard(
    BuildContext context,
    Session s, {
    bool showProjectTag = true,
    bool hideWorkspaceRoot = false,
  }) {
    final meta = controller.metadataFor(s.sessionId);
    final childBranches = controller.branchesFor(s.sessionId);
    final branchCount = meta.branchCount > childBranches.length
        ? meta.branchCount
        : childBranches.length;
    final activeBranchCount = meta.activeBranchCount > 0
        ? meta.activeBranchCount
        : childBranches.where(ConduitController.isUrgentOrRunning).length;
    final parentOrigin = meta.isBranch
        ? (meta.parentTitle.isNotEmpty
            ? meta.parentTitle
            : (controller.sessionById(s.parentSessionId)?.title ??
                s.parentSessionId))
        : null;

    return _SessionCard(
      session: s,
      projectTag:
          showProjectTag && meta.hasProject ? meta.effectiveProjectLabel : null,
      parentOriginLabel: parentOrigin,
      branchCount: branchCount,
      activeBranchCount: activeBranchCount,
      activityLabel: meta.activityLabel,
      hasDraft: controller.hasDraft(s.sessionId),
      hideWorkspaceRoot: hideWorkspaceRoot,
      onTap: () => _openSession(context, s),
      onOpenMenu: () => _openSessionMenu(context, s),
    );
  }

  List<Widget> _buildGroupedEntries(
    BuildContext context,
    List<Session> sessions,
  ) {
    final attention = <Session>[];
    final pinned = <Session>[];
    final nonBackgroundCandidates = <Session>[];
    final background = <Session>[];

    for (final s in sessions) {
      final meta = controller.metadataFor(s.sessionId);
      if (_isAttentionOrRunning(s)) {
        attention.add(s);
      } else if (s.pinned) {
        pinned.add(s);
      } else if (meta.isBackground) {
        background.add(s);
      } else {
        nonBackgroundCandidates.add(s);
      }
    }

    // Tier 3: Recent active (Top 5 of remaining non-background sessions,
    // strictly mutually exclusive with Projects / Conversations below).
    nonBackgroundCandidates
        .sort((a, b) => b.updatedAtMs.compareTo(a.updatedAtMs));
    final recent = nonBackgroundCandidates.take(5).toList();
    final remaining = nonBackgroundCandidates.skip(5);

    final projectBuckets = <String, _ProjectGroup>{};
    final conversations = <Session>[];
    for (final s in remaining) {
      final meta = controller.metadataFor(s.sessionId);
      if (meta.hasProject) {
        final ws = s.workspaceRoot.trim();
        final String key;
        if (ws.isNotEmpty) {
          final norm = ws
              .replaceAll('\\', '/')
              .replaceAll(RegExp(r'/+$'), '')
              .toLowerCase();
          key = 'ws:$norm';
        } else {
          key = meta.effectiveProjectKey;
        }
        final label = meta.effectiveProjectLabel;
        final existing = projectBuckets[key];
        final _ProjectGroup bucket;
        if (existing == null) {
          bucket = _ProjectGroup(projectKey: key, projectName: label);
          projectBuckets[key] = bucket;
        } else {
          bucket = existing;
          // Prefer a human-assigned project name over a path-derived basename.
          if (meta.projectName.isNotEmpty &&
              !meta.projectId.startsWith('cwd:') &&
              bucket.projectName != meta.projectName) {
            bucket.projectName = meta.projectName;
          }
        }
        bucket.sessions.add(s);
        if (s.updatedAtMs > bucket.latestUpdatedAtMs) {
          bucket.latestUpdatedAtMs = s.updatedAtMs;
        }
      } else {
        conversations.add(s);
      }
    }

    final projects = projectBuckets.values.toList()
      ..sort((a, b) => b.latestUpdatedAtMs.compareTo(a.latestUpdatedAtMs));

    final widgets = <Widget>[];

    // Tier 1: Needs attention / Running (always expanded when non-empty)
    if (attention.isNotEmpty) {
      widgets.add(
        _SectionHeader(
          key: const Key('section_header_attention'),
          title: '⚡ 需要关注 / 运行中',
          count: attention.length,
          accentColor: ConduitColors.amber,
        ),
      );
      for (final s in attention) {
        widgets.add(
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _buildSessionCard(context, s),
          ),
        );
      }
    }

    // Tier 2: Pinned (always expanded when non-empty)
    if (pinned.isNotEmpty) {
      widgets.add(
        _SectionHeader(
          key: const Key('section_header_pinned'),
          title: '📌 已置顶',
          count: pinned.length,
          accentColor: ConduitColors.cyan,
        ),
      );
      for (final s in pinned) {
        widgets.add(
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _buildSessionCard(context, s),
          ),
        );
      }
    }

    // Tier 3: Recent Active (Top 5, default expanded)
    if (recent.isNotEmpty) {
      widgets.add(
        _SectionHeader(
          key: const Key('section_header_recent'),
          title: '🕒 最近活跃',
          count: recent.length,
          accentColor: ConduitColors.textPrimary,
        ),
      );
      for (final s in recent) {
        widgets.add(
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _buildSessionCard(context, s),
          ),
        );
      }
    }

    // Tier 4: Projects (master section + sub-groups default collapsed)
    if (projects.isNotEmpty) {
      final totalProjectSessions =
          projects.fold<int>(0, (sum, g) => sum + g.sessions.length);
      final projectsExpanded =
          controller.isSectionExpanded('projects', defaultExpanded: false);
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_projects'),
          title: '📁 项目',
          count: totalProjectSessions,
          expanded: projectsExpanded,
          onToggle: () =>
              controller.setSectionExpanded('projects', !projectsExpanded),
        ),
      );
      if (projectsExpanded) {
        for (var i = 0; i < projects.length; i++) {
          final group = projects[i];
          final expanded = controller.isProjectExpanded(
            group.projectKey,
            projectIndex: i,
            totalProjects: projects.length,
          );
          widgets.add(
            Padding(
              padding: const EdgeInsets.only(left: 10),
              child: _CollapsibleSubHeader(
                key: Key('project_group_${group.projectKey}'),
                title: group.projectName,
                count: group.sessions.length,
                expanded: expanded,
                onToggle: () =>
                    controller.setProjectExpanded(group.projectKey, !expanded),
              ),
            ),
          );
          if (expanded) {
            for (final s in group.sessions) {
              widgets.add(
                Padding(
                  padding: const EdgeInsets.only(left: 10, bottom: 10),
                  child: _buildSessionCard(
                    context,
                    s,
                    showProjectTag: false,
                    hideWorkspaceRoot: true,
                  ),
                ),
              );
            }
          }
        }
      }
    }

    // Tier 5: Standalone Conversations (default collapsed)
    if (conversations.isNotEmpty) {
      final convExpanded =
          controller.isSectionExpanded('conversations', defaultExpanded: false);
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_conversations'),
          title: '💬 对话',
          count: conversations.length,
          expanded: convExpanded,
          onToggle: () =>
              controller.setSectionExpanded('conversations', !convExpanded),
        ),
      );
      if (convExpanded) {
        for (final s in conversations) {
          widgets.add(
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _buildSessionCard(context, s, showProjectTag: false),
            ),
          );
        }
      }
    }

    // Tier 6: Background / Automation (default collapsed)
    if (background.isNotEmpty) {
      final expanded = controller.backgroundSectionExpanded;
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_background'),
          title: '⚙ 后台 / 自动化',
          count: background.length,
          expanded: expanded,
          muted: true,
          onToggle: () => controller.setBackgroundSectionExpanded(!expanded),
          trailingLabel: '查看全部 ›',
          onTrailingTap: () {
            Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => AutomationsPage(controller: controller),
              ),
            );
          },
        ),
      );
      if (expanded) {
        for (final s in background) {
          widgets.add(
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _buildSessionCard(context, s),
            ),
          );
        }
      }
    }

    return widgets;
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final statusMeta = connectionStatusMeta(controller.connectionStatus);
        final allSessions = controller.sortedSessions;
        final sessions = _applySearch(allSessions);
        final agentIds = <String>{
          for (final a in controller.availableAgents) a.agentId,
          for (final s in allSessions)
            if (s.agentId.isNotEmpty) s.agentId,
        }.toList();

        return Scaffold(
          appBar: AppBar(
            title: _searchOpen
                ? TextField(
                    key: const Key('sessions_search_input'),
                    controller: _searchController,
                    autofocus: true,
                    onChanged: (val) => setState(() => _searchQuery = val),
                    decoration: InputDecoration(
                      hintText: '搜索标题、项目、路径或 Agent...',
                      isDense: true,
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 8,
                      ),
                      suffixIcon: _searchQuery.isNotEmpty
                          ? IconButton(
                              iconSize: 18,
                              onPressed: () {
                                _searchController.clear();
                                setState(() => _searchQuery = '');
                              },
                              icon: const Icon(Icons.clear_rounded),
                            )
                          : null,
                    ),
                  )
                : InkWell(
                    key: const Key('sessions_title_status_tap'),
                    borderRadius: BorderRadius.circular(8),
                    onTap: onOpenPairing,
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 4,
                        vertical: 4,
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          const Icon(
                            Icons.hub_rounded,
                            color: ConduitColors.cyan,
                            size: 22,
                          ),
                          const SizedBox(width: 8),
                          const Text('Conduit'),
                          const SizedBox(width: 7),
                          Container(
                            key: const Key('sessions_status_dot'),
                            width: 7,
                            height: 7,
                            decoration: BoxDecoration(
                              color: statusMeta.color,
                              shape: BoxShape.circle,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
            actions: [
              IconButton(
                key: const Key('toggle_search_button'),
                tooltip: _searchOpen ? '关闭搜索' : '搜索会话',
                onPressed: _toggleSearch,
                icon: Icon(
                  _searchOpen ? Icons.close_rounded : Icons.search_rounded,
                  size: 20,
                  color: _searchOpen ? ConduitColors.cyan : null,
                ),
              ),
              IconButton(
                key: const Key('open_usage_stats_button'),
                tooltip: '用量统计',
                onPressed: () {
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => UsageStatsPage(controller: controller),
                    ),
                  );
                },
                icon: const Icon(Icons.bar_chart_rounded, size: 20),
              ),
              IconButton(
                key: const Key('create_session_button'),
                tooltip: '新建会话',
                onPressed: controller.isConnected
                    ? () => _showCreateSessionSheet(context)
                    : null,
                icon: const Icon(Icons.add_rounded, size: 24),
              ),
            ],
          ),
          body: Column(
            children: [
              // Agent filter bar: only displayed when multiple adapters exist
              if (agentIds.length > 1)
                SizedBox(
                  height: 44,
                  child: ListView(
                    scrollDirection: Axis.horizontal,
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    children: [
                      Padding(
                        padding: const EdgeInsets.only(right: 8),
                        child: FilterChip(
                          label: const Text('全部'),
                          selected: controller.selectedAgentFilter == null,
                          onSelected: (_) => controller.setAgentFilter(null),
                          visualDensity: VisualDensity.compact,
                        ),
                      ),
                      ...agentIds.map(
                        (id) => Padding(
                          padding: const EdgeInsets.only(right: 8),
                          child: FilterChip(
                            label: Text(id),
                            selected: controller.selectedAgentFilter == id,
                            onSelected: (_) => controller.setAgentFilter(
                              controller.selectedAgentFilter == id ? null : id,
                            ),
                            visualDensity: VisualDensity.compact,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),

              if (controller.showArchivedSessions)
                Container(
                  key: const Key('archived_view_banner'),
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 8,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.amber.withValues(alpha: 0.12),
                    border: Border(
                      bottom: BorderSide(
                        color: ConduitColors.amber.withValues(alpha: 0.35),
                      ),
                    ),
                  ),
                  child: Row(
                    children: [
                      const Icon(
                        Icons.archive_outlined,
                        size: 15,
                        color: ConduitColors.amber,
                      ),
                      const SizedBox(width: 8),
                      const Expanded(
                        child: Text(
                          '已归档会话（点击卡片 ⋮ 可取消归档或永久删除）',
                          style: TextStyle(
                            fontSize: 12,
                            color: ConduitColors.amber,
                          ),
                        ),
                      ),
                      TextButton(
                        onPressed: controller.toggleShowArchivedSessions,
                        style: TextButton.styleFrom(
                          foregroundColor: ConduitColors.textPrimary,
                          visualDensity: VisualDensity.compact,
                          padding: const EdgeInsets.symmetric(horizontal: 8),
                        ),
                        child: const Text('返回', style: TextStyle(fontSize: 12)),
                      ),
                    ],
                  ),
                ),

              if (controller.isLoadingSessions)
                const LinearProgressIndicator(
                  minHeight: 2,
                  color: ConduitColors.accent,
                  backgroundColor: ConduitColors.surface,
                ),

              Expanded(
                child: !controller.isConnected && sessions.isEmpty
                    ? _EmptyState(
                        icon: Icons.lock_outline_rounded,
                        title: controller.pairedHosts.isEmpty
                            ? '尚未配对桌面网关'
                            : '未连接到网关',
                        subtitle: controller.connectionError ??
                            '前往“主机与配对”粘贴 conduit://pair URI 或连接已配对主机',
                        actionLabel: '前往配对与主机',
                        onAction: onOpenPairing,
                      )
                    : sessions.isEmpty
                        ? _EmptyState(
                            icon: controller.showArchivedSessions
                                ? Icons.inventory_2_outlined
                                : Icons.chat_bubble_outline_rounded,
                            title: controller.showArchivedSessions
                                ? '暂无已归档会话'
                                : '暂无活动会话',
                            subtitle: controller.showArchivedSessions
                                ? '归档后的会话会收纳在这里'
                                : '点击右上角 + 创建一个新的 Agent 会话',
                            actionLabel: controller.showArchivedSessions
                                ? '返回活动会话'
                                : '新建会话',
                            onAction: controller.showArchivedSessions
                                ? controller.toggleShowArchivedSessions
                                : () => _showCreateSessionSheet(context),
                          )
                        : RefreshIndicator(
                            onRefresh: () => controller.refreshSessions(),
                            child: controller.groupSessionsView &&
                                    !controller.showArchivedSessions &&
                                    _searchQuery.trim().isEmpty
                                ? _buildGroupedList(context, sessions)
                                : _buildFlatList(context, sessions),
                          ),
              ),
            ],
          ),
        );
      },
    );
  }

  Widget _buildGroupedList(BuildContext context, List<Session> sessions) {
    final entries = _buildGroupedEntries(context, sessions);
    return ConduitScrollbar(
      controller: _scrollController,
      child: ListView.builder(
        key: const PageStorageKey<String>('sessions_list_grouped'),
        controller: _scrollController,
        padding: const EdgeInsets.fromLTRB(14, 8, 14, 28),
        itemCount: entries.length,
        itemBuilder: (_, index) => entries[index],
      ),
    );
  }

  Widget _buildFlatList(BuildContext context, List<Session> sessions) {
    return ConduitScrollbar(
      controller: _scrollController,
      child: ListView.separated(
        key: const PageStorageKey<String>('sessions_list_flat'),
        controller: _scrollController,
        padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
        itemCount: sessions.length,
        separatorBuilder: (_, _) => const SizedBox(height: 10),
        itemBuilder: (context, index) =>
            _buildSessionCard(context, sessions[index]),
      ),
    );
  }
}

class _ProjectGroup {
  _ProjectGroup({required this.projectKey, required this.projectName});

  final String projectKey;
  String projectName;
  final List<Session> sessions = [];
  Int64 latestUpdatedAtMs = Int64.ZERO;
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader({
    super.key,
    required this.title,
    required this.count,
    required this.accentColor,
  });

  final String title;
  final int count;
  final Color accentColor;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(2, 10, 2, 8),
      child: Row(
        children: [
          Text(
            title,
            style: TextStyle(
              fontSize: 13,
              fontWeight: FontWeight.w700,
              color: accentColor,
              letterSpacing: 0.2,
            ),
          ),
          const SizedBox(width: 6),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
            decoration: BoxDecoration(
              color: ConduitColors.surfaceElevated,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: ConduitColors.border),
            ),
            child: Text(
              '$count',
              style: ConduitTheme.monoStyle.copyWith(
                fontSize: 10.5,
                color: ConduitColors.textSecondary,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CollapsibleSubHeader extends StatelessWidget {
  const _CollapsibleSubHeader({
    super.key,
    required this.title,
    required this.count,
    required this.expanded,
    required this.onToggle,
    this.muted = false,
    this.trailingLabel,
    this.onTrailingTap,
  });

  final String title;
  final int count;
  final bool expanded;
  final VoidCallback onToggle;
  final bool muted;
  final String? trailingLabel;
  final VoidCallback? onTrailingTap;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8, top: 2),
      child: InkWell(
        onTap: onToggle,
        borderRadius: BorderRadius.circular(10),
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
          decoration: BoxDecoration(
            color: ConduitColors.surfaceElevated.withValues(alpha: 0.65),
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: ConduitColors.border),
          ),
          child: Row(
            children: [
              Icon(
                expanded
                    ? Icons.keyboard_arrow_down_rounded
                    : Icons.keyboard_arrow_right_rounded,
                size: 18,
                color: muted
                    ? ConduitColors.textMuted
                    : ConduitColors.textSecondary,
              ),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  title,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: muted
                        ? ConduitColors.textMuted
                        : ConduitColors.textPrimary,
                  ),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 1),
                decoration: BoxDecoration(
                  color: ConduitColors.surface,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: ConduitColors.border),
                ),
                child: Text(
                  '$count',
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10.5,
                    color: ConduitColors.textSecondary,
                  ),
                ),
              ),
              if (trailingLabel != null && onTrailingTap != null) ...[
                const SizedBox(width: 8),
                InkWell(
                  key: const Key('section_background_view_all'),
                  onTap: onTrailingTap,
                  borderRadius: BorderRadius.circular(6),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 4,
                      vertical: 2,
                    ),
                    child: Text(
                      trailingLabel!,
                      style: const TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.cyan,
                      ),
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _SessionCard extends StatelessWidget {
  const _SessionCard({
    required this.session,
    required this.onTap,
    this.onOpenMenu,
    this.projectTag,
    this.parentOriginLabel,
    this.branchCount = 0,
    this.activeBranchCount = 0,
    this.activityLabel = '',
    this.hasDraft = false,
    this.hideWorkspaceRoot = false,
  });

  final Session session;
  final VoidCallback onTap;
  final VoidCallback? onOpenMenu;
  final String? projectTag;
  final String? parentOriginLabel;
  final int branchCount;
  final int activeBranchCount;
  final String activityLabel;
  final bool hasDraft;
  final bool hideWorkspaceRoot;

  static String _formatTokens(UsageMetrics usage) {
    final total = usage.inputTokens + usage.outputTokens;
    if (total <= 0) return '';
    if (total >= 1000000) {
      return '${(total.toDouble() / 1000000).toStringAsFixed(1)}M tok';
    }
    if (total >= 1000) {
      return '${(total.toDouble() / 1000).toStringAsFixed(1)}k tok';
    }
    return '$total tok';
  }

  @override
  Widget build(BuildContext context) {
    final meta = sessionStatusMeta(session.status);
    final isUrgent =
        session.status == SessionStatus.SESSION_STATUS_WAITING_APPROVAL ||
            session.pendingApprovalCount > 0;
    final tokenLabel =
        session.hasUsage() ? _formatTokens(session.usage) : '';
    final isReadOnly =
        session.hasCapabilities() && !session.capabilities.sendMessage;

    final hasActions =
        onOpenMenu != null && SessionManageCaps.hasAnyAction(session);

    return InkWell(
      key: Key('session_card_${session.sessionId}'),
      onTap: onTap,
      onLongPress: hasActions ? onOpenMenu : null,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: ConduitColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: isUrgent
                ? ConduitColors.amber.withValues(alpha: 0.65)
                : ConduitColors.border,
            width: isUrgent ? 1.3 : 1,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                // Status badge
                Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                  decoration: BoxDecoration(
                    color: meta.color.withValues(alpha: 0.16),
                    borderRadius: BorderRadius.circular(20),
                    border:
                        Border.all(color: meta.color.withValues(alpha: 0.45)),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(meta.icon, size: 13, color: meta.color),
                      const SizedBox(width: 4),
                      Text(
                        meta.label,
                        style: TextStyle(
                          color: meta.color,
                          fontSize: 11.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 8),
                if (session.agentId.isNotEmpty)
                  Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                    decoration: BoxDecoration(
                      color: ConduitColors.surfaceElevated,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(color: ConduitColors.border),
                    ),
                    child: Text(
                      session.agentId,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                if (isReadOnly) ...[
                  const SizedBox(width: 6),
                  Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: ConduitColors.surfaceElevated,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(color: ConduitColors.border),
                    ),
                    child: const Text(
                      '只读',
                      style: TextStyle(
                        fontSize: 10.5,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                  ),
                ],
                if (branchCount > 0) ...[
                  const SizedBox(width: 6),
                  Container(
                    key: Key('branch_badge_${session.sessionId}'),
                    padding:
                        const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: activeBranchCount > 0
                          ? ConduitColors.emerald.withValues(alpha: 0.14)
                          : ConduitColors.surfaceElevated,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(
                        color: activeBranchCount > 0
                            ? ConduitColors.emerald.withValues(alpha: 0.5)
                            : ConduitColors.border,
                      ),
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(
                          '🔀 $branchCount',
                          style: TextStyle(
                            fontSize: 10.5,
                            fontWeight: FontWeight.w600,
                            color: activeBranchCount > 0
                                ? ConduitColors.emerald
                                : ConduitColors.textSecondary,
                          ),
                        ),
                        if (activeBranchCount > 0) ...[
                          const SizedBox(width: 4),
                          Container(
                            width: 6,
                            height: 6,
                            decoration: const BoxDecoration(
                              color: ConduitColors.emerald,
                              shape: BoxShape.circle,
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
                if (hasDraft) ...[
                  const SizedBox(width: 6),
                  Container(
                    key: Key('draft_badge_${session.sessionId}'),
                    padding:
                        const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: ConduitColors.amber.withValues(alpha: 0.16),
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(
                        color: ConduitColors.amber.withValues(alpha: 0.5),
                      ),
                    ),
                    child: const Text(
                      '草稿',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.amber,
                      ),
                    ),
                  ),
                ],
                const Spacer(),
                if (session.pendingApprovalCount > 0)
                  Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                    decoration: BoxDecoration(
                      color: ConduitColors.amber,
                      borderRadius: BorderRadius.circular(10),
                    ),
                    child: Text(
                      '${session.pendingApprovalCount} 待审批',
                      style: const TextStyle(
                        color: Colors.black,
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                if (hasActions)
                  SizedBox(
                    width: 28,
                    height: 28,
                    child: IconButton(
                      key: Key('session_menu_${session.sessionId}'),
                      tooltip: '会话操作',
                      padding: EdgeInsets.zero,
                      iconSize: 18,
                      onPressed: onOpenMenu,
                      icon: const Icon(
                        Icons.more_vert_rounded,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 10),
            Text(
              session.title.isNotEmpty ? session.title : session.sessionId,
              style: const TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                height: 1.35,
                color: ConduitColors.textPrimary,
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ),
            if (session.status == SessionStatus.SESSION_STATUS_RUNNING &&
                activityLabel.isNotEmpty) ...[
              const SizedBox(height: 6),
              Container(
                padding:
                    const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                decoration: BoxDecoration(
                  color: ConduitColors.emerald.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(6),
                  border: Border.all(
                    color: ConduitColors.emerald.withValues(alpha: 0.35),
                  ),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 6,
                      height: 6,
                      decoration: const BoxDecoration(
                        color: ConduitColors.emerald,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        activityLabel,
                        style: const TextStyle(
                          fontSize: 11.5,
                          color: ConduitColors.emerald,
                          fontWeight: FontWeight.w500,
                        ),
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ),
              ),
            ],
            if (parentOriginLabel != null && parentOriginLabel!.isNotEmpty ||
                projectTag != null ||
                session.modelName.isNotEmpty ||
                tokenLabel.isNotEmpty) ...[
              const SizedBox(height: 7),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                children: [
                  if (parentOriginLabel != null &&
                      parentOriginLabel!.isNotEmpty)
                    Container(
                      key: Key('branch_origin_${session.sessionId}'),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 7,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.violet.withValues(alpha: 0.14),
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(
                          color: ConduitColors.violet.withValues(alpha: 0.4),
                        ),
                      ),
                      child: Text(
                        '↳ $parentOriginLabel',
                        style: const TextStyle(
                          fontSize: 10.5,
                          fontWeight: FontWeight.w600,
                          color: ConduitColors.violet,
                        ),
                      ),
                    ),
                  if (projectTag != null && projectTag!.isNotEmpty)
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 7,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.surfaceElevated,
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(color: ConduitColors.borderStrong),
                      ),
                      child: Text(
                        '📁 $projectTag',
                        style: const TextStyle(
                          fontSize: 10.5,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                    ),
                  if (session.modelName.isNotEmpty)
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 7,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.accent.withValues(alpha: 0.12),
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(
                          color: ConduitColors.accent.withValues(alpha: 0.3),
                        ),
                      ),
                      child: Text(
                        session.modelName,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 10.5,
                          color: ConduitColors.accent,
                        ),
                      ),
                    ),
                  if (tokenLabel.isNotEmpty)
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 7,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.cyan.withValues(alpha: 0.1),
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(
                          color: ConduitColors.cyan.withValues(alpha: 0.3),
                        ),
                      ),
                      child: Text(
                        tokenLabel,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 10.5,
                          color: ConduitColors.cyan,
                        ),
                      ),
                    ),
                ],
              ),
            ],
            const SizedBox(height: 7),
            Row(
              children: [
                if (!hideWorkspaceRoot && session.workspaceRoot.isNotEmpty)
                  Expanded(
                    child: Text(
                      session.workspaceRoot,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11.5,
                        color: ConduitColors.textMuted,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  )
                else
                  const Spacer(),
                const SizedBox(width: 8),
                Text(
                  'seq #${session.headSeq}',
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 11,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _CreateSessionSheet extends StatefulWidget {
  const _CreateSessionSheet({required this.controller});

  final ConduitController controller;

  @override
  State<_CreateSessionSheet> createState() => _CreateSessionSheetState();
}

class _CreateSessionSheetState extends State<_CreateSessionSheet> {
  late String _selectedAgent;
  late final TextEditingController _titleCtrl;
  late final TextEditingController _promptCtrl;
  late final TextEditingController _workspaceCtrl;
  bool _creating = false;
  ModelSelection? _modelOverride;
  final List<SettingValue> _settingOverrides = [];
  ControlCatalog? _activeCatalog;

  @override
  void initState() {
    super.initState();
    final agents = widget.controller.availableAgents;
    AgentInfo? defaultAgent;
    for (final a in agents) {
      if (a.available &&
          (!a.hasDefaultCapabilities() ||
              a.defaultCapabilities.createSession)) {
        defaultAgent = a;
        break;
      }
    }
    _selectedAgent = defaultAgent?.agentId ??
        (agents.isNotEmpty ? agents.first.agentId : 'mock');
    _titleCtrl = TextEditingController();
    _promptCtrl = TextEditingController();
    _workspaceCtrl = TextEditingController();
    _activeCatalog = widget.controller.cachedControlCatalog(_selectedAgent);
    _fetchCatalog(_selectedAgent);
  }

  @override
  void dispose() {
    _titleCtrl.dispose();
    _promptCtrl.dispose();
    _workspaceCtrl.dispose();
    super.dispose();
  }

  void _fetchCatalog(String agentId) {
    widget.controller.getControlCatalog(agentId).then((cat) {
      if (cat != null && mounted && _selectedAgent == agentId) {
        setState(() => _activeCatalog = cat);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final agents = widget.controller.availableAgents;
    AgentInfo? currentAgentInfo;
    for (final a in agents) {
      if (a.agentId == _selectedAgent) {
        currentAgentInfo = a;
        break;
      }
    }
    final canCreateForSelected = currentAgentInfo == null ||
        (currentAgentInfo.available &&
            (!currentAgentInfo.hasDefaultCapabilities() ||
                currentAgentInfo.defaultCapabilities.createSession));

    return Padding(
      padding: EdgeInsets.fromLTRB(
        18,
        16,
        18,
        MediaQuery.of(context).viewInsets.bottom + 20,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            '新建会话',
            style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
          ),
          const SizedBox(height: 12),
          if (agents.isNotEmpty) ...[
            const Text(
              '选择 Agent 适配器',
              style: TextStyle(
                fontSize: 12.5,
                color: ConduitColors.textSecondary,
              ),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              runSpacing: 6,
              children: agents.map((a) {
                final selected = _selectedAgent == a.agentId;
                final isReadOnly = !a.available ||
                    (a.hasDefaultCapabilities() &&
                        !a.defaultCapabilities.createSession);
                final baseName =
                    a.displayName.isNotEmpty ? a.displayName : a.agentId;
                return ChoiceChip(
                  label: Text(isReadOnly ? '$baseName (只读)' : baseName),
                  selected: selected,
                  onSelected: (_) {
                    setState(() {
                      _selectedAgent = a.agentId;
                      _modelOverride = null;
                      _settingOverrides.clear();
                      _activeCatalog =
                          widget.controller.cachedControlCatalog(a.agentId);
                    });
                    _fetchCatalog(a.agentId);
                  },
                );
              }).toList(),
            ),
            const SizedBox(height: 12),
          ],
          if (!canCreateForSelected) ...[
            Container(
              key: const Key('create_session_readonly_notice'),
              width: double.infinity,
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: ConduitColors.amber.withValues(alpha: 0.1),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(
                  color: ConduitColors.amber.withValues(alpha: 0.45),
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Row(
                    children: [
                      Icon(
                        Icons.info_outline_rounded,
                        size: 16,
                        color: ConduitColors.amber,
                      ),
                      SizedBox(width: 6),
                      Text(
                        '当前适配器处于只读观察模式',
                        style: TextStyle(
                          color: ConduitColors.amber,
                          fontWeight: FontWeight.w600,
                          fontSize: 13,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 6),
                  Text(
                    currentAgentInfo.unavailableReason.isNotEmpty
                        ? currentAgentInfo.unavailableReason
                        : '当前适配器暂不支持远程新建会话',
                    style: const TextStyle(
                      color: ConduitColors.textSecondary,
                      fontSize: 12.5,
                      height: 1.4,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 12),
          ] else ...[
            TextField(
              key: const Key('create_session_title_input'),
              controller: _titleCtrl,
              decoration: const InputDecoration(
                labelText: '会话标题（可选）',
                hintText: '例如：重构认证模块',
                isDense: true,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _workspaceCtrl,
              style: ConduitTheme.monoStyle.copyWith(fontSize: 12.5),
              decoration: const InputDecoration(
                labelText: '工作区路径（可选）',
                hintText: '例如：D:\\Projects\\my-app',
                isDense: true,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _promptCtrl,
              minLines: 2,
              maxLines: 4,
              decoration: const InputDecoration(
                labelText: '初始指令（可选）',
                hintText: '输入要立即执行的任务...',
              ),
            ),
            ComposerControlBar(
              catalog: _activeCatalog,
              isCreateMode: true,
              pendingNextTurnModel: _modelOverride,
              pendingSettings: _settingOverrides,
              onModelSelected: (sel) async {
                if (!mounted) return;
                setState(() => _modelOverride = sel);
              },
              onSettingSelected: (val, {required confirmed}) async {
                if (!mounted) return;
                setState(() {
                  _settingOverrides.removeWhere((e) => e.key == val.key);
                  _settingOverrides.add(val);
                });
              },
            ),
            const SizedBox(height: 14),
          ],
          SizedBox(
            width: double.infinity,
            height: 44,
            child: FilledButton(
              key: const Key('create_session_submit_button'),
              onPressed: (_creating || !canCreateForSelected)
                  ? null
                  : () async {
                      setState(() => _creating = true);
                      try {
                        final created = await widget.controller.createSession(
                          agentId: _selectedAgent,
                          title: _titleCtrl.text.trim(),
                          workspaceRoot: _workspaceCtrl.text.trim(),
                          initialPrompt: _promptCtrl.text.trim(),
                          modelOverride: _modelOverride,
                          settingOverrides: _settingOverrides.isNotEmpty
                              ? List<SettingValue>.from(_settingOverrides)
                              : null,
                        );
                        if (!context.mounted) return;
                        Navigator.of(context).pop(created);
                      } catch (e) {
                        if (!mounted) return;
                        setState(() => _creating = false);
                        if (!context.mounted) return;
                        final msg = e.toString().replaceFirst('Bad state: ', '');
                        showConduitSnackBar(
                          ScaffoldMessenger.of(context),
                          '创建失败: $msg',
                        );
                      }
                    },
              child: Text(
                !canCreateForSelected
                    ? '当前适配器不支持远程新建'
                    : (_creating ? '创建中...' : '创建并进入会话'),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _EmptyState extends StatelessWidget {
  const _EmptyState({
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.actionLabel,
    required this.onAction,
  });

  final IconData icon;
  final String title;
  final String subtitle;
  final String actionLabel;
  final VoidCallback onAction;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 42, color: ConduitColors.textMuted),
            const SizedBox(height: 12),
            Text(
              title,
              style: const TextStyle(
                fontSize: 16,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 6),
            Text(
              subtitle,
              textAlign: TextAlign.center,
              style: const TextStyle(
                fontSize: 13,
                color: ConduitColors.textSecondary,
                height: 1.45,
              ),
            ),
            const SizedBox(height: 16),
            FilledButton(
              onPressed: onAction,
              child: Text(actionLabel),
            ),
          ],
        ),
      ),
    );
  }
}
