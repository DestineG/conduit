import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../../widgets/conduit_snackbar.dart';

import 'account_quota_strip.dart';
import 'account_presentation.dart';

class ComputeQuotaTab extends StatefulWidget {
  const ComputeQuotaTab({
    super.key,
    required this.scope,
    required this.onUsage,
  });

  final void Function(String, String) onUsage;
  final ConduitAppScope scope;

  @override
  State<ComputeQuotaTab> createState() => _ComputeQuotaTabState();
}

class _ComputeQuotaTabState extends State<ComputeQuotaTab> {
  final Set<String> _refreshingIds = {};

  String _title(AccountRow account) => accountEffectiveTitle(
    account,
    sameAgentCount: widget.scope.accounts
        .accountsForAgent(account.agentId)
        .length,
    agentName: agentDisplayName(
      account.agentId,
      agents: widget.scope.agents.allAgents,
    ),
  );

  Future<void> _refreshQuota(AccountRow account) async {
    if (_refreshingIds.contains(account.accountId)) return;
    setState(() => _refreshingIds.add(account.accountId));
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.refreshAccountQuota(account.accountId);
      if (mounted) {
        showConduitSnackBar(messenger, '已刷新「${_title(account)}」配额');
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
        showConduitSnackBar(messenger, '已将「${_title(account)}」设为新建默认');
      }
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '设置默认失败: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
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

                  widget.scope.accounts.accountsForAgent(agentId),
                ),
                const SizedBox(height: 16),
              ],
            ],
          ),
        );
      },
    );
  }

  Widget _buildAgentSection(
    BuildContext context,
    String agentId,
    List<AccountRow> list,
  ) {
    final title = agentDisplayName(
      agentId,
      agents: widget.scope.agents.allAgents,
    );
    final multi = isMultiSlotAgent(agentId, list);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (multi || list.isEmpty)
          Row(
            children: [
              Expanded(
                child: Text(
                  multi ? '$title（${list.length} 个配置）' : title,
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
              ),
              if (multi)
                TextButton(
                  onPressed: () async {
                    for (final acc in list) {
                      if (!mounted) return;
                      await _refreshQuota(acc);
                    }
                  },
                  child: const Text('刷新全部'),
                ),
            ],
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
                multiple: multi,
                title: multi
                    ? accountEffectiveTitle(
                        acc,
                        sameAgentCount: list.length,
                        agentName: title,
                      )
                    : title,
                onUsage: () =>
                    widget.onUsage(agentId, multi ? acc.accountId : ""),
                isRefreshing: _refreshingIds.contains(acc.accountId),
                onRefreshQuota: () => _refreshQuota(acc),
                onSetDefault: () => _setDefault(acc),
              ),
            ),
        if (multi)
          Text(
            '新增配置、登录或修改别名请在电脑端操作',
            style: TextStyle(fontSize: 11, color: context.palette.textMuted),
          ),
      ],
    );
  }
}

class _AccountCard extends StatelessWidget {
  const _AccountCard({
    required this.account,
    required this.multiple,
    required this.title,
    required this.onUsage,
    required this.isRefreshing,
    required this.onRefreshQuota,
    required this.onSetDefault,
  });

  final AccountRow account;
  final bool multiple;
  final String title;
  final VoidCallback onUsage;
  final bool isRefreshing;
  final VoidCallback onRefreshQuota;
  final VoidCallback onSetDefault;

  @override
  Widget build(BuildContext context) {
    final isHostManaged = account.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED;
    final p = context.palette;
    Widget pill(String label) => Container(
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
      decoration: BoxDecoration(
        color: p.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          color: p.textSecondary,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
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
        border: Border.all(color: p.border),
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
                  title,
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: context.palette.textPrimary,
                  ),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              Text(
                stateInfo.label,
                style: TextStyle(fontSize: 11, color: stateInfo.color),
              ),
            ],
          ),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (multiple && account.isDefault) pill('默认'),
              if (account.plan.isNotEmpty &&
                  account.plan.trim().toLowerCase() != 'host_managed')
                pill(account.plan),
              if (isHostManaged) pill('跟随桌面端'),
              if (account.identityHint.trim().isNotEmpty &&
                  account.identityHint.trim() != title)
                Text(
                  account.identityHint,
                  style: TextStyle(fontSize: 12, color: p.textSecondary),
                ),
            ],
          ),
          if (!isHostManaged && account.stateReason.isNotEmpty) ...[
            const SizedBox(height: 5),
            Text(
              account.stateReason,
              style: TextStyle(fontSize: 11.5, color: context.palette.amber),
            ),
          ],
          if (officialQuotas.isNotEmpty || localQuotas.isNotEmpty) ...[
            const SizedBox(height: 8),
            AccountQuotaStrip(
              officialWindows: officialQuotas,
              localWindows: localQuotas,
            ),
          ],
          Text(
            [
              if (account.stale) '快照已过期',
              if (!account.stale || account.asOfMs.toInt() > 0)
                quotaUpdated(account.asOfMs.toInt()),
            ].join(' · '),
            style: TextStyle(fontSize: 11, color: p.textMuted),
          ),
          Wrap(
            children: [
              if (multiple && !account.isDefault)
                TextButton(
                  onPressed: isAccountSwitchEligible(account)
                      ? onSetDefault
                      : null,
                  child: const Text('设为默认'),
                ),
              TextButton.icon(
                style: TextButton.styleFrom(
                  minimumSize: const Size(48, 48),
                  foregroundColor: p.textSecondary,
                  padding: const EdgeInsets.symmetric(horizontal: 6),
                ),
                onPressed: isRefreshing ? null : onRefreshQuota,
                icon: isRefreshing
                    ? SizedBox.square(
                        dimension: 14,
                        child: CircularProgressIndicator(
                          strokeWidth: 1.8,
                          color: p.textMuted,
                        ),
                      )
                    : const Icon(Icons.refresh_rounded, size: 16),
                label: const Text('刷新'),
              ),
              TextButton(onPressed: onUsage, child: const Text('查看用量 →')),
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
