import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:conduit_mobile/app.dart';
import 'package:conduit_mobile/core/crypto/short_code.dart';
import 'package:conduit_mobile/core/platform/deep_link_service.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/state/conduit_controller.dart';
import 'package:conduit_mobile/core/state/session_metadata.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/core/transport/lan_discovery.dart';
import 'package:conduit_mobile/features/controls/control_bar.dart';
import 'package:conduit_mobile/features/pairing/pairing_page.dart';
import 'package:conduit_mobile/features/pairing/qr_scanner_page.dart';
import 'package:conduit_mobile/features/session_detail/session_detail_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/approval_card.dart';
import 'package:conduit_mobile/features/session_detail/widgets/file_preview_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline_widgets.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/features/swarm/swarm_panel_page.dart';
import 'package:conduit_mobile/features/usage/usage_stats_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/approval.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/session.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:conduit_mobile/widgets/conduit_snackbar.dart';
import 'package:fixnum/fixnum.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _NoopDeepLinkService extends DeepLinkService {
  @override
  Future<void> start() async {}
}

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });
  testWidgets('ConduitApp renders dark navigation shell and minimal PairingPage without debug clutter',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      lanDiscoverer: ({Duration timeout = const Duration(seconds: 1)}) async =>
          const [],
    );
    await tester.runAsync(() => controller.initialize());

    await tester.pumpWidget(ConduitApp(controller: controller));
    await tester.pump();

    expect(find.text('Conduit'), findsOneWidget);
    expect(find.text('会话'), findsOneWidget);
    expect(find.text('连接'), findsOneWidget);
    expect(find.text('设置'), findsOneWidget);

    // Slim Sessions AppBar has ONLY 3 action icons (search, usage, add)
    expect(find.byKey(const Key('toggle_search_button')), findsOneWidget);
    expect(find.byKey(const Key('open_usage_stats_button')), findsOneWidget);
    expect(find.byKey(const Key('create_session_button')), findsOneWidget);
    expect(find.byKey(const Key('toggle_archived_view_button')), findsNothing);
    expect(find.byKey(const Key('toggle_group_view_button')), findsNothing);

    // Switch to Pairing tab
    await tester.tap(find.text('连接'));
    await tester.pumpAndSettle();

    expect(find.text('连接电脑'), findsOneWidget);
    expect(find.byKey(const Key('qr_scan_button')), findsOneWidget);
    expect(find.byKey(const Key('universal_pair_input')), findsOneWidget);
    // Zero debug clutter or empty-state nearby card
    expect(find.byKey(const Key('quick_fill_loopback_chip')), findsNothing);
    expect(find.byKey(const Key('advanced_endpoint_toggle')), findsNothing);
    expect(find.text('附近电脑'), findsNothing);

    // Local CRC error on malformed 10-char short code (0ms client-side check)
    await tester.enterText(
      find.byKey(const Key('universal_pair_input')),
      '8B018-7BSHQ',
    );
    await tester.tap(find.byKey(const Key('pair_submit_button')));
    await tester.pump();
    expect(find.text('配对码校验失败，请检查是否输错字符'), findsOneWidget);

    controller.dispose();
  });

  testWidgets('ApprovalCard renders risk badge, command, and triggers decision callback',
      (WidgetTester tester) async {
    ApprovalAction? chosen;
    final approval = Approval(
      approvalId: 'apr-42',
      sessionId: 'sess-1',
      title: '执行数据库迁移脚本',
      summary: '将对本地 SQLite 执行 schema 升级',
      commandLine: 'go run ./cmd/migrate up',
      toolName: 'run_command',
      kind: ApprovalKind.APPROVAL_KIND_SHELL_EXEC,
      riskLevel: RiskLevel.RISK_LEVEL_HIGH,
      state: ApprovalState.APPROVAL_STATE_PENDING,
      version: Int64(1),
      allowedActions: [
        ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE,
        ApprovalAction.APPROVAL_ACTION_APPROVE_SESSION,
        ApprovalAction.APPROVAL_ACTION_REJECT,
      ],
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ApprovalCard(
            approval: approval,
            capabilities: Capabilities(
              interactiveApproval: ApprovalCapability.APPROVAL_CAPABILITY_HOOK,
            ),
            isSubmitting: false,
            onDecide: (_, action) async {
              chosen = action;
            },
          ),
        ),
      ),
    );

    expect(find.text('高风险'), findsOneWidget);
    expect(find.text('执行数据库迁移脚本'), findsOneWidget);
    expect(find.text('允许本次'), findsOneWidget);
    expect(find.text('本会话允许'), findsOneWidget);
    expect(find.text('拒绝'), findsOneWidget);

    await tester.tap(find.byKey(const Key('approve_once_apr-42')));
    await tester.pump();
    expect(chosen, equals(ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE));
  });

  testWidgets('TimelineItemView renders collapsible Thinking, FileDiff, and Subagent jump',
      (WidgetTester tester) async {
    String? jumpedChild;
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ListView(
            padding: const EdgeInsets.all(12),
            children: [
              TimelineItemView(
                item: Item(
                  itemId: 'think-1',
                  kind: ItemKind.ITEM_KIND_THINKING,
                  status: ItemStatus.ITEM_STATUS_COMPLETED,
                  text: 'Analyzing protocol transcripts...',
                ),
              ),
              const SizedBox(height: 8),
              TimelineItemView(
                item: Item(
                  itemId: 'diff-1',
                  kind: ItemKind.ITEM_KIND_FILE_DIFF,
                  status: ItemStatus.ITEM_STATUS_COMPLETED,
                  fileDiff: FileDiffData(
                    filePath: 'lib/core/crypto/conduit_crypto.dart',
                    changeType: FileChangeType.FILE_CHANGE_TYPE_MODIFY,
                    additions: 2,
                    deletions: 1,
                    unifiedDiff: '@@ -1,2 +1,3 @@\n-old line\n+new line\n+second line',
                  ),
                ),
              ),
              const SizedBox(height: 8),
              TimelineItemView(
                item: Item(
                  itemId: 'sub-1',
                  kind: ItemKind.ITEM_KIND_SUBAGENT_SPAWN,
                  status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
                  subagent: SubagentSpawnData(
                    childSessionId: 'child-99',
                    roleName: 'verifier',
                    taskSummary: 'Run integration tests',
                    childStatus: SessionStatus.SESSION_STATUS_RUNNING,
                  ),
                ),
                onOpenSubagent: (id) => jumpedChild = id,
              ),
            ],
          ),
        ),
      ),
    );

    expect(find.text('思考过程 (Thinking)'), findsOneWidget);
    expect(find.text('lib/core/crypto/conduit_crypto.dart'), findsOneWidget);
    expect(find.text('+2'), findsOneWidget);
    expect(find.text('-1'), findsOneWidget);

    await tester.tap(find.text('Subagent · verifier'));
    await tester.pump();
    expect(jumpedChild, equals('child-99'));
  });

  testWidgets('SessionDetailPage resolves readonly_hint from metadataJson and generic fallback',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    // Case 1: Server-supplied metadata_json.readonly_hint takes priority
    final timeline = controller.timelineFor('sess-readonly-meta');
    timeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-readonly-meta',
          agentId: 'custom-agent',
          title: '本机历史对话：测试服务端透传只读提示',
          modelName: 'gemini-3-pro',
          status: SessionStatus.SESSION_STATUS_IDLE,
          metadataJson: '{"readonly_hint":"服务端透传的平台只读引导文案"}',
          capabilities: Capabilities(
            sendMessage: false,
            createSession: false,
          ),
        ),
        snapshotSeq: Int64(12),
        items: [
          Item(
            itemId: 'notice-trunc',
            kind: ItemKind.ITEM_KIND_SYSTEM_NOTICE,
            status: ItemStatus.ITEM_STATUS_COMPLETED,
            text: '已省略更早历史（仅加载尾部最近 512 KiB 记录）',
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-readonly-meta',
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('prompt_composer_input')), findsNothing);
    expect(find.byKey(const Key('readonly_session_banner')), findsOneWidget);
    expect(find.text('服务端透传的平台只读引导文案'), findsOneWidget);
    expect(find.textContaining('已省略更早历史'), findsOneWidget);

    // Case 2: Generic fallback when neither metadataJson nor AgentInfo specifies a hint
    final fallbackTimeline = controller.timelineFor('sess-readonly-fallback');
    fallbackTimeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-readonly-fallback',
          agentId: 'custom-agent',
          title: '通用只读兜底测试',
          status: SessionStatus.SESSION_STATUS_IDLE,
          capabilities: Capabilities(sendMessage: false),
        ),
        snapshotSeq: Int64(1),
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-readonly-fallback',
        ),
      ),
    );
    await tester.pump();

    expect(find.text('当前会话处于只读观察模式，暂不支持远程发送指令'), findsOneWidget);

    controller.dispose();
  });

  testWidgets('SessionsPage renders model name, token usage pill, and read-only badge',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    // Populate a session via snapshot-equivalent timeline metadata + sortedSessions override check
    final sess = Session(
      sessionId: 'agy:demo-50',
      agentId: 'antigravity',
      title: '这是一个较长的中文历史对话标题，用于验证多会话列表卡片的两行截断与信息层次展示效果',
      modelName: 'gemini-3-pro',
      status: SessionStatus.SESSION_STATUS_IDLE,
      headSeq: Int64(42),
      usage: UsageMetrics(
        inputTokens: Int64(10000),
        outputTokens: Int64(2500),
      ),
      capabilities: Capabilities(sendMessage: false),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(
          controller: _FakePopulatedController(
            store: InMemoryDeviceStore(),
            deepLinkService: _NoopDeepLinkService(),
            sessions: [sess],
          ),
          onOpenPairing: () {},
        ),
      ),
    );
    await tester.pump();

    expect(find.text('gemini-3-pro'), findsOneWidget);
    expect(find.text('12.5k tok'), findsOneWidget);
    expect(find.text('只读'), findsOneWidget);

    controller.dispose();
  });

  testWidgets('SessionsPage renders Recent Top 5, default-collapsed categories, draft badge, and live search',
      (WidgetTester tester) async {
    final sessions = [
      // Tier 1: Running + pinned + project -> promoted ONLY to Tier 1 (not duplicated!)
      Session(
        sessionId: 's-running',
        agentId: 'default-agent',
        title: '正在运行的置顶项目会话',
        status: SessionStatus.SESSION_STATUS_RUNNING,
        pinned: true,
        updatedAtMs: Int64(900),
        metadataJson: '{"project_id":"p1","project_name":"Tools"}',
      ),
      // Tier 2: Pinned idle
      Session(
        sessionId: 's-pinned',
        agentId: 'default-agent',
        title: '已置顶的普通会话',
        status: SessionStatus.SESSION_STATUS_IDLE,
        pinned: true,
        updatedAtMs: Int64(800),
      ),
      // Tier 3: Recent Top 5 (timestamps 700..300)
      for (var i = 1; i <= 5; i++)
        Session(
          sessionId: 's-recent-$i',
          agentId: 'default-agent',
          title: '最近活跃会话 $i',
          status: SessionStatus.SESSION_STATUS_IDLE,
          updatedAtMs: Int64(700 - i * 10),
          metadataJson: i == 1 ? '{"project_id":"p1","project_name":"Tools"}' : '',
        ),
      // Tier 4: Project idle (older than Top 5 -> lands in collapsed Projects)
      Session(
        sessionId: 's-project',
        agentId: 'default-agent',
        title: '项目内历史会话',
        status: SessionStatus.SESSION_STATUS_IDLE,
        updatedAtMs: Int64(200),
        metadataJson: '{"project_id":"p1","project_name":"Tools"}',
      ),
      // Tier 5: Standalone conversation (older than Top 5 -> lands in collapsed Conversations)
      Session(
        sessionId: 's-conv',
        agentId: 'default-agent',
        title: '独立对话会话',
        status: SessionStatus.SESSION_STATUS_IDLE,
        updatedAtMs: Int64(150),
      ),
      // Tier 6: Background / Automation (collapsed by default)
      Session(
        sessionId: 's-bg',
        agentId: 'default-agent',
        title: '后台自动化任务',
        status: SessionStatus.SESSION_STATUS_IDLE,
        updatedAtMs: Int64(100),
        metadataJson: '{"session_category":"background"}',
      ),
    ];

    final fakeCtrl = _FakePopulatedController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      sessions: sessions,
    );
    fakeCtrl.setDraft('s-pinned', '未发送草稿内容');

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(
          controller: fakeCtrl,
          onOpenPairing: () {},
        ),
      ),
    );
    await tester.pump();

    // Top 3 tiers expanded by default; promoted running session appears ONLY ONCE
    expect(find.byKey(const Key('section_header_attention')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-running')), findsOneWidget);
    expect(find.byKey(const Key('section_header_pinned')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-pinned')), findsOneWidget);
    expect(find.byKey(const Key('draft_badge_s-pinned')), findsOneWidget);
    expect(find.byKey(const Key('section_header_recent')), findsOneWidget);

    // Lower categories are collapsed by default!
    await tester.scrollUntilVisible(
      find.byKey(const Key('section_header_projects')),
      200,
    );
    expect(find.byKey(const Key('section_header_projects')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-project')), findsNothing);

    await tester.scrollUntilVisible(
      find.byKey(const Key('section_header_conversations')),
      200,
    );
    expect(find.byKey(const Key('section_header_conversations')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-conv')), findsNothing);

    await tester.scrollUntilVisible(
      find.byKey(const Key('section_header_background')),
      200,
    );
    expect(find.byKey(const Key('section_header_background')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-bg')), findsNothing);

    // Tap background header to expand
    await tester.tap(find.byKey(const Key('section_header_background')));
    await tester.pump();
    await tester.scrollUntilVisible(
      find.byKey(const Key('session_card_s-bg')),
      200,
    );
    expect(find.byKey(const Key('session_card_s-bg')), findsOneWidget);

    // Live search finds sessions inside collapsed groups immediately
    await tester.tap(find.byKey(const Key('toggle_search_button')));
    await tester.pump();
    await tester.enterText(
      find.byKey(const Key('sessions_search_input')),
      '独立对话会话',
    );
    await tester.pump();
    expect(find.byKey(const Key('session_card_s-conv')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-pinned')), findsNothing);

    // Close search & toggle flat view via controller (moved to SettingsPage)
    await tester.tap(find.byKey(const Key('toggle_search_button')));
    await tester.pump();
    fakeCtrl.toggleGroupSessionsView();
    await tester.pump();
    expect(find.byKey(const Key('section_header_attention')), findsNothing);

    fakeCtrl.dispose();
  });

  testWidgets('SessionDetailPage renders reverse-indexed olderItems in chronological order and detaches on dispose',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    final timeline = controller.timelineFor('sess-center');
    timeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-center',
          title: '分页顺序验证',
          status: SessionStatus.SESSION_STATUS_IDLE,
          capabilities: Capabilities(
            sendMessage: true,
            extensions: ['conduit.history.v1'],
          ),
          metadataJson: '{"has_older_history":true,"oldest_cursor":"off:100"}',
        ),
        snapshotSeq: Int64(20),
        items: [
          Item(
            itemId: 'live-1',
            kind: ItemKind.ITEM_KIND_USER_MESSAGE,
            text: 'LIVE_MESSAGE_BOTTOM',
          ),
        ],
      ),
    );
    timeline.prependOlderItems(
      [
        Item(
          itemId: 'old-1',
          kind: ItemKind.ITEM_KIND_USER_MESSAGE,
          text: 'OLDER_MESSAGE_FIRST',
        ),
        Item(
          itemId: 'old-2',
          kind: ItemKind.ITEM_KIND_USER_MESSAGE,
          text: 'OLDER_MESSAGE_SECOND',
        ),
      ],
      hasMore: false,
      nextCursor: 'off:0',
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-center',
        ),
      ),
    );
    await tester.pump();

    expect(controller.attachRefCount('sess-center'), equals(1));

    // Scroll up to bring older items into view and verify strict top-to-bottom visual order:
    // OLDER_MESSAGE_FIRST (y1) < OLDER_MESSAGE_SECOND (y2) < LIVE_MESSAGE_BOTTOM (y3)
    final listFinder = find.byKey(const Key('session_timeline_list'));
    await tester.drag(listFinder, const Offset(0, 400));
    await tester.pump();

    final y1 = tester.getTopLeft(find.text('OLDER_MESSAGE_FIRST')).dy;
    final y2 = tester.getTopLeft(find.text('OLDER_MESSAGE_SECOND')).dy;
    final y3 = tester.getTopLeft(find.text('LIVE_MESSAGE_BOTTOM')).dy;
    expect(y1, lessThan(y2));
    expect(y2, lessThan(y3));

    // Unmount page -> dispose() MUST call detachSession and bring refCount back to 0
    await tester.pumpWidget(const MaterialApp(home: SizedBox.shrink()));
    await tester.pump();
    expect(controller.attachRefCount('sess-center'), equals(0));

    controller.dispose();
  });

  testWidgets('StepGroupBlock folds >=2 consecutive completed steps while keeping running step expanded',
      (WidgetTester tester) async {
    final items = [
      Item(
        itemId: 'u-1',
        kind: ItemKind.ITEM_KIND_USER_MESSAGE,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        text: '请分析代码',
      ),
      Item(
        itemId: 't-1',
        kind: ItemKind.ITEM_KIND_THINKING,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        text: 'Step 1 thinking',
      ),
      Item(
        itemId: 'tc-1',
        kind: ItemKind.ITEM_KIND_TOOL_CALL,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        toolCall: ToolCallData(toolName: 'read_file'),
      ),
      Item(
        itemId: 'term-1',
        kind: ItemKind.ITEM_KIND_TERMINAL_OUTPUT,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        terminal: TerminalOutputData(commandLine: 'go test ./...'),
      ),
      Item(
        itemId: 'tc-running',
        kind: ItemKind.ITEM_KIND_TOOL_CALL,
        status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
        toolCall: ToolCallData(toolName: 'running_tool'),
      ),
    ];

    final grouped = groupTimelineItems(items);
    // Expected: [single(u-1), stepGroup(t-1, tc-1, term-1), single(tc-running)]
    expect(grouped.length, equals(3));
    expect(grouped[0].isGroup, isFalse);
    expect(grouped[1].isGroup, isTrue);
    expect(grouped[1].groupItems!.length, equals(3));
    expect(grouped[2].isGroup, isFalse);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ListView(
            padding: const EdgeInsets.all(12),
            children: [
              StepGroupBlock(items: grouped[1].groupItems!),
              const SizedBox(height: 8),
              TimelineItemView(item: grouped[2].item!),
            ],
          ),
        ),
      ),
    );

    // Collapsed by default; running tool remains directly visible
    expect(find.text('已执行 3 个步骤（点击展开）'), findsOneWidget);
    expect(find.text('read_file'), findsNothing);
    expect(find.text('running_tool'), findsOneWidget);

    // Tap to expand in place
    await tester.tap(find.byKey(const Key('step_group_toggle_t-1')));
    await tester.pump();
    expect(find.text('read_file'), findsOneWidget);
    expect(find.text('\$ go test ./...'), findsOneWidget);

    // Tap again to collapse
    await tester.tap(find.byKey(const Key('step_group_toggle_t-1')));
    await tester.pump();
    expect(find.text('read_file'), findsNothing);
  });

  testWidgets('SessionDetailPage multi-frame scroll convergence reaches final reply without false bottom pill',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    final timeline = controller.timelineFor('sess-long-converge');
    final manyItems = <Item>[
      for (var i = 1; i <= 20; i++)
        Item(
          itemId: 'md-$i',
          kind: ItemKind.ITEM_KIND_MARKDOWN,
          status: ItemStatus.ITEM_STATUS_COMPLETED,
          text: '段落 $i\n\n${'这是一段较长的回复内容用于制造可变高度 SliverList 布局。' * 4}',
        ),
      Item(
        itemId: 'md-final',
        kind: ItemKind.ITEM_KIND_MARKDOWN,
        status: ItemStatus.ITEM_STATUS_COMPLETED,
        text: 'FINAL_BOTTOM_REPLY_SEQ_21',
      ),
    ];

    timeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-long-converge',
          title: '多帧收敛滚底测试',
          status: SessionStatus.SESSION_STATUS_IDLE,
        ),
        snapshotSeq: Int64(21),
        items: manyItems,
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-long-converge',
        ),
      ),
    );
    // Pump several frames to allow multi-frame convergence loop to settle
    for (var f = 0; f < 10; f++) {
      await tester.pump(const Duration(milliseconds: 16));
    }

    expect(find.text('FINAL_BOTTOM_REPLY_SEQ_21'), findsOneWidget);
    expect(find.byKey(const Key('scroll_to_bottom_button')), findsNothing);

    controller.dispose();
  });

  testWidgets('SessionsPage card menu supports pin/rename/archive/delete and archived view toggle',
      (WidgetTester tester) async {
    final activeSession = Session(
      sessionId: 's-manage-1',
      agentId: 'default-agent',
      title: '可管理会话',
      status: SessionStatus.SESSION_STATUS_IDLE,
      updatedAtMs: Int64(200),
      capabilities: Capabilities(
        extensions: [
          'conduit.session.v1:rename',
          'conduit.session.v1:pin',
          'conduit.session.v1:archive',
          'conduit.session.v1:delete',
        ],
      ),
    );
    final archivedSession = Session(
      sessionId: 's-archived-1',
      agentId: 'default-agent',
      title: '已归档历史会话',
      status: SessionStatus.SESSION_STATUS_IDLE,
      archived: true,
      updatedAtMs: Int64(100),
      capabilities: Capabilities(
        extensions: ['conduit.session.v1:archive', 'conduit.session.v1:delete'],
      ),
    );

    final fakeCtrl = _FakePopulatedController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      sessions: [activeSession, archivedSession],
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(
          controller: fakeCtrl,
          onOpenPairing: () {},
        ),
      ),
    );
    await tester.pump();

    // Active view shows activeSession, hides archivedSession
    expect(find.byKey(const Key('session_card_s-manage-1')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-archived-1')), findsNothing);

    // Open card ⋮ menu -> verify all 4 capability-gated actions appear
    await tester.tap(find.byKey(const Key('session_menu_s-manage-1')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('session_action_pin')), findsOneWidget);
    expect(find.byKey(const Key('session_action_rename')), findsOneWidget);
    expect(find.byKey(const Key('session_action_archive')), findsOneWidget);
    expect(find.byKey(const Key('session_action_delete')), findsOneWidget);

    // Tap Pin -> invokes updateSession(pinned: true)
    await tester.tap(find.byKey(const Key('session_action_pin')));
    await tester.pumpAndSettle();
    expect(fakeCtrl.lastUpdatedPinned, isTrue);

    // Open menu -> tap Rename -> enter new title -> save (must cleanly dispose without assertion)
    await tester.tap(find.byKey(const Key('session_menu_s-manage-1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('session_action_rename')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('rename_session_input')),
      '重命名后的标题',
    );
    await tester.tap(find.byKey(const Key('rename_session_confirm')));
    await tester.pumpAndSettle();
    expect(fakeCtrl.lastUpdatedTitle, equals('重命名后的标题'));
    expect(find.text('重命名后的标题'), findsOneWidget);

    // Open menu again -> tap Delete -> confirm dialog -> invokes deleteSession
    await tester.tap(find.byKey(const Key('session_menu_s-manage-1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('session_action_delete')));
    await tester.pumpAndSettle();
    expect(find.textContaining('不可恢复'), findsOneWidget);
    await tester.tap(find.byKey(const Key('delete_session_confirm')));
    await tester.pumpAndSettle();
    expect(fakeCtrl.lastDeletedSessionId, equals('s-manage-1'));
    expect(find.byKey(const Key('session_card_s-manage-1')), findsNothing);

    // Toggle archived view via controller (moved to SettingsPage) -> shows archived banner
    await fakeCtrl.toggleShowArchivedSessions();
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('archived_view_banner')), findsOneWidget);
    expect(find.byKey(const Key('session_card_s-archived-1')), findsOneWidget);

    fakeCtrl.dispose();
  });

  testWidgets('SessionDetailPage shows live pulsing activity bar with activity_label and fallback',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    // Case 1: Explicit activity_label in metadata_json
    final timeline = controller.timelineFor('sess-live-activity');
    timeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-live-activity',
          title: '实时活动状态测试',
          status: SessionStatus.SESSION_STATUS_RUNNING,
          metadataJson: '{"activity_label":"等待子代理执行 (1)","active_subagents":1}',
        ),
        snapshotSeq: Int64(1),
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-live-activity',
        ),
      ),
    );
    await tester.pump();
    expect(find.byKey(const Key('live_activity_bar')), findsOneWidget);
    expect(find.text('等待子代理执行 (1)'), findsOneWidget);

    // Case 2: Empty activity_label falls back to generic Chinese copy
    final fallbackTimeline = controller.timelineFor('sess-live-fallback');
    fallbackTimeline.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 'sess-live-fallback',
          title: '默认活动文案测试',
          status: SessionStatus.SESSION_STATUS_RUNNING,
        ),
        snapshotSeq: Int64(1),
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'sess-live-fallback',
        ),
      ),
    );
    await tester.pump();
    expect(find.byKey(const Key('live_activity_bar')), findsOneWidget);
    expect(find.text('Agent 正在思考与执行...'), findsOneWidget);

    controller.dispose();
  });

  testWidgets('showConduitSnackBar immediately clears queued SnackBars without 4s FIFO delay',
      (WidgetTester tester) async {
    late ScaffoldMessengerState messenger;
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: Builder(
            builder: (ctx) {
              messenger = ScaffoldMessenger.of(ctx);
              return const SizedBox.shrink();
            },
          ),
        ),
      ),
    );

    showConduitSnackBar(messenger, '已归档会话');
    await tester.pump();
    expect(find.text('已归档会话'), findsOneWidget);

    // Immediately fire second SnackBar -> old one cleared, new one visible right away
    showConduitSnackBar(messenger, '已删除会话');
    await tester.pump();
    expect(find.text('已归档会话'), findsNothing);
    expect(find.text('已删除会话'), findsOneWidget);
  });

  testWidgets('Track 1: SessionDetailPage shows branch drawer button and lists branches',
      (WidgetTester tester) async {
    final controller = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => controller.initialize());

    controller.seedSessionsForTest([
      Session(
        sessionId: 'p-1',
        title: 'Parent Main',
        status: SessionStatus.SESSION_STATUS_IDLE,
        metadataJson: '{"branch_count":1,"active_branch_count":1}',
      ),
      Session(
        sessionId: 'b-1',
        parentSessionId: 'p-1',
        title: 'Side Branch Topic',
        status: SessionStatus.SESSION_STATUS_RUNNING,
        metadataJson:
            '{"child_kind":"branch","parent_title":"Parent Main","activity_label":"等待子代理执行 (1)"}',
      ),
    ]);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: controller,
          sessionId: 'p-1',
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('detail_branches_button')), findsOneWidget);
    expect(find.text('🔀 1'), findsOneWidget);

    await tester.tap(find.byKey(const Key('detail_branches_button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('branches_bottom_sheet')), findsOneWidget);
    expect(find.text('Side Branch Topic'), findsOneWidget);

    controller.dispose();
  });

  testWidgets('Track 2: ComposerControlBar supports model+effort picker, READ_ONLY lock, high-risk permission confirmation, and slash overlay',
      (WidgetTester tester) async {
    ModelSelection? pickedModel;
    SettingValue? pickedSetting;
    bool? pickedConfirmed;
    SlashCommand? pickedSlash;

    final catalog = ControlCatalog(
      agentId: 'mock',
      revision: 'rev-1',
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(
          modelId: 'pro-v1',
          displayName: 'Pro V1',
          available: true,
          isDefault: true,
          defaultReasoningEffort: 'medium',
          reasoningEfforts: [
            ReasoningEffortOption(id: 'medium', label: 'Medium'),
            ReasoningEffortOption(id: 'xhigh', label: 'XHigh'),
          ],
        ),
      ],
      slashCommandScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      slashCommands: [
        SlashCommand(
          name: 'plan',
          description: 'Create implementation plan',
          executionMode:
              SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
          behavior: SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
          source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
          available: true,
        ),
        SlashCommand(
          name: 'cancel',
          description: 'Stop current run',
          executionMode:
              SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
          source: SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN,
          available: true,
        ),
      ],
      settings: [
        SettingDescriptor(
          key: 'permission_mode',
          label: '权限模式',
          category: SettingCategory.SETTING_CATEGORY_PERMISSION,
          scope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
          defaultValue: 'ask',
          options: [
            SettingOption(
              value: 'ask',
              label: '每次询问',
              riskLevel: RiskLevel.RISK_LEVEL_LOW,
            ),
            SettingOption(
              value: 'auto_all',
              label: '全自动执行',
              description: '跳过全部安全确认',
              riskLevel: RiskLevel.RISK_LEVEL_CRITICAL,
              requiresConfirmation: true,
            ),
          ],
        ),
      ],
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: Column(
            children: [
              SlashCommandOverlay(
                commands: catalog.slashCommands,
                query: '/pl',
                onSelect: (cmd) => pickedSlash = cmd,
                onDismiss: () {},
              ),
              ComposerControlBar(
                catalog: catalog,
                isCreateMode: false,
                onModelSelected: (sel) async => pickedModel = sel,
                onSettingSelected: (val, {required confirmed}) async {
                  pickedSetting = val;
                  pickedConfirmed = confirmed;
                },
                onToggleSlashMenu: () {},
              ),
            ],
          ),
        ),
      ),
    );

    // Slash overlay filters to /plan only
    expect(find.byKey(const Key('slash_cmd_plan')), findsOneWidget);
    expect(find.byKey(const Key('slash_cmd_cancel')), findsNothing);
    await tester.tap(find.byKey(const Key('slash_cmd_plan')));
    await tester.pump();
    expect(pickedSlash?.name, equals('plan'));

    // Bottom-left / button removed in favor of typing / directly
    expect(find.byKey(const Key('control_slash_button')), findsNothing);

    // Scheme B Model + discrete effort rail: draft mode previews locally until tapping 应用
    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();
    expect(find.text('关闭'), findsOneWidget);
    await tester.tap(find.byKey(const Key('effort_node_pro-v1_xhigh')));
    await tester.pumpAndSettle();
    expect(pickedModel, isNull);
    expect(find.text('待应用'), findsOneWidget);
    expect(find.text('应用'), findsOneWidget);
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    expect(pickedModel?.modelId, equals('pro-v1'));
    expect(pickedModel?.reasoningEffort, equals('xhigh'));

    // High-risk permission setting requires red confirmation dialog
    await tester.tap(find.byKey(const Key('control_permission_pill')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('setting_opt_permission_mode_auto_all')));
    await tester.pumpAndSettle();
    expect(find.text('确认高风险权限策略？'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm_high_risk_setting_button')));
    await tester.pumpAndSettle();
    expect(pickedSetting?.value, equals('auto_all'));
    expect(pickedConfirmed, isTrue);

    // READ_ONLY model pill shows lock and SnackBar reason
    final roCatalog = ControlCatalog(
      agentId: 'ro',
      modelScope: ControlScope.CONTROL_SCOPE_READ_ONLY,
      modelReadOnlyReason: '当前模式仅支持只读查看模型',
      models: [ModelDescriptor(modelId: 'm1', displayName: 'M1', available: true)],
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ComposerControlBar(
            catalog: roCatalog,
            isCreateMode: false,
          ),
        ),
      ),
    );
    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pump();
    expect(find.text('当前模式仅支持只读查看模型'), findsOneWidget);
  });

  testWidgets('P1 fixes: READ_ONLY permission pops sheet before SnackBar, slash outputMarkdown dialog + composer clear, and CreateSessionSheet clean dispose',
      (WidgetTester tester) async {
    // 1. READ_ONLY permission pops BottomSheet cleanly before showing SnackBar
    final roPermCatalog = ControlCatalog(
      agentId: 'ro',
      settings: [
        SettingDescriptor(
          key: 'perm',
          label: '权限策略',
          category: SettingCategory.SETTING_CATEGORY_PERMISSION,
          scope: ControlScope.CONTROL_SCOPE_READ_ONLY,
          readOnlyReason: '桌面端统一管控，手机端只读',
          defaultValue: 'managed',
          options: [
            SettingOption(value: 'managed', label: '托管模式'),
          ],
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ComposerControlBar(
            catalog: roPermCatalog,
            isCreateMode: false,
          ),
        ),
      ),
    );
    await tester.tap(find.byKey(const Key('control_permission_pill')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('setting_opt_perm_managed')));
    await tester.pumpAndSettle();
    // Sheet closed and SnackBar visible
    expect(find.byKey(const Key('setting_opt_perm_managed')), findsNothing);
    expect(find.text('桌面端统一管控，手机端只读'), findsOneWidget);

    // 2. Slash command clears /st prefix and shows outputMarkdown dialog
    final slashCtrl = _FakeSlashController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => slashCtrl.initialize());
    slashCtrl.seedSessionsForTest([
      Session(
        sessionId: 's-slash',
        agentId: 'mock',
        title: 'Slash Output Test',
        status: SessionStatus.SESSION_STATUS_IDLE,
        capabilities: Capabilities(sendMessage: true),
      ),
    ]);
    slashCtrl.seedControlCatalogForTest(
      ControlCatalog(
        agentId: 'mock',
        sessionId: 's-slash',
        slashCommandScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
        slashCommands: [
          SlashCommand(
            name: 'status',
            description: 'Show gateway status',
            executionMode: SlashCommandExecutionMode
                .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
            source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
            available: true,
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: slashCtrl,
          sessionId: 's-slash',
        ),
      ),
    );
    await tester.pump();

    await tester.enterText(find.byKey(const Key('prompt_composer_input')), '/st');
    await tester.pump();
    expect(find.byKey(const Key('slash_cmd_status')), findsOneWidget);

    await tester.tap(find.byKey(const Key('slash_cmd_status')));
    await tester.pumpAndSettle();

    // Composer cleared and outputMarkdown rendered in dialog
    final composer = tester.widget<TextField>(
      find.byKey(const Key('prompt_composer_input')),
    );
    expect(composer.controller?.text, isEmpty);
    expect(find.byKey(const Key('slash_output_dialog')), findsOneWidget);
    expect(find.textContaining('Gateway Healthy'), findsOneWidget);

    await tester.tap(find.text('关闭'));
    await tester.pumpAndSettle();
    slashCtrl.dispose();

    // 3. CreateSessionSheet disposes controllers cleanly without _dependents.isEmpty
    final createCtrl = _FakePopulatedController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      sessions: const [],
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(
          controller: createCtrl,
          onOpenPairing: () {},
        ),
      ),
    );
    await tester.pump();
    await tester.tap(find.byKey(const Key('create_session_button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('create_session_title_input')),
      '新会话测试',
    );
    Navigator.of(tester.element(find.byKey(const Key('create_session_title_input'))))
        .pop();
    await tester.pumpAndSettle();
    createCtrl.dispose();
  });

  test('ConduitTheme.markdownStyleSheet uses high-contrast light colors (> 0.6 luminance) for tables and blockquotes',
      () {
    final sheet = ConduitTheme.markdownStyleSheet();
    expect(sheet.tableHead?.color, isNotNull);
    expect(sheet.tableBody?.color, isNotNull);
    expect(sheet.blockquote?.color, isNotNull);
    expect(sheet.p?.color, isNotNull);

    expect(sheet.tableHead!.color!.computeLuminance(), greaterThan(0.6));
    expect(sheet.tableBody!.color!.computeLuminance(), greaterThan(0.6));
    expect(sheet.blockquote!.color!.computeLuminance(), greaterThan(0.6));
    expect(sheet.p!.color!.computeLuminance(), greaterThan(0.6));
    expect(sheet.tableBorder, isNotNull);
    expect(sheet.blockquoteDecoration, isNotNull);
  });

  testWidgets('Wave 1: full-width slash trigger, non-destructive slash prepend, draft persistence, and composer Stop button',
      (WidgetTester tester) async {
    final ctrl = _FakeSlashController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => ctrl.initialize());

    ctrl.seedSessionsForTest([
      Session(
        sessionId: 's-wave1',
        agentId: 'mock',
        title: 'Wave 1 UX Test',
        status: SessionStatus.SESSION_STATUS_IDLE,
        capabilities: Capabilities(
          sendMessage: true,
          interrupt: InterruptCapability.INTERRUPT_CAPABILITY_SIGINT,
          extensions: ['conduit.queue.v1'],
        ),
      ),
    ]);
    ctrl.seedControlCatalogForTest(
      ControlCatalog(
        agentId: 'mock',
        sessionId: 's-wave1',
        slashCommandScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
        slashCommands: [
          SlashCommand(
            name: 'plan',
            description: 'Create plan',
            executionMode: SlashCommandExecutionMode
                .SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
            behavior: SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_FILL_COMPOSER,
            source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
            available: true,
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: ctrl,
          sessionId: 's-wave1',
        ),
      ),
    );
    await tester.pump();

    // Bug #5: Full-width ／ triggers slash overlay and replaces only the token
    await tester.enterText(
      find.byKey(const Key('prompt_composer_input')),
      '先分析一下 ／pl',
    );
    await tester.pump();
    expect(find.byKey(const Key('slash_cmd_plan')), findsOneWidget);
    await tester.tap(find.byKey(const Key('slash_cmd_plan')));
    await tester.pump();
    var composer = tester.widget<TextField>(
      find.byKey(const Key('prompt_composer_input')),
    );
    expect(composer.controller?.text, equals('先分析一下 /plan '));
    // Multiline keyboard: Enter inserts newline, never submits
    expect(composer.keyboardType, equals(TextInputType.multiline));
    expect(composer.textInputAction, equals(TextInputAction.newline));
    expect(composer.onSubmitted, isNull);
    expect(find.byKey(const Key('control_slash_button')), findsNothing);

    // #8 Draft persistence: unmounting flushes draft, reopening restores without popping overlay
    await tester.pumpWidget(const MaterialApp(home: SizedBox.shrink()));
    await tester.pump();
    expect(ctrl.draftFor('s-wave1'), equals('先分析一下 /plan '));

    // Running session with SIGINT + empty composer shows red Stop button; non-empty shows Queue button
    ctrl.timelineFor('s-wave1').applyEvent(
          SessionEvent(
            sessionId: 's-wave1',
            seq: Int64(2),
            sessionStateChanged: SessionStateChangedEvent(
              currentStatus: SessionStatus.SESSION_STATUS_RUNNING,
            ),
          ),
        );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: ctrl,
          sessionId: 's-wave1',
        ),
      ),
    );
    await tester.pump();
    composer = tester.widget<TextField>(
      find.byKey(const Key('prompt_composer_input')),
    );
    expect(composer.controller?.text, equals('先分析一下 /plan '));
    expect(find.byKey(const Key('slash_command_overlay')), findsNothing);
    expect(find.byKey(const Key('composer_queue_button')), findsOneWidget);

    // Clearing composer while RUNNING reveals red Stop button
    await tester.enterText(find.byKey(const Key('prompt_composer_input')), '');
    await tester.pump();
    expect(find.byKey(const Key('composer_stop_button')), findsOneWidget);

    ctrl.dispose();
  });

  test('Wave 2: DiscoveredHost.tryParseJson prefers UDP sourceAddress and rejects malformed payloads',
      () {
    final parsed = DiscoveredHost.tryParseJson(
      '{"v":1,"host_id":"host-abc","display_name":"Workstation","ws_port":18420,"lan_ip":"192.168.1.42","ed25519_fingerprint":"0123456789abcdef","pairing_active":true}',
    );
    expect(parsed, isNotNull);
    expect(parsed!.hostId, equals('host-abc'));
    expect(parsed.displayName, equals('Workstation'));
    expect(parsed.wsUrl, equals('ws://192.168.1.42:18420/ws'));
    expect(parsed.pinPairHttpUrl, equals('http://192.168.1.42:18420/api/v1/pair/pin'));
    expect(parsed.pairingActive, isTrue);

    // UDP sourceAddress MUST take precedence over stale cached lan_ip
    final dhcpUpdated = DiscoveredHost.tryParseJson(
      '{"v":1,"host_id":"host-2","ws_port":18420,"lan_ip":"172.27.0.10"}',
      sourceAddress: '172.27.0.88',
    );
    expect(dhcpUpdated, isNotNull);
    expect(dhcpUpdated!.lanIp, equals('172.27.0.88'));

    expect(DiscoveredHost.tryParseJson('not-json'), isNull);
    expect(DiscoveredHost.tryParseJson('{"v":1}'), isNull);
  });

  test('ShortCodeCodec aligns bit-for-bit with Go vector, supports all 4 private ranges, CRC4, and UniversalPairInput',
      () {
    // Exact Go gateway vector from #171
    expect(
      ShortCodeCodec.encode('172.27.0.80', 18420, '482915'),
      equals('8B018-7BSHP'),
    );
    final decoded = ShortCodeCodec.decode('8B018-7BSHP');
    expect(decoded.ip, equals('172.27.0.80'));
    expect(decoded.port, equals(18420));
    expect(decoded.pin, equals('482915'));

    // Crockford aliases (lowercase, no dash, O->0, I/L->1) + custom port
    final aliased = ShortCodeCodec.decode('8bo187bshp:18429');
    expect(aliased.ip, equals('172.27.0.80'));
    expect(aliased.port, equals(18429));
    expect(aliased.pin, equals('482915'));

    // All 4 supported private/CGNAT ranges round-trip
    for (final sample in const [
      ('192.168.1.5', 18420, '000042'),
      ('172.16.0.1', 18420, '999999'),
      ('10.20.30.40', 19000, '123456'),
      ('100.100.2.9', 18420, '654321'),
    ]) {
      final code = ShortCodeCodec.encode(sample.$1, sample.$2, sample.$3);
      final back = ShortCodeCodec.decode(code);
      expect(back.ip, equals(sample.$1));
      expect(back.port, equals(sample.$2));
      expect(back.pin, equals(sample.$3));
    }

    // Single-character error detected locally by CRC-4
    expect(
      () => ShortCodeCodec.decode('8B018-7BSHQ'),
      throwsA(
        isA<ShortCodeException>().having(
          (e) => e.message,
          'message',
          '配对码校验失败，请检查是否输错字符',
        ),
      ),
    );

    // UniversalPairInput parses all 4 input types
    final u1 = UniversalPairInput.parse('conduit://pair?v=1&data=abc');
    expect(u1.kind, equals(UniversalPairKind.pairingUri));

    final u2 = UniversalPairInput.parse('8B018-7BSHP');
    expect(u2.kind, equals(UniversalPairKind.shortCode));
    expect(u2.ip, equals('172.27.0.80'));
    expect(u2.pin, equals('482915'));

    final u3 = UniversalPairInput.parse('482-915');
    expect(u3.kind, equals(UniversalPairKind.pinOnly));
    expect(u3.pin, equals('482915'));

    final u4 = UniversalPairInput.parse('172.27.0.80:18425 482915');
    expect(u4.kind, equals(UniversalPairKind.ipAndPin));
    expect(u4.ip, equals('172.27.0.80'));
    expect(u4.port, equals(18425));
    expect(u4.pin, equals('482915'));
  });

  testWidgets('Wave 2: Minimal PairingPage shows nearby unpaired hosts, deduplicates paired hosts, and opens 6-digit PIN dialog',
      (WidgetTester tester) async {
    final beacon = DiscoveredHost(
      version: 1,
      hostId: 'host-lan-1',
      displayName: 'Dev-Desktop',
      wsPort: 18420,
      lanIp: '192.168.1.88',
      ed25519Fingerprint: 'aabbccdd11223344',
      pairingActive: true,
      seenAt: DateTime.now(),
    );
    final ctrl = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      lanDiscoverer: ({Duration timeout = const Duration(seconds: 1)}) async =>
          [beacon],
    );
    await tester.runAsync(() => ctrl.initialize());

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: PairingPage(controller: ctrl),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('附近电脑'), findsOneWidget);
    expect(find.byKey(const Key('discovered_host_host-lan-1')), findsOneWidget);
    expect(find.text('Dev-Desktop'), findsOneWidget);

    await tester.tap(find.byKey(const Key('discovered_host_host-lan-1')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('pin_code_input')), findsOneWidget);
    expect(find.textContaining('AABB-CCDD'), findsOneWidget);

    await tester.tap(find.text('取消'));
    await tester.pumpAndSettle();
    ctrl.dispose();
  });

  testWidgets('QrScannerPage gallery button enforces re-entry lock and returns decoded conduit://pair URI',
      (WidgetTester tester) async {
    var pickCalls = 0;
    final pickCompleter = Completer<String?>();
    String? poppedResult;

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Builder(
          builder: (ctx) => Scaffold(
            body: Center(
              child: FilledButton(
                onPressed: () async {
                  poppedResult = await Navigator.of(ctx).push<String>(
                    MaterialPageRoute<String>(
                      builder: (_) => QrScannerPage(
                        pickImagePath: () {
                          pickCalls++;
                          return pickCompleter.future;
                        },
                        analyzeImagePath: (_) async =>
                            'conduit://pair?v=1&data=gallery_ok',
                      ),
                    ),
                  );
                },
                child: const Text('Open'),
              ),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();

    // Tap gallery button twice while first pick is still pending -> re-entry guard blocks 2nd call
    await tester.tap(find.byKey(const Key('qr_pick_gallery_button')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('qr_pick_gallery_button')));
    await tester.pump();
    expect(pickCalls, equals(1));

    pickCompleter.complete('/tmp/fake_qr.png');
    await tester.pumpAndSettle();
    expect(poppedResult, equals('conduit://pair?v=1&data=gallery_ok'));
  });

  test('ConduitController Tier 3 /24 self-healing triggers when Tier 1 & 2 fail and honors 60s cooldown',
      () async {
    var tier3Calls = 0;
    final store = InMemoryDeviceStore();
    final ctrl = ConduitController(
      store: store,
      deepLinkService: _NoopDeepLinkService(),
      connector: (uri) async => throw StateError('offline $uri'),
      lanDiscoverer: ({Duration timeout = const Duration(seconds: 1)}) async =>
          const [],
      subnet24Discoverer: ({
        required String lastKnownIp,
        required String targetHostId,
        String? expectedFingerprint,
        int port = 18421,
      }) async {
        tier3Calls++;
        expect(lastKnownIp, equals('172.27.0.80'));
        return null;
      },
    );
    await ctrl.initialize();

    final host = PairedHost(
      hostId: '0123456789abcdef0123456789abcdef',
      displayName: 'Lab-PC',
      hostEd25519Pub: Uint8List(32),
      endpoints: [
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_LAN,
          url: 'ws://172.27.0.80:18420/ws',
          priority: 10,
        ),
      ],
      pairedAtMs: 1,
      preferredUrl: 'ws://172.27.0.80:18420/ws',
    );

    await ctrl.connectToHost(host, allowImmediateTier3: true);
    expect(tier3Calls, equals(1));

    // Immediate background retry respects 60s cooldown
    await ctrl.connectToHost(host, allowImmediateTier3: false);
    expect(tier3Calls, equals(1));

    ctrl.dispose();
  });

  testWidgets('Wave 3: Model picker renders context usage bar and expandable 5h/7d quota cards',
      (WidgetTester tester) async {
    final catalog = ControlCatalog(
      agentId: 'mock',
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(
          modelId: 'model-pro',
          displayName: 'Model Pro',
          isDefault: true,
          available: true,
        ),
      ],
      contextUsage: ContextUsageSnapshot(
        contextWindowTokens: Int64(1000000),
        usedTokens: Int64(180000),
        remainingTokens: Int64(820000),
        usedPercent: 18.0,
        remainingPercent: 82.0,
        inputTokens: Int64(40000),
        cacheReadTokens: Int64(120000),
        outputTokens: Int64(20000),
        reasoningTokens: Int64(5000),
        hasReasoningTokens_11: true,
        sessionTotalInputTokens: Int64(90000),
        sessionTotalCacheReadTokens: Int64(310000),
        sessionTotalOutputTokens: Int64(45000),
        isWindowEstimated: true,
        modelId: 'model-pro',
      ),
      quotaWindows: [
        QuotaWindow(
          windowId: '5h',
          label: '5 小时',
          source: QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA,
          hasOfficialQuota: true,
          usedPercent: 28.0,
          remainingPercent: 72.0,
          resetAtMs: Int64(
            DateTime.now().add(const Duration(hours: 2)).millisecondsSinceEpoch,
          ),
          calls: Int64(12),
          byModel: [
            ModelUsageBreakdown(
              modelId: 'model-pro',
              displayLabel: 'Model Pro',
              calls: Int64(12),
              inputTokens: Int64(40000),
              cacheReadTokens: Int64(120000),
              outputTokens: Int64(20000),
              cacheHitRate: 0.75,
            ),
          ],
        ),
        QuotaWindow(
          windowId: '7d',
          label: '本周 / 7 天',
          source: QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
          hasOfficialQuota: false,
          calls: Int64(64),
          inputTokens: Int64(250000),
          cacheReadTokens: Int64(750000),
          outputTokens: Int64(120000),
          cacheHitRate: 0.75,
          note: '仅反映本机记录的 Token 消耗',
          byModel: [
            ModelUsageBreakdown(
              modelId: 'model-pro',
              displayLabel: 'Model Pro',
              calls: Int64(64),
              inputTokens: Int64(250000),
              cacheReadTokens: Int64(750000),
              outputTokens: Int64(120000),
              cacheHitRate: 0.75,
            ),
          ],
        ),
      ],
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ComposerControlBar(
            catalog: catalog,
            isCreateMode: false,
          ),
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();

    // Scheme B: Context card is ALWAYS expanded by default
    expect(find.byKey(const Key('context_usage_panel')), findsOneWidget);
    expect(find.byKey(const Key('context_usage_details')), findsOneWidget);
    expect(find.textContaining('上下文 18%'), findsOneWidget);
    expect(find.textContaining('新 40.0K'), findsOneWidget);
    expect(find.text('估算'), findsOneWidget);

    // Official quota bar shows ONLY official 5h quota, never local telemetry
    expect(find.byKey(const Key('official_quota_bar')), findsOneWidget);
    expect(find.textContaining('5 小时 剩 72%'), findsOneWidget);
    expect(find.textContaining('本周 / 7 天'), findsNothing);
  });

  testWidgets('Wave 3: SessionDetailPage Swarm entry opens SwarmPanelPage with topology, members, board, and worker drill-down',
      (WidgetTester tester) async {
    expect(
      SessionMetadata.parse('{"has_subagent_graph":true}').hasSubagentGraph,
      isTrue,
    );

    final ctrl = _FakeSlashController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => ctrl.initialize());

    ctrl.seedSessionsForTest([
      Session(
        sessionId: 'parent-swarm',
        agentId: 'mock',
        title: '主协调会话',
        status: SessionStatus.SESSION_STATUS_RUNNING,
        metadataJson:
            '{"has_subagent_graph":true,"active_subagents":2,"activity_label":"等待子代理执行 (2)"}',
      ),
      Session(
        sessionId: 'worker-sess-1',
        agentId: 'mock',
        title: 'Worker 1 子会话',
        parentSessionId: 'parent-swarm',
        status: SessionStatus.SESSION_STATUS_RUNNING,
      ),
    ]);
    ctrl.seedSubagentGraphForTest(
      'parent-swarm',
      SubagentGraph(
        parentSessionId: 'parent-swarm',
        title: 'Conduit Wave 3 Swarm',
        goalTitle: '完成移动端与网关协同升级',
        goalLine: '并行推进 LAN 发现与 Swarm 拓扑面板',
        nodes: [
          SubagentNode(
            sessionId: 'parent-swarm',
            name: 'coordinator',
            role: 'coordinator',
            model: 'pro-high',
            status: 'working',
            isCoordinator: true,
          ),
          SubagentNode(
            sessionId: 'worker-sess-1',
            name: 'mobile-dev',
            role: 'worker',
            model: 'pro-high',
            status: 'working',
            taskSummary: '实现拓扑与协作板界面',
          ),
          SubagentNode(
            sessionId: 'worker-sess-2',
            name: 'gateway-dev',
            role: 'worker',
            model: 'pro-high',
            status: 'waiting',
            taskSummary: '已完成 RPC 导出',
          ),
        ],
        threads: [
          SubagentThread(
            id: 't1',
            title: 'Wave 3 协作',
            goal: '联调拓扑与用量面板',
            memberNames: ['mobile-dev', 'gateway-dev'],
          ),
        ],
        boardMessages: [
          SwarmBoardMessage(
            seq: Int64(1),
            sender: 'coordinator',
            text: '@mobile-dev 请开始实现 Wave 3 拓扑面板',
            timestampMs: Int64(1733750000000),
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: ctrl,
          sessionId: 'parent-swarm',
        ),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('detail_swarm_button')), findsOneWidget);
    expect(find.byKey(const Key('live_activity_swarm_card')), findsOneWidget);
    expect(find.text('查看协作 ›'), findsOneWidget);

    // Tap clickable live activity bar to open SwarmPanelPage
    await tester.tap(find.byKey(const Key('live_activity_swarm_card')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 350));

    expect(find.byType(SwarmPanelPage), findsOneWidget);
    expect(find.byKey(const Key('swarm_goal_card')), findsOneWidget);
    expect(find.byKey(const Key('swarm_node_mobile-dev')), findsOneWidget);

    // Switch to Members tab
    await tester.tap(find.byKey(const Key('swarm_tab_members')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byKey(const Key('swarm_member_mobile-dev')), findsOneWidget);

    // Switch to Board tab
    await tester.tap(find.byKey(const Key('swarm_tab_board')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byKey(const Key('swarm_board_msg_1')), findsOneWidget);
    expect(find.textContaining('请开始实现 Wave 3 拓扑面板'), findsOneWidget);

    // Switch back to Topology and drill into worker-sess-1
    await tester.tap(find.byKey(const Key('swarm_tab_topology')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('swarm_node_mobile-dev')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));

    expect(find.text('Worker 1 子会话'), findsOneWidget);

    ctrl.dispose();
  });

  testWidgets('UsageStatsPage renders range selector, Agent filter, Hero summary, tappable trend bars, and Top sessions',
      (WidgetTester tester) async {
    final ctrl = _FakeSlashController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => ctrl.initialize());
    ctrl.seedUsageStatsForTest(
      UsageStatsReport(
        range: '7d',
        totalTokens: Int64(2500000),
        inputTokens: Int64(150000),
        cacheReadTokens: Int64(2250000),
        outputTokens: Int64(100000),
        calls: Int64(42),
        cacheHitRate: 0.94,
        availableAgents: ['agent-a', 'agent-b'],
        buckets: [
          UsageBucket(label: '12-08', totalTokens: Int64(900000), calls: Int64(15)),
          UsageBucket(label: '12-09', totalTokens: Int64(1600000), calls: Int64(27)),
        ],
        byModel: [
          ModelUsageBreakdown(
            modelId: 'm-pro',
            displayLabel: 'Pro Model',
            agentId: 'agent-a',
            calls: Int64(42),
            inputTokens: Int64(150000),
            cacheReadTokens: Int64(2250000),
            outputTokens: Int64(100000),
            cacheHitRate: 0.94,
          ),
        ],
        topSessions: [
          SessionUsageSummary(
            sessionId: 's-top-1',
            agentId: 'agent-a',
            title: 'Top Heavy Session',
            modelLabel: 'Pro Model',
            totalTokens: Int64(1200000),
            calls: Int64(20),
          ),
        ],
      ),
      range: '7d',
      agentIdFilter: '',
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: UsageStatsPage(controller: ctrl),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('usage_hero_card')), findsOneWidget);
    expect(find.text('2.50M'), findsOneWidget);
    expect(find.byKey(const Key('usage_agent_agent-a')), findsOneWidget);
    expect(find.byKey(const Key('usage_agent_agent-b')), findsOneWidget);
    expect(find.byKey(const Key('usage_trend_card')), findsOneWidget);
    expect(find.byKey(const Key('usage_models_card')), findsOneWidget);
    expect(find.byKey(const Key('usage_top_session_s-top-1')), findsOneWidget);

    // Tap trend bar 1 -> updates top-right detail readout
    await tester.tap(find.byKey(const Key('usage_bar_1')));
    await tester.pump();
    expect(find.textContaining('12-09 · 1.60M (27次)'), findsOneWidget);

    ctrl.dispose();
  });

  testWidgets('SessionDetailPage renders MessageQueueBar, attachment + button, and Swarm reverse-ordered board',
      (WidgetTester tester) async {
    final ctrl = _FakeSlashController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
    );
    await tester.runAsync(() => ctrl.initialize());
    ctrl.seedSessionsForTest([
      Session(
        sessionId: 's-q',
        agentId: 'mock',
        title: 'Queue & Attach Session',
        status: SessionStatus.SESSION_STATUS_RUNNING,
        metadataJson: '{"queue_count":1,"queue_paused":false}',
        capabilities: Capabilities(
          sendMessage: true,
          supportedAttachments: ['image/*', '*/*'],
          extensions: ['conduit.queue.v1'],
        ),
      ),
    ]);
    ctrl.seedQueuedMessagesForTest('s-q', [
      const QueuedMessageItem(
        queueId: 'q1',
        sessionId: 's-q',
        prompt: '下一步跑完整回归测试',
        position: 1,
      ),
    ]);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(controller: ctrl, sessionId: 's-q'),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('composer_attach_button')), findsOneWidget);
    expect(find.byKey(const Key('message_queue_bar')), findsOneWidget);
    expect(find.text('队列 (1) · 完成后自动发送'), findsOneWidget);

    // Expand queue bar
    await tester.tap(find.byKey(const Key('message_queue_header')));
    await tester.pump();
    expect(find.byKey(const Key('queued_item_q1')), findsOneWidget);
    expect(find.text('下一步跑完整回归测试'), findsOneWidget);

    // Verify HomeWidget snapshot format
    final snap = ctrl.buildHomeWidgetSnapshot();
    expect(snap['paired'], isFalse);
    expect(snap['sessions'], isA<List<dynamic>>());

    ctrl.dispose();
  });

  test('Valid slash command regex, ParsedTimelineLink, and Notification anti-spam state machine',
      () async {
    // 1. Word-boundary slash command extraction ignores paths and unknown commands
    final valid = {'goal', 'plan', 'compact'};
    expect(
      extractValidSlashTokens('/plan 重构 /usr/bin/env 和 ／goal /unknown', valid),
      equals(['plan', 'goal']),
    );
    expect(
      extractValidSlashTokens('https://example.com/plan foo/goal', valid),
      isEmpty,
    );

    // 2. ParsedTimelineLink handles file:/// + #L anchors, conversation://, and https://
    final fLink = ParsedTimelineLink.parse('file:///D:/Projects/a.dart#L10-L20');
    expect(fLink.isFile, isTrue);
    expect(fLink.startLine, equals(10));
    expect(fLink.endLine, equals(20));
    expect(fLink.displayName, equals('a.dart'));

    final cLink = ParsedTimelineLink.parse('conversation://conv-42');
    expect(cLink.conversationId, equals('conv-42'));

    final hLink = ParsedTimelineLink.parse('https://example.com/docs');
    expect(hLink.isHttp, isTrue);

    // 3. Notification anti-spam state machine suppresses initial snapshot & foreground session
    final sent = <String>[];
    final fakeNotif = _FakeNotificationService(onShow: (sid, title) {
      sent.add('$sid:$title');
    });
    final ctrl = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      notificationService: fakeNotif,
    );
    await ctrl.initialize();
    await ctrl.updateNotificationSettings(
      const NotificationSettings(enabled: true),
    );

    // Before baseline is seeded: no notifications
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's1',
        title: 'Task 1',
        status: SessionStatus.SESSION_STATUS_RUNNING,
      ),
    );
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's1',
        title: 'Task 1',
        status: SessionStatus.SESSION_STATUS_IDLE,
      ),
    );
    expect(sent, isEmpty);

    // After baseline seeded: RUNNING -> IDLE triggers once
    ctrl.markSessionBaselineSeededForTest(true);
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's1',
        title: 'Task 1',
        status: SessionStatus.SESSION_STATUS_RUNNING,
      ),
    );
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's1',
        title: 'Task 1',
        status: SessionStatus.SESSION_STATUS_IDLE,
      ),
    );
    expect(sent, equals(['s1:任务已完成']));

    // Foreground active session suppresses system banner
    ctrl.setForegroundSessionId('s2');
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's2',
        title: 'Task 2',
        status: SessionStatus.SESSION_STATUS_RUNNING,
      ),
    );
    ctrl.evaluateSessionNotification(
      Session(
        sessionId: 's2',
        title: 'Task 2',
        status: SessionStatus.SESSION_STATUS_WAITING_APPROVAL,
      ),
    );
    expect(sent.length, equals(1));

    ctrl.dispose();
  });

  testWidgets('SettingsPage toggles notifications/display and UserMessage renders valid slash pill',
      (WidgetTester tester) async {
    final ctrl = ConduitController(
      store: InMemoryDeviceStore(),
      deepLinkService: _NoopDeepLinkService(),
      notificationService: _FakeNotificationService(onShow: (_, _) {}),
    );
    await tester.runAsync(() => ctrl.initialize());

    var openedPairing = false;
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SettingsPage(
          controller: ctrl,
          onOpenPairing: () => openedPairing = true,
        ),
      ),
    );

    expect(find.byKey(const Key('settings_notif_master_switch')), findsOneWidget);
    expect(find.byKey(const Key('settings_notif_complete_switch')), findsNothing);

    await tester.tap(find.byKey(const Key('settings_notif_master_switch')));
    await tester.pumpAndSettle();
    expect(ctrl.notificationSettings.enabled, isTrue);
    expect(find.byKey(const Key('settings_notif_complete_switch')), findsOneWidget);

    await tester.scrollUntilVisible(
      find.byKey(const Key('settings_current_host_tile')),
      200,
    );
    await tester.tap(find.byKey(const Key('settings_current_host_tile')));
    await tester.pump();
    expect(openedPairing, isTrue);

    // UserMessage highlights valid catalog slash commands as cyan pills
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: TimelineItemView(
            item: Item(
              itemId: 'u1',
              kind: ItemKind.ITEM_KIND_USER_MESSAGE,
              text: '/plan 检查 /usr/bin/env 路径',
            ),
            validSlashCommands: const {'plan'},
          ),
        ),
      ),
    );
    expect(find.byKey(const Key('user_slash_pill_plan')), findsOneWidget);

    ctrl.dispose();
  });

  testWidgets(
      'Queue monotonic version guard, UserMessage attachment chips, Automations entry, and 5-item widget snapshot',
      (WidgetTester tester) async {
    final store = InMemoryDeviceStore();
    final sessions = List.generate(
      6,
      (i) => Session(
        sessionId: 's$i',
        agentId: 'mock',
        title: 'Session $i',
        status: i == 0
            ? SessionStatus.SESSION_STATUS_WAITING_APPROVAL
            : (i == 1
                ? SessionStatus.SESSION_STATUS_RUNNING
                : SessionStatus.SESSION_STATUS_IDLE),
        updatedAtMs: Int64(DateTime.now().millisecondsSinceEpoch - i * 60000),
      ),
    );
    final ctrl = _FakePopulatedController(
      store: store,
      deepLinkService: DeepLinkService(),
      sessions: sessions,
    );

    // 1. Monotonic queue_version drops stale out-of-order payloads (including v0 after v1)
    ctrl.applyQueuePayloadForTest(
      's0',
      '{"queue_version":1,"paused":false,"items":[{"queue_id":"q1","session_id":"s0","prompt":"first"}]}',
    );
    expect(ctrl.queuedMessagesFor('s0').length, equals(1));
    ctrl.applyQueuePayloadForTest(
      's0',
      '{"queue_version":0,"paused":false,"items":[]}',
    );
    expect(ctrl.queuedMessagesFor('s0').length, equals(1));
    ctrl.applyQueuePayloadForTest(
      's0',
      '{"queue_version":2,"paused":false,"items":[{"queue_id":"q1","session_id":"s0","prompt":"first"},{"queue_id":"q2","session_id":"s0","prompt":"second"}]}',
    );
    expect(ctrl.queuedMessagesFor('s0').length, equals(2));
    ctrl.applyQueuePayloadForTest(
      's0',
      '{"queue_version":1,"paused":false,"items":[{"queue_id":"q1","session_id":"s0","prompt":"first"}]}',
    );
    expect(ctrl.queuedMessagesFor('s0').length, equals(2));

    // 1b. Draft model picker keeps sheet open and preserves draft when onApply throws
    final draftCatalog = ControlCatalog(
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(
          modelId: 'm1',
          displayName: 'Model One',
          available: true,
          isDefault: true,
          defaultReasoningEffort: 'low',
          reasoningEfforts: [
            ReasoningEffortOption(id: 'low', label: 'Low'),
            ReasoningEffortOption(id: 'high', label: 'High'),
          ],
        ),
      ],
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Scaffold(
          body: ComposerControlBar(
            catalog: draftCatalog,
            isCreateMode: false,
            activeModel: ModelSelection(
              modelId: 'm1',
              reasoningEffort: 'low',
              displayLabel: 'Model One · Low',
            ),
            onModelSelected: (_) async => throw StateError('network timeout'),
          ),
        ),
      ),
    );
    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('effort_node_m1_high')));
    await tester.pumpAndSettle();
    expect(find.text('待应用'), findsOneWidget);
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    // Sheet stays open with draft preserved on error
    expect(find.text('待应用'), findsOneWidget);
    expect(find.text('应用'), findsOneWidget);
    Navigator.of(tester.element(find.text('应用'))).pop();
    await tester.pumpAndSettle();

    // 2. Sent user message attachment parsing, real image thumbnail rendering & click routing
    String? previewedImagePath;
    String? openedFilePath;
    var thumbFetchCount = 0;
    final samplePng = base64Decode(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+X2dIAAAAASUVORK5CYII=',
    );
    final msgText =
        '请帮我看一下截图和日志\n\n[用户上传的本地附件]\n- shot.png (image/png): /tmp/inbox/shot.png\n- app.log (text/plain): /tmp/inbox/app.log';
    final parsed = parseUserMessageAttachments(msgText);
    expect(parsed.bodyText, equals('请帮我看一下截图和日志'));
    expect(parsed.attachments.length, equals(2));
    expect(parsed.attachments[0].isImage, isTrue);
    expect(parsed.attachments[1].isImage, isFalse);

    Widget buildThumbHost() => MaterialApp(
          theme: ConduitTheme.dark(),
          home: Scaffold(
            body: TimelineItemView(
              item: Item(
                itemId: 'u_att',
                kind: ItemKind.ITEM_KIND_USER_MESSAGE,
                text: msgText,
              ),
              onPreviewImagePath: (p) => previewedImagePath = p,
              onOpenFileLink: (p) => openedFilePath = p,
              onFetchThumbnail: (_) async {
                thumbFetchCount++;
                return samplePng;
              },
            ),
          ),
        );

    await tester.pumpWidget(buildThumbHost());
    await tester.pumpAndSettle();
    expect(thumbFetchCount, equals(1));
    expect(find.byKey(const Key('user_msg_image_0')), findsOneWidget);
    expect(find.byType(Image), findsOneWidget);
    expect(find.byKey(const Key('user_msg_attachment_0')), findsOneWidget);

    // Parent rebuild (even with new closure) must NOT re-fetch or flash spinner
    await tester.pumpWidget(buildThumbHost());
    await tester.pump();
    expect(thumbFetchCount, equals(1));
    expect(find.byType(CircularProgressIndicator), findsNothing);
    expect(find.byType(Image), findsOneWidget);

    await tester.tap(find.byKey(const Key('user_msg_image_0')));
    await tester.pump();
    expect(previewedImagePath, equals('/tmp/inbox/shot.png'));
    await tester.tap(find.byKey(const Key('user_msg_attachment_0')));
    await tester.pump();
    expect(openedFilePath, equals('/tmp/inbox/app.log'));

    // 2b. QueuedMessageItem parses attachments, model_override_pb_b64, and setting_overrides_pb_b64
    final mSel = ModelSelection(
      modelId: 'pro-v2',
      reasoningEffort: 'high',
      displayLabel: 'Pro v2 · High',
    );
    final sVal = SettingValue(key: 'permission_mode', value: 'confirm_all');
    final qItem = QueuedMessageItem.fromJson({
      'queue_id': 'q_rich',
      'session_id': 's0',
      'prompt': 'follow up',
      'attachment_blob_ids': ['blob_abc'],
      'attachments': [
        {
          'blob_id': 'blob_abc',
          'filename': 'diagram.png',
          'mime_type': 'image/png',
          'size_bytes': 2048,
          'file_path': '/proj/.conduit/inbox/2026-12-10/diagram.png',
        },
      ],
      'model_override_pb_b64': base64Encode(mSel.writeToBuffer()),
      'setting_overrides_pb_b64': [base64Encode(sVal.writeToBuffer())],
    });
    expect(qItem.attachmentCount, equals(1));
    expect(qItem.attachments.first.filename, equals('diagram.png'));
    expect(qItem.attachments.first.isImage, isTrue);
    expect(qItem.modelOverride?.modelId, equals('pro-v2'));
    expect(qItem.settingOverrides.length, equals(1));
    expect(qItem.settingOverrides.first.value, equals('confirm_all'));

    // 3. SettingsPage shows Automations entry
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SettingsPage(
          controller: ctrl,
          onOpenPairing: () {},
        ),
      ),
    );
    expect(find.byKey(const Key('settings_automations_tile')), findsOneWidget);

    // 4. Widget snapshot fields (unpaired default still carries counts)
    final snap = ctrl.buildHomeWidgetSnapshot();
    expect(snap.containsKey('running_count'), isTrue);
    expect(snap.containsKey('waiting_approval_count'), isTrue);

    ctrl.dispose();
  });

  testWidgets(
      'SessionDetailPage queue pull-to-edit restores attachments & modelOverride and reuses blobId without re-upload',
      (WidgetTester tester) async {
    final store = InMemoryDeviceStore();
    final mSel = ModelSelection(
      modelId: 'pro-v2',
      reasoningEffort: 'high',
      displayLabel: 'Pro v2 · High',
    );
    final session = Session(
      sessionId: 's_queue',
      agentId: 'mock',
      title: 'Queue Pull Edit Session',
      status: SessionStatus.SESSION_STATUS_RUNNING,
      capabilities: Capabilities(
        sendMessage: true,
        supportedAttachments: ['image/*', 'application/octet-stream'],
        extensions: ['conduit.queue.v1'],
      ),
      metadataJson: '{"queue_count":1}',
      updatedAtMs: Int64(DateTime.now().millisecondsSinceEpoch),
    );
    final ctrl = _FakeQueueReuseController(
      store: store,
      deepLinkService: DeepLinkService(),
      session: session,
      initialQueueJson: jsonEncode({
        'queue_version': 1,
        'paused': false,
        'items': [
          {
            'queue_id': 'q1',
            'session_id': 's_queue',
            'prompt': '请分析这张图',
            'attachment_blob_ids': ['blob_existing_1'],
            'attachments': [
              {
                'blob_id': 'blob_existing_1',
                'filename': 'chart.png',
                'mime_type': 'image/png',
                'size_bytes': 1234,
                'file_path': '/proj/.conduit/inbox/2026-12-10/chart.png',
              },
            ],
            'model_override_pb_b64': base64Encode(mSel.writeToBuffer()),
          },
        ],
      }),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          controller: ctrl,
          sessionId: 's_queue',
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 200));

    // Expand queue bar and verify 📎 1 badge even with prompt text
    await tester.tap(find.byKey(const Key('message_queue_header')));
    await tester.pump(const Duration(milliseconds: 200));
    expect(find.byKey(const Key('queued_item_att_badge_q1')), findsOneWidget);

    // Tap pull-to-edit -> restores text + pending_attachments_strip + removes queue item
    await tester.tap(find.byKey(const Key('queue_edit_q1')));
    await tester.pump(const Duration(milliseconds: 200));
    expect(find.byKey(const Key('pending_attachments_strip')), findsOneWidget);
    expect(find.text('chart.png'), findsOneWidget);

    // Re-enqueue -> reuses blob_existing_1 with ZERO upload calls!
    await tester.tap(find.byKey(const Key('composer_queue_button')));
    await tester.pump(const Duration(milliseconds: 200));
    expect(ctrl.uploadCalls, equals(0));
    expect(ctrl.lastEnqueuedBlobIds, equals(['blob_existing_1']));
    expect(ctrl.lastEnqueuedModel?.modelId, equals('pro-v2'));

    // Unmount before disposing controller to cancel any pending timers cleanly
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pump(const Duration(milliseconds: 400));
    ctrl.dispose();
  });

  testWidgets(
      '_LiveActivityBar computes wall-clock elapsed from activity_started_at_ms across re-entry and formats >=1h',
      (WidgetTester tester) async {
    final store = InMemoryDeviceStore();
    final startedAtMs = DateTime.now()
        .subtract(const Duration(hours: 1, minutes: 5, seconds: 12))
        .millisecondsSinceEpoch;
    final meta = SessionMetadata.parse(
      '{"activity_label":"多代理协作中","activity_started_at_ms":$startedAtMs}',
    );
    expect(meta.activityStartedAtMs, equals(startedAtMs));

    final session = Session(
      sessionId: 's_elapsed',
      agentId: 'mock',
      title: 'Long Running Swarm',
      status: SessionStatus.SESSION_STATUS_RUNNING,
      metadataJson:
          '{"activity_label":"多代理协作中","activity_started_at_ms":$startedAtMs,"active_subagents":2}',
      updatedAtMs: Int64(DateTime.now().millisecondsSinceEpoch),
    );
    final ctrl = _FakeQueueReuseController(
      store: store,
      deepLinkService: DeepLinkService(),
      session: session,
      initialQueueJson: '{}',
    );
    ctrl.seedSessionsForTest([session]);
    expect(ctrl.effectiveActivityStartedAtMs('s_elapsed'), equals(startedAtMs));

    // Mount once -> shows 1h 05m (NOT 0s)
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          key: const ValueKey('entry_1'),
          controller: ctrl,
          sessionId: 's_elapsed',
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 400));
    expect(find.text('1h 05m'), findsOneWidget);
    expect(find.text('0s'), findsNothing);

    // Re-enter with a brand new State -> STILL shows 1h 05m (never resets to 0s)
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionDetailPage(
          key: const ValueKey('entry_2'),
          controller: ctrl,
          sessionId: 's_elapsed',
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 400));
    expect(find.text('1h 05m'), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pump(const Duration(milliseconds: 400));
    ctrl.dispose();
  });
}

class _FakeQueueReuseController extends ConduitController {
  _FakeQueueReuseController({
    required super.store,
    required super.deepLinkService,
    required Session session,
    required String initialQueueJson,
  }) : _session = session {
    timelineFor(session.sessionId).updateSessionMeta(session);
    applyQueuePayloadForTest(session.sessionId, initialQueueJson);
  }

  final Session _session;
  int uploadCalls = 0;
  List<String>? lastEnqueuedBlobIds;
  ModelSelection? lastEnqueuedModel;

  @override
  bool get isConnected => true;

  @override
  Session? sessionById(String sessionId) =>
      sessionId == _session.sessionId ? _session : null;

  @override
  Future<void> attachSession(
    String sessionId, {
    bool preferSnapshot = true,
  }) async {}

  @override
  Future<void> detachSession(String sessionId) async {}

  @override
  Future<List<QueuedMessageItem>> listQueuedMessages(String sessionId) async =>
      queuedMessagesFor(sessionId);

  @override
  Future<Uint8List?> fetchImageThumbnail(
    String sessionId,
    String filePath, {
    int maxDim = 360,
  }) async =>
      null;

  @override
  Future<String> uploadBlob({
    required String sessionId,
    required String filename,
    required String mimeType,
    required Uint8List bytes,
  }) async {
    uploadCalls++;
    return 'blob_new';
  }

  @override
  Future<void> removeQueuedMessage(String sessionId, String queueId) async {
    applyQueuePayloadForTest(
      sessionId,
      '{"queue_version":2,"paused":false,"items":[]}',
    );
  }

  @override
  Future<List<QueuedMessageItem>> enqueueMessage(
    String sessionId,
    String prompt, {
    List<String>? attachmentBlobIds,
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    lastEnqueuedBlobIds = attachmentBlobIds;
    lastEnqueuedModel = modelOverride;
    return const [];
  }
}

class _FakeNotificationService extends NotificationService {
  _FakeNotificationService({required this.onShow});

  final void Function(String sessionId, String title) onShow;

  @override
  Future<bool> requestPermission() async => true;

  @override
  Future<void> showNotification({
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    bool sound = true,
    bool vibrate = true,
  }) async {
    onShow(sessionId, title);
  }
}

class _FakeSlashController extends ConduitController {
  _FakeSlashController({
    required super.store,
    required super.deepLinkService,
  });

  @override
  Future<ExecuteSlashCommandResponse> executeSlashCommand(
    String sessionId,
    String commandName, {
    String arguments = '',
    bool confirmed = false,
    String optionsJson = '',
  }) async {
    return ExecuteSlashCommandResponse(
      accepted: true,
      message: 'OK',
      outputMarkdown: '**Gateway Healthy** · uptime 12m',
    );
  }
}

class _FakePopulatedController extends ConduitController {
  _FakePopulatedController({
    required super.store,
    required super.deepLinkService,
    required List<Session> sessions,
  }) : _fakeSessions = List<Session>.from(sessions) {
    for (final s in sessions) {
      timelineFor(s.sessionId).updateSessionMeta(s);
    }
  }

  final List<Session> _fakeSessions;
  bool? lastUpdatedPinned;
  String? lastUpdatedTitle;
  bool? lastUpdatedArchived;
  String? lastDeletedSessionId;

  @override
  bool get isConnected => true;

  @override
  List<Session> get sortedSessions => _fakeSessions
      .where((s) => showArchivedSessions ? s.archived : !s.archived)
      .toList();

  @override
  Future<void> refreshSessions({
    bool? includeArchived,
    bool silent = false,
  }) async {}

  @override
  Future<Session> updateSession(
    String sessionId, {
    String? title,
    bool? pinned,
    bool? archived,
  }) async {
    lastUpdatedTitle = title;
    lastUpdatedPinned = pinned;
    lastUpdatedArchived = archived;
    final idx = _fakeSessions.indexWhere((s) => s.sessionId == sessionId);
    final s = _fakeSessions[idx].deepCopy();
    if (title != null) s.title = title;
    if (pinned != null) s.pinned = pinned;
    if (archived != null) s.archived = archived;
    _fakeSessions[idx] = s;
    notifyListeners();
    return s;
  }

  @override
  Future<bool> deleteSession(String sessionId, {bool localOnly = false}) async {
    lastDeletedSessionId = sessionId;
    _fakeSessions.removeWhere((s) => s.sessionId == sessionId);
    notifyListeners();
    return !localOnly;
  }
}
