import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';

class SingleFocusEffortRail extends StatelessWidget {
  const SingleFocusEffortRail({
    super.key,
    required this.modelId,
    required this.efforts,
    required this.activeIndex,
    required this.isDragging,
    required this.enabled,
    required this.onDragChanged,
    required this.onDragEnd,
    required this.onDragCancel,
    required this.onTapNode,
  });

  final String modelId;
  final List<ReasoningEffortOption> efforts;
  final int activeIndex;
  final bool isDragging;
  final bool enabled;
  final ValueChanged<int> onDragChanged;
  final ValueChanged<int> onDragEnd;
  final VoidCallback onDragCancel;
  final ValueChanged<int> onTapNode;

  int _indexFromDx(double dx, double width) {
    if (efforts.length <= 1 || width <= 0) return 0;
    const pad = 12.0;
    final usable = (width - pad * 2).clamp(1.0, double.infinity);
    final t = ((dx - pad) / usable).clamp(0.0, 1.0);
    return (t * (efforts.length - 1)).round().clamp(0, efforts.length - 1);
  }

  @override
  Widget build(BuildContext context) {
    final firstLabel = efforts.first.label.isNotEmpty
        ? efforts.first.label
        : efforts.first.id;
    final lastLabel = efforts.last.label.isNotEmpty
        ? efforts.last.label
        : efforts.last.id;
    final activeColor = enabled
        ? ConduitColors.accent
        : ConduitColors.textMuted;

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        LayoutBuilder(
          builder: (context, constraints) {
            final width = constraints.maxWidth;
            var lastDragIdx = activeIndex;

            return GestureDetector(
              key: Key('effort_rail_$modelId'),
              behavior: HitTestBehavior.opaque,
              onTapUp: enabled
                  ? (d) => onTapNode(_indexFromDx(d.localPosition.dx, width))
                  : null,
              onHorizontalDragStart: enabled
                  ? (d) {
                      lastDragIdx = _indexFromDx(d.localPosition.dx, width);
                      onDragChanged(lastDragIdx);
                    }
                  : null,
              onHorizontalDragUpdate: enabled
                  ? (d) {
                      lastDragIdx = _indexFromDx(d.localPosition.dx, width);
                      onDragChanged(lastDragIdx);
                    }
                  : null,
              onHorizontalDragEnd: enabled
                  ? (_) => onDragEnd(lastDragIdx)
                  : null,
              onHorizontalDragCancel: enabled ? onDragCancel : null,
              child: SizedBox(
                height: 36,
                width: width,
                child: Stack(
                  alignment: Alignment.center,
                  children: [
                    Positioned(
                      left: 12,
                      right: 12,
                      child: Container(
                        height: 2.5,
                        decoration: BoxDecoration(
                          color: ConduitColors.borderStrong.withValues(
                            alpha: 0.8,
                          ),
                          borderRadius: BorderRadius.circular(2),
                        ),
                      ),
                    ),
                    if (activeIndex > 0 && efforts.length > 1)
                      Positioned(
                        left: 12,
                        width:
                            ((width - 24) * activeIndex / (efforts.length - 1))
                                .clamp(0.0, width - 24),
                        child: Container(
                          height: 2.8,
                          decoration: BoxDecoration(
                            color: activeColor,
                            borderRadius: BorderRadius.circular(2),
                          ),
                        ),
                      ),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        for (var i = 0; i < efforts.length; i++)
                          GestureDetector(
                            key: Key('effort_node_${modelId}_${efforts[i].id}'),
                            behavior: HitTestBehavior.opaque,
                            onTap: enabled ? () => onTapNode(i) : null,
                            child: SizedBox(
                              width: 24,
                              height: 36,
                              child: Center(
                                child: i == activeIndex
                                    ? Container(
                                        width: isDragging ? 15 : 13,
                                        height: isDragging ? 15 : 13,
                                        decoration: BoxDecoration(
                                          color: activeColor,
                                          shape: BoxShape.circle,
                                          border: Border.all(
                                            color: ConduitColors.surface,
                                            width: 2,
                                          ),
                                          boxShadow: [
                                            BoxShadow(
                                              color: activeColor.withValues(
                                                alpha: 0.45,
                                              ),
                                              blurRadius: 8,
                                              spreadRadius: 1,
                                            ),
                                          ],
                                        ),
                                      )
                                    : (i < activeIndex
                                          ? Container(
                                              width: 7,
                                              height: 7,
                                              decoration: BoxDecoration(
                                                color: activeColor,
                                                shape: BoxShape.circle,
                                              ),
                                            )
                                          : Container(
                                              width: 6.5,
                                              height: 6.5,
                                              decoration: BoxDecoration(
                                                color: ConduitColors.surface,
                                                shape: BoxShape.circle,
                                                border: Border.all(
                                                  color:
                                                      ConduitColors.textMuted,
                                                  width: 1.4,
                                                ),
                                              ),
                                            )),
                              ),
                            ),
                          ),
                      ],
                    ),
                  ],
                ),
              ),
            );
          },
        ),
        if (efforts.length >= 2)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 6),
            child: Row(
              children: [
                Text(
                  firstLabel,
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
                const Spacer(),
                Text(
                  lastLabel,
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}
