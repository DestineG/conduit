import 'dart:async';

import 'package:conduit_mobile/features/controls/picker/context_quota_card.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/core/platform/deep_link_service.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/accounts/accounts_page.dart';
import 'package:conduit_mobile/features/controls/model_picker_sheet.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline_widgets.dart';
import 'package:conduit_mobile/features/sessions/create_session_sheet.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/usage/compact_tokens.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _Links extends DeepLinkService {
  @override
  Future<void> start() async {}
}

class _Connection extends ConduitConnection {
  DirectorySnapshot snapshot = DirectorySnapshot();
  String? createdId;
  final submissions = <Command>[];
  Future<CommandResult> Function(GetControlCatalogRequest)? onCatalog;
  final catalogs = <GetControlCatalogRequest>[];
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 20),
    String fallbackError = '',
  }) async {
    if (command.hasGetDirectorySnapshot()) {
      return CommandResult(
        getDirectorySnapshot: GetDirectorySnapshotResponse(snapshot: snapshot),
      );
    }
    if (command.hasGetControlCatalog()) {
      catalogs.add(command.getControlCatalog);
      if (onCatalog != null) return onCatalog!(command.getControlCatalog);
      return CommandResult(
        getControlCatalog: GetControlCatalogResponse(catalog: ControlCatalog()),
      );
    }
    if (command.hasSubmitInput()) {
      submissions.add(command);
      if (createdId != null) {
        return CommandResult(
          submitInput: SubmitInputResponse(sessionId: createdId),
        );
      }
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '请稍后重试',
        retryable: true,
      );
    }
    return CommandResult();
  }
}

ConduitAppScope _scopeFor(_Connection conn) {
  final scope = ConduitAppScope(
    store: InMemoryDeviceStore(),
    deepLinkService: _Links(),
  );
  scope.link.debugSetConnectionState(connection: conn);
  addTearDown(scope.dispose);
  return scope;
}

List<AgentRow> agents() => [
  for (final id in ['Antigravity', 'Codex'])
    AgentRow(
      agentId: id,
      displayName: id,
      available: true,
      defaultCapabilities: Capabilities(createSession: true),
    ),
];

QuotaWindow quota(String group, String label, {bool disabled = false}) =>
    QuotaWindow(
      groupLabel: group,
      label: label,
      disabled: disabled,
      hasOfficialQuota: !disabled,
      source: QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA,
      remainingPercent: 92,
      resetAtMs: Int64(100),
    );
void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));
  testWidgets('only failed user messages with text offer draft recovery', (
    t,
  ) async {
    String? restored;
    Future<void> show(String text, ItemStatus status) => t.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.light(),
        home: Scaffold(
          body: TimelineItemView(
            item: Item(
              kind: ItemKind.ITEM_KIND_USER_MESSAGE,
              status: status,
              text: text,
            ),
            onRestoreDraft: (value) => restored = value,
          ),
        ),
      ),
    );
    final action = find.text('恢复到输入框');
    await show('  ', ItemStatus.ITEM_STATUS_FAILED);
    expect(action, findsNothing);
    await show('draft', ItemStatus.ITEM_STATUS_COMPLETED);
    expect(action, findsNothing);
    await show('draft', ItemStatus.ITEM_STATUS_FAILED);
    await t.tap(action);
    expect(restored, 'draft');
  });
  test('compact token suffixes carry at the rounded boundary', () {
    for (final e in {
      0: '0',
      999: '999',
      1000: '1.0K',
      999949: '999.9K',
      999950: '1.0M',
      999949999: '999.9M',
      999950000: '1.00B',
      5358957616: '5.36B',
    }.entries) {
      expect(formatCompactTokens(e.key), e.value);
    }
  });
  for (final dark in [true, false]) {
    for (final small in [true, false]) {
      testWidgets(
        'account cards, quota geometry and picker dark=$dark small=$small',
        (t) async {
          final scope = _scopeFor(_Connection());
          t.view.devicePixelRatio = 1;
          t.view.physicalSize = small
              ? const Size(320, 480)
              : const Size(360, 780);
          addTearDown(t.view.reset);
          Widget app(Widget child) => MaterialApp(
            theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
            builder: (context, w) => MediaQuery(
              data: MediaQuery.of(context)
                  .copyWith(textScaler: TextScaler.linear(small ? 2 : 1)),
              child: w!,
            ),
            home: child,
          );
          final windows = [
            quota('Gemini Models', '5 小时', disabled: true),
            quota('Gemini Models', '7 天'),
            quota('Claude and GPT models', '周限额'),
          ];
          await t.pumpWidget(
            app(
              Scaffold(
                body: SingleChildScrollView(
                  child: AccountQuotaStrip(
                    officialWindows: windows,
                    localWindows: const [],
                  ),
                ),
              ),
            ),
          );
          expect(find.text('Gemini Models'), findsOneWidget);
          expect(find.text('Claude and GPT models'), findsOneWidget);
          Rect tile(String label) => t.getRect(
            find
                .ancestor(
                  of: find.text(label),
                  matching: find.byType(Container),
                )
                .first,
          );
          final left = tile('5 小时'), right = tile('7 天'), single = tile('周限额');
          expect(single.width, small ? 320 : 360);
          if (small) {
            expect(right.top, greaterThan(left.bottom));
          } else {
            expect(left.height, right.height);
            expect(right.left - left.right, 8);
            expect(left.height, greaterThan(30));
          }
          scope.accounts.applySnapshot([
            AccountRow(
              agentId: 'a',
              accountId: 'one',
              label: '默认账号',
              identityHint: 'user@example.com',
              plan: 'ProLite',
              isDefault: true,
              asOfMs: Int64(DateTime.now().millisecondsSinceEpoch),
              quotaWindows: [quota('', '7 天限额')],
            ),
            AccountRow(
              agentId: 'b',
              accountId: 'two',
              kind: AccountKind.ACCOUNT_KIND_HOST_MANAGED,
              plan: 'host_managed',
              isDefault: true,
            ),
          ]);
          await t.pumpWidget(app(AccountsPage(scope: scope)));
          await t.pumpAndSettle();
          expect(find.text('user@example.com'), findsOneWidget);
          expect(find.text('ProLite'), findsOneWidget);
          expect(find.text('默认'), findsNothing);
          expect(find.text('host_managed'), findsNothing);
          final refresh = t.getCenter(find.text('刷新').first);
          final usage = t.getCenter(find.text('查看用量 →').first);
          if (small) {
            expect(usage.dy, greaterThanOrEqualTo(refresh.dy));
          } else {
            expect(usage.dx, greaterThan(refresh.dx));
            expect(usage.dy, closeTo(refresh.dy, 2));
          }
          expect(find.text('刚刚更新'), findsOneWidget);
          await t.scrollUntilVisible(find.text('跟随桌面端'), 140,
              scrollable: find.byType(Scrollable).first);
          expect(find.text('跟随桌面端'), findsOneWidget);
          expect(t.takeException(), isNull);
          await t.pumpWidget(app(const Scaffold()));
          final ctx = t.element(find.byType(Scaffold));
          showModelPickerSheet(
            context: ctx,
            models: [
              for (final id in ['claude-x', 'gemini-y'])
                ModelDescriptor(modelId: id, displayName: id, available: true),
            ],
            quotaWindows: windows,
            contextUsage: ContextUsageSnapshot(
              usedTokens: Int64(422000),
              contextWindowTokens: Int64(500000),
              usedPercent: 84,
              isWindowEstimated: true,
            ),
          );
          await t.pumpAndSettle();
          expect(find.text('Claude and GPT models'), findsOneWidget);
          expect(find.text('Gemini Models'), findsNothing);
          expect(find.textContaining('~84%'), findsOneWidget);
          void checkCompact() {
            expect(
              t.getSize(find.byType(ContextQuotaCard)).height,
              lessThanOrEqualTo(small ? 86 : 140),
            );
            expect(find.byType(AccountQuotaStrip), findsNothing);
          }

          checkCompact();
          final close = t.widget<TextButton>(
            find.byKey(const Key('model_picker_done_button')),
          );
          expect(
            close.style!.foregroundColor!.resolve({}),
            ctx.palette.textSecondary,
          );
          await t.tap(find.text('全部额度 ▾'));
          await t.pumpAndSettle();
          expect(find.text('Gemini Models'), findsOneWidget);
          expect(t.takeException(), isNull);
          final strip = t.widget<AccountQuotaStrip>(
            find.byType(AccountQuotaStrip),
          );
          expect(strip.tileColor, ctx.palette.surface);
          expect(strip.tileBorderColor, ctx.palette.border);
          await t.tap(find.text('收起 ▴'));
          await t.pumpAndSettle();
          final other = find.byKey(const Key('model_option_gemini-y'));
          await t.ensureVisible(other);
          await t.tap(other);
          await t.pumpAndSettle();
          expect(find.text('Gemini Models'), findsOneWidget);
          expect(find.text('Claude and GPT models'), findsNothing);
          checkCompact();
          expect(
            find.textContaining('7d 92%', findRichText: true),
            findsOneWidget,
          );
          expect(t.takeException(), isNull);
          Navigator.of(ctx).pop();
          await t.pumpAndSettle();
          scope.agents.applySnapshot(agents());
          await t.pumpWidget(
            app(SessionsPage(scope: scope, onOpenPairing: () {})),
          );
          await t.pumpAndSettle();
          expect(t.takeException(), isNull);
          await t.pumpWidget(app(const Scaffold()));
          t.view.viewInsets = FakeViewPadding(bottom: small ? 240 : 0);
          showCreateSessionSheet(
            context: t.element(find.byType(Scaffold)),
            scope: scope,
          );
          await t.pumpAndSettle();
          expect(
            t
                .getBottomLeft(
                  find.byKey(const Key('create_session_submit_button')),
                )
                .dy,
            lessThan(small ? 240 : 780),
          );
          expect(t.takeException(), isNull);
          await t.pumpWidget(const SizedBox());
        },
      );
    }
  }
  testWidgets(
    'agent selection survives offline restart and reconciles only full snapshots',
    (t) async {
      final first = _scopeFor(_Connection());
      first.agents.applySnapshot(agents());
      first.directory.applySnapshot(
        DirectorySnapshot(
          sessions: [
            for (final name in ['visible', 'hidden', 'archived'])
              SessionRow(
                sessionId: name,
                agentId: 'Codex',
                section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
                title: name,
                visibleInMain: name != 'hidden',
                archived: name == 'archived',
              ),
          ],
        ),
      );
      await t.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.dark(),
          home: SessionsPage(scope: first, onOpenPairing: () {}),
        ),
      );
      await t.tap(find.text('Antigravity').first);
      await t.pumpAndSettle();
      expect(first.directory.attentionSessions, isEmpty);
      expect(first.directory.attentionCountByAgent, {'Codex': 1});
      expect(find.byKey(const ValueKey('attention_Codex')), findsOneWidget);
      expect(find.text('visible'), findsNothing);
      await t.pumpWidget(const SizedBox());
      final conn = _Connection();
      final next = _scopeFor(conn);
      await t.runAsync(next.initialize);
      expect(next.directory.selectedAgentFilter, 'Antigravity');
      await next.refreshDirectory();
      expect(next.directory.selectedAgentFilter, 'Antigravity');
      conn.snapshot = DirectorySnapshot(agents: agents().skip(1));
      await next.refreshDirectory();
      expect(next.directory.selectedAgentFilter, isNull);
      expect(next.prefs.lastAgentFilter, '');
    },
  );
  testWidgets(
    'catalog retry bypasses cooldown and late responses cannot replace a new target',
    (t) async {
      final conn = _Connection();
      final scope = _scopeFor(conn);
      final old = Completer<CommandResult>();
      conn.onCatalog = (request) async {
        if (request.agentId == 'Antigravity') return old.future;
        if (!request.forceRefresh) throw StateError('unavailable');
        return CommandResult(
          getControlCatalog: GetControlCatalogResponse(
            catalog: ControlCatalog(
              models: [
                ModelDescriptor(
                  modelId: 'new',
                  displayName: 'New model',
                  available: true,
                ),
              ],
            ),
          ),
        );
      };
      scope.agents.applySnapshot(agents());
      await t.pumpWidget(
        MaterialApp(theme: ConduitTheme.dark(), home: const Scaffold()),
      );
      showCreateSessionSheet(
        context: t.element(find.byType(Scaffold)),
        scope: scope,
      );
      await t.pumpAndSettle();
      await t.tap(find.text('Codex'));
      await t.pumpAndSettle();
      await t.tap(find.text('模型选项加载失败，重试'));
      await t.pumpAndSettle();
      expect(conn.catalogs.last.forceRefresh, isTrue);
      expect(find.text('New model'), findsOneWidget);
      old.complete(
        CommandResult(
          getControlCatalog: GetControlCatalogResponse(
            catalog: ControlCatalog(),
          ),
        ),
      );
      await t.pumpAndSettle();
      expect(find.text('New model'), findsOneWidget);
      await t.pumpWidget(const SizedBox());
    },
  );
  for (final filter in [null, 'Codex']) {
    testWidgets(
      'account overrides default with agent filter $filter and empty ID keeps prompt',
      (t) async {
        final conn = _Connection()..createdId = '  ';
        final scope = _scopeFor(conn);
        scope.agents.applySnapshot(agents());
        scope.accounts.applySnapshot([
          AccountRow(accountId: 'chosen', agentId: 'Codex'),
          AccountRow(accountId: 'default', agentId: 'Codex', isDefault: true),
        ]);
        scope.directory.applySnapshot(
          DirectorySnapshot(
            workspaces: [
              WorkspaceRow(
                workspaceId: 'v',
                displayName: 'Virtual',
                kind: WorkspaceKind.WORKSPACE_KIND_VIRTUAL,
              ),
            ],
            sessions: [
              SessionRow(
                sessionId: 's',
                workspaceId: 'v',
                agentId: 'Antigravity',
              ),
            ],
          ),
        );
        scope.directory.setAgentFilter(filter);
        scope.directory.setAccountFilter('chosen');
        await t.pumpWidget(
          MaterialApp(theme: ConduitTheme.light(), home: const Scaffold()),
        );
        final result = showCreateSessionSheet(
          context: t.element(find.byType(Scaffold)),
          scope: scope,
        );
        await t.pumpAndSettle();
        expect(conn.catalogs.single.agentId, 'Codex');
        expect(conn.catalogs.single.accountId, 'chosen');
        expect(find.text('Virtual'), findsNothing);
        final prompt = find.byKey(const Key('create_session_prompt_field'));
        final submit = find.byKey(const Key('create_session_submit_button'));
        await t.enterText(prompt, 'keep this');
        await t.tap(submit);
        await t.pumpAndSettle();
        expect(
          conn.submissions.single.submitInput.newSession.accountId,
          'chosen',
        );
        expect(find.text('创建失败：网关未返回会话 ID'), findsOneWidget);
        expect(t.widget<TextField>(prompt).controller!.text, 'keep this');
        await t.tap(find.text('Antigravity'));
        await t.pumpAndSettle();
        expect(find.text('Virtual'), findsOneWidget);
        expect(find.byType(ChoiceChip), findsNothing);
        conn.createdId = ' valid ';
        await t.tap(submit);
        await t.pumpAndSettle();
        expect(await result, 'valid');
      },
    );
  }
  testWidgets(
    'create submits exclusive workspace targets and retains cmdId on RPC retry',
    (t) async {
      final conn = _Connection();
      final scope = _scopeFor(conn);
      scope.agents.applySnapshot(agents());
      scope.accounts.applySnapshot([
        AccountRow(accountId: 'a', agentId: 'Codex'),
        AccountRow(accountId: 'b', agentId: 'Codex', isDefault: true),
      ]);
      scope.directory.applySnapshot(
        DirectorySnapshot(
          workspaces: [
            WorkspaceRow(
              workspaceId: 'ws',
              displayName: 'Repo',
              rootDisplay: 'agy-project:secret',
            ),
          ],
        ),
      );
      scope.directory.setAgentFilter('Codex');
      await t.pumpWidget(
        MaterialApp(theme: ConduitTheme.light(), home: const Scaffold()),
      );
      showCreateSessionSheet(
        context: t.element(find.byType(Scaffold)),
        scope: scope,
      );
      await t.pumpAndSettle();
      expect(conn.catalogs.single.agentId, 'Codex');
      expect(conn.catalogs.single.accountId, 'b');
      final prompt = find.byKey(const Key('create_session_prompt_field'));
      final path = find.byKey(const Key('create_workspace_path'));
      final submit = find.byKey(const Key('create_session_submit_button'));
      await t.enterText(prompt, 'hello');
      await t.tap(find.text('Repo'));
      await t.pumpAndSettle();
      expect(t.widget<TextField>(path).controller!.text, isEmpty);
      await t.tap(submit);
      await t.pumpAndSettle();
      expect(find.text('请稍后重试'), findsOneWidget);
      final cmd = conn.submissions.single;
      expect(cmd.submitInput.newSession.workspaceId, 'ws');
      expect(cmd.submitInput.newSession.workspaceRoot, isEmpty);
      expect(cmd.cmdId, isNotEmpty);
      await t.tap(submit);
      await t.pumpAndSettle();
      expect(conn.submissions.last.cmdId, cmd.cmdId);
      await t.enterText(path, '/manual');
      await t.pump(const Duration(milliseconds: 350));
      await t.pumpAndSettle();
      expect(conn.catalogs.last.workspaceRoot, '/manual');
      expect(conn.catalogs.last.workspaceId, isEmpty);
      await t.tap(submit);
      await t.pumpAndSettle();
      final changed = conn.submissions.last;
      expect(changed.cmdId, isNot(cmd.cmdId));
      expect(changed.submitInput.newSession.workspaceRoot, '/manual');
      expect(changed.submitInput.newSession.workspaceId, isEmpty);
      await t.tap(find.text('Repo'));
      await t.pumpAndSettle();
      await t.tap(find.text('Repo'));
      await t.pumpAndSettle();
      expect(conn.catalogs.last.workspaceId, isEmpty);
      expect(t.widget<TextField>(path).controller!.text, isEmpty);
      await t.pumpWidget(const SizedBox());
    },
  );
}
