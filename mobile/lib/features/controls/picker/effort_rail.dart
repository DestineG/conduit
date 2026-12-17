import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../widgets/conduit_segmented.dart';

class EffortRail extends StatelessWidget {
  const EffortRail({
    super.key,
    required this.model,
    required this.value,
    required this.onChanged,
  });
  final ModelDescriptor model;
  final String value;
  final ValueChanged<String>? onChanged;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, bounds) {
      final options = model.reasoningEfforts;
      void choose(Offset pos) {
        final index = (pos.dx * options.length / bounds.maxWidth).floor().clamp(
          0,
          options.length - 1,
        );
        onChanged?.call(options[index].id);
      }

      return GestureDetector(
        onHorizontalDragUpdate: onChanged == null
            ? null
            : (event) => choose(event.localPosition),
        child: ConduitSegmentedControl<String>(
          value: value,
          options: {
            for (final e in options)
              e.id: e.label.isNotEmpty
                  ? e.label
                  : const {
                          'low': 'Low',
                          'medium': 'Medium',
                          'high': 'High',
                          'xhigh': 'XHigh',
                        }[e.id] ??
                        e.id,
          },
          segmentKey: (id) => Key('effort_node_${model.modelId}_$id'),
          onChanged: onChanged,
        ),
      );
    },
  );
}
