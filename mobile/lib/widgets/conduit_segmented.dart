import 'package:material_ui/material_ui.dart';

import '../theme/conduit_theme.dart';

class ConduitSegmentedControl<T> extends StatelessWidget {
  const ConduitSegmentedControl({
    super.key,
    required this.options,
    required this.value,
    required this.onChanged,
    this.scroll = false,
    this.segmentKey,
  });
  final Map<T, String> options;
  final T value;
  final ValueChanged<T>? onChanged;
  final bool scroll;
  final Key Function(T)? segmentKey;
  Widget segment(T key, String label) {
    final active = value == key;
    return Semantics(
      key: segmentKey?.call(key),
      selected: active,
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onChanged == null ? null : () => onChanged!(key),
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 160),
          curve: Curves.easeOutCubic,
          decoration: BoxDecoration(
            color: active ? ConduitColors.surfaceHover : Colors.transparent,
            borderRadius: BorderRadius.circular(7),
          ),
          padding: EdgeInsets.symmetric(horizontal: scroll ? 10 : 3),
          alignment: Alignment.center,
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Text(
              label,
              maxLines: 1,
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: active
                    ? ConduitColors.textPrimary
                    : ConduitColors.textSecondary,
              ),
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final row = Row(
      mainAxisSize: MainAxisSize.min,
      children: options.entries.map((entry) {
        final item = segment(entry.key, entry.value);
        return scroll ? item : Expanded(child: item);
      }).toList(),
    );
    return Container(
      height: 40,
      padding: const EdgeInsets.all(3),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: scroll
          ? SingleChildScrollView(scrollDirection: Axis.horizontal, child: row)
          : row,
    );
  }
}
