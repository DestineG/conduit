import 'dart:typed_data';

import 'package:conduit_mobile/core/intent/device_prefs.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/features/controls/permission_settings_sheet.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('stable notification states accept older platform replies', () {
    for (final entry in {
      'granted': NotificationPermissionState.granted,
      '已授权': NotificationPermissionState.granted,
      'denied': NotificationPermissionState.denied,
      '未授权': NotificationPermissionState.denied,
      'channels_disabled': NotificationPermissionState.channelsDisabled,
      '部分通知渠道已关闭': NotificationPermissionState.channelsDisabled,
      'future': NotificationPermissionState.unknown,
    }.entries) {
      expect(NotificationPermissionState.parse(entry.key), entry.value);
    }
  });

  for (final key in ['approval_policy', 'sandbox_mode']) {
    test('$key respects inherited and unknown desktop defaults', () {
      final desc = SettingDescriptor(
        key: key,
        options: [
          SettingOption(value: 'fixed'),
          SettingOption(value: '', label: '继承桌面默认'),
        ],
      );
      expect(selectedSettingOption(desc, [])?.value, '');
      desc.defaultValue = 'unknown';
      expect(selectedSettingOption(desc, []), isNull);
      desc.defaultValue = 'fixed';
      expect(selectedSettingOption(desc, [])?.value, 'fixed');
      expect(
        selectedSettingOption(desc, [SettingValue(key: key, value: '')])?.value,
        '',
      );
    });
  }

  DiscoveredHost beacon(String id, bool active) => DiscoveredHost(
    version: 1,
    hostId: id,
    displayName: id,
    wsPort: 29100,
    lanIp: '192.168.1.10',
    ed25519Fingerprint: 'abcd',
    pairingActive: active,
    seenAt: DateTime(2026),
  );

  test(
    'PIN alone requires selection when multiple hosts are visible',
    () async {
      final link = LinkStore(
        store: InMemoryDeviceStore(),
        lanDiscoverer: ({timeout = Duration.zero}) async => [
          beacon('a', true),
          beacon('b', false),
        ],
        pinTicketFetcher: (_, _) async => fail('must not send the PIN'),
      );
      addTearDown(link.dispose);
      await expectLater(
        link.pairWithUniversalInput('123456'),
        throwsA(
          isA<ConduitRpcException>().having(
            (e) => e.isConflict,
            'conflict',
            true,
          ),
        ),
      );
    },
  );

  test('manual pairing prefers explicit, probed, saved for this IP, then default port', () async {
    final store = InMemoryDeviceStore();
    final host = PairedHost(
      hostId: 'a',
      hostEd25519Pub: Uint8List(32),
      displayName: 'desktop',
      pairedAtMs: 1,
      endpoints: [],
      preferredUrl: 'ws://192.168.1.10:29101/ws',
    );
    await store.savePairedHost(host);
    expect(LinkStore.extractLastPrivateEndpoint(host)?.port, 29101);
    var probe = true;
    final ports = <int>[];
    final fingerprints = <String>[];
    final link = LinkStore(
      store: store,
      hostProber: (ip, {timeout = Duration.zero, port = 0}) async =>
          probe ? beacon('a', true) : null,
      pinTicketFetcher: (target, pin) async {
        ports.add(target.wsPort);
        fingerprints.add(target.ed25519Fingerprint);
        throw StateError('captured');
      },
    );
    addTearDown(link.dispose);
    await link.loadStoredState();
    for (final ip in [
      '192.168.1.10:18420',
      '192.168.1.10:29100',
      '192.168.1.10',
      '192.168.1.10',
      '192.168.1.11',
    ]) {
      await expectLater(
        link.pairWithUniversalInput('$ip 123456'),
        throwsStateError,
      );
      if (ports.length == 3) probe = false;
    }
    expect(ports, [18420, 29100, 29100, 29101, 18420]);
    expect(fingerprints, ['', 'abcd', 'abcd', '', '']);
  });
}
