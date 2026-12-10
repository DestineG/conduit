import 'package:conduit_mobile/app.dart';
import 'package:conduit_mobile/core/state/conduit_scope.dart';
import 'package:conduit_mobile/core/state/queue_and_draft_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/controls/control_bar.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/event.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('Scheme B model picker uses draft mode (关闭 -> 待应用/应用) and preserves draft on error', (WidgetTester tester) async {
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

    // Select High -> draft only, no RPC yet
    await tester.tap(find.byKey(const Key('effort_node_m1_high')));
    await tester.pumpAndSettle();
    expect(applied, isNull);
    expect(find.text('待应用'), findsOneWidget);
    expect(find.text('应用'), findsOneWidget);

    // Tap 应用 while failing -> stays open & preserves draft
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    expect(find.text('待应用'), findsOneWidget);
    expect(applied, isNull);

    // Retry succeeds -> closes and commits
    shouldThrow = false;
    await tester.tap(find.byKey(const Key('model_picker_done_button')));
    await tester.pumpAndSettle();
    expect(applied?.modelId, equals('m1'));
    expect(applied?.reasoningEffort, equals('high'));
  });

  test('QueueAndDraftStore enforces monotonic queue_version (including v0 after v1) and draft persistence', () {
    final store = QueueAndDraftStore(connectionGetter: () => null);

    store.applyQueueState(
      QueueState(
        sessionId: 's1',
        queueVersion: Int64(1),
        items: [QueuedTurn(queueId: 'q1', sessionId: 's1', prompt: 'first')],
      ),
    );
    expect(store.queuedTurnsFor('s1').length, equals(1));

    // Stale v0 arriving after v1 must be dropped
    store.applyQueueState(
      QueueState(sessionId: 's1', queueVersion: Int64(0), items: const []),
    );
    expect(store.queuedTurnsFor('s1').length, equals(1));

    // Newer v2 replaces cleanly
    store.applyQueueState(
      QueueState(
        sessionId: 's1',
        queueVersion: Int64(2),
        items: [
          QueuedTurn(queueId: 'q1', sessionId: 's1', prompt: 'first'),
          QueuedTurn(queueId: 'q2', sessionId: 's1', prompt: 'second'),
        ],
      ),
    );
    expect(store.queuedTurnsFor('s1').length, equals(2));

    store.setDraft('s1', 'draft text', notify: false);
    expect(store.hasDraft('s1'), isTrue);
    expect(store.draftFor('s1'), equals('draft text'));

    store.dispose();
  });

  testWidgets('ConduitApp renders 3-tab shell, slim 3-icon Sessions AppBar, and SettingsPage KeepAlive switch (default OFF)', (WidgetTester tester) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
        int port = 18421,
      }) async =>
          const [],
    );

    await tester.pumpWidget(ConduitApp(scope: scope));
    await tester.pump();

    expect(find.byKey(const Key('toggle_search_button')), findsOneWidget);
    expect(find.byKey(const Key('open_usage_stats_button')), findsOneWidget);
    expect(find.byKey(const Key('create_session_button')), findsOneWidget);
    expect(find.text('会话'), findsOneWidget);
    expect(find.text('连接'), findsOneWidget);
    expect(find.text('设置'), findsOneWidget);

    await tester.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.dark(),
        home: SettingsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    expect(find.byKey(const Key('settings_automations_tile')), findsOneWidget);
    expect(find.byKey(const Key('settings_keep_alive_switch')), findsOneWidget);
    expect(scope.preferences.keepAliveEnabled, isFalse);

    await tester.pumpWidget(const SizedBox.shrink());
    scope.dispose();
  });

  testWidgets('Model picker renders LOCAL_TELEMETRY 5h/7d strip without fake percentages and expands breakdown', (WidgetTester tester) async {
    final catalog = ControlCatalog(
      modelScope: ControlScope.CONTROL_SCOPE_SESSION_LIVE,
      models: [
        ModelDescriptor(
          modelId: 'm1',
          displayName: 'Model One',
          available: true,
          isDefault: true,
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
          byModel: [
            ModelUsageBreakdown(
              modelId: 'm1',
              displayLabel: 'Model One',
              calls: Int64(18),
              inputTokens: Int64(500000),
              cacheReadTokens: Int64(600000),
              outputTokens: Int64(100000),
            ),
          ],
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
              displayLabel: 'Model One',
            ),
            onModelSelected: (_) async {},
          ),
        ),
      ),
    );

    await tester.tap(find.byKey(const Key('control_model_pill')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('official_quota_bar')), findsNothing);
    expect(find.byKey(const Key('local_telemetry_quota_bar')), findsOneWidget);
    expect(find.text('5h 消耗 1.20M · 18次'), findsOneWidget);
    expect(find.text('7d 消耗 48.00M · 312次'), findsOneWidget);
    expect(find.text('本机统计 · 无官方余量'), findsOneWidget);
    // Must NEVER fabricate official remaining percentage
    expect(find.textContaining('剩 '), findsNothing);

    // Tap 5h pill -> expands per-model breakdown
    await tester.tap(find.byKey(const Key('local_quota_pill_5h')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('local_quota_breakdown')), findsOneWidget);
    expect(find.text('输 500.0K'), findsOneWidget);
    expect(find.text('缓 600.0K'), findsOneWidget);
    expect(find.text('出 100.0K'), findsOneWidget);
  });
}
