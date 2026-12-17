import 'dart:async';

import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

class _Link extends ConduitConnection {
  final requests = <AttachSessionRequest>[];
  Completer<CommandResult>? delayed;
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    requests.add(command.attachSession);
    return delayed?.future ??
        Future.value(
          CommandResult(
            ok: true,
            attachSession: AttachSessionResponse(willSendSnapshot: true),
          ),
        );
  }
}

SessionSnapshot frame(int seq, String label) => SessionSnapshot(
  snapshotSeq: Int64(seq),
  detail: SessionDetail(
    headSeq: Int64(seq),
    row: SessionRow(sessionId: 's'),
    pendingInputs: [PendingInput(requestId: label)],
  ),
  items: [Item(itemId: label)],
  queue: QueueState(version: Int64(seq)),
  draft: SessionDraft(text: label),
);

void main() {
  test('stale frame cannot replace any part of an accepted snapshot or advance the cursor', () {
    final m = SessionMirror('s');
    expect(m.applySnapshot(frame(8, 'fresh')), isTrue);
    var writes = 0;
    m.onServerDraftUpdated = (_) => writes++;
    expect(m.applySnapshot(frame(7, 'old')..snapshotSeq = Int64(9)), isFalse);
    expect(m.applySnapshot(frame(10, 'old')..snapshotSeq = Int64(7)), isFalse);
    final result = m.applyEvent(
      SessionEvent(
        seq: Int64(9),
        detailPatch: SessionDetailPatch(
          detail: SessionDetail(headSeq: Int64(7)),
          queue: QueueState(version: Int64(20)),
          draft: SessionDraft(text: 'old'),
        ),
      ),
    );
    expect(result.changed, isFalse);
    expect(m.lastAckedSeq, Int64(8));
    expect(m.draft!.text, 'fresh');
    expect(m.queue!.version, Int64(8));
    expect(m.liveItems.single.itemId, 'fresh');
    expect(m.detail!.pendingInputs.single.requestId, 'fresh');
    expect(writes, 0);
    m.dispose();
  });

  test(
    'gap invalidates replay and requests exactly one full attach without ACK',
    () async {
      final conn = _Link();
      final link = LinkStore(store: InMemoryDeviceStore())
        ..debugSetConnectionState(
          connection: conn,
          status: ConnectionStatus.connected,
        );
      final hub = SessionMirrorHub(linkStore: link);
      await hub.attachSession('s');
      final m = hub.mirrorFor('s')..applySnapshot(frame(4, 'original'));
      m.markReplayComplete(Int64(4));
      for (final seq in [6, 7]) {
        expect(
          m
              .applyEvent(
                SessionEvent(
                  seq: Int64(seq),
                  detailPatch: SessionDetailPatch(
                    draft: SessionDraft(text: 'gap'),
                  ),
                ),
              )
              .changed,
          isFalse,
        );
      }
      expect(m.markReplayComplete(Int64(7)), isFalse);
      expect(m.outOfSync, isTrue);
      expect(m.lastAckedSeq, Int64(4));
      expect(m.draft!.text, 'original');
      expect(conn.requests.length, 2);
      expect(conn.requests.last.preferSnapshot, isTrue);
      expect(conn.requests.last.afterSeq, Int64.ZERO);
      m.applySnapshot(frame(7, 'recovered'));
      expect(m.markReplayComplete(Int64(7)), isTrue);
      expect(m.isReplaying, isFalse);
      expect(m.lastAckedSeq, Int64(7));
      hub.dispose();
      link.dispose();
    },
  );

  test('epoch change clears cached questions and invalidates previous attach response', () async {
    final conn = _Link()..delayed = Completer<CommandResult>();
    final link = LinkStore(store: InMemoryDeviceStore())
      ..debugSetConnectionState(
        connection: conn,
        status: ConnectionStatus.connected,
      );
    final hub = SessionMirrorHub(linkStore: link)..beginConnection('epoch1');
    final m = hub.mirrorFor('s')..applySnapshot(frame(50, 'old'));
    final old = hub.attachSession('s');
    hub.beginConnection('epoch2');
    expect(m.detail, isNull);
    expect(m.draft, isNull);
    expect(m.liveItems, isEmpty);
    expect(m.queue, isNull);
    expect(m.lastAckedSeq, Int64.ZERO);
    expect(m.applySnapshot(frame(1, 'new')), isTrue);
    conn.delayed!.complete(
      CommandResult(
        ok: true,
        attachSession: AttachSessionResponse(detail: frame(51, 'late').detail),
      ),
    );
    await old;
    expect(m.detail!.pendingInputs.single.requestId, 'new');
    hub.dispose();
    link.dispose();
  });
}
