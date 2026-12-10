import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../../widgets/conduit_snackbar.dart';
import 'add_account_sheet.dart';

/// P3 Compute Account Pool page: lists all accounts grouped by Agent with
/// 5h/7d official or local-telemetry quota bars, default account switching,
/// quota refresh, edit/delete, and capability-driven Add Account wizard.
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

  Future<void> _editAccount(AccountRow account) async {
    final labelCtrl = TextEditingController(text: account.label);
    final apiKeyCtrl = TextEditingController();
    final baseUrlCtrl = TextEditingController(text: account.baseUrl);
    var disabled = account.state == AccountState.ACCOUNT_STATE_DISABLED;

    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      backgroundColor: ConduitColors.surface,
      barrierColor: Colors.black.withValues(alpha: 0.65),
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setModalState) => SafeArea(
          top: false,
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              16,
              14,
              16,
              MediaQuery.of(ctx).viewInsets.bottom + 16,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '编辑账号 · ${account.label}',
                  style: const TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: labelCtrl,
                  decoration: const InputDecoration(labelText: '账号备注名'),
                ),
                if (account.kind == AccountKind.ACCOUNT_KIND_API_KEY) ...[
                  const SizedBox(height: 10),
                  TextField(
                    controller: apiKeyCtrl,
                    obscureText: true,
                    decoration: const InputDecoration(
                      labelText: '新 API Key（留空保持不变）',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: baseUrlCtrl,
                    decoration: const InputDecoration(
                      labelText: '自定义 Base URL（可选）',
                    ),
                  ),
                ],
                const SizedBox(height: 8),
                SwitchListTile.adaptive(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('停用该账号', style: TextStyle(fontSize: 14)),
                  value: disabled,
                  onChanged: (v) => setModalState(() => disabled = v),
                ),
                const SizedBox(height: 10),
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.of(ctx).pop(true),
                    child: const Text('保存修改'),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
    if (saved != true || !mounted) {
      labelCtrl.dispose();
      apiKeyCtrl.dispose();
      baseUrlCtrl.dispose();
      return;
    }
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.updateAccount(
        accountId: account.accountId,
        label: labelCtrl.text.trim().isNotEmpty ? labelCtrl.text.trim() : null,
        apiKey:
            apiKeyCtrl.text.trim().isNotEmpty ? apiKeyCtrl.text.trim() : null,
        baseUrl: account.kind == AccountKind.ACCOUNT_KIND_API_KEY
            ? baseUrlCtrl.text.trim()
            : null,
        disabled: disabled,
      );
      if (mounted) showConduitSnackBar(messenger, '账号信息已更新');
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '更新失败: $e');
    } finally {
      labelCtrl.dispose();
      apiKeyCtrl.dispose();
      baseUrlCtrl.dispose();
    }
  }

  Future<void> _deleteAccount(AccountRow account) async {
    final confirm = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: ConduitColors.surface,
        title: const Text('删除算力账号', style: TextStyle(fontSize: 16)),
        content: Text(
          '确认移除「${account.label}」？已有历史会话记录仍会保留，后续轮次可切换至其他账号继续。',
          style: const TextStyle(
            fontSize: 13.5,
            color: ConduitColors.textSecondary,
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('取消'),
          ),
          FilledButton(
            style: FilledButton.styleFrom(backgroundColor: ConduitColors.rose),
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('确认删除'),
          ),
        ],
      ),
    );
    if (confirm != true || !mounted) return;
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.removeAccount(account.accountId);
      if (mounted) showConduitSnackBar(messenger, '已删除「${account.label}」');
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '删除失败: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('算力账号中心'),
        actions: [
          IconButton(
            key: const Key('accounts_add_button'),
            tooltip: '添加账号',
            icon: const Icon(Icons.add_rounded, size: 24),
            onPressed: () => showAddAccountSheet(
              context: context,
              scope: widget.scope,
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
            return const Center(
              child: Text(
                '连接主机后将自动同步算力账号池',
                style: TextStyle(color: ConduitColors.textSecondary),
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
    final caps = agent?.hasDefaultCapabilities() == true
        ? agent!.defaultCapabilities
        : null;
    final canAdd = caps != null &&
        (caps.oauthHomeProfile || caps.apiKeyProfile || caps.deviceCodeLogin);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 8, left: 2, right: 2),
          child: Row(
            children: [
              Text(
                title,
                style: const TextStyle(
                  fontSize: 13.5,
                  fontWeight: FontWeight.w700,
                  color: ConduitColors.textPrimary,
                ),
              ),
              const SizedBox(width: 8),
              Text(
                '${list.length} 个账号',
                style: const TextStyle(
                  fontSize: 11.5,
                  color: ConduitColors.textMuted,
                ),
              ),
              const Spacer(),
              if (canAdd)
                TextButton.icon(
                  onPressed: () => showAddAccountSheet(
                    context: context,
                    scope: widget.scope,
                    initialAgentId: agentId,
                  ),
                  icon: const Icon(Icons.add_rounded, size: 15),
                  label: const Text('添加', style: TextStyle(fontSize: 12)),
                  style: TextButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                    foregroundColor: ConduitColors.cyan,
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
              color: ConduitColors.surface,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: ConduitColors.border),
            ),
            child: const Text(
              '暂无已配置账号',
              style: TextStyle(fontSize: 12.5, color: ConduitColors.textMuted),
            ),
          )
        else
          for (final acc in list)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: _AccountCard(
                account: acc,
                caps: caps,
                isRefreshing: _refreshingIds.contains(acc.accountId),
                onRefreshQuota: () => _refreshQuota(acc),
                onSetDefault: () => _setDefault(acc),
                onLogin: () => showDeviceCodeLoginDialog(
                  context: context,
                  scope: widget.scope,
                  account: acc,
                ),
                onEdit: () => _editAccount(acc),
                onDelete: () => _deleteAccount(acc),
              ),
            ),
      ],
    );
  }
}

class _AccountCard extends StatelessWidget {
  const _AccountCard({
    required this.account,
    required this.caps,
    required this.isRefreshing,
    required this.onRefreshQuota,
    required this.onSetDefault,
    required this.onLogin,
    required this.onEdit,
    required this.onDelete,
  });

  final AccountRow account;
  final Capabilities? caps;
  final bool isRefreshing;
  final VoidCallback onRefreshQuota;
  final VoidCallback onSetDefault;
  final VoidCallback onLogin;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final isHostManaged = account.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED;
    final stateInfo = _accountStateMeta(account.state);
    final officialQuotas = account.quotaWindows
        .where(
          (w) =>
              w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
              w.hasOfficialQuota,
        )
        .toList();
    final localQuotas = account.quotaWindows
        .where((w) => w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY)
        .toList();
    final needsLogin = !isHostManaged &&
        account.kind == AccountKind.ACCOUNT_KIND_OAUTH_HOME &&
        (caps?.deviceCodeLogin == true) &&
        (account.state == AccountState.ACCOUNT_STATE_LOGGED_OUT ||
            account.state == AccountState.ACCOUNT_STATE_EXPIRED ||
            account.state == AccountState.ACCOUNT_STATE_LOGGING_IN);

    return Container(
      key: Key('account_card_${account.accountId}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(
          color: account.isDefault
              ? ConduitColors.accent.withValues(alpha: 0.45)
              : ConduitColors.border,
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
                  style: const TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.textPrimary,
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
                    color: ConduitColors.accent.withValues(alpha: 0.16),
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: const Text(
                    '默认',
                    style: TextStyle(
                      fontSize: 10.5,
                      fontWeight: FontWeight.w700,
                      color: ConduitColors.accent,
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
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                if (account.plan.isNotEmpty)
                  Text(
                    account.plan,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.cyan,
                    ),
                  ),
                if (account.baseUrl.isNotEmpty)
                  Text(
                    account.baseUrl,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11,
                      color: ConduitColors.textMuted,
                    ),
                  ),
                if (isHostManaged)
                  const Text(
                    '跟随桌面端全局登录（只读）',
                    style: TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.textMuted,
                    ),
                  ),
              ],
            ),
          ],
          if (account.stateReason.isNotEmpty) ...[
            const SizedBox(height: 5),
            Text(
              account.stateReason,
              style: const TextStyle(fontSize: 11.5, color: ConduitColors.amber),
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
              if (needsLogin)
                FilledButton.icon(
                  onPressed: onLogin,
                  icon: const Icon(Icons.login_rounded, size: 14),
                  label: const Text('设备码登录', style: TextStyle(fontSize: 12)),
                  style: FilledButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                    backgroundColor: ConduitColors.cyan,
                    foregroundColor: Colors.black,
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                  ),
                ),
              if (!isHostManaged) ...[
                IconButton(
                  tooltip: '编辑账号',
                  icon: const Icon(Icons.edit_outlined, size: 18),
                  visualDensity: VisualDensity.compact,
                  onPressed: onEdit,
                ),
                IconButton(
                  tooltip: '删除账号',
                  icon: const Icon(
                    Icons.delete_outline_rounded,
                    size: 18,
                    color: ConduitColors.rose,
                  ),
                  visualDensity: VisualDensity.compact,
                  onPressed: onDelete,
                ),
              ],
            ],
          ),
        ],
      ),
    );
  }
}

/// Reusable dual-mode quota strip for `AccountRow` (official remaining % bars
/// OR honest local-telemetry token counters with zero fabricated percentages).
class AccountQuotaStrip extends StatelessWidget {
  const AccountQuotaStrip({
    super.key,
    required this.officialWindows,
    required this.localWindows,
    this.asOfMs = 0,
    this.stale = false,
  });

  final List<QuotaWindow> officialWindows;
  final List<QuotaWindow> localWindows;
  final int asOfMs;
  final bool stale;

  @override
  Widget build(BuildContext context) {
    if (officialWindows.isNotEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              for (var i = 0; i < officialWindows.take(2).length; i++) ...[
                if (i > 0) const SizedBox(width: 8),
                Expanded(child: _buildOfficialTile(officialWindows[i])),
              ],
            ],
          ),
          if (asOfMs > 0 || stale) ...[
            const SizedBox(height: 4),
            Align(
              alignment: Alignment.centerRight,
              child: Text(
                stale ? '配额快照可能已过期 · 点刷新更新' : _formatAsOf(asOfMs),
                style: TextStyle(
                  fontSize: 10,
                  color: stale ? ConduitColors.amber : ConduitColors.textMuted,
                ),
              ),
            ),
          ],
        ],
      );
    }

    if (localWindows.isNotEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              for (var i = 0; i < localWindows.take(2).length; i++) ...[
                if (i > 0) const SizedBox(width: 8),
                Expanded(child: _buildLocalTile(localWindows[i])),
              ],
            ],
          ),
          const SizedBox(height: 4),
          const Align(
            alignment: Alignment.centerRight,
            child: Text(
              '本机统计 · 无官方余量',
              style: TextStyle(fontSize: 10, color: ConduitColors.textMuted),
            ),
          ),
        ],
      );
    }

    return const SizedBox.shrink();
  }

  Widget _buildOfficialTile(QuotaWindow w) {
    final rem = w.remainingPercent.clamp(0.0, 100.0);
    final color = rem <= 15
        ? ConduitColors.rose
        : (rem <= 35 ? ConduitColors.amber : ConduitColors.emerald);
    final shortLabel = w.windowId.isNotEmpty ? w.windowId : w.label;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 7),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                '$shortLabel 剩 ${rem.toStringAsFixed(0)}%',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  fontWeight: FontWeight.w700,
                  color: color,
                ),
              ),
              const Spacer(),
              if (w.resetAtMs > 0)
                Text(
                  _formatReset(w.resetAtMs.toInt()),
                  style: const TextStyle(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
            ],
          ),
          const SizedBox(height: 5),
          ClipRRect(
            borderRadius: BorderRadius.circular(2),
            child: LinearProgressIndicator(
              value: rem / 100.0,
              minHeight: 4,
              backgroundColor: ConduitColors.canvas,
              color: color,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildLocalTile(QuotaWindow w) {
    final shortLabel = w.windowId.isNotEmpty ? w.windowId : w.label;
    final total =
        w.inputTokens.toInt() + w.cacheReadTokens.toInt() + w.outputTokens.toInt();
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 7),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Text(
        '$shortLabel 消耗 ${_fmtTokens(total)} · ${w.calls}次',
        style: ConduitTheme.monoStyle.copyWith(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: ConduitColors.textPrimary,
        ),
        overflow: TextOverflow.ellipsis,
      ),
    );
  }

  static String _fmtTokens(int n) {
    if (n >= 1000000) return '${(n / 1000000).toStringAsFixed(2)}M';
    if (n >= 1000) return '${(n / 1000).toStringAsFixed(1)}K';
    return '$n';
  }

  static String _formatReset(int resetAtMs) {
    final diff = DateTime.fromMillisecondsSinceEpoch(resetAtMs)
        .difference(DateTime.now());
    if (diff.isNegative) return '即将重置';
    if (diff.inHours >= 24) return '${diff.inDays}d重置';
    if (diff.inHours > 0) return '${diff.inHours}h重置';
    return '${diff.inMinutes.clamp(1, 59)}m重置';
  }

  static String _formatAsOf(int asOfMs) {
    final diff = DateTime.now()
        .difference(DateTime.fromMillisecondsSinceEpoch(asOfMs));
    if (diff.inMinutes < 1) return '刚刚更新';
    if (diff.inHours < 1) return '${diff.inMinutes} 分钟前更新';
    return '${diff.inHours} 小时前更新';
  }
}

({String label, Color color}) _accountStateMeta(AccountState state) {
  switch (state) {
    case AccountState.ACCOUNT_STATE_READY:
      return (label: '就绪', color: ConduitColors.emerald);
    case AccountState.ACCOUNT_STATE_LOGGING_IN:
      return (label: '登录中', color: ConduitColors.cyan);
    case AccountState.ACCOUNT_STATE_QUOTA_EXHAUSTED:
      return (label: '额度耗尽', color: ConduitColors.amber);
    case AccountState.ACCOUNT_STATE_LOGGED_OUT:
      return (label: '未登录', color: ConduitColors.textMuted);
    case AccountState.ACCOUNT_STATE_EXPIRED:
      return (label: '凭证过期', color: ConduitColors.rose);
    case AccountState.ACCOUNT_STATE_ERROR:
      return (label: '异常', color: ConduitColors.rose);
    case AccountState.ACCOUNT_STATE_DISABLED:
      return (label: '已停用', color: ConduitColors.textMuted);
    default:
      return (label: '未知', color: ConduitColors.textMuted);
  }
}
