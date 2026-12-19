import 'dart:async';
import 'dart:typed_data';

import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/app.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:fixnum/fixnum.dart';

const lan = EndpointKind.ENDPOINT_KIND_LAN;
const relay = EndpointKind.ENDPOINT_KIND_RELAY;
final paired = PairedHost(
  hostId: 'desk',
  displayName: 'Desktop',
  hostEd25519Pub: Uint8List(32),
  pairedAtMs: 1,
  endpoints: [
    HostEndpoint(kind: lan, url: 'ws://10.0.0.1/ws'),
    HostEndpoint(kind: relay, url: 'wss://example.org/relay/client'),
  ],
);

class Trial extends ConduitConnection {
  Trial({this.automatic = false});
  final bool automatic;
  bool disposed = false;
  final verified = Completer<void>();
  late HostEndpoint endpoint;
  final sent = <AppEnvelope>[];
  final download = Completer<CommandResult>();
  final deltas = StreamController<HostDelta>.broadcast();
  @override
  Stream<HostDelta> get hostDeltas => deltas.stream;
  void publishSnapshot() => deltas.add(
    HostDelta(
      directorySnapshot: DirectorySnapshot(hostEpoch: 'epoch', rev: Int64(10)),
    ),
  );
  final dropped = StreamController<String>.broadcast();
  @override
  Stream<String> get disconnections => dropped.stream;
  @override
  EndpointKind get activeEndpointKind => endpoint.kind;
  @override
  bool get isConnected => verified.isCompleted && !disposed;
  @override
  Future<HandshakeResult> connectPaired({
    required PairedHost host,
    required DeviceIdentity identity,
    String? overrideUrl,
    String hostEpoch = '',
    Int64? afterHostRev,
    Duration timeout = const Duration(seconds: 32),
  }) async {
    endpoint = host.endpoints.single;
    if (automatic) verified.complete();
    await verified.future;
    return HandshakeResult(
      hostInfo: HostInfo(hostId: host.hostId),
      connectedUrl: endpoint.url,
      activeEndpointKind: endpoint.kind,
      heartbeatIntervalMs: 15000,
      bootId: 'abc',
      hostEpoch: 'epoch',
    );
  }

  @override
  Future<void> sendAppEnvelope(AppEnvelope appEnv) async => sent.add(appEnv);
  @override
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
    String fallbackError = '',
  }) => download.future;
  @override
  Future<void> dispose() {
    disposed = true;
    return super.dispose();
  }
}
