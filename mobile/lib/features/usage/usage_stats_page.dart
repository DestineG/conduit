import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../widgets/conduit_segmented.dart';
import 'usage_breakdown_card.dart';
import 'usage_trend_chart.dart';

class UsageStatsPage extends StatefulWidget {
  const UsageStatsPage({super.key, required this.scope});
  final ConduitAppScope scope;
  @override
  State<UsageStatsPage> createState() => _UsageStatsPageState();
}

class _UsageStatsPageState extends State<UsageStatsPage> {
  String range = '7d', agent = '', account = '';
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

  Widget filter(
    String title,
    String current,
    Map<String, String> choices,
    ValueChanged<String> select,
  ) => PopupMenuButton<String>(
    initialValue: current,
    onSelected: (v) {
      select(v);
      load();
    },
    itemBuilder: (_) => [
      for (final e in choices.entries)
        PopupMenuItem(value: e.key, child: Text(e.value)),
    ],
    child: Chip(
      label: Text(choices[current] ?? title, overflow: TextOverflow.ellipsis),
      avatar: const Icon(Icons.expand_more, size: 16),
    ),
  );
  @override
  Widget build(BuildContext context) {
    final scope = widget.scope;
    final data = report;
    return Scaffold(
      appBar: AppBar(title: const Text('用量统计')),
      body: SafeArea(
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
              ListenableBuilder(
                listenable: Listenable.merge([scope.accounts, scope.agents]),
                builder: (context, _) {
                  final agents = scope.agents.allAgents;
                  final accounts = agent.isEmpty
                      ? scope.accounts.allAccounts
                      : scope.accounts.accountsForAgent(agent);
                  return Wrap(
                    spacing: 8,
                    children: [
                      if (agents.length > 1 || agent.isNotEmpty)
                        filter(
                          '全部代理',
                          agent,
                          {
                            '': '全部代理',
                            for (final a in agents)
                              a.agentId: a.displayName.isEmpty
                                  ? a.agentId
                                  : a.displayName,
                          },
                          (v) {
                            agent = v;
                            account = '';
                          },
                        ),
                      if (accounts.length > 1 || account.isNotEmpty)
                        filter('全部账号', account, {
                          '': '全部账号',
                          for (final a in accounts)
                            a.accountId: a.label.isEmpty ? '未命名账号' : a.label,
                        }, (v) => account = v),
                    ],
                  );
                },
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
                  UsageBreakdownCard(scope: scope, report: data),
                ],
            ],
          ),
        ),
      ),
    );
  }
}
