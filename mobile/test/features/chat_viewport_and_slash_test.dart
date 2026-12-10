import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/intent/intent_ledger.dart';
import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/features/session_detail/widgets/file_preview_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/reverse_timeline_view.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline_widgets.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pbenum.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  test('extractValidSlashTokens and ParsedTimelineLink handle edge cases accurately', () {
    expect(
      extractValidSlashTokens('/goal run /usr/bin/env and ／plan now', {'goal', 'plan'}),
      equals(['goal', 'plan']),
    );
    final link = ParsedTimelineLink.parse(
      'file:///D:/Projects/tools/conduit/README.md#L12-L20',
    );
    expect(link.isFile, isTrue);
    expect(link.filePath, equals('D:/Projects/tools/conduit/README.md'));
    expect(link.startLine, equals(12));
    expect(link.endLine, equals(20));
    expect(link.lineSuffix, equals('#L12-L20'));
  });

  testWidgets('TimelineItemView renders native Item.attachments thumbnails, slash pills, and AccountSwitched divider', (WidgetTester tester) async {
    final samplePng = base64Decode(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
    );
    var thumbFetchCalls = 0;

    final userItem = Item(
      itemId: 'u1',
      kind: ItemKind.ITEM_KIND_USER_MESSAGE,
      text: '/plan 检查截图和日志',
      attachments: [
        AttachmentRef(
          blobId: 'b1',
          filename: 'shot.png',
          mimeType: 'image/png',
          filePath: '/proj/.conduit/inbox/shot.png',
          isImage: true,
        ),
      ],
    );
    final switchItem = Item(
      itemId: 'sw1',
      kind: ItemKind.ITEM_KIND_ACCOUNT_SWITCHED,
      accountSwitched: AccountSwitchedInfo(
        fromLabel: '主力号',
        toLabel: '备用号',
      ),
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
              TimelineItemView(item: switchItem),
            ],
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(thumbFetchCalls, equals(1));
    expect(find.byKey(const Key('user_slash_pill_plan')), findsOneWidget);
    expect(find.byKey(const Key('user_msg_image_0')), findsOneWidget);
    expect(find.byKey(const Key('account_switched_divider')), findsOneWidget);
    expect(find.textContaining('主力号 → 备用号'), findsOneWidget);
  });

  testWidgets('ReverseTimelineView anchors at bottom, renders GhostSubmitBubble, and formats >=1h LiveActivityBar', (WidgetTester tester) async {
    final nowMs = DateTime.now().millisecondsSinceEpoch;
    final startedAtMs =
        nowMs - const Duration(hours: 1, minutes: 5, seconds: 10).inMilliseconds;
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
          Item(itemId: 'm1', kind: ItemKind.ITEM_KIND_USER_MESSAGE, text: 'Hello'),
          Item(itemId: 'm2', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'World reply'),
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
  });

  test('groupTimelineItems folds retry notices into step groups without client-side artifact filename filtering', () {
    final items = [
      Item(
        itemId: 'a1',
        kind: ItemKind.ITEM_KIND_ARTIFACT,
        artifact: ArtifactData(title: 'plan.md', relativePath: '/brain/c1/plan.md'),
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

    final vendorRe = RegExp(r'antigravity|codex|claude|gemini', caseSensitive: false);
    final sidecarRe = RegExp(
      r'\.metadata\.json|\.resolved(?![a-zA-Z_])',
      caseSensitive: false,
    );
    final snackRe = RegExp(r'showSnackBar\(');

    final violations = <String>[];
    for (final entity in libDir.listSync(recursive: true)) {
      if (entity is! File || !entity.path.endsWith('.dart')) continue;
      final normPath = entity.path.replaceAll('\\', '/');
      if (normPath.contains('/gen/') || normPath.startsWith('lib/gen/')) continue;

      final content = entity.readAsStringSync();
      if (vendorRe.hasMatch(content)) {
        violations.add('Vendor hardcode in $normPath');
      }
      if (sidecarRe.hasMatch(content)) {
        violations.add('Client-side vendor sidecar filter in $normPath');
      }
      if (!normPath.endsWith('conduit_snackbar.dart') && snackRe.hasMatch(content)) {
        violations.add('Raw showSnackBar in $normPath');
      }
    }
    expect(violations, isEmpty, reason: violations.join('\n'));
  });

  testWidgets('FilePreviewPage distinguishes typed ERROR_CODE_NOT_FOUND from ERROR_CODE_FORBIDDEN', (WidgetTester tester) async {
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
  });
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
