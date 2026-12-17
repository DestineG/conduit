import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';

class AlwaysExpandedContextCard extends StatelessWidget {
  const AlwaysExpandedContextCard({super.key, required this.snapshot});

  final ContextUsageSnapshot snapshot;

  @override
  Widget build(BuildContext context) {
    final window = snapshot.contextWindowTokens.toInt();
    final used = snapshot.usedTokens.toInt();
    final rem = (window - used).clamp(0, window);
    final usedPct = snapshot.usedPercent.clamp(0.0, 100.0);
    final pctColor = usedPct >= 85
        ? ConduitColors.rose
        : (usedPct >= 70 ? ConduitColors.amber : ConduitColors.textPrimary);

    final input = snapshot.inputTokens.toInt();
    final cacheRead = snapshot.cacheReadTokens.toInt();
    final output = snapshot.outputTokens.toInt();
    final reasoning = snapshot.reasoningTokensAvailable
        ? snapshot.reasoningTokens.toInt()
        : 0;
    final totalInputSide = input + cacheRead;
    final cacheHitPct = totalInputSide > 0
        ? (cacheRead * 100.0 / totalInputSide)
        : 0.0;

    final denom = window > used ? window : (used > 0 ? used : 1);
    final fInput = input <= 0 ? 0 : ((input * 1000) ~/ denom).clamp(1, 1000);
    final fCache = cacheRead <= 0
        ? 0
        : ((cacheRead * 1000) ~/ denom).clamp(1, 1000);
    final fRem = (1000 - fInput - fCache).clamp(0, 1000);

    final hasSessionTotals =
        snapshot.sessionTotalInputTokens > 0 ||
        snapshot.sessionTotalCacheReadTokens > 0 ||
        snapshot.sessionTotalOutputTokens > 0;

    return Container(
      key: const Key('context_usage_panel'),
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                '上下文 ${usedPct.toStringAsFixed(0)}% · ${formatTokenCount(used)} / ${formatTokenCount(window)}',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                  color: pctColor,
                ),
              ),
              const Spacer(),
              Text(
                '剩 ${formatTokenCount(rem)}',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  color: ConduitColors.textSecondary,
                ),
              ),
            ],
          ),
          const SizedBox(height: 7),
          ClipRRect(
            borderRadius: BorderRadius.circular(3),
            child: SizedBox(
              height: 5,
              child: Row(
                children: [
                  if (fInput > 0)
                    Expanded(
                      flex: fInput,
                      child: Container(
                        color: usedPct >= 85
                            ? ConduitColors.rose
                            : ConduitColors.cyan,
                      ),
                    ),
                  if (fCache > 0)
                    Expanded(
                      flex: fCache,
                      child: Container(
                        color: usedPct >= 85
                            ? ConduitColors.rose.withValues(alpha: 0.7)
                            : (usedPct >= 70
                                  ? ConduitColors.amber
                                  : ConduitColors.emerald),
                      ),
                    ),
                  if (fRem > 0)
                    Expanded(
                      flex: fRem,
                      child: Container(color: ConduitColors.canvas),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            key: const Key('context_usage_details'),
            spacing: 10,
            runSpacing: 4,
            children: [
              _MiniStat(
                color: ConduitColors.cyan,
                label: '新 ${formatTokenCount(input)}',
              ),
              _MiniStat(
                color: ConduitColors.emerald,
                label:
                    '缓 ${formatTokenCount(cacheRead)}(${cacheHitPct.toStringAsFixed(0)}%)',
              ),
              _MiniStat(
                color: ConduitColors.violet,
                label: '出 ${formatTokenCount(output)}',
              ),
              _MiniStat(
                color: snapshot.reasoningTokensAvailable
                    ? ConduitColors.rose
                    : ConduitColors.textMuted,
                label: snapshot.reasoningTokensAvailable
                    ? '推 ${formatTokenCount(reasoning)}'
                    : '推 N/A',
              ),
            ],
          ),
          if (hasSessionTotals || snapshot.isWindowEstimated) ...[
            const SizedBox(height: 6),
            Row(
              children: [
                if (hasSessionTotals)
                  Expanded(
                    child: Text(
                      '累计: 输 ${formatTokenCount(snapshot.sessionTotalInputTokens.toInt())} · '
                      '缓 ${formatTokenCount(snapshot.sessionTotalCacheReadTokens.toInt())} · '
                      '出 ${formatTokenCount(snapshot.sessionTotalOutputTokens.toInt())}',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        color: ConduitColors.textMuted,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  )
                else
                  const Spacer(),
                if (snapshot.isWindowEstimated)
                  const Text(
                    '估算',
                    style: TextStyle(
                      fontSize: 10,
                      color: ConduitColors.textMuted,
                    ),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _MiniStat extends StatelessWidget {
  const _MiniStat({required this.color, required this.label});

  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 6,
          height: 6,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 4),
        Text(
          label,
          style: ConduitTheme.monoStyle.copyWith(
            fontSize: 10.5,
            color: ConduitColors.textSecondary,
          ),
        ),
      ],
    );
  }
}

class OfficialQuotaRow extends StatelessWidget {
  const OfficialQuotaRow({super.key, required this.windows});

  final List<QuotaWindow> windows;

  @override
  Widget build(BuildContext context) {
    return Row(
      key: const Key('official_quota_bar'),
      children: [
        for (var i = 0; i < windows.length; i++) ...[
          if (i > 0) const SizedBox(width: 8),
          Expanded(
            child: Builder(
              builder: (_) {
                final w = windows[i];
                final remPct = w.remainingPercent.clamp(0.0, 100.0);
                final color = remPct <= 15
                    ? ConduitColors.rose
                    : (remPct <= 35
                          ? ConduitColors.amber
                          : ConduitColors.emerald);
                final reset = formatResetCountdown(w.resetAtMs.toInt());
                return Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 7,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.surfaceElevated,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: Row(
                    children: [
                      Flexible(
                        child: Text(
                          '${w.label.isNotEmpty ? w.label : w.windowId} 剩 ${remPct.toStringAsFixed(0)}%',
                          style: ConduitTheme.monoStyle.copyWith(
                            fontSize: 11,
                            fontWeight: FontWeight.w600,
                            color: color,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (reset.isNotEmpty) ...[
                        const SizedBox(width: 4),
                        Text(
                          reset,
                          style: const TextStyle(
                            fontSize: 10,
                            color: ConduitColors.textMuted,
                          ),
                        ),
                      ],
                    ],
                  ),
                );
              },
            ),
          ),
        ],
      ],
    );
  }
}

class LocalTelemetryQuotaRow extends StatefulWidget {
  const LocalTelemetryQuotaRow({super.key, required this.windows});

  final List<QuotaWindow> windows;

  @override
  State<LocalTelemetryQuotaRow> createState() => _LocalTelemetryQuotaRowState();
}

class _LocalTelemetryQuotaRowState extends State<LocalTelemetryQuotaRow> {
  int? _expandedIndex;

  int _totalTokens(QuotaWindow w) =>
      w.inputTokens.toInt() +
      w.cacheReadTokens.toInt() +
      w.outputTokens.toInt();

  @override
  Widget build(BuildContext context) {
    final visible = widget.windows.take(2).toList();
    final expandedWindow =
        (_expandedIndex != null &&
            _expandedIndex! >= 0 &&
            _expandedIndex! < visible.length)
        ? visible[_expandedIndex!]
        : null;

    return Column(
      key: const Key('local_telemetry_quota_bar'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            for (var i = 0; i < visible.length; i++) ...[
              if (i > 0) const SizedBox(width: 8),
              Expanded(
                child: Builder(
                  builder: (_) {
                    final w = visible[i];
                    final selected = _expandedIndex == i;
                    final label = w.windowId.isNotEmpty ? w.windowId : w.label;
                    final total = _totalTokens(w);
                    return InkWell(
                      key: Key('local_quota_pill_${w.windowId}'),
                      borderRadius: BorderRadius.circular(8),
                      onTap: () =>
                          setState(() => _expandedIndex = selected ? null : i),
                      child: Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 10,
                          vertical: 7,
                        ),
                        decoration: BoxDecoration(
                          color: selected
                              ? ConduitColors.cyan.withValues(alpha: 0.1)
                              : ConduitColors.surfaceElevated,
                          borderRadius: BorderRadius.circular(8),
                          border: Border.all(
                            color: selected
                                ? ConduitColors.cyan.withValues(alpha: 0.45)
                                : ConduitColors.border,
                          ),
                        ),
                        child: Row(
                          children: [
                            Expanded(
                              child: Text(
                                '$label 消耗 ${formatTokenCount(total)} · ${w.calls}次',
                                style: ConduitTheme.monoStyle.copyWith(
                                  fontSize: 11,
                                  fontWeight: FontWeight.w600,
                                  color: ConduitColors.textPrimary,
                                ),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            Icon(
                              selected
                                  ? Icons.expand_less_rounded
                                  : Icons.expand_more_rounded,
                              size: 14,
                              color: ConduitColors.textMuted,
                            ),
                          ],
                        ),
                      ),
                    );
                  },
                ),
              ),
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
        AnimatedSize(
          duration: const Duration(milliseconds: 180),
          curve: Curves.easeOutCubic,
          child: expandedWindow == null
              ? const SizedBox.shrink()
              : Container(
                  key: const Key('local_quota_breakdown'),
                  width: double.infinity,
                  margin: const EdgeInsets.only(top: 6),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 8,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.canvas,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Wrap(
                        spacing: 10,
                        runSpacing: 4,
                        children: [
                          _MiniStat(
                            color: ConduitColors.cyan,
                            label:
                                '输 ${formatTokenCount(expandedWindow.inputTokens.toInt())}',
                          ),
                          _MiniStat(
                            color: ConduitColors.emerald,
                            label:
                                '缓 ${formatTokenCount(expandedWindow.cacheReadTokens.toInt())}',
                          ),
                          _MiniStat(
                            color: ConduitColors.violet,
                            label:
                                '出 ${formatTokenCount(expandedWindow.outputTokens.toInt())}',
                          ),
                          if (expandedWindow.cacheHitRate > 0)
                            _MiniStat(
                              color: ConduitColors.amber,
                              label:
                                  '命中 ${(expandedWindow.cacheHitRate * 100).toStringAsFixed(0)}%',
                            ),
                        ],
                      ),
                      if (expandedWindow.byModel.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        const Divider(height: 1, color: ConduitColors.border),
                        const SizedBox(height: 6),
                        for (final m in expandedWindow.byModel.take(5))
                          Padding(
                            padding: const EdgeInsets.only(bottom: 3),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    m.displayLabel.isNotEmpty
                                        ? m.displayLabel
                                        : m.modelId,
                                    style: ConduitTheme.monoStyle.copyWith(
                                      fontSize: 10.5,
                                      color: ConduitColors.textSecondary,
                                    ),
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                ),
                                const SizedBox(width: 8),
                                Text(
                                  '${formatTokenCount(m.inputTokens.toInt() + m.cacheReadTokens.toInt() + m.outputTokens.toInt())} · ${m.calls}次',
                                  style: ConduitTheme.monoStyle.copyWith(
                                    fontSize: 10.5,
                                    color: ConduitColors.textMuted,
                                  ),
                                ),
                              ],
                            ),
                          ),
                      ],
                    ],
                  ),
                ),
        ),
      ],
    );
  }
}

String formatTokenCount(int count) {
  if (count >= 1000000) {
    return '${(count / 1000000).toStringAsFixed(2)}M';
  }
  if (count >= 1000) {
    return '${(count / 1000).toStringAsFixed(1)}K';
  }
  return '$count';
}

String formatResetCountdown(int resetAtMs) {
  if (resetAtMs <= 0) return '';
  final diff = DateTime.fromMillisecondsSinceEpoch(resetAtMs)
      .difference(DateTime.now());
  if (diff.isNegative) return '即将重置';
  final hours = diff.inHours;
  final minutes = diff.inMinutes % 60;
  if (hours >= 24) return '${hours ~/ 24}d';
  if (hours > 0) return '${hours}h';
  return '${minutes.clamp(1, 59)}m';
}
