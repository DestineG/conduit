import 'dart:convert';

import 'package:conduit_mobile/core/state/session_timeline_store.dart';
import 'package:conduit_mobile/features/session_detail/widgets/file_preview_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/reverse_timeline_view.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline_widgets.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/session.pb.dart';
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

  testWidgets('TimelineItemView renders native Item.attachments thumbnails without flicker on rebuild and highlights valid slash pills', (WidgetTester tester) async {
    final samplePng = base64Decode(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
    );
    var thumbFetchCalls = 0;
    String? previewedImg;
    String? openedFile;

    final item = Item(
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
        AttachmentRef(
          blobId: 'b2',
          filename: 'app.log',
          mimeType: 'text/plain',
          filePath: '/proj/.conduit/inbox/app.log',
          isImage: false,
        ),
      ],
    );

    Widget buildHost() => MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: TimelineItemView(
              item: item,
              validSlashCommands: const {'plan'},
              onPreviewImagePath: (p) => previewedImg = p,
              onOpenFileLink: (p) => openedFile = p,
              onFetchThumbnail: (_) async {
                thumbFetchCalls++;
                return samplePng;
              },
            ),
          ),
        );

    await tester.pumpWidget(buildHost());
    await tester.pumpAndSettle();
    expect(thumbFetchCalls, equals(1));
    expect(find.byKey(const Key('user_slash_pill_plan')), findsOneWidget);
    expect(find.byKey(const Key('user_msg_image_0')), findsOneWidget);
    expect(find.byType(Image), findsOneWidget);
    expect(find.byKey(const Key('user_msg_attachment_0')), findsOneWidget);

    // Rebuild with brand new closure -> must NOT re-fetch or flash spinner
    await tester.pumpWidget(buildHost());
    await tester.pump();
    expect(thumbFetchCalls, equals(1));
    expect(find.byType(CircularProgressIndicator), findsNothing);

    await tester.tap(find.byKey(const Key('user_msg_image_0')));
    await tester.pump();
    expect(previewedImg, equals('/proj/.conduit/inbox/shot.png'));

    await tester.tap(find.byKey(const Key('user_msg_attachment_0')));
    await tester.pump();
    expect(openedFile, equals('/proj/.conduit/inbox/app.log'));
  });

  testWidgets('ReverseTimelineView anchors naturally at bottom (no bottom pill) and LiveActivityBar formats >=1h across re-entry', (WidgetTester tester) async {
    final nowMs = DateTime.now().millisecondsSinceEpoch;
    final startedAtMs = nowMs - const Duration(hours: 1, minutes: 5, seconds: 10).inMilliseconds;
    final tl = SessionTimelineStore('s1');
    final session = Session(
      sessionId: 's1',
      agentId: 'mock',
      title: 'Reverse Chat',
      activity: ActivityState(
        status: SessionStatus.SESSION_STATUS_RUNNING,
        label: '多代理协作中',
        startedAtMs: Int64(startedAtMs),
        activeSubagents: 2,
      ),
    );
    tl.applySnapshot(
      SessionSnapshot(
        session: session,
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
            timeline: tl,
            session: session,
            validSlashCommands: const {},
            isSubmittingApproval: (_) => false,
            onDecideApproval: (_, _) async {},
            onOpenSubagent: (_) {},
            onFetchBlob: (_) async => '',
            onOpenFileLink: (_) {},
            onPreviewImagePath: (_) {},
            onFetchThumbnail: (_) async => null,
            onFetchOlderHistory: () {},
            nowMsProvider: () => nowMs,
          ),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 200));

    // Naturally anchored at bottom -> no false scroll-to-bottom pill
    expect(find.byKey(const Key('scroll_to_bottom_button')), findsNothing);
    expect(find.text('World reply'), findsOneWidget);
    expect(find.text('1h 05m'), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    tl.dispose();
  });
}
