import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../../widgets/conduit_snackbar.dart';
import '../session_detail/session_detail_page.dart';
import 'compact_tokens.dart';

class UsageBreakdownCard extends StatefulWidget {
  const UsageBreakdownCard({
    super.key,
    required this.scope,
    required this.report,
  });
  final ConduitAppScope scope;
  final UsageStatsReport report;
  @override
  State<UsageBreakdownCard> createState() => _UsageBreakdownCardState();
}

class _UsageBreakdownCardState extends State<UsageBreakdownCard> {
  bool accounts = false, expanded = false;
  void open(String id) {
    final scope = widget.scope;
    if (scope.directory.sessionById(id) == null) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '会话已不在当前目录中');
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

  Widget entry(String label, int tokens, {VoidCallback? onTap}) => InkWell(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 11),
      child: Row(
        children: [
          Expanded(
            child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis),
          ),
          const SizedBox(width: 8),
          Flexible(
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                formatCompactTokens(tokens),
                style: ConduitTheme.tabularMonoStyle.copyWith(fontSize: 12),
              ),
            ),
          ),
          if (onTap != null) const Icon(Icons.chevron_right, size: 16),
        ],
      ),
    ),
  );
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
    final multi = r.availableAccounts.length > 1;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (multi)
              ConduitSegmentedControl<bool>(
                value: accounts,
                options: const {false: '模型', true: '账号'},
                onChanged: (v) => setState(() => accounts = v),
              )
            else
              const Text('模型'),
            if (multi && accounts)
              for (final a in r.availableAccounts)
                entry(
                  a.label.isEmpty ? '未命名账号' : a.label,
                  a.totalTokens.toInt(),
                )
            else
              for (final m in r.byModel)
                entry(
                  m.displayLabel.isEmpty ? m.modelId : m.displayLabel,
                  (m.inputTokens + m.cacheReadTokens + m.outputTokens).toInt(),
                ),
            if (r.topSessions.isNotEmpty) ...[
              const Divider(height: 28),
              const Text(
                '用量最高的会话',
                style: TextStyle(fontWeight: FontWeight.w600),
              ),
              for (final s in r.topSessions.take(expanded ? 20 : 5))
                entry(
                  title(s),
                  s.totalTokens.toInt(),
                  onTap: () => open(s.sessionId),
                ),
              if (r.topSessions.length > 5)
                TextButton(
                  onPressed: () => setState(() => expanded = !expanded),
                  child: Text(expanded ? '收起' : '展开更多'),
                ),
            ],
          ],
        ),
      ),
    );
  }
}
