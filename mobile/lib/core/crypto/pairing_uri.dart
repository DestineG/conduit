import 'dart:convert';
import 'dart:typed_data';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import 'conduit_crypto.dart';

/// Exception thrown when a `conduit://pair?...` URI is malformed or invalid.
class PairingUriException implements Exception {
  const PairingUriException(this.message);
  final String message;

  @override
  String toString() => 'PairingUriException: $message';
}

/// Parses and encodes `conduit://pair?v=1&data=<base64url_nopad>` pairing URIs.
class PairingUriCodec {
  PairingUriCodec._();

  /// Encodes a [PairingTicket] into a canonical unpadded base64url pairing URI.
  static String encode(PairingTicket ticket) {
    final raw = ticket.writeToBuffer();
    final encoded = base64Url.encode(raw).replaceAll('=', '');
    return 'conduit://pair?v=${ticket.version == 0 ? 1 : ticket.version}&data=$encoded';
  }

  /// Parses and validates a `conduit://pair?v=1&data=...` URI.
  static Future<PairingTicket> parse(String rawInput) async {
    final trimmed = rawInput.trim().replaceAll(RegExp(r'\s+'), '');
    if (trimmed.isEmpty) {
      throw const PairingUriException('配对 URI 不能为空');
    }

    final Uri uri;
    try {
      uri = Uri.parse(trimmed);
    } on FormatException catch (e) {
      throw PairingUriException('URI 格式无效: ${e.message}');
    }

    if (uri.scheme != 'conduit' || uri.host != 'pair') {
      throw PairingUriException(
        '无效的协议前缀，期望 conduit://pair，实际为 ${uri.scheme}://${uri.host}',
      );
    }

    final vParam = uri.queryParameters['v'];
    if (vParam != null &&
        vParam.isNotEmpty &&
        vParam != '1' &&
        vParam != '2' &&
        vParam != '3') {
      throw PairingUriException('不支持的配对协议版本: v=$vParam');
    }

    final dataParam = uri.queryParameters['data'];
    if (dataParam == null || dataParam.isEmpty) {
      throw const PairingUriException('缺少 data 参数');
    }

    final Uint8List rawBytes;
    try {
      final normalized = base64Url.normalize(dataParam);
      rawBytes = base64Url.decode(normalized);
    } on FormatException catch (e) {
      throw PairingUriException('Base64URL 解码失败: ${e.message}');
    }

    final PairingTicket ticket;
    try {
      ticket = PairingTicket.fromBuffer(rawBytes);
    } catch (e) {
      throw PairingUriException('Protobuf PairingTicket 解析失败: $e');
    }

    if (ticket.version != 0 &&
        ticket.version != 1 &&
        ticket.version != 2 &&
        ticket.version != 3) {
      throw PairingUriException('不支持的票据版本: ${ticket.version}');
    }
    if (ticket.hostEd25519Pub.length != 32) {
      throw PairingUriException(
        '主机公钥长度异常: ${ticket.hostEd25519Pub.length} 字节（期望 32）',
      );
    }
    if (ticket.pairingSecret.length != 32) {
      throw PairingUriException(
        '配对密钥长度异常: ${ticket.pairingSecret.length} 字节（期望 32）',
      );
    }
    final expectedHostId =
        await ConduitCrypto.deriveEntityId(ticket.hostEd25519Pub);
    if (ticket.hostId != expectedHostId) {
      throw PairingUriException(
        '主机 ID 校验失败（公钥指纹不匹配）',
      );
    }
    if (ticket.endpoints.isEmpty) {
      throw const PairingUriException('配对票据未包含任何可用主机端点');
    }

    return ticket;
  }
}
