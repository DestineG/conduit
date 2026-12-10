import 'package:material_ui/material_ui.dart';

import '../theme/conduit_theme.dart';

/// Refined dark-mode scrollbar with thin pill thumb, subtle auto-fade,
/// interactive dragging, and `depth == 0` guard so nested horizontal code/diff
/// scrollers never hijack the outer vertical scrollbar.
class ConduitScrollbar extends StatelessWidget {
  const ConduitScrollbar({
    super.key,
    this.controller,
    required this.child,
  });

  final ScrollController? controller;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return RawScrollbar(
      controller: controller,
      thickness: 3.5,
      radius: const Radius.circular(999),
      thumbColor: ConduitColors.textMuted.withValues(alpha: 0.48),
      fadeDuration: const Duration(milliseconds: 250),
      timeToFade: const Duration(milliseconds: 800),
      interactive: true,
      notificationPredicate: (notification) => notification.depth == 0,
      child: child,
    );
  }
}
