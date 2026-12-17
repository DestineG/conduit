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
    if (officialWindows.isNotEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              for (var i = 0; i < officialWindows.take(2).length; i++) ...[
                if (i > 0) const SizedBox(width: 8),
                Expanded(child: _buildOfficialTile(officialWindows[i])),
              ],
            ],
          ),
          if (asOfMs > 0 || stale) ...[
            const SizedBox(height: 4),
            Align(
              alignment: Alignment.centerRight,
              child: Text(
                stale ? '配额快照可能已过期 · 点刷新更新' : _formatAsOf(asOfMs),
                style: TextStyle(
                  fontSize: 10,
                  color: stale ? ConduitColors.amber : ConduitColors.textMuted,
                ),
              ),
            ),
          ],
        ],
      );
    }

    if (localWindows.isNotEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              for (var i = 0; i < localWindows.take(2).length; i++) ...[
                if (i > 0) const SizedBox(width: 8),
                Expanded(child: _buildLocalTile(localWindows[i])),
              ],
            ],
          ),
          const SizedBox(height: 4),
          const Align(
            alignment: Alignment.centerRight,
            child: Text(
              '本机统计 · 无官方余量',
              style: TextStyle(fontSize: 10, color: ConduitColors.textMuted),
            ),
          ),
        ],
      );
    }

    return const SizedBox.shrink();
  }

  Widget _buildOfficialTile(QuotaWindow w) {
    final rem = w.remainingPercent.clamp(0.0, 100.0);
    final color = rem <= 15
        ? ConduitColors.rose
        : (rem <= 35 ? ConduitColors.amber : ConduitColors.emerald);
    final shortLabel = w.windowId.isNotEmpty ? w.windowId : w.label;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 7),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                '$shortLabel 剩 ${rem.toStringAsFixed(0)}%',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  fontWeight: FontWeight.w700,
                  color: color,
                ),
              ),
              const Spacer(),
              if (w.resetAtMs > 0)
                Text(
                  _formatReset(w.resetAtMs.toInt()),
                  style: const TextStyle(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
            ],
          ),
          const SizedBox(height: 5),
          ClipRRect(
            borderRadius: BorderRadius.circular(2),
            child: LinearProgressIndicator(
              value: rem / 100.0,
              minHeight: 4,
              backgroundColor: ConduitColors.canvas,
              color: color,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildLocalTile(QuotaWindow w) {
    final shortLabel = w.windowId.isNotEmpty ? w.windowId : w.label;
    final total =
        w.inputTokens.toInt() +
        w.cacheReadTokens.toInt() +
        w.outputTokens.toInt();
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 7),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Text(
        '$shortLabel 消耗 ${_fmtTokens(total)} · ${w.calls}次',
        style: ConduitTheme.monoStyle.copyWith(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: ConduitColors.textPrimary,
        ),
        overflow: TextOverflow.ellipsis,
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
    if (diff.inHours >= 24) return '${diff.inDays}d重置';
    if (diff.inHours > 0) return '${diff.inHours}h重置';
    return '${diff.inMinutes.clamp(1, 59)}m重置';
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
