import 'account_health.dart';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../../widgets/conduit_sheet.dart';
import '../../widgets/conduit_snackbar.dart';
import 'account_presentation.dart';
import 'accounts_page.dart';

Future<bool> confirmSwitchAccountTarget(
  BuildContext context,
  AccountRow target, {
  required bool isBusy,
  AccountSwitchMode? fallbackMode,
  bool interrupt = false,
}) async {
  if (!isAccountSwitchEligible(target)) return false;
  final mode =
      target.switchMode == AccountSwitchMode.ACCOUNT_SWITCH_MODE_UNSPECIFIED
      ? fallbackMode
      : target.switchMode;
  final disclosure = switch (mode) {
    AccountSwitchMode.ACCOUNT_SWITCH_MODE_PORT =>
      '将尝试把会话记录复制到目标配置并在下一轮验证，不兼容时会自动降级为新建线程',
    AccountSwitchMode.ACCOUNT_SWITCH_MODE_REBIND =>
      '将在目标配置新建线程继续，可能需要手动补充上下文背景',
    AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOT => '将热切换配置',
    _ => '切换后可能需要补充背景',
  };
  final stop = isBusy && interrupt;
  return await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          scrollable: true,
          title: Text('切换至「${accountTitle(target)}」？'),
          content: Text([if (stop) '将立即停止本轮。', disclosure].join('\n')),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('取消'),
            ),
            TextButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(
                stop
                    ? '中断并切换'
                    : isBusy
                    ? '本轮结束后切换'
                    : '确认切换',
              ),
            ),
          ],
        ),
      ) ??
      false;
}

/// In-session account switcher bottom sheet showing all accounts for [agentId]
/// with live 5h/7d quota summaries and `AFTER_CURRENT` / `INTERRUPT` timing.
Future<void> showAccountSwitchSheet({
  required BuildContext context,
  required ConduitAppScope scope,
  required String sessionId,
  required String agentId,
  required String currentAccountId,
  required bool sessionBusy,
  AccountSwitchMode? switchMode,
  PendingAccountSwitch? pendingSwitch,
}) async {
  final list = scope.accounts.accountsForAgent(agentId);
  if (!isMultiSlotAgent(agentId, list)) {
    showConduitSnackBar(ScaffoldMessenger.of(context), '当前 Agent 暂无可切换账号');
    return;
  }

  await showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    barrierColor: context.palette.scrim,
    builder: (ctx) => _AccountSwitchSheetBody(
      scope: scope,
      sessionId: sessionId,
      accounts: list,
      switchMode:
          switchMode ??
          scope.agents
              .agentById(agentId)
              ?.defaultCapabilities
              .accountSwitchMode,
      currentAccountId: currentAccountId,
      sessionBusy: sessionBusy,
      pendingSwitch: pendingSwitch,
    ),
  );
}

class _AccountSwitchSheetBody extends StatefulWidget {
  const _AccountSwitchSheetBody({
    required this.scope,
    required this.sessionId,
    required this.accounts,
    this.switchMode,
    required this.currentAccountId,
    required this.sessionBusy,
    this.pendingSwitch,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final List<AccountRow> accounts;
  final AccountSwitchMode? switchMode;
  final String currentAccountId;
  final bool sessionBusy;
  final PendingAccountSwitch? pendingSwitch;

  @override
  State<_AccountSwitchSheetBody> createState() =>
      _AccountSwitchSheetBodyState();
}

class _AccountSwitchSheetBodyState extends State<_AccountSwitchSheetBody> {
  SwitchAccountMode _mode = SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT;
  bool _switching = false;

  String get agent => agentDisplayName(
    widget.accounts.first.agentId,
    agents: widget.scope.agents.allAgents,
  );
  String title(AccountRow a) => accountEffectiveTitle(
    a,
    sameAgentCount: widget.accounts.length,
    agentName: agent,
  );
  String get pending {
    final target = widget.accounts
        .where((a) => a.accountId == widget.pendingSwitch?.targetAccountId)
        .firstOrNull;
    return target == null ? agent : title(target);
  }

  Future<void> _select(AccountRow acc) async {
    if (_switching || acc.accountId == widget.currentAccountId) return;
    if (!isAccountSwitchEligible(acc)) return;
    final confirmed = await confirmSwitchAccountTarget(
      context,
      acc,
      isBusy: widget.sessionBusy,
      fallbackMode: widget.switchMode,
      interrupt: _mode == SwitchAccountMode.SWITCH_ACCOUNT_MODE_INTERRUPT,
    );
    if (!mounted || !confirmed) return;
    setState(() => _switching = true);
    final messenger = ScaffoldMessenger.of(context);
    final nav = Navigator.of(context);
    try {
      final resp = await widget.scope.commands.switchSessionAccount(
        sessionId: widget.sessionId,
        targetAccountId: acc.accountId,
        mode: widget.sessionBusy
            ? _mode
            : SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
        autoResumeQueue: true,
      );
      if (!mounted) return;
      nav.pop();
      final notice = resp.notice.isNotEmpty
          ? resp.notice
          : (resp.effectiveNextTurn
                ? '已预约下轮切换至「${title(acc)}」'
                : '已切换至「${title(acc)}」');
      showConduitSnackBar(messenger, notice);
    } catch (e) {
      if (mounted) {
        setState(() => _switching = false);
        showConduitSnackBar(messenger, '切换账号失败: $e');
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return ConduitSheetFrame(
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.of(context).size.height * 0.78,
        ),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      '切换 $agent 配置',
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
                    ),

                    TextButton(
                      onPressed: () {
                        Navigator.of(context).pop();
                        Navigator.of(context).push(
                          MaterialPageRoute<void>(
                            builder: (_) => AccountsPage(scope: widget.scope),
                          ),
                        );
                      },
                      child: const Text(
                        '算力与用量',
                        style: TextStyle(fontSize: 12.5),
                      ),
                    ),
                  ],
                ),
                if (widget.pendingSwitch != null &&
                    widget.pendingSwitch!.targetAccountId.isNotEmpty) ...[
                  Container(
                    width: double.infinity,
                    margin: const EdgeInsets.only(bottom: 10),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 7,
                    ),
                    decoration: BoxDecoration(
                      color: context.palette.cyan.withValues(alpha: 0.12),
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(
                        color: context.palette.cyan.withValues(alpha: 0.35),
                      ),
                    ),
                    child: Text(
                      '已预约：下轮将自动切换至 $pending',
                      style: TextStyle(
                        fontSize: 12,
                        color: context.palette.cyan,
                      ),
                    ),
                  ),
                ],
                if (widget.sessionBusy) ...[
                  ConduitSegmentedControl<SwitchAccountMode>(
                    value: _mode,
                    options: const {
                      SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT:
                          '本轮结束后切换',
                      SwitchAccountMode.SWITCH_ACCOUNT_MODE_INTERRUPT:
                          '中断并立即切换',
                    },
                    segmentKey: (mode) => Key(
                      mode ==
                              SwitchAccountMode
                                  .SWITCH_ACCOUNT_MODE_AFTER_CURRENT
                          ? 'switch_mode_after_current'
                          : 'switch_mode_interrupt',
                    ),
                    onChanged: _switching
                        ? null
                        : (mode) => setState(() => _mode = mode),
                  ),
                  const SizedBox(height: 10),
                ],
                ListView.separated(
                  physics: const NeverScrollableScrollPhysics(),
                  shrinkWrap: true,
                  itemCount: widget.accounts.length,
                  separatorBuilder: (_, _) => const SizedBox(height: 8),
                  itemBuilder: (_, idx) {
                    final acc = widget.accounts[idx];
                    final isCurrent = acc.accountId == widget.currentAccountId;
                    final disabled = !isAccountSwitchEligible(acc);
                    final official = acc.quotaWindows
                        .where(
                          (w) =>
                              w.source ==
                                  QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                              (w.hasOfficialQuota || w.disabled),
                        )
                        .toList();
                    final local = acc.quotaWindows
                        .where(
                          (w) =>
                              w.source ==
                              QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
                        )
                        .toList();

                    return InkWell(
                      key: Key('switch_account_option_${acc.accountId}'),
                      borderRadius: BorderRadius.circular(12),
                      onTap: (isCurrent || disabled || _switching)
                          ? null
                          : () => _select(acc),
                      child: Container(
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                          color: isCurrent
                              ? context.palette.accent.withValues(alpha: 0.1)
                              : context.palette.surfaceElevated,
                          borderRadius: BorderRadius.circular(12),
                          border: Border.all(
                            color: isCurrent
                                ? context.palette.accent.withValues(alpha: 0.5)
                                : context.palette.border,
                          ),
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    title(acc),
                                    style: TextStyle(
                                      fontSize: 14,
                                      fontWeight: FontWeight.w700,
                                      color: disabled
                                          ? context.palette.textMuted
                                          : context.palette.textPrimary,
                                    ),
                                  ),
                                ),
                                if (!isCurrent)
                                  FilledButton(
                                    style: FilledButton.styleFrom(
                                      backgroundColor: context.palette.ctaFill,
                                      foregroundColor:
                                          context.palette.ctaForeground,
                                    ),
                                    onPressed: disabled || _switching
                                        ? null
                                        : () => _select(acc),
                                    child: const Text('切换'),
                                  )
                                else
                                  Text(
                                    '当前使用',
                                    style: TextStyle(
                                      fontSize: 11,
                                      fontWeight: FontWeight.w700,
                                      color: context.palette.accent,
                                    ),
                                  ),
                              ],
                            ),
                            AccountHealth(acc),
                            if (acc.identityHint.isNotEmpty &&
                                acc.identityHint != title(acc)) ...[
                              const SizedBox(height: 2),
                              Text(
                                acc.identityHint,
                                style: ConduitTheme.monoStyle.copyWith(
                                  fontSize: 11,
                                  color: context.palette.textMuted,
                                ),
                              ),
                            ],
                            if (official.isNotEmpty || local.isNotEmpty) ...[
                              const SizedBox(height: 8),
                              AccountQuotaStrip(
                                tileColor: context.palette.surface,
                                tileBorderColor: context.palette.border,
                                officialWindows: official,
                                localWindows: local,
                                asOfMs: acc.asOfMs.toInt(),
                                stale: acc.stale,
                              ),
                            ],
                          ],
                        ),
                      ),
                    );
                  },
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
