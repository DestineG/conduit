import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';
import 'package:fixnum/fixnum.dart';

/// Cryptographic primitives and wire transcript builders strictly matching
/// `docs/protocol-v1.md` Section 3 for byte-for-byte Go <-> Dart interoperability.
class ConduitCrypto {
  ConduitCrypto._();

  static final Ed25519 _ed25519 = Ed25519();
  static final X25519 _x25519 = X25519();
  static final Sha256 _sha256 = Sha256();
  static final Hmac _hmacSha256 = Hmac.sha256();
  static final Chacha20 _chacha20Poly1305 = Chacha20.poly1305Aead();
  static final Random _secureRandom = Random.secure();

  static const int protocolVersion = 3;
  static const int macLength = 16;

  /// Generates cryptographically secure random bytes.
  static Uint8List randomBytes(int length) {
    final out = Uint8List(length);
    for (var i = 0; i < length; i++) {
      out[i] = _secureRandom.nextInt(256);
    }
    return out;
  }

  /// Generates a 32-byte Ed25519 seed.
  static Uint8List generateEd25519Seed() => randomBytes(32);

  /// Derives an Ed25519 key pair from a 32-byte seed.
  static Future<SimpleKeyPair> ed25519KeyPairFromSeed(List<int> seed) async {
    if (seed.length != 32) {
      throw ArgumentError('Ed25519 seed must be 32 bytes, got ${seed.length}');
    }
    return _ed25519.newKeyPairFromSeed(seed);
  }

  /// Extracts the 32-byte raw Ed25519 public key from a key pair.
  static Future<Uint8List> extractPublicKeyBytes(SimpleKeyPair keyPair) async {
    final pub = await keyPair.extractPublicKey();
    return Uint8List.fromList(pub.bytes);
  }

  /// Generates an ephemeral X25519 key pair.
  static Future<SimpleKeyPair> generateX25519KeyPair() =>
      _x25519.newKeyPair();

  /// Creates an X25519 key pair from a deterministic 32-byte private key
  /// (useful for deterministic cross-language test vectors).
  static Future<SimpleKeyPair> x25519KeyPairFromSeed(List<int> seed) async {
    if (seed.length != 32) {
      throw ArgumentError('X25519 seed must be 32 bytes, got ${seed.length}');
    }
    return _x25519.newKeyPairFromSeed(seed);
  }

  /// `host_id` / `device_id` = `lowercase_hex(SHA256(ed25519_pub)[0:16])` (32 ASCII chars).
  static Future<String> deriveEntityId(List<int> ed25519Pub) async {
    final hash = await _sha256.hash(ed25519Pub);
    final first16 = hash.bytes.sublist(0, 16);
    return bytesToHex(first16);
  }

  /// Lowercase hex encoding.
  static String bytesToHex(List<int> bytes) {
    final sb = StringBuffer();
    for (final b in bytes) {
      sb.write(b.toRadixString(16).padLeft(2, '0'));
    }
    return sb.toString();
  }

  /// Hex decoding (case-insensitive).
  static Uint8List hexToBytes(String hex) {
    final cleaned = hex.trim();
    if (cleaned.length.isOdd) {
      throw FormatException('Hex string must have even length: ${cleaned.length}');
    }
    final out = Uint8List(cleaned.length ~/ 2);
    for (var i = 0; i < out.length; i++) {
      out[i] = int.parse(cleaned.substring(i * 2, i * 2 + 2), radix: 16);
    }
    return out;
  }

  /// 4-byte unsigned big-endian integer.
  static Uint8List u32be(int value) {
    final bd = ByteData(4)..setUint32(0, value, Endian.big);
    return bd.buffer.asUint8List();
  }

  /// 8-byte unsigned big-endian integer (supports full 64-bit via Int64).
  static Uint8List u64be(Int64 value) {
    final bytes = value.toBytes(); // little-endian 8 bytes
    final out = Uint8List(8);
    for (var i = 0; i < 8; i++) {
      out[i] = bytes[7 - i];
    }
    return out;
  }

  /// 8-byte signed big-endian integer.
  static Uint8List i64be(Int64 value) => u64be(value);

  /// Length-prefixed byte slice: `u32be(len(b)) || b`.
  static Uint8List lp(List<int> bytes) {
    final bb = BytesBuilder(copy: false)
      ..add(u32be(bytes.length))
      ..add(bytes);
    return bb.toBytes();
  }

  /// Length-prefixed UTF-8 string.
  static Uint8List lpString(String value) => lp(utf8.encode(value));

  /// `pair_client_transcript = "conduit-pair-v1" || lp(host_id) || lp(device_id) || device_ed25519_pub(32) || client_x25519_ephemeral_pub(32)`
  static Uint8List buildPairClientTranscript({
    required String hostId,
    required String deviceId,
    required List<int> deviceEd25519Pub,
    required List<int> clientX25519Pub,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(utf8.encode('conduit-pair-v1'))
      ..add(lpString(hostId))
      ..add(lpString(deviceId))
      ..add(deviceEd25519Pub)
      ..add(clientX25519Pub);
    return bb.toBytes();
  }

  /// `pair_server_transcript = "conduit-pair-v1-srv" || pair_client_transcript || server_x25519_ephemeral_pub(32)`
  static Uint8List buildPairServerTranscript({
    required List<int> pairClientTranscript,
    required List<int> serverX25519Pub,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(utf8.encode('conduit-pair-v1-srv'))
      ..add(pairClientTranscript)
      ..add(serverX25519Pub);
    return bb.toBytes();
  }

  /// `hello_client_transcript = "conduit-hello-v1" || lp(host_id) || lp(device_id) || u32be(protocol_version) || u32be(cipher_suite) || client_x25519_ephemeral_pub(32) || client_nonce(24) || i64be(ts_ms)`
  static Uint8List buildHelloClientTranscript({
    required String hostId,
    required String deviceId,
    required int protocolVersion,
    required int cipherSuite,
    required List<int> clientX25519Pub,
    required List<int> clientNonce,
    required Int64 tsMs,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(utf8.encode('conduit-hello-v1'))
      ..add(lpString(hostId))
      ..add(lpString(deviceId))
      ..add(u32be(protocolVersion))
      ..add(u32be(cipherSuite))
      ..add(clientX25519Pub)
      ..add(clientNonce)
      ..add(i64be(tsMs));
    return bb.toBytes();
  }

  /// `hello_server_transcript = "conduit-hello-v1-srv" || hello_client_transcript || server_x25519_ephemeral_pub(32) || server_nonce(24)`
  static Uint8List buildHelloServerTranscript({
    required List<int> helloClientTranscript,
    required List<int> serverX25519Pub,
    required List<int> serverNonce,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(utf8.encode('conduit-hello-v1-srv'))
      ..add(helloClientTranscript)
      ..add(serverX25519Pub)
      ..add(serverNonce);
    return bb.toBytes();
  }

  /// `HMAC-SHA256(key = pairing_secret, msg = pair_client_transcript)`
  static Future<Uint8List> computePairingProofHmac({
    required List<int> pairingSecret,
    required List<int> pairClientTranscript,
  }) async {
    final mac = await _hmacSha256.calculateMac(
      pairClientTranscript,
      secretKey: SecretKey(pairingSecret),
    );
    return Uint8List.fromList(mac.bytes);
  }

  /// Ed25519 sign.
  static Future<Uint8List> ed25519Sign({
    required SimpleKeyPair keyPair,
    required List<int> message,
  }) async {
    final sig = await _ed25519.sign(message, keyPair: keyPair);
    return Uint8List.fromList(sig.bytes);
  }

  /// Ed25519 verify.
  static Future<bool> ed25519Verify({
    required List<int> publicKeyBytes,
    required List<int> message,
    required List<int> signatureBytes,
  }) async {
    if (publicKeyBytes.length != 32 || signatureBytes.length != 64) {
      return false;
    }
    return _ed25519.verify(
      message,
      signature: Signature(
        signatureBytes,
        publicKey: SimplePublicKey(publicKeyBytes, type: KeyPairType.ed25519),
      ),
    );
  }

  /// Performs X25519 key agreement and derives directional 32-byte keys (`c2s`, `s2c`).
  static Future<SessionKeys> deriveSessionKeys({
    required SimpleKeyPair myEphemeralKeyPair,
    required List<int> peerEphemeralPublicKey,
    required List<int> serverTranscript,
  }) async {
    if (peerEphemeralPublicKey.length != 32) {
      throw ArgumentError(
        'Peer X25519 public key must be 32 bytes, got ${peerEphemeralPublicKey.length}',
      );
    }
    final shared = await _x25519.sharedSecretKey(
      keyPair: myEphemeralKeyPair,
      remotePublicKey: SimplePublicKey(
        peerEphemeralPublicKey,
        type: KeyPairType.x25519,
      ),
    );
    final sharedBytes = await shared.extractBytes();
    return deriveSessionKeysFromSharedSecret(
      sharedSecret: sharedBytes,
      serverTranscript: serverTranscript,
    );
  }

  /// Derives directional keys directly from a pre-computed X25519 shared secret.
  static Future<SessionKeys> deriveSessionKeysFromSharedSecret({
    required List<int> sharedSecret,
    required List<int> serverTranscript,
  }) async {
    final saltHash = await _sha256.hash(serverTranscript);
    final salt = saltHash.bytes;
    final hkdf = Hkdf(hmac: _hmacSha256, outputLength: 32);

    final c2s = await hkdf.deriveKey(
      secretKey: SecretKey(sharedSecret),
      nonce: salt,
      info: utf8.encode('conduit-v1-c2s'),
    );
    final s2c = await hkdf.deriveKey(
      secretKey: SecretKey(sharedSecret),
      nonce: salt,
      info: utf8.encode('conduit-v1-s2c'),
    );

    return SessionKeys(
      c2sKey: Uint8List.fromList(await c2s.extractBytes()),
      s2cKey: Uint8List.fromList(await s2c.extractBytes()),
    );
  }

  /// Builds 12-byte AEAD nonce: `u32be(key_epoch) || u64be(counter)`.
  static Uint8List buildFrameNonce({
    required int keyEpoch,
    required Int64 counter,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(u32be(keyEpoch))
      ..add(u64be(counter));
    return bb.toBytes();
  }

  /// Builds AEAD AAD: `"conduit-frame-v1" || lp(host_id) || lp(device_id) || u32be(key_epoch) || u64be(counter)`.
  static Uint8List buildFrameAad({
    required String hostId,
    required String deviceId,
    required int keyEpoch,
    required Int64 counter,
  }) {
    final bb = BytesBuilder(copy: false)
      ..add(utf8.encode('conduit-frame-v1'))
      ..add(lpString(hostId))
      ..add(lpString(deviceId))
      ..add(u32be(keyEpoch))
      ..add(u64be(counter));
    return bb.toBytes();
  }

  /// RFC 8439 ChaCha20-Poly1305 Seal matching Go's `cipher.AEAD.Seal`:
  /// returns `ciphertext || poly1305_tag(16)`.
  static Future<Uint8List> sealFrame({
    required List<int> key,
    required String hostId,
    required String deviceId,
    required int keyEpoch,
    required Int64 counter,
    required List<int> plaintext,
  }) async {
    final nonce = buildFrameNonce(keyEpoch: keyEpoch, counter: counter);
    final aad = buildFrameAad(
      hostId: hostId,
      deviceId: deviceId,
      keyEpoch: keyEpoch,
      counter: counter,
    );
    final box = await _chacha20Poly1305.encrypt(
      plaintext,
      secretKey: SecretKey(key),
      nonce: nonce,
      aad: aad,
    );
    final out = Uint8List(box.cipherText.length + macLength)
      ..setAll(0, box.cipherText)
      ..setAll(box.cipherText.length, box.mac.bytes);
    return out;
  }

  /// RFC 8439 ChaCha20-Poly1305 Open matching Go's `cipher.AEAD.Open`.
  static Future<Uint8List> openFrame({
    required List<int> key,
    required String hostId,
    required String deviceId,
    required int keyEpoch,
    required Int64 counter,
    required List<int> ciphertextWithTag,
  }) async {
    if (ciphertextWithTag.length < macLength) {
      throw FormatException(
        'Ciphertext too short (${ciphertextWithTag.length} bytes)',
      );
    }
    final nonce = buildFrameNonce(keyEpoch: keyEpoch, counter: counter);
    final aad = buildFrameAad(
      hostId: hostId,
      deviceId: deviceId,
      keyEpoch: keyEpoch,
      counter: counter,
    );
    final splitAt = ciphertextWithTag.length - macLength;
    final box = SecretBox(
      ciphertextWithTag.sublist(0, splitAt),
      nonce: nonce,
      mac: Mac(ciphertextWithTag.sublist(splitAt)),
    );
    final clear = await _chacha20Poly1305.decrypt(
      box,
      secretKey: SecretKey(key),
      aad: aad,
    );
    return Uint8List.fromList(clear);
  }
}

/// Directional AEAD session keys derived after pairing or reconnect handshake.
class SessionKeys {
  const SessionKeys({required this.c2sKey, required this.s2cKey});

  final Uint8List c2sKey;
  final Uint8List s2cKey;
}

/// Stateful per-connection AEAD cipher enforcing strictly monotonic frame counters.
class FrameCipher {
  FrameCipher({
    required this.keys,
    required this.hostId,
    required this.deviceId,
    this.keyEpoch = 1,
  });

  final SessionKeys keys;
  final String hostId;
  final String deviceId;
  final int keyEpoch;

  Int64 _sendCounter = Int64.ZERO;
  Int64 _lastRecvCounter = Int64.ZERO;

  Int64 get sendCounter => _sendCounter;
  Int64 get lastRecvCounter => _lastRecvCounter;

  /// Encrypts the next client-to-server frame and increments the send counter.
  Future<({int keyEpoch, Int64 counter, Uint8List ciphertext})> encryptClientToServer(
    List<int> plaintext,
  ) async {
    _sendCounter += Int64.ONE;
    final counter = _sendCounter;
    final ct = await ConduitCrypto.sealFrame(
      key: keys.c2sKey,
      hostId: hostId,
      deviceId: deviceId,
      keyEpoch: keyEpoch,
      counter: counter,
      plaintext: plaintext,
    );
    return (keyEpoch: keyEpoch, counter: counter, ciphertext: ct);
  }

  /// Decrypts a server-to-client frame, rejecting replay or out-of-order counters.
  Future<Uint8List> decryptServerToClient({
    required int frameKeyEpoch,
    required Int64 counter,
    required List<int> ciphertext,
  }) async {
    if (frameKeyEpoch != keyEpoch) {
      throw StateError(
        'Unexpected key_epoch $frameKeyEpoch (expected $keyEpoch)',
      );
    }
    if (counter != _lastRecvCounter + Int64.ONE) {
      throw StateError(
        'Replay or out-of-order frame counter $counter after $_lastRecvCounter',
      );
    }
    final plaintext = await ConduitCrypto.openFrame(
      key: keys.s2cKey,
      hostId: hostId,
      deviceId: deviceId,
      keyEpoch: frameKeyEpoch,
      counter: counter,
      ciphertextWithTag: ciphertext,
    );
    _lastRecvCounter = counter;
    return plaintext;
  }
}
