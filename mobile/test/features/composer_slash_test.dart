import 'dart:async';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/mirror/control_cache.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/session_detail/session_detail_page.dart';
import 'package:conduit_mobile/features/session_detail/widgets/composer_panel.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

ControlCatalog _sampleCatalog() {
  return ControlCatalog(
    revision: 'rev_1',
    slashCommands: [
      SlashCommand(
        name: 'goal',
        description: '持续推进直到目标完成',
        source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
        executionMode: SlashCommandExecutionMode
            .SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
        available: true,
      ),
      SlashCommand(
        name: 'swarm',
        description: '启动多代理协作',
        source: SlashCommandSource.SLASH_COMMAND_SOURCE_WORKSPACE_SKILL,
        executionMode: SlashCommandExecutionMode
            .SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
        available: true,
      ),
      SlashCommand(
        name: 'handoff',
        description: '保存会话上下文',
        source: SlashCommandSource.SLASH_COMMAND_SOURCE_USER_SKILL,
        executionMode: SlashCommandExecutionMode
            .SLASH_COMMAND_EXECUTION_MODE_PROMPT_PREFIX,
        available: true,
      ),
      SlashCommand(
        name: 'compact',
        description: '压缩上下文',
        source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
        executionMode: SlashCommandExecutionMode
            .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION,
        behavior: SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND,
        available: true,
      ),
    ],
  );
}

void main() {
  group('detectActiveSlashToken', () {
    test('detects slash tokens at start, mid-line, after newline, and after CJK/punctuation', () {
      expect(
        detectActiveSlashToken('/', const TextSelection.collapsed(offset: 1)),
        equals(const ActiveSlashToken(start: 0, end: 1, query: '')),
      );
      expect(
        detectActiveSlashToken('／Go', const TextSelection.collapsed(offset: 3)),
        equals(const ActiveSlashToken(start: 0, end: 3, query: 'go')),
      );
      expect(
        detectActiveSlashToken(
          '继续做 /go',
          const TextSelection.collapsed(offset: 7),
        ),
        equals(const ActiveSlashToken(start: 4, end: 7, query: 'go')),
      );
      expect(
        detectActiveSlashToken(
          '第一行\n/sw',
          const TextSelection.collapsed(offset: 7),
        ),
        equals(const ActiveSlashToken(start: 4, end: 7, query: 'sw')),
      );
      expect(
        detectActiveSlashToken(
          '做吧/goal',
          const TextSelection.collapsed(offset: 7),
        ),
        equals(const ActiveSlashToken(start: 2, end: 7, query: 'goal')),
      );
      expect(
        detectActiveSlashToken(
          '（/hand',
          const TextSelection.collapsed(offset: 6),
        ),
        equals(const ActiveSlashToken(start: 1, end: 6, query: 'hand')),
      );
      expect(
        detectActiveSlashToken(
          '先做 /go 再说',
          const TextSelection.collapsed(offset: 6),
        ),
        equals(const ActiveSlashToken(start: 3, end: 6, query: 'go')),
      );
    });

    test('ignores paths, URLs, and non-collapsed selections', () {
      const blocked = <String>[
        'https://',
        'https://a.com/plan',
        'file:///C:/plan',
        '/usr/bin',
        'D:/path',
        './plan',
        '~/plan',
        'a/b',
        'foo-/bar',
        '/goal ',
      ];
      for (final sample in blocked) {
        expect(
          detectActiveSlashToken(
            sample,
            TextSelection.collapsed(offset: sample.length),
          ),
          isNull,
          reason: 'Should not trigger on "$sample"',
        );
      }
      expect(
        detectActiveSlashToken(
          '/goal',
          const TextSelection(baseOffset: 0, extentOffset: 5),
        ),
        isNull,
      );
    });
  });

  group('SessionComposerPanel slash autocomplete', () {
    testWidgets(
      'triggers mid-sentence, shows source tags, and replaces only active token',
      (WidgetTester tester) async {
        final scope = ConduitAppScope(
          store: InMemoryDeviceStore(),
          lanDiscoverer: ({
            Duration timeout = const Duration(milliseconds: 500),
          }) async => const [],
        );
        final mirror = scope.sessions.mirrorFor('s_mid');
        mirror.applyDetail(
          SessionDetail(
            row: SessionRow(
              sessionId: 's_mid',
              agentId: 'agy',
              phase: SessionPhase.SESSION_PHASE_IDLE,
            ),
          ),
        );
        final ctrl = TextEditingController();
        final focus = FocusNode();

        await tester.pumpWidget(
          MaterialApp(
            theme: ConduitTheme.dark(),
            home: Scaffold(
              body: SessionComposerPanel(
                scope: scope,
                sessionId: 's_mid',
                mirror: mirror,
                catalog: _sampleCatalog(),
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ),
          ),
        );

        // Type mid-sentence slash token with suffix after cursor
        ctrl.value = const TextEditingValue(
          text: '继续做 /sw 再验证',
          selection: TextSelection.collapsed(offset: 7),
        );
        await tester.pump();

        expect(find.byKey(const Key('slash_command_overlay')), findsOneWidget);
        expect(find.byKey(const Key('slash_cmd_swarm')), findsOneWidget);
        expect(find.text('工作区技能'), findsOneWidget);

        await tester.tap(find.byKey(const Key('slash_cmd_swarm')));
        await tester.pump();

        expect(ctrl.text, equals('继续做 /swarm  再验证'));
        expect(
          ctrl.selection,
          equals(const TextSelection.collapsed(offset: 11)),
        );
        expect(find.byKey(const Key('slash_command_overlay')), findsNothing);

        // Mid-sentence IMMEDIATE_SEND control action degrades to inline insert (does not clear draft)
        ctrl.value = const TextEditingValue(
          text: '先整理 /comp',
          selection: TextSelection.collapsed(offset: 9),
        );
        await tester.pump();
        expect(find.byKey(const Key('slash_cmd_compact')), findsOneWidget);
        await tester.tap(find.byKey(const Key('slash_cmd_compact')));
        await tester.pump();
        expect(ctrl.text, equals('先整理 /compact '));

        // Dismiss button closes dropdown
        ctrl.value = const TextEditingValue(
          text: '/',
          selection: TextSelection.collapsed(offset: 1),
        );
        await tester.pump();
        expect(find.byKey(const Key('slash_command_overlay')), findsOneWidget);
        await tester.tap(find.byKey(const Key('slash_command_dismiss_button')));
        await tester.pump();
        expect(find.byKey(const Key('slash_command_overlay')), findsNothing);

        await tester.pumpWidget(const SizedBox.shrink());
        ctrl.dispose();
        focus.dispose();
        scope.dispose();
      },
    );

    testWidgets(
      'shows loading bar and invokes onEnsureCatalog when catalog is null',
      (WidgetTester tester) async {
        final scope = ConduitAppScope(
          store: InMemoryDeviceStore(),
          lanDiscoverer: ({
            Duration timeout = const Duration(milliseconds: 500),
          }) async => const [],
        );
        final mirror = scope.sessions.mirrorFor('s_null_cat');
        final ctrl = TextEditingController();
        final focus = FocusNode();
        var ensureCalls = 0;

        await tester.pumpWidget(
          MaterialApp(
            theme: ConduitTheme.dark(),
            home: Scaffold(
              body: SessionComposerPanel(
                scope: scope,
                sessionId: 's_null_cat',
                mirror: mirror,
                catalog: null,
                promptController: ctrl,
                promptFocusNode: focus,
                onEnsureCatalog: () => ensureCalls++,
              ),
            ),
          ),
        );

        ctrl.value = const TextEditingValue(
          text: '/',
          selection: TextSelection.collapsed(offset: 1),
        );
        await tester.pump();

        expect(ensureCalls, equals(1));
        expect(find.byKey(const Key('slash_command_loading')), findsOneWidget);
        expect(find.text('加载命令中...'), findsOneWidget);

        await tester.pumpWidget(const SizedBox.shrink());
        ctrl.dispose();
        focus.dispose();
        scope.dispose();
      },
    );

    testWidgets(
      'Android soft keyboard newline selects first candidate outside IME composing',
      (WidgetTester tester) async {
        final scope = ConduitAppScope(
          store: InMemoryDeviceStore(),
          lanDiscoverer: ({
            Duration timeout = const Duration(milliseconds: 500),
          }) async => const [],
        );
        final mirror = scope.sessions.mirrorFor('s_ime');
        final ctrl = TextEditingController();
        final focus = FocusNode();

        await tester.pumpWidget(
          MaterialApp(
            theme: ConduitTheme.dark(),
            home: Scaffold(
              body: SessionComposerPanel(
                scope: scope,
                sessionId: 's_ime',
                mirror: mirror,
                catalog: _sampleCatalog(),
                promptController: ctrl,
                promptFocusNode: focus,
              ),
            ),
          ),
        );

        // Step 1: type active slash token
        ctrl.value = const TextEditingValue(
          text: '做吧 /go',
          selection: TextSelection.collapsed(offset: 6),
        );
        await tester.pump();
        expect(find.byKey(const Key('slash_cmd_goal')), findsOneWidget);

        // Step 2: soft keyboard inserts `\n` at cursor (not composing) -> selects `/goal `
        ctrl.value = const TextEditingValue(
          text: '做吧 /go\n',
          selection: TextSelection.collapsed(offset: 7),
        );
        await tester.pump();
        expect(ctrl.text, equals('做吧 /goal '));
        expect(
          ctrl.selection,
          equals(const TextSelection.collapsed(offset: 9)),
        );

        // Step 3: while IME composing, inserting `\n` does NOT hijack selection
        ctrl.value = const TextEditingValue(
          text: '继续 /go',
          selection: TextSelection.collapsed(offset: 6),
        );
        await tester.pump();
        ctrl.value = const TextEditingValue(
          text: '继续 /go\n',
          selection: TextSelection.collapsed(offset: 7),
          composing: TextRange(start: 3, end: 6),
        );
        await tester.pump();
        expect(ctrl.text, equals('继续 /go\n'));

        await tester.pumpWidget(const SizedBox.shrink());
        ctrl.dispose();
        focus.dispose();
        scope.dispose();
      },
    );
  });

  group(
    'ControlCache fallback, dedup, cooldown, and ResyncRequired reload',
    () {
      test(
        'session-owned cachedCatalogWithFallback and validSlashCommandsFor',
        () {
          final cache = ControlCache(connectionGetter: () => null);
          final catAgent = ControlCatalog(
            revision: 'agent_rev',
            slashCommands: [
              SlashCommand(
                name: 'goal',
                available: true,
                source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
              ),
            ],
          );
          final catSession = ControlCatalog(
            revision: 'sess_rev',
            slashCommands: [
              SlashCommand(
                name: 'swarm',
                available: true,
                source: SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN,
              ),
            ],
          );
          final catExact = ControlCatalog(
            revision: 'exact_rev',
            slashCommands: [SlashCommand(name: 'handoff', available: true)],
          );

          cache.debugPutCatalog('agy', catAgent, sessionId: 's_other');
          expect(
            cache
                .cachedCatalogWithFallback(
                  'agy',
                  sessionId: 's1',
                  workspaceId: 'ws2',
                )
                ?.revision,
            isNull,
          );
          expect(
            cache.validSlashCommandsFor(
              'agy',
              sessionId: 's1',
              workspaceId: 'ws2',
            ),
            isEmpty,
          );

          cache.debugPutCatalog(
            'agy',
            catSession,
            sessionId: 's1',
            workspaceId: '',
          );
          expect(
            cache
                .cachedCatalogWithFallback(
                  'agy',
                  sessionId: 's1',
                  workspaceId: 'ws2',
                )
                ?.slashCommands
                .single
                .name,
            equals('swarm'),
          );

          // Level 1 exact match
          cache.debugPutCatalog(
            'agy',
            catExact,
            sessionId: 's1',
            workspaceId: 'ws2',
          );
          expect(
            cache
                .cachedCatalogWithFallback(
                  'agy',
                  sessionId: 's1',
                  workspaceId: 'ws2',
                )
                ?.revision,
            equals('exact_rev'),
          );
          cache.dispose();
        },
      );

      test(
        'pre-create catalogs are isolated by host, revision and workspace',
        () {
          var host = 'h', rev = 1;
          final cache = ControlCache(
            connectionGetter: () => null,
            ownerFor: (id, sid) => (host, rev),
          );
          cache.debugPutCatalog(
            'a',
            ControlCatalog(revision: 'one'),
            workspaceId: 'w',
          );
          expect(cache.cachedCatalog('a', workspaceId: 'w')?.revision, 'one');
          expect(cache.cachedCatalog('a', workspaceId: 'x'), isNull);
          rev++;
          expect(cache.cachedCatalog('a', workspaceId: 'w'), isNull);
          rev--;
          host = 'other';
          expect(cache.cachedCatalog('a', workspaceId: 'w'), isNull);
          cache.dispose();
        },
      );
      test(
        'deduplicates in-flight requests and enforces 3s failure cooldown',
        () async {
          var now = DateTime(2026, 12, 14, 12, 0, 0);
          final conn = _FakeCatalogConnection();
          final cache = ControlCache(
            connectionGetter: () => conn,
            now: () => now,
          );

          // Concurrent dedup
          final completer = Completer<CommandResult>();
          conn.nextHandler = (_) => completer.future;
          final f1 = cache.getControlCatalog('agy', sessionId: 's1');
          final f2 = cache.getControlCatalog('agy', sessionId: 's1');
          expect(conn.catalogCalls, equals(1));
          completer.complete(
            CommandResult(
              getControlCatalog: GetControlCatalogResponse(
                catalog: _sampleCatalog(),
              ),
            ),
          );
          final results = await Future.wait([f1, f2]);
          expect(results[0]?.revision, equals('rev_1'));
          expect(results[1]?.revision, equals('rev_1'));

          // Failure cooldown (3s)
          cache.clear();
          conn.nextHandler = (_) =>
              Future<CommandResult>.error(StateError('boom'));
          final failed1 = await cache.getControlCatalog('agy', sessionId: 's1');
          expect(failed1, isNull);
          expect(conn.catalogCalls, equals(2));

          // Within 3s -> suppressed
          now = now.add(const Duration(seconds: 2));
          final suppressed = await cache.getControlCatalog(
            'agy',
            sessionId: 's1',
          );
          expect(suppressed, isNull);
          expect(conn.catalogCalls, equals(2));

          // After 3s -> allowed and succeeds
          now = now.add(const Duration(seconds: 2));
          conn.nextHandler = (_) async => CommandResult(
            getControlCatalog: GetControlCatalogResponse(
              catalog: _sampleCatalog(),
            ),
          );
          final recovered = await cache.getControlCatalog(
            'agy',
            sessionId: 's1',
          );
          expect(recovered?.revision, equals('rev_1'));
          expect(conn.catalogCalls, equals(3));

          cache.dispose();
        },
      );

      testWidgets(
        'SessionDetailPage auto-reloads catalog after ControlCache.clear() (ResyncRequired)',
        (WidgetTester tester) async {
          final fakeConn = _FakeCatalogConnection();
          final scope = ConduitAppScope(
            store: InMemoryDeviceStore(),
            lanDiscoverer: ({
              Duration timeout = const Duration(milliseconds: 500),
            }) async => const [],
          );
          scope.link.debugSetConnectionState(
            status: ConnectionStatus.connected,
            connection: fakeConn,
          );
          final mirror = scope.sessions.mirrorFor('s_resync');
          mirror.applyDetail(
            SessionDetail(
              row: SessionRow(
                sessionId: 's_resync',
                agentId: 'agy',
                workspaceId: 'ws1',
                phase: SessionPhase.SESSION_PHASE_IDLE,
              ),
            ),
          );

          await tester.pumpWidget(
            MaterialApp(
              theme: ConduitTheme.dark(),
              home: SessionDetailPage(scope: scope, sessionId: 's_resync'),
            ),
          );
          await tester.pumpAndSettle();

          expect(fakeConn.catalogCalls, greaterThanOrEqualTo(1));
          final callsBeforeClear = fakeConn.catalogCalls;
          expect(
            scope.controls.cachedCatalog(
              'agy',
              sessionId: 's_resync',
              workspaceId: 'ws1',
            ),
            isNotNull,
          );

          // Simulate ResyncRequired wiping ControlCache while user stays on SessionDetailPage
          scope.controls.clear();
          await tester.pumpAndSettle();

          expect(fakeConn.catalogCalls, greaterThan(callsBeforeClear));
          expect(
            scope.controls.cachedCatalog(
              'agy',
              sessionId: 's_resync',
              workspaceId: 'ws1',
            ),
            isNotNull,
          );

          await tester.pumpWidget(const SizedBox.shrink());
          scope.dispose();
        },
      );
    },
  );
}

class _FakeCatalogConnection extends ConduitConnection {
  _FakeCatalogConnection();

  int catalogCalls = 0;
  Future<CommandResult> Function(Command cmd)? nextHandler;

  @override
  bool get isConnected => true;

  @override
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 20),
    String fallbackError = '操作失败',
  }) async {
    if (command.hasGetControlCatalog()) {
      catalogCalls++;
      if (nextHandler != null) return nextHandler!(command);
      return CommandResult(
        getControlCatalog: GetControlCatalogResponse(catalog: _sampleCatalog()),
      );
    }
    return CommandResult();
  }
}
