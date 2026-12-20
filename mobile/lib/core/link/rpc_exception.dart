import 'dart:convert';

import '../../gen/proto/conduit/wire/v1/wire.pb.dart';

bool isDirectoryTooLarge(String detailJson) {
  if (detailJson.isEmpty) return false;
  try {
    final details = jsonDecode(detailJson);
    return details is Map && details['reason'] == 'directory_too_large';
  } on FormatException {
    return false;
  }
}

const directoryTooLargeMessage = '会话目录过大，请改用局域网直连或关闭已归档会话筛选后刷新。';

/// Strongly-typed RPC / handshake error thrown by L1 Link.
/// UI and callers MUST switch on [code] instead of matching substrings.
class ConduitRpcException implements Exception {
  const ConduitRpcException({
    required this.code,
    required this.message,
    this.retryable = false,
    this.detailJson = '',
  });

  factory ConduitRpcException.fromProtocolError(
    ProtocolError? error, {
    String fallbackMessage = '操作失败',
  }) {
    if (error == null) {
      return ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: fallbackMessage,
      );
    }
    return ConduitRpcException(
      code: error.code,
      message: error.code == ErrorCode.ERROR_CODE_ACCOUNT_AUTH_REQUIRED
          ? '请在桌面端登录'
          : error.code == ErrorCode.ERROR_CODE_UPGRADE_REQUIRED
          ? '请将手机应用和电脑端网关升级到 3.7.0 或更高版本，配对将保留'
          : error.message.isNotEmpty
          ? error.message
          : fallbackMessage,
      retryable: error.retryable,
      detailJson: error.detailJson,
    );
  }

  final ErrorCode code;
  final String message;
  final bool retryable;
  final String detailJson;

  bool get isUpgradeRequired => code == ErrorCode.ERROR_CODE_UPGRADE_REQUIRED;
  bool get isUnauthorized => code == ErrorCode.ERROR_CODE_UNAUTHORIZED;
  bool get isForbidden => code == ErrorCode.ERROR_CODE_FORBIDDEN;
  bool get isNotFound => code == ErrorCode.ERROR_CODE_NOT_FOUND;
  bool get isConflict => code == ErrorCode.ERROR_CODE_CONFLICT;
  bool get isInvalidArgument => code == ErrorCode.ERROR_CODE_INVALID_ARGUMENT;
  bool get isQuotaExhausted => code == ErrorCode.ERROR_CODE_QUOTA_EXHAUSTED;
  bool get isDesktopAuthRequired =>
      code == ErrorCode.ERROR_CODE_ACCOUNT_AUTH_REQUIRED;

  @override
  String toString() => message;
}

const upgradeGateway = ConduitRpcException(
  code: ErrorCode.ERROR_CODE_UPGRADE_REQUIRED,
  message: '请升级电脑端网关至 3.7.0 或更高版本，配对将保留',
);
bool? compatibleGateway(String version) {
  final m = RegExp(r'^v?(\d+)\.(\d+)\.(\d+)(?:[-+].*)?$')
      .firstMatch(version.trim());
  if (m == null) return null;
  final major = int.tryParse(m[1]!);
  final minor = int.tryParse(m[2]!);
  if (major == null || minor == null) return null;
  return major > 3 || major == 3 && minor >= 7;
}
