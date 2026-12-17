import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../../widgets/conduit_snackbar.dart';
import '../usage/usage_stats_page.dart';

import 'account_quota_strip.dart';
export 'account_quota_strip.dart';

class AccountsPage extends StatefulWidget {
  const AccountsPage({super.key, required this.scope});

  final ConduitAppScope scope;

  @override
  State<AccountsPage> createState() => _AccountsPageState();
}

class _AccountsPageState extends State<AccountsPage> {
  final Set<String> _refreshingIds = {};

  Future<void> _refreshQuota(AccountRow account) async {
    if (_refreshingIds.contains(account.accountId)) return;
    setState(() => _refreshingIds.add(account.accountId));
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.refreshAccountQuota(account.accountId);
      if (mounted) {
        showConduitSnackBar(messenger, '已刷新「${account.label}」配额');
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(messenger, '刷新失败: $e');
      }
    } finally {
      if (mounted) setState(() => _refreshingIds.remove(account.accountId));
    }
  }

  Future<void> _setDefault(AccountRow account) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.setAgentDefaultAccount(
        agentId: account.agentId,
        accountId: account.accountId,
      );
      if (mounted) {
        showConduitSnackBar(messenger, '已将「${account.label}」设为新建默认');
      }
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '设置默认失败: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('算力账号中心'),
        actions: [
          IconButton(
            key: const Key('open_usage_stats_button'),
            tooltip: '用量统计',
            icon: const Icon(Icons.bar_chart_rounded),
            onPressed: () => Navigator.push(
              context,
              MaterialPageRoute<void>(
                builder: (_) => UsageStatsPage(scope: widget.scope),
              ),
            ),
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: Listenable.merge([
          widget.scope.accounts,
          widget.scope.agents,
        ]),
        builder: (context, _) {
          final agents = widget.scope.agents.allAgents;
          final accounts = widget.scope.accounts.allAccounts;

          if (agents.isEmpty && accounts.isEmpty) {
            return Center(
              child: Text(
                '连接主机后将自动同步算力账号池',
                style: TextStyle(color: context.palette.textSecondary),
              ),
            );
          }

          final agentIds = <String>{
            for (final a in agents) a.agentId,
            for (final acc in accounts) acc.agentId,
          }.toList();

          return ConduitScrollbar(
            child: ListView(
              padding: const EdgeInsets.fromLTRB(14, 12, 14, 28),
              children: [
                for (final agentId in agentIds) ...[
                  _buildAgentSection(
                    context,
                    agentId,
                    widget.scope.agents.agentById(agentId),
                    widget.scope.accounts.accountsForAgent(agentId),
                  ),
                  const SizedBox(height: 16),
                ],
              ],
            ),
          );
        },
      ),
    );
  }

  Widget _buildAgentSection(
    BuildContext context,
    String agentId,
    AgentRow? agent,
    List<AccountRow> list,
  ) {
    final title = agent != null && agent.displayName.isNotEmpty
        ? agent.displayName
        : agentId;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 8, left: 2, right: 2),
          child: Row(
            children: [
              Text(
                title,
                style: TextStyle(
                  fontSize: 13.5,
                  fontWeight: FontWeight.w700,
                  color: context.palette.textPrimary,
                ),
              ),
              const SizedBox(width: 8),
              Text(
                '${list.length} 个账号',
                style: TextStyle(
                  fontSize: 11.5,
                  color: context.palette.textMuted,
                ),
              ),
            ],
          ),
        ),
        if (list.isEmpty)
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: context.palette.surface,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: context.palette.border),
            ),
            child: Text(
              '请在电脑端添加或登录账号',
              style: TextStyle(
                fontSize: 12.5,
                color: context.palette.textMuted,
              ),
            ),
          )
        else
          for (final acc in list)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _AccountCard(
                account: acc,
                isRefreshing: _refreshingIds.contains(acc.accountId),
                onRefreshQuota: () => _refreshQuota(acc),
                onSetDefault: () => _setDefault(acc),
              ),
            ),
      ],
    );
  }
}

class _AccountCard extends StatelessWidget {
  const _AccountCard({
    required this.account,
    required this.isRefreshing,
    required this.onRefreshQuota,
    required this.onSetDefault,
  });

  final AccountRow account;
  final bool isRefreshing;
  final VoidCallback onRefreshQuota;
  final VoidCallback onSetDefault;

  @override
  Widget build(BuildContext context) {
    final isHostManaged = account.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED;
    final stateInfo = _accountStateMeta(context, account.state);
    final officialQuotas = account.quotaWindows
        .where(
          (w) =>
              w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
              (w.hasOfficialQuota || w.disabled),
        )
        .toList();
    final localQuotas = account.quotaWindows
        .where((w) => w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY)
        .toList();
    return Container(
      key: Key('account_card_${account.accountId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: context.palette.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(
          color: account.isDefault
              ? context.palette.accent.withValues(alpha: 0.45)
              : context.palette.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 8,
                height: 8,
                decoration: BoxDecoration(
                  color: stateInfo.color,
                  shape: BoxShape.circle,
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  account.label.isNotEmpty ? account.label : account.accountId,
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: context.palette.textPrimary,
                  ),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (account.isDefault) ...[
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: context.palette.accent.withValues(alpha: 0.16),
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Text(
                    '默认',
                    style: TextStyle(
                      fontSize: 10.5,
                      fontWeight: FontWeight.w700,
                      color: context.palette.accent,
                    ),
                  ),
                ),
                const SizedBox(width: 6),
              ],
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                decoration: BoxDecoration(
                  color: stateInfo.color.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(6),
                ),
                child: Text(
                  stateInfo.label,
                  style: TextStyle(
                    fontSize: 10.5,
                    fontWeight: FontWeight.w600,
                    color: stateInfo.color,
                  ),
                ),
              ),
            ],
          ),
          if (account.identityHint.isNotEmpty ||
              account.plan.isNotEmpty ||
              account.baseUrl.isNotEmpty ||
              isHostManaged) ...[
            const SizedBox(height: 5),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                if (account.identityHint.isNotEmpty)
                  Text(
                    account.identityHint,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: context.palette.textSecondary,
                    ),
                  ),
                if (account.plan.isNotEmpty)
                  Text(
                    account.plan,
                    style: TextStyle(
                      fontSize: 11.5,
                      color: context.palette.cyan,
                    ),
                  ),
                if (account.baseUrl.isNotEmpty)
                  Text(
                    account.baseUrl,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11,
                      color: context.palette.textMuted,
                    ),
                  ),
                if (isHostManaged)
                  Text(
                    '跟随桌面端全局登录（只读）',
                    style: TextStyle(
                      fontSize: 11.5,
                      color: context.palette.textMuted,
                    ),
                  ),
              ],
            ),
          ],
          if (account.stateReason.isNotEmpty) ...[
            const SizedBox(height: 5),
            Text(
              account.stateReason,
              style: TextStyle(fontSize: 11.5, color: context.palette.amber),
            ),
          ],
          if (officialQuotas.isNotEmpty) ...[
            const SizedBox(height: 10),
            AccountQuotaStrip(
              officialWindows: officialQuotas,
              localWindows: const [],
              asOfMs: account.asOfMs.toInt(),
              stale: account.stale,
            ),
          ] else if (localQuotas.isNotEmpty) ...[
            const SizedBox(height: 10),
            AccountQuotaStrip(
              officialWindows: const [],
              localWindows: localQuotas,
              asOfMs: account.asOfMs.toInt(),
              stale: account.stale,
            ),
          ],
          const SizedBox(height: 10),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              OutlinedButton.icon(
                onPressed: isRefreshing ? null : onRefreshQuota,
                icon: isRefreshing
                    ? const SizedBox(
                        width: 12,
                        height: 12,
                        child: CircularProgressIndicator(strokeWidth: 1.8),
                      )
                    : const Icon(Icons.refresh_rounded, size: 14),
                label: const Text('刷新配额', style: TextStyle(fontSize: 12)),
                style: OutlinedButton.styleFrom(
                  visualDensity: VisualDensity.compact,
                  padding: const EdgeInsets.symmetric(horizontal: 10),
                ),
              ),
              if (!account.isDefault &&
                  account.state != AccountState.ACCOUNT_STATE_DISABLED)
                OutlinedButton(
                  onPressed: onSetDefault,
                  style: OutlinedButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                  ),
                  child: const Text('设为新建默认', style: TextStyle(fontSize: 12)),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

({String label, Color color}) _accountStateMeta(
  BuildContext context,
  AccountState state,
) {
  switch (state) {
    case AccountState.ACCOUNT_STATE_READY:
      return (label: '就绪', color: context.palette.emerald);
    case AccountState.ACCOUNT_STATE_LOGGING_IN:
      return (label: '登录中', color: context.palette.cyan);
    case AccountState.ACCOUNT_STATE_QUOTA_EXHAUSTED:
      return (label: '额度耗尽', color: context.palette.amber);
    case AccountState.ACCOUNT_STATE_LOGGED_OUT:
      return (label: '未登录', color: context.palette.textMuted);
    case AccountState.ACCOUNT_STATE_EXPIRED:
      return (label: '凭证过期', color: context.palette.rose);
    case AccountState.ACCOUNT_STATE_ERROR:
      return (label: '异常', color: context.palette.rose);
    case AccountState.ACCOUNT_STATE_DISABLED:
      return (label: '已停用', color: context.palette.textMuted);
    default:
      return (label: '未知', color: context.palette.textMuted);
  }
}
