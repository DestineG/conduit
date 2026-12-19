import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../accounts/account_presentation.dart';
import '../../accounts/account_quota_strip.dart';
import '../../usage/compact_tokens.dart';

class ContextQuotaCard extends StatefulWidget {
  const ContextQuotaCard({
    super.key,
    required this.snapshot,
    this.draftModelId = '',
    this.knownModel = false,
    required this.official,
    required this.local,
  });
  final String draftModelId;
  final bool knownModel;
  final ContextUsageSnapshot? snapshot;
  final List<QuotaWindow> official, local;
  @override
  State<ContextQuotaCard> createState() => _ContextQuotaCardState();
}

class _ContextQuotaCardState extends State<ContextQuotaCard> {
  bool expanded = false;
  bool showAll = false;
  Widget _summary(
    BuildContext context,
    String? group,
    List<QuotaWindow> matches,
  ) {
    final p = context.palette;
    final local = widget.official.isEmpty;
    final windows = matches.isEmpty ? widget.official : matches;
    final title = local
        ? '本机统计 · 无官方余量'
        : group ??
              (windows.map(quotaGroupTitle).toSet().length == 1
                  ? quotaGroupTitle(windows.first)
                  : '额度');
    final style = TextStyle(fontSize: 11, height: 1.2, color: p.textSecondary);
    TextSpan badge(QuotaWindow w) {
      final label = (w.label.isEmpty ? w.windowId : w.label)
          .replaceAll(' 小时', 'h')
          .replaceAll(' 天', 'd');
      final rem = w.remainingPercent.clamp(0, 100);
      final value = w.disabled ? '—' : '${rem.round()}%';
      final color = w.disabled
          ? p.textMuted
          : rem == 0
          ? p.rose
          : rem <= 25
          ? p.amber
          : p.accent;
      return TextSpan(
        text: '$label $value',
        style: style.copyWith(color: color),
      );
    }

    return Row(
      children: [
        if (!showAll && local)
          Expanded(
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: Row(
                children: [
                  Text(title, style: style),
                  for (final w in widget.local)
                    Padding(
                      padding: const EdgeInsets.only(left: 10),
                      child: Text(
                        '${w.label.isEmpty ? w.windowId : w.label} 消耗 ${formatCompactTokens((w.inputTokens + w.cacheReadTokens + w.outputTokens).toInt())} · ${w.calls}次',
                        style: style,
                      ),
                    ),
                ],
              ),
            ),
          )
        else if (!showAll) ...[
          if (title.isNotEmpty)
            Flexible(
              child: Text(
                title,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: style,
              ),
            ),
          const SizedBox(width: 4),
          Expanded(
            flex: 2,
            child: Text.rich(
              TextSpan(
                style: style,
                children: [
                  badge(windows.first),
                  if (windows.length > 1) ...[
                    const TextSpan(text: ' · '),
                    badge(windows[1]),
                  ],
                ],
              ),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ),
        ] else
          const Spacer(),
        InkWell(
          onTap: () => setState(() => showAll = !showAll),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 4, horizontal: 2),
            child: Text(showAll ? '收起 ▴' : '全部额度 ▾', style: style),
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final s = widget.snapshot;
    final p = context.palette;
    final group = quotaGroupForModel(
      widget.official.map(quotaGroupTitle),
      widget.draftModelId,
      knownModel: widget.knownModel,
    );
    final matches = widget.official
        .where((w) => quotaGroupTitle(w) == group)
        .toList();
    final pct = s?.usedPercent.clamp(0.0, 100.0) ?? 0;
    final quotas = widget.official.isNotEmpty || widget.local.isNotEmpty;
    if (s == null && !quotas) return const SizedBox.shrink();
    return Material(
      color: context.palette.surfaceElevated,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: p.border),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        child: Column(
          children: [
            if (s != null) ...[
              InkWell(
                onTap: () => setState(() => expanded = !expanded),
                child: Row(
                  children: [
                    Expanded(
                      child: FittedBox(
                        fit: BoxFit.scaleDown,
                        alignment: Alignment.centerLeft,
                        child: Text(
                          '上下文 ${formatCompactTokens(s.usedTokens.toInt())} / ${formatCompactTokens(s.contextWindowTokens.toInt())} · ${s.isWindowEstimated ? '~' : ''}${pct.round()}%',
                          style: ConduitTheme.tabularMonoStyle.copyWith(
                            fontSize: 12,
                          ),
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
              if (quotas) const SizedBox(height: 4),
            ],
            if (quotas) _summary(context, group, matches),
            if (quotas && showAll)
              AccountQuotaStrip(
                officialWindows: widget.official,
                tileColor: p.surface,
                tileBorderColor: p.border,
                localWindows: widget.local,
              ),
          ],
        ),
      ),
    );
  }
}
