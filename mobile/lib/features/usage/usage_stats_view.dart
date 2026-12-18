import '../accounts/account_presentation.dart';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../widgets/conduit_segmented.dart';
import 'usage_breakdown_card.dart';
import 'usage_trend_chart.dart';

class UsageStatsView extends StatefulWidget {
  const UsageStatsView({
    super.key,
    required this.scope,
    this.initialAgentFilter = "",
    this.initialAccountFilter = "",
  });
  final String initialAgentFilter, initialAccountFilter;
  final ConduitAppScope scope;
  @override
  State<UsageStatsView> createState() => _UsageStatsViewState();
}

class _UsageStatsViewState extends State<UsageStatsView> {
  String range = '7d';
  late String agent = widget.initialAgentFilter,
      account = widget.initialAccountFilter;
  int requestSeq = 0;
  UsageStatsReport? report;
  Object? error;
  bool loading = false;
  @override
  void initState() {
    super.initState();
    load();
  }

  Future<void> load() async {
    final seq = ++requestSeq;
    final cache = widget.scope.controls;
    setState(() {
      loading = true;
      error = null;
      report = cache.cachedUsageStats(
        range,
        agentIdFilter: agent,
        accountIdFilter: account,
      );
    });
    try {
      final result = await cache.getUsageStats(
        range: range,
        agentIdFilter: agent,
        accountIdFilter: account,
      );
      if (mounted && seq == requestSeq) setState(() => report = result);
    } catch (e) {
      if (mounted && seq == requestSeq) setState(() => error = e);
    } finally {
      if (mounted && seq == requestSeq) setState(() => loading = false);
    }
  }

  void select(String id, String slot) {
    agent = id;
    account = slot;
    load();
  }

  Widget choices(
    String value,
    Map<String, String> labels,
    ValueChanged<String> change,
  ) => SingleChildScrollView(
    scrollDirection: Axis.horizontal,
    child: Row(
      children: [
        for (final e in labels.entries)
          Padding(
            padding: const EdgeInsets.only(right: 6),
            child: ChoiceChip(
              showCheckmark: false,
              label: Text(e.value),
              selected: value == e.key,
              onSelected: (_) => change(e.key),
            ),
          ),
      ],
    ),
  );
  @override
  Widget build(BuildContext context) {
    final scope = widget.scope;
    final data = report;
    return ListenableBuilder(
      listenable: Listenable.merge([scope.accounts, scope.agents]),
      builder: (context, _) {
        final agents = scope.agents.allAgents;
        final agentIds = {
          for (final a in agents) a.agentId,
          for (final a in scope.accounts.allAccounts) a.agentId,
        };
        final slots = scope.accounts.accountsForAgent(agent);
        final active = slots.where((a) => a.accountId == account).firstOrNull;
        final multi = agent.isNotEmpty && isMultiSlotAgent(agent, slots);
        String name(String id) => agentDisplayName(id, agents: agents);
        return SafeArea(
          child: RefreshIndicator(
            onRefresh: load,
            child: ListView(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.all(16),
              children: [
                ConduitSegmentedControl<String>(
                  value: range,
                  options: const {
                    'today': '今日',
                    '7d': '7天',
                    '30d': '30天',
                    'all': '全部',
                  },
                  onChanged: (value) {
                    range = value;
                    load();
                  },
                ),
                if (agentIds.length > 1 ||
                    agentIds.any(
                      (id) => isMultiSlotAgent(id, scope.accounts.allAccounts),
                    ))
                  choices(agent, {
                    '': '全部',
                    for (final id in agentIds) id: name(id),
                  }, (id) => select(id, '')),
                if (multi)
                  choices(account, {
                    '': '全部 ${name(agent)}',
                    for (final a in slots)
                      a.accountId: accountEffectiveTitle(
                        a,
                        sameAgentCount: slots.length,
                      ),
                  }, (id) => select(agent, id)),
                if (account.isNotEmpty && (!multi || active == null))
                  Align(
                    alignment: Alignment.centerLeft,
                    child: InputChip(
                      label: Text(
                        '筛选：${active == null ? '历史配置' : accountEffectiveTitle(active, sameAgentCount: slots.length)}',
                        overflow: TextOverflow.ellipsis,
                      ),
                      deleteIcon: const Icon(Icons.close),
                      onDeleted: () => select(agent, ''),
                      onPressed: () => select(agent, ''),
                    ),
                  ),
                const SizedBox(height: 12),
                if (loading) const LinearProgressIndicator(minHeight: 2),
                if (error != null)
                  Column(
                    children: [
                      Text('$error'),
                      TextButton(onPressed: load, child: const Text('重试')),
                    ],
                  ),
                if (data != null)
                  if (data.totalTokens == 0 && data.calls == 0)
                    const Padding(
                      padding: EdgeInsets.all(40),
                      child: Center(child: Text('暂无用量数据')),
                    )
                  else ...[
                    UsageTrendChart(key: ObjectKey(data), report: data),
                    const SizedBox(height: 12),
                    UsageBreakdownCard(
                      onSelectSource: select,
                      scope: scope,
                      report: data,
                    ),
                  ],
              ],
            ),
          ),
        );
      },
    );
  }
}
