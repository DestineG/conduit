import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/intent/intent_ledger.dart';
import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/session_detail/widgets/composer_panel.dart';
import 'package:conduit_mobile/features/session_detail/widgets/file_preview_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/remote_image_gallery_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/reverse_timeline_view.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline_widgets.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/approval.pbenum.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pbenum.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

part 'chat_composer_cases.dart';

void main() {
  test('extractValidSlashTokens and ParsedTimelineLink handle edge cases accurately', () {
    expect(
      extractValidSlashTokens('/goal run /usr/bin/env and ／plan now', {
        'goal',
        'plan',
      }),
      equals(['goal', 'plan']),
    );
    final link = ParsedTimelineLink.parse(
      'file:///D:/workspace/sample/README.md#L12-L20',
    );
    expect(link.isFile, isTrue);
    expect(link.filePath, equals('D:/workspace/sample/README.md'));
    expect(link.startLine, equals(12));
    expect(link.endLine, equals(20));
    expect(link.lineSuffix, equals('#L12-L20'));
  });

  testWidgets(
    'TimelineItemView renders native Item.attachments thumbnails and slash pills',
    (WidgetTester tester) async {
      final samplePng = base64Decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
      );
      var thumbFetchCalls = 0;

      final userItem = Item(
        itemId: 'u1',
        kind: ItemKind.ITEM_KIND_USER_MESSAGE,
        status: ItemStatus.ITEM_STATUS_FAILED,
        text: '/plan 检查截图和日志',
        attachments: [
          AttachmentRef(
            blobId: 'b1',
            filename: 'shot.png',
            mimeType: 'image/png',
            filePath: '/proj/.conduit/inbox/shot.png',
            isImage: true,
          ),
          AttachmentRef(
            blobId: 'b2',
            filename: 'app.log',
            mimeType: 'text/plain',
            filePath: '/proj/.conduit/inbox/app.log',
            isImage: false,
          ),
        ],
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: Column(
              children: [
                TimelineItemView(
                  item: userItem,
                  validSlashCommands: const {'plan'},
                  onFetchThumbnail: (_) async {
                    thumbFetchCalls++;
                    return samplePng;
                  },
                ),
              ],
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(thumbFetchCalls, equals(1));
      expect(find.byKey(const Key('user_slash_pill_plan')), findsOneWidget);
      expect(find.byKey(const Key('user_msg_image_0')), findsOneWidget);
      expect(find.byKey(const Key('user_msg_attachment_0')), findsOneWidget);
      expect(find.byKey(const Key('user_msg_failed_badge')), findsOneWidget);

      // Verify top-to-bottom visual order: image -> file attachment -> text!
      final imgY = tester
          .getTopLeft(find.byKey(const Key('user_msg_image_0')))
          .dy;
      final fileY = tester
          .getTopLeft(find.byKey(const Key('user_msg_attachment_0')))
          .dy;
      final textY = tester
          .getTopLeft(find.byKey(const Key('user_slash_pill_plan')))
          .dy;
      expect(imgY, lessThan(fileY));
      expect(fileY, lessThan(textY));
    },
  );

  _composerCases();

  testWidgets(
    'v3.1.5 separated user message stack omits empty text bubble, separates media/files from text, and formats RetryNotice + StepGroupBlock',
    (WidgetTester tester) async {
      final samplePng = base64Decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
      );

      // 1. Image-only user message -> NO text bubble rendered!
      final imageOnlyItem = Item(
        itemId: 'u_img_only',
        kind: ItemKind.ITEM_KIND_USER_MESSAGE,
        text: '',
        attachments: [
          AttachmentRef(
            blobId: 'b1',
            filename: 'p1.png',
            filePath: '/inbox/p1.png',
            isImage: true,
          ),
          AttachmentRef(
            blobId: 'b2',
            filename: 'p2.png',
            filePath: '/inbox/p2.png',
            isImage: true,
          ),
        ],
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: SingleChildScrollView(
              child: Column(
                children: [
                  TimelineItemView(
                    item: imageOnlyItem,
                    onFetchThumbnail: (_) async => samplePng,
                  ),
                  // 2. RetryNotice with maxAttempts == 0 (no "1/?") and failed retry notice
                  TimelineItemView(
                    item: Item(
                      itemId: 'r_open',
                      kind: ItemKind.ITEM_KIND_RETRY_NOTICE,
                      status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
                      retryInfo: StepRetryInfo(
                        isRetrying: true,
                        retryingAttempt: 1,
                        maxAttempts: 0,
                      ),
                    ),
                  ),
                  TimelineItemView(
                    item: Item(
                      itemId: 'r_fail',
                      kind: ItemKind.ITEM_KIND_RETRY_NOTICE,
                      status: ItemStatus.ITEM_STATUS_FAILED,
                      retryInfo: StepRetryInfo(
                        isRetrying: false,
                        retryingAttempt: 2,
                        maxAttempts: 0,
                      ),
                    ),
                  ),
                  // 3. StepGroupBlock summary includes retry count
                  StepGroupBlock(
                    items: [
                      Item(
                        itemId: 'tc_1',
                        kind: ItemKind.ITEM_KIND_TOOL_CALL,
                        status: ItemStatus.ITEM_STATUS_COMPLETED,
                      ),
                      Item(
                        itemId: 'r_ok',
                        kind: ItemKind.ITEM_KIND_RETRY_NOTICE,
                        status: ItemStatus.ITEM_STATUS_COMPLETED,
                        retryInfo: StepRetryInfo(
                          isRetrying: false,
                          recoveredAttempts: 1,
                        ),
                      ),
                    ],
                  ),
                  // 4. GhostSubmitBubble shares separated stack for failed state
                  GhostSubmitBubble(
                    intent: PendingSubmitIntent(
                      cmdId: 'g_fail',
                      sessionId: 's1',
                      text: 'retry me',
                      mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
                      createdAtMs: 1000,
                      state: PendingIntentState.failed,
                      errorMessage: '网络超时',
                    ),
                    onRetry: () {},
                    onRestoreToDraft: () {},
                  ),
                ],
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('user_msg_image_0')), findsOneWidget);
      expect(find.byKey(const Key('user_msg_image_1')), findsOneWidget);
      // Only the GhostSubmitBubble has a text bubble; imageOnlyItem has NO text bubble!
      expect(find.byKey(const Key('user_msg_text_bubble')), findsOneWidget);
      expect(find.text('重试中（第 1 次）...'), findsOneWidget);
      expect(find.textContaining('1/?'), findsNothing);
      expect(find.text('自动重试失败（共 2 次）'), findsOneWidget);
      expect(find.textContaining('重试 1'), findsOneWidget);
      expect(find.text('重试'), findsOneWidget);
      expect(find.text('回填'), findsOneWidget);
    },
  );

  testWidgets(
    'ReverseTimelineView anchors at bottom, renders GhostSubmitBubble, and formats >=1h LiveActivityBar',
    (WidgetTester tester) async {
      final nowMs = DateTime.now().millisecondsSinceEpoch;
      final startedAtMs =
          nowMs -
          const Duration(hours: 1, minutes: 5, seconds: 10).inMilliseconds;
      final mirror = SessionMirror('s1');
      final detail = SessionDetail(
        row: SessionRow(
          sessionId: 's1',
          agentId: 'agent_a',
          title: 'Reverse Chat',
          phase: SessionPhase.SESSION_PHASE_RUNNING,
          phaseLabel: '多代理协作中',
          phaseSinceMs: Int64(startedAtMs),
          activeChildren: 2,
        ),
      );
      mirror.applySnapshot(
        SessionSnapshot(
          detail: detail,
          snapshotSeq: Int64(2),
          items: [
            Item(
              itemId: 'm1',
              kind: ItemKind.ITEM_KIND_USER_MESSAGE,
              text: 'Hello',
            ),
            Item(
              itemId: 'm2',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              text: 'World reply',
            ),
          ],
        ),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: ReverseTimelineView(
              mirror: mirror,
              detail: detail,
              pendingIntents: [
                PendingSubmitIntent(
                  cmdId: 'g1',
                  sessionId: 's1',
                  text: 'Ghost message',
                  mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
                  createdAtMs: nowMs,
                ),
              ],
              validSlashCommands: const {},
              isSubmittingApproval: (_) => false,
              onDecideApproval: (_, _) async {},
              onOpenSubagent: (_) {},
              onFetchBlob: (_) async => '',
              onOpenFileLink: (_) {},
              onPreviewImagePath: (_) {},
              onFetchThumbnail: (_) async => null,
              onFetchOlderHistory: () {},
              onRetryIntent: (_) {},
              onRestoreIntentToDraft: (_) {},
              nowMsProvider: () => nowMs,
            ),
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 200));

      expect(find.byKey(const Key('scroll_to_bottom_button')), findsNothing);
      expect(find.text('World reply'), findsOneWidget);
      expect(find.text('1h 05m'), findsOneWidget);
      expect(find.byKey(const Key('ghost_submit_g1')), findsOneWidget);
      // Short conversation aligns naturally at top (not stuck at bottom of screen)
      // and never displays "向上滚动或点击加载更早历史" when !hasOlderHistory!
      expect(tester.getTopLeft(find.text('Hello')).dy, lessThan(120.0));
      expect(find.text('向上滚动或点击加载更早历史'), findsNothing);

      await tester.pumpWidget(const SizedBox.shrink());
      mirror.dispose();
    },
  );

  test('groupTimelineItems folds retry notices into step groups without client-side artifact filename filtering', () {
    final items = [
      Item(
        itemId: 'a1',
        kind: ItemKind.ITEM_KIND_ARTIFACT,
        artifact: ArtifactData(
          title: 'plan.md',
          relativePath: '/brain/c1/plan.md',
        ),
      ),
      Item(
        itemId: 't1',
        kind: ItemKind.ITEM_KIND_TOOL_CALL,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
      ),
      Item(
        itemId: 'r1',
        kind: ItemKind.ITEM_KIND_RETRY_NOTICE,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        retryInfo: StepRetryInfo(recoveredAttempts: 1),
      ),
    ];

    final grouped = groupTimelineItems(items);
    expect(grouped.length, equals(2));
    expect(grouped[0].item?.itemId, equals('a1'));
    expect(grouped[1].isGroup, isTrue);
    expect(grouped[1].groupItems!.length, equals(2));
  });

  test('Architecture guard: mobile/lib/ has zero vendor hardcoding, zero raw SnackBars, and zero vendor artifact filename filters', () {
    final libDir = Directory('lib');
    expect(libDir.existsSync(), isTrue);

    final vendorRe = RegExp(
      r'antigravity|codex|claude|gemini',
      caseSensitive: false,
    );
    final sidecarRe = RegExp(
      r'\.metadata\.json|\.resolved(?![a-zA-Z_])',
      caseSensitive: false,
    );
    final snackRe = RegExp(r'showSnackBar\(');
    final legacyBgRe = RegExp(r'后台运行中');
    final bareCmdArrowRe = RegExp(r'=>\s*(?:widget\.)?scope\.commands\.');

    final violations = <String>[];
    for (final entity in libDir.listSync(recursive: true)) {
      if (entity is! File || !entity.path.endsWith('.dart')) continue;
      final normPath = entity.path.replaceAll('\\', '/');
      if (normPath.contains('/gen/') || normPath.startsWith('lib/gen/')) {
        continue;
      }

      final content = entity.readAsStringSync();
      // Only the protocol display-name fallback map may name agents.
      final vendorContent =
          normPath.endsWith('/compute/quota_presentation.dart')
          ? content.replaceFirst(
              "{'codex': 'Codex', 'antigravity': 'Antigravity'}",
              '',
            )
          : content;
      if (vendorRe.hasMatch(vendorContent)) {
        violations.add('Vendor hardcode in $normPath');
      }
      if (sidecarRe.hasMatch(content)) {
        violations.add('Client-side vendor sidecar filter in $normPath');
      }
      if (!normPath.endsWith('conduit_snackbar.dart') &&
          snackRe.hasMatch(content)) {
        violations.add('Raw showSnackBar in $normPath');
      }
      if (legacyBgRe.hasMatch(content)) {
        violations.add('Legacy 后台运行中 copy in $normPath');
      }
      if (normPath.contains('/features/') && bareCmdArrowRe.hasMatch(content)) {
        violations.add('Bare async command arrow callback in $normPath');
      }
    }
    expect(violations, isEmpty, reason: violations.join('\n'));
  });

  testWidgets(
    'FilePreviewPage distinguishes typed ERROR_CODE_NOT_FOUND from ERROR_CODE_FORBIDDEN',
    (WidgetTester tester) async {
      final notFoundMedia = _FailingVfsClient(
        const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_NOT_FOUND,
          message: 'file not found',
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: FilePreviewPage(
            media: notFoundMedia,
            sessionId: 's1',
            filePath: 'missing.md',
          ),
        ),
      );
      await tester.pumpAndSettle();

      final notFoundIcon = tester.widget<Icon>(
        find.byKey(const Key('file_preview_error_icon')),
      );
      expect(notFoundIcon.icon, equals(Icons.find_in_page_outlined));
      expect(find.text('文件不存在或已被移除'), findsOneWidget);

      final forbiddenMedia = _FailingVfsClient(
        const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_FORBIDDEN,
          message: 'access denied',
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: FilePreviewPage(
            key: const ValueKey('forbidden'),
            media: forbiddenMedia,
            sessionId: 's1',
            filePath: '/etc/shadow',
          ),
        ),
      );
      await tester.pumpAndSettle();

      final forbiddenIcon = tester.widget<Icon>(
        find.byKey(const Key('file_preview_error_icon')),
      );
      expect(forbiddenIcon.icon, equals(Icons.lock_outline_rounded));
      expect(find.text('无权限访问该文件'), findsOneWidget);
    },
  );

  testWidgets(
    'RemoteImageGalleryPage supports horizontal swipe across multiple images',
    (WidgetTester tester) async {
      final samplePng = base64Decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
      );
      final stubMedia = _StubGalleryVfsClient(samplePng);

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: RemoteImageGalleryPage(
            media: stubMedia,
            sessionId: 's1',
            images: const [
              GalleryImageItem(filename: 'first.png', blobId: 'b1'),
              GalleryImageItem(filename: 'second.png', blobId: 'b2'),
            ],
            initialIndex: 0,
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('first.png'), findsOneWidget);
      expect(find.text('1 / 2'), findsOneWidget);

      await tester.fling(
        find.byKey(const Key('gallery_page_view')),
        const Offset(-400, 0),
        1000,
      );
      await tester.pumpAndSettle();

      expect(find.text('second.png'), findsOneWidget);
      expect(find.text('2 / 2'), findsOneWidget);
    },
  );

  testWidgets(
    'RemoteImageGalleryPage consecutive deletes track shifting indices accurately',
    (WidgetTester tester) async {
      final samplePng = base64Decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
      );
      final stubMedia = _StubGalleryVfsClient(samplePng);
      final backing = ['A', 'B', 'C'];
      final deleted = <String>[];

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: RemoteImageGalleryPage(
            media: stubMedia,
            sessionId: 's1',
            images: const [
              GalleryImageItem(filename: 'A.png', blobId: 'bA'),
              GalleryImageItem(filename: 'B.png', blobId: 'bB'),
              GalleryImageItem(filename: 'C.png', blobId: 'bC'),
            ],
            initialIndex: 0,
            onDeleteAt: (delIdx) {
              deleted.add(backing.removeAt(delIdx));
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Delete A (idx 0), then immediately delete B (now idx 0)
      await tester.tap(find.byIcon(Icons.delete_outline_rounded));
      await tester.pumpAndSettle();
      expect(find.text('B.png'), findsOneWidget);
      expect(find.text('1 / 2'), findsOneWidget);

      await tester.tap(find.byIcon(Icons.delete_outline_rounded));
      await tester.pumpAndSettle();
      expect(find.text('C.png'), findsOneWidget);
      expect(deleted, equals(['A', 'B']));
      expect(backing, equals(['C']));
    },
  );

  testWidgets(
    'RemoteImageGalleryPage falls back to prepareFileAccess for legacy unregistered file_* blobIds',
    (WidgetTester tester) async {
      final samplePng = base64Decode(
        'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
      );
      final stubMedia = _LegacyFileFallbackVfsClient(samplePng);

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: RemoteImageGalleryPage(
            media: stubMedia,
            sessionId: 's1',
            images: const [
              GalleryImageItem(
                filename: 'a.png',
                blobId: 'file_legacy_unregistered',
                filePath: 'C:/inbox/a.png',
              ),
            ],
            initialIndex: 0,
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(stubMedia.prepareCalled, isTrue);
      expect(stubMedia.fetchedBlobIds, equals(['registered_blob_1']));
      expect(find.byType(Image), findsOneWidget);
      expect(find.byIcon(Icons.broken_image_outlined), findsNothing);
    },
  );

  test('validSlashTokenRegex matches CJK/punctuation adjacent commands and ignores paths/URLs', () {
    const valid = {'goal', 'plan', 'swarm', 'env'};
    expect(
      extractValidSlashTokens('继续做吧/goal，然后/plan，分三步（/swarm）', valid),
      equals(['goal', 'plan', 'swarm']),
    );
    expect(
      extractValidSlashTokens(
        '/usr/bin/env https://a.com/plan file:///C:/plan D:/plan ./plan ~/plan foo/goal',
        valid,
      ),
      isEmpty,
    );
  });

  testWidgets(
    'GhostSubmitBubble renders cyan slash pill identical to persisted UserMessageBlock',
    (WidgetTester tester) async {
      final intent = PendingSubmitIntent(
        cmdId: 'cmd_slash_ghost',
        sessionId: 's_ghost',
        text: '继续做吧/goal，完成后汇报',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        createdAtMs: DateTime.now().millisecondsSinceEpoch,
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: GhostSubmitBubble(
              intent: intent,
              validSlashCommands: const {'goal'},
              onRetry: () {},
              onRestoreToDraft: () {},
            ),
          ),
        ),
      );
      await tester.pump();

      expect(
        find.byKey(const Key('ghost_submit_cmd_slash_ghost')),
        findsOneWidget,
      );
      expect(find.byKey(const Key('user_slash_pill_goal')), findsOneWidget);
    },
  );
}

class _LegacyFileFallbackVfsClient extends VfsClient {
  _LegacyFileFallbackVfsClient(this.bytes)
    : super(connectionGetter: () => null);
  final Uint8List bytes;
  bool prepareCalled = false;
  final List<String> fetchedBlobIds = [];

  @override
  Future<PrepareFileAccessResponse> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    prepareCalled = true;
    return PrepareFileAccessResponse(
      name: 'a.png',
      mimeType: 'image/png',
      isImage: true,
      canPreview: true,
      blobId: 'registered_blob_1',
    );
  }

  @override
  Future<Uint8List> fetchBlob(String sessionId, String blobId) async {
    fetchedBlobIds.add(blobId);
    if (blobId != 'registered_blob_1') {
      throw StateError('blob not found: $blobId');
    }
    return bytes;
  }
}

class _StubGalleryVfsClient extends VfsClient {
  _StubGalleryVfsClient(this.bytes) : super(connectionGetter: () => null);
  final Uint8List bytes;

  @override
  Future<Uint8List> fetchBlob(String sessionId, String blobId) async => bytes;
}

class _FailingVfsClient extends VfsClient {
  _FailingVfsClient(this.error) : super(connectionGetter: () => null);
  final ConduitRpcException error;

  @override
  Future<PrepareFileAccessResponse> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    throw error;
  }
}
