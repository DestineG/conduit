import 'package:material_ui/material_ui.dart';

/// Displays an immediately responsive SnackBar by clearing any queued
/// SnackBars first, preventing stale FIFO backlog across rapid actions.
void showConduitSnackBar(
  ScaffoldMessengerState messenger,
  String message, {
  SnackBarAction? action,
  Duration? duration,
  Color? backgroundColor,
}) {
  messenger
    ..clearSnackBars()
    ..showSnackBar(
      SnackBar(
        content: Text(message),
        action: action,
        backgroundColor: backgroundColor,
        duration: duration ??
            (action != null
                ? const Duration(milliseconds: 3500)
                : const Duration(milliseconds: 2200)),
      ),
    );
}
