import 'dart:typed_data';

import 'package:conduit_mobile/features/swarm/swarm_panel_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';

import 'package:conduit_mobile/app.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/session_detail/session_detail_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/approval.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

class _Connected extends ConduitConnection {
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async => CommandResult(ok: true);
}

void main() {
  testWidgets(
    'subagents stay read-only even with writable capabilities and TEXT requests',
    (tester) async {
      final scope = ConduitAppScope(store: InMemoryDeviceStore());
      final row = SessionRow(
        sessionId: 'child',
        kind: SessionKind.SESSION_KIND_SUBAGENT,
        actionMask: 63,
        pendingInputCount: 1,
      );
      scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
      final mirror = scope.sessions.mirrorFor('child');
      mirror.applyDetail(
        SessionDetail(
          row: row,
          capabilities: Capabilities(sendMessage: true),
          pendingInputs: [
            PendingInput(
              requestId: 'id',
              title: 'Pick',
              replyMode: InputReplyMode.INPUT_REPLY_MODE_TEXT,
            ),
          ],
        ),
      );
      mirror.applyApproval(
        Approval(approvalId: 'a', state: ApprovalState.APPROVAL_STATE_PENDING),
      );
      await tester.pumpWidget(
        MaterialApp(
          home: SessionDetailPage(scope: scope, sessionId: 'child'),
        ),
      );
      await tester.pump();
      expect(find.byKey(const Key('subagent_read_only')), findsOneWidget);
      expect(find.text('Pick'), findsOneWidget);
      expect(find.text('提交回复'), findsNothing);
      expect(find.byType(TextField), findsNothing);
      for (final key in [
        'prompt_send_button',
        'control_model_pill',
        'approve_once_a',
        'control_account_pill',
      ]) {
        expect(find.byKey(Key(key)), findsNothing);
      }
      await tester.pumpWidget(const SizedBox.shrink());
      scope.dispose();
    },
  );

  testWidgets('swarm enters read only before the child detail arrives', (
    tester,
  ) async {
    final scope = ConduitAppScope(store: InMemoryDeviceStore());
    scope.controls.applySubagentGraphUpdate(
      SubagentGraph(
        parentSessionId: 'p',
        nodes: [SubagentNode(name: 'worker', sessionId: 'sub')],
      ),
    );
    await tester.pumpWidget(
      MaterialApp(
        home: SwarmPanelPage(scope: scope, parentSessionId: 'p'),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('swarm_member_worker')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.byKey(const Key('subagent_read_only')), findsOneWidget);
    expect(find.byKey(const Key('prompt_input_field')), findsNothing);
    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets(
    'small session screen with approval, keyboard and large text stays bounded',
    (tester) async {
      tester.view.physicalSize = const Size(320, 480);
      tester.view.devicePixelRatio = 1;
      tester.view.viewInsets = const FakeViewPadding(bottom: 240);
      addTearDown(tester.view.reset);
      final scope = ConduitAppScope(store: InMemoryDeviceStore());
      final mirror = scope.sessions.mirrorFor('s');
      mirror.applyDetail(
        SessionDetail(
          row: SessionRow(sessionId: 's', pendingInputCount: 1),
          pendingInputs: [PendingInput(requestId: 'q', title: 'Choose one')],
        ),
      );
      mirror.applyApproval(
        Approval(
          approvalId: 'a',
          state: ApprovalState.APPROVAL_STATE_PENDING,
          kind: ApprovalKind.APPROVAL_KIND_FILE_WRITE,
          title: 'Approve',
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          builder: (context, child) => MediaQuery(
            data: MediaQuery.of(context)
                .copyWith(textScaler: TextScaler.linear(2)),
            child: child!,
          ),
          home: SessionDetailPage(scope: scope, sessionId: 's'),
        ),
      );
      await tester.pump();
      expect(tester.takeException(), isNull);
      expect(find.byKey(const Key('approval_card_a')), findsOneWidget);
      await tester.pumpWidget(const SizedBox.shrink());
      scope.dispose();
    },
  );
  testWidgets(
    'session link waits for correct host snapshot and reopens the same panel',
    (tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
      );
      scope.link.debugSetConnectionState(
        status: ConnectionStatus.connected,
        connection: _Connected(),
        activeHost: PairedHost(
          hostId: 'h',
          displayName: 'host',
          hostEd25519Pub: Uint8List(32),
          endpoints: const [],
          pairedAtMs: 1,
        ),
      );
      final row = SessionRow(
        sessionId: 's',
        title: 'Current',
        pendingInputCount: 1,
      );
      scope.directory.applyPreview([row]);
      scope.pendingLinkHost = 'h';
      scope.pendingSessionDeepLink.value = 's';
      final mirror = scope.sessions.mirrorFor('s');
      mirror.applyDetail(
        SessionDetail(
          row: row,
          pendingInputs: [PendingInput(requestId: 'q', title: 'Choose one')],
        ),
      );
      mirror.applyApproval(
        Approval(
          approvalId: 'a',
          state: ApprovalState.APPROVAL_STATE_PENDING,
          title: 'Approve',
        ),
      );
      await tester.pumpWidget(ConduitApp(scope: scope));
      await tester.pump();
      expect(find.text('上次同步 · 只读'), findsOneWidget);
      expect(find.byType(SessionDetailPage), findsNothing);
      scope.snapshotHost = 'other';
      scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
      await tester.pump();
      expect(scope.pendingSessionDeepLink.value, 's');
      scope.snapshotHost = 'h';
      scope.pendingLinkHost = 'different';
      row.pendingApprovalCount = 2;
      scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
      await tester.pumpAndSettle();
      expect(find.textContaining('该通知属于另一台主机'), findsOneWidget);
      expect(scope.pendingSessionDeepLink.value, isNull);
      expect(scope.pendingLinkHost, isNull);
      expect(find.byType(SessionDetailPage), findsNothing);
      expect(
        find.descendant(
          of: find.byType(NavigationBar),
          matching: find.text('3'),
        ),
        findsWidgets,
      );
      await tester.pump(const Duration(seconds: 3));
      await tester.pumpAndSettle();
      row.kind = SessionKind.SESSION_KIND_SUBAGENT;
      scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
      scope.pendingLinkHost = 'h';
      scope.pendingSessionDeepLink.value = 's';
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('subagent_read_only')), findsOneWidget);
      expect(find.text('Choose one'), findsOneWidget);
      expect(find.byKey(const Key('approval_card_a')), findsOneWidget);
      final state = tester.state(find.byType(SessionDetailPage));
      await tester.tap(find.byKey(const Key('pending_input_toggle')));
      await tester.pump();
      expect(find.text('Choose one'), findsNothing);
      scope.pendingSessionDeepLink.value = 's';
      await tester.pumpAndSettle();
      expect(tester.state(find.byType(SessionDetailPage)), same(state));
      expect(find.text('Choose one'), findsOneWidget);
      await tester.pumpWidget(const SizedBox.shrink());
      scope.dispose();
    },
  );
}
