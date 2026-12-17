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
    this.badges,
  });
  final Map<T, String> options;
  final T value;
  final ValueChanged<T>? onChanged;
  final Map<T, int>? badges;
  final bool scroll;
  final Key Function(T)? segmentKey;
  Widget segment(ConduitPalette p, T key, String label) {
    final active = value == key;
    final count = badges?[key] ?? 0;
    return Semantics(
      key: segmentKey?.call(key),
      selected: active,
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onChanged == null ? null : () => onChanged!(key),
        child: Container(
          decoration: BoxDecoration(
            color: active ? p.segmentActive : Colors.transparent,
            border: active && p.brightness == Brightness.dark
                ? Border.all(color: p.borderStrong)
                : null,
            boxShadow: active && p.brightness == Brightness.light
                ? [
                    BoxShadow(
                      color: p.scrim.withValues(alpha: .08),
                      blurRadius: 4,
                      offset: const Offset(0, 1),
                    ),
                  ]
                : null,
            borderRadius: BorderRadius.circular(7),
          ),
          padding: EdgeInsets.symmetric(horizontal: scroll ? 10 : 3),
          alignment: Alignment.center,
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  label,
                  maxLines: 1,
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: active ? FontWeight.w700 : FontWeight.w600,
                    color: active ? p.textPrimary : p.textSecondary,
                  ),
                ),
                if (!active && count > 0) ...[
                  const SizedBox(width: 4),
                  Icon(Icons.circle, size: 6, color: p.emerald),
                  Text(
                    ' $count',
                    key: ValueKey('attention_$key'),
                    style: ConduitTheme.tabularMonoStyle.copyWith(
                      fontSize: 11,
                      color: p.textSecondary,
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final p = context.palette;
    final row = Row(
      mainAxisSize: MainAxisSize.min,
      children: options.entries.map((entry) {
        final item = segment(p, entry.key, entry.value);
        return scroll ? item : Expanded(child: item);
      }).toList(),
    );
    return Container(
      height: 40,
      padding: const EdgeInsets.all(3),
      decoration: BoxDecoration(
        color: p.surfaceElevated,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: p.border),
      ),
      child: scroll
          ? SingleChildScrollView(scrollDirection: Axis.horizontal, child: row)
          : row,
    );
  }
}
