import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/relay_connector.dart';
import 'package:conduit_mobile/core/link/relay_protocol.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/app.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

import 'handshake_gateway.dart';

void main() {
  test('production relay validation rejects cleartext even on loopback', () {
    for (final domain in ['localhost', '127.0.0.1', 'relay.example']) {
      expect(
        () => RelayConnector.validateUrl(
          'ws://$domain/relay/client',
          allowLocalDebug: false,
        ),
        throwsFormatException,
      );
    }
  });
  test('strict wss address and explicit loopback debug opt-in', () {
    expect(
      RelayConnector.validateUrl('wss://Relay.Example/relay/client').host,
      'relay.example',
    );
    for (final url in [
      'ws://127.0.0.1/relay/client',
      'ws://localhost/relay/client',
      'ws://example.org/relay/client',
      'wss://x@y/relay/client',
      'wss://@example.org/relay/client',
      'wss://x/relay/client?',
      'wss://x/relay/client#',
      'wss://x/relay/client/',
      'wss://x/other/../relay/client',
      'https://x/relay/client',
    ]) {
      expect(() => RelayConnector.validateUrl(url), throwsFormatException);
    }
    expect(
      () => RelayConnector.validateUrl(
        'ws://example.org/relay/client',
        allowLocalDebug: true,
      ),
      throwsFormatException,
    );
  });

  late HttpServer server;
  late InMemoryDeviceStore store;
  late DeviceIdentity desktop, device;
  late PairedHost host;
  late ConduitConnection conn;
  late Future<WebSocket> socket;
  final challenge = {
    'v': 1,
    'type': 'challenge',
    'nonce': base64Url.encode(Uint8List(32)).replaceAll('=', ''),
    'ts_ms': 100,
    'exp_ms': 200,
    'domain': '127.0.0.1',
    'path': '/relay/client',
  };
  Future<HandshakeResult> connect({
    Duration timeout = const Duration(seconds: 8),
  }) => conn.connectPaired(
    host: host,
    identity: device,
    hostEpoch: 'epoch',
    afterHostRev: Int64(42),
    timeout: timeout,
  );

  group('loopback relay without websocket subprotocol', () {
    setUp(() async {
      server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
      final accepted = Completer<WebSocket>();
      socket = accepted.future;
      server.listen((request) {
        expect(request.uri.path, '/relay/client');
        accepted.complete(WebSocketTransformer.upgrade(request));
      });
      store = InMemoryDeviceStore();
      desktop = await InMemoryDeviceStore().loadOrCreateIdentity();
      device = await store.loadOrCreateIdentity();
      host = PairedHost(
        hostId: desktop.deviceId,
        displayName: 'desk',
        hostEd25519Pub: desktop.publicKeyBytes,
        endpoints: [
          HostEndpoint(
            url: 'ws://127.0.0.1:${server.port}/relay/client',
            kind: EndpointKind.ENDPOINT_KIND_RELAY,
          ),
        ],
        pairedAtMs: 1,
      );
      await store.savePairedHost(host);
      conn = ConduitConnection(allowLocalRelay: true);
    });
    tearDown(() async {
      await conn.dispose();
      await server.close(force: true);
    });

    for (final scenario in [
      Scenario.success,
      Scenario.gap,
      Scenario.tampered,
    ]) {
      test(
        'signed client_auth, cursor privacy and encrypted confirmation ${scenario.name}',
        () async {
          final result = connect();
          result.ignore();
          final ws = await socket;
          final frames = StreamIterator(ws);
          addTearDown(frames.cancel);
          ws.add(jsonEncode(challenge));
          expect(await frames.moveNext(), true);
          final route = await deriveRelayRouteId(
            '127.0.0.1',
            desktop.deviceId,
            device.deviceId,
          );
          final signature = await signClientAuth(
            keyPair: device.keyPair,
            domain: '127.0.0.1',
            hostId: desktop.deviceId,
            routeId: route,
            deviceId: device.deviceId,
            nonce: challenge['nonce'] as String,
            tsMs: 100,
            expMs: 200,
          );
          expect(
            frames.current,
            jsonEncode({
              'v': 1,
              'type': 'client_auth',
              'route_id': route,
              'device_id': device.deviceId,
              'signature': signature,
            }),
          );
          ws.add('{"v":1,"type":"ready","conn_id":"AAAAAAAAAAAAAAAAAAAAAA"}');
          expect(await frames.moveNext(), true);
          final hello = WireEnvelope.fromBuffer(frames.current as List<int>)
              .clientHello;
          expect(hello.deviceId, device.deviceId);
          expect(hello.hasHostEpoch(), false);
          expect(hello.hasAfterHostRev(), false);
          final gateway = TestGateway(desktop, scenario);
          gateway.stream.listen(ws.add);
          addTearDown(gateway.frames.close);
          gateway.sink.add(frames.current);
          if (scenario != Scenario.success) {
            await expectLater(result, throwsA(isA<ConduitRpcException>()));
            expect(conn.isConnected, false);
            expect(await frames.moveNext(), false);
            return;
          }
          expect((await result).bootId, 'a1b2');
          expect(conn.activeEndpointKind, EndpointKind.ENDPOINT_KIND_RELAY);
          await conn.sendHostResume(hostEpoch: 'epoch', afterRev: Int64(42));
          expect(await frames.moveNext(), true);
          final encrypted = WireEnvelope.fromBuffer(frames.current as List<int>)
              .encryptedFrame;
          expect(encrypted.counter, Int64.ONE);
          final clear = await ConduitCrypto.openFrame(
            key: gateway.sessionKeys.c2sKey,
            hostId: desktop.deviceId,
            deviceId: device.deviceId,
            keyEpoch: encrypted.keyEpoch,
            counter: encrypted.counter,
            ciphertextWithTag: encrypted.ciphertext,
          );
          final resume = AppEnvelope.fromBuffer(
            WireEnvelope.fromBuffer(clear).appPayload,
          ).hostResume;
          expect(resume.hostEpoch, 'epoch');
          expect(resume.afterRev, Int64(42));
          await ws.close();
        },
      );
    }
    for (final bad in [
      {'domain': 'other.example'},
      {'path': '/relay/host'},
      {'exp_ms': 99},
    ]) {
      test('reject $bad without sending authentication', () async {
        final failure = expectLater(connect(), throwsFormatException);
        final ws = await socket;
        ws.add(jsonEncode({...challenge, ...bad}));
        await failure;
        expect(await ws.toList(), isEmpty);
      });
    }
    test('denied closes relay but retains pairing and identity', () async {
      final failure = expectLater(
        connect(),
        throwsA(
          isA<RelayAdmissionException>().having(
            (e) => e.code,
            'code',
            'denied',
          ),
        ),
      );
      final ws = await socket;
      ws.add(jsonEncode(challenge));
      await for (final frame in ws) {
        expect(RelayControl.decode(frame as String).type, RelayType.clientAuth);
        ws.add('{"v":1,"type":"error","code":"denied"}');
      }
      await failure;
      expect((await store.loadPairedHosts()).single.hostId, host.hostId);
      expect((await store.loadOrCreateIdentity()).deviceId, device.deviceId);
    });
    test('cancellation closes a socket while waiting for ready', () async {
      final failed = expectLater(connect(), throwsStateError);
      final ws = await socket;
      ws.add(jsonEncode(challenge));
      final frames = StreamIterator(ws);
      expect(await frames.moveNext(), true);
      expect(
        RelayControl.decode(frames.current as String).type,
        RelayType.clientAuth,
      );
      final closing = conn.dispose();
      expect(await frames.moveNext(), false);
      await closing;
      await failed;
    });
    test('total deadline closes a silent socket', () async {
      final failure = expectLater(
        connect(timeout: const Duration(milliseconds: 500)),
        throwsA(isA<TimeoutException>()),
      );
      final ws = await socket;
      await failure;
      expect(await ws.toList(), isEmpty);
    });
  });
}
