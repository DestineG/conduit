import 'package:material_ui/material_ui.dart';

// clearSnackBars drops queued bars without completing their closed futures.
final _pendingClose = Expando<VoidCallback>();

/// Displays an immediately responsive SnackBar by clearing any queued
/// SnackBars first, preventing stale FIFO backlog across rapid actions.
void showConduitSnackBar(
  ScaffoldMessengerState messenger,
  String message, {
  SnackBarAction? action,
  Duration? duration,
  Color? backgroundColor,
  VoidCallback? onClosed,
}) {
  _pendingClose[messenger]?.call();
  messenger.clearSnackBars();
  final controller = messenger.showSnackBar(
    SnackBar(
      content: Text(message),
      action: action,
      backgroundColor: backgroundColor,
      duration:
          duration ??
          (action != null
              ? const Duration(milliseconds: 3500)
              : const Duration(milliseconds: 2200)),
    ),
  );
  if (onClosed == null) return;
  var closed = false;
  void closeOnce() {
    if (closed) return;
    closed = true;
    _pendingClose[messenger] = null;
    onClosed();
  }

  _pendingClose[messenger] = closeOnce;
  controller.closed.then((_) => closeOnce());
}
