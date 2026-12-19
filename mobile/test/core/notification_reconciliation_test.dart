import 'dart:async';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _Connection extends ConduitConnection {
  Int64 snapshotHead = Int64.ONE;
  final deltas = StreamController<HostDelta>.broadcast(sync: true);
  final frames = StreamController<SessionSnapshot>.broadcast(sync: true);
  @override
  Stream<HostDelta> get hostDeltas => deltas.stream;
  @override
  Stream<SessionSnapshot> get sessionSnapshots => frames.stream;
  @override
  bool get isConnected => true;
  @override
  Future<void> sendHostResume({
    required String hostEpoch,
    required Int64 afterRev,
    bool includeArchived = true,
  }) async {}
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async => CommandResult(
    ok: true,
    attachSession: command.hasAttachSession()
        ? AttachSessionResponse(willSendSnapshot: true, headSeq: snapshotHead)
        : null,
  );
  @override
  Future<void> dispose() async {
    await deltas.close();
    await frames.close();
    await super.dispose();
  }
}

class _System extends NotificationService {
  final bodies = <String>[];
  final shown = <String>[];
  final cancelled = <String>[];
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
  }) async {
    shown.add('$hostId|$notificationId');
    bodies.add(body);
  }
}

HostNotification alert(String id, {bool approval = false}) => HostNotification(
  sessionId: 's',
  notifId: id,
  body: 'sensitive content',
  collapseKey: approval ? 'approval:$id' : 'input:$id',
  kind: approval
      ? NotificationKind.NOTIFICATION_KIND_NEEDS_APPROVAL
      : NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT,
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  late _System system;
  late String host;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    system = _System();
    host = 'host';
  });
  test(
    'scope keeps foreground across resync and rejects a retired connection',
    () async {
      final scope = ConduitAppScope(
        store: InMemoryDeviceStore(),
        notificationService: system,
      );
      final old = _Connection();
      final next = _Connection();
      void connect(_Connection conn, String epoch) {
        scope.link.debugSetConnectionState(
          connection: conn,
          status: ConnectionStatus.connected,
        );
        scope.link.onConnectedCallback!(
          conn,
          HandshakeResult(
            hostInfo: HostInfo(),
            connectedUrl: 'ws://localhost',
            heartbeatIntervalMs: 5000,
            hostEpoch: epoch,
          ),
        );
      }

      connect(old, 'a');
      scope.notifications.setForegroundSessionId('s');
      old.deltas.add(HostDelta(resync: ResyncRequired(hostEpoch: 'a')));
      old.deltas.add(
        HostDelta(
          directorySnapshot: DirectorySnapshot(
            hostEpoch: 'a',
            rev: Int64.ONE,
            sessions: [SessionRow(sessionId: 's', pendingInputCount: 1)],
            unreadNotifications: [alert('a')],
          ),
        ),
      );
      expect(system.shown, isEmpty);
      expect(scope.notifications.unreadCount, 0);
      SessionSnapshot snapshot(int seq) => SessionSnapshot(
        snapshotSeq: Int64(seq),
        detail: SessionDetail(
          headSeq: Int64(seq),
          row: SessionRow(sessionId: 's'),
          pendingInputs: [PendingInput(requestId: 'request-$seq')],
        ),
      );
      old.snapshotHead = Int64(15);
      await scope.sessions.attachSession('s');
      old.frames.add(snapshot(15));
      final mirror = scope.sessions.mirrorFor('s');
      expect(mirror.lastAckedSeq, Int64(15));
      connect(next, 'b');
      expect(mirror.detail, isNull);
      await Future<void>.delayed(Duration.zero);
      next.frames.add(snapshot(1));
      old.frames.add(snapshot(22));
      expect(mirror.lastAckedSeq, Int64.ONE);
      expect(mirror.detail!.pendingInputs.single.requestId, 'request-1');
      scope.dispose();
      await old.dispose();
    },
  );

  NotificationInbox create() => NotificationInbox(
    connectionGetter: () => null,
    notificationsEnabledGetter: () => true,
    notificationService: system,
    hostIdGetter: () => host,
  );

  test('legacy turn errors only show a safe summary', () async {
    final inbox = create();
    addTearDown(inbox.dispose);
    inbox.applyNotification(
      HostNotification(
        notifId: 'legacy',
        sessionId: 's',
        kind: NotificationKind.NOTIFICATION_KIND_TURN_ERROR,
        body: r'HTTP 401 at C:\Users\example\secret\token.json',
      ),
    );
    await Future<void>.delayed(Duration.zero);
    expect(system.bodies.single, '请求异常，请打开应用查看详情');
  });

  test(
    'resync preserves foreground suppression and host clear drops it',
    () async {
      final inbox = create()..setForegroundSessionId('s');
      inbox.clear(preserveForeground: true);
      inbox.applySnapshot([alert('foreground')]);
      expect(system.shown, isEmpty);
      expect(inbox.unreadCount, 0);
      inbox.clear();
      inbox.applyNotification(alert('other'));
      expect(system.shown, ['host|other']);
      inbox.dispose();
    },
  );

  test('only the complete host directory withdraws offline deletions after restart', () async {
    final inbox = create();
    await inbox.load();
    inbox.applyNotification(alert('deleted'));
    inbox.applyNotification(alert('archived')..sessionId = 'archived');
    await Future<void>.delayed(Duration.zero);
    inbox.dispose();

    final restored = create();
    await restored.load();
    final archived = SessionRow(
      sessionId: 'archived',
      archived: true,
      pendingInputCount: 1,
    );
    restored.reconcileRows([archived]);
    restored.applySnapshot([]);
    expect(system.cancelled, isEmpty);
    host = 'different';
    restored.reconcileRows([], completeDirectory: true);
    expect(system.cancelled, isEmpty);
    host = 'host';
    restored.reconcileRows([archived], completeDirectory: true);
    expect(system.cancelled, ['host|deleted']);
    await Future<void>.delayed(Duration.zero);
    restored.dispose();

    final restarted = create();
    await restarted.load();
    restarted.reconcileRows([], completeDirectory: true);
    expect(system.cancelled, ['host|deleted', 'host|archived']);
    restarted.dispose();
  });

  test('truncated inbox cannot withdraw active posts across restart, resync or host switch', () async {
    final inbox = create();
    await inbox.load();
    inbox.applySnapshot([
      alert('a'),
      alert('b'),
      alert('approval', approval: true),
    ]);
    await Future<void>.delayed(Duration.zero);
    inbox.applySnapshot([]);
    expect(system.cancelled, isEmpty);
    final prefs = await SharedPreferences.getInstance();
    expect(
      prefs.getStringList('conduit.activeNotifications.v1.host').toString(),
      isNot(contains('sensitive content')),
    );
    inbox.dispose();
    final restored = create();
    await restored.load();
    restored.clear(preserveForeground: true);
    host = 'other';
    restored.reconcileRows([SessionRow(sessionId: 's')]);
    expect(system.cancelled, isEmpty);
    host = 'host';
    restored.applySnapshot([]);
    restored.reconcileRows([
      SessionRow(sessionId: 's', pendingInputCount: 2, pendingApprovalCount: 1),
    ]);
    expect(system.cancelled, isEmpty);
    restored.reconcileSession('s', inputIds: {'b'}, approvalIds: {'approval'});
    expect(system.cancelled, ['host|a']);
    restored.reconcileRows([
      SessionRow(sessionId: 's', pendingApprovalCount: 1),
    ]);
    expect(system.cancelled, ['host|a', 'host|b']);
    restored.applyAcked(
      NotificationAckedEvent(sessionId: 's', ackedAllForSession: true),
    );
    expect(system.cancelled.last, 'host|approval');
    expect(prefs.getStringList('conduit.activeNotifications.v1.host'), isEmpty);
    restored.dispose();
  });

  test(
    'approval and input sets resolve independently after a host resync',
    () async {
      final inbox = create();
      await inbox.load();
      inbox.applySnapshot([alert('a'), alert('b', approval: true)]);
      await Future<void>.delayed(Duration.zero);
      inbox.clear(preserveForeground: true);
      inbox.reconcileSession('s', approvalIds: {});
      expect(system.cancelled, ['host|b']);
      inbox.reconcileSession('s', inputIds: {});
      expect(system.cancelled, ['host|b', 'host|a']);
      inbox.dispose();
    },
  );
}
