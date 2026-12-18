import 'package:flutter/services.dart';

import 'file_transfer_result.dart';
export 'file_transfer_result.dart';

class FileTransferService {
  FileTransferService({MethodChannel? channel})
    : _channel = channel ?? const MethodChannel(channelName);

  static const String channelName = 'dev.conduit/file_transfer';
  final MethodChannel _channel;

  Future<String?> getDownloadCacheDir() async {
    try {
      return await _channel.invokeMethod<String>('getDownloadCacheDir');
    } on PlatformException {
      return null;
    } on MissingPluginException {
      return null;
    }
  }

  Future<Map<Object?, Object?>> _invoke(
    String method,
    String path,
    String filename,
    String mime,
    int? size,
  ) async {
    try {
      final value = await _channel.invokeMethod<Object>(method, {
        'source_path': path,
        'filename': filename,
        'mime_type': mime,
        'expected_size': ?size,
      });
      if (value is Map) return value;
      return {
        'ok': value == true,
        'chooser_launched': value == true,
        'cancelled': value == false && method == 'saveFile',
      };
    } on PlatformException catch (e) {
      return {'error_code': e.code, 'error_message': e.message};
    } on MissingPluginException {
      return {'error_code': 'UNAVAILABLE', 'error_message': '此设备暂不支持文件传输'};
    }
  }

  String _message(Map<Object?, Object?> result, String fallback) {
    final message = result['error_message']?.toString().trim() ?? '';
    return message.isNotEmpty ||
            (result['ok'] == true && result['chooser_launched'] != false)
        ? message
        : fallback;
  }

  Future<FileSaveResult> saveFileToDevice({
    required String sourcePath,
    required String filename,
    required String mimeType,
    int? expectedSize,
  }) async {
    final r = await _invoke(
      'saveFile',
      sourcePath,
      filename,
      mimeType,
      expectedSize,
    );
    return FileSaveResult(
      ok: r['ok'] == true,
      cancelled: r['cancelled'] == true,
      alreadySaved: r['already_saved'] == true,
      appSpecific: r['app_specific'] == true,
      displayPath: r['display_path']?.toString() ?? '',
      uri: r['uri']?.toString() ?? '',
      errorCode: r['error_code']?.toString() ?? '',
      errorMessage: _message(r, '保存失败，请检查存储空间'),
    );
  }

  Future<FileShareResult> shareFile({
    required String sourcePath,
    required String filename,
    required String mimeType,
    int? expectedSize,
  }) async {
    final r = await _invoke(
      'shareFile',
      sourcePath,
      filename,
      mimeType,
      expectedSize,
    );
    final launched = (r['chooser_launched'] ?? r['ok']) == true;
    return FileShareResult(
      ok: r['ok'] == true && launched,
      chooserLaunched: launched,
      errorCode: r['error_code']?.toString() ?? '',
      errorMessage: _message(r, '无法打开系统分享'),
    );
  }
}
