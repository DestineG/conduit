import 'dart:async';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/endpoint_racer.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/link/relay_connector.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'transport_fixture.dart';

class _DirectoryRejected extends Trial {
  _DirectoryRejected() : super(automatic: true);
  final errors = StreamController<ProtocolError>.broadcast();
  @override
  Stream<ProtocolError> get protocolErrors => errors.stream;
  @override
  int get closeCode => 1013;
}

class _Socket extends Fake implements WebSocketChannel {
  @override
  final _Sink sink = _Sink();
  @override
  String get protocol => 'conduit.confirm.v1';
  final inbound = StreamController<dynamic>();
  @override
  Stream<dynamic> get stream => inbound.stream;
}

class _Sink extends Fake implements WebSocketSink {
  bool closed = false;
  @override
  void add(dynamic data) {}
  @override
  Future<void> close([int? closeCode, String? closeReason]) async {
    closed = true;
  }
}

void main() {
  late InMemoryDeviceStore store;
  late DeviceIdentity device;
  late List<Trial> trials;
  Trial create() {
    final attempt = Trial();
    trials.add(attempt);
    return attempt;
  }

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    store = InMemoryDeviceStore();
    await store.savePairedHost(paired);
    device = await store.loadOrCreateIdentity();
    trials = [];
  });
  tearDown(() async {
    for (final trial in trials) {
      if (!trial.disposed) await trial.dispose();
      await trial.dropped.close();
    }
  });
  Future<EndpointWinner> race({
    bool? wifi,
    AccessMode mode = AccessMode.auto,
    ConnectionFactory? factory,
  }) => EndpointRacer(createConnection: factory ?? create, hasWifi: () => wifi)
      .race(
        host: paired,
        identity: device,
        mode: mode,
        hostEpoch: '',
        afterHostRev: Int64.ZERO,
      );

  testWidgets('directory_too_large followed by 1013 stops automatic retries', (
    tester,
  ) async {
    final trial = _DirectoryRejected();
    final link = LinkStore(
      store: store,
      connectionFactory: () {
        trials.add(trial);
        return trial;
      },
    );
    await link.loadStoredState();
    await link.connectToHost(paired);
    trial.errors.add(
      ProtocolError(detailJson: '{"reason":"directory_too_large"}'),
    );
    await tester.pump();
    trial.dropped.add('closed');
    await tester.pump();
    await tester.pump(const Duration(minutes: 1));
    expect(link.status, ConnectionStatus.disconnected);
    expect(link.error, contains('局域网直连'));
    expect(trials, hasLength(1));
    link.dispose();
    await trial.errors.close();
  });

  test('strict direct list excludes relay preferred URL and unknown kinds', () {
    final mixed = paired.copyWith(
      preferredUrl: paired.relayUrl,
      endpoints: [
        ...paired.endpoints,
        HostEndpoint(url: 'ws://unknown/ws'),
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_LOOPBACK,
          url: 'ws://127.0.0.1/ws',
        ),
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_TAILSCALE,
          url: 'wss://tailscale/ws',
        ),
        HostEndpoint(kind: lan, url: paired.relayUrl),
      ],
    );
    expect(
      candidatesFor(mixed, AccessMode.lanOnly).map((e) => e.kind),
      unorderedEquals([
        lan,
        EndpointKind.ENDPOINT_KIND_LOOPBACK,
        EndpointKind.ENDPOINT_KIND_TAILSCALE,
      ]),
    );
    expect(
      candidatesFor(
        mixed,
        AccessMode.relayOnly,
        overrideUrl: 'ws://10.0.0.3/ws',
      ).single.kind,
      relay,
    );
  });

  testWidgets('terminal handshake error survives a later timeout', (
    tester,
  ) async {
    for (final code in [
      ErrorCode.ERROR_CODE_UNAUTHORIZED,
      ErrorCode.ERROR_CODE_UPGRADE_REQUIRED,
      ErrorCode.ERROR_CODE_FORBIDDEN,
    ]) {
      final error = ConduitRpcException(code: code, message: 'rejected');
      final result = expectLater(race(wifi: false), throwsA(same(error)));
      trials[trials.length - 2].verified.completeError(error);
      await tester.pump();
      trials.last.verified.completeError(TimeoutException('offline'));
      await result;
    }
  });

  testWidgets(
    'relay admission retries back off, cap and recover automatically',
    (tester) async {
      await store.saveAccessMode(AccessMode.relayOnly);
      final link = LinkStore(store: store, connectionFactory: create);
      await link.loadStoredState();
      unawaited(link.connectToHost(paired));
      await tester.pump();
      for (final seconds in [1, 2, 4, 8, 15, 30, 30]) {
        final count = trials.length;
        final code = ['denied', 'busy', 'timeout'][(count - 1) % 3];
        trials.last.verified.completeError(RelayAdmissionException(code));
        await tester.pump();
        expect(link.status, ConnectionStatus.reconnecting);
        expect(link.error, contains('重试'));
        await tester.pump(Duration(milliseconds: seconds * 1000 - 1));
        expect(trials, hasLength(count));
        await tester.pump(const Duration(milliseconds: 1));
        expect(trials, hasLength(count + 1));
      }
      trials.last.verified.complete();
      await tester.pump();
      expect(link.activeConnection, trials.last);
      expect(link.isConnected, true);
      link.dispose();
    },
  );

  testWidgets(
    'subnet self-heal probes UDP 18421 independently of WebSocket port',
    (tester) async {
      await store.saveAccessMode(AccessMode.lanOnly);
      int? probePort;
      final link = LinkStore(
        store: store,
        connectionFactory: create,
        lanDiscoverer: ({timeout = Duration.zero}) async => [],
        subnet24Discoverer:
            ({
              required lastKnownIp,
              required targetHostId,
              expectedFingerprint,
              port = 0,
            }) async {
              probePort = port;
              return null;
            },
      );
      await link.loadStoredState();
      final result = link.connectToHost(paired);
      await tester.pump();
      trials.single.verified.completeError(StateError('offline'));
      await result;
      link.dispose();
      expect(probePort, 18421);
    },
  );

  testWidgets('fast LAN cancels fallback before 250 ms', (tester) async {
    final result = race();
    await tester.pump(const Duration(milliseconds: 249));
    trials.single.verified.complete();
    expect((await result).result.activeEndpointKind, lan);
    await tester.pump(const Duration(seconds: 1));
    expect(trials, hasLength(1));
  });
  testWidgets(
    'stalled LAN loses at 250 ms and late success cannot claim race',
    (tester) async {
      final result = race();
      await tester.pump(const Duration(milliseconds: 249));
      final first = trials.single;
      await tester.pump(const Duration(milliseconds: 1));
      expect(trials.last.activeEndpointKind, relay);
      trials.last.verified.complete();
      expect((await result).connection, trials.last);
      expect(first.disposed, true);
      first.verified.complete();
      await tester.pump();
      expect(first.disposed, true);
      expect(trials.last.disposed, false);
    },
  );
  testWidgets('early LAN failure starts relay without delay', (tester) async {
    final result = race();
    trials.single.verified.completeError(StateError('offline'));
    await tester.pump();
    expect(trials.last.activeEndpointKind, relay);
    trials.last.verified.complete();
    expect((await result).connection, trials.last);
  });
  testWidgets('cellular starts both and relay failure does not abort LAN', (
    tester,
  ) async {
    final result = race(wifi: false);
    expect(trials, hasLength(2));
    trials.last.verified.completeError(StateError('busy'));
    await tester.pump();
    trials.first.verified.complete();
    expect((await result).result.activeEndpointKind, lan);
    expect(trials.last.disposed, true);
  });
  for (final mode in [AccessMode.lanOnly, AccessMode.relayOnly]) {
    testWidgets('strict ${mode.name} never launches the other transport', (
      tester,
    ) async {
      final result = race(mode: mode);
      await tester.pump(const Duration(seconds: 2));
      expect(
        trials.single.activeEndpointKind,
        mode == AccessMode.lanOnly ? lan : relay,
      );
      trials.single.verified.complete();
      await result;
    });
  }
  test(
    'missing relay shows actionable error without discovery or dialing',
    () async {
      await store.saveAccessMode(AccessMode.relayOnly);
      final link = LinkStore(
        store: store,
        connectionFactory: create,
        lanDiscoverer: ({timeout = Duration.zero}) async =>
            fail('unexpected discovery'),
      );
      addTearDown(link.dispose);
      await link.loadStoredState();
      await link.connectToHost(
        paired.copyWith(endpoints: [paired.endpoints.first]),
      );
      expect(link.error, missingRelay);
      expect(trials, isEmpty);
    },
  );
  test('relay win closes an already-open LAN handshake socket', () async {
    final socket = _Socket();
    final started = Completer<Trial>();
    var first = true;
    final result = race(
      factory: () {
        if (!first) {
          final trial = create();
          started.complete(trial);
          return trial;
        }
        first = false;
        return ConduitConnection(connector: (_) async => socket);
      },
    );
    final trial = await started.future;
    expect(socket.inbound.hasListener, true);
    trial.verified.complete();
    await result;
    expect(socket.sink.closed, true);
    expect(socket.inbound.hasListener, false);
    unawaited(socket.inbound.close());
  });

  for (final timeout in [false, true]) {
    testWidgets(
      'late socket closed after ${timeout ? "dial timeout" : "relay win"}',
      (tester) async {
        final late = Completer<WebSocketChannel>();
        final socket = _Socket();
        var first = true;
        final result = race(
          factory: () {
            if (!first) return create();
            first = false;
            return ConduitConnection(connector: (_) => late.future);
          },
        );
        await tester.pump(Duration(milliseconds: timeout ? 6100 : 250));
        trials.single.verified.complete();
        expect((await result).result.activeEndpointKind, relay);
        late.complete(socket);
        await tester.pump();
        expect(socket.sink.closed, true);
      },
    );
  }

  testWidgets('new epoch cancels old race and isolates stale disconnects', (
    tester,
  ) async {
    final link = LinkStore(store: store, connectionFactory: create);
    await link.loadStoredState();
    final initial = link.connectToHost(paired);
    await tester.pump();
    final stale = trials.single;
    await link.setAccessMode(AccessMode.relayOnly);
    await tester.pump();
    await initial;
    expect(stale.disposed, true);
    stale.verified.complete();
    final previous = trials.last;
    previous.verified.complete();
    await tester.pump();
    expect(link.activeEndpointKind, relay);
    await link.setAccessMode(AccessMode.lanOnly);
    await tester.pump();
    trials.last.verified.complete();
    await tester.pump();
    previous.dropped.add('old generation');
    await tester.pump(const Duration(seconds: 2));
    expect(link.activeConnection, trials.last);
    expect(link.activeEndpointKind, lan);
    expect(trials, hasLength(3));
    link.dispose();
  });

  testWidgets(
    'idle upgrade guards transfers, commands, replay and latest cursor',
    (tester) async {
      final scope = ConduitAppScope(
        store: store,
        connectionFactory: create,
        hasWifi: () => false,
      );
      final link = scope.link;
      await link.loadStoredState();
      final opening = link.connectToHost(paired);
      await tester.pump();
      final cloud = trials.last;
      cloud.verified.complete();
      await tester.pump();
      await opening;
      expect(link.activeEndpointKind, relay);
      const tick = Duration(seconds: 45);
      await tester.pump(tick); // awaiting snapshot
      expect(trials, hasLength(2));
      // Deliver a real baseline to clear the projection replay gate.
      cloud.publishSnapshot();
      await tester.pump();
      scope.directory.upsertSessionRow(
        SessionRow(
          sessionId: 's',
          section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
          pendingApprovalCount: 1,
        ),
      );
      expect(scope.directory.totalPendingApprovals, 1);
      await tester.pump(tick);
      expect(trials, hasLength(2));
      scope.directory.upsertSessionRow(SessionRow(sessionId: 's'));
      final download = scope.vfs.fetchBlob('session', 'blob');
      await tester.pump(tick);
      expect(scope.vfs.hasActiveVfsTransfer, true);
      expect(trials, hasLength(2));
      cloud.download.complete(
        CommandResult(ok: true, fetchBlob: FetchBlobResponse(eof: true)),
      );
      await download;
      cloud.pendingCommands['cmd'] = Completer<CommandResult>();
      await tester.pump(tick);
      expect(trials, hasLength(2));
      cloud.pendingCommands.clear();
      await tester.pump(tick);
      expect(trials, hasLength(3));
      final cancelled = trials.last;
      cloud.pendingCommands['new'] = Completer<CommandResult>();
      cancelled.verified.complete();
      await tester.pump();
      expect(cancelled.disposed, true);
      expect(link.activeConnection, cloud);
      cloud.pendingCommands.clear();
      await tester.pump(tick);
      link.updateHostCursor('epoch', Int64(12));
      final local = trials.last;
      local.verified.complete();
      await tester.pump();
      expect(link.activeEndpointKind, lan);
      expect(cloud.disposed, true);
      expect(local.sent.first.hostResume.afterRev, Int64(12));
      cloud.dropped.add('stale');
      await tester.pump();
      expect(link.activeConnection, local);
      scope.dispose();
    },
  );
}
