import 'package:material_ui/material_ui.dart';

import '../theme/conduit_theme.dart';

class ConduitSheetFrame extends StatelessWidget {
  const ConduitSheetFrame({super.key, this.header, required this.child});
  final Widget? header;
  final Widget child;
  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: const BorderRadius.vertical(top: Radius.circular(20)),
    child: Material(
      color: ConduitColors.surface,
      child: DecoratedBox(
        decoration: const BoxDecoration(
          border: Border(
            top: BorderSide(color: ConduitColors.borderStrong, width: .8),
          ),
        ),
        child: SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 36,
                height: 4,
                margin: const EdgeInsets.symmetric(vertical: 10),
                decoration: BoxDecoration(
                  color: ConduitColors.borderStrong,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
              if (header != null)
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 16),
                  child: header,
                ),
              Flexible(child: child),
            ],
          ),
        ),
      ),
    ),
  );
}
