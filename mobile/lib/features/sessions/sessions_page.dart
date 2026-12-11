import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../core/link/link_store.dart';
import '../../core/mirror/directory_mirror.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../accounts/accounts_page.dart';
import '../session_detail/session_detail_page.dart';
import '../usage/usage_stats_page.dart';
import 'create_session_sheet.dart';
import 'session_actions_sheet.dart';

/// Pure declarative 4-section Conduit v3 Sessions directory:
/// 1. `⚡ 运行中 / 需关注` (`DIRECTORY_SECTION_ATTENTION`, always expanded)
/// 2. `📌 已置顶` (`DIRECTORY_SECTION_PINNED`)
/// 3. `📁 项目` (`DIRECTORY_SECTION_WORKSPACE`, collapsed by default)
/// 4. `💬 独立对话` (`DIRECTORY_SECTION_UNSCOPED`)
/// Plus optional collapsible background/system & archived views.
class SessionsPage extends StatefulWidget {
  const SessionsPage({
    super.key,
    required this.scope,
    required this.onOpenPairing,
  });

  final ConduitAppScope scope;
  final VoidCallback onOpenPairing;

  @override
  State<SessionsPage> createState() => _SessionsPageState();
}

class _SessionsPageState extends State<SessionsPage> {
  final TextEditingController _searchCtrl = TextEditingController();
  bool _searchOpen = false;
  bool _backgroundExpanded = false;

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  void _openSession(String sessionId) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: sessionId,
        ),
      ),
    );
  }

  Future<void> _openCreateSheet() async {
    final createdId = await showCreateSessionSheet(
      context: context,
      scope: widget.scope,
    );
    if (createdId != null && createdId.isNotEmpty && mounted) {
      _openSession(createdId);
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        widget.scope.link,
        widget.scope.directory,
        widget.scope.agents,
        widget.scope.accounts,
        widget.scope.prefs,
      ]),
      builder: (context, _) {
        final link = widget.scope.link;
        final dir = widget.scope.directory;
        final agents = widget.scope.agents.allAgents;
        final statusMeta = connectionStatusMeta(link.status);

        final selectedAgent = dir.selectedAgentFilter;
        final accountOptions = selectedAgent != null
            ? widget.scope.accounts.accountsForAgent(selectedAgent)
            : widget.scope.accounts.allAccounts;
        final showAccountBar = accountOptions.length > 1;

        return Scaffold(
          appBar: AppBar(
            titleSpacing: 16,
            title: _searchOpen
                ? TextField(
                    key: const Key('sessions_search_field'),
                    controller: _searchCtrl,
                    autofocus: true,
                    decoration: const InputDecoration(
                      hintText: '搜索会话标题、项目、账号或模型...',
                      border: InputBorder.none,
                      enabledBorder: InputBorder.none,
                      focusedBorder: InputBorder.none,
                      filled: false,
                      contentPadding: EdgeInsets.zero,
                    ),
                    onChanged: (_) => setState(() {}),
                  )
                : InkWell(
                    borderRadius: BorderRadius.circular(8),
                    onTap: widget.onOpenPairing,
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const Text(
                          'Conduit',
                          style: TextStyle(
                            fontSize: 18,
                            fontWeight: FontWeight.w800,
                            letterSpacing: -0.3,
                          ),
                        ),
                        const SizedBox(width: 8),
                        Container(
                          width: 8,
                          height: 8,
                          decoration: BoxDecoration(
                            color: statusMeta.color,
                            shape: BoxShape.circle,
                          ),
                        ),
                      ],
                    ),
                  ),
            actions: [
              IconButton(
                key: const Key('toggle_search_button'),
                tooltip: _searchOpen ? '关闭搜索' : '搜索会话',
                icon: Icon(
                  _searchOpen ? Icons.close_rounded : Icons.search_rounded,
                  size: 21,
                ),
                onPressed: () {
                  setState(() {
                    _searchOpen = !_searchOpen;
                    if (!_searchOpen) _searchCtrl.clear();
                  });
                },
              ),
              IconButton(
                key: const Key('open_accounts_button'),
                tooltip: '算力账号中心',
                icon: const Icon(Icons.manage_accounts_outlined, size: 21),
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => AccountsPage(scope: widget.scope),
                  ),
                ),
              ),
              IconButton(
                key: const Key('open_usage_stats_button'),
                tooltip: '用量统计',
                icon: const Icon(Icons.bar_chart_rounded, size: 21),
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => UsageStatsPage(scope: widget.scope),
                  ),
                ),
              ),
              IconButton(
                key: const Key('create_session_button'),
                tooltip: '新建会话',
                icon: const Icon(Icons.add_rounded, size: 24),
                onPressed: link.isConnected ? _openCreateSheet : null,
              ),
            ],
          ),
          body: Column(
            children: [
              if (link.isUpgradeRequired && link.error != null)
                _UpgradeBanner(message: link.error!),
              if (agents.length > 1)
                _FilterPillStrip(
                  children: [
                    _FilterChip(
                      label: '全部',
                      selected: selectedAgent == null,
                      onTap: () => dir.setAgentFilter(null),
                    ),
                    for (final a in agents)
                      _FilterChip(
                        label: a.displayName.isNotEmpty
                            ? a.displayName
                            : a.agentId,
                        selected: selectedAgent == a.agentId,
                        onTap: () => dir.setAgentFilter(a.agentId),
                      ),
                  ],
                ),
              if (showAccountBar)
                _FilterPillStrip(
                  children: [
                    _FilterChip(
                      label: '全部账号',
                      selected: dir.selectedAccountFilter == null,
                      accent: ConduitColors.cyan,
                      onTap: () => dir.setAccountFilter(null),
                    ),
                    for (final acc in accountOptions)
                      _FilterChip(
                        label: acc.label.isNotEmpty ? acc.label : acc.accountId,
                        selected: dir.selectedAccountFilter == acc.accountId,
                        accent: ConduitColors.cyan,
                        onTap: () => dir.setAccountFilter(acc.accountId),
                      ),
                  ],
                ),
              Expanded(
                child: RefreshIndicator(
                  color: ConduitColors.cyan,
                  onRefresh: () async {
                    if (link.isConnected) {
                      await widget.scope.refreshDirectory();
                    } else if (link.activeHost != null) {
                      await link.connectToHost(link.activeHost!);
                    }
                  },
                  child: _buildBody(context, link, dir, showAccountBar),
                ),
              ),
            ],
          ),
        );
      },
    );
  }

  Widget _buildBody(
    BuildContext context,
    LinkStore link,
    DirectoryMirror dir,
    bool showAccountBadge,
  ) {
    final isSyncingInitial = !dir.hasSnapshot &&
        link.activeHost != null &&
        (link.isConnected ||
            link.status == ConnectionStatus.connecting ||
            link.status == ConnectionStatus.handshaking ||
            link.status == ConnectionStatus.reconnecting);
    if (isSyncingInitial) {
      return ListView(
        key: const Key('sessions_initial_sync_loading'),
        padding: const EdgeInsets.all(28),
        children: const [
          SizedBox(height: 88),
          Center(
            child: SizedBox(
              width: 24,
              height: 24,
              child: CircularProgressIndicator(
                strokeWidth: 2.2,
                color: ConduitColors.cyan,
              ),
            ),
          ),
          SizedBox(height: 14),
          Text(
            '正在同步会话列表…',
            textAlign: TextAlign.center,
            style: TextStyle(
              fontSize: 13.5,
              color: ConduitColors.textSecondary,
            ),
          ),
        ],
      );
    }

    if (!link.isConnected && !dir.hasSnapshot) {
      return ListView(
        padding: const EdgeInsets.all(28),
        children: [
          const SizedBox(height: 64),
          const Icon(
            Icons.cloud_off_rounded,
            size: 44,
            color: ConduitColors.textMuted,
          ),
          const SizedBox(height: 12),
          Text(
            link.error ?? '尚未连接到电脑端 Conduit 网关',
            textAlign: TextAlign.center,
            style: const TextStyle(
              fontSize: 14,
              color: ConduitColors.textSecondary,
            ),
          ),
          const SizedBox(height: 16),
          Center(
            child: FilledButton.icon(
              onPressed: widget.onOpenPairing,
              icon: const Icon(Icons.qr_code_scanner_rounded, size: 18),
              label: const Text('前往配对 / 连接'),
            ),
          ),
        ],
      );
    }

    if (_searchOpen && _searchCtrl.text.trim().isNotEmpty) {
      final matches = dir.searchSessions(_searchCtrl.text);
      if (matches.isEmpty) {
        return const Center(
          child: Text(
            '没有匹配的会话',
            style: TextStyle(color: ConduitColors.textMuted),
          ),
        );
      }
      return ConduitScrollbar(
        child: ListView.separated(
          padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
          itemCount: matches.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (_, idx) => _SessionRowCard(
            row: matches[idx],
            showAccountBadge: showAccountBadge,
            onTap: () => _openSession(matches[idx].sessionId),
            onLongPress: () => showSessionActionsSheet(
              context: context,
              scope: widget.scope,
              row: matches[idx],
            ),
          ),
        ),
      );
    }

    if (dir.showArchived) {
      final archived = dir.archivedSessions;
      return ConduitScrollbar(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
          children: [
            _ArchivedBanner(onExit: () => dir.setShowArchived(false)),
            const SizedBox(height: 10),
            if (archived.isEmpty)
              const Padding(
                padding: EdgeInsets.only(top: 40),
                child: Center(
                  child: Text(
                    '暂无已归档会话',
                    style: TextStyle(color: ConduitColors.textMuted),
                  ),
                ),
              )
            else
              for (final row in archived)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: _SessionRowCard(
                    row: row,
                    showAccountBadge: showAccountBadge,
                    onTap: () => _openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
          ],
        ),
      );
    }

    final attention = dir.attentionSessions;
    final pinned = dir.pinnedSessions;
    final recentActive = dir.recentActiveSessions();
    final workspaces = dir.workspaceGroups;
    final unscoped = dir.unscopedSessions;
    final background = [...dir.backgroundSessions, ...dir.readonlySessions];

    final needsActionCount = attention.where((r) {
      return r.pendingApprovalCount > 0 ||
          r.pendingInputCount > 0 ||
          r.phase == SessionPhase.SESSION_PHASE_WAITING_APPROVAL ||
          r.phase == SessionPhase.SESSION_PHASE_WAITING_INPUT ||
          r.phase == SessionPhase.SESSION_PHASE_BLOCKED ||
          (r.attentionFlags &
                  (AttentionFlag.ATTENTION_FLAG_ERROR.value |
                      AttentionFlag.ATTENTION_FLAG_QUOTA.value)) !=
              0;
    }).length;

    final allEmpty = attention.isEmpty &&
        pinned.isEmpty &&
        workspaces.isEmpty &&
        unscoped.isEmpty &&
        background.isEmpty;

    if (allEmpty) {
      return ListView(
        padding: const EdgeInsets.all(28),
        children: [
          const SizedBox(height: 64),
          const Icon(
            Icons.chat_bubble_outline_rounded,
            size: 40,
            color: ConduitColors.textMuted,
          ),
          const SizedBox(height: 10),
          const Text(
            '暂无活跃会话',
            textAlign: TextAlign.center,
            style: TextStyle(color: ConduitColors.textSecondary, fontSize: 14),
          ),
          const SizedBox(height: 14),
          Center(
            child: FilledButton.icon(
              onPressed: link.isConnected ? _openCreateSheet : null,
              icon: const Icon(Icons.add_rounded, size: 18),
              label: const Text('新建会话'),
            ),
          ),
        ],
      );
    }

    return ConduitScrollbar(
      child: ListView(
        key: const Key('sessions_directory_list'),
        padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
        children: [
          // Section 1: Running / Needs Attention (calm cyan accent, always expanded)
          if (attention.isNotEmpty) ...[
            _SectionHeader(
              key: const Key('section_header_attention'),
              title: needsActionCount > 0
                  ? '⚡ 运行中 · $needsActionCount 待处理'
                  : '⚡ 运行中',
              count: attention.length,
              accent: ConduitColors.cyan,
            ),
            const SizedBox(height: 8),
            for (final row in attention)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: _SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => _openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 2: Pinned
          if (pinned.isNotEmpty) ...[
            _SectionHeader(
              key: const Key('section_header_pinned'),
              title: '📌 已置顶',
              count: pinned.length,
              accent: ConduitColors.accent,
            ),
            const SizedBox(height: 8),
            for (final row in pinned)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: _SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => _openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 2.5: Recently Active Top 5 (72h, collapsible, mutually exclusive with Running & Pinned)
          if (recentActive.isNotEmpty) ...[
            InkWell(
              key: const Key('section_header_recent'),
              borderRadius: BorderRadius.circular(8),
              onTap: () => widget.scope.prefs.toggleRecentActiveExpanded(),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 2),
                child: Row(
                  children: [
                    _SectionHeader(
                      title: '🕒 最近活跃',
                      count: recentActive.length,
                      accent: ConduitColors.textSecondary,
                    ),
                    const Spacer(),
                    Icon(
                      widget.scope.prefs.recentActiveExpanded
                          ? Icons.expand_less_rounded
                          : Icons.expand_more_rounded,
                      size: 18,
                      color: ConduitColors.textMuted,
                    ),
                  ],
                ),
              ),
            ),
            if (widget.scope.prefs.recentActiveExpanded) ...[
              const SizedBox(height: 8),
              for (final row in recentActive)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: _SessionRowCard(
                    key: Key('recent_session_card_${row.sessionId}'),
                    row: row,
                    showAccountBadge: showAccountBadge,
                    showWorkspaceBadge: true,
                    onTap: () => _openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
            ],
            const SizedBox(height: 10),
          ],

          // Section 3: Workspaces (collapsed by default!)
          if (workspaces.isNotEmpty) ...[
            _SectionHeader(
              key: const Key('section_header_workspace'),
              title: '📁 项目',
              count: workspaces.length,
              accent: ConduitColors.cyan,
            ),
            const SizedBox(height: 8),
            for (final group in workspaces)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: _WorkspaceFolderCard(
                  group: group,
                  expanded: widget.scope.prefs
                      .isWorkspaceExpanded(group.workspace.workspaceId),
                  showAccountBadge: showAccountBadge,
                  onToggle: () => widget.scope.prefs
                      .toggleWorkspaceExpanded(group.workspace.workspaceId),
                  onOpenSession: _openSession,
                  onLongPressSession: (r) => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: r,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 4: Unscoped / Standalone
          if (unscoped.isNotEmpty) ...[
            _SectionHeader(
              key: const Key('section_header_unscoped'),
              title: '💬 独立对话',
              count: unscoped.length,
              accent: ConduitColors.textSecondary,
            ),
            const SizedBox(height: 8),
            for (final row in unscoped)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: _SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => _openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Optional collapsible background/system section
          if (background.isNotEmpty) ...[
            InkWell(
              borderRadius: BorderRadius.circular(10),
              onTap: () =>
                  setState(() => _backgroundExpanded = !_backgroundExpanded),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 2),
                child: Row(
                  children: [
                    Icon(
                      _backgroundExpanded
                          ? Icons.expand_less_rounded
                          : Icons.expand_more_rounded,
                      size: 18,
                      color: ConduitColors.textMuted,
                    ),
                    const SizedBox(width: 6),
                    Text(
                      '后台与系统会话 (${background.length})',
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
            ),
            if (_backgroundExpanded) ...[
              const SizedBox(height: 6),
              for (final row in background)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: _SessionRowCard(
                    row: row,
                    showAccountBadge: showAccountBadge,
                    onTap: () => _openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
            ],
          ],

          // Archived toggle footer
          Center(
            child: TextButton.icon(
              onPressed: () => dir.setShowArchived(true),
              icon: const Icon(Icons.archive_outlined, size: 15),
              label: const Text('查看已归档会话', style: TextStyle(fontSize: 12)),
              style: TextButton.styleFrom(
                foregroundColor: ConduitColors.textMuted,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader({
    super.key,
    required this.title,
    required this.count,
    required this.accent,
  });

  final String title;
  final int count;
  final Color accent;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Text(
          title,
          style: TextStyle(
            fontSize: 12.5,
            fontWeight: FontWeight.w700,
            color: accent,
          ),
        ),
        const SizedBox(width: 6),
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
          decoration: BoxDecoration(
            color: accent.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(999),
          ),
          child: Text(
            '$count',
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 10.5,
              fontWeight: FontWeight.w700,
              color: accent,
            ),
          ),
        ),
      ],
    );
  }
}

class _WorkspaceFolderCard extends StatelessWidget {
  const _WorkspaceFolderCard({
    required this.group,
    required this.expanded,
    required this.showAccountBadge,
    required this.onToggle,
    required this.onOpenSession,
    required this.onLongPressSession,
  });

  final WorkspaceSessionGroup group;
  final bool expanded;
  final bool showAccountBadge;
  final VoidCallback onToggle;
  final ValueChanged<String> onOpenSession;
  final ValueChanged<SessionRow> onLongPressSession;

  @override
  Widget build(BuildContext context) {
    final ws = group.workspace;
    return Container(
      key: Key('workspace_folder_${ws.workspaceId}'),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(13),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        children: [
          InkWell(
            borderRadius: BorderRadius.circular(13),
            onTap: onToggle,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
              child: Row(
                children: [
                  Icon(
                    expanded
                        ? Icons.folder_open_rounded
                        : Icons.folder_rounded,
                    size: 18,
                    color: ConduitColors.cyan,
                  ),
                  const SizedBox(width: 9),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          ws.displayName.isNotEmpty
                              ? ws.displayName
                              : ws.workspaceId,
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w700,
                            color: ConduitColors.textPrimary,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                        if (ws.gitBranch.isNotEmpty)
                          Text(
                            ws.gitBranch,
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 10.5,
                              color: ConduitColors.textMuted,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                      ],
                    ),
                  ),
                  if (group.attentionCount > 0)
                    _MiniBadge(
                      label: '${group.attentionCount}',
                      color: ConduitColors.amber,
                    ),
                  if (group.runningCount > 0) ...[
                    const SizedBox(width: 4),
                    _MiniBadge(
                      label: '⚡${group.runningCount}',
                      color: ConduitColors.cyan,
                    ),
                  ],
                  const SizedBox(width: 6),
                  Text(
                    '${group.sessions.length}',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: ConduitColors.textMuted,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Icon(
                    expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textMuted,
                  ),
                ],
              ),
            ),
          ),
          if (expanded) ...[
            const Divider(height: 1, color: ConduitColors.border),
            Padding(
              padding: const EdgeInsets.all(8),
              child: Column(
                children: [
                  for (var i = 0; i < group.sessions.length; i++) ...[
                    if (i > 0) const SizedBox(height: 6),
                    _SessionRowCard(
                      row: group.sessions[i],
                      showAccountBadge: showAccountBadge,
                      compact: true,
                      onTap: () => onOpenSession(group.sessions[i].sessionId),
                      onLongPress: () => onLongPressSession(group.sessions[i]),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _SessionRowCard extends StatelessWidget {
  const _SessionRowCard({
    super.key,
    required this.row,
    required this.showAccountBadge,
    required this.onTap,
    required this.onLongPress,
    this.compact = false,
    this.showWorkspaceBadge = false,
  });

  final SessionRow row;
  final bool showAccountBadge;
  final VoidCallback onTap;
  final VoidCallback onLongPress;
  final bool compact;
  final bool showWorkspaceBadge;

  @override
  Widget build(BuildContext context) {
    final meta = sessionPhaseMeta(row.phase, row.attentionFlags);
    final hasError =
        (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_ERROR.value) != 0;
    final hasQuota =
        (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_QUOTA.value) != 0;

    return InkWell(
      key: Key('session_card_${row.sessionId}'),
      borderRadius: BorderRadius.circular(12),
      onTap: onTap,
      onLongPress: onLongPress,
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: 12,
          vertical: compact ? 9 : 11,
        ),
        decoration: BoxDecoration(
          color: compact ? ConduitColors.surfaceElevated : ConduitColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: row.pendingApprovalCount > 0 || hasQuota
                ? ConduitColors.amber.withValues(alpha: 0.45)
                : (hasError
                    ? ConduitColors.rose.withValues(alpha: 0.4)
                    : ConduitColors.border),
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                SessionPhaseDot(
                  phase: row.phase,
                  color: meta.color,
                  size: 8,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    row.title.isNotEmpty ? row.title : '未命名会话',
                    style: const TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: ConduitColors.textPrimary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                if (row.pinned)
                  const Padding(
                    padding: EdgeInsets.only(left: 4),
                    child: Icon(
                      Icons.push_pin_rounded,
                      size: 13,
                      color: ConduitColors.accent,
                    ),
                  ),
                const SizedBox(width: 6),
                Text(
                  _formatRelativeTime(row.updatedAtMs.toInt()),
                  style: const TextStyle(
                    fontSize: 11,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                _MiniBadge(
                  label: row.phaseLabel.isNotEmpty ? row.phaseLabel : meta.label,
                  color: meta.color,
                ),
                if (row.phaseReason.isNotEmpty)
                  Text(
                    row.phaseReason,
                    style: const TextStyle(
                      fontSize: 10.5,
                      color: ConduitColors.textSecondary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                if (row.pendingApprovalCount > 0)
                  _MiniBadge(
                    label: '待审批 ${row.pendingApprovalCount}',
                    color: ConduitColors.amber,
                  ),
                if (hasQuota)
                  const _MiniBadge(
                    label: '额度受限',
                    color: ConduitColors.amber,
                  ),
                if (hasError)
                  const _MiniBadge(
                    label: '出错',
                    color: ConduitColors.rose,
                  ),
                if (row.queueCount > 0)
                  _MiniBadge(
                    label: row.queuePaused
                        ? '队列已暂停(${row.queueCount})'
                        : '排队 ${row.queueCount}',
                    color: ConduitColors.cyan,
                  ),
                if (row.hasDraft)
                  const _MiniBadge(
                    label: '草稿',
                    color: ConduitColors.violet,
                  ),
                if (showWorkspaceBadge && row.workspaceName.isNotEmpty)
                  _MiniBadge(
                    label: '📁 ${row.workspaceName}',
                    color: ConduitColors.textSecondary,
                  ),
                if (showAccountBadge && row.accountLabel.isNotEmpty)
                  _MiniBadge(
                    label: row.accountLabel,
                    color: ConduitColors.emerald,
                  ),
                if (row.activeModelLabel.isNotEmpty)
                  Text(
                    row.activeModelLabel,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 10.5,
                      color: ConduitColors.textMuted,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _MiniBadge extends StatelessWidget {
  const _MiniBadge({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(5),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}

class _FilterPillStrip extends StatelessWidget {
  const _FilterPillStrip({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 38,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 4),
        itemCount: children.length,
        separatorBuilder: (_, _) => const SizedBox(width: 6),
        itemBuilder: (_, idx) => children[idx],
      ),
    );
  }
}

class _FilterChip extends StatelessWidget {
  const _FilterChip({
    required this.label,
    required this.selected,
    required this.onTap,
    this.accent = ConduitColors.accent,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;
  final Color accent;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(999),
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 4),
        decoration: BoxDecoration(
          color: selected
              ? accent.withValues(alpha: 0.18)
              : ConduitColors.surfaceElevated,
          borderRadius: BorderRadius.circular(999),
          border: Border.all(
            color: selected
                ? accent.withValues(alpha: 0.55)
                : ConduitColors.border,
          ),
        ),
        child: Center(
          child: Text(
            label,
            style: TextStyle(
              fontSize: 11.5,
              fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
              color: selected ? accent : ConduitColors.textSecondary,
            ),
          ),
        ),
      ),
    );
  }
}

class _UpgradeBanner extends StatelessWidget {
  const _UpgradeBanner({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      color: ConduitColors.amber.withValues(alpha: 0.16),
      child: Row(
        children: [
          const Icon(
            Icons.system_update_rounded,
            size: 18,
            color: ConduitColors.amber,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: const TextStyle(
                fontSize: 12.5,
                color: ConduitColors.amber,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ArchivedBanner extends StatelessWidget {
  const _ArchivedBanner({required this.onExit});

  final VoidCallback onExit;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Row(
        children: [
          const Icon(
            Icons.archive_outlined,
            size: 16,
            color: ConduitColors.textSecondary,
          ),
          const SizedBox(width: 8),
          const Expanded(
            child: Text(
              '正在浏览已归档会话',
              style: TextStyle(fontSize: 12.5, color: ConduitColors.textSecondary),
            ),
          ),
          TextButton(
            onPressed: onExit,
            style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
            child: const Text('返回活跃列表'),
          ),
        ],
      ),
    );
  }
}

({String label, Color color}) sessionPhaseMeta(
  SessionPhase phase,
  int attentionFlags,
) {
  switch (phase) {
    case SessionPhase.SESSION_PHASE_BLOCKED:
      return (label: '已阻塞', color: ConduitColors.rose);
    case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
      return (label: '待审批', color: ConduitColors.amber);
    case SessionPhase.SESSION_PHASE_WAITING_INPUT:
      return (label: '待回复', color: ConduitColors.amber);
    case SessionPhase.SESSION_PHASE_STARTING:
      return (label: '启动中', color: ConduitColors.cyan);
    case SessionPhase.SESSION_PHASE_RUNNING:
    case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
      return (label: '运行中', color: ConduitColors.cyan);
    case SessionPhase.SESSION_PHASE_CANCELLING:
      return (label: '正在停止…', color: ConduitColors.amber);
    case SessionPhase.SESSION_PHASE_UNKNOWN:
      return (label: '未同步', color: ConduitColors.textMuted);
    case SessionPhase.SESSION_PHASE_IDLE:
    default:
      if ((attentionFlags & AttentionFlag.ATTENTION_FLAG_ERROR.value) != 0) {
        return (label: '异常', color: ConduitColors.rose);
      }
      return (label: '空闲', color: ConduitColors.emerald);
  }
}

String _formatRelativeTime(int ms) {
  if (ms <= 0) return '';
  final diff =
      DateTime.now().difference(DateTime.fromMillisecondsSinceEpoch(ms));
  if (diff.inSeconds < 60) return '刚刚';
  if (diff.inMinutes < 60) return '${diff.inMinutes}m前';
  if (diff.inHours < 24) return '${diff.inHours}h前';
  return '${diff.inDays}d前';
}
