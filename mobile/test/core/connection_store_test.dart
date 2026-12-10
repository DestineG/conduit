import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/short_code.dart';
import 'package:conduit_mobile/core/platform/keep_alive_service.dart';
import 'package:conduit_mobile/core/state/connection_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/core/transport/lan_discovery.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/session.pb.dart';
import 'package:flutter_test/flutter_test.dart';

class _FakeKeepAliveService extends KeepAliveService {
  bool? lastEnabled;
  String? lastHostName;
  int calls = 0;

  @override
  Future<bool> setEnabled({required bool enabled, String hostName = ''}) async {
    calls++;
    lastEnabled = enabled;
    lastHostName = hostName;
    return true;
  }
}

void main() {
  test('ShortCodeCodec aligns bit-for-bit with Go vector & UniversalPairInput', () {
    final code = ShortCodeCodec.encode('172.27.0.80', 18420, '482915');
    expect(code, equals('8B018-7BSHP'));
    final decoded = ShortCodeCodec.decode(code);
    expect(decoded.ip, equals('172.27.0.80'));
    expect(decoded.port, equals(18420));
    expect(decoded.pin, equals('482915'));

    final parsed = UniversalPairInput.parse('8b018-7bshp');
    expect(parsed.kind, equals(UniversalPairKind.shortCode));
    expect(parsed.ip, equals('172.27.0.80'));
    expect(parsed.pin, equals('482915'));
  });

  test('DiscoveredHost.tryParseJson prefers UDP sourceAddress and rejects bad JSON', () {
    final ok = DiscoveredHost.tryParseJson(
      '{"v":2,"host_id":"host_1","display_name":"MyPC","ws_port":18420,"lan_ip":"10.0.0.1","ed25519_fingerprint":"abcdef1234567890","pairing_active":true}',
      sourceAddress: '192.168.1.42',
    );
    expect(ok, isNotNull);
    expect(ok!.lanIp, equals('192.168.1.42'));
    expect(DiscoveredHost.tryParseJson('not-json', sourceAddress: '1.2.3.4'), isNull);
  });

  test('ConnectionStore tracks server_now_ms clock skew, Tier 3 /24 cooldown, and KeepAlive sync', () async {
    final store = InMemoryDeviceStore();
    final keepAlive = _FakeKeepAliveService();
    var tier3Calls = 0;

    final connStore = ConnectionStore(
      store: store,
      keepAliveService: keepAlive,
      connector: (_) async => throw StateError('offline'),
      lanDiscoverer: ({Duration timeout = const Duration(milliseconds: 500), int port = 18421}) async =>
          const [],
      subnet24Discoverer: ({
        required String lastKnownIp,
        required String targetHostId,
        String expectedFingerprint = '',
        int port = 18421,
      }) async {
        tier3Calls++;
        return null;
      },
    );

    // Server clock skew compensation
    final localNow = DateTime.now().millisecondsSinceEpoch;
    connStore.updateServerTime(localNow + 5000);
    expect(connStore.clockSkewMs, inInclusiveRange(4800, 5200));
    expect(connStore.nowServerMs(), greaterThanOrEqualTo(localNow + 4800));

    final host = PairedHost(
      hostId: 'host_abcdef1234567890',
      displayName: 'DevBox',
      hostEd25519Pub: Uint8List(32),
      endpoints: [
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_LAN,
          url: 'ws://192.168.10.20:18420/ws',
          priority: 1,
        ),
      ],
      pairedAtMs: localNow,
    );
    await store.savePairedHost(host);
    await store.saveActiveHostId(host.hostId);
    await connStore.loadStoredState();

    // KeepAlive syncs cleanly with active host
    await connStore.syncKeepAlive(true);
    expect(keepAlive.lastEnabled, isTrue);
    expect(keepAlive.lastHostName, equals('DevBox'));
    await connStore.syncKeepAlive(false);
    expect(keepAlive.lastEnabled, isFalse);

    // Tier 3 /24 self-healing triggers once and honors 60s cooldown on immediate retry
    await connStore.connectToHost(host, allowImmediateTier3: true);
    expect(tier3Calls, equals(1));
    await connStore.connectToHost(host, allowImmediateTier3: false);
    expect(tier3Calls, equals(1));

    connStore.dispose();
  });
}
