import 'dart:async';

import 'package:conduit_mobile/app.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/intent/device_prefs.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/accounts/accounts_page.dart';
import 'package:conduit_mobile/features/controls/model_picker_sheet.dart';
import 'package:conduit_mobile/features/sessions/sessions_page.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const storageKey = 'conduit.pref.theme_mode.v1';
  setUp(() => SharedPreferences.setMockInitialValues({}));

  test('approval text meets WCAG AA on elevated and tinted surfaces', () {
    double contrast(Color a, Color b) {
      final x = a.computeLuminance() + .05;
      final y = b.computeLuminance() + .05;
      return x > y ? x / y : y / x;
    }

    for (final p in [ConduitPalette.light, ConduitPalette.dark]) {
      for (final bg in [
        p.surfaceElevated,
        Color.alphaBlend(p.roseSoft, p.surfaceElevated),
      ]) {
        for (final fg in [
          p.rose,
          p.textPrimary,
          p.textSecondary,
          p.textMuted,
        ]) {
          expect(
            contrast(fg, bg),
            greaterThanOrEqualTo(4.5),
            reason: '$fg on $bg',
          );
        }
        if (p.brightness == Brightness.light) {
          expect(contrast(p.rose, bg), greaterThanOrEqualTo(5.0));
        }
      }
    }
  });

  test('device defaults to dark and restores each saved mode', () async {
    final prefs = DevicePrefs();
    addTearDown(prefs.dispose);
    await prefs.load();
    expect(prefs.themeMode, ThemeMode.dark);
    for (final mode in ThemeMode.values) {
      await prefs.setThemeMode(mode);
      expect(
        (await SharedPreferences.getInstance()).getString(storageKey),
        mode.name,
      );
      final restored = DevicePrefs();
      addTearDown(restored.dispose);
      await restored.load();
      expect(restored.themeMode, mode);
    }
  });

  test(
    'startup reads a saved light choice before the remaining preferences',
    () async {
      SharedPreferences.setMockInitialValues({storageKey: 'light'});
      final prefs = DevicePrefs();
      addTearDown(prefs.dispose);
      await prefs.themeReady;
      expect(prefs.themeMode, ThemeMode.light);
      await prefs.load();
      expect(prefs.themeMode, ThemeMode.light);
    },
  );

  testWidgets(
    'settings changes preserve navigation and follow platform brightness',
    (tester) async {
      final scope = ConduitAppScope(store: InMemoryDeviceStore());
      addTearDown(scope.dispose);
      final platform = tester.platformDispatcher;
      addTearDown(platform.clearPlatformBrightnessTestValue);
      platform.platformBrightnessTestValue = Brightness.light;
      await tester.pumpWidget(ConduitApp(scope: scope));
      final sessions = find.byType(SessionsPage);
      final sessionState = tester.state(sessions);
      final nav = tester.state<NavigatorState>(find.byType(Navigator));
      expect(tester.element(sessions).palette, ConduitPalette.dark);
      await tester.tap(find.byIcon(Icons.settings_outlined));
      await tester.pumpAndSettle();
      final settings = find.byType(SettingsPage);
      for (final mode in [ThemeMode.light, ThemeMode.dark, ThemeMode.system]) {
        await tester.tap(find.byKey(Key('theme_mode_${mode.name}')));
        await tester.pump();
        final app = tester.widget<MaterialApp>(find.byType(MaterialApp));
        expect(app.themeMode, mode);
        expect(app.themeAnimationDuration, Duration.zero);
        final palette = mode == ThemeMode.dark
            ? ConduitPalette.dark
            : ConduitPalette.light;
        expect(tester.element(settings).palette, palette);
        expect(tester.state<NavigatorState>(find.byType(Navigator)), same(nav));
        await tester.tap(find.byKey(const Key('settings_accounts_tile')));
        await tester.pumpAndSettle();
        final accounts = tester.element(find.byType(AccountsPage));
        expect(accounts.palette, palette);
        unawaited(
          showModelPickerSheet(
            context: accounts,
            models: [
              ModelDescriptor(
                modelId: 'demo',
                displayName: 'Demo',
                available: true,
              ),
            ],
          ),
        );
        await tester.pumpAndSettle();
        expect(
          tester.element(find.byKey(const Key('model_option_demo'))).palette,
          palette,
        );
        nav.pop();
        await tester.pumpAndSettle();
        nav.pop();
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.layers_outlined));
        await tester.pumpAndSettle();
        expect(tester.state(sessions), same(sessionState));
        expect(tester.element(sessions).palette, palette);
        expect(tester.takeException(), isNull);
        await tester.tap(find.byIcon(Icons.settings_outlined));
        await tester.pumpAndSettle();
      }
      platform.platformBrightnessTestValue = Brightness.dark;
      await tester.pumpAndSettle();
      expect(tester.element(settings).palette, ConduitPalette.dark);
      await tester.pumpWidget(const SizedBox.shrink());
    },
  );
}
