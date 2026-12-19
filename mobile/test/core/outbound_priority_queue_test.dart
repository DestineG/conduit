import 'dart:async';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/outbound_priority_queue.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/app.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

class _Connection extends ConduitConnection {
  final sent = <String>[];
  @override
  bool get isConnected => true;
  @override
  Future<void> sendAppEnvelope(AppEnvelope appEnv) async {
    sent.add(appEnv.command.cmdId);
  }

  void ack(String id) =>
      pendingCommands.remove(id)!.complete(CommandResult(ok: true));
}

void main() {
  test(
    'urgent frames overtake queued chunks, sealing strictly in write order',
    () async {
      final cipher = FrameCipher(
        hostId: 'h',
        deviceId: 'd',
        keys: SessionKeys(c2sKey: Uint8List(32), s2cKey: Uint8List(32)),
      );
      final ids = <String>[];
      final counters = <int>[];
      final busy = Completer<void>();
      final writer = OutboundPriorityQueue((frame) async {
        if (ids.isEmpty) await busy.future;
        final sealed = await cipher.encryptClientToServer(
          frame.writeToBuffer(),
        );
        ids.add(frame.traceId);
        counters.add(sealed.counter.toInt());
      });
      Future<void> rpc(String id, Command command) {
        final app = AppEnvelope(command: command);
        return writer.enqueue(
          WireEnvelope(traceId: id, appPayload: app.writeToBuffer()),
          priorityFor(app),
        );
      }

      Future<void> upload(String id) =>
          rpc(id, Command(uploadBlobChunk: UploadBlobChunkRequest()));
      final first = upload('a');
      await Future<void>.delayed(Duration.zero);
      final rest = [
        upload('b'),
        upload('c'),
        rpc('decide', Command(decideApproval: DecideApprovalRequest())),
        writer.enqueue(
          WireEnvelope(
            traceId: 'ping',
            ping: Ping(nonce: Int64.ONE),
          ),
          OutboundPriority.high,
        ),
      ];
      busy.complete();
      await Future.wait([first, ...rest]);
      expect(ids, ['a', 'decide', 'ping', 'b', 'c']);
      expect(counters, [1, 2, 3, 4, 5]);
    },
  );
  test(
    'detach precedes attach and approval preempts eight thumbnails',
    () async {
      final ids = <String>[];
      final q = OutboundPriorityQueue((frame) async => ids.add(frame.traceId));
      Future<void> send(String id, Command command) => q.enqueue(
        WireEnvelope(traceId: id),
        priorityFor(AppEnvelope(command: command)),
      );
      await Future.wait([
        for (var i = 0; i < 8; i++)
          send(
            'thumb$i',
            Command(getImageThumbnail: GetImageThumbnailRequest()),
          ),
        send(
          'detach',
          Command(detachSession: DetachSessionRequest(sessionId: 's')),
        ),
        send(
          'attach',
          Command(attachSession: AttachSessionRequest(sessionId: 's')),
        ),
        send('approve', Command(decideApproval: DecideApprovalRequest())),
      ]);
      expect(ids, [
        'detach',
        'attach',
        'approve',
        for (var i = 0; i < 8; i++) 'thumb$i',
      ]);
    },
  );

  test(
    'bulk allows sixteen queued commands and rejects the seventeenth',
    () async {
      final q = OutboundPriorityQueue((_) async {});
      Future<void> enqueue() =>
          q.enqueue(WireEnvelope(), OutboundPriority.bulk);
      final pending = List.generate(16, (_) => enqueue());
      await expectLater(enqueue(), throwsA(same(queueFull)));
      await Future.wait(pending);
    },
  );

  test('subscription RPCs serialize independently per session', () async {
    final c = _Connection();
    addTearDown(c.dispose);
    final detach = c.sendCommand(
      Command(
        cmdId: 'd',
        detachSession: DetachSessionRequest(sessionId: 's'),
      ),
    );
    final attach = c.sendCommand(
      Command(
        cmdId: 'a',
        attachSession: AttachSessionRequest(sessionId: 's'),
      ),
    );
    final other = c.sendCommand(
      Command(
        cmdId: 'b',
        attachSession: AttachSessionRequest(sessionId: 'other'),
      ),
    );
    expect(c.sent, ['d', 'b']);
    c.ack('d');
    await detach;
    await Future<void>.delayed(Duration.zero);
    expect(c.sent, ['d', 'b', 'a']);
    c.ack('a');
    c.ack('b');
    await Future.wait([attach, other]);
  });

  test('all tiers receive 8:4:1 service under pressure', () async {
    final ids = <String>[];
    final q = OutboundPriorityQueue((f) async {
      ids.add(f.traceId);
    });
    await Future.wait([
      for (final p in OutboundPriority.values)
        for (int i = 0; i < [16, 8, 2][p.index]; i++)
          q.enqueue(WireEnvelope(traceId: p.name[0]), p),
    ]);
    expect(ids.join(), 'hhhhhhhhnnnnbhhhhhhhhnnnnb');
  });

  test('each transfer direction waits for its own ACK and duplicate IDs fail cleanly', () async {
    final c = _Connection();
    Command up(String id) =>
        Command(cmdId: id, uploadBlobChunk: UploadBlobChunkRequest());
    final one = c.sendCommand(up('1'));
    final two = c.sendCommand(up('2'));
    final down = c.sendCommand(
      Command(cmdId: '3', fetchBlob: FetchBlobRequest()),
    );
    final read = c.sendCommand(
      Command(cmdId: '4', readFileChunk: ReadFileChunkRequest()),
    );
    await expectLater(
      c.sendCommand(up('1')),
      throwsA(
        isA<ConduitRpcException>().having(
          (e) => e.isConflict,
          'conflict',
          true,
        ),
      ),
    );
    expect(c.sent, ['1', '3']);
    c.ack('1');
    await one;
    await Future<void>.delayed(Duration.zero);
    expect(c.sent, ['1', '3', '2']);
    c.ack('2');
    c.ack('3');
    await Future.wait([two, down]);
    await Future<void>.delayed(Duration.zero);
    expect(c.sent.last, '4');
    c.ack('4');
    await read;
    await c.dispose();
  });
}
