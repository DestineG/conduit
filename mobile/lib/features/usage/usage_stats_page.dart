import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../session_detail/session_detail_page.dart';

/// Independent cross-adapter Token Usage Analytics screen powered by `GetUsageStats` (tag 24).
class UsageStatsPage extends StatefulWidget {
  const UsageStatsPage({super.key, required this.scope});

  final ConduitAppScope scope;

  @override
  State<UsageStatsPage> createState() => _UsageStatsPageState();
}

class _UsageStatsPageState extends State<UsageStatsPage> {
  static const List<(String id, String label)> _ranges = [
    ('today', '今日'),
    ('7d', '近 7 天'),
    ('30d', '近 30 天'),
    ('all', '全部'),
  ];

  final ScrollController _scrollController = ScrollController();
  String _selectedRange = '7d';
  String _selectedAgent = '';
  String _selectedAccount = '';
  int? _selectedBucketIndex;
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) unawaited(_fetch());
    });
  }

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  Future<void> _fetch() async {
    if (mounted) setState(() => _loading = true);
    try {
      await widget.scope.controls.getUsageStats(
        range: _selectedRange,
        agentIdFilter: _selectedAgent,
        accountIdFilter: _selectedAccount,
      );
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  void _selectRange(String range) {
    if (_selectedRange == range) return;
    setState(() {
      _selectedRange = range;
      _selectedBucketIndex = null;
    });
    unawaited(_fetch());
  }

  void _selectAgent(String agent) {
    if (_selectedAgent == agent) return;
    setState(() {
      _selectedAgent = agent;
      _selectedAccount = '';
      _selectedBucketIndex = null;
    });
    unawaited(_fetch());
  }

  void _selectAccount(String accountId) {
    if (_selectedAccount == accountId) return;
    setState(() {
      _selectedAccount = accountId;
      _selectedBucketIndex = null;
    });
    unawaited(_fetch());
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.scope.controls,
      builder: (context, _) {
        final report = widget.scope.controls.cachedUsageStats(
          _selectedRange,
          agentIdFilter: _selectedAgent,
          accountIdFilter: _selectedAccount,
        );
        final agents = report?.availableAgents ?? const <String>[];
        final accounts = report?.availableAccounts ?? const <AccountUsageSummary>[];

        return Scaffold(
          appBar: AppBar(
            title: const Text('用量统计'),
            actions: [
              IconButton(
                tooltip: '刷新统计',
                onPressed: _loading ? null : _fetch,
                icon: _loading
                    ? const SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: ConduitColors.cyan,
                        ),
                      )
                    : const Icon(Icons.refresh_rounded, size: 20),
              ),
            ],
          ),
          body: RefreshIndicator(
            onRefresh: _fetch,
            child: ConduitScrollbar(
              controller: _scrollController,
              child: ListView(
                controller: _scrollController,
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.fromLTRB(16, 10, 16, 28),
                children: [
                  // Time range segmented selector
                  Row(
                    children: [
                      for (var i = 0; i < _ranges.length; i++) ...[
                        if (i > 0) const SizedBox(width: 6),
                        Expanded(
                          child: _RangePill(
                            key: Key('usage_range_${_ranges[i].$1}'),
                            label: _ranges[i].$2,
                            selected: _selectedRange == _ranges[i].$1,
                            onTap: () => _selectRange(_ranges[i].$1),
                          ),
                        ),
                      ],
                    ],
                  ),

                  // Dynamic Agent filter (only when >=2 adapters exist)
                  if (agents.length >= 2) ...[
                    const SizedBox(height: 10),
                    SingleChildScrollView(
                      scrollDirection: Axis.horizontal,
                      child: Row(
                        children: [
                          Padding(
                            padding: const EdgeInsets.only(right: 8),
                            child: FilterChip(
                              key: const Key('usage_agent_all'),
                              label: const Text('全部'),
                              selected: _selectedAgent.isEmpty,
                              onSelected: (_) => _selectAgent(''),
                              visualDensity: VisualDensity.compact,
                            ),
                          ),
                          ...agents.map(
                            (id) => Padding(
                              padding: const EdgeInsets.only(right: 8),
                              child: FilterChip(
                                key: Key('usage_agent_$id'),
                                label: Text(id),
                                selected: _selectedAgent == id,
                                onSelected: (_) => _selectAgent(
                                  _selectedAgent == id ? '' : id,
                                ),
                                visualDensity: VisualDensity.compact,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],

                  // Dynamic Account filter (only when >=2 accounts exist)
                  if (accounts.length >= 2) ...[
                    const SizedBox(height: 8),
                    SingleChildScrollView(
                      scrollDirection: Axis.horizontal,
                      child: Row(
                        children: [
                          Padding(
                            padding: const EdgeInsets.only(right: 8),
                            child: FilterChip(
                              key: const Key('usage_account_all'),
                              label: const Text('全部账号'),
                              selected: _selectedAccount.isEmpty,
                              onSelected: (_) => _selectAccount(''),
                              visualDensity: VisualDensity.compact,
                            ),
                          ),
                          ...accounts.map(
                            (acc) => Padding(
                              padding: const EdgeInsets.only(right: 8),
                              child: FilterChip(
                                key: Key('usage_account_${acc.accountId}'),
                                label: Text(
                                  acc.label.isNotEmpty
                                      ? acc.label
                                      : acc.accountId,
                                ),
                                selected: _selectedAccount == acc.accountId,
                                onSelected: (_) => _selectAccount(
                                  _selectedAccount == acc.accountId
                                      ? ''
                                      : acc.accountId,
                                ),
                                visualDensity: VisualDensity.compact,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],

                  const SizedBox(height: 14),

                  if (report == null && _loading)
                    const Padding(
                      padding: EdgeInsets.only(top: 64),
                      child: Center(child: CircularProgressIndicator()),
                    )
                  else if (report == null)
                    const Padding(
                      padding: EdgeInsets.only(top: 64),
                      child: Center(
                        child: Text(
                          '暂无用量统计数据，下拉刷新重试',
                          style: TextStyle(color: ConduitColors.textSecondary),
                        ),
                      ),
                    )
                  else ...[
                    _HeroSummaryCard(report: report),
                    if (report.buckets.isNotEmpty) ...[
                      const SizedBox(height: 14),
                      _TrendBarChartCard(
                        buckets: report.buckets,
                        selectedIndex: _selectedBucketIndex,
                        onSelect: (idx) => setState(() {
                          _selectedBucketIndex =
                              _selectedBucketIndex == idx ? null : idx;
                        }),
                      ),
                    ],
                    if (report.byModel.isNotEmpty) ...[
                      const SizedBox(height: 14),
                      _ModelDistributionCard(models: report.byModel),
                    ],
                    if (report.topSessions.isNotEmpty) ...[
                      const SizedBox(height: 14),
                      _TopSessionsCard(
                        sessions: report.topSessions,
                        isNavigable: (sid) =>
                            widget.scope.directory.sessionById(sid) != null,
                        onOpenSession: (sid) {
                          Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => SessionDetailPage(
                                scope: widget.scope,
                                sessionId: sid,
                              ),
                            ),
                          );
                        },
                      ),
                    ],
                  ],
                ],
              ),
            ),
          ),
        );
      },
    );
  }
}

class _RangePill extends StatelessWidget {
  const _RangePill({
    super.key,
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(9),
      child: Container(
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(vertical: 8),
        decoration: BoxDecoration(
          color: selected
              ? ConduitColors.accent.withValues(alpha: 0.2)
              : ConduitColors.surface,
          borderRadius: BorderRadius.circular(9),
          border: Border.all(
            color: selected ? ConduitColors.accent : ConduitColors.border,
          ),
        ),
        child: Text(
          label,
          style: TextStyle(
            fontSize: 12.5,
            fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
            color: selected
                ? ConduitColors.accent
                : ConduitColors.textSecondary,
          ),
        ),
      ),
    );
  }
}

class _HeroSummaryCard extends StatelessWidget {
  const _HeroSummaryCard({required this.report});

  final UsageStatsReport report;

  @override
  Widget build(BuildContext context) {
    final total = report.totalTokens.toInt();
    final input = report.inputTokens.toInt();
    final cache = report.cacheReadTokens.toInt();
    final output = report.outputTokens.toInt();
    final denom = (input + cache + output) > 0 ? (input + cache + output) : 1;
    final fInput = ((input * 1000) ~/ denom).clamp(input > 0 ? 1 : 0, 1000);
    final fCache = ((cache * 1000) ~/ denom).clamp(cache > 0 ? 1 : 0, 1000);
    final fOutput = ((output * 1000) ~/ denom).clamp(output > 0 ? 1 : 0, 1000);

    return Container(
      key: const Key('usage_hero_card'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.baseline,
            textBaseline: TextBaseline.alphabetic,
            children: [
              Text(
                _fmtTokens(total),
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 28,
                  fontWeight: FontWeight.w800,
                  color: ConduitColors.textPrimary,
                ),
              ),
              const SizedBox(width: 8),
              const Text(
                '总 Token',
                style: TextStyle(
                  fontSize: 12.5,
                  color: ConduitColors.textSecondary,
                ),
              ),
              const Spacer(),
              Text(
                '${report.calls} 次调用',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 12,
                  color: ConduitColors.cyan,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          ClipRRect(
            borderRadius: BorderRadius.circular(4),
            child: SizedBox(
              height: 8,
              child: Row(
                children: [
                  if (fInput > 0)
                    Expanded(
                      flex: fInput,
                      child: Container(color: ConduitColors.cyan),
                    ),
                  if (fCache > 0)
                    Expanded(
                      flex: fCache,
                      child: Container(color: ConduitColors.emerald),
                    ),
                  if (fOutput > 0)
                    Expanded(
                      flex: fOutput,
                      child: Container(color: ConduitColors.violet),
                    ),
                  if (fInput == 0 && fCache == 0 && fOutput == 0)
                    Expanded(
                      child: Container(color: ConduitColors.surfaceElevated),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 12,
            runSpacing: 6,
            children: [
              _DotLabel(
                color: ConduitColors.cyan,
                text: '新输入 ${_fmtTokens(input)}',
              ),
              _DotLabel(
                color: ConduitColors.emerald,
                text:
                    '缓存命中 ${_fmtTokens(cache)} (${(report.cacheHitRate * 100).toStringAsFixed(0)}%)',
              ),
              _DotLabel(
                color: ConduitColors.violet,
                text: '输出 ${_fmtTokens(output)}',
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _TrendBarChartCard extends StatelessWidget {
  const _TrendBarChartCard({
    required this.buckets,
    required this.selectedIndex,
    required this.onSelect,
  });

  final List<UsageBucket> buckets;
  final int? selectedIndex;
  final ValueChanged<int> onSelect;

  @override
  Widget build(BuildContext context) {
    var maxVal = 1;
    for (final b in buckets) {
      if (b.totalTokens.toInt() > maxVal) {
        maxVal = b.totalTokens.toInt();
      }
    }
    final active = (selectedIndex != null &&
            selectedIndex! >= 0 &&
            selectedIndex! < buckets.length)
        ? buckets[selectedIndex!]
        : null;

    return Container(
      key: const Key('usage_trend_card'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Text(
                '消耗趋势',
                style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w700),
              ),
              const Spacer(),
              Text(
                active != null
                    ? '${active.label} · ${_fmtTokens(active.totalTokens.toInt())} (${active.calls}次)'
                    : '点击柱条查看时段详情',
                key: const Key('usage_trend_detail'),
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  color: active != null
                      ? ConduitColors.cyan
                      : ConduitColors.textMuted,
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          SizedBox(
            height: 112,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                for (var i = 0; i < buckets.length; i++)
                  Expanded(
                    child: GestureDetector(
                      key: Key('usage_bar_$i'),
                      behavior: HitTestBehavior.opaque,
                      onTap: () => onSelect(i),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 2),
                        child: Column(
                          mainAxisAlignment: MainAxisAlignment.end,
                          children: [
                            Expanded(
                              child: Align(
                                alignment: Alignment.bottomCenter,
                                child: FractionallySizedBox(
                                  heightFactor: (buckets[i].totalTokens.toInt() /
                                          maxVal)
                                      .clamp(0.05, 1.0),
                                  child: Container(
                                    decoration: BoxDecoration(
                                      color: selectedIndex == i
                                          ? ConduitColors.cyan
                                          : ConduitColors.accent
                                              .withValues(alpha: 0.7),
                                      borderRadius: const BorderRadius.vertical(
                                        top: Radius.circular(4),
                                      ),
                                    ),
                                  ),
                                ),
                              ),
                            ),
                            const SizedBox(height: 5),
                            Text(
                              buckets[i].label,
                              maxLines: 1,
                              overflow: TextOverflow.clip,
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 9,
                                color: selectedIndex == i
                                    ? ConduitColors.cyan
                                    : ConduitColors.textMuted,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _ModelDistributionCard extends StatelessWidget {
  const _ModelDistributionCard({required this.models});

  final List<ModelUsageBreakdown> models;

  @override
  Widget build(BuildContext context) {
    var maxTokens = 1;
    for (final m in models) {
      final sum = (m.inputTokens + m.cacheReadTokens + m.outputTokens).toInt();
      if (sum > maxTokens) maxTokens = sum;
    }

    return Container(
      key: const Key('usage_models_card'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            '按模型分布',
            style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w700),
          ),
          const SizedBox(height: 10),
          ...models.map((m) {
            final total =
                (m.inputTokens + m.cacheReadTokens + m.outputTokens).toInt();
            final ratio = (total / maxTokens).clamp(0.02, 1.0);
            return Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          m.displayLabel.isNotEmpty
                              ? m.displayLabel
                              : m.modelId,
                          style: const TextStyle(
                            fontSize: 12.5,
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (m.agentId.isNotEmpty) ...[
                        const SizedBox(width: 6),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 5,
                            vertical: 1,
                          ),
                          decoration: BoxDecoration(
                            color: ConduitColors.surfaceElevated,
                            borderRadius: BorderRadius.circular(4),
                          ),
                          child: Text(
                            m.agentId,
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 9.5,
                              color: ConduitColors.textMuted,
                            ),
                          ),
                        ),
                      ],
                      const SizedBox(width: 8),
                      Text(
                        '${_fmtTokens(total)} · ${(m.cacheHitRate * 100).toStringAsFixed(0)}%',
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 5),
                  ClipRRect(
                    borderRadius: BorderRadius.circular(3),
                    child: LinearProgressIndicator(
                      value: ratio,
                      minHeight: 5,
                      backgroundColor: ConduitColors.canvas,
                      valueColor: const AlwaysStoppedAnimation<Color>(
                        ConduitColors.accent,
                      ),
                    ),
                  ),
                ],
              ),
            );
          }),
        ],
      ),
    );
  }
}

class _TopSessionsCard extends StatefulWidget {
  const _TopSessionsCard({
    required this.sessions,
    required this.isNavigable,
    required this.onOpenSession,
  });

  final List<SessionUsageSummary> sessions;
  final bool Function(String sessionId) isNavigable;
  final ValueChanged<String> onOpenSession;

  @override
  State<_TopSessionsCard> createState() => _TopSessionsCardState();
}

class _TopSessionsCardState extends State<_TopSessionsCard> {
  static const int _collapsedLimit = 5;
  bool _expanded = false;

  @override
  Widget build(BuildContext context) {
    final total = widget.sessions.length;
    final visible = _expanded
        ? widget.sessions
        : widget.sessions.take(_collapsedLimit).toList();

    return Container(
      key: const Key('usage_top_sessions_card'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            '消耗最高会话',
            style: TextStyle(fontSize: 13.5, fontWeight: FontWeight.w700),
          ),
          const SizedBox(height: 8),
          ...visible.map((s) {
            final canOpen =
                s.sessionId.isNotEmpty && widget.isNavigable(s.sessionId);
            return InkWell(
              key: Key('usage_top_session_${s.sessionId}'),
              borderRadius: BorderRadius.circular(8),
              onTap: canOpen ? () => widget.onOpenSession(s.sessionId) : null,
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 7),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            s.title.isNotEmpty ? s.title : s.sessionId,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w600,
                              color: canOpen
                                  ? ConduitColors.textPrimary
                                  : ConduitColors.textSecondary,
                            ),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            '${s.agentId}${s.modelLabel.isNotEmpty ? ' · ${s.modelLabel}' : ''} · ${s.calls}次',
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 10.5,
                              color: ConduitColors.textMuted,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: 8),
                    Text(
                      _fmtTokens(s.totalTokens.toInt()),
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 12,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.cyan,
                      ),
                    ),
                    if (canOpen) ...[
                      const SizedBox(width: 4),
                      const Icon(
                        Icons.chevron_right_rounded,
                        size: 16,
                        color: ConduitColors.textMuted,
                      ),
                    ],
                  ],
                ),
              ),
            );
          }),
          if (total > _collapsedLimit) ...[
            const SizedBox(height: 4),
            Center(
              child: TextButton(
                key: const Key('usage_top_sessions_toggle'),
                onPressed: () => setState(() => _expanded = !_expanded),
                style: TextButton.styleFrom(
                  visualDensity: VisualDensity.compact,
                  foregroundColor: ConduitColors.cyan,
                ),
                child: Text(
                  _expanded ? '收起' : '展开全部 (共 $total 条)',
                  style: const TextStyle(fontSize: 12),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _DotLabel extends StatelessWidget {
  const _DotLabel({required this.color, required this.text});

  final Color color;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 7,
          height: 7,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 5),
        Text(
          text,
          style: ConduitTheme.monoStyle.copyWith(
            fontSize: 11,
            color: ConduitColors.textSecondary,
          ),
        ),
      ],
    );
  }
}

String _fmtTokens(int count) {
  if (count >= 1000000000) {
    return '${(count / 1000000000).toStringAsFixed(2)}B';
  }
  if (count >= 1000000) {
    return '${(count / 1000000).toStringAsFixed(2)}M';
  }
  if (count >= 1000) {
    return '${(count / 1000).toStringAsFixed(1)}K';
  }
  return '$count';
}
