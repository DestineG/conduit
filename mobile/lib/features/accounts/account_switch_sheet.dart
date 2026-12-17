import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import 'accounts_page.dart';

/// In-session account switcher bottom sheet showing all accounts for [agentId]
/// with live 5h/7d quota summaries and `AFTER_CURRENT` / `INTERRUPT` timing.
Future<void> showAccountSwitchSheet({
  required BuildContext context,
  required ConduitAppScope scope,
  required String sessionId,
  required String agentId,
  required String currentAccountId,
  required bool sessionBusy,
  PendingAccountSwitch? pendingSwitch,
}) async {
  final list = scope.accounts.accountsForAgent(agentId);
  if (list.isEmpty) {
    showConduitSnackBar(ScaffoldMessenger.of(context), '当前 Agent 暂无可切换账号');
    return;
  }

  await showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (ctx) => _AccountSwitchSheetBody(
      scope: scope,
      sessionId: sessionId,
      accounts: list,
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
    required this.currentAccountId,
    required this.sessionBusy,
    this.pendingSwitch,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final List<AccountRow> accounts;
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

  Future<void> _select(AccountRow acc) async {
    if (_switching || acc.accountId == widget.currentAccountId) return;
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
              ? '已预约下轮切换至「${acc.label}」'
              : '已切换至「${acc.label}」');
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
    return SafeArea(
      top: false,
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.of(context).size.height * 0.78,
        ),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Center(
                child: Container(
                  width: 36,
                  height: 4,
                  margin: const EdgeInsets.only(bottom: 12),
                  decoration: BoxDecoration(
                    color: ConduitColors.borderStrong,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              Row(
                children: [
                  const Text(
                    '切换算力账号',
                    style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
                  ),
                  const Spacer(),
                  TextButton(
                    onPressed: () {
                      Navigator.of(context).pop();
                      Navigator.of(context).push(
                        MaterialPageRoute<void>(
                          builder: (_) => AccountsPage(scope: widget.scope),
                        ),
                      );
                    },
                    child: const Text('查看账号与额度', style: TextStyle(fontSize: 12.5)),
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
                    color: ConduitColors.cyan.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(
                      color: ConduitColors.cyan.withValues(alpha: 0.35),
                    ),
                  ),
                  child: Text(
                    '已预约：下轮将自动切换至 ${widget.pendingSwitch!.targetAccountLabel}',
                    style: const TextStyle(
                      fontSize: 12,
                      color: ConduitColors.cyan,
                    ),
                  ),
                ),
              ],
              if (widget.sessionBusy) ...[
                Wrap(
                  spacing: 8,
                  children: [
                    ChoiceChip(
                      key: const Key('switch_mode_after_current'),
                      label: const Text('本轮结束后切换（推荐）'),
                      selected: _mode ==
                          SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
                      onSelected: (_) => setState(
                        () => _mode =
                            SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
                      ),
                    ),
                    ChoiceChip(
                      key: const Key('switch_mode_interrupt'),
                      label: const Text('中断当前并立即切换'),
                      selected:
                          _mode == SwitchAccountMode.SWITCH_ACCOUNT_MODE_INTERRUPT,
                      onSelected: (_) => setState(
                        () =>
                            _mode = SwitchAccountMode.SWITCH_ACCOUNT_MODE_INTERRUPT,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 10),
              ],
              Flexible(
                child: ListView.separated(
                  shrinkWrap: true,
                  itemCount: widget.accounts.length,
                  separatorBuilder: (_, _) => const SizedBox(height: 8),
                  itemBuilder: (_, idx) {
                    final acc = widget.accounts[idx];
                    final isCurrent = acc.accountId == widget.currentAccountId;
                    final disabled =
                        acc.state == AccountState.ACCOUNT_STATE_DISABLED ||
                            acc.state == AccountState.ACCOUNT_STATE_LOGGED_OUT;
                    final official = acc.quotaWindows
                        .where(
                          (w) =>
                              w.source ==
                                  QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                              w.hasOfficialQuota,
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
                              ? ConduitColors.accent.withValues(alpha: 0.1)
                              : ConduitColors.surfaceElevated,
                          borderRadius: BorderRadius.circular(12),
                          border: Border.all(
                            color: isCurrent
                                ? ConduitColors.accent.withValues(alpha: 0.5)
                                : ConduitColors.border,
                          ),
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    acc.label.isNotEmpty
                                        ? acc.label
                                        : acc.accountId,
                                    style: TextStyle(
                                      fontSize: 14,
                                      fontWeight: FontWeight.w700,
                                      color: disabled
                                          ? ConduitColors.textMuted
                                          : ConduitColors.textPrimary,
                                    ),
                                  ),
                                ),
                                if (isCurrent)
                                  const Text(
                                    '当前使用',
                                    style: TextStyle(
                                      fontSize: 11,
                                      fontWeight: FontWeight.w700,
                                      color: ConduitColors.accent,
                                    ),
                                  ),
                              ],
                            ),
                            if (acc.identityHint.isNotEmpty) ...[
                              const SizedBox(height: 2),
                              Text(
                                acc.identityHint,
                                style: ConduitTheme.monoStyle.copyWith(
                                  fontSize: 11,
                                  color: ConduitColors.textMuted,
                                ),
                              ),
                            ],
                            if (official.isNotEmpty || local.isNotEmpty) ...[
                              const SizedBox(height: 8),
                              AccountQuotaStrip(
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
              ),
            ],
          ),
        ),
      ),
    );
  }
}
