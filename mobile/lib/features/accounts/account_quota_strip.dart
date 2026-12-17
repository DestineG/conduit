import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';

/// Reusable dual-mode quota strip for `AccountRow` (official remaining % bars
/// OR honest local-telemetry token counters with zero fabricated percentages).
class AccountQuotaStrip extends StatelessWidget {
  const AccountQuotaStrip({
    super.key,
    required this.officialWindows,
    required this.localWindows,
    this.asOfMs = 0,
    this.stale = false,
  });

  final List<QuotaWindow> officialWindows;
  final List<QuotaWindow> localWindows;
  final int asOfMs;
  final bool stale;

  @override
  Widget build(BuildContext context) {
    final official = officialWindows.isNotEmpty;
    final groups = <String, List<QuotaWindow>>{};
    for (final w in official ? officialWindows : localWindows) {
      (groups[w.groupLabel] ??= []).add(w);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final group in groups.entries) ...[
          if (group.key.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 5, bottom: 3),
              child: Text(
                group.key,
                style: TextStyle(
                  fontSize: 10.5,
                  color: context.palette.textMuted,
                ),
              ),
            ),
          for (int i = 0; i < group.value.length; i += 2)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: _tile(context, group.value[i], official)),
                  const SizedBox(width: 8),
                  Expanded(
                    child: i + 1 < group.value.length
                        ? _tile(context, group.value[i + 1], official)
                        : const SizedBox.shrink(),
                  ),
                ],
              ),
            ),
        ],
        if (official && (asOfMs > 0 || stale))
          Text(
            stale ? '配额快照可能已过期 · 点刷新更新' : _formatAsOf(asOfMs),
            style: ConduitTheme.tabularMonoStyle.copyWith(
              fontSize: 10,
              color: stale ? context.palette.amber : context.palette.textMuted,
            ),
          ),
        if (!official && localWindows.isNotEmpty)
          Text(
            '本机统计 · 无官方余量',
            style: TextStyle(fontSize: 10, color: context.palette.textMuted),
          ),
      ],
    );
  }

  Widget _tile(BuildContext context, QuotaWindow w, bool official) {
    final rem = w.remainingPercent.clamp(0.0, 100.0);
    final color = rem == 0
        ? context.palette.rose
        : rem <= 25
        ? context.palette.amber
        : context.palette.accent;
    final label = w.label.isNotEmpty ? w.label : w.windowId;
    final total = _fmtTokens(
      (w.inputTokens + w.cacheReadTokens + w.outputTokens).toInt(),
    );
    final style = ConduitTheme.tabularMonoStyle.copyWith(
      fontSize: 11,
      color: context.palette.textPrimary,
    );
    final muted = style.copyWith(
      color: context.palette.textMuted,
      fontSize: 10,
    );
    return Container(
      decoration: BoxDecoration(
        color: context.palette.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
      ),
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 7),
      child: LayoutBuilder(
        builder: (context, bounds) {
          if (!official &&
              bounds.maxWidth >= MediaQuery.textScalerOf(context).scale(240)) {
            return Text('$label 消耗 $total · ${w.calls}次', style: style);
          }
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (official && !w.disabled)
                FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(
                    '$label 剩 ${rem.round()}%',
                    style: style.copyWith(color: color),
                  ),
                )
              else
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        label,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: w.disabled ? muted : style,
                      ),
                    ),
                    Flexible(
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        child: Text(
                          !official ? '${w.calls}次' : '暂不适用',
                          style: muted,
                        ),
                      ),
                    ),
                  ],
                ),
              if (!official)
                FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text('$total tokens', style: style),
                )
              else if (!w.disabled) ...[
                const SizedBox(height: 5),
                LinearProgressIndicator(
                  value: rem / 100,
                  color: color,
                  backgroundColor: context.palette.borderStrong,
                  minHeight: 3,
                  borderRadius: BorderRadius.circular(3),
                ),
                if (w.resetAtMs > 0)
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Text(
                        _formatReset(w.resetAtMs.toInt()),
                        style: muted,
                      ),
                    ),
                  ),
              ],
              if (w.stale)
                Container(
                  color: context.palette.surfaceHover,
                  padding: const EdgeInsets.symmetric(horizontal: 4),
                  child: Text('已过期', style: muted),
                ),
            ],
          );
        },
      ),
    );
  }

  static String _fmtTokens(int n) {
    if (n >= 1000000) return '${(n / 1000000).toStringAsFixed(2)}M';
    if (n >= 1000) return '${(n / 1000).toStringAsFixed(1)}K';
    return '$n';
  }

  static String _formatReset(int resetAtMs) {
    final diff = DateTime.fromMillisecondsSinceEpoch(resetAtMs)
        .difference(DateTime.now());
    if (diff.isNegative) return '即将重置';
    if (diff.inHours < 24) {
      return '${diff.inHours}h ${diff.inMinutes % 60}m 后重置';
    }
    final time = DateTime.fromMillisecondsSinceEpoch(resetAtMs);
    String pad(int n) => n.toString().padLeft(2, '0');
    return '${pad(time.month)}-${pad(time.day)} ${pad(time.hour)}:${pad(time.minute)}';
  }

  static String _formatAsOf(int asOfMs) {
    final diff = DateTime.now().difference(
      DateTime.fromMillisecondsSinceEpoch(asOfMs),
    );
    if (diff.inMinutes < 1) return '刚刚更新';
    if (diff.inHours < 1) return '${diff.inMinutes} 分钟前更新';
    return '${diff.inHours} 小时前更新';
  }
}
