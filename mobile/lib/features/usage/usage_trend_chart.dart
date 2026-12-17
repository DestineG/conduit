import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';

class UsageTrendChart extends StatefulWidget {
  const UsageTrendChart({super.key, required this.report});
  final UsageStatsReport report;
  @override
  State<UsageTrendChart> createState() => _UsageTrendChartState();
}

class _UsageTrendChartState extends State<UsageTrendChart> {
  UsageBucket? selected;

  String tokens(int n) {
    if (n >= 1000000) return '${(n / 1000000).toStringAsFixed(1)}M';
    if (n >= 1000) return '${(n / 1000).toStringAsFixed(1)}K';
    return '$n';
  }

  final style = ConduitTheme.tabularMonoStyle.copyWith(fontSize: 12);
  Widget metric(String label, Object value) => Expanded(
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: const TextStyle(
            color: ConduitColors.textSecondary,
            fontSize: 11,
          ),
        ),
        FittedBox(
          fit: BoxFit.scaleDown,
          child: Text('$value', style: style),
        ),
      ],
    ),
  );
  @override
  Widget build(BuildContext context) {
    final r = widget.report;
    final rate = r.inputTokens + r.cacheReadTokens == 0
        ? '—'
        : '${(r.cacheHitRate * 100).toStringAsFixed(1)}%';
    final peak = r.buckets.fold<int>(
      1,
      (max, b) => b.totalTokens > max ? b.totalTokens.toInt() : max,
    );
    final bucket = selected;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              '总用量 · tokens',
              style: TextStyle(
                color: ConduitColors.textSecondary,
                fontSize: 12,
              ),
            ),
            FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                tokens(r.totalTokens.toInt()),
                style: style.copyWith(
                  fontSize: 32,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            Text('${r.calls} 次调用 · 缓存命中率 $rate', style: style),
            const Divider(height: 26),
            Row(
              children: [
                metric('输入', tokens(r.inputTokens.toInt())),
                metric('缓存读取', tokens(r.cacheReadTokens.toInt())),
                metric('输出', tokens(r.outputTokens.toInt())),
              ],
            ),
            if (r.buckets.isNotEmpty) ...[
              const SizedBox(height: 18),
              Text(
                bucket == null
                    ? '用量趋势 · 浅色为缓存读取'
                    : '${bucket.label} · ${bucket.totalTokens} tokens',
                style: style,
              ),
              SizedBox(
                height: 128,
                child: LayoutBuilder(
                  builder: (context, bounds) {
                    final width = (bounds.maxWidth / r.buckets.length).clamp(
                      52.0,
                      90.0,
                    );
                    return ListView.builder(
                      scrollDirection: Axis.horizontal,
                      itemExtent: width,
                      itemCount: r.buckets.length,
                      itemBuilder: (context, i) {
                        final b = r.buckets[i];
                        final total = b.totalTokens.toInt().clamp(0, peak);
                        final cache = b.cacheReadTokens.toInt().clamp(0, total);
                        return GestureDetector(
                          behavior: HitTestBehavior.opaque,
                          onTap: () => setState(() => selected = b),
                          child: ColoredBox(
                            color: b == selected
                                ? ConduitColors.surfaceHover
                                : Colors.transparent,
                            child: Column(
                              mainAxisAlignment: MainAxisAlignment.end,
                              children: [
                                Container(
                                  width: 22,
                                  height: 96 * cache / peak,
                                  color: ConduitColors.accent.withValues(
                                    alpha: .32,
                                  ),
                                ),
                                Container(
                                  width: 22,
                                  height: 96 * (total - cache) / peak,
                                  color: ConduitColors.accent,
                                ),
                                SizedBox(
                                  height: 24,
                                  child: FittedBox(
                                    fit: BoxFit.scaleDown,
                                    child: Text(
                                      b.label,
                                      style: style.copyWith(fontSize: 10),
                                    ),
                                  ),
                                ),
                              ],
                            ),
                          ),
                        );
                      },
                    );
                  },
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
