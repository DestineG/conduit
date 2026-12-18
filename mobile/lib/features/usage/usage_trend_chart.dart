import '../../widgets/conduit_segmented.dart';

import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import 'compact_tokens.dart';

class UsageTrendChart extends StatefulWidget {
  const UsageTrendChart({super.key, required this.report});
  final UsageStatsReport report;
  @override
  State<UsageTrendChart> createState() => _UsageTrendChartState();
}

class _UsageTrendChartState extends State<UsageTrendChart> {
  UsageBucket? selected;
  bool includeCache = false;
  final scroll = ScrollController();
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && scroll.hasClients) {
        scroll.jumpTo(scroll.position.maxScrollExtent);
      }
    });
  }

  @override
  void dispose() {
    scroll.dispose();
    super.dispose();
  }

  int effective(UsageBucket b) => (b.inputTokens + b.outputTokens).toInt();

  final style = ConduitTheme.tabularMonoStyle.copyWith(fontSize: 12);
  Widget metric(String label, Object value) => Expanded(
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: TextStyle(color: context.palette.textSecondary, fontSize: 11),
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
    final peak = r.buckets.fold<int>(1, (max, b) {
      final n = includeCache ? b.totalTokens.toInt() : effective(b);
      return n > max ? n : max;
    });
    final bucket = selected;
    final cache = r.cacheReadTokens.toInt();
    final share = r.totalTokens == 0
        ? '0'
        : (100 * cache / r.totalTokens.toInt()).toStringAsFixed(1);
    Widget bar(int i) {
      final b = r.buckets[i];
      final latest = i == r.buckets.length - 1;
      final eff = effective(b).clamp(0, peak);
      return GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: () => setState(() => selected = selected == b ? null : b),
        child: ColoredBox(
          color: selected == b
              ? context.palette.surfaceHover
              : Colors.transparent,
          child: Column(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              if (includeCache)
                Container(
                  width: 20,
                  height:
                      96 *
                      b.cacheReadTokens.toInt().clamp(0, peak - eff) /
                      peak,
                  color: context.palette.accent.withValues(alpha: .32),
                ),
              Container(
                width: 20,
                height: 96 * eff / peak,
                color: context.palette.accent,
              ),
              SizedBox(
                height: 24,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(
                    b.label,
                    style: style.copyWith(
                      fontSize: 10,
                      color: latest
                          ? context.palette.accent
                          : context.palette.textSecondary,
                      fontWeight: latest ? FontWeight.bold : FontWeight.normal,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      );
    }

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '总处理量 · tokens',
              style: TextStyle(
                color: context.palette.textSecondary,
                fontSize: 12,
              ),
            ),
            FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                formatCompactTokens(r.totalTokens.toInt()),
                style: style.copyWith(
                  fontSize: 32,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            Wrap(
              spacing: 10,
              children: [
                Text(
                  '有效读写 ${formatCompactTokens((r.inputTokens + r.outputTokens).toInt())}',
                  style: style.copyWith(color: context.palette.accent),
                ),
                Text(
                  '缓存复用 ${formatCompactTokens(cache)} ($share%)',
                  style: style,
                ),
              ],
            ),
            Text(
              '${r.calls} 次调用 · 输入缓存命中率 $rate',
              style: style.copyWith(color: context.palette.textSecondary),
            ),
            const Divider(height: 26),
            Row(
              children: [
                metric('输入', formatCompactTokens(r.inputTokens.toInt())),
                metric('输出', formatCompactTokens(r.outputTokens.toInt())),
                metric('缓存读取', formatCompactTokens(r.cacheReadTokens.toInt())),
              ],
            ),
            if (r.buckets.isNotEmpty) ...[
              const SizedBox(height: 18),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      bucket == null
                          ? (r.range == 'today' ? '时段趋势' : '每日趋势')
                          : '${bucket.label} · 有效 ${formatCompactTokens(effective(bucket))}（入 ${formatCompactTokens(bucket.inputTokens.toInt())}/出 ${formatCompactTokens(bucket.outputTokens.toInt())}）· 缓存 ${formatCompactTokens(bucket.cacheReadTokens.toInt())} · ${bucket.calls} 次',
                      style: style,
                    ),
                  ),
                  SizedBox(
                    width: 138,
                    child: ConduitSegmentedControl<bool>(
                      value: includeCache,
                      options: const {false: '仅有效', true: '含缓存'},
                      onChanged: (v) => setState(() => includeCache = v),
                    ),
                  ),
                ],
              ),
              SizedBox(
                height: 128,
                child: r.buckets.length <= 7
                    ? Row(
                        children: [
                          for (int i = 0; i < r.buckets.length; i++)
                            Expanded(child: bar(i)),
                        ],
                      )
                    : Stack(
                        children: [
                          ListView.builder(
                            controller: scroll,
                            scrollDirection: Axis.horizontal,
                            itemExtent: 52,
                            itemCount: r.buckets.length,
                            itemBuilder: (_, i) => bar(i),
                          ),
                          Positioned(
                            left: 0,
                            top: 0,
                            bottom: 0,
                            width: 14,
                            child: IgnorePointer(
                              child: ListenableBuilder(
                                listenable: scroll,
                                builder: (context, _) => DecoratedBox(
                                  decoration: BoxDecoration(
                                    gradient: LinearGradient(
                                      colors: [
                                        scroll.hasClients && scroll.offset > 0
                                            ? context.palette.surface
                                            : Colors.transparent,
                                        Colors.transparent,
                                      ],
                                    ),
                                  ),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
