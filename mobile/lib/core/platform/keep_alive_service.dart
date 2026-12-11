import 'package:flutter/services.dart';

/// Bridges the optional Android foreground keep-alive service
/// (`dev.conduit/keep_alive`) so users can opt into instant lock-screen
/// notifications over LAN without draining battery when disabled.
class KeepAliveService {
  static const MethodChannel _channel = MethodChannel('dev.conduit/keep_alive');

  Future<bool> setEnabled({
    required bool enabled,
    String hostName = '',
  }) async {
    try {
      final res = await _channel.invokeMethod<bool>(
        enabled ? 'start' : 'stop',
        enabled ? {'host_name': hostName} : null,
      );
      return res ?? false;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }

  Future<bool> openBatterySettings() async {
    try {
      final res = await _channel.invokeMethod<bool>('openBatterySettings');
      return res ?? false;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }
}
