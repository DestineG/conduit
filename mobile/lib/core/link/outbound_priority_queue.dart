import 'dart:async';
import 'dart:collection';

import '../../gen/proto/conduit/v3/app.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import 'rpc_exception.dart';
import 'transport_limits.dart';

enum OutboundPriority { high, normal, bulk }

OutboundPriority priorityFor(AppEnvelope envelope) {
  if (envelope.hasHostResume()) return OutboundPriority.high;
  return switch (envelope.command.whichBody()) {
    Command_Body.decideApproval ||
    Command_Body.cancelTurn ||
    Command_Body.submitInput ||
    Command_Body.respondInput ||
    Command_Body.editQueueItem ||
    Command_Body.moveQueueItem ||
    Command_Body.removeQueueItem ||
    Command_Body.pullQueueItemToDraft ||
    Command_Body.flushQueueItem ||
    Command_Body.setQueuePaused ||
    Command_Body.resolveDispatchConfirmation ||
    Command_Body.detachSession ||
    Command_Body.attachSession => OutboundPriority.high,
    Command_Body.uploadBlobChunk ||
    Command_Body.readFileChunk ||
    Command_Body.fetchBlob ||
    Command_Body.fetchHistoryPage ||
    Command_Body.prepareFileAccess ||
    Command_Body.getImageThumbnail => OutboundPriority.bulk,
    _ => OutboundPriority.normal,
  };
}

typedef _Entry = ({WireEnvelope frame, Completer<void> done});

const queueFull = ConduitRpcException(
  code: ErrorCode.ERROR_CODE_QUOTA_EXHAUSTED,
  message: '发送队列已满，请稍后重试',
  retryable: true,
);

/// One writer owns encryption and sink.add. Unused quota never accumulates.
class OutboundPriorityQueue {
  OutboundPriorityQueue(this._write);
  final Future<void> Function(WireEnvelope) _write;
  final _queues = List.generate(
    kPriorityQueueSlots.length,
    (_) => Queue<_Entry>(),
  );
  final _remaining = List.of(kPriorityQueueWeights);
  bool _running = false;
  bool _closed = false;

  Future<void> enqueue(WireEnvelope frame, OutboundPriority priority) {
    if (_closed) return Future.error(StateError('连接已关闭'));
    final i = priority.index;
    if (_queues[i].length >= kPriorityQueueSlots[i]) {
      return Future.error(queueFull);
    }
    final done = Completer<void>();
    _queues[i].add((frame: frame, done: done));
    if (!_running) {
      _running = true;
      scheduleMicrotask(_drain);
    }
    return done.future;
  }

  _Entry? _next() {
    while (true) {
      for (var i = 0; i < _queues.length; i++) {
        if (_queues[i].isNotEmpty && _remaining[i] > 0) {
          _remaining[i]--;
          return _queues[i].removeFirst();
        }
      }
      _remaining.setAll(0, kPriorityQueueWeights);
      if (_queues.every((q) => q.isEmpty)) return null;
    }
  }

  Future<void> _drain() async {
    while (!_closed) {
      final entry = _next();
      if (entry == null) break;
      try {
        await _write(entry.frame);
        entry.done.complete();
      } catch (e, stack) {
        entry.done.completeError(e, stack);
        close();
      }
    }
    _running = false;
  }

  void close() {
    _closed = true;
    for (final queue in _queues) {
      while (queue.isNotEmpty) {
        queue.removeFirst().done.completeError(StateError('连接已关闭'));
      }
    }
  }
}
