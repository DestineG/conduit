import 'dart:async';
import 'dart:typed_data';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _Connection extends ConduitConnection {
  AttachSessionResponse? response;
  final requests = <AttachSessionRequest>[];
  final resumes = <Int64>[];
  final deltas = StreamController<HostDelta>.broadcast(sync: true);
  final refresh = Completer<CommandResult>();
  @override
  Stream<HostDelta> get hostDeltas => deltas.stream;
  @override
  bool get isConnected => true;
  @override
  Future<void> sendHostResume({
    required String hostEpoch,
    required Int64 afterRev,
    bool includeArchived = true,
  }) async {
    resumes.add(afterRev);
  }

  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (command.hasGetDirectorySnapshot()) return refresh.future;
    if (command.hasAttachSession()) {
      requests.add(command.attachSession);
      return CommandResult(
        ok: true,
        attachSession:
            response ??
            AttachSessionResponse(
              willSendSnapshot: command.attachSession.preferSnapshot,
            ),
      );
    }
    return CommandResult(ok: true);
  }

  @override
  Future<void> dispose() async {
    await deltas.close();
    await super.dispose();
  }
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
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    store = _Store();
    scope = ConduitAppScope(store: store);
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
