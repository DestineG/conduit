import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../accounts/account_presentation.dart';
import '../session_detail/session_detail_page.dart';
import 'compact_tokens.dart';

class UsageBreakdownCard extends StatefulWidget {
  const UsageBreakdownCard({
    super.key,
    required this.scope,
    required this.report,
    this.onSelectSource,
  });
  final ConduitAppScope scope;
  final void Function(String, String)? onSelectSource;
  final UsageStatsReport report;
  @override
  State<UsageBreakdownCard> createState() => _UsageBreakdownCardState();
}

class _UsageBreakdownCardState extends State<UsageBreakdownCard> {
  bool accounts = false, expanded = false;
  void open(String id) {
    final scope = widget.scope;
    if (scope.directory.sessionById(id)?.archived != false) {
      return;
    }
    Navigator.push(
      context,
      MaterialPageRoute<void>(
        settings: sessionRouteSettings(scope, id),
        builder: (_) => SessionDetailPage(scope: scope, sessionId: id),
      ),
    );
  }

  Widget entry(
    String label,
    int tokens,
    String subtitle, {
    int? effective,
    VoidCallback? onTap,
    String? badge,
  }) {
    final total = widget.report.totalTokens.toInt();
    final share = total == 0 ? 0.0 : tokens / total;
    final p = context.palette;
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    label,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                const SizedBox(width: 6),
                Text(
                  '${formatCompactTokens(tokens)} · ${(100 * share).toStringAsFixed(1)}%',
                  style: ConduitTheme.tabularMonoStyle.copyWith(fontSize: 11),
                ),
                if (onTap != null) const Icon(Icons.chevron_right, size: 16),
              ],
            ),
            Row(
              children: [
                Expanded(
                  child: Text(
                    subtitle,
                    style: TextStyle(fontSize: 11, color: p.textSecondary),
                  ),
                ),
                if (badge != null)
                  Chip(
                    label: Text(
                      badge,
                      style: TextStyle(fontSize: 10, color: p.textMuted),
                    ),
                  ),
              ],
            ),
            if (effective != null)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: FractionallySizedBox(
                  widthFactor: share.clamp(0.0, 1.0),
                  child: LinearProgressIndicator(
                    minHeight: 3,
                    value: tokens == 0
                        ? 0
                        : (effective / tokens).clamp(0.0, 1.0),
                    color: p.accent,
                    backgroundColor: p.accent.withValues(alpha: .32),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  String title(SessionUsageSummary s) {
    final name = s.title.trim();
    return name.isEmpty ||
            name == s.sessionId ||
            RegExp(r'^[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}$')
                .hasMatch(name)
        ? '未命名会话'
        : name;
  }

  @override
  Widget build(BuildContext context) {
    final r = widget.report;
    final scope = widget.scope;
    String name(String id) =>
        agentDisplayName(id, agents: scope.agents.allAgents);
    final merged = <(String, String), ModelUsageBreakdown>{};
    for (final m in r.byModel) {
      final key = (m.agentId, m.modelId);
      final prev = merged[key];
      if (prev == null) {
        merged[key] = m.deepCopy();
      } else {
        prev.inputTokens += m.inputTokens;
        prev.outputTokens += m.outputTokens;
        prev.cacheReadTokens += m.cacheReadTokens;
        prev.calls += m.calls;
      }
    }
    int total(ModelUsageBreakdown m) =>
        (m.inputTokens + m.outputTokens + m.cacheReadTokens).toInt();
    final models = merged.values.toList()
      ..sort((a, b) => total(b).compareTo(total(a)));
    final sources = r.availableAccounts;
    String source(AccountUsageSummary a) {
      final acc = scope.accounts.accountById(a.accountId);
      final ag = name(a.agentId);
      if (acc != null) {
        return accountScopedTitle(
          acc,
          sameAgentCount: scope.accounts.accountsForAgent(a.agentId).length,
          agentName: ag,
        );
      }
      return isPlaceholderAccountLabel(a.label) ? ag : a.label.trim();
    }

    String detail(String id, int calls, int eff) => [
      name(id),
      '$calls 次',
      '有效 ${formatCompactTokens(eff)}',
    ].where((s) => s.isNotEmpty).join(' · ');
    Widget sessionEntry(SessionUsageSummary s) {
      final dirRow = scope.directory.sessionById(s.sessionId);
      final isActive = dirRow != null && !dirRow.archived;
      return entry(
        title(s),
        s.totalTokens.toInt(),
        [
          name(s.agentId),
          if (s.accountId.isEmpty) '多配置',
          s.modelLabel,
          '${s.calls} 次',
        ].where((v) => v.isNotEmpty).join(' · '),
        badge: isActive
            ? null
            : dirRow == null
            ? '已清理'
            : '已归档',
        onTap: isActive ? () => open(s.sessionId) : null,
      );
    }

    Widget card(List<Widget> children) => Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: children,
        ),
      ),
    );
    return Column(
      children: [
        card([
          if (sources.length >= 2)
            ConduitSegmentedControl<bool>(
              value: accounts,
              options: const {false: '模型', true: '来源'},
              onChanged: (v) => setState(() => accounts = v),
            )
          else
            const Text('模型分布'),
          if (accounts && sources.length >= 2)
            for (final a in sources)
              entry(
                source(a),
                a.totalTokens.toInt(),
                detail(
                  a.agentId,
                  a.calls.toInt(),
                  (a.inputTokens + a.outputTokens).toInt(),
                ),
                effective: (a.inputTokens + a.outputTokens).toInt(),
                onTap: widget.onSelectSource == null
                    ? null
                    : () {
                        final slots = scope.accounts.accountsForAgent(
                          a.agentId,
                        );
                        final sole =
                            !isMultiSlotAgent(a.agentId, slots) &&
                            slots.any((v) => v.accountId == a.accountId);
                        widget.onSelectSource!(
                          a.agentId,
                          sole ? '' : a.accountId,
                        );
                      },
              )
          else
            for (final m in models)
              entry(
                m.displayLabel.isEmpty ? m.modelId : m.displayLabel,
                total(m),
                detail(
                  m.agentId,
                  m.calls.toInt(),
                  (m.inputTokens + m.outputTokens).toInt(),
                ),
                effective: (m.inputTokens + m.outputTokens).toInt(),
              ),
        ]),
        if (r.topSessions.isNotEmpty)
          ListenableBuilder(
            listenable: scope.directory,
            builder: (context, _) => card([
              const Text('高耗会话', style: TextStyle(fontWeight: FontWeight.w600)),
              for (final s in r.topSessions.take(expanded ? 20 : 5))
                sessionEntry(s),
              if (r.topSessions.length > 5)
                TextButton(
                  onPressed: () => setState(() => expanded = !expanded),
                  child: Text(expanded ? '收起' : '展开更多'),
                ),
            ]),
          ),
      ],
    );
  }
}
