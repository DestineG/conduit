import 'dart:convert';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';

import '../crypto/conduit_crypto.dart';
import 'transport_limits.dart';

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
    // A normal map decode silently overwrites duplicate keys. All v1
    // controls are flat, so count each member before the map is built.
    var members = 0;
    final obj = jsonDecode(
      frame,
      reviver: (key, value) {
        if (key != null) members++;
        return value;
      },
    );
    if (obj is! Map<String, dynamic> || obj.length != members) {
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
      if (value is! int || value <= 0 || value >= 1 << 53) invalid(key);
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
        allowed.addAll(['nonce', 'ts_ms', 'exp_ms', 'domain', 'path']);
        binary('nonce', 32);
        final window = timestamp('exp_ms') - timestamp('ts_ms');
        if (window <= 0 || window > kMaxChallengeWindowMs) invalid('expiry');
        if (!validRelayDomain(string('domain'))) invalid('domain');
        if (string('path') != '/relay/client') invalid('path');
      case RelayType.clientAuth:
        allowed.addAll(['route_id', 'device_id', 'signature']);
        hex('route_id', 64);
        hex('device_id', 32);
        binary('signature', 64);
      case RelayType.ready:
        allowed.add('conn_id');
        binary('conn_id', 16);
      case RelayType.error:
        allowed.add('code');
        if (!const {
          'denied',
          'busy',
          'timeout',
          'protocol',
        }.contains(string('code'))) {
          invalid('code');
        }
    }
    if (!allowed.containsAll(obj.keys)) invalid('field');
    return RelayControl._(
      type,
      Map.unmodifiable({for (final key in allowed) key: obj[key]}),
    );
  }
}

bool validRelayDomain(String domain) =>
    domain.length <= 253 &&
    domain
        .split('.')
        .every(
          (label) =>
              label.isNotEmpty &&
              label.length <= 63 &&
              !label.startsWith('-') &&
              !label.endsWith('-') &&
              !label.contains(RegExp('[^a-z0-9-]')),
        );
