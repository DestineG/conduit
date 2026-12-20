import 'dart:async';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

enum Scenario {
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
  oldVersion,
}

class _Sink extends Fake implements WebSocketSink {
  _Sink(this.send);
  final void Function(dynamic) send;
  @override
  void add(dynamic data) => send(data);
  @override
  Future<void> close([int? closeCode, String? closeReason]) async {}
}

class TestGateway extends Fake implements WebSocketChannel {
  @override
  int? get closeCode => null;
  TestGateway(this.host, this.scenario);
  late SessionKeys sessionKeys;
  final DeviceIdentity host;
  final Scenario scenario;
  final frames = StreamController<dynamic>();
  @override
  String? get protocol =>
      scenario == Scenario.declined || scenario == Scenario.legacy
      ? null
      : 'conduit.confirm.v1';
  @override
  Stream<dynamic> get stream => frames.stream;
  @override
  late final WebSocketSink sink = _Sink(_reply);

  Future<void> _reply(dynamic raw) async {
    if (raw is String) {
      frames.add('{"v":1,"type":"ready","conn_id":"AAAAAAAAAAAAAAAAAAAAAA"}');
      return;
    }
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
    final keys = sessionKeys = await ConduitCrypto.deriveSessionKeys(
      myEphemeralKeyPair: server,
      peerEphemeralPublicKey: clientPub,
      serverTranscript: transcript,
    );
    final untrusted = HostInfo(
      gatewayVersion: "3.7.0",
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
          gatewayVersion: scenario == Scenario.oldVersion ? "3.6.1" : "3.7.0",
          hostId: scenario == Scenario.wrongHost ? 'other' : host.deviceId,
          hostEpoch: scenario == Scenario.wrongEpoch ? 'other' : 'epoch',
          endpoints: [HostEndpoint(url: 'wss://trusted/ws')],
        ),
      ),
    );
    final counter = scenario == Scenario.gap ? Int64(2) : Int64.ONE;
    final ciphertext = await ConduitCrypto.sealFrame(
      key: keys.s2cKey,
      hostId: host.deviceId,
      deviceId: deviceId,
      keyEpoch: 1,
      counter: counter,
      plaintext: confirm.writeToBuffer(),
    );
    if (scenario == Scenario.tampered) ciphertext[0] ^= 1;
    final encrypted = WireEnvelope(
      v: 3,
      encryptedFrame: EncryptedFrame(
        keyEpoch: 1,
        counter: counter,
        ciphertext: ciphertext,
      ),
    );
    frames.add(clear.writeToBuffer());
    if (scenario == Scenario.missing) {
      await frames.close();
    } else if (scenario != Scenario.legacy) {
      frames.add(encrypted.writeToBuffer());
    }
  }
}
