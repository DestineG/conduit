import 'package:conduit_mobile/core/platform/file_transfer_service.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const channel = MethodChannel(FileTransferService.channelName);
  final messenger =
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
  final service = FileTransferService();
  tearDown(() => messenger.setMockMethodCallHandler(channel, null));
  Future<FileSaveResult> save() => service.saveFileToDevice(
    sourcePath: 'p',
    filename: 'f',
    mimeType: 'text/plain',
    expectedSize: 3,
  );
  Future<FileShareResult> share() =>
      service.shareFile(sourcePath: 'p', filename: 'f', mimeType: 'text/plain');
  test('parses cache and structured save and share responses', () async {
    messenger.setMockMethodCallHandler(channel, (call) async {
      if (call.method == 'getDownloadCacheDir') return '/cache';
      if (call.method == 'saveFile') {
        expect(call.arguments['expected_size'], 3);
        return {
          'ok': true,
          'already_saved': true,
          'app_specific': true,
          'display_path': 'Download/Conduit/f',
          'uri': 'content://f',
        };
      }
      return {
        'ok': false,
        'chooser_launched': false,
        'error_code': 'NO_HANDLER',
        'error_message': '分享失败',
      };
    });
    expect(await service.getDownloadCacheDir(), '/cache');
    final saved = await save();
    expect(saved.ok && saved.alreadySaved && saved.appSpecific, isTrue);
    expect(saved.displayPath, 'Download/Conduit/f');
    expect(saved.uri, 'content://f');
    final failed = await share();
    expect(failed.errorCode, 'NO_HANDLER');
    expect(failed.errorMessage, '分享失败');
  });
  test('legacy booleans and platform errors', () async {
    messenger.setMockMethodCallHandler(
      channel,
      (call) async => call.method == 'shareFile',
    );
    expect((await save()).cancelled, isTrue);
    expect((await share()).chooserLaunched, isTrue);
    messenger.setMockMethodCallHandler(
      channel,
      (call) async => throw PlatformException(code: 'DENIED', message: '访问被拒绝'),
    );
    expect((await save()).errorCode, 'DENIED');
    expect((await share()).errorMessage, '访问被拒绝');
    expect(await service.getDownloadCacheDir(), isNull);
  });
}
