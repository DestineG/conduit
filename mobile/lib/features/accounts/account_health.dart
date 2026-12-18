import 'package:material_ui/material_ui.dart';

import '../../theme/conduit_theme.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import 'account_presentation.dart';

class AccountHealth extends StatelessWidget {
  const AccountHealth(this.account, {super.key});
  final AccountRow account;
  @override
  Widget build(BuildContext context) {
    final p = context.palette;
    final color = switch (accountHealthTone(account)) {
      AccountHealthTone.healthy => p.emerald,
      AccountHealthTone.caution => p.amber,
      AccountHealthTone.critical => p.rose,
      AccountHealthTone.unknown => p.textMuted,
    };
    return Text(
      '●  ${accountQuotaHint(account)}',
      style: TextStyle(fontSize: 11, color: color),
    );
  }
}
