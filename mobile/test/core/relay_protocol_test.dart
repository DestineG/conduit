import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/link/relay_protocol.dart';
import 'package:cryptography/cryptography.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final vector = jsonDecode(
    File('../docs/relay-test-vector.json').readAsStringSync(),
  );
  final i = vector['inputs'], expected = vector['expected'];
  test('Relay v1 canonical transcript, route and Ed25519 vector', () async {
    final route = await deriveRelayRouteId(
      i['domain'],
      i['host_id'],
      i['device_id'],
    );
    expect(route, expected['route_id']);
    final message = clientAuthTranscript(
      domain: i['domain'],
      hostId: i['host_id'],
      deviceId: i['device_id'],
      routeId: route,
      nonce: i['nonce_b64url'],
      tsMs: i['ts_ms'],
      expMs: i['exp_ms'],
    );
    expect(message.length, 290);
    final hash = ConduitCrypto.bytesToHex((await Sha256().hash(message)).bytes);
    expect(hash, expected['client_auth_transcript_sha256_hex']);
    expect(
      hash,
      '9f3138a809b6dd84078d9ae345d707027cf9ee3dff1178531b6c822225be5a22',
    );
    final signature = await signClientAuth(
      keyPair: await ConduitCrypto.ed25519KeyPairFromSeed(
        ConduitCrypto.hexToBytes(i['device_ed25519_seed_hex']),
      ),
      domain: i['domain'],
      hostId: i['host_id'],
      deviceId: i['device_id'],
      routeId: route,
      nonce: i['nonce_b64url'],
      tsMs: i['ts_ms'],
      expMs: i['exp_ms'],
    );
    expect(signature, expected['client_auth_signature_b64url']);
    expect(
      signature,
      'joxzRj1AYfEPJiDRxJM3wJD9z0LTJwOf70tH--BWCzBQNnV-6yegJa5FE0hXXjAgks-aww-6hi8_vIIOB8IyBQ',
    );
  });

  test('control messages reject noncanonical binary, versions, fields and timestamps', () {
    final challenge = <String, Object?>{
      'v': 1,
      'type': 'challenge',
      'nonce': i['nonce_b64url'],
      'ts_ms': i['ts_ms'],
      'exp_ms': i['exp_ms'],
    };
    final auth = {
      ...challenge,
      'type': 'client_auth',
      'host_id': i['host_id'],
      'device_id': i['device_id'],
      'route_id': expected['route_id'],
      'signature': expected['client_auth_signature_b64url'],
    };
    for (final m in [
      challenge,
      auth,
      {'v': 1, 'type': 'ready'},
      {'v': 1, 'type': 'error', 'code': 'busy'},
    ]) {
      expect(RelayControl.decode(RelayControl.fromJson(m).encode()).fields, m);
    }
    for (final change in [
      {'v': 2},
      {'type': 'unknown'},
      {'extra': true},
      {'nonce': "${i['nonce_b64url']}="},
      {'ts_ms': '1'},
      {'exp_ms': 1},
      {'signature': 'abc'},
      {'route_id': 'x'},
    ]) {
      expect(
        () => RelayControl.fromJson({...auth, ...change}),
        throwsFormatException,
      );
    }
  });
}
