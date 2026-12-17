import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../accounts/account_quota_strip.dart';

class ContextQuotaCard extends StatefulWidget {
  const ContextQuotaCard({
    super.key,
    required this.snapshot,
    required this.official,
    required this.local,
  });
  final ContextUsageSnapshot? snapshot;
  final List<QuotaWindow> official, local;
  @override
  State<ContextQuotaCard> createState() => _ContextQuotaCardState();
}

class _ContextQuotaCardState extends State<ContextQuotaCard> {
  bool expanded = false;
  String compact(int n) =>
      n >= 1000 ? '${(n / 1000).toStringAsFixed(n >= 10000 ? 0 : 1)}K' : '$n';
  @override
  Widget build(BuildContext context) {
    final s = widget.snapshot;
    final pct = s?.usedPercent.clamp(0.0, 100.0) ?? 0;
    final quotas = widget.official.isNotEmpty || widget.local.isNotEmpty;
    if (s == null && !quotas) return const SizedBox.shrink();
    return Material(
      color: context.palette.surfaceElevated,
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: const EdgeInsets.all(10),
        child: Column(
          children: [
            if (s != null) ...[
              InkWell(
                onTap: () => setState(() => expanded = !expanded),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        '上下文 ${compact(s.usedTokens.toInt())} / ${compact(s.contextWindowTokens.toInt())} · ${pct.round()}%',
                        style: ConduitTheme.tabularMonoStyle.copyWith(
                          fontSize: 12,
                        ),
                      ),
                    ),
                    Icon(
                      expanded ? Icons.expand_less : Icons.expand_more,
                      size: 18,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 6),
              LinearProgressIndicator(
                minHeight: 3,
                color: context.palette.accent,
                backgroundColor: context.palette.borderStrong,
                value: pct / 100,
              ),
              if (expanded)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(
                    '输入 ${s.inputTokens} · 缓存 ${s.cacheReadTokens} · 输出 ${s.outputTokens}',
                    style: ConduitTheme.tabularMonoStyle.copyWith(fontSize: 11),
                  ),
                ),
              if (quotas)
                Divider(
                  height: 16,
                  thickness: 1,
                  color: context.palette.border,
                ),
            ],
            if (quotas)
              AccountQuotaStrip(
                officialWindows: widget.official,
                localWindows: widget.local,
              ),
          ],
        ),
      ),
    );
  }
}
