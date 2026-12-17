import 'package:conduit_mobile/features/session_detail/widgets/input/pending_input_panel.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

Widget panel(
  List<PendingInput> items, {
  InputReply? reply,
  bool small = false,
}) => MaterialApp(
  home: Scaffold(
    body: MediaQuery(
      data: MediaQueryData(
        size: Size(320, small ? 480 : 900),
        viewInsets: EdgeInsets.only(bottom: small ? 280 : 0),
        textScaler: TextScaler.linear(small ? 2 : 1),
      ),
      child: Align(
        alignment: Alignment.bottomCenter,
        child: PendingInputPanel(
          inputs: items,
          pendingCount: 1,
          onReply: reply ?? (_, _) async {},
        ),
      ),
    ),
  ),
);

void main() {
  testWidgets(
    'desktop and unspecified modes are static even with clipped options and keyboard',
    (tester) async {
      tester.view.physicalSize = const Size(320, 480);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final item = PendingInput(
        requestId: 'a',
        incomplete: true,
        replyMode: InputReplyMode.INPUT_REPLY_MODE_DESKTOP_ONLY,
        questions: [
          InputQuestion(
            prompt: '选择方案',
            multiSelect: true,
            options: [
              InputOption(label: 'A (Recommended)', description: '完整说明'),
            ],
          ),
        ],
      );
      await tester.pumpWidget(panel([item], small: true));
      expect(tester.takeException(), isNull);
      expect(
        tester.getSize(find.byType(PendingInputPanel)).height,
        lessThanOrEqualTo(90),
      );
      expect(find.text('多选'), findsOneWidget);
      expect(find.textContaining('Recommended'), findsOneWidget);
      expect(find.text('完整说明'), findsOneWidget);
      expect(find.textContaining('部分选项'), findsOneWidget);
      expect(find.textContaining('Antigravity'), findsOneWidget);
      expect(find.byType(TextField), findsNothing);
      expect(find.byType(FilledButton), findsNothing);
      await tester.tap(find.byKey(const Key('pending_input_toggle')));
      await tester.pump();
      expect(find.text('完整说明'), findsNothing);
      await tester.pumpWidget(
        panel([PendingInput(requestId: 'b', desktopHint: '去桌面确认')]),
      );
      expect(find.text('去桌面确认'), findsOneWidget);
      expect(find.byType(FilledButton), findsNothing);
      await tester.pumpWidget(panel([]));
      expect(find.textContaining('升级桌面网关'), findsOneWidget);
    },
  );

  testWidgets('text replies are explicitly addressed and retry keeps draft', (
    tester,
  ) async {
    final calls = <String>[];
    await tester.pumpWidget(
      panel(
        [
          PendingInput(
            requestId: 'req',
            replyMode: InputReplyMode.INPUT_REPLY_MODE_TEXT,
          ),
        ],
        reply: (id, text) async {
          calls.add('$id/$text');
          if (calls.length == 1) throw StateError('offline');
        },
      ),
    );
    await tester.enterText(find.byType(TextField), 'answer');
    await tester.tap(find.text('提交回复'));
    await tester.pumpAndSettle();
    expect(find.textContaining('回复失败'), findsOneWidget);
    expect(find.text('answer'), findsOneWidget);
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    await tester.tap(find.text('提交回复'));
    await tester.pumpAndSettle();
    expect(calls, ['req/answer', 'req/answer']);
    expect(find.text('已提交，等待同步'), findsOneWidget);
  });
}
