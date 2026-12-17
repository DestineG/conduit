import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../theme/conduit_theme.dart';
import 'effort_rail.dart';

class ModelList extends StatelessWidget {
  const ModelList({
    super.key,
    required this.models,
    required this.selected,
    required this.effort,
    required this.readOnly,
    required this.onSelect,
  });
  final List<ModelDescriptor> models;
  final String selected, effort;
  final bool readOnly;
  final void Function(ModelDescriptor, String?) onSelect;
  String family(ModelDescriptor m) {
    final name = (m.displayName.isEmpty ? m.modelId : m.displayName).trim();
    return name.split(RegExp(r'[ ._(/-]')).first;
  }

  @override
  Widget build(BuildContext context) {
    final groups = <String, List<ModelDescriptor>>{};
    for (final m in models) {
      (groups[family(m)] ??= []).add(m);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final g in groups.entries) ...[
          if (groups.length > 1 &&
              (g.value.length > 1 || g.value.first.displayName != g.key))
            Padding(
              padding: const EdgeInsets.fromLTRB(10, 14, 0, 4),
              child: Text(
                g.key,
                style: TextStyle(
                  color: context.palette.textMuted,
                  fontSize: 12,
                ),
              ),
            ),
          for (final m in g.value) _row(context, m),
        ],
      ],
    );
  }

  Widget _row(BuildContext context, ModelDescriptor m) {
    final active = m.modelId == selected;
    final enabled = m.available && !readOnly;
    return Material(
      color: active ? context.palette.surfaceHover : Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: active
            ? BorderSide(color: context.palette.borderStrong)
            : BorderSide.none,
      ),
      child: Column(
        children: [
          InkWell(
            key: Key('model_option_${m.modelId}'),
            onTap: enabled ? () => onSelect(m, null) : null,
            child: Container(
              constraints: const BoxConstraints(minHeight: 48),
              padding: const EdgeInsets.symmetric(horizontal: 12),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      m.displayName.isEmpty ? m.modelId : m.displayName,
                      style: TextStyle(
                        color: m.available
                            ? context.palette.textPrimary
                            : context.palette.textMuted,
                        fontSize: 14,
                      ),
                    ),
                  ),
                  if (active)
                    Icon(
                      Icons.check_rounded,
                      color: context.palette.accent,
                      size: 19,
                    ),
                ],
              ),
            ),
          ),
          if (active && m.reasoningEfforts.isNotEmpty)
            Padding(
              padding: const EdgeInsets.fromLTRB(9, 0, 9, 10),
              child: EffortRail(
                model: m,
                value: effort,
                onChanged: enabled ? (id) => onSelect(m, id) : null,
              ),
            ),
        ],
      ),
    );
  }
}
