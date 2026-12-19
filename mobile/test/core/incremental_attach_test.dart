import 'dart:async';
import 'dart:typed_data';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

part 'incremental_attach_fixture.dart';

class _Notifications extends NotificationService {
  final cancelled = <String>{};
  @override
  Future<void> cancelNotification(String tag) async {
    cancelled.add(tag);
  }

  @override
  Future<void> showNotification({
    required String hostId,
    required String notificationId,
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    String? channelId,
    bool sound = true,
    bool vibrate = true,
  }) async {}
}

class _Store extends InMemoryDeviceStore {
  final first = Completer<void>();
  final writes = <int>[];
  @override
  Future<void> saveHostCursor(
    String hostId,
    String hostEpoch,
    Int64 rev,
  ) async {
    writes.add(rev.toInt());
    if (writes.length == 1) await first.future;
    await super.saveHostCursor(hostId, hostEpoch, rev);
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  late _Store store;
  late ConduitAppScope scope;
  late _Connection conn;
  late SessionMirrorHub hub;
  late _Notifications system;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    store = _Store();
    system = _Notifications();
    scope = ConduitAppScope(store: store, notificationService: system);
    conn = _Connection();
    hub = scope.sessions;
    scope.link.debugSetConnectionState(
      activeHost: PairedHost(
        hostId: 'h',
        hostEd25519Pub: Uint8List(32),
        displayName: 'host',
        pairedAtMs: 1,
        endpoints: [],
      ),
      connection: conn,
      status: ConnectionStatus.connected,
    );
  });
  tearDown(() {
    scope.dispose();
  });

  void connectDirectory() {
    scope.link.onConnectedCallback!(
      conn,
      HandshakeResult(
        hostInfo: HostInfo(hostId: 'h'),
        hostEpoch: 'epoch',
        bootId: 'aa',
        connectedUrl: 'ws://localhost',
        heartbeatIntervalMs: 5000,
        currentHostRev: 5,
      ),
    );
    conn.deltas.add(
      HostDelta(
        directorySnapshot: DirectorySnapshot(
          hostEpoch: 'epoch',
          rev: Int64(5),
          sessions: [SessionRow(sessionId: 'base')],
        ),
      ),
    );
  }

  test('revision zero pages extend a snapshot without moving its cursor', () {
    connectDirectory();
    for (final id in ['page2', 'page3']) {
      conn.deltas.add(
        HostDelta(
          hostEpoch: 'epoch',
          rev: Int64.ZERO,
          directory: DirectoryPatch(
            upsertedSessions: [SessionRow(sessionId: id)],
          ),
        ),
      );
    }
    for (final id in ['base', 'page2', 'page3']) {
      expect(scope.directory.sessionById(id), isNotNull);
    }
    expect(scope.link.lastHostRev, Int64(5));
    expect(conn.resumeArchived, [false]);
  });

  test(
    'archive request cannot overwrite state after leaving the filter',
    () async {
      connectDirectory();
      scope.directory.setShowArchived(true);
      expect(conn.refreshArchived, [true]);
      scope.directory.setShowArchived(false);
      conn.refresh.complete(
        CommandResult(
          ok: true,
          getDirectorySnapshot: GetDirectorySnapshotResponse(
            snapshot: DirectorySnapshot(hostEpoch: 'epoch', rev: Int64(6)),
          ),
        ),
      );
      await Future<void>.delayed(Duration.zero);
      expect(scope.directory.sessionById('base'), isNotNull);
      expect(scope.link.lastHostRev, Int64(5));
    },
  );

  for (final epoch in ['epoch', 'obsolete']) {
    test(
      'archive snapshot is applied only for the active epoch ($epoch)',
      () async {
        connectDirectory();
        scope.directory.setShowArchived(true);
        conn.refresh.complete(
          CommandResult(
            ok: true,
            getDirectorySnapshot: GetDirectorySnapshotResponse(
              snapshot: DirectorySnapshot(
                hostEpoch: epoch,
                rev: Int64(6),
                sessions: [
                  SessionRow(sessionId: 'base'),
                  SessionRow(sessionId: 'past', archived: true),
                ],
              ),
            ),
          ),
        );
        await Future<void>.delayed(Duration.zero);
        expect(scope.directory.sessionById('past') != null, epoch == 'epoch');
        expect(scope.link.lastHostRev, Int64(epoch == 'epoch' ? 6 : 5));
      },
    );
  }

  for (final push in [false, true]) {
    test(
      'oversized directory preserves the last snapshot (push=$push)',
      () async {
        connectDirectory();
        final error = ProtocolError(
          detailJson: '{"reason":"directory_too_large"}',
        );
        if (push) {
          conn.errors.add(error);
        } else {
          scope.directory.setShowArchived(true);
          conn.refresh.complete(CommandResult(ok: false, error: error));
          await Future<void>.delayed(Duration.zero);
        }
        expect(scope.directory.loadError, contains('局域网直连'));
        expect(scope.directory.sessionById('base'), isNotNull);
        expect(conn.resumes, hasLength(1));
      },
    );
  }

  SessionDetail detailAt(int seq, {String? cursor}) => SessionDetail(
    row: SessionRow(sessionId: 's'),
    headSeq: Int64(seq),
    history: cursor == null
        ? null
        : HistoryWindow(hasOlder: true, oldestCursor: cursor),
  );

  test(
    'trimmed snapshot and incremental history accept an empty tail cursor',
    () {
      final m = hub.mirrorFor('s');
      void snapshot(int seq, String? cursor) {
        expect(
          m.applySnapshot(
            SessionSnapshot(
              snapshotSeq: Int64(seq),
              detail: detailAt(seq, cursor: cursor),
            ),
          ),
          isTrue,
        );
      }

      snapshot(1, 'old');
      snapshot(2, null);
      expect(m.oldestCursor, 'old');
      snapshot(3, '');
      expect(m.hasOlderHistory, isTrue);
      expect(m.oldestCursor, isEmpty);
      expect(m.applyDetail(detailAt(3)), isTrue);
      expect(m.oldestCursor, isEmpty);
      expect(m.hasOlderHistory, isTrue);
      m.applyDetail(detailAt(3, cursor: 'updated'));
      expect(m.oldestCursor, isEmpty);
      expect(
        m.markReplayComplete(Int64(3), authoritative: detailAt(3, cursor: '')),
        isTrue,
      );
      expect(m.oldestCursor, isEmpty);
      expect(m.hasOlderHistory, isTrue);
    },
  );

  test(
    'rejected attach reports an unsynced mirror until explicit snapshot retry',
    () async {
      hub.beginConnection('epoch', hostId: 'h', bootId: 'aa');
      final m = hub.mirrorFor('s');
      m.applySnapshot(
        SessionSnapshot(snapshotSeq: Int64(1), detail: detailAt(1)),
      );
      m.markReplayComplete(Int64(1));
      final seen = <String?>[];
      m.addListener(() => seen.add(m.attachError));
      conn.rejection = ProtocolError(
        code: ErrorCode.ERROR_CODE_FORBIDDEN,
        message: 'Access denied',
      );
      await hub.attachSession('s', preferSnapshot: false);
      expect(m.outOfSync, isTrue);
      expect(m.canResume, isFalse);
      expect(m.attachError, 'Access denied');
      expect(seen.last, 'Access denied');
      expect(hub.completeReplay('s', Int64(1)), isFalse);
      conn.rejection = null;
      conn.response = AttachSessionResponse(
        willSendSnapshot: true,
        headSeq: Int64(2),
      );
      await hub.attachSession('s');
      expect(conn.requests.last.preferSnapshot, isTrue);
      expect(m.attachError, isNull);
      expect(m.outOfSync, isTrue);
      hub.applyAcceptedSnapshot(
        SessionSnapshot(snapshotSeq: Int64(2), detail: detailAt(2)),
      );
      expect(hub.completeReplay('s', Int64(2)), isTrue);
      expect(m.outOfSync, isFalse);
      expect(m.canResume, isTrue);
    },
  );

  void connect() {
    scope.link.onConnectedCallback!(
      conn,
      HandshakeResult(
        hostInfo: HostInfo(hostId: 'h'),
        hostEpoch: 'epoch',
        bootId: 'aa',
        connectedUrl: 'ws://localhost',
        heartbeatIntervalMs: 5000,
        currentHostRev: 1,
      ),
    );
    store.first.complete();
    conn.deltas.add(
      HostDelta(
        directorySnapshot: DirectorySnapshot(
          hostEpoch: 'epoch',
          rev: Int64.ONE,
          sessions: [SessionRow(sessionId: 's')],
        ),
      ),
    );
  }

  void alert(int rev, String id, {bool approval = false}) {
    conn.deltas.add(
      HostDelta(
        hostEpoch: 'epoch',
        rev: Int64(rev),
        notification: HostNotification(
          sessionId: 's',
          notifId: id,
          collapseKey: approval ? 'approval:$id' : 'input:$id',
          kind: approval
              ? NotificationKind.NOTIFICATION_KIND_NEEDS_APPROVAL
              : NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT,
        ),
      ),
    );
  }

  test('details preserve trimmed and paged boundaries', () {
    final m = hub.mirrorFor('s');
    List<Item> items(int start, int count) =>
        List.generate(count, (i) => Item(itemId: '${start + i}'));
    m.applySnapshot(
      SessionSnapshot(
        snapshotSeq: Int64(8),
        detail: detailAt(8, cursor: ''),
        items: items(70, 30),
      ),
    );
    expect(m.applyDetail(detailAt(8, cursor: '60')), isTrue);
    expect(m.oldestCursor, isEmpty);
    expect(m.hasOlderHistory, isTrue);
    m.prependOlderItems(items(40, 30), hasMore: true, nextCursor: '40');
    expect(
      m.markReplayComplete(Int64(8), authoritative: detailAt(8, cursor: '60')),
      isTrue,
    );
    expect(m.oldestCursor, '40');
    expect(
      m
          .applyEvent(
            SessionEvent(
              seq: Int64(9),
              detailPatch: SessionDetailPatch(
                detail: detailAt(9, cursor: '60'),
              ),
            ),
          )
          .changed,
      isTrue,
    );
    expect(m.oldestCursor, '40');
    m.prependOlderItems(items(0, 40), hasMore: false, nextCursor: '');
    expect(m.applyDetail(detailAt(9, cursor: '60')), isTrue);
    expect(m.hasOlderHistory, isFalse);
    expect(m.oldestCursor, isEmpty);
  });

  test('queued live details resolve only previously observed inputs', () async {
    connect();
    final m = hub.mirrorFor('s');
    m.applySnapshot(
      SessionSnapshot(snapshotSeq: Int64(8), detail: detailAt(8)),
    );
    m.markReplayComplete(Int64(8));
    conn.response = AttachSessionResponse(
      replayToSeq: Int64(8),
      detail: detailAt(8),
    );
    await hub.attachSession('s', preferSnapshot: false);
    alert(2, 'A');
    alert(3, 'B');
    conn.completions.add(ReplayComplete(sessionId: 's', replayToSeq: Int64(8)));
    void live(int seq, List<String> ids) {
      conn.events.add(
        SessionEvent(
          sessionId: 's',
          seq: Int64(seq),
          detailPatch: SessionDetailPatch(
            detail: detailAt(seq)
              ..pendingInputs.addAll(
                ids.map((id) => PendingInput(requestId: id)),
              ),
          ),
        ),
      );
    }

    live(9, ['A']);
    await Future<void>.delayed(Duration.zero);
    expect(system.cancelled, isEmpty);
    expect(
      scope.notifications.unreadNotifications.map((n) => n.notifId),
      unorderedEquals(['A', 'B']),
    );
    live(10, []);
    expect(system.cancelled, {'h|A'});
    alert(4, 'B');
    expect(scope.notifications.unreadNotifications.single.notifId, 'B');
    live(11, ['B']);
    live(12, []);
    expect(system.cancelled, {'h|A', 'h|B'});
  });

  test('superseded 8 to 7 recovery preserves one rollback', () async {
    connect();
    final mirror = hub.mirrorFor('s');
    SessionSnapshot frame(int seq) =>
        SessionSnapshot(snapshotSeq: Int64(seq), detail: detailAt(seq));
    mirror.applySnapshot(frame(8));
    mirror.markReplayComplete(Int64(8));
    hub.beginConnection('epoch', hostId: 'h', bootId: 'bb');
    conn.response = AttachSessionResponse(
      willSendSnapshot: true,
      headSeq: Int64(7),
    );
    await hub.attachSession('s');
    final replacement = hub.attachSession('s');
    // The old frame arrives before the replacement response.
    conn.snapshots.add(frame(7));
    expect(mirror.lastAckedSeq, Int64(8));
    await replacement;
    conn.snapshots.add(frame(6));
    expect(mirror.lastAckedSeq, Int64(8));
    conn.snapshots.add(frame(7));
    expect(mirror.lastAckedSeq, Int64(7));
    conn.completions.add(ReplayComplete(sessionId: 's', replayToSeq: Int64(7)));
    expect(mirror.canResume, isTrue);
    conn.events.add(
      SessionEvent(
        sessionId: 's',
        seq: Int64(8),
        detailPatch: SessionDetailPatch(detail: detailAt(8)),
      ),
    );
    expect(mirror.lastAckedSeq, Int64(8));
    expect(mirror.detail!.headSeq, Int64(8));
    await hub.attachSession('s');
    conn.snapshots.add(frame(7));
    expect(mirror.lastAckedSeq, Int64(8));
  });

  test(
    'only the current accepted snapshot may reconcile its watermark',
    () async {
      connect();
      SessionSnapshot frame(int seq) =>
          SessionSnapshot(snapshotSeq: Int64(seq), detail: detailAt(seq));
      Future<void> attach(int seq) {
        conn.response = AttachSessionResponse(
          willSendSnapshot: true,
          headSeq: Int64(seq),
        );
        return hub.attachSession('s');
      }

      await attach(8);
      final m = hub.mirrorFor('s');
      await hub.detachSession('s');
      alert(2, 'new');
      conn.snapshots.add(frame(8));
      expect(m.lastAckedSeq, Int64.ZERO);
      expect(system.cancelled, isEmpty);
      final pending = attach(9);
      conn.snapshots.add(frame(8));
      await pending;
      conn.snapshots.add(frame(8));
      conn.snapshots.add(frame(9)..detail.headSeq = Int64(8));
      expect(m.lastAckedSeq, Int64.ZERO);
      expect(system.cancelled, isEmpty);
      expect(scope.notifications.unreadNotifications.single.notifId, 'new');
      alert(3, 'later');
      conn.completions.add(
        ReplayComplete(sessionId: 's', replayToSeq: Int64(9)),
      );
      conn.snapshots.add(frame(9));
      expect(m.lastAckedSeq, Int64(9));
      conn.completions.add(
        ReplayComplete(sessionId: 's', replayToSeq: Int64(9)),
      );
      expect(m.canResume, isTrue);
      conn.snapshots.add(frame(9));
      conn.snapshots.add(frame(10));
      await Future<void>.delayed(Duration.zero);
      expect(m.lastAckedSeq, Int64(9));
      expect(system.cancelled, {'h|new'});
      expect(scope.notifications.unreadNotifications.single.notifId, 'later');
    },
  );
  for (final snapshot in [false, true]) {
    test(
      'live alerts survive older replay boundary, snapshot=$snapshot',
      () async {
        connect();
        final m = hub.mirrorFor('s');
        final frame = SessionSnapshot(
          snapshotSeq: Int64(8),
          detail: detailAt(8),
        );
        m.applySnapshot(frame);
        m.markReplayComplete(Int64(8));
        alert(2, 'old');
        conn.response = AttachSessionResponse(
          willSendSnapshot: snapshot,
          headSeq: Int64(8),
          replayToSeq: Int64(8),
          detail: detailAt(8),
        );
        final pending = hub.attachSession('s', preferSnapshot: snapshot);
        alert(3, 'live');
        await pending;
        expect(conn.requests.single.preferSnapshot, snapshot);
        alert(4, 'approval', approval: true);
        if (snapshot) conn.snapshots.add(frame);
        conn.completions.add(
          ReplayComplete(sessionId: 's', replayToSeq: Int64(8)),
        );
        await Future<void>.delayed(Duration.zero);
        expect(m.canResume, isTrue);
        expect(system.cancelled, {'h|old'});
        expect(
          scope.notifications.unreadNotifications.map((n) => n.notifId),
          unorderedEquals(['live', 'approval']),
        );
      },
    );
  }

  for (final superseded in [false, true]) {
    test(
      'incremental replay restores only current pending inputs, superseded=$superseded',
      () async {
        hub.beginConnection('epoch', hostId: 'h', bootId: 'aa');
        final m = hub.mirrorFor('s');
        SessionDetail detail(int seq, String id) => SessionDetail(
          row: SessionRow(sessionId: 's'),
          headSeq: Int64(seq),
          pendingInputs: [PendingInput(requestId: id)],
        );
        m.applySnapshot(
          SessionSnapshot(snapshotSeq: Int64(8), detail: detail(8, 'before')),
        );
        m.markReplayComplete(Int64(8));
        conn.response = AttachSessionResponse(
          replayFromSeq: Int64(9),
          replayToSeq: Int64(10),
          detail: detail(10, 'current'),
        );
        await hub.attachSession('s', preferSnapshot: false);
        expect(conn.requests.single.afterSeq, Int64(8));
        m.applyEvent(
          SessionEvent(
            seq: Int64(9),
            detailPatch: SessionDetailPatch(detail: detail(9, 'historical')),
          ),
        );
        expect(hub.completeReplay('s', Int64(9)), false);
        m.applyEvent(SessionEvent(seq: Int64(10)));
        expect(m.detail!.pendingInputs.single.requestId, 'historical');
        if (superseded) {
          conn.response = null;
          await hub.attachSession('s');
          expect(hub.completeReplay('s', Int64(10)), false);
          expect(m.detail!.pendingInputs.single.requestId, 'historical');
          return;
        }
        final seen = <String>[];
        m.addListener(() => seen.add(m.detail!.pendingInputs.single.requestId));
        expect(hub.completeReplay('s', Int64(10)), true);
        expect(seen, ['current']);
        expect(m.canResume, true);
        expect(hub.completeReplay('s', Int64(10)), false);
      },
    );
  }

  for (final change in [
    'none',
    'host',
    'epoch',
    'boot',
    'missing',
    'unfinished',
    'no baseline',
    'gap',
  ]) {
    test('reattach with $change', () async {
      hub.beginConnection('epoch', hostId: 'h', bootId: 'aa');
      await hub.attachSession('s');
      final m = hub.mirrorFor('s');
      if (change != 'no baseline') {
        m.applySnapshot(
          SessionSnapshot(
            snapshotSeq: Int64(8),
            detail: SessionDetail(
              row: SessionRow(sessionId: 's'),
              headSeq: Int64(8),
            ),
          ),
        );
        if (change != 'unfinished') m.markReplayComplete(Int64(8));
        if (change == 'gap') m.applyEvent(SessionEvent(seq: Int64(10)));
      }
      hub.beginConnection(
        change == 'epoch' ? 'new' : 'epoch',
        hostId: change == 'host' ? 'new' : 'h',
        bootId: change == 'boot'
            ? 'bb'
            : change == 'missing'
            ? ''
            : 'aa',
      );
      await hub.reattachAll();
      final request = conn.requests.last;
      expect(request.preferSnapshot, change != 'none');
      expect(request.afterSeq, Int64(change == 'none' ? 8 : 0));
      if (change == 'none') expect(request.maxReplayEvents, 500);
    });
  }

  test(
    'host watermark, gap, resync and stale refresh never skip applied deltas',
    () async {
      scope.link.onConnectedCallback!(
        conn,
        HandshakeResult(
          hostInfo: HostInfo(hostId: 'h'),
          hostEpoch: 'epoch',
          bootId: 'aa',
          connectedUrl: 'ws://localhost',
          heartbeatIntervalMs: 5000,
          currentHostRev: 99,
        ),
      );
      expect(scope.link.lastHostRev, Int64.ZERO);
      DirectorySnapshot snapshot(int n) => DirectorySnapshot(
        hostEpoch: 'epoch',
        rev: Int64(n),
        sessions: [SessionRow(sessionId: 's$n')],
      );
      void patch(int n) => conn.deltas.add(
        HostDelta(
          hostEpoch: 'epoch',
          rev: Int64(n),
          directory: DirectoryPatch(
            upsertedSessions: [SessionRow(sessionId: 's$n')],
          ),
        ),
      );
      conn.deltas.add(HostDelta(directorySnapshot: snapshot(5)));
      final refresh = scope.refreshDirectory();
      final observed = <Int64>[];
      scope.directory.addListener(() => observed.add(scope.link.lastHostRev));
      patch(6);
      expect(observed.first, Int64(5));
      expect(scope.link.lastHostRev, Int64(6));
      conn.refresh.complete(
        CommandResult(
          ok: true,
          getDirectorySnapshot: GetDirectorySnapshotResponse(
            snapshot: snapshot(5),
          ),
        ),
      );
      await refresh;
      expect(scope.directory.sessionById('s6'), isNotNull);
      expect(store.writes, [5]);
      store.first.complete();
      await Future<void>.delayed(Duration.zero);
      expect(store.writes, [5, 6]);
      patch(8);
      expect(scope.link.lastHostRev, Int64(6));
      expect(conn.resumes.last, Int64.ZERO);
      expect(conn.resumeArchived, [false, false]);
      expect(conn.refreshArchived, [false]);
      conn.deltas.add(
        HostDelta(
          hostEpoch: 'epoch',
          rev: Int64(10),
          resync: ResyncRequired(hostEpoch: 'epoch'),
        ),
      );
      patch(11);
      expect(scope.link.lastHostRev, Int64.ZERO);
      expect((await store.loadHostCursor('h')).rev, Int64(6));
      conn.deltas.add(HostDelta(directorySnapshot: snapshot(12)));
      await Future<void>.delayed(Duration.zero);
      expect(store.writes, [5, 6, 12]);
    },
  );
}
