import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../usage/compact_tokens.dart';
import 'account_presentation.dart';

/// Reusable dual-mode quota strip for `AccountRow` (official remaining % bars
/// OR honest local-telemetry token counters with zero fabricated percentages).
class AccountQuotaStrip extends StatelessWidget {
  const AccountQuotaStrip({
    super.key,
    required this.officialWindows,
    required this.localWindows,
    this.asOfMs = 0,
    this.stale = false,
    this.tileColor,
    this.tileBorderColor,
    this.groupAction,
  });

  final List<QuotaWindow> officialWindows;
  final List<QuotaWindow> localWindows;
  final int asOfMs;
  final bool stale;
  final Color? tileColor, tileBorderColor;
  final Widget? groupAction;

  @override
  Widget build(BuildContext context) {
    final official = officialWindows.isNotEmpty;
    final groups = <String, List<QuotaWindow>>{};
    for (final w in official ? officialWindows : localWindows) {
      (groups[quotaGroupTitle(w.groupLabel)] ??= []).add(w);
    }
    return LayoutBuilder(
      builder: (context, bounds) {
        final stack =
            bounds.maxWidth < 280 ||
            MediaQuery.textScalerOf(context).scale(12) > 18;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final group in groups.entries) ...[
              if (group.key.isNotEmpty)
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        group.key,
                        style: TextStyle(
                          fontSize: 11,
                          color: context.palette.textSecondary,
                        ),
                      ),
                    ),
                    if (group.key == groups.keys.first && groupAction != null)
                      groupAction!,
                  ],
                ),
              for (int i = 0; i < group.value.length; i += stack ? 1 : 2)
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: 2),
                  child: stack || i + 1 == group.value.length
                      ? _tile(context, group.value[i], official)
                      : Table(
                          defaultVerticalAlignment:
                              TableCellVerticalAlignment.fill,
                          columnWidths: const {1: FixedColumnWidth(8)},
                          children: [
                            TableRow(
                              children: [
                                // A row of only fill cells collapses. Measure each tile then stretch to the taller one.
                                TableCell(
                                  verticalAlignment: TableCellVerticalAlignment
                                      .intrinsicHeight,
                                  child: _tile(
                                    context,
                                    group.value[i],
                                    official,
                                  ),
                                ),
                                const SizedBox.shrink(),
                                TableCell(
                                  verticalAlignment: TableCellVerticalAlignment
                                      .intrinsicHeight,
                                  child: _tile(
                                    context,
                                    group.value[i + 1],
                                    official,
                                  ),
                                ),
                              ],
                            ),
                          ],
                        ),
                ),
            ],
            if (official && (asOfMs > 0 || stale))
              Text(
                stale ? '配额快照可能已过期 · 点刷新更新' : quotaUpdated(asOfMs),
                style: ConduitTheme.tabularMonoStyle.copyWith(
                  fontSize: 10,
                  color: stale
                      ? context.palette.amber
                      : context.palette.textMuted,
                ),
              ),
            if (!official && localWindows.isNotEmpty)
              Text(
                '本机统计 · 无官方余量',
                style: TextStyle(
                  fontSize: 10,
                  color: context.palette.textMuted,
                ),
              ),
          ],
        );
      },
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
    final total = formatCompactTokens(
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
        color: tileColor ?? context.palette.surfaceElevated,
        border: tileBorderColor == null
            ? null
            : Border.all(color: tileBorderColor!),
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
              Row(
                children: [
                  Expanded(
                    child: Text(
                      label,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w500,
                        color: context.palette.textSecondary,
                      ),
                    ),
                  ),
                  Flexible(
                    child: Align(
                      alignment: Alignment.centerRight,
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        child: Text(
                          !official
                              ? '${w.calls}次'
                              : w.disabled
                              ? '暂不适用'
                              : '${rem.round()}%',
                          style: !official
                              ? muted
                              : w.disabled
                              ? TextStyle(
                                  fontSize: 12,
                                  color: context.palette.textMuted,
                                )
                              : style.copyWith(
                                  fontSize: 14,
                                  fontWeight: FontWeight.w700,
                                  color: color,
                                ),
                        ),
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
              else ...[
                const SizedBox(height: 5),
                if (w.disabled)
                  Container(height: 3, color: context.palette.border)
                else
                  LinearProgressIndicator(
                    value: rem / 100,
                    color: color,
                    backgroundColor: context.palette.borderStrong,
                    minHeight: 3,
                    borderRadius: BorderRadius.circular(3),
                  ),
                if (!w.disabled && w.resetAtMs > 0)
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
}
