import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v3/app.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import 'rpc_exception.dart';

mixin ConnectionCommands {
  bool get isConnected;
  Future<void> sendAppEnvelope(AppEnvelope appEnv);
  static const _uuid = Uuid();
  final Map<String, Completer<CommandResult>> pendingCommands = {};

  /// Sends a `HostResume` frame to start or resume the durable `(host_epoch, after_rev)`
  /// host projection delta stream.
  Future<void> sendHostResume({
    required String hostEpoch,
    required Int64 afterRev,
    bool includeArchived = true,
  }) async {
    if (!isConnected) return;
    await sendAppEnvelope(
      AppEnvelope(
        hostResume: HostResume(
          hostEpoch: hostEpoch,
          afterRev: afterRev,
          includeArchived: includeArchived,
        ),
      ),
    );
  }

  /// Sends an encrypted `Command` inside `AppEnvelope` and awaits its correlated `CommandResult`.
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (!isConnected) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '尚未连接到主机',
        retryable: true,
      );
    }
    if (command.cmdId.isEmpty) {
      command.cmdId = _uuid.v4();
    }
    if (command.sentAtMs == Int64.ZERO) {
      command.sentAtMs = Int64(DateTime.now().millisecondsSinceEpoch);
    }

    final completer = Completer<CommandResult>();
    pendingCommands[command.cmdId] = completer;

    try {
      await sendAppEnvelope(AppEnvelope(command: command));
      return await completer.future.timeout(
        timeout,
        onTimeout: () {
          pendingCommands.remove(command.cmdId);
          throw const ConduitRpcException(
            code: ErrorCode.ERROR_CODE_TIMEOUT,
            message: '指令响应超时',
            retryable: true,
          );
        },
      );
    } catch (_) {
      pendingCommands.remove(command.cmdId);
      rethrow;
    }
  }

  /// Sends [command] and throws a typed [ConduitRpcException] if `!res.ok`.
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
    String fallbackError = '操作失败',
  }) async {
    final res = await sendCommand(command, timeout: timeout);
    if (!res.ok) {
      throw ConduitRpcException.fromProtocolError(
        res.hasError() ? res.error : null,
        fallbackMessage: fallbackError,
      );
    }
    return res;
  }

  /// Sends an encrypted `EventAck` for session seq and/or host projection rev.
  Future<void> sendEventAck({
    String sessionId = '',
    Int64? ackedSeq,
    String hostEpoch = '',
    Int64? hostAckedRev,
  }) async {
    if (!isConnected) return;
    await sendAppEnvelope(
      AppEnvelope(
        eventAck: EventAck(
          sessionId: sessionId,
          ackedSeq: ackedSeq ?? Int64.ZERO,
          hostEpoch: hostEpoch,
          hostAckedRev: hostAckedRev ?? Int64.ZERO,
        ),
      ),
    );
  }
}
