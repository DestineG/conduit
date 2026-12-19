import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../crypto/pairing_uri.dart';
import 'lan_discovery.dart';
import 'rpc_exception.dart';
import 'transport_limits.dart';

typedef PinTicketFetcher = Future<String> Function(
  DiscoveredHost target,
  String pin,
);

Future<PairingTicket> resolvePinTicket(
  DiscoveredHost target,
  String pin,
  PinTicketFetcher pinTicketFetcher,
) async {
  final cleanedPin = pin.replaceAll(RegExp(r'\D'), '');
  if (cleanedPin.length != 6) {
    throw const ConduitRpcException(
      code: ErrorCode.ERROR_CODE_INVALID_ARGUMENT,
      message: '请输入 6 位数字配对码',
    );
  }
  final pairUri = await pinTicketFetcher(target, cleanedPin);
  final ticket = await PairingUriCodec.parse(pairUri);
  if (target.ed25519Fingerprint.isNotEmpty) {
    final fp = ConduitCrypto.bytesToHex(ticket.hostEd25519Pub);
    if (!fp.startsWith(target.ed25519Fingerprint.toLowerCase())) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
        message: '主机公钥指纹与局域网广播不匹配，已拒绝配对',
      );
    }
  }
  return ticket;
}

Future<DiscoveredHost> probePairingTarget(
  String ip,
  int? port,
  HostProber hostProber, {
  int? storedPort,
}) async {
  final beacon = await hostProber(ip, port: LanDiscoveryClient.defaultPort);
  final probed =
      beacon != null &&
          beacon.lanIp == ip &&
          (port == null || beacon.wsPort == port)
      ? beacon
      : null;
  final target = DiscoveredHost(
    version: probed?.version ?? 1,
    hostId: probed?.hostId ?? '',
    displayName: probed?.displayName ?? ip,
    wsPort: port ?? probed?.wsPort ?? storedPort ?? kDefaultWsPort,
    lanIp: ip,
    ed25519Fingerprint: probed?.ed25519Fingerprint ?? '',
    pairingActive: true,
    seenAt: DateTime.now(),
  );
  return target;
}

Future<String> defaultFetchPinTicket(DiscoveredHost target, String pin) async {
  final client = HttpClient()..connectionTimeout = const Duration(seconds: 6);
  try {
    final req = await client.postUrl(Uri.parse(target.pinPairHttpUrl));
    req.headers.contentType = ContentType.json;
    req.write(jsonEncode({'pin': pin}));
    final resp = await req.close().timeout(const Duration(seconds: 6));
    final body = await resp.transform(utf8.decoder).join();
    if (resp.statusCode != HttpStatus.ok) {
      var message = '配对请求失败（HTTP ${resp.statusCode}）';
      if (body.trimLeft().startsWith('{')) {
        try {
          if (jsonDecode(body) case {'error': final String error}) {
            if (error.trim().isNotEmpty) message = error;
          }
        } on FormatException {
          // Proxies can return truncated JSON. Keep the HTTP status.
        }
      }
      throw ConduitRpcException(
        code: ErrorCode.ERROR_CODE_UNAUTHORIZED,
        message: message,
      );
    }
    final decoded = jsonDecode(body);
    if (decoded is! Map<String, dynamic>) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '主机返回了无效的配对响应',
      );
    }
    final uri = (decoded['pair_uri'] as String? ?? '').trim();
    if (uri.isEmpty) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '主机未返回有效的配对 URI',
      );
    }
    return uri;
  } finally {
    client.close(force: true);
  }
}
