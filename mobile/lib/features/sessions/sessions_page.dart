import '../accounts/account_presentation.dart';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../../widgets/conduit_sheet.dart';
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

  Future<void> _pickAccount(
    Map<String, List<AccountRow>> groups,
    Map<String, String> labels,
  ) async {
    final dir = widget.scope.directory;
    final agent = dir.selectedAgentFilter;
    final choice = await showModalBottomSheet<String>(
      context: context,
      builder: (ctx) => ConduitSheetFrame(
        child: ListView(
          shrinkWrap: true,
          children: [
            ListTile(
              title: const Text('全部账号'),
              selected: dir.selectedAccountFilter == null,
              onTap: () => Navigator.pop(ctx, ''),
            ),
            for (final group in groups.entries) ...[
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
                child: Text(
                  labels[group.key] ?? group.key,
                  style: TextStyle(color: ctx.palette.textMuted, fontSize: 12),
                ),
              ),
              for (final acc in group.value)
                ListTile(
                  selected: acc.accountId == dir.selectedAccountFilter,
                  title: Text(
                    accountEffectiveTitle(
                      acc,
                      sameAgentCount: groups[acc.agentId]!.length,
                    ),
                  ),
                  onTap: () => Navigator.pop(ctx, acc.accountId),
                ),
            ],
          ],
        ),
      ),
    );
    if (mounted && choice != null && agent == dir.selectedAgentFilter) {
      dir.setAccountFilter(choice);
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
        final labels = {
          for (final a in agents)
            a.agentId: agentDisplayName(a.agentId, agents: agents),
        };
        final statusMeta = connectionStatusMeta(link.status, context.palette);

        final selectedAgent = dir.selectedAgentFilter;
        final accountOptions = selectedAgent != null
            ? widget.scope.accounts.accountsForAgent(selectedAgent)
            : widget.scope.accounts.allAccounts;
        final groups = <String, List<AccountRow>>{};
        for (final acc in accountOptions) {
          (groups[acc.agentId] ??= []).add(acc);
        }
        final showAccountBar =
            selectedAgent != null &&
            isMultiSlotAgent(selectedAgent, accountOptions);
        final selected = accountOptions
            .where((a) => a.accountId == dir.selectedAccountFilter)
            .firstOrNull;
        if (dir.selectedAccountFilter != null &&
            (!showAccountBar || selected == null)) {
          final invalid = dir.selectedAccountFilter;
          WidgetsBinding.instance.addPostFrameCallback((_) {
            if (mounted && dir.selectedAccountFilter == invalid) {
              dir.setAccountFilter(null);
            }
          });
        }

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
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      alignment: Alignment.centerLeft,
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
                          if (link.isConnected)
                            _TransportPill(
                              relay:
                                  link.activeEndpointKind ==
                                  EndpointKind.ENDPOINT_KIND_RELAY,
                            )
                          else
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
                tooltip: '算力与用量',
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
              if (dir.loadError != null)
                ListTile(
                  title: Text(
                    dir.loadError!,
                    style: const TextStyle(fontSize: 13),
                  ),
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (dir.showArchived)
                        TextButton(
                          onPressed: () => dir.setShowArchived(false),
                          child: const Text('关闭归档筛选'),
                        ),
                      if (!link.directoryTooLarge)
                        IconButton(
                          tooltip: '关闭提示',
                          icon: const Icon(Icons.close),
                          onPressed: () => dir.setLoadError(null),
                        ),
                    ],
                  ),
                ),
              if (link.isUpgradeRequired && link.error != null)
                UpgradeBanner(message: link.error!),
              if (agents.length > 1 ||
                  showAccountBar ||
                  agents.any(
                    (a) => isMultiSlotAgent(a.agentId, accountOptions),
                  ))
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 4, 16, 6),
                  child: Row(
                    children: [
                      Expanded(
                        child: ConduitSegmentedControl<String>(
                          scroll: true,
                          options: {'': '全部', ...labels},
                          value: selectedAgent ?? '',
                          badges: dir.attentionCountByAgent,
                          onChanged: (v) {
                            dir.setAgentFilter(v);
                            widget.scope.prefs.setLastAgentFilter(v);
                          },
                        ),
                      ),
                      if (showAccountBar) ...[
                        const SizedBox(width: 8),
                        ConstrainedBox(
                          constraints: const BoxConstraints(
                            maxWidth: 104,
                            maxHeight: 40,
                          ),
                          child: TextButton(
                            key: const Key('account_filter_chip'),
                            style: TextButton.styleFrom(
                              backgroundColor: context.palette.surfaceElevated,
                              foregroundColor: selected == null
                                  ? context.palette.textSecondary
                                  : context.palette.accent,
                              shape: RoundedRectangleBorder(
                                borderRadius: BorderRadius.circular(10),
                                side: BorderSide(color: context.palette.border),
                              ),
                            ),
                            onPressed: () => _pickAccount(groups, labels),
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Flexible(
                                  child: Text(
                                    selected == null
                                        ? '配置'
                                        : accountEffectiveTitle(
                                            selected,
                                            sameAgentCount:
                                                accountOptions.length,
                                          ),
                                    overflow: TextOverflow.ellipsis,
                                    maxLines: 1,
                                  ),
                                ),
                                const Icon(Icons.arrow_drop_down, size: 16),
                              ],
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              Expanded(
                child: RefreshIndicator(
                  color: context.palette.cyan,
                  onRefresh: () async {
                    if (link.isConnected) {
                      await widget.scope.refreshDirectory();
                    } else if (link.activeHost != null) {
                      await link.connectToHost(link.activeHost!);
                    }
                  },
                  child: buildBody(context, link, dir, (row) {
                    final slots = widget.scope.accounts.accountsForAgent(
                      row.agentId,
                    );
                    if (!isMultiSlotAgent(row.agentId, slots)) return '';
                    final acc = slots
                        .where((a) => a.accountId == row.accountId)
                        .firstOrNull;
                    if (acc != null) {
                      return accountEffectiveTitle(
                        acc,
                        sameAgentCount: slots.length,
                      );
                    }
                    return isPlaceholderAccountLabel(row.accountLabel)
                        ? ''
                        : row.accountLabel.trim();
                  }),
                ),
              ),
            ],
          ),
        );
      },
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
      color: context.palette.amber.withValues(alpha: 0.16),
      child: Row(
        children: [
          Icon(
            Icons.system_update_rounded,
            size: 18,
            color: context.palette.amber,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: TextStyle(
                fontSize: 12.5,
                color: context.palette.amber,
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
        color: context.palette.surfaceElevated,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: context.palette.border),
      ),
      child: Row(
        children: [
          Icon(
            Icons.archive_outlined,
            size: 16,
            color: context.palette.textSecondary,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              '正在浏览已归档会话',
              style: TextStyle(
                fontSize: 12.5,
                color: context.palette.textSecondary,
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
  BuildContext context,
  SessionPhase phase,
  int attentionFlags,
) {
  switch (phase) {
    case SessionPhase.SESSION_PHASE_BLOCKED:
      return (label: '已阻塞', color: context.palette.rose);
    case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
      return (label: '待审批', color: context.palette.amber);
    case SessionPhase.SESSION_PHASE_WAITING_INPUT:
      return (label: '待回复', color: context.palette.amber);
    case SessionPhase.SESSION_PHASE_STARTING:
      return (label: '启动中', color: context.palette.cyan);
    case SessionPhase.SESSION_PHASE_RUNNING:
    case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
      return (label: '运行中', color: context.palette.cyan);
    case SessionPhase.SESSION_PHASE_CANCELLING:
      return (label: '正在停止…', color: context.palette.amber);
    case SessionPhase.SESSION_PHASE_UNKNOWN:
      return (label: '未同步', color: context.palette.textMuted);
    case SessionPhase.SESSION_PHASE_IDLE:
    default:
      if ((attentionFlags & AttentionFlag.ATTENTION_FLAG_ERROR.value) != 0) {
        return (label: '异常', color: context.palette.rose);
      }
      return (label: '空闲', color: context.palette.emerald);
  }
}

class _TransportPill extends StatelessWidget {
  const _TransportPill({required this.relay});
  final bool relay;

  @override
  Widget build(BuildContext context) {
    final tint = relay ? context.palette.cyan : context.palette.emerald;
    return Container(
      decoration: BoxDecoration(
        color: tint.withValues(alpha: .11),
        borderRadius: BorderRadius.circular(16),
      ),
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            relay ? Icons.cloud_outlined : Icons.lan_outlined,
            size: 14,
            color: tint,
          ),
          const SizedBox(width: 4),
          Text(
            relay ? '云端中继' : '局域网直连',
            style: TextStyle(
              fontSize: 11.5,
              fontWeight: FontWeight.w600,
              color: tint,
            ),
          ),
        ],
      ),
    );
  }
}
