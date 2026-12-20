import 'dart:async';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/compute/compute_page.dart';
import 'package:conduit_mobile/features/compute/source_list.dart';
import 'package:conduit_mobile/features/session_detail/session_detail_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/composer_panel.dart';
import 'package:conduit_mobile/features/session_detail/widgets/input/pending_input_panel.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/features/sessions/create_session_sheet.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/sources.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

AgentSources state(String id) => AgentSources(
  agentId: id,
  configRev: Int64.ONE,
  sources: [
    DataSource(
      sourceId: 'main',
      label: 'Desktop',
      kind: SourceKind.SOURCE_KIND_STANDARD,
      supportsSessions: true,
      supportsUsage: true,
      available: true,
      sessionsEnabled: true,
      usageEnabled: true,
    ),
    DataSource(
      sourceId: 'other',
      label: 'Other',
      kind: SourceKind.SOURCE_KIND_CUSTOM,
      supportsSessions: true,
      supportsUsage: true,
      readOnly: true,
      pathHint: '…/home',
      scanState: ScanState.SCAN_STATE_SCANNING,
    ),
    DataSource(
      sourceId: 'old',
      label: 'Legacy',
      kind: SourceKind.SOURCE_KIND_HISTORY,
      supportsSessions: true,
      readOnly: true,
    ),
  ],
);

class _Gateway extends ConduitConnection {
  final requests = <Command>[];
  bool conflict = false, timeoutOnce = false;
  final data = state('b');
  Completer<CommandResult>? pending;
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommand(
    Command c, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    requests.add(c);
    if (pending != null) return pending!.future;
    if (c.hasListDataSources()) {
      return CommandResult(
        ok: true,
        listDataSources: ListDataSourcesResponse(
          state: data.deepCopy()..agentId = c.listDataSources.agentId,
        ),
      );
    }
    if (c.hasSetDataSources()) {
      if (timeoutOnce) {
        timeoutOnce = false;
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_TIMEOUT,
          message: 'timeout',
          retryable: true,
        );
      }
      data.configRev += Int64.ONE;
      if (conflict) {
        data.sources[1].sessionsEnabled = true;
        throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_CONFLICT,
          message: 'conflict',
        );
      }
      for (final sel in c.setDataSources.selections) {
        final d = data.sources.firstWhere((d) => d.sourceId == sel.sourceId);
        d.sessionsEnabled = sel.sessionsEnabled;
        d.usageEnabled = sel.usageEnabled;
      }
      return CommandResult(
        ok: true,
        setDataSources: SetDataSourcesResponse(
          state: data.deepCopy(),
          retractedUsageRows: Int64(9),
          scannedUsageRows: Int64(5),
        ),
      );
    }
    if (c.hasGetUsageStats()) {
      return CommandResult(
        ok: true,
        getUsageStats: GetUsageStatsResponse(
          report: UsageStatsReport(
            agentIdFilter: c.getUsageStats.agentIdFilter,
            sourceIdFilter: c.getUsageStats.sourceIdFilter,
            range: c.getUsageStats.range,
            indexing: true,
            incomplete: true,
            totalTokens: Int64(7),
            revision: Int64(4),
          ),
        ),
      );
    }
    return CommandResult(ok: true);
  }

  Iterable<Command> get writes => requests.where((c) => c.hasSetDataSources());
}

ConduitAppScope _setup(_Gateway c) {
  final scope = ConduitAppScope(store: InMemoryDeviceStore());
  addTearDown(scope.dispose);
  scope.link.debugSetConnectionState(
    status: ConnectionStatus.connected,
    connection: c,
  );
  scope.agents.applySnapshot([
    AgentRow(
      agentId: 'a',
      displayName: 'Alpha',
      quota: AgentQuota(statusCode: 'AUTH_REQUIRED'),
    ),
    AgentRow(
      agentId: 'b',
      displayName: 'Beta',
      sessionSourceCount: 1,
      usageSourceCount: 1,
      available: true,
      quota: AgentQuota(
        signal: QuotaSignal.QUOTA_SIGNAL_ROLLOUT,
        sourceLabel: 'Other',
        stale: true,
        windows: [
          QuotaWindow(label: '5h', hasOfficialQuota: true, remainingPercent: 0),
          QuotaWindow(label: '7d', disabled: true),
        ],
      ),
    ),
  ]);
  return scope;
}

Future<void> tap(WidgetTester t, Finder f) async {
  await t.ensureVisible(f);
  await t.pumpAndSettle();
  await t.tap(f);
  await t.pumpAndSettle();
}

Future<void> sources(WidgetTester t, ConduitAppScope scope) async {
  await t.binding.setSurfaceSize(const Size(550, 1800));
  addTearDown(() => t.binding.setSurfaceSize(null));
  await t.pumpWidget(
    MaterialApp(
      home: ComputePage(scope: scope, initialTab: 2, initialAgent: 'b'),
    ),
  );
  await t.pumpAndSettle();
}

void main() {
  test('sync skips history, supports empty selections and custom removal', () {
    final draft = SourceDraft(state('b'));
    draft.toggle(draft.base.sources.first, false, false);
    draft.toggle(draft.base.sources.last, false, true);
    draft.sync();
    draft.forgotten.add('other');
    final req = draft.request();
    expect(req.forgetCustomIds, ['other']);
    expect(req.selections.every((s) => !s.usageEnabled), isTrue);
    expect(req.selections.first.sessionsEnabled, isFalse);
    expect(req.selections.last.sessionsEnabled, isTrue);
  });
  testWidgets(
    'live quota distinguishes zero, disabled, offline and authentication, then opens the right agent',
    (t) async {
      final c = _Gateway(), scope = _setup(c);
      await t.pumpWidget(MaterialApp(home: ComputePage(scope: scope)));
      await t.pumpAndSettle();
      for (final label in [
        '请在桌面端登录',
        '离线',
        '0%',
        '暂不适用',
        '最近活跃目录',
        'Other',
        '数据来源（会话 1 · 用量 1）',
      ]) {
        expect(find.text(label), findsOneWidget);
      }
      await tap(t, find.byTooltip('刷新额度').last);
      expect(c.requests.single.refreshAgentQuota.agentId, 'b');
      await tap(t, find.byKey(const Key('sources_b')));
      expect(c.requests.last.listDataSources.agentId, 'b');
      await tap(t, find.text('实时额度'));
      await tap(t, find.byKey(const Key('usage_b')));
      expect(c.requests.last.getUsageStats.agentIdFilter, 'b');
      expect(find.textContaining('正在索引'), findsOneWidget);
      expect(find.textContaining('统计不完整'), findsOneWidget);
      await tap(t, find.text('Alpha'));
      expect(find.text('未选择统计来源'), findsOneWidget);
    },
  );
  testWidgets('settings shortcut opens the source editor directly', (t) async {
    final c = _Gateway(), scope = _setup(c);
    await t.pumpWidget(
      MaterialApp(
        home: SettingsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    await tap(t, find.byKey(const Key('settings_sources_tile')));
    expect(c.requests.single.hasListDataSources(), isTrue);
    expect(find.textContaining('会话来源 ·'), findsOneWidget);
  });
  testWidgets(
    'independent flags, rediscovery and atomic retraction with usage invalidation',
    (t) async {
      final c = _Gateway(), scope = _setup(c);
      await scope.controls.getUsageStats(range: '7d');
      await sources(t, scope);
      expect(
        t
            .widget<CheckboxListTile>(find.byKey(const Key('usage_old')))
            .onChanged,
        isNull,
      );
      await tap(t, find.byKey(const Key('usage_main')));
      await tap(t, find.byKey(const Key('sessions_other')));
      await tap(t, find.text('重新发现'));
      expect(c.requests.last.listDataSources.rediscover, isTrue);
      expect(c.writes, isEmpty);
      await tap(t, find.text('保存并应用'));
      final req = c.writes.single.setDataSources;
      expect(req.expectedConfigRev, Int64.ONE);
      expect(
        req.selections.map(
          (s) => (s.sourceId, s.sessionsEnabled, s.usageEnabled),
        ),
        [('main', true, false), ('other', true, false)],
      );
      expect(scope.controls.cachedUsageStats('7d'), isNull);
      expect(find.textContaining('撤回 9 条，扫入 5 条'), findsOneWidget);
    },
  );
  testWidgets(
    'conflict refetches without retry, keeping edits to different flags',
    (t) async {
      final c = _Gateway()..conflict = true;
      final scope = _setup(c);
      await sources(t, scope);
      await tap(t, find.byKey(const Key('usage_other')));
      await tap(t, find.text('保存并应用'));
      expect(c.writes, hasLength(1));
      expect(c.requests.last.hasListDataSources(), isTrue);
      expect(find.textContaining('配置冲突'), findsOneWidget);
      c.conflict = false;
      await tap(t, find.text('保存并应用'));
      expect(c.writes, hasLength(2));
      final req = c.writes.last.setDataSources;
      expect(req.expectedConfigRev, Int64(2));
      expect(req.selections.single.sessionsEnabled, isTrue);
      expect(req.selections.single.usageEnabled, isTrue);
      expect(c.writes.first.cmdId, isNot(c.writes.last.cmdId));
    },
  );
  testWidgets('custom directories are transient and cancellable until save', (
    t,
  ) async {
    final c = _Gateway(), scope = _setup(c);
    await sources(t, scope);
    for (final cancel in [true, false]) {
      await tap(t, find.text('添加自定义目录'));
      await t.enterText(find.byKey(const Key('custom_path')), '/srv/history');
      await tap(t, find.text('加入草稿'));
      expect(find.text('/srv/history'), findsNothing);
      expect(c.writes, isEmpty);
      if (cancel) await tap(t, find.text('放弃草稿'));
    }
    await tap(t, find.text('忘记自定义目录'));
    await tap(t, find.text('保存并应用'));
    expect(c.writes.single.setDataSources.add.single.root, '/srv/history');
    expect(c.writes.single.setDataSources.forgetCustomIds, ['other']);
    expect(find.text('新目录 1'), findsNothing);
  });
  testWidgets(
    'external session never mounts mutation UI and removal closes detail',
    (t) async {
      final c = _Gateway(), scope = _setup(c);
      final row = SessionRow(
        sessionId: 's',
        sourceId: 'other',
        agentId: 'b',
        sourceReadOnly: true,
        sourceLabel: 'Other',
        pendingInputCount: 1,
      );
      scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
      await t.pumpWidget(const MaterialApp(home: Scaffold()));
      final nav = t.state<NavigatorState>(find.byType(Navigator));
      unawaited(
        nav.push(
          MaterialPageRoute<void>(
            builder: (_) => SessionDetailPage(scope: scope, sessionId: 's'),
          ),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 400));
      expect(find.text('外部只读 · Other'), findsOneWidget);
      expect(find.byType(SessionComposerPanel), findsNothing);
      expect(find.byType(PendingInputPanel), findsNothing);
      expect(c.requests.any((v) => v.hasGetControlCatalog()), isFalse);
      scope.sessions.removeSession('s');
      await t.pump();
      await t.pump(const Duration(milliseconds: 400));
      expect(find.byType(SessionDetailPage), findsNothing);
      expect(find.textContaining('来源已停用'), findsOneWidget);
    },
  );
  test('old connection cannot install sources after a reconnect', () async {
    final c = _Gateway()..pending = Completer();
    final scope = _setup(c);
    final next = scope.commands.listDataSources('b');
    scope.sessions.beginConnection('new');
    c.pending!.complete(
      CommandResult(
        ok: true,
        listDataSources: ListDataSourcesResponse(state: c.data),
      ),
    );
    await expectLater(next, throwsStateError);
    expect(scope.sources.forAgent('b'), isNull);
  });

  testWidgets('retry after an unknown outcome uses the same command ID', (
    t,
  ) async {
    final c = _Gateway()..timeoutOnce = true;
    final scope = _setup(c);
    await sources(t, scope);
    await tap(t, find.byKey(const Key('usage_main')));
    await tap(t, find.text('保存并应用'));
    expect(c.writes.single.cmdId, isNotEmpty);
    await tap(t, find.text('保存并应用'));
    expect(c.writes, hasLength(2));
    expect(c.writes.last.cmdId, c.writes.first.cmdId);
  });
  testWidgets('visible usage reloads once for a burst of revision patches', (
    t,
  ) async {
    final c = _Gateway(), scope = _setup(c);
    await t.pumpWidget(
      MaterialApp(
        home: ComputePage(scope: scope, initialTab: 1, initialAgent: 'b'),
      ),
    );
    await t.pumpAndSettle();
    expect(c.requests, hasLength(1));
    for (final rev in [1, 2, 3]) {
      scope.agents.upsertAgent(
        scope.agents.agentById('b')!.deepCopy()..usageRev = Int64(rev),
      );
    }
    await t.pump(const Duration(milliseconds: 300));
    await t.pumpAndSettle();
    expect(c.requests, hasLength(2));
    expect(c.requests.last.getUsageStats.agentIdFilter, 'b');
    expect(find.textContaining('正在索引'), findsOneWidget);
  });
  test(
    'reports older than agent usage revision never enter the cache',
    () async {
      final c = _Gateway(), scope = _setup(c);
      scope.agents.upsertAgent(AgentRow(agentId: 'b', usageRev: Int64(8)));
      await expectLater(
        scope.controls.getUsageStats(range: '7d'),
        throwsStateError,
      );
      expect(scope.controls.cachedUsageStats('7d'), isNull);
    },
  );
  test('desktop authentication notifications only show desktop guidance', () {
    final scope = _setup(_Gateway());
    scope.notifications.applySnapshot([
      HostNotification(
        notifId: 'n',
        kind: NotificationKind.NOTIFICATION_KIND_DESKTOP_AUTH_REQUIRED,
        title: 'Old client prompt',
        body: 'obsolete action',
      ),
    ]);
    final n = scope.notifications.unreadNotifications.single;
    expect(n.body, '请在桌面端登录');
    expect(n.title, '需要桌面端登录');
  });

  testWidgets(
    'creation follows canCreate changes even while the sheet is open',
    (t) async {
      final c = _Gateway(), scope = _setup(c);
      final available = AgentRow(
        agentId: 'b',
        displayName: 'Beta',
        available: true,
        canCreate: true,
      );
      scope.agents.applySnapshot([
        AgentRow(agentId: 'a', displayName: 'Alpha', available: true),
        available,
      ]);
      await t.pumpWidget(const MaterialApp(home: Scaffold()));
      unawaited(
        showCreateSessionSheet(
          context: t.element(find.byType(Scaffold)),
          scope: scope,
        ),
      );
      await t.pumpAndSettle();
      expect(c.requests.single.getControlCatalog.agentId, 'b');
      expect(find.text('Alpha'), findsNothing);
      final submit = find.byKey(const Key('create_session_submit_button'));
      expect(t.widget<FilledButton>(submit).onPressed, isNotNull);
      scope.agents.upsertAgent(available..canCreate = false);
      await t.pump();
      expect(t.widget<FilledButton>(submit).onPressed, isNull);
    },
  );
}
