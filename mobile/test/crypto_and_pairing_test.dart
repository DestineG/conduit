import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/crypto/pairing_uri.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/envelope.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('ConduitCrypto & PairingUriCodec', () {
    test('PairingTicket URI encode/decode round-trip and validation', () async {
      final hostSeed = Uint8List.fromList(List<int>.generate(32, (i) => i + 1));
      final hostKp = await ConduitCrypto.ed25519KeyPairFromSeed(hostSeed);
      final hostPub = await ConduitCrypto.extractPublicKeyBytes(hostKp);
      final hostId = await ConduitCrypto.deriveEntityId(hostPub);
      final secret = Uint8List.fromList(List<int>.generate(32, (i) => 255 - i));

      final ticket = PairingTicket(
        version: 1,
        hostId: hostId,
        hostDisplayName: 'Dev-Workstation',
        hostEd25519Pub: hostPub,
        pairingSecret: secret,
        expiresAtMs: Int64(DateTime.now().millisecondsSinceEpoch + 120000),
        endpoints: [
          HostEndpoint(
            kind: EndpointKind.ENDPOINT_KIND_LOOPBACK,
            url: 'ws://127.0.0.1:18420/ws',
            priority: 1,
          ),
        ],
      );

      final uri = PairingUriCodec.encode(ticket);
      expect(uri.startsWith('conduit://pair?v=1&data='), isTrue);
      expect(uri.contains('='), isTrue); // query param '=' only
      expect(uri.endsWith('='), isFalse); // unpadded base64url

      // Tolerates pasted whitespace / newlines
      final parsed = await PairingUriCodec.parse('  $uri \n ');
      expect(parsed.hostId, equals(hostId));
      expect(parsed.hostDisplayName, equals('Dev-Workstation'));
      expect(parsed.endpoints.first.url, equals('ws://127.0.0.1:18420/ws'));
      expect(parsed.pairingSecret, equals(secret));
    });

    test('PairingUriCodec rejects mismatched host_id fingerprint', () async {
      final hostSeed = Uint8List.fromList(List<int>.generate(32, (i) => i + 7));
      final hostKp = await ConduitCrypto.ed25519KeyPairFromSeed(hostSeed);
      final hostPub = await ConduitCrypto.extractPublicKeyBytes(hostKp);
      final ticket = PairingTicket(
        version: 1,
        hostId: '00000000000000000000000000000000',
        hostEd25519Pub: hostPub,
        pairingSecret: Uint8List(32),
        endpoints: [HostEndpoint(url: 'ws://127.0.0.1:18420/ws')],
      );
      final uri = PairingUriCodec.encode(ticket);
      await expectLater(
        PairingUriCodec.parse(uri),
        throwsA(isA<PairingUriException>()),
      );
    });

    test('Full pairing handshake + bidirectional AEAD FrameCipher + replay protection',
        () async {
      final hostSeed = Uint8List.fromList(List<int>.generate(32, (i) => i + 10));
      final devSeed = Uint8List.fromList(List<int>.generate(32, (i) => i + 50));

      final hostIdKp = await ConduitCrypto.ed25519KeyPairFromSeed(hostSeed);
      final hostPub = await ConduitCrypto.extractPublicKeyBytes(hostIdKp);
      final hostId = await ConduitCrypto.deriveEntityId(hostPub);

      final devIdKp = await ConduitCrypto.ed25519KeyPairFromSeed(devSeed);
      final devPub = await ConduitCrypto.extractPublicKeyBytes(devIdKp);
      final devId = await ConduitCrypto.deriveEntityId(devPub);

      final pairingSecret = Uint8List.fromList(List<int>.generate(32, (i) => i * 3));

      final clientEph = await ConduitCrypto.generateX25519KeyPair();
      final clientEphPub = await ConduitCrypto.extractPublicKeyBytes(clientEph);

      final serverEph = await ConduitCrypto.generateX25519KeyPair();
      final serverEphPub = await ConduitCrypto.extractPublicKeyBytes(serverEph);

      final clientTranscript = ConduitCrypto.buildPairClientTranscript(
        hostId: hostId,
        deviceId: devId,
        deviceEd25519Pub: devPub,
        clientX25519Pub: clientEphPub,
      );
      final hmac = await ConduitCrypto.computePairingProofHmac(
        pairingSecret: pairingSecret,
        pairClientTranscript: clientTranscript,
      );
      final clientSig = await ConduitCrypto.ed25519Sign(
        keyPair: devIdKp,
        message: clientTranscript,
      );

      // Server verifies client proof & signature
      final serverHmac = await ConduitCrypto.computePairingProofHmac(
        pairingSecret: pairingSecret,
        pairClientTranscript: clientTranscript,
      );
      expect(serverHmac, equals(hmac));
      expect(
        await ConduitCrypto.ed25519Verify(
          publicKeyBytes: devPub,
          message: clientTranscript,
          signatureBytes: clientSig,
        ),
        isTrue,
      );

      // Server signs server transcript
      final serverTranscript = ConduitCrypto.buildPairServerTranscript(
        pairClientTranscript: clientTranscript,
        serverX25519Pub: serverEphPub,
      );
      final serverSig = await ConduitCrypto.ed25519Sign(
        keyPair: hostIdKp,
        message: serverTranscript,
      );
      expect(
        await ConduitCrypto.ed25519Verify(
          publicKeyBytes: hostPub,
          message: serverTranscript,
          signatureBytes: serverSig,
        ),
        isTrue,
      );

      // Both sides derive identical c2s/s2c keys
      final clientKeys = await ConduitCrypto.deriveSessionKeys(
        myEphemeralKeyPair: clientEph,
        peerEphemeralPublicKey: serverEphPub,
        serverTranscript: serverTranscript,
      );
      final serverKeys = await ConduitCrypto.deriveSessionKeys(
        myEphemeralKeyPair: serverEph,
        peerEphemeralPublicKey: clientEphPub,
        serverTranscript: serverTranscript,
      );
      expect(clientKeys.c2sKey, equals(serverKeys.c2sKey));
      expect(clientKeys.s2cKey, equals(serverKeys.s2cKey));
      expect(clientKeys.c2sKey, isNot(equals(clientKeys.s2cKey)));

      // Seal & open frame
      final clientCipher = FrameCipher(
        keys: clientKeys,
        hostId: hostId,
        deviceId: devId,
      );
      final msg = utf8.encode('hello conduit encrypted frame');
      final sealed = await clientCipher.encryptClientToServer(msg);
      expect(sealed.counter, equals(Int64.ONE));
      expect(sealed.ciphertext.length, equals(msg.length + 16));

      final opened = await ConduitCrypto.openFrame(
        key: serverKeys.c2sKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: sealed.keyEpoch,
        counter: sealed.counter,
        ciphertextWithTag: sealed.ciphertext,
      );
      expect(opened, equals(msg));

      // Replay counter rejection on server->client direction
      final s2cCt = await ConduitCrypto.sealFrame(
        key: serverKeys.s2cKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: 1,
        counter: Int64.ONE,
        plaintext: msg,
      );
      final clear1 = await clientCipher.decryptServerToClient(
        frameKeyEpoch: 1,
        counter: Int64.ONE,
        ciphertext: s2cCt,
      );
      expect(clear1, equals(msg));

      await expectLater(
        clientCipher.decryptServerToClient(
          frameKeyEpoch: 1,
          counter: Int64.ONE,
          ciphertext: s2cCt,
        ),
        throwsA(isA<StateError>()),
      );
    });

    test('Cross-language Go gateway crypto-test-vector.json byte-for-byte interop',
        () async {
      final vectorFile = File('../docs/crypto-test-vector.json');
      expect(vectorFile.existsSync(), isTrue,
          reason: 'docs/crypto-test-vector.json must exist for Go<->Dart verification');

      final data =
          jsonDecode(await vectorFile.readAsString()) as Map<String, dynamic>;
      final ids = data['identities'] as Map<String, dynamic>;
      final eph = data['ephemeral_keys'] as Map<String, dynamic>;
      final pair = data['pair_handshake'] as Map<String, dynamic>;
      final hello = data['hello_handshake'] as Map<String, dynamic>;
      final frame = data['encrypted_frame'] as Map<String, dynamic>;

      // 1. Ed25519 identities & entity IDs
      final hostSeed =
          ConduitCrypto.hexToBytes(ids['host_ed25519_seed_hex'] as String);
      final hostKp = await ConduitCrypto.ed25519KeyPairFromSeed(hostSeed);
      final hostPub = await ConduitCrypto.extractPublicKeyBytes(hostKp);
      final hostId = await ConduitCrypto.deriveEntityId(hostPub);
      expect(ConduitCrypto.bytesToHex(hostPub),
          equals(ids['host_ed25519_pub_hex']));
      expect(hostId, equals(ids['host_id']));

      final devSeed =
          ConduitCrypto.hexToBytes(ids['device_ed25519_seed_hex'] as String);
      final devKp = await ConduitCrypto.ed25519KeyPairFromSeed(devSeed);
      final devPub = await ConduitCrypto.extractPublicKeyBytes(devKp);
      final devId = await ConduitCrypto.deriveEntityId(devPub);
      expect(ConduitCrypto.bytesToHex(devPub),
          equals(ids['device_ed25519_pub_hex']));
      expect(devId, equals(ids['device_id']));

      // 2. X25519 ephemeral keys
      final clientEphKp = await ConduitCrypto.x25519KeyPairFromSeed(
        ConduitCrypto.hexToBytes(eph['client_x25519_priv_hex'] as String),
      );
      final clientEphPub =
          await ConduitCrypto.extractPublicKeyBytes(clientEphKp);
      expect(ConduitCrypto.bytesToHex(clientEphPub),
          equals(eph['client_x25519_pub_hex']));

      final serverEphKp = await ConduitCrypto.x25519KeyPairFromSeed(
        ConduitCrypto.hexToBytes(eph['server_x25519_priv_hex'] as String),
      );
      final serverEphPub =
          await ConduitCrypto.extractPublicKeyBytes(serverEphKp);
      expect(ConduitCrypto.bytesToHex(serverEphPub),
          equals(eph['server_x25519_pub_hex']));

      // 3. Pair handshake transcripts, HMAC, signatures, HKDF keys
      final pairClientTranscript = ConduitCrypto.buildPairClientTranscript(
        hostId: hostId,
        deviceId: devId,
        deviceEd25519Pub: devPub,
        clientX25519Pub: clientEphPub,
      );
      expect(ConduitCrypto.bytesToHex(pairClientTranscript),
          equals(pair['pair_client_transcript_hex']));

      final pairingSecret =
          ConduitCrypto.hexToBytes(pair['pairing_secret_hex'] as String);
      final proofHmac = await ConduitCrypto.computePairingProofHmac(
        pairingSecret: pairingSecret,
        pairClientTranscript: pairClientTranscript,
      );
      expect(ConduitCrypto.bytesToHex(proofHmac),
          equals(pair['pairing_proof_hmac_hex']));

      final pairClientSig = await ConduitCrypto.ed25519Sign(
        keyPair: devKp,
        message: pairClientTranscript,
      );
      expect(ConduitCrypto.bytesToHex(pairClientSig),
          equals(pair['client_signature_hex']));

      final pairServerTranscript = ConduitCrypto.buildPairServerTranscript(
        pairClientTranscript: pairClientTranscript,
        serverX25519Pub: serverEphPub,
      );
      expect(ConduitCrypto.bytesToHex(pairServerTranscript),
          equals(pair['pair_server_transcript_hex']));

      final pairServerSig = await ConduitCrypto.ed25519Sign(
        keyPair: hostKp,
        message: pairServerTranscript,
      );
      expect(ConduitCrypto.bytesToHex(pairServerSig),
          equals(pair['server_signature_hex']));

      final pairKeys = await ConduitCrypto.deriveSessionKeys(
        myEphemeralKeyPair: clientEphKp,
        peerEphemeralPublicKey: serverEphPub,
        serverTranscript: pairServerTranscript,
      );
      expect(ConduitCrypto.bytesToHex(pairKeys.c2sKey),
          equals(pair['c2s_key_hex']));
      expect(ConduitCrypto.bytesToHex(pairKeys.s2cKey),
          equals(pair['s2c_key_hex']));

      // 4. Hello handshake transcripts, signatures, HKDF keys
      final clientNonce =
          ConduitCrypto.hexToBytes(hello['client_nonce_hex'] as String);
      final serverNonce =
          ConduitCrypto.hexToBytes(hello['server_nonce_hex'] as String);
      final tsMs = Int64((hello['ts_ms'] as num).toInt());

      final helloClientTranscript = ConduitCrypto.buildHelloClientTranscript(
        hostId: hostId,
        deviceId: devId,
        protocolVersion: (hello['protocol_version'] as num).toInt(),
        cipherSuite: (hello['cipher_suite'] as num).toInt(),
        clientX25519Pub: clientEphPub,
        clientNonce: clientNonce,
        tsMs: tsMs,
      );
      expect(ConduitCrypto.bytesToHex(helloClientTranscript),
          equals(hello['hello_client_transcript_hex']));

      final helloClientSig = await ConduitCrypto.ed25519Sign(
        keyPair: devKp,
        message: helloClientTranscript,
      );
      expect(ConduitCrypto.bytesToHex(helloClientSig),
          equals(hello['client_signature_hex']));

      final helloServerTranscript = ConduitCrypto.buildHelloServerTranscript(
        helloClientTranscript: helloClientTranscript,
        serverX25519Pub: serverEphPub,
        serverNonce: serverNonce,
      );
      expect(ConduitCrypto.bytesToHex(helloServerTranscript),
          equals(hello['hello_server_transcript_hex']));

      final helloServerSig = await ConduitCrypto.ed25519Sign(
        keyPair: hostKp,
        message: helloServerTranscript,
      );
      expect(ConduitCrypto.bytesToHex(helloServerSig),
          equals(hello['server_signature_hex']));

      final helloKeys = await ConduitCrypto.deriveSessionKeys(
        myEphemeralKeyPair: clientEphKp,
        peerEphemeralPublicKey: serverEphPub,
        serverTranscript: helloServerTranscript,
      );
      expect(ConduitCrypto.bytesToHex(helloKeys.c2sKey),
          equals(hello['c2s_key_hex']));
      expect(ConduitCrypto.bytesToHex(helloKeys.s2cKey),
          equals(hello['s2c_key_hex']));

      // 5. EncryptedFrame Nonce, AAD, c2s & s2c ChaCha20-Poly1305 AEAD
      final keyEpoch = (frame['key_epoch'] as num).toInt();
      final counter = Int64((frame['counter'] as num).toInt());
      final nonce =
          ConduitCrypto.buildFrameNonce(keyEpoch: keyEpoch, counter: counter);
      final aad = ConduitCrypto.buildFrameAad(
        hostId: hostId,
        deviceId: devId,
        keyEpoch: keyEpoch,
        counter: counter,
      );
      expect(ConduitCrypto.bytesToHex(nonce), equals(frame['nonce_hex']));
      expect(ConduitCrypto.bytesToHex(aad), equals(frame['aad_hex']));

      final plaintext = utf8.encode(frame['plaintext_utf8'] as String);
      expect(ConduitCrypto.bytesToHex(plaintext), equals(frame['plaintext_hex']));

      // Note: encrypted_frame vector may use helloKeys or pairKeys — verify against whichever matches.
      final c2sExpected = frame['c2s_ciphertext_hex'] as String;
      final s2cExpected = frame['s2c_ciphertext_hex'] as String;

      final c2sHelloCt = await ConduitCrypto.sealFrame(
        key: helloKeys.c2sKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: keyEpoch,
        counter: counter,
        plaintext: plaintext,
      );
      final c2sPairCt = await ConduitCrypto.sealFrame(
        key: pairKeys.c2sKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: keyEpoch,
        counter: counter,
        plaintext: plaintext,
      );
      final usesHelloKeys = ConduitCrypto.bytesToHex(c2sHelloCt) == c2sExpected;
      final chosenKeys = usesHelloKeys ? helloKeys : pairKeys;
      expect(
        ConduitCrypto.bytesToHex(usesHelloKeys ? c2sHelloCt : c2sPairCt),
        equals(c2sExpected),
      );

      final s2cCt = await ConduitCrypto.sealFrame(
        key: chosenKeys.s2cKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: keyEpoch,
        counter: counter,
        plaintext: plaintext,
      );
      expect(ConduitCrypto.bytesToHex(s2cCt), equals(s2cExpected));

      // Also verify Open decrypts Go's exact ciphertext back to plaintext
      final openedS2c = await ConduitCrypto.openFrame(
        key: chosenKeys.s2cKey,
        hostId: hostId,
        deviceId: devId,
        keyEpoch: keyEpoch,
        counter: counter,
        ciphertextWithTag: ConduitCrypto.hexToBytes(s2cExpected),
      );
      expect(utf8.decode(openedS2c), equals(frame['plaintext_utf8']));
    });
  });
}
