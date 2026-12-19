import '../link/transport_limits.dart';

/// Decoded result of a 10-character Crockford Base32 Conduit connection short code.
class DecodedShortCode {
  const DecodedShortCode({
    required this.ip,
    required this.port,
    required this.pin,
  });

  final String ip;
  final int port;
  final String pin;
}

class ShortCodeException implements Exception {
  const ShortCodeException(this.message);
  final String message;

  @override
  String toString() => message;
}

/// 50-bit Crockford Base32 codec for Conduit connection short codes (`XXXXX-XXXXX`).
///
/// Bit layout (MSB -> LSB):
/// - Bits 49..48 (2b)  prefix:
///     0 = 192.168.0.0/16
///     1 = 172.16.0.0/12  (second octet = 16 + ((host >> 16) & 0xF))
///     2 = 10.0.0.0/8
///     3 = 100.64.0.0/10  (second octet = 64 + ((host >> 16) & 0x3F))
/// - Bits 47..24 (24b) host_bits
/// - Bits 23..4  (20b) pin (0..999999)
/// - Bits 3..0   (4b)  crc4 over top 46 bits (MSB-first, poly=0x03, 4 zero bits appended)
class ShortCodeCodec {
  ShortCodeCodec._();

  static const int defaultPort = kDefaultWsPort;
  static const String alphabet = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';

  static final Map<int, int> _decodeMap = _buildDecodeMap();

  static Map<int, int> _buildDecodeMap() {
    final map = <int, int>{};
    for (var i = 0; i < alphabet.length; i++) {
      map[alphabet.codeUnitAt(i)] = i;
    }
    // Crockford aliases: O->0, I->1, L->1
    map['O'.codeUnitAt(0)] = 0;
    map['I'.codeUnitAt(0)] = 1;
    map['L'.codeUnitAt(0)] = 1;
    return map;
  }

  /// Computes CRC-4 over the 46-bit payload (MSB-first, poly=0x03, 4 trailing zero bits).
  static int computeCrc4(int payload46) {
    var crc = 0;
    for (var i = 45; i >= 0; i--) {
      final bit = (payload46 >> i) & 1;
      final top = (crc >> 3) & 1;
      crc = ((crc << 1) & 0xF) | bit;
      if (top != 0) {
        crc ^= 0x03;
      }
    }
    for (var i = 0; i < 4; i++) {
      final top = (crc >> 3) & 1;
      crc = (crc << 1) & 0xF;
      if (top != 0) {
        crc ^= 0x03;
      }
    }
    return crc & 0xF;
  }

  /// Encodes a supported private/CGNAT IPv4, port, and 6-digit PIN into `XXXXX-XXXXX[:port]`.
  static String encode(String ip, int port, String pin) {
    final parts = ip.trim().split('.');
    if (parts.length != 4) {
      throw const ShortCodeException('仅支持私网 IPv4 地址编码');
    }
    final octets = parts.map((p) => int.tryParse(p) ?? -1).toList();
    if (octets.any((o) => o < 0 || o > 255)) {
      throw const ShortCodeException('无效的 IPv4 地址');
    }
    if (port <= 0 || port > 65535) {
      throw const ShortCodeException('无效的端口号');
    }
    final cleanPin = pin.replaceAll(RegExp(r'[\s\-]'), '');
    if (!RegExp(r'^\d{6}$').hasMatch(cleanPin)) {
      throw const ShortCodeException('PIN 必须为 6 位数字');
    }
    final pinVal = int.parse(cleanPin);

    int prefix;
    int hostBits;
    final a = octets[0], b = octets[1], c = octets[2], d = octets[3];
    if (a == 192 && b == 168) {
      prefix = 0;
      hostBits = (c << 8) | d;
    } else if (a == 172 && b >= 16 && b <= 31) {
      prefix = 1;
      hostBits = ((b - 16) << 16) | (c << 8) | d;
    } else if (a == 10) {
      prefix = 2;
      hostBits = (b << 16) | (c << 8) | d;
    } else if (a == 100 && b >= 64 && b <= 127) {
      prefix = 3;
      hostBits = ((b - 64) << 16) | (c << 8) | d;
    } else {
      throw const ShortCodeException(
        '仅支持 192.168/16、172.16/12、10/8、100.64/10 私网段',
      );
    }

    final payload46 = (prefix << 44) | (hostBits << 20) | pinVal;
    final crc = computeCrc4(payload46);
    final val50 = (payload46 << 4) | crc;

    final chars = List<String>.filled(10, '0');
    var tmp = val50;
    for (var i = 9; i >= 0; i--) {
      chars[i] = alphabet[tmp & 0x1F];
      tmp >>= 5;
    }
    final formatted =
        '${chars.sublist(0, 5).join()}-${chars.sublist(5).join()}';
    return port == defaultPort ? formatted : '$formatted:$port';
  }

  /// Decodes a 10-character Crockford Base32 short code (with optional `:port`).
  /// Throws [ShortCodeException] immediately on invalid characters or CRC mismatch.
  static DecodedShortCode decode(String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) {
      throw const ShortCodeException('请输入配对码');
    }

    var codePart = trimmed;
    var port = defaultPort;
    final colonIdx = trimmed.lastIndexOf(':');
    if (colonIdx > 0) {
      final portStr = trimmed.substring(colonIdx + 1).trim();
      final parsedPort = int.tryParse(portStr);
      if (parsedPort == null || parsedPort <= 0 || parsedPort > 65535) {
        throw const ShortCodeException('端口号格式无效');
      }
      port = parsedPort;
      codePart = trimmed.substring(0, colonIdx);
    }

    final cleaned = codePart.replaceAll(RegExp(r'[\s\-]'), '').toUpperCase();
    if (cleaned.length != 10) {
      throw const ShortCodeException('连接短码长度应为 10 位');
    }

    var val50 = 0;
    for (var i = 0; i < 10; i++) {
      final digit = _decodeMap[cleaned.codeUnitAt(i)];
      if (digit == null) {
        throw const ShortCodeException('配对码校验失败，请检查是否输错字符');
      }
      val50 = (val50 << 5) | digit;
    }

    final payload46 = val50 >> 4;
    final gotCrc = val50 & 0xF;
    final expectedCrc = computeCrc4(payload46);
    if (gotCrc != expectedCrc) {
      throw const ShortCodeException('配对码校验失败，请检查是否输错字符');
    }

    final prefix = (payload46 >> 44) & 0x3;
    final hostBits = (payload46 >> 20) & 0xFFFFFF;
    final pinVal = payload46 & 0xFFFFF;
    if (pinVal > 999999) {
      throw const ShortCodeException('配对码校验失败，请检查是否输错字符');
    }

    final c = (hostBits >> 8) & 0xFF;
    final d = hostBits & 0xFF;
    String ip;
    switch (prefix) {
      case 0:
        if (((hostBits >> 16) & 0xFF) != 0) {
          throw const ShortCodeException('配对码校验失败，请检查是否输错字符');
        }
        ip = '192.168.$c.$d';
      case 1:
        final b = 16 + ((hostBits >> 16) & 0xF);
        ip = '172.$b.$c.$d';
      case 2:
        final b = (hostBits >> 16) & 0xFF;
        ip = '10.$b.$c.$d';
      case 3:
        final b = 64 + ((hostBits >> 16) & 0x3F);
        ip = '100.$b.$c.$d';
      default:
        throw const ShortCodeException('配对码校验失败，请检查是否输错字符');
    }

    return DecodedShortCode(
      ip: ip,
      port: port,
      pin: pinVal.toString().padLeft(6, '0'),
    );
  }
}

enum UniversalPairKind { pairingUri, shortCode, pinOnly, ipAndPin }

/// Unified parser for the single smart input box on the minimal pairing page.
class UniversalPairInput {
  const UniversalPairInput._({
    required this.kind,
    this.uri,
    this.ip,
    this.port,
    this.pin,
  });

  final UniversalPairKind kind;
  final String? uri;
  final String? ip;
  final int? port;
  final String? pin;

  static final RegExp _ipv4PinRegex = RegExp(
    r'^(\d{1,3}(?:\.\d{1,3}){3})(?::(\d{1,5}))?[\s,/]+(\d{3}[-\s]?\d{3})$',
  );

  /// Parses any of the 4 supported formats:
  /// 1. `conduit://pair?...`
  /// 2. `IP[:port] 6-digit-PIN` (e.g. `192.168.1.10 482915`)
  /// 3. 6-digit PIN only (e.g. `482915` or `482-915`)
  /// 4. 10-char Crockford Base32 short code (e.g. `7K3M9-P4Q2W` or `7K3M9-P4Q2W:18421`)
  static UniversalPairInput parse(String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) {
      throw const ShortCodeException('请输入配对码');
    }

    // 1. Full pairing URI
    if (trimmed.startsWith('conduit://pair')) {
      return UniversalPairInput._(
        kind: UniversalPairKind.pairingUri,
        uri: trimmed,
      );
    }

    // 2. IP[:port] + 6-digit PIN
    final ipMatch = _ipv4PinRegex.firstMatch(trimmed);
    if (ipMatch != null) {
      final ip = ipMatch.group(1)!;
      final portStr = ipMatch.group(2);
      final port = portStr != null
          ? (int.tryParse(portStr) ?? -1)
          : ShortCodeCodec.defaultPort;
      if (port <= 0 || port > 65535) {
        throw const ShortCodeException('端口号格式无效');
      }
      final octets = ip.split('.').map(int.tryParse).toList();
      if (octets.any((o) => o == null || o < 0 || o > 255)) {
        throw const ShortCodeException('IP 地址格式无效');
      }
      final pin = ipMatch.group(3)!.replaceAll(RegExp(r'[\s\-]'), '');
      return UniversalPairInput._(
        kind: UniversalPairKind.ipAndPin,
        ip: ip,
        port: portStr == null ? null : port,
        pin: pin,
      );
    }

    // 3. Pure 6-digit PIN
    final strippedDigits = trimmed.replaceAll(RegExp(r'[\s\-]'), '');
    if (RegExp(r'^\d{6}$').hasMatch(strippedDigits)) {
      return UniversalPairInput._(
        kind: UniversalPairKind.pinOnly,
        pin: strippedDigits,
      );
    }

    // 4. 10-char Crockford Base32 short code (with optional :port)
    final decoded = ShortCodeCodec.decode(trimmed);
    return UniversalPairInput._(
      kind: UniversalPairKind.shortCode,
      ip: decoded.ip,
      port: trimmed.contains(':') ? decoded.port : null,
      pin: decoded.pin,
    );
  }
}

/// Formats the first 8 hex chars of an Ed25519 fingerprint as `A1B2-C3D4`.
String formatShortFingerprint(String hexOrId) {
  final cleaned = hexOrId.replaceAll(RegExp(r'[^0-9a-fA-F]'), '').toUpperCase();
  if (cleaned.length < 8) return cleaned;
  return '${cleaned.substring(0, 4)}-${cleaned.substring(4, 8)}';
}
