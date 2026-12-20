@Timeout(Duration(minutes: 3)) // Allow a cold Go build in setUpAll.
library;

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/crypto/conduit_crypto.dart';
import 'package:conduit_mobile/core/crypto/pairing_uri.dart';
import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/endpoint_racer.dart';
import 'package:conduit_mobile/core/link/relay_connector.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:web_socket_channel/io.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'external_sources.dart';

const _loopback = EndpointKind.ENDPOINT_KIND_LOOPBACK;
const _relay = EndpointKind.ENDPOINT_KIND_RELAY;
const _ip = '127.0.0.1';
const _domain = 'relay.local';
const _confirm = 'conduit.confirm.v1';
late Directory _bin;

String _exe(String name) =>
    '${_bin.path}/$name${Platform.isWindows ? ".exe" : ""}';

Future<void> _deleteTemp(Directory dir) async {
  for (var attempt = 0; ; attempt++) {
    try {
      await dir.delete(recursive: true);
      return;
    } on FileSystemException catch (e) {
      // Windows can briefly retain the executable handle after process exit.
      if (!Platform.isWindows || e.osError?.errorCode != 32 || attempt == 5) {
        rethrow;
      }
      await Future<void>.delayed(Duration(milliseconds: 50 * (attempt + 1)));
    }
  }
}

Future<void> _build() async {
  _bin = Directory.systemTemp.createTempSync('conduit-cross-bin-');
  addTearDown(() => _deleteTemp(_bin));
  for (final name in ['conduit-relay', 'conduit']) {
    final result = await Process.run('go', [
      'build',
      if (name == 'conduit') '-tags=devfake',
      '-o',
      _exe(name),
      './cmd/$name',
    ], workingDirectory: '../gateway');
    expect(result.exitCode, 0, reason: '${result.stderr}');
  }
}

Future<int> _port() async {
  final socket = await ServerSocket.bind(_ip, 0);
  final port = socket.port;
  await socket.close();
  return port;
}

Future<DeviceIdentity> _identity() async {
  final seed = ConduitCrypto.generateEd25519Seed();
  final key = await ConduitCrypto.ed25519KeyPairFromSeed(seed);
  final pub = await ConduitCrypto.extractPublicKeyBytes(key);
  return DeviceIdentity(
    deviceId: await ConduitCrypto.deriveEntityId(pub),
    deviceName: 'E2E',
    platform: 'android',
    seed: seed,
    publicKeyBytes: pub,
    keyPair: key,
  );
}

class _Stack {
  final root = Directory.systemTemp.createTempSync('conduit-cross-');
  late final data = root.createTempSync('host-');
  late final env = {
    'CONDUIT_HOME': data.path,
    'CONDUIT_EXTRA_ROOTS': '',
    // Keep Codex discovery and scans inside the temporary fixture.
    'CODEX_HOME': root.createTempSync('standard-').path,
    'CONDUIT_EXTRA_CODEX_HOMES': '',
    'CONDUIT_CODEX_BIN': '',
    'PATH': root.path,
    'ProgramFiles': '${root.path}/apps',
    'ProgramW6432': '${root.path}/apps',
    'APPDATA': root.path,
    'XDG_CONFIG_HOME': root.path,
    'XDG_DATA_HOME': root.path,
    'USERPROFILE': root.path,
    'HOME': root.path,
    'NO_PROXY': '*',
  };
  late final int relayPort;
  late int lanPort;
  String get relayOrigin => 'ws://$_ip:$relayPort';
  String get relayUrl => '$relayOrigin/relay/client';
  String get lanUrl => 'ws://$_ip:$lanPort/ws';
  late Process gateway;
  late DeviceIdentity device;
  late PairedHost host;
  late HandshakeResult pairing;
  late _ObservedChannel lanChannel;

  Future<String> cli(List<String> args) async {
    final result = await Process.run(
      _exe('conduit'),
      args,
      environment: env,
      workingDirectory: root.path,
    );
    expect(result.exitCode, 0, reason: '${result.stderr}');
    return (result.stdout as String).trim();
  }

  Future<Process> start(
    String name,
    List<String> args,
    Future<bool> Function() ready,
  ) async {
    final child = await Process.start(
      _exe(name),
      args,
      environment: env,
      workingDirectory: root.path,
    );
    final log = StringBuffer();
    final outputs = [
      for (final stream in [child.stdout, child.stderr])
        stream.transform(utf8.decoder).forEach(log.write),
    ];
    int? exit;
    child.exitCode.then((code) => exit = code);
    addTearDown(() async {
      if (exit == null) child.kill();
      await child.exitCode;
      await Future.wait(outputs);
    });
    final watch = Stopwatch()..start();
    while (exit == null && watch.elapsed < const Duration(seconds: 10)) {
      if (await ready()) return child;
      await Future<void>.delayed(const Duration(milliseconds: 25));
    }
    fail('$name failed to start (exit $exit) $log');
  }

  Future<void> serve({required bool lan}) async {
    final runtime = File('${data.path}/runtime.json');
    if (runtime.existsSync()) runtime.deleteSync();
    lanPort = await _port();
    gateway = await start('conduit', [
      'serve',
      '-data-dir',
      data.path,
      '-adapters=fake,codex',
      '-addr',
      '${lan ? _ip : "0.0.0.0"}:$lanPort',
      '-lan=$lan',
      '-admin-addr',
      '$_ip:0',
      '-relay-url',
      relayOrigin,
      '-relay-domain',
      _domain,
    ], runtime.exists);
    final cfg = jsonDecode(await runtime.readAsString());
    expect(cfg['pid'], gateway.pid);
    expect(cfg['addr'], matches(r'^127\.0\.0\.1:[1-9]\d*$'));
    if (lan) {
      expect(cfg['listen_addr'], '$_ip:$lanPort');
      expect(cfg['addr'], isNot(cfg['listen_addr']));
    } else {
      expect(cfg['listen_addr'] ?? '', isEmpty);
    }
  }

  Future<void> pair() async {
    addTearDown(() => _deleteTemp(root));
    final hostKey = await cli(['relay-info', '-init', '-data-dir', data.path]);
    relayPort = await _port();
    await start(
      'conduit-relay',
      [
        '--addr',
        '$_ip:$relayPort',
        '--domain',
        _domain,
        '--hosts',
        hostKey,
        '--trust-proxy=loopback',
      ],
      () async {
        try {
          (await Socket.connect(_ip, relayPort)).destroy();
          return true;
        } on SocketException {
          return false;
        }
      },
    );
    await serve(lan: true);
    final out = await cli(['pair', '-qr=false']);
    final ticket = await PairingUriCodec.parse(out.split('Pairing URI: ').last);
    expect(ticket.hostId, hostKey.split(':').first);
    // Take the relay endpoint only from the encrypted confirmation.
    ticket.endpoints.removeWhere((e) => e.kind == _relay);
    expect(ticket.endpoints.single.kind, _loopback);
    expect(ticket.endpoints.single.url, lanUrl);
    device = await _identity();
    final conn = connection(
      connector: (uri) async => lanChannel = await _ObservedChannel.dial(uri),
    );
    pairing = await conn.connectAndPair(ticket: ticket, identity: device);
    expect(pairing.connectedUrl, lanUrl);
    expect(pairing.hostInfo.hostId, ticket.hostId);
    // Loopback is local to the ticket and omitted from remote host info.
    final relay = pairing.hostInfo.endpoints.single;
    expect(relay.kind, _relay);
    expect(relay.url, relayUrl);
    host = PairedHost(
      hostId: ticket.hostId,
      displayName: 'test',
      hostEd25519Pub: Uint8List.fromList(ticket.hostEd25519Pub),
      endpoints: [ticket.endpoints.single, relay],
      pairedAtMs: DateTime.now().millisecondsSinceEpoch,
    );
    await conn.dispose();
  }

  ConduitConnection connection({WebSocketConnector? connector}) {
    final c = ConduitConnection(
      allowLocalRelay: true,
      localRelayDomain: _domain,
      requireEncryptedConfirmation: true,
      connector: connector,
    );
    addTearDown(c.dispose);
    return c;
  }

  Future<HandshakeResult> connect(ConduitConnection c) => c.connectPaired(
    host: host.copyWith(
      endpoints: [host.endpoints.singleWhere((e) => e.kind == _relay)],
    ),
    identity: device,
  );
}

// Observe the actual upgrade and frames without substituting a peer.
class _ObservedChannel extends IOWebSocketChannel {
  _ObservedChannel(super.socket);
  final controls = <String>[];
  final frames = <WireEnvelope>[];
  final sent = <WireEnvelope>[];

  @override
  WebSocketSink get sink => _observed;
  late final _observed = _ObservedSink(super.sink, (frame) {
    if (frame is String) {
      controls.add(jsonDecode(frame)['type'] as String);
    } else if (sent.length < 3) {
      sent.add(WireEnvelope.fromBuffer(frame as List<int>));
    }
  });

  static Future<_ObservedChannel> dial(Uri uri) async {
    final socket = await WebSocket.connect(
      uri.toString(),
      protocols: uri.path == '/ws' ? [_confirm] : null,
      compression: CompressionOptions.compressionOff,
    );
    final channel = _ObservedChannel(socket);
    await channel.ready;
    return channel;
  }

  @override
  Stream<dynamic> get stream => super.stream.map((frame) {
    if (frame is String) {
      controls.add(jsonDecode(frame)['type'] as String);
    } else if (frames.length < 3) {
      frames.add(WireEnvelope.fromBuffer(frame as List<int>));
    }
    return frame;
  });

  void checkConfirmation(HandshakeResult result) {
    expect(frames[1].hasEncryptedFrame(), isTrue);
    expect(frames[1].encryptedFrame.counter, Int64.ONE);
    expect(result.bootId, matches(RegExp(r'^[a-fA-F0-9]+$')));
    expect(result.hostEpoch, isNotEmpty);
    expect(result.hostInfo.hostEpoch, result.hostEpoch);
  }
}

class _ObservedSink implements WebSocketSink {
  _ObservedSink(this.sink, this.observe);
  final WebSocketSink sink;
  final void Function(dynamic) observe;

  @override
  void add(dynamic data) {
    observe(data);
    sink.add(data);
  }

  @override
  Future<void> addStream(Stream<dynamic> stream) => sink.addStream(stream);
  @override
  void addError(Object error, [StackTrace? stackTrace]) =>
      sink.addError(error, stackTrace);
  @override
  Future<dynamic> close([int? code, String? reason]) =>
      sink.close(code, reason);
  @override
  Future<dynamic> get done => sink.done;
}

void main() {
  setUpAll(_build);
  late _Stack stack;
  setUp(() async {
    stack = _Stack();
    await stack.pair();
  });

  test('loopback pairing confirms relay in encrypted frame one', () {
    expect(stack.lanChannel.protocol, _confirm);
    expect(stack.pairing.hostInfo.gatewayVersion, '3.7.0');
    expect(stack.lanChannel.frames.first.pairResponse.accepted, isTrue);
    expect(stack.lanChannel.frames.first.pairResponse.hasHostInfo(), isFalse);
    stack.lanChannel.checkConfirmation(stack.pairing);
  });

  test(
    'relay confirmation restores host info and carries encrypted RPCs',
    () async {
      late _ObservedChannel wire;
      final c = stack.connection(
        connector: (uri) async => wire = await _ObservedChannel.dial(uri),
      );
      final hello = await stack.connect(c);
      // Go emits ready only after the gateway has answered open_data with
      // a valid data_auth for this connection on its reverse socket.
      expect(wire.controls, ['challenge', 'client_auth', 'ready']);
      final request = wire.sent.first.clientHello;
      expect(request.deviceId, stack.device.deviceId);
      expect(request.protocolVersion, ConduitCrypto.protocolVersion);
      expect(request.clientVersion, 'conduit-mobile/3.7.0');
      expect(hello.hostInfo.gatewayVersion, '3.7.0');
      expect(request.hasHostEpoch(), isFalse);
      expect(request.hasAfterHostRev(), isFalse);
      final plain = wire.frames.first.serverHello;
      expect(plain.accepted, isTrue);
      expect(plain.hasHostInfo(), isFalse);
      expect(plain.hostEpoch, isEmpty);
      wire.checkConfirmation(hello);
      expect(hello.hostInfo.hostId, stack.host.hostId);
      expect(hello.bootId, stack.pairing.bootId);
      expect(hello.activeEndpointKind, _relay);
      final delta = c.hostDeltas.first;
      await c.sendHostResume(hostEpoch: '', afterRev: Int64.ZERO);
      expect(
        (await delta.timeout(const Duration(seconds: 5))).hostEpoch,
        hello.hostEpoch,
      );
      await _usage(c);
      expect(wire.sent[1].encryptedFrame.counter, Int64.ONE);
      expect(wire.sent[2].encryptedFrame.counter, Int64(2));
    },
  );

  for (final mode in [AccessMode.lanOnly, AccessMode.relayOnly]) {
    test(
      '${mode.name} rejects 3.6.1 and reuses the pairing after upgrade',
      () async {
        final store = InMemoryDeviceStore(initialSeed: stack.device.seed);
        await store.saveAccessMode(mode);
        await store.savePairedHost(stack.host);
        var stale = true;
        final link = LinkStore(
          store: store,
          connectionFactory: () => stale
              ? ConduitConnection(
                  clientVersion: 'conduit-mobile/3.6.1',
                  allowLocalRelay: true,
                  localRelayDomain: _domain,
                  requireEncryptedConfirmation: true,
                )
              : stack.connection(),
        );
        addTearDown(link.dispose);
        await link.loadStoredState();
        await link.connectToHost(stack.host);
        expect(link.errorCode, ErrorCode.ERROR_CODE_UPGRADE_REQUIRED);
        expect(link.isConnected, isFalse);
        final saved = (await store.loadPairedHosts()).single;
        expect(saved.hostId, stack.host.hostId);
        stale = false;
        await link.connectToHost(saved);
        expect(link.errorCode, isNull);
        expect(link.isConnected, isTrue);
        await _usage(link.activeConnection!);
      },
    );
  }

  test('relay separates usage scans from read-only session access', () async {
    final c = stack.connection();
    await stack.connect(c);
    await checkExternalSources(c, stack.root);
  });

  test(
    'gateway forbids PairRequest inside an authenticated relay tunnel',
    () async {
      final socket = await WebSocket.connect(
        stack.relayUrl,
        compression: CompressionOptions.compressionOff,
      );
      addTearDown(socket.close);
      final auth = RelayConnector();
      final reply = Completer<WireEnvelope>();
      late StreamSubscription<dynamic> sub;
      sub = socket.listen((frame) {
        sub.pause();
        if (frame is String) {
          auth.receive(frame);
        } else {
          reply.complete(WireEnvelope.fromBuffer(frame as List<int>));
        }
      }, onDone: auth.close);
      sub.pause();
      addTearDown(sub.cancel);
      await auth.authenticate(
        domain: _domain,
        hostId: stack.host.hostId,
        identity: stack.device,
        send: socket.add,
        resume: sub.resume,
      );
      // Replay the exact signed request accepted on LAN. The relay rule
      // must take precedence over the now-consumed ticket.
      socket.add(stack.lanChannel.sent.first.writeToBuffer());
      sub.resume();
      final response = (await reply.future.timeout(const Duration(seconds: 5)))
          .pairResponse;
      expect(response.accepted, isFalse);
      expect(response.error.code, ErrorCode.ERROR_CODE_FORBIDDEN);
      expect(response.error.message, contains('relay'));
    },
  );

  test(
    'relay sustains concurrent RPCs and multi-chunk VFS round trip',
    () async {
      final c = stack.connection();
      await stack.connect(c);
      final workspace = stack.root.createTempSync('workspace-');
      final created = await c.sendCommandOrThrow(
        Command(
          submitInput: SubmitInputRequest(
            newSession: NewSessionTarget(
              agentId: 'fake',
              workspaceRoot: workspace.path,
            ),
            text: 'create upload session',
          ),
        ),
      );
      final sid = created.submitInput.sessionId;
      expect(sid, isNotEmpty);
      final vfs = VfsClient(
        connectionGetter: () => c,
        downloadRoot: stack.root,
      );
      final bytes = Uint8List.fromList(
        List.generate(256 * 1024 + 37, (i) => (i * 37 + (i >> 16)) & 255),
      );
      final file = await File('${workspace.path}/payload.bin')
          .writeAsBytes(bytes);
      final progress = <double>[];
      await Future.wait([
        () async {
          final attachment = await vfs.uploadFileChunked(
            sessionId: sid,
            file: file,
            filename: 'payload.bin',
            mimeType: 'application/octet-stream',
            onProgress: progress.add,
          );
          expect(attachment.sizeBytes.toInt(), bytes.length);
          expect(progress, hasLength(5));
          expect(progress.last, 1);
          expect(
            await vfs.fetchBlob(sid, attachment.blobId),
            orderedEquals(bytes),
          );
        }(),
        for (var i = 0; i < 12; i++) _usage(c, filter: 'agent-$i'),
      ]);
      expect(c.pendingCommands, isEmpty);
    },
  );

  for (final mode in AccessMode.values) {
    test('EndpointRacer ${mode.name} selects a confirmed connection', () async {
      var host = stack.host;
      if (mode == AccessMode.auto) {
        // Accept TCP but never complete the upgrade. A refused connection
        // would trigger immediate fallback and never exercise the 250 ms timer.
        final stalled = await ServerSocket.bind(_ip, 0);
        final sockets = <Socket>[];
        stalled.listen(sockets.add);
        addTearDown(() async {
          await stalled.close();
          for (final s in sockets) {
            s.destroy();
          }
        });
        host = host.copyWith(
          endpoints: [
            HostEndpoint(kind: _loopback, url: 'ws://$_ip:${stalled.port}/ws'),
            host.endpoints.singleWhere((e) => e.kind == _relay),
          ],
        );
      }
      final clock = Stopwatch()..start();
      final starts = <int>[];
      final racer = EndpointRacer(
        createConnection: () {
          starts.add(clock.elapsedMilliseconds);
          return stack.connection();
        },
        hasWifi: () => true,
      );
      addTearDown(racer.cancel);
      final winner = await racer.race(
        host: host,
        identity: stack.device,
        mode: mode,
        hostEpoch: stack.pairing.hostEpoch,
        afterHostRev: Int64.ZERO,
      );
      if (mode == AccessMode.auto) {
        expect(starts, hasLength(2));
        expect(starts.last - starts.first, inInclusiveRange(230, 1500));
      } else {
        expect(starts, hasLength(1));
      }
      final lan = mode == AccessMode.lanOnly;
      expect(winner.result.activeEndpointKind, lan ? _loopback : _relay);
      expect(winner.result.connectedUrl, lan ? stack.lanUrl : stack.relayUrl);
      expect(winner.result.bootId, stack.pairing.bootId);
      await _usage(winner.connection);
    });
  }

  test('pure relay restart retains pairing without a data listener', () async {
    stack.gateway.kill();
    await stack.gateway.exitCode;
    await stack.serve(lan: false);
    // The requested data port must be free even on loopback.
    final probe = await ServerSocket.bind(_ip, stack.lanPort);
    await probe.close();
    final store = InMemoryDeviceStore(initialSeed: stack.device.seed);
    await store.saveAccessMode(AccessMode.relayOnly);
    await store.savePairedHost(stack.host);
    final link = LinkStore(store: store, connectionFactory: stack.connection);
    addTearDown(link.dispose);
    await link.loadStoredState();
    final ready = Completer<HandshakeResult>();
    link.onConnectedCallback = (_, result) => ready.complete(result);
    await link.connectToHost(stack.host);
    final hello = await ready.future.timeout(const Duration(seconds: 15));
    final c = link.activeConnection!;
    expect(hello.activeEndpointKind, _relay);
    expect(hello.hostInfo.endpoints.single.kind, _relay);
    expect(hello.hostInfo.endpoints.single.url, stack.relayUrl);
    expect(hello.bootId, isNot(stack.pairing.bootId));
    await _usage(c);
  });

  test('live device revocation closes relay and rejects reconnect', () async {
    final c = stack.connection();
    await stack.connect(c);
    await _usage(c);
    final closed = c.disconnections.first;
    expect(
      await stack.cli([
        'devices',
        '-db',
        '${stack.data.path}/gateway.db',
        '-revoke',
        stack.device.deviceId,
      ]),
      contains('revoked=true'),
    );
    await closed.timeout(const Duration(seconds: 3));
    expect(c.isConnected, isFalse);
    await expectLater(
      stack.connect(stack.connection()),
      throwsA(
        isA<RelayAdmissionException>().having((e) => e.code, 'code', 'denied'),
      ),
    );
  });
}

Future<void> _usage(ConduitConnection c, {String filter = ''}) async {
  final result = await c.sendCommandOrThrow(
    Command(
      getUsageStats: GetUsageStatsRequest(range: '30d', agentIdFilter: filter),
    ),
  );
  expect(result.getUsageStats.report.range, '30d');
  expect(result.getUsageStats.report.agentIdFilter, filter);
}
