import 'package:fixnum/fixnum.dart';
import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/features/session_detail/widgets/composer_panel.dart';
import 'package:conduit_mobile/features/session_detail/widgets/timeline/timeline_item_view.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/accounts/accounts_page.dart';
import 'package:conduit_mobile/features/usage/usage_stats_view.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';

void main() {
  for (final size in [
    const Size(320, 480),
    const Size(480, 320),
    const Size(412, 915),
    const Size(915, 412),
  ]) {
    for (final dark in [true, false]) {
      testWidgets('single slot and history $size dark=$dark', (t) async {
        await t.binding.setSurfaceSize(size);
        addTearDown(() => t.binding.setSurfaceSize(null));
        final scope = ConduitAppScope(
          store: InMemoryDeviceStore(),
          lanDiscoverer: ({Duration timeout = Duration.zero}) async => [],
        );
        addTearDown(scope.dispose);
        scope.agents.applySnapshot([AgentRow(agentId: 'antigravity')]);
        scope.accounts.applySnapshot([
          AccountRow(
            agentId: 'antigravity',
            accountId: 'host',
            stale: true,
            asOfMs: Int64(DateTime.now().millisecondsSinceEpoch),
            label: '桌面端账号',
            identityHint: 'test@example.com',
            kind: AccountKind.ACCOUNT_KIND_HOST_MANAGED,
            quotaWindows: [
              for (final id in ['5h', '7d'])
                QuotaWindow(
                  windowId: id,
                  hasOfficialQuota: true,
                  source: QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA,
                  remainingPercent: 72,
                ),
            ],
          ),
        ]);
        await t.pumpWidget(
          MaterialApp(
            theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
            home: AccountsPage(scope: scope),
          ),
        );
        expect(find.text('快照已过期 · 刚刚更新'), findsOneWidget);
        expect(find.text('Antigravity'), findsOneWidget);
        for (final s in ['1 个账号', '默认账号', '桌面端账号']) {
          expect(find.text(s), findsNothing);
        }
        await t.ensureVisible(find.text('查看用量 →'));
        await t.pumpAndSettle();
        await t.tap(find.text('查看用量 →'));
        await t.pumpAndSettle();
        expect(
          t
              .widget<UsageStatsView>(find.byType(UsageStatsView))
              .initialAgentFilter,
          'antigravity',
        );
        expect(t.takeException(), isNull);
      });
    }
  }
  testWidgets('settings has one hub', (t) async {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({Duration timeout = Duration.zero}) async => [],
    );
    addTearDown(scope.dispose);
    await t.pumpWidget(
      MaterialApp(
        theme: ConduitTheme.light(),
        home: SettingsPage(scope: scope, onOpenPairing: () {}),
      ),
    );
    expect(find.text('算力与用量'), findsOneWidget);
    expect(find.text('用量统计'), findsNothing);
  });

  test('lock screen hides mail and diagnostics', () {
    expect(lockScreenText('Hi a+b@relay.example.org', 'safe'), 'Hi [邮箱已隐藏]');
    for (final value in [
      'StateError: secret',
      'Exception: a@b.com',
      'oops\n#0 foo.dart:12',
      r'HTTP 401 at C:\Users\example\secret\token.json',
      r'C:\Users\example\secret\token.json',
      'failed at /home/example/secret',
      'https://relay.example.org/private',
      '503 Service Unavailable',
    ]) {
      expect(lockScreenText(value, 'safe'), 'safe');
    }
  });
  for (final (mode, notice, disclosure) in [
    (
      AccountSwitchMode.ACCOUNT_SWITCH_MODE_PORT,
      '已迁移记录，下一轮验证（不兼容时将自动新建线程）',
      '将尝试把会话记录复制到目标配置并在下一轮验证，不兼容时会自动降级为新建线程',
    ),
    (
      AccountSwitchMode.ACCOUNT_SWITCH_MODE_REBIND,
      '已在新线程继续，可能需要补充背景',
      '将在目标配置新建线程继续，可能需要手动补充上下文背景',
    ),
    (AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOT, '已热切换配置', '将热切换配置'),
  ]) {
    testWidgets('switch history and quota shortcut $mode', (t) async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({Duration timeout = Duration.zero}) async => [],
      );
      addTearDown(scope.dispose);
      scope.accounts.applySnapshot([
        AccountRow(
          accountId: 'b',
          agentId: 'codex',
          label: 'Work',
          switchMode: mode,
        ),
      ]);
      final mirror = scope.sessions.mirrorFor('s');
      mirror.applyDetail(
        SessionDetail(
          row: SessionRow(
            sessionId: 's',
            agentId: 'codex',
            actionMask: SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value,
          ),
          accountSwitchSuggestion: AccountSwitchSuggestion(
            targetAccountId: 'b',
            summary: 'quota',
          ),
        ),
      );
      final ctrl = TextEditingController();
      final focus = FocusNode();
      addTearDown(ctrl.dispose);
      addTearDown(focus.dispose);
      await t.pumpWidget(
        MaterialApp(
          theme: ConduitTheme.light(),
          home: Scaffold(
            body: Column(
              children: [
                AccountSwitchedDivider(
                  info: AccountSwitchedInfo(
                    mode: mode,
                    fromLabel: '默认账号',
                    toLabel: '桌面端账号',
                  ),
                ),
                SessionComposerPanel(
                  scope: scope,
                  sessionId: 's',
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
      expect(find.text('本机登录 → 本机登录 · $notice'), findsOneWidget);
      await t.tap(find.byKey(const Key('quota_recovery_switch_button')));
      await t.pump(const Duration(milliseconds: 300));
      expect(find.text(disclosure), findsOneWidget);
      expect(find.text('本轮结束后切换'), findsOneWidget);
      await t.tap(find.text('取消'));
      await t.pumpAndSettle();
      expect(find.byType(AlertDialog), findsNothing);
    });
  }
}
