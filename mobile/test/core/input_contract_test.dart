import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/mirror/directory_mirror.dart';
import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/platform/deep_link_service.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/storage/directory_preview.dart';
import 'package:conduit_mobile/features/session_detail/widgets/input/pending_input_panel.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter/services.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

void applyVector(SessionMirror mirror, String name) {
  final file = File('../gateway/internal/api/testdata/input/$name.pb');
  final patch = SessionDetailPatch.fromBuffer(file.readAsBytesSync());
  expect(patch.hasDetail(), isTrue);
  expect(patch.detail.row.sessionId, mirror.sessionId);
  expect(mirror.applyEvent(SessionEvent(detailPatch: patch)).changed, isTrue);
}

Widget inputView(SessionMirror mirror) => MaterialApp(
  home: Scaffold(
    body: ListenableBuilder(
      listenable: mirror,
      builder: (context, _) => PendingInputPanel(
        inputs: mirror.detail!.pendingInputs,
        pendingCount: mirror.detail!.row.pendingInputCount,
        onReply: (_, _) async => fail('Unexpected input submission'),
      ),
    ),
  ),
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('Go desktop questions are read-only until the clear patch', (
    tester,
  ) async {
    final mirror = SessionMirror('agy:demo');
    addTearDown(mirror.dispose);
    applyVector(mirror, 'desktop_only');
    await tester.pumpWidget(inputView(mirror));
    expect(mirror.detail!.pendingInputs.single.questions, hasLength(2));
    for (final label in [
      '选择方案',
      '单选',
      '第 1 题 · 选择主题',
      '1. 浅色',
      '2. 深色',
      '适合夜间',
      '多选',
      '第 2 题 · 选择导出格式',
      '1. 文本',
      '2. PDF',
      '请在电脑端 Antigravity 完成选择，确认后这里会自动同步',
    ]) {
      expect(find.text(label), findsOneWidget);
    }
    expect(find.byType(TextField), findsNothing);
    expect(find.byType(FilledButton), findsNothing);
    expect(find.text('提交回复'), findsNothing);

    applyVector(mirror, 'clear');
    await tester.pump();
    expect(mirror.detail!.pendingInputs, isEmpty);
    expect(mirror.detail!.row.pendingInputCount, 0);
    expect(find.byKey(const Key('pending_input_toggle')), findsNothing);
    expect(tester.getSize(find.byType(PendingInputPanel)), Size.zero);
  });

  testWidgets('Go text prompt permits a mobile reply', (tester) async {
    final mirror = SessionMirror('codex:demo');
    addTearDown(mirror.dispose);
    applyVector(mirror, 'text');
    await tester.pumpWidget(inputView(mirror));
    expect(find.text('第 1 题 · 为项目命名'), findsOneWidget);
    expect(find.byType(TextField), findsOneWidget);
    final submit = find.widgetWithText(FilledButton, '提交回复');
    expect(tester.widget<FilledButton>(submit).onPressed, isNotNull);
  });

  testWidgets('Go incomplete prompt renders without options', (tester) async {
    final mirror = SessionMirror('agy:demo');
    addTearDown(mirror.dispose);
    applyVector(mirror, 'incomplete');
    await tester.pumpWidget(inputView(mirror));
    expect(tester.takeException(), isNull);
    expect(mirror.detail!.pendingInputs.single.questions, isEmpty);
    expect(find.text('内容不完整，请在桌面查看'), findsOneWidget);
    expect(find.text('部分选项内容被截断，请在桌面端查看完整内容'), findsOneWidget);
    expect(find.byType(FilledButton), findsNothing);
  });

  test('older detail patches cannot restore resolved input', () {
    final mirror = SessionMirror('s');
    mirror.applyDetail(SessionDetail(headSeq: Int64(20)));
    final old = SessionDetail(
      headSeq: Int64(10),
      pendingInputs: [PendingInput(requestId: 'old')],
    );
    mirror.applyEvent(
      SessionEvent(
        seq: Int64(11),
        detailPatch: SessionDetailPatch(detail: old),
      ),
    );
    mirror.applyDetail(old);
    expect(mirror.detail!.pendingInputs, isEmpty);
    mirror.dispose();
  });

  test('session links decode exactly one segment once', () {
    expect(DeepLinkService.parseSession('conduit://session/s%3A1?host=h'), (
      sessionId: 's:1',
      hostId: 'h',
    ));
    for (final path in [
      '',
      'a/b',
      'a%2Fb',
      'a%252Fb',
      'a%00',
      '%2E%2E',
      'a/../b',
      '%ZZ',
      'a?cmd=send',
    ]) {
      expect(DeepLinkService.parseSession('conduit://session/$path'), isNull);
    }
  });

  test(
    'preview contains only the latest fifty allowlisted rows and no cursor',
    () async {
      FlutterSecureStorage.setMockInitialValues({
        'conduit.preview.v1.host': '[{"title":"old secret"}]',
      });
      final cache = DirectoryPreview();
      expect(await cache.load('host'), isEmpty);
      expect(await const FlutterSecureStorage().readAll(), isEmpty);
      await cache.save(
        'host',
        List.generate(
          55,
          (i) => SessionRow(
            sessionId: 's$i',
            title: 'please summarize these private records',
            workspaceId: '/secret',
            workspaceName: 'workspace',
            actionMask: 63,
            phaseReason: 'secret',
            updatedAtMs: Int64(i),
          ),
        ),
      );
      final raw = (await const FlutterSecureStorage().readAll()).values.single;
      expect(raw, isNot(contains('secret')));
      expect(raw, isNot(contains('private records')));
      expect(raw, contains('最近会话'));
      expect(
        (jsonDecode(raw) as List).first.keys,
        unorderedEquals([
          'sessionId',
          'title',
          'agentId',
          'workspaceName',
          'section',
          'updatedAtMs',
          'pinned',
        ]),
      );
      final legacyRows = jsonDecode(raw) as List;
      legacyRows.first['retiredField'] = 'obsolete value';
      await const FlutterSecureStorage().write(
        key: 'conduit.preview.v2.host',
        value: jsonEncode(legacyRows),
      );
      expect(await cache.load('host'), hasLength(50));
      expect(
        (await const FlutterSecureStorage().readAll()).values.single,
        isNot(contains('obsolete value')),
      );
      expect(await cache.load('other'), isEmpty);
      final directory = DirectoryMirror()
        ..applyPreview(await cache.load('host'));
      expect(directory.preview.length, 50);
      expect(directory.preview.first.sessionId, 's54');
      expect(directory.preview.first.actionMask, 0);
      expect(directory.hasSnapshot, isFalse);
      expect(directory.rev, Int64.ZERO);
      expect(directory.allSessions, isEmpty);
      directory.applySnapshot(
        DirectorySnapshot(sessions: [SessionRow(sessionId: 'live')]),
      );
      expect(directory.preview, isEmpty);
      expect(directory.allSessions.single.sessionId, 'live');
      await cache.remove("host");
      expect(await cache.load("host"), isEmpty);
      directory.dispose();
    },
  );

  test('needs input is high priority, host scoped, deduplicated and cancelled by ACK', () async {
    SharedPreferences.setMockInitialValues({});
    const channel = MethodChannel(NotificationService.channelName);
    final calls = <MethodCall>[];
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
    messenger.setMockMethodCallHandler(channel, (call) async {
      calls.add(call);
      return null;
    });
    addTearDown(() => messenger.setMockMethodCallHandler(channel, null));
    NotificationInbox inbox(String host) => NotificationInbox(
      connectionGetter: () => null,
      notificationsEnabledGetter: () => true,
      hostIdGetter: () => host,
      isCurrent: (n) => n.sessionId == 's',
    );
    final input = HostNotification(
      notifId: 'n',
      sessionId: 's',
      kind: NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT,
      body: 'secret',
    );
    final now = DateTime.now().millisecondsSinceEpoch;
    final items = [
      input,
      HostNotification(notifId: 'stale', sessionId: 'gone', kind: input.kind),
      HostNotification(
        notifId: 'old',
        kind: NotificationKind.NOTIFICATION_KIND_TURN_DONE,
      ),
      HostNotification(
        notifId: 'done',
        sessionId: 's',
        kind: NotificationKind.NOTIFICATION_KIND_TURN_DONE,
        createdAtMs: Int64(now - 1000),
      ),
    ];
    final first = inbox('h');
    await first.load();
    first.applySnapshot(items);
    first.applyNotification(input);
    await Future<void>.delayed(Duration.zero);
    expect(calls.length, 2);
    expect(calls.first.arguments['channel_id'], 'conduit_approvals');
    expect(calls.first.arguments['body'], isNot('secret'));
    expect(calls.last.arguments['channel_id'], 'conduit_tasks_v2');
    expect(calls.last.arguments['high_priority'], isTrue);
    final second = inbox('h');
    await second.load();
    second.applySnapshot(items);
    expect(calls.length, 2);
    second.applyAcked(NotificationAckedEvent(notifId: 'n'));
    await Future<void>.delayed(Duration.zero);
    expect(calls.last.method, 'cancelNotification');
    expect(calls.last.arguments['tag'], 'h|n');
    final other = inbox('other');
    await other.load();
    other.applyNotification(input);
    await Future<void>.delayed(Duration.zero);
    expect(calls.last.arguments['host_id'], 'other');
    for (final i in [first, second, other]) {
      i.dispose();
    }
  });
}
