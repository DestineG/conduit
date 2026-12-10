import 'package:fixnum/fixnum.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_scope.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../automations/automations_page.dart';
import '../session_detail/session_detail_page.dart';
import '../usage/usage_stats_page.dart';
import 'create_session_sheet.dart';
import 'session_actions_sheet.dart';

/// Sessions overview screen with slim 3-icon AppBar (`Conduit ●` + `🔍 📊 ＋`),
/// live search, agent filter chips, grouped/flat modes, Recent Top 5,
/// cross-agent workspace grouping, and Automations shortcut.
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
  final ScrollController _scrollController = ScrollController();
  final TextEditingController _searchController = TextEditingController();
  bool _searchOpen = false;
  String _searchQuery = '';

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
      return s.title.toLowerCase().contains(q) ||
          s.sessionId.toLowerCase().contains(q) ||
          s.project.workspaceRoot.toLowerCase().contains(q) ||
          s.project.projectName.toLowerCase().contains(q) ||
          s.agentId.toLowerCase().contains(q);
    }).toList();
  }

  void _openSession(Session session) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: session.sessionId,
        ),
      ),
    );
  }

  Future<void> _showCreateSheet() async {
    final created = await showModalBottomSheet<Session>(
      context: context,
      isScrollControlled: true,
      builder: (_) => CreateSessionSheet(scope: widget.scope),
    );
    if (created != null && mounted) _openSession(created);
  }

  static bool _isAttentionOrRunning(Session s) {
    if (s.pendingApprovalCount > 0) return true;
    switch (s.activity.status) {
      case SessionStatus.SESSION_STATUS_WAITING_APPROVAL:
      case SessionStatus.SESSION_STATUS_RUNNING:
      case SessionStatus.SESSION_STATUS_WAITING_INPUT:
      case SessionStatus.SESSION_STATUS_ERROR:
        return true;
      default:
        return false;
    }
  }

  static String _effectiveProjectKey(Session s) {
    final root = s.project.workspaceRoot.trim().toLowerCase().replaceAll('\\', '/');
    if (root.isNotEmpty) return 'ws:$root';
    if (s.project.projectId.isNotEmpty) return 'proj:${s.project.projectId}';
    if (s.project.projectName.isNotEmpty) return 'name:${s.project.projectName}';
    return '';
  }

  static String _effectiveProjectLabel(Session s) {
    if (s.project.projectName.isNotEmpty) return s.project.projectName;
    final root = s.project.workspaceRoot.trim().replaceAll('\\', '/');
    if (root.isNotEmpty) {
      final parts = root.split('/').where((p) => p.isNotEmpty).toList();
      if (parts.isNotEmpty) return parts.last;
    }
    return '独立会话';
  }

  Widget _buildCard(Session s) {
    final hasDraft = widget.scope.queues.hasDraft(s.sessionId);
    final branchCount = widget.scope.sessions.branchesFor(s.sessionId).length;
    return _SessionCard(
      key: Key('session_card_${s.sessionId}'),
      session: s,
      hasDraft: hasDraft,
      branchCount: branchCount,
      onTap: () => _openSession(s),
      onOpenMenu: () => showSessionActionsSheet(
        context: context,
        sessions: widget.scope.sessions,
        session: s,
      ),
    );
  }

  List<Widget> _buildGroupedWidgets(List<Session> sessions) {
    final prefs = widget.scope.preferences;
    final widgets = <Widget>[];
    final attention = <Session>[];
    final background = <Session>[];
    final readonly = <Session>[];
    final regular = <Session>[];

    for (final s in sessions) {
      if (_isAttentionOrRunning(s)) {
        attention.add(s);
      } else if (s.kind == SessionKind.SESSION_KIND_BACKGROUND) {
        background.add(s);
      } else if (s.hasCapabilities() && !s.capabilities.sendMessage) {
        readonly.add(s);
      } else {
        regular.add(s);
      }
    }

    if (attention.isNotEmpty) {
      widgets.add(const _SectionTitle('⚡ 进行中 / 待处理'));
      for (final s in attention) {
        widgets.add(_buildCard(s));
      }
      widgets.add(const SizedBox(height: 10));
    }

    if (regular.isNotEmpty) {
      final recent = regular.take(5).toList();
      final recentIds = recent.map((s) => s.sessionId).toSet();
      final recentExp = prefs.recentSectionExpanded;
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_recent'),
          title: '最近活跃',
          count: recent.length,
          expanded: recentExp,
          onToggle: () => prefs.setRecentSectionExpanded(!recentExp),
        ),
      );
      if (recentExp) {
        for (final s in recent) {
          widgets.add(_buildCard(s));
        }
      }

      final remaining =
          regular.where((s) => !recentIds.contains(s.sessionId)).toList();
      if (remaining.isNotEmpty) {
        final byProject = <String, List<Session>>{};
        final labels = <String, String>{};
        for (final s in remaining) {
          final key = _effectiveProjectKey(s);
          final groupKey = key.isNotEmpty ? key : '__ungrouped__';
          byProject.putIfAbsent(groupKey, () => []).add(s);
          labels.putIfAbsent(groupKey, () => _effectiveProjectLabel(s));
        }
        widgets.add(const SizedBox(height: 6));
        for (final entry in byProject.entries) {
          final expanded =
              prefs.isProjectExpanded(entry.key, defaultExpanded: false);
          widgets.add(
            _CollapsibleSubHeader(
              key: Key('project_header_${entry.key}'),
              title: labels[entry.key] ?? '独立会话',
              count: entry.value.length,
              expanded: expanded,
              onToggle: () => prefs.setProjectExpanded(entry.key, !expanded),
            ),
          );
          if (expanded) {
            for (final s in entry.value) {
              widgets.add(_buildCard(s));
            }
          }
        }
      }
    }

    if (background.isNotEmpty) {
      final exp = prefs.backgroundSectionExpanded;
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_background'),
          title: '⚙ 后台 / 自动化',
          count: background.length,
          expanded: exp,
          muted: true,
          onToggle: () => prefs.setBackgroundSectionExpanded(!exp),
          trailingLabel: '查看全部 ›',
          onTrailingTap: () {
            Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => AutomationsPage(scope: widget.scope),
              ),
            );
          },
        ),
      );
      if (exp) {
        for (final s in background) {
          widgets.add(_buildCard(s));
        }
      }
    }

    if (readonly.isNotEmpty) {
      final exp = prefs.readonlySectionExpanded;
      widgets.add(
        _CollapsibleSubHeader(
          key: const Key('section_header_readonly'),
          title: '👁 只读历史',
          count: readonly.length,
          expanded: exp,
          muted: true,
          onToggle: () => prefs.setReadonlySectionExpanded(!exp),
        ),
      );
      if (exp) {
        for (final s in readonly) {
          widgets.add(_buildCard(s));
        }
      }
    }

    return widgets;
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        widget.scope.sessions,
        widget.scope.connection,
        widget.scope.preferences,
        widget.scope.queues,
      ]),
      builder: (context, _) {
        final conn = widget.scope.connection;
        final prefs = widget.scope.preferences;
        final sessStore = widget.scope.sessions;
        final statusMeta = connectionStatusMeta(conn.status);
        final allSessions = sessStore.sortedSessions;
        final visible = _applySearch(allSessions);
        final agents = conn.hostInfo?.agents ?? const <AgentInfo>[];

        return Scaffold(
          appBar: AppBar(
            titleSpacing: 16,
            title: InkWell(
              key: const Key('header_connection_status'),
              borderRadius: BorderRadius.circular(8),
              onTap: widget.onOpenPairing,
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 4, horizontal: 2),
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
                  _searchOpen ? Icons.search_off_rounded : Icons.search_rounded,
                  size: 21,
                ),
              ),
              IconButton(
                key: const Key('open_usage_stats_button'),
                tooltip: '用量统计',
                onPressed: () {
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => UsageStatsPage(scope: widget.scope),
                    ),
                  );
                },
                icon: const Icon(Icons.bar_chart_rounded, size: 21),
              ),
              IconButton(
                key: const Key('create_session_button'),
                tooltip: '新建会话',
                onPressed: conn.isConnected ? _showCreateSheet : null,
                icon: const Icon(Icons.add_rounded, size: 23),
              ),
            ],
          ),
          body: Column(
            children: [
              if (_searchOpen)
                Padding(
                  padding: const EdgeInsets.fromLTRB(14, 4, 14, 8),
                  child: TextField(
                    key: const Key('sessions_search_input'),
                    controller: _searchController,
                    autofocus: true,
                    onChanged: (v) => setState(() => _searchQuery = v),
                    decoration: InputDecoration(
                      hintText: '搜索标题、项目或 Agent...',
                      prefixIcon: const Icon(Icons.search_rounded, size: 18),
                      suffixIcon: _searchQuery.isNotEmpty
                          ? IconButton(
                              onPressed: () {
                                _searchController.clear();
                                setState(() => _searchQuery = '');
                              },
                              icon: const Icon(Icons.close_rounded, size: 16),
                            )
                          : null,
                      isDense: true,
                    ),
                  ),
                ),
              if (prefs.showArchivedSessions)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 7,
                  ),
                  color: ConduitColors.amber.withValues(alpha: 0.12),
                  child: Row(
                    children: [
                      const Icon(
                        Icons.archive_outlined,
                        size: 15,
                        color: ConduitColors.amber,
                      ),
                      const SizedBox(width: 6),
                      const Expanded(
                        child: Text(
                          '当前正在查看已归档会话',
                          style: TextStyle(
                            fontSize: 12,
                            color: ConduitColors.amber,
                          ),
                        ),
                      ),
                      TextButton(
                        onPressed: () {
                          prefs.setShowArchivedSessions(false);
                          sessStore.refreshSessions(includeArchived: false);
                        },
                        style: TextButton.styleFrom(
                          visualDensity: VisualDensity.compact,
                          padding: const EdgeInsets.symmetric(horizontal: 8),
                        ),
                        child: const Text('返回活跃'),
                      ),
                    ],
                  ),
                ),
              if (agents.length > 1)
                SizedBox(
                  height: 40,
                  child: ListView(
                    scrollDirection: Axis.horizontal,
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    children: [
                      Padding(
                        padding: const EdgeInsets.only(right: 6),
                        child: ChoiceChip(
                          label: const Text('全部', style: TextStyle(fontSize: 12)),
                          selected: sessStore.selectedAgentFilter == null,
                          onSelected: (_) =>
                              sessStore.setSelectedAgentFilter(null),
                        ),
                      ),
                      for (final a in agents)
                        Padding(
                          padding: const EdgeInsets.only(right: 6),
                          child: ChoiceChip(
                            label: Text(
                              a.displayName.isNotEmpty
                                  ? a.displayName
                                  : a.agentId,
                              style: const TextStyle(fontSize: 12),
                            ),
                            selected:
                                sessStore.selectedAgentFilter == a.agentId,
                            onSelected: (_) =>
                                sessStore.setSelectedAgentFilter(a.agentId),
                          ),
                        ),
                    ],
                  ),
                ),
              Expanded(
                child: RefreshIndicator(
                  onRefresh: () => sessStore.refreshSessions(),
                  child: visible.isEmpty
                      ? ListView(
                          physics: const AlwaysScrollableScrollPhysics(),
                          children: [
                            const SizedBox(height: 120),
                            Center(
                              child: Column(
                                children: [
                                  const Icon(
                                    Icons.layers_outlined,
                                    size: 40,
                                    color: ConduitColors.textMuted,
                                  ),
                                  const SizedBox(height: 10),
                                  Text(
                                    conn.activeHost == null
                                        ? '尚未配对电脑'
                                        : (_searchQuery.isNotEmpty
                                            ? '没有匹配的会话'
                                            : '暂无会话'),
                                    style: const TextStyle(
                                      fontSize: 14,
                                      color: ConduitColors.textSecondary,
                                    ),
                                  ),
                                  if (conn.activeHost == null) ...[
                                    const SizedBox(height: 12),
                                    FilledButton.tonal(
                                      onPressed: widget.onOpenPairing,
                                      child: const Text('去连接电脑'),
                                    ),
                                  ],
                                ],
                              ),
                            ),
                          ],
                        )
                      : ConduitScrollbar(
                          controller: _scrollController,
                          child: ListView(
                            controller: _scrollController,
                            physics: const AlwaysScrollableScrollPhysics(),
                            padding: const EdgeInsets.fromLTRB(14, 8, 14, 28),
                            children: prefs.groupSessionsView &&
                                    _searchQuery.isEmpty &&
                                    !prefs.showArchivedSessions
                                ? _buildGroupedWidgets(visible)
                                : [for (final s in visible) _buildCard(s)],
                          ),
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

class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.text);
  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(2, 4, 2, 8),
      child: Text(
        text,
        style: const TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w700,
          color: ConduitColors.textMuted,
        ),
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
    super.key,
    required this.session,
    required this.hasDraft,
    required this.branchCount,
    required this.onTap,
    required this.onOpenMenu,
  });

  final Session session;
  final bool hasDraft;
  final int branchCount;
  final VoidCallback onTap;
  final VoidCallback onOpenMenu;

  String _formatTokens(Int64 total) {
    final v = total.toInt();
    if (v <= 0) return '';
    if (v >= 1000000) return '${(v / 1000000).toStringAsFixed(1)}M tok';
    if (v >= 1000) return '${(v / 1000).toStringAsFixed(1)}K tok';
    return '$v tok';
  }

  String _formatAge(int ms) {
    if (ms <= 0) return '';
    final diff = DateTime.now()
        .difference(DateTime.fromMillisecondsSinceEpoch(ms));
    if (diff.inMinutes < 1) return '刚刚';
    if (diff.inMinutes < 60) return '${diff.inMinutes}m前';
    if (diff.inHours < 24) return '${diff.inHours}h前';
    return '${diff.inDays}d前';
  }

  @override
  Widget build(BuildContext context) {
    final statusMeta = sessionStatusMeta(session.activity.status);
    final modelLabel = session.hasActiveModel()
        ? (session.activeModel.displayLabel.isNotEmpty
            ? session.activeModel.displayLabel
            : session.activeModel.modelId)
        : '';
    final totalTokens =
        session.usage.inputTokens + session.usage.outputTokens;
    final tokenLabel = _formatTokens(totalTokens);
    final isReadOnly =
        session.hasCapabilities() && !session.capabilities.sendMessage;

    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Card(
        child: InkWell(
          borderRadius: BorderRadius.circular(14),
          onTap: onTap,
          onLongPress: onOpenMenu,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(14, 11, 8, 11),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        color: statusMeta.color,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 8),
                    if (session.pinned) ...[
                      const Icon(
                        Icons.push_pin_rounded,
                        size: 13,
                        color: ConduitColors.amber,
                      ),
                      const SizedBox(width: 4),
                    ],
                    Expanded(
                      child: Text(
                        session.title.isNotEmpty
                            ? session.title
                            : session.sessionId,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 14.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                    if (session.pendingApprovalCount > 0)
                      Container(
                        margin: const EdgeInsets.only(right: 4),
                        padding: const EdgeInsets.symmetric(
                          horizontal: 6,
                          vertical: 2,
                        ),
                        decoration: BoxDecoration(
                          color: ConduitColors.amber.withValues(alpha: 0.18),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: Text(
                          '待审 ${session.pendingApprovalCount}',
                          style: const TextStyle(
                            fontSize: 10.5,
                            fontWeight: FontWeight.w700,
                            color: ConduitColors.amber,
                          ),
                        ),
                      ),
                    Text(
                      _formatAge(session.updatedAtMs.toInt()),
                      style: const TextStyle(
                        fontSize: 11,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                    if (SessionManageCaps.hasAnyAction(session))
                      IconButton(
                        key: Key('session_menu_${session.sessionId}'),
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 18,
                        onPressed: onOpenMenu,
                        icon: const Icon(
                          Icons.more_vert_rounded,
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
                    Text(
                      statusMeta.label,
                      style: TextStyle(
                        fontSize: 11,
                        fontWeight: FontWeight.w600,
                        color: statusMeta.color,
                      ),
                    ),
                    if (session.agentId.isNotEmpty)
                      Text(
                        '· ${session.agentId}',
                        style: const TextStyle(
                          fontSize: 11,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    if (modelLabel.isNotEmpty)
                      _MetaPill(modelLabel, ConduitColors.cyan),
                    if (tokenLabel.isNotEmpty)
                      _MetaPill(tokenLabel, ConduitColors.textSecondary),
                    if (hasDraft) _MetaPill('草稿', ConduitColors.amber),
                    if (branchCount > 0)
                      _MetaPill('🔀 $branchCount', ConduitColors.violet),
                    if (isReadOnly) _MetaPill('只读', ConduitColors.textMuted),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _MetaPill extends StatelessWidget {
  const _MetaPill(this.label, this.color);

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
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
