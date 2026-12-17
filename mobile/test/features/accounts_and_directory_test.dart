import 'dart:typed_data';

import 'package:conduit_mobile/app.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/accounts/account_switch_sheet.dart';
import 'package:conduit_mobile/features/accounts/accounts_page.dart';
import 'package:conduit_mobile/features/controls/control_bar.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

ConduitAppScope _createTestScope() => ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );

void main() {
  testWidgets('Scheme B model picker uses draft mode and renders LOCAL_TELEMETRY 5h/7d with quota labels', (WidgetTester tester) async {
    ModelSelection? applied;
    var shouldThrow = true;

    final catalog = ControlCatalog(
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
      quotaWindows: [
        QuotaWindow(
          windowId: '5h',
          label: '5 小时本地统计',
          source: QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
          hasOfficialQuota: false,
          calls: Int64(18),
          inputTokens: Int64(500000),
          cacheReadTokens: Int64(600000),
          outputTokens: Int64(100000),
          cacheHitRate: 0.54,
        ),
        QuotaWindow(
          windowId: '7d',
          label: '7 天本地统计',
          source: QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
          hasOfficialQuota: false,
          calls: Int64(312),
          inputTokens: Int64(20000000),
          cacheReadTokens: Int64(25000000),
          outputTokens: Int64(3000000),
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
            activeModel: ModelSelection(
              modelId: 'm1',
              reasoningEffort: 'low',
              displayLabel: 'Model One · Low',
            ),
            onModelSelected: (sel) async {
              if (shouldThrow) throw StateError('rpc failed');
              applied = sel;
            },
          ),
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();
    expect(find.text('关闭'), findsOneWidget);
    expect(find.text('5 小时本地统计 消耗 1.20M · 18次'), findsOneWidget);
    expect(find.text('7 天本地统计 消耗 48.00M · 312次'), findsOneWidget);
    expect(find.text('本机统计 · 无官方余量'), findsOneWidget);
    expect(find.textContaining('剩 '), findsNothing);

    await tester.tap(find.byKey(const Key('effort_node_m1_high')));
    await tester.pumpAndSettle();
    expect(applied, isNull);
    expect(find.text('待应用'), findsOneWidget);

    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    expect(find.text('待应用'), findsOneWidget);

    shouldThrow = false;
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    expect(applied?.reasoningEffort, equals('high'));
  });

  testWidgets('SessionsPage renders 4 declarative sections with workspaces collapsed by default', (WidgetTester tester) async {
    final scope = _createTestScope();
    scope.directory.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(1),
        workspaces: [
          WorkspaceRow(
            workspaceId: 'ws1',
            displayName: 'CoreRepo',
            sessionCount: 1,
            runningCount: 0,
            sortKey: '001',
          ),
        ],
        sessions: [
          SessionRow(
            sessionId: 's1',
            agentId: 'a1',
            title: 'Active Build',
            phase: SessionPhase.SESSION_PHASE_RUNNING,
            section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
            visibleInMain: true,
            sortKey: '001',
          ),
          SessionRow(
            sessionId: 's2',
            agentId: 'a1',
            title: 'Pinned Spec',
            pinned: true,
            section: DirectorySection.DIRECTORY_SECTION_PINNED,
            visibleInMain: true,
            sortKey: '002',
          ),
          SessionRow(
            sessionId: 's3',
            agentId: 'a1',
            workspaceId: 'ws1',
            workspaceName: 'CoreRepo',
            title: 'Hidden Inside Collapsed Folder',
            section: DirectorySection.DIRECTORY_SECTION_WORKSPACE,
            visibleInMain: true,
            sortKey: '003',
          ),
          SessionRow(
            sessionId: 's4',
            agentId: 'a1',
            title: 'Standalone Note',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            visibleInMain: true,
            sortKey: '004',
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('section_header_attention')), findsOneWidget);
    expect(find.byKey(const Key('section_header_pinned')), findsOneWidget);
    expect(find.byKey(const Key('section_header_workspace')), findsOneWidget);
    expect(find.byKey(const Key('section_header_unscoped')), findsOneWidget);

    // Workspace collapsed by default -> inner session hidden until tapped
    expect(find.text('Hidden Inside Collapsed Folder'), findsNothing);
    await tester.tap(find.byKey(const Key('workspace_folder_ws1')));
    await tester.pumpAndSettle();
    expect(find.text('Hidden Inside Collapsed Folder'), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets('SessionsPage renders UNKNOWN dashed dot + phaseReason and CANCELLING badge', (WidgetTester tester) async {
    final scope = _createTestScope();
    scope.directory.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(2),
        sessions: [
          SessionRow(
            sessionId: 's_unk',
            agentId: 'a1',
            title: 'Disconnected Desktop Task',
            phase: SessionPhase.SESSION_PHASE_UNKNOWN,
            phaseLabel: '未同步',
            phaseReason: '桌面端未连接',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            visibleInMain: true,
            sortKey: '001',
          ),
          SessionRow(
            sessionId: 's_can',
            agentId: 'a1',
            title: 'Stopping Task',
            phase: SessionPhase.SESSION_PHASE_CANCELLING,
            phaseLabel: '正在停止…',
            phaseReason: '已发送停止信号',
            section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
            visibleInMain: true,
            sortKey: '002',
          ),
        ],
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('phase_dot_unknown')), findsOneWidget);
    expect(find.text('未同步'), findsOneWidget);
    expect(find.text('桌面端未连接'), findsOneWidget);
    expect(find.text('正在停止…'), findsOneWidget);
    expect(find.text('已发送停止信号'), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets('SessionsPage shows initial sync loading during cold-start reconnect, renders snapshot immediately, and never hangs offline', (WidgetTester tester) async {
    final host = PairedHost(
      hostId: 'h1',
      displayName: 'DevPC',
      hostEd25519Pub: Uint8List(32),
      endpoints: [HostEndpoint(url: 'ws://127.0.0.1:18420/ws', priority: 1)],
      pairedAtMs: DateTime.now().millisecondsSinceEpoch,
    );
    final scope = _createTestScope();

    // 1. Cold-start handshake window (activeHost != null, !hasSnapshot, connecting)
    scope.link.debugSetConnectionState(
      activeHost: host,
      status: ConnectionStatus.connecting,
    );
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SessionsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    await tester.pump();

    expect(find.byKey(const Key('sessions_initial_sync_loading')), findsOneWidget);
    expect(find.text('正在同步会话列表…'), findsOneWidget);
    expect(find.text('前往配对 / 连接'), findsNothing);

    // 2. Disconnected -> immediately exits loading state into offline/pairing prompt (never stuck!)
    scope.link.debugSetConnectionState(status: ConnectionStatus.disconnected);
    await tester.pump();
    expect(find.byKey(const Key('sessions_initial_sync_loading')), findsNothing);
    expect(find.text('前往配对 / 连接'), findsOneWidget);

    // 3. Snapshot arrives -> immediately renders session cards
    scope.directory.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(1),
        sessions: [
          SessionRow(
            sessionId: 's_live',
            agentId: 'a1',
            title: 'Live Synced Task',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            visibleInMain: true,
            sortKey: '001',
          ),
        ],
      ),
    );
    await tester.pump();
    expect(find.text('Live Synced Task'), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets('AccountsPage & showAccountSwitchSheet render multi-account quota bars and switch timing options', (WidgetTester tester) async {
    final scope = _createTestScope();
    scope.agents.applySnapshot([
      AgentRow(
        agentId: 'agent_x',
        displayName: 'Agent X',
        available: true,
        defaultCapabilities: Capabilities(
          oauthHomeProfile: true,
          deviceCodeLogin: true,
          apiKeyProfile: true,
          accountSwitchMode: AccountSwitchMode.ACCOUNT_SWITCH_MODE_PORT,
        ),
      ),
    ]);
    scope.accounts.applySnapshot([
      AccountRow(
        accountId: 'acc_1',
        agentId: 'agent_x',
        label: '主力账号',
        isDefault: true,
        state: AccountState.ACCOUNT_STATE_READY,
        quotaWindows: [
          QuotaWindow(
            windowId: '5h',
            source: QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA,
            hasOfficialQuota: true,
            remainingPercent: 80,
          ),
          QuotaWindow(windowId:'7d',source:QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA,hasOfficialQuota:true,remainingPercent:42),
        ],
      ),
      AccountRow(
        accountId: 'acc_2',
        agentId: 'agent_x',
        label: '备用账号',
        state: AccountState.ACCOUNT_STATE_READY,
      ),
    ]);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: AccountsPage(scope: scope),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('account_card_acc_1')), findsOneWidget);
    expect(find.byKey(const Key('account_card_acc_2')), findsOneWidget);
    expect(find.text('5h 剩 80%'), findsOneWidget);

    expect(find.text('7d 剩 42%'), findsOneWidget);
    expect(find.byKey(const Key('accounts_add_button')), findsNothing);
    expect(find.text('设备码登录'), findsNothing);

    // Open in-session account switcher in busy state
    late BuildContext hostCtx;
    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: Builder(
          builder: (ctx) {
            hostCtx = ctx;
            return const Scaffold(body: SizedBox.shrink());
          },
        ),
      ),
    );
    showAccountSwitchSheet(
      context: hostCtx,
      scope: scope,
      sessionId: 's1',
      agentId: 'agent_x',
      currentAccountId: 'acc_1',
      sessionBusy: true,
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('switch_mode_after_current')), findsOneWidget);
    expect(find.byKey(const Key('switch_mode_interrupt')), findsOneWidget);
    expect(find.byKey(const Key('switch_account_option_acc_2')), findsOneWidget);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets('ConduitApp renders 3-tab shell and SettingsPage shows Accounts Center + notification settings', (WidgetTester tester) async {
    final scope = _createTestScope();
    await tester.pumpWidget(ConduitApp(scope: scope));
    await tester.pump();

    expect(find.byKey(const Key('toggle_search_button')), findsOneWidget);
    expect(find.byKey(const Key('open_accounts_button')), findsOneWidget);
    expect(find.byKey(const Key('open_usage_stats_button')), findsNothing);
    expect(find.byKey(const Key('create_session_button')), findsOneWidget);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SettingsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    expect(find.byKey(const Key('settings_accounts_tile')), findsOneWidget);
    expect(find.byKey(const Key('settings_automations_tile')), findsOneWidget);
    expect(find.byKey(const Key('settings_notif_master_switch')), findsOneWidget);
    await tester.tap(find.byKey(const Key('settings_accounts_tile')));
    await tester.pumpAndSettle();
    expect(find.byType(AccountsPage), findsOneWidget);
    expect(find.byKey(const Key('accounts_add_button')), findsNothing);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });
}
