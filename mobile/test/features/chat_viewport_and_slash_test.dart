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
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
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
    expect(find.byKey(const Key('user_msg_attachment_0')), findsOneWidget);
    expect(find.byKey(const Key('user_msg_failed_badge')), findsOneWidget);
    expect(find.byKey(const Key('account_switched_divider')), findsOneWidget);
    expect(find.textContaining('主力号 → 备用号'), findsOneWidget);

    // Verify top-to-bottom visual order: image -> file attachment -> text!
    final imgY = tester.getTopLeft(find.byKey(const Key('user_msg_image_0'))).dy;
    final fileY =
        tester.getTopLeft(find.byKey(const Key('user_msg_attachment_0'))).dy;
    final textY =
        tester.getTopLeft(find.byKey(const Key('user_slash_pill_plan'))).dy;
    expect(imgY, lessThan(fileY));
    expect(fileY, lessThan(textY));
  });

  testWidgets('ComposerPanel uses universal add icon, shows fallbackModelName, and RUNNING_BACKGROUND exposes active badge', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );
    final mirror = scope.sessions.mirrorFor('s_bg');
    mirror.applyDetail(
      SessionDetail(
        row: SessionRow(
          sessionId: 's_bg',
          agentId: 'agent_a',
          title: 'Background Task',
          phase: SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND,
          activeModelLabel: 'Model Alpha · High',
        ),
      ),
    );
    final ctrl = TextEditingController();
    final focus = FocusNode();

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: Column(
            children: [
              Expanded(
                child: ReverseTimelineView(
                  mirror: mirror,
                  detail: mirror.detail,
                  pendingIntents: const [],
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
                  nowMsProvider: () => DateTime.now().millisecondsSinceEpoch,
                  onOpenSwarm: () {},
                ),
              ),
              SessionComposerPanel(
                scope: scope,
                sessionId: 's_bg',
                mirror: mirror,
                catalog: null,
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ],
          ),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 150));

    final attachBtn = tester.widget<IconButton>(
      find.byKey(const Key('composer_attach_button')),
    );
    expect((attachBtn.icon as Icon).icon, equals(Icons.add_circle_outline_rounded));
    expect(find.text('Model Alpha · High'), findsOneWidget);
    expect(find.text('查看协作 ›'), findsOneWidget);

    final bgMeta = sessionPhaseIconMeta(SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND);
    expect(bgMeta.label, equals('运行中'));
    expect(bgMeta.color, equals(ConduitColors.emerald));

    final cancellingMeta = sessionPhaseIconMeta(SessionPhase.SESSION_PHASE_CANCELLING);
    expect(cancellingMeta.label, equals('正在停止…'));
    expect(cancellingMeta.color, equals(ConduitColors.amber));

    final unknownMeta = sessionPhaseIconMeta(SessionPhase.SESSION_PHASE_UNKNOWN);
    expect(unknownMeta.label, equals('未同步'));
    expect(unknownMeta.color, equals(ConduitColors.textMuted));

    await tester.pumpWidget(const SizedBox.shrink());
    ctrl.dispose();
    focus.dispose();
    scope.dispose();
  });

  testWidgets('Unified Composer Card hides dead pills for single-account read-only agent and shows compact chips for multi-account editable agent', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );

    // Case 1: single-account, host-managed, all settings READ_ONLY
    final roMirror = scope.sessions.mirrorFor('s_ro');
    roMirror.applyDetail(
      SessionDetail(
        row: SessionRow(
          sessionId: 's_ro',
          agentId: 'agent_ro',
          accountId: 'acc_only',
          accountLabel: 'Desktop Host',
          activeModelLabel: 'Model Studio',
          phase: SessionPhase.SESSION_PHASE_IDLE,
        ),
        capabilities: Capabilities(
          accountSwitchMode: AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOST_MANAGED,
        ),
      ),
    );
    final roCatalog = ControlCatalog(
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(
          modelId: 'ms1',
          displayName: 'Model Studio',
          available: true,
          isDefault: true,
        ),
      ],
      settings: [
        SettingDescriptor(
          key: 'approval_policy',
          label: '审批策略',
          scope: ControlScope.CONTROL_SCOPE_READ_ONLY,
          readOnlyReason: '由桌面端统一托管，仅支持只读查看',
        ),
      ],
    );
    final ctrl1 = TextEditingController();
    final focus1 = FocusNode();

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: Align(
            alignment: Alignment.bottomCenter,
            child: SessionComposerPanel(
              scope: scope,
              sessionId: 's_ro',
              mirror: roMirror,
              catalog: roCatalog,
              promptController: ctrl1,
              promptFocusNode: focus1,
            ),
          ),
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('unified_composer_card')), findsOneWidget);
    expect(find.byKey(const Key('control_model_pill')), findsOneWidget);
    // Dead pills MUST be completely hidden!
    expect(find.byKey(const Key('control_account_pill')), findsNothing);
    expect(find.byKey(const Key('control_permission_pill')), findsNothing);

    // Tapping model pill reveals read-only permission footer note inside sheet
    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('model_picker_footer_note')), findsOneWidget);
    expect(find.text('由桌面端统一托管，仅支持只读查看'), findsOneWidget);
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();

    // Case 2: multi-account switchable + editable permission setting
    scope.accounts.applySnapshot([
      AccountRow(accountId: 'a1', agentId: 'agent_rw', label: '主力号'),
      AccountRow(accountId: 'a2', agentId: 'agent_rw', label: '备用号'),
    ]);
    final rwMirror = scope.sessions.mirrorFor('s_rw');
    rwMirror.applyDetail(
      SessionDetail(
        row: SessionRow(
          sessionId: 's_rw',
          agentId: 'agent_rw',
          accountId: 'a1',
          accountLabel: '主力号',
          activeModelLabel: 'Model Pro · High',
          phase: SessionPhase.SESSION_PHASE_IDLE,
        ),
        capabilities: Capabilities(
          accountSwitchMode: AccountSwitchMode.ACCOUNT_SWITCH_MODE_PORT,
        ),
      ),
    );
    final rwCatalog = ControlCatalog(
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(modelId: 'mp', displayName: 'Model Pro', available: true),
      ],
      settings: [
        SettingDescriptor(
          key: 'sandbox',
          label: '沙箱策略',
          category: SettingCategory.SETTING_CATEGORY_PERMISSION,
          scope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
          defaultValue: 'workspace_write',
          options: [
            SettingOption(
              value: 'workspace_write',
              label: '工作区写入',
              riskLevel: RiskLevel.RISK_LEVEL_MEDIUM,
            ),
          ],
        ),
      ],
    );
    final ctrl2 = TextEditingController();
    final focus2 = FocusNode();

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: Align(
            alignment: Alignment.bottomCenter,
            child: SessionComposerPanel(
              scope: scope,
              sessionId: 's_rw',
              mirror: rwMirror,
              catalog: rwCatalog,
              promptController: ctrl2,
              promptFocusNode: focus2,
            ),
          ),
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('control_model_pill')), findsOneWidget);
    expect(find.byKey(const Key('control_account_pill')), findsOneWidget);
    expect(find.byKey(const Key('control_permission_pill')), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    ctrl1.dispose();
    focus1.dispose();
    ctrl2.dispose();
    focus2.dispose();
    scope.dispose();
  });

  testWidgets('Composer action_mask drives stop/steer buttons, CANCELLING spins, and UNKNOWN shows offline queue hint', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );
    final mirror = scope.sessions.mirrorFor('s_act');
    final ctrl = TextEditingController();
    final focus = FocusNode();

    Future<void> pumpWithRow(SessionRow row) async {
      mirror.applyDetail(SessionDetail(row: row));
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: Align(
              alignment: Alignment.bottomCenter,
              child: SessionComposerPanel(
                scope: scope,
                sessionId: 's_act',
                mirror: mirror,
                catalog: null,
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ),
          ),
        ),
      );
      await tester.pump();
    }

    // 1. RUNNING with action_mask=0 (observed desktop turn) -> NO stop button!
    await pumpWithRow(
      SessionRow(
        sessionId: 's_act',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        actionMask: 0,
      ),
    );
    expect(find.byKey(const Key('composer_stop_button')), findsNothing);
    expect(find.byKey(const Key('prompt_send_button')), findsOneWidget);

    // 2. action_mask with INTERRUPT & empty input -> shows stop button
    await pumpWithRow(
      SessionRow(
        sessionId: 's_act',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value,
      ),
    );
    expect(find.byKey(const Key('composer_stop_button')), findsOneWidget);

    // 3. CANCELLING -> shows spinning disabled button
    await pumpWithRow(
      SessionRow(
        sessionId: 's_act',
        phase: SessionPhase.SESSION_PHASE_CANCELLING,
        actionMask: 0,
      ),
    );
    expect(find.byKey(const Key('composer_cancelling_button')), findsOneWidget);
    expect(find.byKey(const Key('composer_stop_button')), findsNothing);

    // 4. UNKNOWN -> shows offline queue hint text
    await pumpWithRow(
      SessionRow(
        sessionId: 's_act',
        phase: SessionPhase.SESSION_PHASE_UNKNOWN,
        phaseReason: '桌面端未连接',
        actionMask: 0,
      ),
    );
    final tf = tester.widget<TextField>(find.byKey(const Key('prompt_input_field')));
    expect(tf.decoration?.hintText, equals('桌面端未连接，消息将自动排队…'));

    // 5. Long-press send with STEER bit (no INTERRUPT_AND_SEND bit) -> shows steer, hides interrupt
    ctrl.text = 'follow up';
    await pumpWithRow(
      SessionRow(
        sessionId: 's_act',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_STEER.value |
            SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
      ),
    );
    await tester.longPress(find.byKey(const Key('prompt_send_button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('submit_mode_enqueue')), findsOneWidget);
    expect(find.byKey(const Key('submit_mode_steer')), findsOneWidget);
    expect(find.byKey(const Key('submit_mode_interrupt')), findsNothing);
    Navigator.of(tester.element(find.byKey(const Key('submit_mode_enqueue')))).pop();
    await tester.pumpAndSettle();

    await tester.pumpWidget(const SizedBox.shrink());
    ctrl.dispose();
    focus.dispose();
    scope.dispose();
  });

  testWidgets('6-bit action_mask drives queue 4-state flush, queue badge, DISPATCH_NOW menu, flushOnIdle pill, and read-only lock', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );
    final mirror = scope.sessions.mirrorFor('s_q');
    final ctrl = TextEditingController();
    final focus = FocusNode();

    Future<void> pumpState(
      SessionRow row, {
      Capabilities? caps,
      List<QueueItem> items = const [],
    }) async {
      mirror.applyDetail(
        SessionDetail(
          row: row,
          capabilities: caps ?? Capabilities(sendMessage: true),
        ),
      );
      mirror.applyQueueState(QueueState(items: items, version: Int64(1)));
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: Align(
              alignment: Alignment.bottomCenter,
              child: SessionComposerPanel(
                scope: scope,
                sessionId: 's_q',
                mirror: mirror,
                catalog: null,
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ),
          ),
        ),
      );
      await tester.pump();
    }

    // State A: Subagents busy (DISPATCH_NOW=8, ENQUEUE=32; SEND_NOW=0, INTERRUPT=0)
    ctrl.text = 'check progress';
    await pumpState(
      SessionRow(
        sessionId: 's_q',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        activeChildren: 2,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_DISPATCH_NOW.value |
            SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
      ),
      items: [
        QueueItem(
          itemId: 'q1',
          text: 'queued msg',
          state: QueueItemState.QUEUE_ITEM_STATE_QUEUED,
        ),
      ],
    );
    expect(find.byKey(const Key('prompt_send_queue_badge')), findsOneWidget);
    final flushIconA = tester.widget<IconButton>(find.byKey(const Key('queue_flush_q1')));
    expect((flushIconA.icon as Icon).color, equals(ConduitColors.cyan));

    // Long-press send shows DISPATCH_NOW option
    await tester.longPress(find.byKey(const Key('prompt_send_button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('submit_mode_dispatch_now')), findsOneWidget);
    Navigator.of(tester.element(find.byKey(const Key('submit_mode_dispatch_now')))).pop();
    await tester.pumpAndSettle();

    // State C: Foreground busy with INTERRUPT_AND_SEND=16 -> amber flush opens confirm sheet
    await pumpState(
      SessionRow(
        sessionId: 's_q',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value |
            SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT_AND_SEND.value |
            SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
      ),
      items: [
        QueueItem(
          itemId: 'q1',
          text: 'urgent msg',
          state: QueueItemState.QUEUE_ITEM_STATE_QUEUED,
          flushOnIdle: true,
        ),
      ],
    );
    expect(find.byKey(const Key('queue_flush_on_idle_q1')), findsOneWidget);
    final flushIconC = tester.widget<IconButton>(find.byKey(const Key('queue_flush_q1')));
    expect((flushIconC.icon as Icon).color, equals(ConduitColors.amber));
    await tester.tap(find.byKey(const Key('queue_flush_q1')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('confirm_interrupt_flush_sheet')), findsOneWidget);
    expect(find.byKey(const Key('confirm_interrupt_flush_button')), findsOneWidget);
    Navigator.of(tester.element(find.byKey(const Key('confirm_interrupt_flush_sheet')))).pop();
    await tester.pumpAndSettle();

    // State D: Hard blocked -> muted flush icon, tap shows actionBlockReason SnackBar
    await pumpState(
      SessionRow(
        sessionId: 's_q',
        phase: SessionPhase.SESSION_PHASE_UNKNOWN,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
        actionBlockReason: '桌面端未连接，恢复后将自动发送',
      ),
      items: [
        QueueItem(
          itemId: 'q1',
          text: 'waiting msg',
          state: QueueItemState.QUEUE_ITEM_STATE_QUEUED,
        ),
      ],
    );
    await tester.tap(find.byKey(const Key('queue_flush_q1')));
    await tester.pump();
    expect(find.text('桌面端未连接，恢复后将自动发送'), findsOneWidget);

    // Pending input prompt + read-only lock
    await pumpState(
      SessionRow(
        sessionId: 's_q',
        phase: SessionPhase.SESSION_PHASE_WAITING_INPUT,
        pendingInputCount: 1,
        actionMask: SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
      ),
    );
    final inputField =
        tester.widget<TextField>(find.byKey(const Key('prompt_input_field')));
    expect(inputField.decoration?.hintText, equals('请在上方查看待处理问题…'));

    await pumpState(
      SessionRow(
        sessionId: 's_q',
        phase: SessionPhase.SESSION_PHASE_IDLE,
        actionMask: 0,
        actionBlockReason: '当前会话仅支持只读查看',
      ),
      caps: Capabilities(sendMessage: false),
    );
    final roField =
        tester.widget<TextField>(find.byKey(const Key('prompt_input_field')));
    expect(roField.enabled, isFalse);

    await tester.pumpWidget(const SizedBox.shrink());
    ctrl.dispose();
    focus.dispose();
    scope.dispose();
  });

  testWidgets('v3.1.4 direct-steer renders emerald button without queue badge on empty queue, restores queue badge when non-empty, and recovers draft on submit failure', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );
    final mirror = scope.sessions.mirrorFor('s_steer');
    final ctrl = TextEditingController();
    final focus = FocusNode();

    Future<void> pumpSteer({
      List<QueueItem> items = const [],
      bool paused = false,
    }) async {
      mirror.applyDetail(
        SessionDetail(
          row: SessionRow(
            sessionId: 's_steer',
            phase: SessionPhase.SESSION_PHASE_RUNNING,
            actionMask: SessionActionFlag.SESSION_ACTION_FLAG_STEER.value |
                SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
          ),
          capabilities: Capabilities(
            sendMessage: true,
            steer: true,
            interrupt: InterruptCapability.INTERRUPT_CAPABILITY_NONE,
          ),
        ),
      );
      mirror.applyQueueState(
        QueueState(items: items, paused: paused, version: Int64(1)),
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: Align(
              alignment: Alignment.bottomCenter,
              child: SessionComposerPanel(
                scope: scope,
                sessionId: 's_steer',
                mirror: mirror,
                catalog: null,
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ),
          ),
        ),
      );
      await tester.pump();
    }

    // 1. Empty queue + STEER + no INTERRUPT: no fake stop button, emerald direct-steer hint
    await pumpSteer();
    expect(find.byKey(const Key('composer_stop_button')), findsNothing);
    final tf = tester.widget<TextField>(find.byKey(const Key('prompt_input_field')));
    expect(tf.decoration?.hintText, equals('对话运行中，点击直接补充发送（长按可暂存队列）'));

    // 2. Typing text -> emerald send button, NO queue badge; long-press has steer+enqueue, NO interrupt
    ctrl.text = '补充一条细节';
    await pumpSteer();
    final bg = tester.widget<Material>(find.byKey(const Key('prompt_send_button_bg')));
    expect(bg.color, equals(ConduitColors.emerald));
    expect(find.byKey(const Key('prompt_send_queue_badge')), findsNothing);

    await tester.longPress(find.byKey(const Key('prompt_send_button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('submit_mode_steer')), findsOneWidget);
    expect(find.byKey(const Key('submit_mode_enqueue')), findsOneWidget);
    expect(find.byKey(const Key('submit_mode_interrupt')), findsNothing);
    Navigator.of(tester.element(find.byKey(const Key('submit_mode_enqueue')))).pop();
    await tester.pumpAndSettle();

    // 3. Submit failure (unconnected host) automatically restores draft text!
    await tester.tap(find.byKey(const Key('prompt_send_button')));
    await tester.pumpAndSettle();
    expect(ctrl.text, equals('补充一条细节'));
    expect(find.textContaining('发送失败'), findsOneWidget);

    // 4. Non-empty queue + STEER -> restores queue badge to preserve FIFO, emerald queue flush tooltip
    await pumpSteer(
      items: [
        QueueItem(
          itemId: 'q_s1',
          text: 'queued first',
          state: QueueItemState.QUEUE_ITEM_STATE_QUEUED,
        ),
      ],
    );
    expect(find.byKey(const Key('prompt_send_queue_badge')), findsOneWidget);
    final flushBtn = tester.widget<IconButton>(find.byKey(const Key('queue_flush_q_s1')));
    expect(flushBtn.tooltip, equals('运行中直接发送'));
    expect((flushBtn.icon as Icon).color, equals(ConduitColors.emerald));

    await tester.pumpWidget(const SizedBox.shrink());
    ctrl.dispose();
    focus.dispose();
    scope.dispose();
  });

  testWidgets('v3.1.5 separated user message stack omits empty text bubble, separates media/files from text, and formats RetryNotice + StepGroupBlock', (WidgetTester tester) async {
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
    final legacyBgRe = RegExp(r'后台运行中');
    final bareCmdArrowRe = RegExp(r'=>\s*(?:widget\.)?scope\.commands\.');

    final violations = <String>[];
    for (final entity in libDir.listSync(recursive: true)) {
      if (entity is! File || !entity.path.endsWith('.dart')) continue;
      final normPath = entity.path.replaceAll('\\', '/');
      if (normPath.contains('/gen/') || normPath.startsWith('lib/gen/')) continue;

      final content = entity.readAsStringSync();
      // Only the specified fallback display copy can name the desktop app.
      final logic = normPath.endsWith('/input/pending_input_panel.dart')
          ? content.replaceFirst("'请在电脑端 Antigravity 完成选择，确认后这里会自动同步'", "''")
          : content;
      if (vendorRe.hasMatch(logic)) {
        violations.add('Vendor hardcode in $normPath');
      }
      if (sidecarRe.hasMatch(content)) {
        violations.add('Client-side vendor sidecar filter in $normPath');
      }
      if (!normPath.endsWith('conduit_snackbar.dart') && snackRe.hasMatch(content)) {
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

  testWidgets('RemoteImageGalleryPage supports horizontal swipe across multiple images', (WidgetTester tester) async {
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
  });

  testWidgets('RemoteImageGalleryPage consecutive deletes track shifting indices accurately', (WidgetTester tester) async {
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
  });

  testWidgets('RemoteImageGalleryPage falls back to prepareFileAccess for legacy unregistered file_* blobIds', (WidgetTester tester) async {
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
  });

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

  testWidgets('GhostSubmitBubble renders cyan slash pill identical to persisted UserMessageBlock', (WidgetTester tester) async {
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

    expect(find.byKey(const Key('ghost_submit_cmd_slash_ghost')), findsOneWidget);
    expect(find.byKey(const Key('user_slash_pill_goal')), findsOneWidget);
  });
}

class _LegacyFileFallbackVfsClient extends VfsClient {
  _LegacyFileFallbackVfsClient(this.bytes) : super(connectionGetter: () => null);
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
