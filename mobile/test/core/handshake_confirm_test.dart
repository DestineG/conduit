import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/crypto/pairing_uri.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

import 'handshake_gateway.dart';

void main() {
  for (final body in ['', '<html>proxy</html>', '{invalid']) {
    test(
      'manual PIN uses UDP 18421 and handles HTTP 502 body "$body"',
      () async {
        final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
        addTearDown(() => server.close(force: true));
        server.listen((request) async {
          await request.drain<void>();
          request.response.statusCode = 502;
          request.response.write(body);
          await request.response.close();
        });
        int? probePort;
        final link = LinkStore(
          store: InMemoryDeviceStore(),
          hostProber: (ip, {timeout = Duration.zero, port = 0}) async {
            probePort = port;
            return null;
          },
        );
        addTearDown(link.dispose);
        await expectLater(
          link.pairWithManualIpAndPin(
            ip: '127.0.0.1',
            port: server.port,
            pin: '123456',
          ),
          throwsA(
            isA<ConduitRpcException>().having(
              (e) => e.message,
              'message',
              contains('HTTP 502'),
            ),
          ),
        );
        expect(probePort, 18421);
      },
    );
  }

  test('LAN v1 beacon, PIN POST and default WebSocket subprotocol negotiate end to end', () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final host = await InMemoryDeviceStore(initialSeed: Uint8List(32)..[0] = 7)
        .loadOrCreateIdentity();
    final gateway = TestGateway(host, Scenario.pair);
    final link = LinkStore(store: InMemoryDeviceStore());
    addTearDown(() async {
      await link.disconnect();
      link.dispose();
      await server.close(force: true);
      unawaited(gateway.frames.close());
    });
    final beacon = {
      'v': 1,
      'host_id': host.deviceId,
      'display_name': 'Desk',
      'ws_port': server.port,
      'pairing_active': true,
      'ed25519_fingerprint': ConduitCrypto.bytesToHex(host.publicKeyBytes)
          .substring(0, 16),
    };
    expect(LanDiscoveryClient.defaultPort, 18421);
    expect(
      DiscoveredHost.tryParseJson(
        jsonEncode({...beacon, 'v': 2}),
        sourceAddress: '127.0.0.1',
      ),
      isNull,
    );
    final target = DiscoveredHost.tryParseJson(
      jsonEncode(beacon),
      sourceAddress: '127.0.0.1',
    )!;
    expect(target.pairingActive, true);
    expect(target.displayName, 'Desk');
    final ticket = PairingUriCodec.encode(
      PairingTicket(
        hostId: host.deviceId,
        hostEd25519Pub: host.publicKeyBytes,
        pairingSecret: Uint8List(32),
        endpoints: [
          HostEndpoint(url: target.wsUrl, kind: EndpointKind.ENDPOINT_KIND_LAN),
        ],
      ),
    );
    server.listen((request) async {
      if (request.method == 'POST') {
        expect(request.uri.path, '/api/v1/pair/pin');
        expect(jsonDecode(await utf8.decoder.bind(request).join()), {
          'pin': '123456',
        });
        request.response.write(jsonEncode({'pair_uri': ticket}));
        await request.response.close();
        return;
      }
      expect(request.uri.path, '/ws');
      final socket = await WebSocketTransformer.upgrade(
        request,
        protocolSelector: (offered) {
          expect(offered, ['conduit.confirm.v1']);
          return offered.first;
        },
      );
      gateway.stream.listen(socket.add);
      socket.listen(gateway.sink.add);
    });
    final paired = await link.pairWithPin(target: target, pin: '123456');
    expect(link.isConnected, true);
    expect(paired.endpoints.single.url, 'wss://trusted/ws');
  });

  for (final scenario in Scenario.values) {
    test('back-to-back handshake: ${scenario.name}', () async {
      final store = InMemoryDeviceStore(initialSeed: Uint8List(32));
      final identity = await store.loadOrCreateIdentity();
      final host = await InMemoryDeviceStore(
        initialSeed: Uint8List(32)..[0] = 42,
      ).loadOrCreateIdentity();
      final gateway = TestGateway(host, scenario);
      final endpoints = [
        HostEndpoint(
          url: scenario == Scenario.relay
              ? 'wss://example.org/relay/client'
              : 'wss://example.org/ws',
          kind: scenario == Scenario.relay
              ? EndpointKind.ENDPOINT_KIND_RELAY
              : EndpointKind.ENDPOINT_KIND_LAN,
        ),
      ];
      final paired = PairedHost(
        hostId: host.deviceId,
        hostEd25519Pub: host.publicKeyBytes,
        displayName: 'host',
        pairedAtMs: 1,
        endpoints: endpoints,
      );
      await store.savePairedHost(paired);
      final link = LinkStore(store: store, connector: (_) async => gateway);
      addTearDown(() async {
        link.dispose();
        unawaited(gateway.frames.close());
      });
      await link.loadStoredState();
      if (scenario == Scenario.relay) {
        gateway.frames.add(
          jsonEncode({
            'v': 1,
            'type': 'challenge',
            'domain': 'example.org',
            'path': '/relay/client',
            'nonce': base64Url.encode(Uint8List(32)).replaceAll('=', ''),
            'ts_ms': 1,
            'exp_ms': 2,
          }),
        );
      }
      if (scenario == Scenario.legacy) {
        // Standalone legacy support cannot win a confirmed endpoint race.
        final standalone = ConduitConnection(connector: (_) async => gateway);
        addTearDown(standalone.dispose);
        final legacy = await standalone.connectPaired(
          host: paired,
          identity: identity,
        );
        expect(legacy.bootId, isEmpty);
        expect(legacy.hostInfo.endpoints, isEmpty);
        return;
      }
      HandshakeResult? result;
      link.onConnectedCallback = (_, r) => result = r;
      if (scenario == Scenario.pair) {
        await link.pairWithUri(
          PairingUriCodec.encode(
            PairingTicket(
              hostId: host.deviceId,
              hostEd25519Pub: host.publicKeyBytes,
              endpoints: endpoints,
              pairingSecret: Uint8List(32),
            ),
          ),
        );
      } else {
        await link.connectToHost(paired);
      }
      final saved = (await store.loadPairedHosts()).single;
      expect(saved.hostId, host.deviceId);
      expect((await store.loadOrCreateIdentity()).deviceId, identity.deviceId);
      expect(link.lastHostRev, Int64.ZERO);
      if (scenario == Scenario.success ||
          scenario == Scenario.pair ||
          scenario == Scenario.relay) {
        expect(result?.activeEndpointKind, endpoints.single.kind);
        if (scenario == Scenario.relay) expect(saved.preferredUrl, isNull);
        expect(result?.bootId, 'a1b2');
        expect(result?.hostEpoch, 'epoch');
        expect(result?.currentHostRev, 99);
        expect(saved.endpoints.single.url, 'wss://trusted/ws');
        expect(link.activeConnection?.isConnected, true);
      } else {
        expect(result, isNull);
        expect(link.errorCode, ErrorCode.ERROR_CODE_UPGRADE_REQUIRED);
        expect(saved.endpoints.single.url, endpoints.single.url);
      }
    });
  }
  test('a gap or a replay cannot advance the authenticated counter', () async {
    final key = Uint8List(32);
    final cipher = FrameCipher(
      keys: SessionKeys(c2sKey: key, s2cKey: key),
      hostId: 'h',
      deviceId: 'd',
    );
    Future<Uint8List> receive(int counter) async =>
        cipher.decryptServerToClient(
          frameKeyEpoch: 1,
          counter: Int64(counter),
          ciphertext: await ConduitCrypto.sealFrame(
            key: key,
            hostId: 'h',
            deviceId: 'd',
            keyEpoch: 1,
            counter: Int64(counter),
            plaintext: [1],
          ),
        );
    await expectLater(receive(2), throwsStateError);
    expect(await receive(1), [1]);
    await expectLater(receive(1), throwsStateError);
    expect(await receive(2), [1]);
  });
}
