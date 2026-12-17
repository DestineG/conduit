import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../accounts/accounts_page.dart';
import '../session_detail/session_detail_page.dart';
import 'create_session_sheet.dart';
import 'directory_sections.dart';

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

class _SessionsPageState extends State<SessionsPage> with DirectorySections {
  @override
  final TextEditingController searchCtrl = TextEditingController();
  @override
  bool searchOpen = false;

  @override
  void dispose() {
    searchCtrl.dispose();
    super.dispose();
  }

  @override
  void openSession(String sessionId) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        settings: sessionRouteSettings(widget.scope, sessionId),
        builder: (_) =>
            SessionDetailPage(scope: widget.scope, sessionId: sessionId),
      ),
    );
  }

  @override
  Future<void> openCreateSheet() async {
    final createdId = await showCreateSessionSheet(
      context: context,
      scope: widget.scope,
    );
    if (createdId != null && createdId.isNotEmpty && mounted) {
      openSession(createdId);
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
            title: searchOpen
                ? TextField(
                    key: const Key('sessions_search_field'),
                    controller: searchCtrl,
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
                tooltip: searchOpen ? '关闭搜索' : '搜索会话',
                icon: Icon(
                  searchOpen ? Icons.close_rounded : Icons.search_rounded,
                  size: 21,
                ),
                onPressed: () {
                  setState(() {
                    searchOpen = !searchOpen;
                    if (!searchOpen) searchCtrl.clear();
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
                key: const Key('create_session_button'),
                tooltip: '新建会话',
                icon: const Icon(Icons.add_rounded, size: 24),
                onPressed: link.isConnected ? openCreateSheet : null,
              ),
            ],
          ),
          body: Column(
            children: [
              if (link.isUpgradeRequired && link.error != null)
                UpgradeBanner(message: link.error!),
              if (agents.length > 1)
                FilterPillStrip(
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
                FilterPillStrip(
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
                  child: buildBody(context, link, dir, showAccountBar),
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

class FilterPillStrip extends StatelessWidget {
  const FilterPillStrip({super.key, required this.children});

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

class UpgradeBanner extends StatelessWidget {
  const UpgradeBanner({super.key, required this.message});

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

class ArchivedBanner extends StatelessWidget {
  const ArchivedBanner({super.key, required this.onExit});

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
              style: TextStyle(
                fontSize: 12.5,
                color: ConduitColors.textSecondary,
              ),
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
