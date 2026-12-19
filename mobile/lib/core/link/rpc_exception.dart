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
      message: error.message.isNotEmpty ? error.message : fallbackMessage,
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
  bool get isAccountAuthRequired =>
      code == ErrorCode.ERROR_CODE_ACCOUNT_AUTH_REQUIRED;

  @override
  String toString() => message;
}
