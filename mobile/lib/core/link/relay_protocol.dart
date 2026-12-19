import 'dart:convert';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';

import '../crypto/conduit_crypto.dart';

Uint8List _transcript(String type, String domain, List<String> args) {
  // The frozen Go/Dart vector length-prefixes the protocol prefix too.
  final bytes = BytesBuilder()..add(ConduitCrypto.lpString('conduit-relay-v1'));
  for (final field in [type, domain, '/relay/client', ...args]) {
    bytes.add(ConduitCrypto.lpString(field));
  }
  return bytes.takeBytes();
}

Future<String> deriveRelayRouteId(
  String domain,
  String hostId,
  String deviceId,
) async {
  final hash = await Sha256().hash(
    _transcript('route', domain, [hostId, deviceId]),
  );
  return ConduitCrypto.bytesToHex(hash.bytes);
}

Uint8List clientAuthTranscript({
  required String domain,
  required String hostId,
  required String routeId,
  required String deviceId,
  required String nonce,
  required int tsMs,
  required int expMs,
}) => _transcript('client_auth', domain, [
  hostId,
  routeId,
  deviceId,
  nonce,
  '$tsMs',
  '$expMs',
]);

String _encode(List<int> bytes) => base64Url.encode(bytes).replaceAll('=', '');

Future<String> signClientAuth({
  required SimpleKeyPair keyPair,
  required String domain,
  required String hostId,
  required String routeId,
  required String deviceId,
  required String nonce,
  required int tsMs,
  required int expMs,
}) async {
  final message = clientAuthTranscript(
    domain: domain,
    hostId: hostId,
    routeId: routeId,
    deviceId: deviceId,
    nonce: nonce,
    tsMs: tsMs,
    expMs: expMs,
  );
  return _encode(
    await ConduitCrypto.ed25519Sign(keyPair: keyPair, message: message),
  );
}

enum RelayType { challenge, clientAuth, ready, error }

/// Only validated, flat v1 control messages can be encoded.
class RelayControl {
  RelayControl._(this.type, this.fields);
  final RelayType type;
  final Map<String, Object?> fields;

  String encode() => jsonEncode(fields);

  factory RelayControl.decode(String frame) {
    final obj = jsonDecode(frame);
    if (obj is! Map<String, dynamic>) {
      throw const FormatException('Expected relay object');
    }
    return RelayControl.fromJson(obj);
  }

  factory RelayControl.fromJson(Map<String, Object?> obj) {
    Never invalid(String key) => throw FormatException('Invalid relay $key');
    if (obj['v'] is! int || obj['v'] != 1) invalid('version');
    String string(String key) {
      final value = obj[key];
      if (value is! String || value.trim().isEmpty) invalid(key);
      return value;
    }

    int timestamp(String key) {
      final value = obj[key];
      if (value is! int || value <= 0) invalid(key);
      return value;
    }

    void binary(String key, int size) {
      final value = string(key);
      final data = base64Url.decode(base64Url.normalize(value));
      if (data.length != size || _encode(data) != value) invalid(key);
    }

    void hex(String key, int size) {
      final value = string(key);
      if (value.length != size || value.contains(RegExp('[^0-9a-f]'))) {
        invalid(key);
      }
    }

    final type = switch (string('type')) {
      'challenge' => RelayType.challenge,
      'client_auth' => RelayType.clientAuth,
      'ready' => RelayType.ready,
      'error' => RelayType.error,
      _ => invalid('type'),
    };
    final allowed = {'v', 'type'};
    switch (type) {
      case RelayType.challenge:
      case RelayType.clientAuth:
        allowed.addAll(['nonce', 'ts_ms', 'exp_ms']);
        binary('nonce', 32);
        if (timestamp('exp_ms') <= timestamp('ts_ms')) invalid('expiry');
        if (type == RelayType.clientAuth) {
          allowed.addAll(['host_id', 'route_id', 'device_id', 'signature']);
          hex('host_id', 32);
          hex('route_id', 64);
          hex('device_id', 32);
          binary('signature', 64);
        }
      case RelayType.ready:
        allowed.add('route_id');
        if (obj.containsKey('route_id')) hex('route_id', 64);
      case RelayType.error:
        allowed.addAll(['code', 'message']);
        string('code');
        if (obj.containsKey('message')) string('message');
    }
    if (!allowed.containsAll(obj.keys)) invalid('field');
    return RelayControl._(type, Map.unmodifiable(obj));
  }
}
