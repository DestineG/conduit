import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v3/app.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import 'outbound_priority_queue.dart';
import 'rpc_exception.dart';

mixin ConnectionCommands {
  bool get isConnected;
  Future<void> sendAppEnvelope(AppEnvelope appEnv);
  static const _uuid = Uuid();
  final Map<String, Completer<CommandResult>> pendingCommands = {};

  // Keep each direction occupied until its RPC completes, including after
  // a download consumer has cancelled its local wait.
  final _lanes = <bool, Future<void>>{};
  final _subscriptions = <String, Future<void>>{};
  int _waitingChunks = 0;

  /// Sends a `HostResume` frame to start or resume the durable `(host_epoch, after_rev)`
  /// host projection delta stream.
  Future<void> sendHostResume({
    required String hostEpoch,
    required Int64 afterRev,
    bool includeArchived = false,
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

    final id = command.cmdId;
    if (pendingCommands.containsKey(id)) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_CONFLICT,
        message: '此指令仍在处理中',
      );
    }
    final upload = command.hasUploadBlobChunk();
    final chunk =
        upload || command.hasFetchBlob() || command.hasReadFileChunk();
    // Subscription changes for a session wait for the prior RPC, even
    // when the detach and subsequent attach originate in different views.
    final session = switch (command.whichBody()) {
      Command_Body.attachSession => command.attachSession.sessionId,
      Command_Body.detachSession => command.detachSession.sessionId,
      _ => null,
    };
    final previous = chunk ? _lanes[upload] : _subscriptions[session];
    if (chunk && previous != null && _waitingChunks >= 2) throw queueFull;
    final slot = Completer<void>();
    if (chunk) _lanes[upload] = slot.future;
    if (session != null) _subscriptions[session] = slot.future;
    final completer = Completer<CommandResult>();
    // Disconnect may fail this while still queued or waiting on sink.add.
    completer.future.ignore();
    pendingCommands[id] = completer;
    try {
      if (previous != null) {
        if (chunk) _waitingChunks++;
        await previous;
        if (chunk) _waitingChunks--;
      }
      if (!completer.isCompleted) {
        await sendAppEnvelope(AppEnvelope(command: command));
      }
      return await completer.future.timeout(
        timeout,
        onTimeout: () => throw const ConduitRpcException(
          code: ErrorCode.ERROR_CODE_TIMEOUT,
          message: '指令响应超时',
          retryable: true,
        ),
      );
    } finally {
      if (identical(pendingCommands[id], completer)) pendingCommands.remove(id);
      if (chunk && identical(_lanes[upload], slot.future)) {
        _lanes.remove(upload);
      }
      if (session != null && identical(_subscriptions[session], slot.future)) {
        _subscriptions.remove(session);
      }
      if (chunk || session != null) {
        slot.complete();
      }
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
