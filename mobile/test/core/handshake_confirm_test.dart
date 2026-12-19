import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/crypto/pairing_uri.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

enum _Scenario {
  success,
  relay,
  pair,
  tampered,
  missing,
  wrongHost,
  wrongEpoch,
  gap,
  declined,
  legacy,
}

class _Sink extends Fake implements WebSocketSink {
  _Sink(this.send);
  final void Function(dynamic) send;
  @override
  void add(dynamic data) => send(data);
  @override
  Future<void> close([int? closeCode, String? closeReason]) async {}
}

class _Gateway extends Fake implements WebSocketChannel {
  _Gateway(this.host, this.scenario);
  final DeviceIdentity host;
  final _Scenario scenario;
  final frames = StreamController<dynamic>();
  @override
  String? get protocol =>
      scenario == _Scenario.declined || scenario == _Scenario.legacy
      ? null
      : 'conduit.confirm.v1';
  @override
  Stream<dynamic> get stream => frames.stream;
  @override
  late final WebSocketSink sink = _Sink(_reply);

  Future<void> _reply(dynamic raw) async {
    final request = WireEnvelope.fromBuffer(raw as List<int>);
    final pair = request.pairRequest;
    final hello = request.clientHello;
    final pairing = request.hasPairRequest();
    final deviceId = pairing ? pair.deviceId : hello.deviceId;
    final clientPub = pairing
        ? pair.clientX25519EphemeralPub
        : hello.clientX25519EphemeralPub;
    final server = await ConduitCrypto.x25519KeyPairFromSeed(
      Uint8List(32)..[0] = 13,
    );
    final pub = await ConduitCrypto.extractPublicKeyBytes(server);
    final nonce = Uint8List(24);
    final transcript = pairing
        ? ConduitCrypto.buildPairServerTranscript(
            pairClientTranscript: ConduitCrypto.buildPairClientTranscript(
              hostId: host.deviceId,
              deviceId: deviceId,
              deviceEd25519Pub: pair.deviceEd25519Pub,
              clientX25519Pub: clientPub,
            ),
            serverX25519Pub: pub,
          )
        : ConduitCrypto.buildHelloServerTranscript(
            helloClientTranscript: ConduitCrypto.buildHelloClientTranscript(
              hostId: host.deviceId,
              deviceId: deviceId,
              protocolVersion: hello.protocolVersion,
              cipherSuite: hello.cipherSuite.value,
              clientX25519Pub: clientPub,
              clientNonce: hello.clientNonce,
              tsMs: hello.tsMs,
            ),
            serverX25519Pub: pub,
            serverNonce: nonce,
          );
    final sig = await ConduitCrypto.ed25519Sign(
      keyPair: host.keyPair,
      message: transcript,
    );
    final keys = await ConduitCrypto.deriveSessionKeys(
      myEphemeralKeyPair: server,
      peerEphemeralPublicKey: clientPub,
      serverTranscript: transcript,
    );
    final untrusted = HostInfo(
      hostId: host.deviceId,
      endpoints: [HostEndpoint(url: 'ws://untrusted')],
    );
    final clear = WireEnvelope(
      v: 3,
      pairResponse: pairing
          ? PairResponse(
              accepted: true,
              serverX25519EphemeralPub: pub,
              serverSignature: sig,
              hostInfo: untrusted,
            )
          : null,
      serverHello: pairing
          ? null
          : ServerHello(
              accepted: true,
              serverX25519EphemeralPub: pub,
              serverNonce: nonce,
              serverSignature: sig,
              hostInfo: untrusted,
            ),
    );
    final confirm = WireEnvelope(
      v: 3,
      traceId: 'boot.a1b2',
      serverHello: ServerHello(
        accepted: true,
        protocolVersion: 3,
        selectedEncoding: WireEncoding.WIRE_ENCODING_PROTO_BINARY,
        selectedCipherSuite: CipherSuite.CIPHER_SUITE_X25519_CHACHA20_POLY1305,
        hostEpoch: 'epoch',
        currentHostRev: Int64(99),
        hostInfo: HostInfo(
          hostId: scenario == _Scenario.wrongHost ? 'other' : host.deviceId,
          hostEpoch: scenario == _Scenario.wrongEpoch ? 'other' : 'epoch',
          endpoints: [HostEndpoint(url: 'wss://trusted/ws')],
        ),
      ),
    );
    final counter = scenario == _Scenario.gap ? Int64(2) : Int64.ONE;
    final ciphertext = await ConduitCrypto.sealFrame(
      key: keys.s2cKey,
      hostId: host.deviceId,
      deviceId: deviceId,
      keyEpoch: 1,
      counter: counter,
      plaintext: confirm.writeToBuffer(),
    );
    if (scenario == _Scenario.tampered) ciphertext[0] ^= 1;
    final encrypted = WireEnvelope(
      v: 3,
      encryptedFrame: EncryptedFrame(
        keyEpoch: 1,
        counter: counter,
        ciphertext: ciphertext,
      ),
    );
    frames.add(clear.writeToBuffer());
    if (scenario == _Scenario.missing) {
      await frames.close();
    } else if (scenario != _Scenario.legacy) {
      frames.add(encrypted.writeToBuffer());
    }
  }
}

void main() {
  test('LAN v1 beacon, PIN POST and default WebSocket subprotocol negotiate end to end', () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final host = await InMemoryDeviceStore(initialSeed: Uint8List(32)..[0] = 7)
        .loadOrCreateIdentity();
    final gateway = _Gateway(host, _Scenario.pair);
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

  for (final scenario in _Scenario.values) {
    test('back-to-back handshake: ${scenario.name}', () async {
      final store = InMemoryDeviceStore(initialSeed: Uint8List(32));
      final identity = await store.loadOrCreateIdentity();
      final host = await InMemoryDeviceStore(
        initialSeed: Uint8List(32)..[0] = 42,
      ).loadOrCreateIdentity();
      final gateway = _Gateway(host, scenario);
      final endpoints = [
        HostEndpoint(
          url: 'wss://example.org/ws',
          kind: scenario == _Scenario.declined || scenario == _Scenario.relay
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
      HandshakeResult? result;
      link.onConnectedCallback = (_, r) => result = r;
      if (scenario == _Scenario.pair) {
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
      if (scenario == _Scenario.success ||
          scenario == _Scenario.pair ||
          scenario == _Scenario.relay) {
        expect(result?.activeEndpointKind, endpoints.single.kind);
        if (scenario == _Scenario.relay) expect(saved.preferredUrl, isNull);
        expect(result?.bootId, 'a1b2');
        expect(result?.hostEpoch, 'epoch');
        expect(result?.currentHostRev, 99);
        expect(saved.endpoints.single.url, 'wss://trusted/ws');
        expect(link.activeConnection?.isConnected, true);
      } else if (scenario == _Scenario.legacy) {
        expect(result?.bootId, '');
        expect(saved.endpoints.single.url, endpoints.single.url);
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
