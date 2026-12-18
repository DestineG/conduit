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
}
