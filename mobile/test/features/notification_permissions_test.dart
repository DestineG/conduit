import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/settings/settings_page.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _Permissions extends NotificationService {
  int requests = 0;
  int settings = 0;
  bool granted = false;
  @override
  Future<String> permissionStatus() async => granted ? '已授权' : '未授权';
  @override
  Future<bool> requestPermission() async {
    requests++;
    return granted;
  }

  @override
  Future<void> openNotificationSettings() async {
    settings++;
  }
}

void main() {
  testWidgets(
    'default-on requests once and denial leaves a visible retry and settings path',
    (tester) async {
      SharedPreferences.setMockInitialValues({});
      final service = _Permissions();
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        notificationService: service,
      );
      await scope.prefs.load();
      await tester.pumpWidget(
        MaterialApp(
          home: SettingsPage(scope: scope, onOpenPairing: () {}),
        ),
      );
      await tester.pumpAndSettle();
      expect(scope.prefs.notificationsEnabled, isTrue);
      expect(service.requests, 1);
      await scope.prefs.load();
      await tester.pumpAndSettle();
      expect(service.requests, 1);
      expect(find.textContaining('未授权'), findsOneWidget);
      expect(find.textContaining('如未弹出'), findsOneWidget);
      await tester.ensureVisible(find.text('打开系统通知设置'));
      await tester.tap(find.text('打开系统通知设置'));
      expect(service.settings, 1);
      service.granted = true;
      await tester.tap(find.text('授予通知权限'));
      await tester.pumpAndSettle();
      expect(service.requests, 2);
      expect(find.textContaining('已授权'), findsOneWidget);
      expect(find.text('授予通知权限'), findsNothing);
      await tester.pumpWidget(const SizedBox.shrink());
      scope.dispose();
    },
  );
}
