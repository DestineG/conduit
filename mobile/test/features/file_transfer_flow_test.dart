import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/platform/file_transfer_service.dart';
import 'package:conduit_mobile/features/session_detail/widgets/file_preview_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/remote_image_gallery_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:conduit_mobile/widgets/conduit_snackbar.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

final png = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
);
const id = 'file_0123456789abcdef01234567.v1.1234567890abcdef12345678';

class _Media extends VfsClient {
  _Media(Directory root)
    : super(
        connectionGetter: () => null,
        hostIdGetter: () => 'host',
        downloadRoot: root,
      );
  Completer<void>? paused;
  Completer<Uint8List>? pendingImage;
  final downloadedIds = <String>[];
  bool stopped = false;
  int prepares = 0, downloadsCount = 0, images = 0;
  @override
  Future<PrepareFileAccessResponse> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    prepares++;
    return PrepareFileAccessResponse(
      name: 'image.png',
      blobId: id,
      mimeType: 'image/png',
      sizeBytes: Int64(png.length),
    );
  }

  @override
  Future<Uint8List> fetchBlob(String sessionId, String blobId) async {
    images++;
    if (pendingImage != null) return pendingImage!.future;
    return png;
  }

  @override
  Future<File> downloadBlobToFile({
    required String sessionId,
    required String blobId,
    required String targetPath,
    void Function(int)? onProgress,
    bool Function()? isCancelled,
    int? expectedTotalBytes,
  }) async {
    downloadsCount++;
    downloadedIds.add(blobId);
    await paused?.future;
    stopped = isCancelled?.call() ?? false;
    if (stopped) throw StateError("cancelled");
    return File(targetPath).writeAsBytes(png, flush: true);
  }
}

Widget _sheet(_Media media, {bool dark = true, double scale = 1}) =>
    MaterialApp(
      theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(scale)),
        child: child!,
      ),
      home: Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => showFileActionBottomSheet(
              context: context,
              media: media,
              sessionId: 's',
              link: const ParsedTimelineLink(
                raw: 'image.png',
                filePath: 'image.png',
              ),
              onQuoteIntoComposer: (_) {},
            ),
            child: const Text('open'),
          ),
        ),
      ),
    );

// The managed cache uses real asynchronous files. Let the OS finish its work
// while advancing the widget clock only a few frames.
Future<void> _wait(
  WidgetTester t,
  bool Function() done, {
  bool settle = true,
}) async {
  for (var i = 0; i < 150 && !done(); i++) {
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 5)),
    );
    await t.pump(const Duration(milliseconds: 5));
  }
  expect(done(), isTrue);
  if (settle) await t.pumpAndSettle();
}

void main() {
  late _Media media;
  late Directory root;
  late List<MethodCall> calls;
  const channel = MethodChannel(FileTransferService.channelName);
  setUp(() {
    root = Directory.systemTemp.createTempSync('transfer');
    media = _Media(root);
    calls = [];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          calls.add(call);
          return call.method == 'saveFile'
              ? {'ok': true, 'display_path': 'Download/Conduit/image (1).png'}
              : {
                  'ok': false,
                  'error_code': 'NO_HANDLER',
                  'error_message': '系统没有可用的分享应用',
                };
        });
  });
  tearDown(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);

    if (root.existsSync()) root.deleteSync(recursive: true);
  });
  testWidgets('replacing visible and queued snackbars closes each once', (
    t,
  ) async {
    await t.pumpWidget(_sheet(media));
    final messenger = t.state<ScaffoldMessengerState>(
      find.byType(ScaffoldMessenger),
    );
    final closed = <String>[];
    void show(String label) => showConduitSnackBar(
      messenger,
      label,
      onClosed: () => closed.add(label),
    );
    show('visible');
    await t.pumpAndSettle();
    show('queued');
    show('last');
    await t.pumpAndSettle();
    expect(closed, ['visible', 'queued']);
    messenger.clearSnackBars();
    await t.pumpAndSettle();
    expect(closed, ['visible', 'queued', 'last']);
  });

  for (final dark in [true, false]) {
    testWidgets('landscape sheet scrolls at double scale, dark=$dark', (
      t,
    ) async {
      t.view.physicalSize = const Size(640, 320);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.resetPhysicalSize);
      addTearDown(t.view.resetDevicePixelRatio);
      await t.pumpWidget(_sheet(media, dark: dark, scale: 2));
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
      final save = find.byKey(const Key('file_action_download'));
      await t.ensureVisible(save);
      await t.pumpAndSettle();
      expect(t.getSize(save).height, greaterThanOrEqualTo(48));
      expect(
        t.getTopLeft(save).dy,
        greaterThan(
          t.getTopLeft(find.byKey(const Key('file_action_share'))).dy,
        ),
      );
      expect(t.takeException(), isNull);
    });
  }
  testWidgets('one-tap sheet save, snackbar share and direct cached share', (
    t,
  ) async {
    await t.pumpWidget(_sheet(media));
    await t.tap(find.text('open'));
    await t.pumpAndSettle();
    await t.tap(find.byKey(const Key('file_action_download')));
    await _wait(t, () => calls.isNotEmpty);
    expect(calls.single.method, 'saveFile');
    expect(find.text('已保存到 Download/Conduit/image (1).png'), findsOneWidget);
    expect(find.byType(AlertDialog), findsNothing);
    await t.tap(find.byType(SnackBarAction));
    await _wait(t, () => calls.length == 2);
    expect(calls.last.method, 'shareFile');
    expect(media.prepares, 1);
    expect(find.text('系统没有可用的分享应用'), findsOneWidget);
    await t.tap(find.text('open'));
    await t.pumpAndSettle();
    await t.tap(find.byKey(const Key('file_action_share')));
    await _wait(t, () => calls.length == 3);
    expect(
      calls.last.arguments['source_path'],
      calls.first.arguments['source_path'],
    );
    expect(media.prepares, 2);
    expect(media.downloadsCount, 1);
  });

  testWidgets(
    'slow transfers show cancellable progress without launching native UI',
    (t) async {
      media.paused = Completer();
      await t.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: FilePreviewPage(
            media: media,
            sessionId: 's',
            filePath: 'image.png',
          ),
        ),
      );
      await t.pumpAndSettle();
      await t.tap(find.byTooltip('保存到手机'));
      for (var i = 0; i < 120 && media.downloadsCount == 0; i++) {
        await t.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 5)),
        );
        await t.pump();
      }
      expect(media.downloadsCount, 1);
      await t.pump(const Duration(milliseconds: 240));
      expect(find.byType(AlertDialog), findsNothing);
      await t.pump(const Duration(milliseconds: 20));
      await t.pump(const Duration(milliseconds: 220));
      expect(find.byType(LinearProgressIndicator), findsOneWidget);
      await t.tap(find.text('取消'));
      await t.pumpAndSettle();
      media.paused!.complete();
      await t.pump();
      expect(media.stopped, isTrue);
      expect(find.byType(AlertDialog), findsNothing);
      expect(calls, isEmpty);
    },
  );

  for (final validDigest in [true, false]) {
    testWidgets('pending gallery attachment, valid digest=$validDigest', (
      t,
    ) async {
      final pending = media.pendingImage = Completer<Uint8List>();
      await t.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.light(),
          home: RemoteImageGalleryPage(
            media: media,
            sessionId: 's',
            images: [
              GalleryImageItem(
                filename: 'original.png',
                mimeType: 'image/x-png',
                filePath: 'inbox/renamed.png',
                blobId: 'att_pending',
                sizeBytes: png.length,
                sha256Hex: validDigest
                    ? '431ced6916a2a21a156e38701afe55bbd7f88969fbbfc56d7fe099d47f265460'
                    : '0' * 64,
              ),
            ],
          ),
        ),
      );
      expect(media.images, 1);
      for (final action in ['保存到手机', '分享']) {
        await t.tap(find.byTooltip(action));
        await t.pump();
        await _wait(
          t,
          () =>
              t
                  .widget<IconButton>(
                    find.widgetWithIcon(IconButton, Icons.share_outlined),
                  )
                  .onPressed !=
              null,
          settle: false,
        );
        expect(pending.isCompleted, isFalse);
        expect(media.prepares, 0);
        if (!validDigest) {
          expect(find.text('文件校验失败'), findsOneWidget);
          expect(calls, isEmpty);
          break;
        }
        expect(calls.last.arguments['filename'], 'original.png');
        expect(calls.last.arguments['mime_type'], 'image/x-png');
        expect(calls.last.arguments['expected_size'], png.length);
      }
      expect(media.downloadedIds, ['att_pending']);
      if (validDigest) {
        expect(calls.map((c) => c.method), ['saveFile', 'shareFile']);
        expect(
          calls.last.arguments['source_path'],
          calls.first.arguments['source_path'],
        );
      }
      pending.complete(png);
      await t.pumpAndSettle();
    });
  }

  for (final page in ['preview', 'blob', 'path', 'attachment']) {
    testWidgets('direct save and share in $page', (t) async {
      await t.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.light(),
          home: page == 'preview'
              ? FilePreviewPage(
                  media: media,
                  sessionId: 's',
                  filePath: 'image.png',
                )
              : RemoteImageGalleryPage(
                  media: media,
                  sessionId: 's',
                  images: [
                    GalleryImageItem(
                      filename: page == 'attachment'
                          ? 'original.png'
                          : 'image.png',
                      filePath: page == 'blob' ? '' : 'image.png',
                      blobId: page == 'path' ? '' : 'att_x',
                      sha256Hex: page == 'attachment'
                          ? '431ced6916a2a21a156e38701afe55bbd7f88969fbbfc56d7fe099d47f265460'
                          : '',
                    ),
                  ],
                ),
        ),
      );
      await t.pumpAndSettle();
      if (page == 'preview') {
        expect(find.byKey(const Key('file_action_share')), findsOneWidget);
        expect(find.byKey(const Key('file_action_download')), findsOneWidget);
      }
      await t.tap(find.byTooltip('保存到手机'));
      await _wait(
        t,
        () =>
            calls.isNotEmpty &&
            t
                    .widget<IconButton>(
                      find.widgetWithIcon(IconButton, Icons.share_outlined),
                    )
                    .onPressed !=
                null,
      );
      await t.tap(find.byTooltip('分享'));
      await _wait(
        t,
        () =>
            calls.length == 2 &&
            t
                    .widget<IconButton>(
                      find.widgetWithIcon(IconButton, Icons.share_outlined),
                    )
                    .onPressed !=
                null,
      );
      expect(calls.map((c) => c.method), ['saveFile', 'shareFile']);
      expect(media.downloadsCount, page == 'preview' ? 1 : 0);
      expect(media.images, page == 'preview' ? 0 : 1);
      expect(media.prepares, page == 'blob' || page == 'attachment' ? 0 : 3);
      if (page == 'attachment') {
        expect(calls.map((c) => c.arguments['filename']), [
          'original.png',
          'original.png',
        ]);
      }
      expect(find.text('系统没有可用的分享应用'), findsOneWidget);
    });
  }
}
