import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';
import 'effort_rail.dart';

class FocusModelRow extends StatelessWidget {
  const FocusModelRow({
    super.key,
    required this.model,
    required this.isSelected,
    required this.selectedEffortId,
    required this.draggingIndex,
    required this.readOnly,
    required this.onTapRow,
    required this.onDragChanged,
    required this.onDragEnd,
    required this.onDragCancel,
    required this.onTapNode,
  });

  final ModelDescriptor model;
  final bool isSelected;
  final String selectedEffortId;
  final int? draggingIndex;
  final bool readOnly;
  final VoidCallback onTapRow;
  final ValueChanged<int> onDragChanged;
  final ValueChanged<int> onDragEnd;
  final VoidCallback onDragCancel;
  final ValueChanged<int> onTapNode;

  @override
  Widget build(BuildContext context) {
    final efforts = model.reasoningEfforts;
    final enabled = !readOnly && model.available;
    final name = model.displayName.isNotEmpty
        ? model.displayName
        : model.modelId;

    var activeIdx = 0;
    if (draggingIndex != null) {
      activeIdx = draggingIndex!;
    } else if (efforts.isNotEmpty) {
      activeIdx = efforts.indexWhere((e) => e.id == selectedEffortId);
      if (activeIdx < 0) activeIdx = 0;
    }

    final activeEffortLabel =
        (efforts.isNotEmpty && activeIdx >= 0 && activeIdx < efforts.length)
        ? (efforts[activeIdx].label.isNotEmpty
              ? efforts[activeIdx].label
              : efforts[activeIdx].id)
        : '';

    return AnimatedSize(
      duration: const Duration(milliseconds: 200),
      curve: Curves.easeOutCubic,
      alignment: Alignment.topCenter,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        curve: Curves.easeOutCubic,
        decoration: isSelected
            ? BoxDecoration(
                color: ConduitColors.accent.withValues(alpha: 0.11),
                borderRadius: BorderRadius.circular(13),
                border: Border.all(
                  color: ConduitColors.accent.withValues(alpha: 0.42),
                ),
              )
            : BoxDecoration(
                color: Colors.transparent,
                borderRadius: BorderRadius.circular(10),
              ),
        child: isSelected
            ? Padding(
                padding: EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: efforts.isEmpty ? 12 : 11,
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      key: Key('model_option_${model.modelId}'),
                      children: [
                        Container(
                          width: 6,
                          height: 6,
                          decoration: BoxDecoration(
                            color: readOnly
                                ? ConduitColors.textMuted
                                : ConduitColors.accent,
                            shape: BoxShape.circle,
                          ),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            name,
                            style: const TextStyle(
                              fontSize: 14.5,
                              fontWeight: FontWeight.w700,
                              color: ConduitColors.textPrimary,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        if (efforts.isEmpty)
                          const Icon(
                            Icons.check_rounded,
                            size: 18,
                            color: ConduitColors.accent,
                          )
                        else if (activeEffortLabel.isNotEmpty)
                          Container(
                            key: Key('active_effort_badge_${model.modelId}'),
                            padding: const EdgeInsets.symmetric(
                              horizontal: 8,
                              vertical: 2,
                            ),
                            decoration: BoxDecoration(
                              color:
                                  (readOnly
                                          ? ConduitColors.textMuted
                                          : ConduitColors.accent)
                                      .withValues(alpha: 0.18),
                              borderRadius: BorderRadius.circular(6),
                            ),
                            child: Text(
                              activeEffortLabel,
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 11,
                                fontWeight: FontWeight.w700,
                                color: readOnly
                                    ? ConduitColors.textSecondary
                                    : ConduitColors.accent,
                              ),
                            ),
                          ),
                      ],
                    ),
                    if (efforts.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      SingleFocusEffortRail(
                        modelId: model.modelId,
                        efforts: efforts,
                        activeIndex: activeIdx,
                        isDragging: draggingIndex != null,
                        enabled: enabled,
                        onDragChanged: onDragChanged,
                        onDragEnd: onDragEnd,
                        onDragCancel: onDragCancel,
                        onTapNode: onTapNode,
                      ),
                    ],
                  ],
                ),
              )
            : InkWell(
                key: Key('model_option_${model.modelId}'),
                borderRadius: BorderRadius.circular(10),
                onTap: enabled ? onTapRow : null,
                child: SizedBox(
                  height: 44,
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                    child: Row(
                      children: [
                        Expanded(
                          child: Text(
                            name,
                            style: TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w400,
                              color: model.available
                                  ? const Color(0xFFCBD5E1)
                                  : ConduitColors.textMuted,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        if (efforts.isNotEmpty) ...[
                          const SizedBox(width: 8),
                          Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              for (var i = 0; i < efforts.length; i++)
                                Container(
                                  width: 4.5,
                                  height: 4.5,
                                  margin: EdgeInsets.only(left: i == 0 ? 0 : 5),
                                  decoration: BoxDecoration(
                                    color: ConduitColors.textMuted.withValues(
                                      alpha: 0.45,
                                    ),
                                    shape: BoxShape.circle,
                                  ),
                                ),
                            ],
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
              ),
      ),
    );
  }
}
