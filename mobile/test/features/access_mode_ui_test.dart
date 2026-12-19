import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/pairing/pairing_page.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../core/transport_fixture.dart';

void main() {
  for (final dark in [true, false]) {
    testWidgets(
      'narrow access controls and verified transport badge dark=$dark',
      (tester) async {
        SharedPreferences.setMockInitialValues({});
        await tester.binding.setSurfaceSize(const Size(320, 680));
        addTearDown(() => tester.binding.setSurfaceSize(null));
        final store = InMemoryDeviceStore();
        await store.savePairedHost(paired);
        final scope = ConduitAppScope(
          store: store,
          connectionFactory: () => Trial(automatic: true),
          lanDiscoverer: ({timeout = Duration.zero}) async => [],
        );
        await scope.link.loadStoredState();
        Future<void> page(Widget home) async {
          await tester.pumpWidget(
            MaterialApp(
              theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
              home: home,
            ),
          );
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
        }

        Future<void> select(String label, AccessMode mode, String badge) async {
          expect(find.text('访问模式'), findsOneWidget);
          for (final text in ['自动', '仅局域网', '仅公网']) {
            expect(find.text(text), findsOneWidget);
          }
          expect(find.textContaining('公网中继 · 已同步'), findsOneWidget);
          await tester.tap(find.text(label));
          await tester.pumpAndSettle();
          expect(await store.loadAccessMode(), mode);
          expect(scope.link.accessMode, mode);
          (scope.link.activeConnection! as Trial).publishSnapshot();
          await tester.pump();
          await page(SessionsPage(scope: scope, onOpenPairing: () {}));
          expect(find.text(badge), findsOneWidget);
        }

        await page(SettingsPage(scope: scope, onOpenPairing: () {}));
        await select('仅公网', AccessMode.relayOnly, '云端中继');
        await page(PairingPage(scope: scope));
        await select('仅局域网', AccessMode.lanOnly, '局域网直连');
        await page(SettingsPage(scope: scope, onOpenPairing: () {}));
        await select('自动', AccessMode.auto, '局域网直连');
        await page(PairingPage(scope: scope));
        await tester.longPress(find.byKey(const Key('paired_host_card_desk')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('公网中继地址'));
        await tester.pumpAndSettle();
        final field = find.byKey(const Key('relay_url'));
        await tester.enterText(field, 'ws://bad/relay/client');
        await tester.tap(find.text('保存'));
        await tester.pumpAndSettle();
        expect(find.text('请输入 wss://域名/relay/client'), findsOneWidget);
        await tester.enterText(field, 'wss://Relay.Example/relay/client');
        await tester.tap(find.text('保存'));
        await tester.pumpAndSettle();
        final saved = (await store.loadPairedHosts()).single;
        expect(
          PairedHost.fromJson(saved.toJson()).relayUrl,
          'wss://relay.example/relay/client',
        );
        expect(find.textContaining('公网中继 · 手动设置'), findsOneWidget);
        expect(tester.takeException(), isNull);
        await tester.pumpWidget(const SizedBox.shrink());
        scope.dispose();
      },
    );
  }
}
