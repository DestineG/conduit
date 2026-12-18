import 'package:conduit_mobile/features/session_detail/widgets/composer/attach_picker_sheet.dart';

import 'dart:async';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/intent/composer_local.dart';
import 'package:conduit_mobile/core/intent/device_prefs.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/accounts/account_quota_strip.dart';
import 'package:conduit_mobile/features/controls/model_picker_sheet.dart';
import 'package:conduit_mobile/features/session_detail/session_detail_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/composer_panel.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/usage/usage_stats_page.dart';
import 'package:conduit_mobile/features/usage/usage_trend_chart.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

part 'mobile_v33_regressions.dart';

class _Connection extends ConduitConnection {
  Completer<CommandResult>? submit;
  final pull = Completer<CommandResult>();
  final pulling = Completer<PullQueueItemToDraftRequest>();
  final put = Completer<CommandResult>();
  SessionDraft draft = SessionDraft();
  final history = Completer<CommandResult>();
  final ranges = <String>[];
  final delayed = <String, Completer<CommandResult>>{};
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (command.hasFetchHistoryPage()) return history.future;
    if (command.hasPullQueueItemToDraft()) {
      pulling.complete(command.pullQueueItemToDraft);
      return pull.future;
    }
    if (command.hasPutDraft()) return put.future;
    if (command.hasSubmitInput()) {
      if (submit != null) return submit!.future;
      return CommandResult(
        ok: true,
        submitInput: SubmitInputResponse(draft: draft),
      );
    }
    if (command.hasGetUsageStats()) {
      final range = command.getUsageStats.range;
      ranges.add(range);
      if (delayed.containsKey(range)) return delayed[range]!.future;
      return CommandResult(
        ok: true,
        getUsageStats: GetUsageStatsResponse(
          report: range == 'today'
              ? UsageStatsReport()
              : UsageStatsReport(
                  totalTokens: Int64(42),
                  buckets: [
                    UsageBucket(
                      label: '周一',
                      totalTokens: Int64(42),
                      cacheReadTokens: Int64(10),
                    ),
                  ],
                  topSessions: [
                    SessionUsageSummary(
                      sessionId: 's',
                      title: '测试会话',
                      totalTokens: Int64(42),
                    ),
                  ],
                ),
        ),
      );
    }
    return CommandResult(ok: true);
  }
}

ConduitAppScope _makeScope([_Connection? connection]) {
  final scope = ConduitAppScope(store: InMemoryDeviceStore());
  if (connection != null) {
    scope.link.debugSetConnectionState(
      status: ConnectionStatus.connected,
      connection: connection,
    );
  }
  addTearDown(scope.dispose);
  return scope;
}

Widget app(Widget child) =>
    MaterialApp(theme: ConduitTheme.dark(), home: child);
void portrait(WidgetTester tester) {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = const Size(360, 780);
  addTearDown(tester.view.reset);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  _auditRegressions();
  testWidgets(
    'catalog updates retain the pending model and revalidate effort',
    (tester) async {
      final refresh = Completer<ControlCatalog?>();
      final model = ModelDescriptor(
        modelId: 'flex',
        displayName: 'Flexible',
        available: true,
        reasoningEfforts: [
          ReasoningEffortOption(id: 'low'),
          ReasoningEffortOption(id: 'high'),
        ],
      );
      ModelSelection? result;
      await tester.pumpWidget(
        app(
          Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showModelPickerSheet(
                  context: context,
                  models: [
                    ModelDescriptor(modelId: 'fixed', available: true),
                    model,
                  ],
                  onRefreshCatalog: () => refresh.future,
                  onApply: (selection) async {
                    result = selection;
                  },
                ),
                child: const Text('打开'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('打开'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Flexible'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('High'));
      await tester.pumpAndSettle();
      refresh.complete(
        ControlCatalog(
          models: [
            ModelDescriptor(modelId: 'fixed', available: true),
            ModelDescriptor(
              modelId: 'flex',
              displayName: 'Updated',
              available: true,
              reasoningEfforts: [
                ReasoningEffortOption(id: 'medium'),
                ReasoningEffortOption(id: 'high'),
              ],
            ),
          ],
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Updated'), findsOneWidget);
      await tester.tap(find.text('应用'));
      await tester.pumpAndSettle();
      expect(result?.modelId, 'flex');
      expect(result?.reasoningEffort, 'high');
    },
  );
  testWidgets('tiny slash menu suppresses its header and hides under 40dp', (
    tester,
  ) async {
    portrait(tester);
    final controller = SlashOverlayController()
      ..select = (_) {}
      ..dismiss = () {}
      ..value = const ActiveSlashToken(start: 0, end: 1, query: '');
    addTearDown(controller.dispose);
    final catalog = ControlCatalog(
      slashCommands: [
        SlashCommand(
          name: 'verylongcommandname',
          available: true,
          description: '很长的说明',
        ),
      ],
    );
    for (final h in [64.0, 39.0]) {
      await tester.pumpWidget(
        app(
          Scaffold(
            body: MediaQuery(
              data: const MediaQueryData(textScaler: TextScaler.linear(2)),
              child: SlashOverlay(
                controller: controller,
                catalog: catalog,
                loading: false,
                retry: () {},
                height: h,
              ),
            ),
          ),
        ),
      );
      expect(find.text('斜杠命令'), findsNothing);
      expect(
        find.byType(SlashCommandDropdown),
        h < 40 ? findsNothing : findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    }
  });
  test(
    'authoritative snapshot drops loaded and outstanding history pages',
    () async {
      final connection = _Connection();
      final scope = _makeScope(connection);
      final mirror = scope.sessions.mirrorFor('s');
      mirror.prependOlderItems(
        [Item(itemId: 'old')],
        hasMore: true,
        nextCursor: 'before',
      );
      final pending = scope.sessions.fetchOlderHistory('s');
      expect(mirror.isLoadingOlder, isTrue);
      expect(
        mirror.applySnapshot(
          SessionSnapshot(
            snapshotSeq: Int64(1),
            detail: SessionDetail(
              row: SessionRow(sessionId: 's'),
              headSeq: Int64(1),
            ),
          ),
        ),
        isTrue,
      );
      connection.history.complete(
        CommandResult(
          ok: true,
          fetchHistoryPage: FetchHistoryPageResponse(
            items: [Item(itemId: 'late')],
            hasMore: true,
          ),
        ),
      );
      await pending;
      expect(mirror.olderItems, isEmpty);
      expect(mirror.hasOlderHistory, isFalse);
      expect(mirror.isLoadingOlder, isFalse);
    },
  );
  testWidgets(
    'attachment choices stack at large scale and return one selection',
    (tester) async {
      portrait(tester);
      tester.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
      String? choice;
      await tester.pumpWidget(
        app(
          Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () async {
                  choice = await showAttachPickerSheet(context);
                },
                child: const Text('添加'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('添加'));
      await tester.pumpAndSettle();
      final images = find.byKey(const Key('attach_pick_images'));
      final files = find.byKey(const Key('attach_pick_files'));
      expect(
        tester.getTopLeft(files).dy,
        greaterThan(tester.getBottomLeft(images).dy),
      );
      await tester.tap(files);
      await tester.pumpAndSettle();
      expect(choice, 'files');
    },
  );
  test(
    'background notifications are opt-in and persist across launches',
    () async {
      SharedPreferences.setMockInitialValues({});
      final prefs = DevicePrefs();
      await prefs.load();
      expect(prefs.backgroundKeepAliveEnabled, isFalse);
      for (final value in [true, false]) {
        await prefs.setBackgroundKeepAliveEnabled(value);
        final next = DevicePrefs();
        await next.load();
        expect(next.backgroundKeepAliveEnabled, value);
        next.dispose();
      }
      prefs.dispose();
    },
  );
  test(
    'late merged PutDraft advances revision without reviving a cleared draft',
    () async {
      final conn = _Connection();
      final composer = _makeScope(conn).composer;
      composer.setLocalText('s', 'sent');
      final pending = composer.flushDraft('s');
      composer.clearLocal('s');
      conn.put.complete(
        CommandResult(
          ok: true,
          putDraft: PutDraftResponse(
            merged: true,
            draft: SessionDraft(text: 'sent', rev: Int64(7)),
          ),
        ),
      );
      await pending;
      expect(composer.textFor('s'), isEmpty);
      expect(composer.isDirtyFor('s'), isFalse);
      expect(composer.draftRevFor('s'), Int64(7));
    },
  );
  test('prepare waits for revision and submit ignores echo but accepts a different remote draft', () async {
    final conn = _Connection();
    final scope = _makeScope(conn);
    final c = scope.composer;
    final changes = <String>[];
    c.onTextSyncedFromServer = (id, text, {merged = false}) =>
        changes.add(text);
    c.setLocalText('s', 'sent');
    unawaited(c.flushDraft('s'));
    final preparing = c.prepareForSubmit('s');
    conn.put.complete(
      CommandResult(
        ok: true,
        putDraft: PutDraftResponse(
          draft: SessionDraft(text: 'sent', rev: Int64(8)),
        ),
      ),
    );
    await preparing;
    expect(c.draftRevFor('s'), Int64(8));
    expect(c.adoptedBaseRevFor('s'), Int64(8));
    c.clearLocal('s');
    for (final text in [' sent ', 'another draft']) {
      conn.draft = SessionDraft(
        sessionId: 's',
        text: text,
        updatedByDevice: 'peer',
        rev: c.draftRevFor('s') + 1,
      );
      await scope.commands.submitToSession(
        sessionId: 's',
        text: 'sent',
        attachments: [],
      );
      expect(c.textFor('s'), text.trim() == 'sent' ? '' : text);
    }
    expect(changes, ['another draft']);
  });
  testWidgets('portrait keyboard leaves slash commands visible and tappable', (
    tester,
  ) async {
    portrait(tester);
    tester.view.viewInsets = const FakeViewPadding(bottom: 300);
    final scope = _makeScope();
    final row = SessionRow(sessionId: 's', agentId: 'a', actionMask: 63);
    scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
    scope.sessions
        .mirrorFor('s')
        .applyDetail(
          SessionDetail(
            row: row,
            capabilities: Capabilities(sendMessage: true),
          ),
        );
    scope.controls.debugPutCatalog(
      'a',
      ControlCatalog(
        slashCommands: [SlashCommand(name: 'plan', available: true)],
      ),
      sessionId: 's',
    );
    await tester.pumpWidget(
      app(SessionDetailPage(scope: scope, sessionId: 's')),
    );
    final editor = find.byKey(const Key('prompt_input_field'));
    await tester.showKeyboard(editor);
    tester.testTextInput.updateEditingValue(
      const TextEditingValue(
        text: '/p',
        selection: TextSelection.collapsed(offset: 2),
        composing: TextRange(start: 1, end: 2),
      ),
    );
    await tester.pump();
    expect(scope.composer.textFor('s'), '/p');
    expect(find.byType(SlashCommandDropdown).hitTestable(), findsOneWidget);
    await tester.tap(find.byKey(const Key('slash_cmd_plan')));
    await tester.pump();
    expect(scope.composer.textFor('s'), '/plan ');
    expect(
      tester
          .widget<EditableText>(find.byType(EditableText))
          .controller
          .value
          .composing,
      TextRange.empty,
    );
    await tester.enterText(editor, '／none');
    await tester.pump();
    expect(find.text('无匹配命令'), findsOneWidget);
    expect(tester.takeException(), isNull);
    await tester.pumpWidget(const SizedBox());
  });
  testWidgets(
    'all official quota groups and disabled windows survive at 360dp',
    (tester) async {
      portrait(tester);
      await tester.pumpWidget(
        app(
          Scaffold(
            body: Column(
              children: [
                AccountQuotaStrip(
                  officialWindows: [
                    for (final name in ['Gemini', 'Claude & GPT']) ...[
                      QuotaWindow(
                        groupLabel: name,
                        windowId: '5h',
                        disabled: true,
                        remainingPercent: 100,
                      ),
                      QuotaWindow(
                        groupLabel: name,
                        windowId: '7d',
                        remainingPercent: 22,
                        stale: true,
                      ),
                    ],
                  ],
                  localWindows: const [],
                ),
                AccountQuotaStrip(
                  officialWindows: const [],
                  localWindows: [
                    for (final label in ['5h', '7d'])
                      QuotaWindow(
                        windowId: label,
                        inputTokens: Int64(12345678),
                        calls: Int64(123456),
                      ),
                  ],
                ),
              ],
            ),
          ),
        ),
      );
      expect(find.text('Gemini 模型'), findsOneWidget);
      expect(find.text('第三方模型（Claude）'), findsOneWidget);
      expect(find.text('暂不适用'), findsNWidgets(2));
      expect(find.textContaining('100%'), findsNothing);
      expect(find.byType(LinearProgressIndicator), findsNWidgets(2));
      expect(find.text('12.3M tokens'), findsNWidgets(2));
      expect(tester.takeException(), isNull);
    },
  );
  testWidgets('account filter depends on per-agent multiplicity', (
    tester,
  ) async {
    portrait(tester);
    final scope = _makeScope();
    scope.agents.applySnapshot([
      AgentRow(agentId: 'a', displayName: 'First'),
      AgentRow(agentId: 'b', displayName: 'Second'),
    ]);
    final rows = [
      AccountRow(agentId: 'a', accountId: 'one'),
      AccountRow(agentId: 'b', accountId: 'two'),
    ];
    scope.accounts.applySnapshot(rows);
    await tester.pumpWidget(
      app(SessionsPage(scope: scope, onOpenPairing: () {})),
    );
    final chip = find.byKey(const Key('account_filter_chip'));
    expect(chip, findsNothing);
    scope.accounts.applySnapshot([
      ...rows,
      AccountRow(agentId: 'a', accountId: 'third'),
    ]);
    await tester.pump();
    expect(chip, findsNothing);
    await tester.tap(find.text('First'));
    await tester.pumpAndSettle();
    expect(chip, findsOneWidget);
    scope.directory.setAccountFilter('third');
    await tester.pump();
    await tester.tap(find.text('Second'));
    await tester.pumpAndSettle();
    expect(chip, findsNothing);
    expect(scope.directory.selectedAccountFilter, isNull);
    await tester.pumpWidget(const SizedBox());
  });
  testWidgets('fixed model, labeled efforts, dismiss and read-only', (
    tester,
  ) async {
    portrait(tester);
    int applied = 0;
    var readOnly = false;
    await tester.pumpWidget(
      app(
        Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () => showModelPickerSheet(
                context: context,
                readOnly: readOnly,
                models: [
                  ModelDescriptor(
                    modelId: 'neon',
                    displayName: 'Orchestrator (Neon)',
                    available: true,
                  ),
                  ModelDescriptor(
                    modelId: 'other',
                    displayName: 'Other',
                    available: true,
                    reasoningEfforts: [
                      for (final label in ['Low', 'Medium', 'High', 'XHigh'])
                        ReasoningEffortOption(
                          id: label.toLowerCase(),
                          label: label,
                        ),
                    ],
                  ),
                ],
                onApply: (selection) async {
                  applied++;
                },
              ),
              child: const Text('选模型'),
            ),
          ),
        ),
      ),
    );
    for (final locked in [false, true]) {
      readOnly = locked;
      await tester.tap(find.text('选模型'));
      await tester.pumpAndSettle();
      expect(find.text('Low'), findsNothing);
      await tester.tap(find.byKey(const Key('model_option_other')));
      await tester.pumpAndSettle();
      for (final label in ['Low', 'Medium', 'High', 'XHigh']) {
        expect(find.text(label), locked ? findsNothing : findsOneWidget);
      }
      expect(find.text('应用'), locked ? findsNothing : findsOneWidget);
      await tester.tapAt(const Offset(10, 10));
      await tester.pumpAndSettle();
      expect(applied, 0);
    }
  });
  testWidgets(
    'usage ranges, empty report, stale responses and top session navigation',
    (tester) async {
      portrait(tester);
      final conn = _Connection();
      final scope = _makeScope(conn);
      scope.directory.applySnapshot(
        DirectorySnapshot(
          sessions: [SessionRow(sessionId: 's', title: '测试会话')],
        ),
      );
      await tester.pumpWidget(app(UsageStatsPage(scope: scope)));
      await tester.pumpAndSettle();
      await tester.tap(find.text('今日'));
      await tester.pumpAndSettle();
      expect(find.text('暂无用量数据'), findsOneWidget);
      conn.delayed['30d'] = Completer<CommandResult>();
      await tester.tap(find.text('30天'));
      await tester.pump();
      await tester.tap(find.text('全部'));
      await tester.pumpAndSettle();
      conn.delayed['30d']!.complete(
        CommandResult(
          ok: true,
          getUsageStats: GetUsageStatsResponse(report: UsageStatsReport()),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('暂无用量数据'), findsNothing);
      await tester.tap(find.text('7天'));
      await tester.pumpAndSettle();
      expect(conn.ranges, ['7d', 'today', '30d', 'all', '7d']);
      await tester.tap(find.text('周一'));
      await tester.pump();
      expect(find.textContaining('周一 · 有效'), findsOneWidget);
      await tester.ensureVisible(find.text('测试会话'));
      await tester.tap(find.text('测试会话'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));
      expect(find.byType(SessionDetailPage), findsOneWidget);
      await tester.pumpWidget(const SizedBox());
    },
  );
}
