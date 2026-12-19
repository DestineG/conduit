import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _Connection extends ConduitConnection {
  bool interrupt = false;
  final commands = <Command>[];
  @override
  bool get isConnected => true;
  @override
  EndpointKind activeEndpointKind = EndpointKind.ENDPOINT_KIND_RELAY;
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    commands.add(command);
    if (command.hasUploadBlobChunk()) {
      final chunk = command.uploadBlobChunk;
      if (interrupt && commands.length == 2) throw StateError('lost response');
      return CommandResult(
        ok: true,
        uploadBlobChunk: UploadBlobChunkResponse(
          uploadId: chunk.uploadId,
          receivedBytes: chunk.offset + Int64(chunk.data.length),
          completed: chunk.isLast,
          blobId: chunk.isLast ? 'blob' : '',
        ),
      );
    }
    if (command.hasSubmitInput() && commands.length == 1) {
      throw StateError('lost response');
    }
    return CommandResult(
      ok: true,
      fetchBlob: command.hasFetchBlob() ? FetchBlobResponse(eof: true) : null,
    );
  }
}

class _Secure extends Fake implements FlutterSecureStorage {
  int writes = 0, reads = 0;
  String? stored;
  bool corrupt = false, failRead = false, failWrite = false;

  @override
  dynamic noSuchMethod(Invocation invocation) {
    if (invocation.memberName == #read) {
      reads++;
      if (failRead) throw StateError('locked');
      return Future<String?>.value(
        corrupt && stored != null ? base64Encode(Uint8List(32)) : stored,
      );
    }
    if (invocation.memberName == #write) {
      writes++;
      if (failWrite) throw StateError('locked');
      stored = invocation.namedArguments[#value] as String;
      return Future<void>.value();
    }
    return super.noSuchMethod(invocation);
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const fallback = 'fallback.conduit.device.ed25519_seed.v1';
  final seed = Uint8List(32)..[0] = 55;
  late SharedPreferences prefs;
  late _Secure secure;
  late LocalDeviceStore store;
  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    prefs = await SharedPreferences.getInstance();
    secure = _Secure();
    store = LocalDeviceStore(
      prefs: prefs,
      secureStorage: secure,
      allowPlaintextFallback: false,
    );
  });
  test('retry is identical even if caller mutates attachment or changes draft fields', () async {
    final scope = ConduitAppScope(store: InMemoryDeviceStore());
    addTearDown(scope.dispose);
    final conn = _Connection();
    scope.link.debugSetConnectionState(
      connection: conn,
      status: ConnectionStatus.connected,
    );
    final attachment = AttachmentRef(blobId: 'blob');
    await expectLater(
      scope.commands.submitToSession(
        cmdId: 'id',
        sessionId: 's',
        text: 'original',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_ENQUEUE,
        attachments: [attachment],
        baseDraftRev: Int64(42),
        clearDraft: true,
      ),
      throwsStateError,
    );
    attachment.blobId = 'mutated';
    final pending = scope.intents.pendingForSession('s').single;
    expect(pending.attachments.single.blobId, 'blob');
    expect(
      () => pending.attachments.single.blobId = 'mutated',
      throwsUnsupportedError,
    );
    await scope.commands.submitToSession(
      cmdId: 'id',
      sessionId: 's',
      text: 'changed',
      attachments: [],
      clearDraft: false,
    );
    expect(
      conn.commands.last.writeToBuffer(),
      conn.commands.first.writeToBuffer(),
    );
    expect(conn.commands.last.submitInput.baseDraftRev, Int64(42));
    expect(conn.commands.last.submitInput.clearDraft, isTrue);
  });

  test(
    'concurrent migration reads back the same device before deleting fallback',
    () async {
      await prefs.setString(fallback, base64Encode(seed));
      final expected = await InMemoryDeviceStore(initialSeed: seed)
          .loadOrCreateIdentity();
      final devices = await Future.wait([
        store.loadOrCreateIdentity(),
        store.loadOrCreateIdentity(),
      ]);
      expect(devices.map((d) => d.deviceId), everyElement(expected.deviceId));
      expect(secure.writes, 1);
      expect(secure.reads, 3);
      expect(secure.stored, base64Encode(seed));
      expect(prefs.containsKey(fallback), false);
    },
  );
  test(
    'read-back mismatch retains fallback and blocks identity replacement',
    () async {
      await prefs.setString(fallback, base64Encode(seed));
      secure.corrupt = true;
      await expectLater(
        store.loadOrCreateIdentity(),
        throwsA(isA<SecureStorageUnavailableException>()),
      );
      expect(prefs.getString(fallback), base64Encode(seed));
      secure.corrupt = false;
      expect((await store.loadOrCreateIdentity()).seed, seed);
    },
  );
  test(
    'secure storage errors never create plaintext or rotate a locked identity',
    () async {
      secure.failRead = true;
      await expectLater(
        store.loadOrCreateIdentity(),
        throwsA(isA<SecureStorageUnavailableException>()),
      );
      expect(secure.writes, 0);
      secure.failRead = false;
      secure.failWrite = true;
      await expectLater(
        store.loadOrCreateIdentity(),
        throwsA(isA<SecureStorageUnavailableException>()),
      );
      expect(prefs.containsKey(fallback), false);
    },
  );
  test('transport and access mode persist with safe legacy defaults', () async {
    final host = PairedHost(
      hostId: 'h',
      displayName: 'host',
      hostEd25519Pub: seed,
      pairedAtMs: 1,
      endpoints: [
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_RELAY,
          url: 'wss://relay',
        ),
      ],
    );
    await store.savePairedHost(host);
    expect(
      (await store.loadPairedHosts()).single.endpoints.single.kind,
      EndpointKind.ENDPOINT_KIND_RELAY,
    );
    expect(
      PairedHost.fromJson({
        ...host.toJson(),
        'endpoints': [
          {'url': 'ws://10.1.1.1'},
        ],
      }).endpoints.single.kind,
      EndpointKind.ENDPOINT_KIND_LAN,
    );
    expect(await store.loadAccessMode(), AccessMode.auto);
    for (final mode in AccessMode.values) {
      await store.saveAccessMode(mode);
      expect(await LocalDeviceStore(prefs: prefs).loadAccessMode(), mode);
    }
    for (final addr in [
      '127.0.0.1',
      'localhost',
      '[::1]',
      '10.1.1.1',
      '172.16.0.1',
      '192.168.1.1',
    ]) {
      expect(PairedHost.normalizeWsUrl(addr), 'ws://$addr/ws');
    }
    expect(
      PairedHost.normalizeWsUrl('example.org:18420'),
      'wss://example.org:18420/ws',
    );
    expect(
      PairedHost.normalizeWsUrl('172.32.0.1/path'),
      'wss://172.32.0.1/path',
    );
  });
  test('interrupted upload reuses reservation and retries only unacknowledged offset', () async {
    final dir = await Directory.systemTemp.createTemp('resume');
    addTearDown(() => dir.delete(recursive: true));
    final file = await File('${dir.path}/file').writeAsBytes(Uint8List(131073));
    final conn = _Connection()..interrupt = true;
    addTearDown(conn.dispose);
    final vfs = VfsClient(connectionGetter: () => conn);
    Future<AttachmentRef> upload() => vfs.uploadFileChunked(
      sessionId: 's',
      file: file,
      filename: 'file',
      mimeType: 'text/plain',
    );
    await expectLater(upload(), throwsStateError);
    expect((await upload()).blobId, 'blob');
    final sent = conn.commands;
    expect(sent.map((c) => c.uploadBlobChunk.offset.toInt()), [
      0,
      65536,
      65536,
      131072,
    ]);
    expect(sent.map((c) => c.uploadBlobChunk.uploadId).toSet(), hasLength(1));
    expect(sent[1].cmdId, isNotEmpty);
    expect(sent[1].cmdId, sent[2].cmdId);
    expect(sent[0].cmdId, isNot(sent[1].cmdId));
    expect(sent[1].uploadBlobChunk, sent[2].uploadBlobChunk);
    await upload();
    expect(
      sent.last.uploadBlobChunk.uploadId,
      isNot(sent.first.uploadBlobChunk.uploadId),
    );
  });
  test(
    'VFS partitions uploads and bounds both download commands per transport',
    () async {
      final dir = await Directory.systemTemp.createTemp('chunks');
      addTearDown(() => dir.delete(recursive: true));
      final file = await File('${dir.path}/file')
          .writeAsBytes(Uint8List(256 * 1024 + 1));
      for (final kind in [
        EndpointKind.ENDPOINT_KIND_RELAY,
        EndpointKind.ENDPOINT_KIND_LAN,
      ]) {
        final conn = _Connection()..activeEndpointKind = kind;
        final vfs = VfsClient(connectionGetter: () => conn);
        final size =
            (kind == EndpointKind.ENDPOINT_KIND_RELAY ? 64 : 256) * 1024;
        await vfs.uploadFileChunked(
          sessionId: 's',
          file: file,
          filename: 'file',
          mimeType: 'text/plain',
        );
        expect(conn.commands.map((c) => c.uploadBlobChunk.data.length), [
          ...List.filled(256 * 1024 ~/ size, size),
          1,
        ]);
        await vfs.readFileChunk('s', 'file', maxBytes: 999999);
        expect(conn.commands.last.readFileChunk.maxBytes, size);
        await vfs.fetchBlob('s', 'blob');
        expect(conn.commands.last.fetchBlob.maxBytes, size);
        await conn.dispose();
      }
    },
  );
}
