part of 'incremental_attach_test.dart';

class _Connection extends ConduitConnection {
  AttachSessionResponse? response;
  ProtocolError? rejection;
  final completions = StreamController<ReplayComplete>.broadcast(sync: true);
  final snapshots = StreamController<SessionSnapshot>.broadcast(sync: true);
  final events = StreamController<SessionEvent>.broadcast(sync: true);
  @override
  Stream<SessionEvent> get sessionEvents => events.stream;
  @override
  Stream<ReplayComplete> get replayCompletes => completions.stream;
  @override
  Stream<SessionSnapshot> get sessionSnapshots => snapshots.stream;
  final requests = <AttachSessionRequest>[];
  final resumeArchived = <bool>[];
  final refreshArchived = <bool>[];
  final errors = StreamController<ProtocolError>.broadcast(sync: true);
  @override
  Stream<ProtocolError> get protocolErrors => errors.stream;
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
    resumeArchived.add(includeArchived);
    resumes.add(afterRev);
  }

  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (command.hasGetDirectorySnapshot()) {
      refreshArchived.add(command.getDirectorySnapshot.includeArchived);
      return refresh.future;
    }
    if (command.hasAttachSession()) {
      requests.add(command.attachSession);
      if (rejection != null) return CommandResult(ok: false, error: rejection);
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
    await errors.close();
    await deltas.close();
    await completions.close();
    await snapshots.close();
    await events.close();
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
