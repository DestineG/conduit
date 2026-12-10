import 'package:flutter/services.dart';

/// Native Android bridge (`dev.conduit/file_transfer`) for zero-permission
/// `ACTION_CREATE_DOCUMENT` save-to-device and `FileProvider` system sharing.
class FileTransferService {
  FileTransferService({MethodChannel? channel})
      : _channel = channel ?? const MethodChannel(channelName);

  static const String channelName = 'dev.conduit/file_transfer';

  final MethodChannel _channel;

  /// Opens the Android system "Save As" document picker (`ACTION_CREATE_DOCUMENT`)
  /// and copies [sourcePath] to the user-selected destination.
  /// Returns `true` if saved, `false` if cancelled.
  Future<bool> saveFileToDevice({
    required String sourcePath,
    required String filename,
    required String mimeType,
  }) async {
    try {
      final ok = await _channel.invokeMethod<bool>('saveFile', {
        'source_path': sourcePath,
        'filename': filename,
        'mime_type': mimeType,
      });
      return ok == true;
    } catch (_) {
      return false;
    }
  }

  /// Opens the Android system share sheet (`ACTION_SEND`) via `FileProvider`.
  Future<bool> shareFile({
    required String sourcePath,
    required String filename,
    required String mimeType,
  }) async {
    try {
      final ok = await _channel.invokeMethod<bool>('shareFile', {
        'source_path': sourcePath,
        'filename': filename,
        'mime_type': mimeType,
      });
      return ok == true;
    } catch (_) {
      return false;
    }
  }
}
