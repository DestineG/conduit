part of 'chat_viewport_and_slash_test.dart';

void _composerCases() {
  testWidgets(
    'ComposerPanel uses universal add icon, shows fallbackModelName, and RUNNING_BACKGROUND exposes active badge',
    (WidgetTester tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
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
      expect(
        (attachBtn.icon as Icon).icon,
        equals(Icons.add_circle_outline_rounded),
      );
      expect(find.text('Model Alpha · High'), findsOneWidget);
      expect(find.text('查看协作 ›'), findsOneWidget);

      final bgMeta = sessionPhaseIconMeta(
        SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND,
      );
      expect(bgMeta.label, equals('运行中'));
      expect(bgMeta.color, equals(ConduitPalette.dark.emerald));

      final cancellingMeta = sessionPhaseIconMeta(
        SessionPhase.SESSION_PHASE_CANCELLING,
      );
      expect(cancellingMeta.label, equals('正在停止…'));
      expect(cancellingMeta.color, equals(ConduitPalette.dark.amber));

      final unknownMeta = sessionPhaseIconMeta(
        SessionPhase.SESSION_PHASE_UNKNOWN,
      );
      expect(unknownMeta.label, equals('未同步'));
      expect(unknownMeta.color, equals(ConduitPalette.dark.textMuted));

      await tester.pumpWidget(const SizedBox.shrink());
      ctrl.dispose();
      focus.dispose();
      scope.dispose();
    },
  );

  testWidgets(
    'Unified Composer Card hides dead pills for read-only agent and shows compact chips for editable agent',
    (WidgetTester tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
      );

      // Case 1: all settings READ_ONLY
      final roMirror = scope.sessions.mirrorFor('s_ro');
      roMirror.applyDetail(
        SessionDetail(
          row: SessionRow(
            sessionId: 's_ro',
            agentId: 'agent_ro',
            activeModelLabel: 'Model Studio',
            phase: SessionPhase.SESSION_PHASE_IDLE,
          ),
          capabilities: Capabilities(),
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

      // Case 2: editable permission setting
      final rwMirror = scope.sessions.mirrorFor('s_rw');
      rwMirror.applyDetail(
        SessionDetail(
          row: SessionRow(
            sessionId: 's_rw',
            agentId: 'agent_rw',
            activeModelLabel: 'Model Pro · High',
            phase: SessionPhase.SESSION_PHASE_IDLE,
          ),
          capabilities: Capabilities(),
        ),
      );
      final rwCatalog = ControlCatalog(
        modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
        models: [
          ModelDescriptor(
            modelId: 'mp',
            displayName: 'Model Pro',
            available: true,
          ),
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
      expect(find.byKey(const Key('control_permission_pill')), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
      ctrl1.dispose();
      focus1.dispose();
      ctrl2.dispose();
      focus2.dispose();
      scope.dispose();
    },
  );

  testWidgets(
    'Composer action_mask drives stop/steer buttons, CANCELLING spins, and UNKNOWN shows offline queue hint',
    (WidgetTester tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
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
      expect(
        find.byKey(const Key('composer_cancelling_button')),
        findsOneWidget,
      );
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
      final tf = tester.widget<TextField>(
        find.byKey(const Key('prompt_input_field')),
      );
      expect(tf.decoration?.hintText, equals('桌面端未连接，消息将自动排队…'));

      // 5. Long-press send with STEER bit (no INTERRUPT_AND_SEND bit) -> shows steer, hides interrupt
      ctrl.text = 'follow up';
      await pumpWithRow(
        SessionRow(
          sessionId: 's_act',
          phase: SessionPhase.SESSION_PHASE_RUNNING,
          actionMask:
              SessionActionFlag.SESSION_ACTION_FLAG_STEER.value |
              SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value,
        ),
      );
      await tester.longPress(find.byKey(const Key('prompt_send_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('submit_mode_enqueue')), findsOneWidget);
      expect(find.byKey(const Key('submit_mode_steer')), findsOneWidget);
      expect(find.byKey(const Key('submit_mode_interrupt')), findsNothing);
      Navigator.of(tester.element(find.byKey(const Key('submit_mode_enqueue'))))
          .pop();
      await tester.pumpAndSettle();

      await tester.pumpWidget(const SizedBox.shrink());
      ctrl.dispose();
      focus.dispose();
      scope.dispose();
    },
  );

  testWidgets(
    '6-bit action_mask drives queue 4-state flush, queue badge, DISPATCH_NOW menu, flushOnIdle pill, and read-only lock',
    (WidgetTester tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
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
          actionMask:
              SessionActionFlag.SESSION_ACTION_FLAG_DISPATCH_NOW.value |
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
      final flushIconA = tester.widget<IconButton>(
        find.byKey(const Key('queue_flush_q1')),
      );
      expect((flushIconA.icon as Icon).color, equals(ConduitPalette.dark.cyan));

      // Long-press send shows DISPATCH_NOW option
      await tester.longPress(find.byKey(const Key('prompt_send_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('submit_mode_dispatch_now')), findsOneWidget);
      Navigator.of(
        tester.element(find.byKey(const Key('submit_mode_dispatch_now'))),
      ).pop();
      await tester.pumpAndSettle();

      // State C: Foreground busy with INTERRUPT_AND_SEND=16 -> amber flush opens confirm sheet
      await pumpState(
        SessionRow(
          sessionId: 's_q',
          phase: SessionPhase.SESSION_PHASE_RUNNING,
          actionMask:
              SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value |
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
      final flushIconC = tester.widget<IconButton>(
        find.byKey(const Key('queue_flush_q1')),
      );
      expect(
        (flushIconC.icon as Icon).color,
        equals(ConduitPalette.dark.amber),
      );
      await tester.tap(find.byKey(const Key('queue_flush_q1')));
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('confirm_interrupt_flush_sheet')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('confirm_interrupt_flush_button')),
        findsOneWidget,
      );
      Navigator.of(
        tester.element(find.byKey(const Key('confirm_interrupt_flush_sheet'))),
      ).pop();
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
      final inputField = tester.widget<TextField>(
        find.byKey(const Key('prompt_input_field')),
      );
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
      final roField = tester.widget<TextField>(
        find.byKey(const Key('prompt_input_field')),
      );
      expect(roField.enabled, isFalse);

      await tester.pumpWidget(const SizedBox.shrink());
      ctrl.dispose();
      focus.dispose();
      scope.dispose();
    },
  );

  testWidgets(
    'v3.1.4 direct-steer renders emerald button without queue badge on empty queue, restores queue badge when non-empty, and recovers draft on submit failure',
    (WidgetTester tester) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({
          Duration timeout = const Duration(milliseconds: 500),
        }) async => const [],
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
              actionMask:
                  SessionActionFlag.SESSION_ACTION_FLAG_STEER.value |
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
      final tf = tester.widget<TextField>(
        find.byKey(const Key('prompt_input_field')),
      );
      expect(tf.decoration?.hintText, equals('对话运行中，点击直接补充发送（长按可暂存队列）'));

      // 2. Typing text -> emerald send button, NO queue badge; long-press has steer+enqueue, NO interrupt
      ctrl.text = '补充一条细节';
      await pumpSteer();
      final bg = tester.widget<Material>(
        find.byKey(const Key('prompt_send_button_bg')),
      );
      expect(bg.color, equals(ConduitPalette.dark.emerald));
      expect(find.byKey(const Key('prompt_send_queue_badge')), findsNothing);

      await tester.longPress(find.byKey(const Key('prompt_send_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('submit_mode_steer')), findsOneWidget);
      expect(find.byKey(const Key('submit_mode_enqueue')), findsOneWidget);
      expect(find.byKey(const Key('submit_mode_interrupt')), findsNothing);
      Navigator.of(tester.element(find.byKey(const Key('submit_mode_enqueue'))))
          .pop();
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
      final flushBtn = tester.widget<IconButton>(
        find.byKey(const Key('queue_flush_q_s1')),
      );
      expect(flushBtn.tooltip, equals('运行中直接发送'));
      expect(
        (flushBtn.icon as Icon).color,
        equals(ConduitPalette.dark.emerald),
      );

      await tester.pumpWidget(const SizedBox.shrink());
      ctrl.dispose();
      focus.dispose();
      scope.dispose();
    },
  );
}
