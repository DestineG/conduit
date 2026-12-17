import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../accounts/account_presentation.dart';
import '../../accounts/account_quota_strip.dart';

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
  String compact(int n) =>
      n >= 1000 ? '${(n / 1000).toStringAsFixed(n >= 10000 ? 0 : 1)}K' : '$n';
  @override
  Widget build(BuildContext context) {
    final s = widget.snapshot;
    final p = context.palette;
    final group = quotaGroupForModel(
      widget.official.map((w) => w.groupLabel),
      widget.draftModelId,
      knownModel: widget.knownModel,
    );
    final matches = widget.official
        .where((w) => quotaGroupTitle(w.groupLabel) == group)
        .toList();
    final canToggle =
        matches.isNotEmpty && matches.length < widget.official.length;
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
                          '上下文 ${compact(s.usedTokens.toInt())} / ${compact(s.contextWindowTokens.toInt())} · ${pct.round()}%',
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
            if (quotas)
              AccountQuotaStrip(
                officialWindows: canToggle && !showAll
                    ? matches
                    : widget.official,
                tileColor: p.surface,
                tileBorderColor: p.border,
                groupAction: !canToggle
                    ? null
                    : InkWell(
                        onTap: () => setState(() => showAll = !showAll),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4),
                          child: Text(
                            showAll ? '收起 ▴' : '全部额度 ▾',
                            style: TextStyle(
                              fontSize: 11,
                              color: p.textSecondary,
                            ),
                          ),
                        ),
                      ),
                localWindows: widget.local,
              ),
          ],
        ),
      ),
    );
  }
}
