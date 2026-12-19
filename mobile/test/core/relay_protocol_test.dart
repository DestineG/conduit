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

  test('duplicate keys are rejected before map normalization', () {
    expect(
      () => RelayControl.decode('{"v":1,"v":1,"type":"error","code":"busy"}'),
      throwsFormatException,
    );
  });
  test('control messages reject noncanonical binary, versions, fields and timestamps', () {
    final challenge = <String, Object?>{
      'v': 1,
      'type': 'challenge',
      'nonce': i['nonce_b64url'],
      'ts_ms': i['ts_ms'],
      'exp_ms': i['exp_ms'],
      'domain': i['domain'],
      'path': i['client_path'],
    };
    final auth = {
      'v': 1,
      'type': 'client_auth',
      'route_id': expected['route_id'],
      'device_id': i['device_id'],
      'signature': expected['client_auth_signature_b64url'],
    };
    for (final m in [
      challenge,
      {...challenge, 'ts_ms': 1, 'exp_ms': 60001},
      auth,
      {'v': 1, 'type': 'ready', 'conn_id': 'AAAAAAAAAAAAAAAAAAAAAA'},
      for (final code in ['denied', 'busy', 'timeout', 'protocol'])
        {'v': 1, 'type': 'error', 'code': code},
    ]) {
      expect(RelayControl.decode(jsonEncode(m)).fields, m);
      expect(
        RelayControl.fromJson(Map.fromEntries(m.entries.toList().reversed))
            .encode(),
        jsonEncode(m),
      );
      for (final key in m.keys) {
        expect(
          () => RelayControl.fromJson({...m}..remove(key)),
          throwsFormatException,
        );
      }
      for (final key in [
        'extra',
        'message',
        'host_id',
        'nonce',
        'ts_ms',
        'exp_ms',
        'route_id',
      ]) {
        if (!m.containsKey(key)) {
          expect(
            () => RelayControl.decode(jsonEncode({...m, key: 'unexpected'})),
            throwsFormatException,
          );
        }
      }
    }
    for (final bad in [
      {...challenge, 'domain': 'Relay.Example'},
      {...challenge, 'path': '/relay/host'},
      {...challenge, 'nonce': 'abc'},
      {...challenge, 'nonce': "${i['nonce_b64url']}="},
      {...challenge, 'exp_ms': 1 << 53},
      {...challenge, 'ts_ms': 1, 'exp_ms': 60002},
      {...challenge, 'ts_ms': 0, 'exp_ms': 1},
      {...challenge, 'ts_ms': '1'},
      {...challenge, 'exp_ms': i['ts_ms']},
      {...auth, 'route_id': expected['route_id'].toString().toUpperCase()},
      {...auth, 'device_id': 'abc'},
      {'v': 1, 'type': 'ready', 'conn_id': 'abc'},
      {'v': 1, 'type': 'error', 'code': 'other'},
    ]) {
      expect(() => RelayControl.fromJson(bad), throwsFormatException);
    }
    for (final change in [
      {'v': 2},
      {'type': 'unknown'},
      {'extra': true},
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
