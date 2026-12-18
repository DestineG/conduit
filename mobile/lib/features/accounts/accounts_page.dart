import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../widgets/conduit_segmented.dart';
import '../usage/usage_stats_view.dart';
import 'compute_quota_tab.dart';
export 'account_quota_strip.dart';

class AccountsPage extends StatefulWidget {
  const AccountsPage({
    super.key,
    required this.scope,
    this.initialTab = 0,
    this.initialAgentFilter = '',
    this.initialAccountFilter = '',
  });
  final ConduitAppScope scope;
  final int initialTab;
  final String initialAgentFilter, initialAccountFilter;
  @override
  State<AccountsPage> createState() => _AccountsPageState();
}

class _AccountsPageState extends State<AccountsPage> {
  late int tab = widget.initialTab;
  late String agent = widget.initialAgentFilter,
      account = widget.initialAccountFilter;
  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('算力与用量')),
    body: SafeArea(
      child: Column(
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: ConduitSegmentedControl<int>(
              value: tab,
              options: const {0: '实时额度', 1: '历史用量'},
              onChanged: (v) => setState(() => tab = v),
            ),
          ),
          Expanded(
            child: tab == 0
                ? ComputeQuotaTab(
                    scope: widget.scope,
                    onUsage: (id, slot) => setState(() {
                      agent = id;
                      account = slot;
                      tab = 1;
                    }),
                  )
                : UsageStatsView(
                    scope: widget.scope,
                    initialAgentFilter: agent,
                    initialAccountFilter: account,
                  ),
          ),
        ],
      ),
    ),
  );
}
