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
  Int64? head;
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
            attachSession: AttachSessionResponse(
              willSendSnapshot: true,
              headSeq: head,
            ),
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

  test(
    'same epoch reconnect grants one matching 8 to 7 snapshot rollback',
    () async {
      final conn = _Link()..head = Int64(7);
      final link = LinkStore(store: InMemoryDeviceStore())
        ..debugSetConnectionState(
          connection: conn,
          status: ConnectionStatus.connected,
        );
      final hub = SessionMirrorHub(linkStore: link)..beginConnection('same');
      final m = hub.mirrorFor('s')..applySnapshot(frame(8, 'lost'));
      hub.beginConnection('same');
      expect(m.applySnapshot(frame(7, 'unauthorized')), isFalse);
      await hub.attachSession('s');
      expect(m.isReplaying, isTrue);
      expect(m.markReplayComplete(Int64(7)), isFalse);
      expect(m.applySnapshot(frame(6, 'wrong head')), isFalse);
      expect(m.applySnapshot(frame(8, 'unrelated')), isFalse);
      expect(m.lastAckedSeq, Int64(8));
      final recovered = frame(7, 'committed');
      recovered.detail.pendingInputs.clear();
      expect(m.applySnapshot(recovered), isTrue);
      expect(m.markReplayComplete(Int64(7)), isTrue);
      expect(m.isReplaying, isFalse);
      expect(m.lastAckedSeq, Int64(7));
      expect(m.detail!.headSeq, Int64(7));
      expect(m.detail!.pendingInputs, isEmpty);
      expect(m.liveItems.single.itemId, 'committed');
      expect(m.queue!.version, Int64(7));
      expect(m.draft!.text, 'committed');
      expect(m.applySnapshot(frame(6, 'stale')), isFalse);
      expect(
        m
            .applyEvent(
              SessionEvent(
                seq: Int64(8),
                detailPatch: SessionDetailPatch(
                  detail: frame(6, 'stale').detail,
                ),
              ),
            )
            .changed,
        isFalse,
      );
      expect(m.lastAckedSeq, Int64(7));
      expect(
        m
            .applyEvent(
              SessionEvent(
                seq: Int64(9),
                detailPatch: SessionDetailPatch(detail: frame(9, 'gap').detail),
              ),
            )
            .changed,
        isFalse,
      );
      expect(m.outOfSync, isTrue);
      expect(m.lastAckedSeq, Int64(7));
      hub.dispose();
      link.dispose();
    },
  );

  test(
    'a pending snapshot grant does not cross a connection boundary',
    () async {
      final conn = _Link();
      final link = LinkStore(store: InMemoryDeviceStore())
        ..debugSetConnectionState(
          connection: conn,
          status: ConnectionStatus.connected,
        );
      final hub = SessionMirrorHub(linkStore: link)..beginConnection('same');
      final m = hub.mirrorFor('s')..applySnapshot(frame(8, 'current'));
      await hub.attachSession('s');
      hub.beginConnection('same');
      expect(m.applySnapshot(frame(7, 'retired')), isFalse);
      final delayed = conn.delayed = Completer<CommandResult>();
      final old = hub.attachSession('s');
      hub.beginConnection('same');
      delayed.complete(
        CommandResult(
          ok: true,
          attachSession: AttachSessionResponse(
            willSendSnapshot: true,
            headSeq: Int64(7),
          ),
        ),
      );
      await old;
      expect(m.applySnapshot(frame(7, 'late')), isFalse);
      expect(m.lastAckedSeq, Int64(8));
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
