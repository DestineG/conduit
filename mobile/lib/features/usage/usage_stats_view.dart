import '../compute/quota_presentation.dart';

import 'dart:async';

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
    this.initialSourceFilter = "",
    this.onSources,
    this.visible = true,
  });
  final bool visible;
  final ValueChanged<String>? onSources;
  final String initialAgentFilter, initialSourceFilter;
  final ConduitAppScope scope;
  @override
  State<UsageStatsView> createState() => _UsageStatsViewState();
}

class _UsageStatsViewState extends State<UsageStatsView> {
  String range = '7d';
  late String agent = widget.initialAgentFilter,
      source = widget.initialSourceFilter;
  int requestSeq = 0;
  UsageStatsReport? report;
  Object? error;
  bool loading = false;
  @override
  void initState() {
    super.initState();
    widget.scope.agents.addListener(check);
    widget.scope.sources.addListener(check);
    widget.scope.link.addListener(check);
    midnight();
    load();
  }

  Timer? rollover, debounce;
  Object? stamp;
  Object get revision {
    final scope = widget.scope;
    return (
      scope.link.activeHost?.hostId,
      scope.link.activeConnection,
      scope.link.isConnected,
      scope.sessions.generation,
      scope.agents.usageKey(agent),
      scope.sources.usageGeneration,
    );
  }

  @override
  void didUpdateWidget(UsageStatsView old) {
    super.didUpdateWidget(old);
    if (widget.visible && !old.visible && stamp != revision) load();
  }

  void check() {
    if (stamp == revision || !widget.visible) return;
    debounce ??= Timer(const Duration(milliseconds: 250), load);
  }

  void midnight() {
    final now = DateTime.now();
    rollover = Timer(
      DateTime(now.year, now.month, now.day + 1).difference(now),
      () {
        midnight();
        load();
      },
    );
  }

  @override
  void dispose() {
    widget.scope.agents.removeListener(check);
    widget.scope.sources.removeListener(check);
    widget.scope.link.removeListener(check);
    rollover?.cancel();
    debounce?.cancel();
    super.dispose();
  }

  Future<void> load() async {
    debounce?.cancel();
    debounce = null;
    stamp = revision;
    final seq = ++requestSeq;
    final cache = widget.scope.controls;
    final state = widget.scope.sources.forAgent(agent);
    if (source.isNotEmpty &&
        state != null &&
        !state.sources.any((d) => d.sourceId == source && d.usageEnabled)) {
      source = '';
    }
    setState(() {
      loading = true;
      error = null;
      report = cache.cachedUsageStats(
        range,
        agentIdFilter: agent,
        sourceIdFilter: source,
      );
    });
    try {
      final result = await widget.scope.commands.getUsageStats(
        range: range,
        agentIdFilter: agent,
        sourceIdFilter: source,
      );
      if (mounted && seq == requestSeq && stamp == revision) {
        setState(() => report = result);
      }
    } catch (e) {
      if (mounted && seq == requestSeq && stamp == revision) {
        setState(() => error = e);
      }
    } finally {
      if (mounted && seq == requestSeq && stamp == revision) {
        setState(() => loading = false);
      }
    }
  }

  void select(String id, String sourceId) {
    agent = id;
    source = sourceId;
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

    return ListenableBuilder(
      listenable: Listenable.merge([scope.sources, scope.agents]),
      builder: (context, _) {
        final data = stamp == revision ? report : null;
        final agents = scope.agents.allAgents;
        final agentIds = {for (final a in agents) a.agentId};
        final none =
            agents.isNotEmpty &&
            agents.where((a) => agent.isEmpty || agent == a.agentId).every((a) {
              final latest = scope.sources.forAgent(a.agentId);
              return latest != null && latest.configRev >= a.sourcesRev
                  ? !latest.sources.any((d) => d.usageEnabled)
                  : a.usageSourceCount == 0;
            });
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
                choices(agent, {
                  '': '全部',
                  for (final id in agentIds) id: name(id),
                }, (id) => select(id, '')),
                if (source.isNotEmpty)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: InputChip(
                      label: Text(
                        '筛选：${data?.bySource.where((s) => s.sourceId == source).firstOrNull?.label ?? "数据来源"}',
                      ),
                      deleteIcon: const Icon(Icons.close),
                      onPressed: () => select(agent, ''),
                      onDeleted: () => select(agent, ''),
                    ),
                  ),
                if (widget.onSources != null)
                  Align(
                    alignment: Alignment.centerRight,
                    child: TextButton(
                      onPressed: () => widget.onSources!(agent),
                      child: const Text('数据来源'),
                    ),
                  ),
                if (none) const Text('未选择统计来源'),
                if (data?.indexing == true) const Text('正在索引 · 当前显示已入账用量'),
                if (data?.incomplete == true) const Text('统计不完整，部分记录暂不可用'),
                const SizedBox(height: 12),
                if (loading) const LinearProgressIndicator(minHeight: 2),
                if (error != null)
                  Column(
                    children: [
                      Text('$error'),
                      TextButton(onPressed: load, child: const Text('重试')),
                    ],
                  ),
                if (!none && data != null) ...[
                  if (data.totalTokens == 0 && data.calls == 0)
                    const Text("0 Token"),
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
