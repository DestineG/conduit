import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:conduit_mobile/core/intent/download_coordinator.dart';
import 'package:conduit_mobile/core/intent/upload_and_vfs.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/rpc_exception.dart';
import 'package:conduit_mobile/core/storage/download_cache.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pbenum.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

const legacy = 'file_0123456789abcdef01234567';
const version = '$legacy.v1.1234567890abcdef12345678';

class _Connection extends Fake implements ConduitConnection {
  String handle = version;
  int prepares = 0, fetches = 0, conflicts = 0;
  bool stalled = false, truncated = false;
  final started = Completer<void>();
  Completer<void>? block;

  @override
  EndpointKind get activeEndpointKind=>EndpointKind.ENDPOINT_KIND_LAN;
  @override
  bool get isConnected => true;
  @override
  Future<CommandResult> sendCommandOrThrow(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
    String fallbackError = '',
  }) async {
    if (command.hasPrepareFileAccess()) {
      prepares++;
      return CommandResult(
        prepareFileAccess: PrepareFileAccessResponse(
          name: 'README.md',
          sizeBytes: Int64(3),
          blobId: handle,
        ),
      );
    }
    fetches++;
    if (!started.isCompleted) started.complete();
    await block?.future;
    if (conflicts-- > 0) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_CONFLICT,
        message: 'busy',
      );
    }
    return CommandResult(
      fetchBlob: FetchBlobResponse(
        data: utf8.encode(truncated ? 'ab' : 'abc'),
        eof: !stalled,
        nextOffset: Int64(stalled ? 0 : 3),
      ),
    );
  }
}

void main() {
  late Directory root;
  late _Connection conn;
  late VfsClient media;
  var host = 'one';
  setUp(() {
    root = Directory.systemTemp.createTempSync('managed');
    conn = _Connection();
    host = 'one';
    media = VfsClient(
      connectionGetter: () => conn,
      hostIdGetter: () => host,
      downloadRoot: root,
    );
  });
  tearDown(() async {
    await media.downloads.cache.prune();
    if (root.existsSync()) root.deleteSync(recursive: true);
  });
  Future<DownloadLease> get({
    DownloadToken? token,
    void Function(int, int)? progress,
  }) => media.downloads.download(
    sessionId: 's',
    filePath: 'README.md',
    token: token,
    onProgress: progress,
  );
  List<File> parts() => root
      .listSync(recursive: true)
      .whereType<File>()
      .where((f) => f.path.endsWith('.part'))
      .toList();

  test('safe filenames respect byte and character limits', () {
    expect(safeDownloadName(' ../foo\\. a:<>\u202E.md. '), 'a____.md');
    expect(safeDownloadName('..'), 'conduit_file');
    final long = safeDownloadName('${'图' * 180}.png');
    expect(utf8.encode(long).length, lessThanOrEqualTo(180));
    expect(long, endsWith('.png'));
  });
  test(
    'atomic publication, fresh preparation, host isolation and cache hit',
    () async {
      conn.block = Completer();
      final pending = get();
      await conn.started.future;
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(parts(), hasLength(1));
      conn.block!.complete();
      final first = await pending;
      expect(first.cacheHit, isFalse);
      expect(first.file.readAsStringSync(), 'abc');
      expect(parts(), isEmpty);
      await first.release();
      final second = await get();
      expect(second.cacheHit, isTrue);
      expect(conn.prepares, 2);
      expect(conn.fetches, 1);
      await second.release();
      host = 'two';
      final other = await get();
      expect(other.file.path, isNot(first.file.path));
      expect(conn.fetches, 2);
      await other.release();
    },
  );
  test('legacy handles always fetch again', () async {
    conn.handle = legacy;
    await (await get()).release();
    await (await get()).release();
    expect(conn.fetches, 2);
  });
  test(
    'bare gallery handles fetch fresh bytes despite matching seed ID',
    () async {
      for (var i = 0; i < 2; i++) {
        final lease = await media.downloads.download(
          sessionId: 's',
          blobId: legacy,
          filename: 'image.png',
          sizeBytes: 3,
          seed: utf8.encode('old'),
          seedBlobId: legacy,
        );
        expect(lease.cacheHit, isFalse);
        expect(await lease.file.readAsString(), 'abc');
        await lease.release();
      }
      expect(conn.fetches, 2);
    },
  );

  test('unknown-size attachments reuse only digest-verified bytes', () async {
    Future<DownloadLease> attachment({
      bool seed = false,
    }) => media.downloads.download(
      sessionId: 's',
      blobId: 'att_unknown',
      filename: 'original.png',
      sizeBytes: -1,
      sha256Hex:
          'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
      seed: seed ? utf8.encode('abc') : null,
      seedBlobId: 'att_unknown',
    );
    await (await attachment(seed: true)).release();
    final hit = await attachment();
    expect(hit.cacheHit, isTrue);
    expect(hit.sizeBytes, 3);
    expect(conn.fetches, 0);
    await hit.release();
    await hit.file.writeAsString('bad');
    final refreshed = await attachment();
    expect(refreshed.cacheHit, isFalse);
    expect(conn.fetches, 1);
    await refreshed.release();
  });

  test('shared flight with independent cancellation', () async {
    conn.block = Completer();
    final token = DownloadToken();
    final first = get(token: token);
    await conn.started.future;
    final joined = Completer<void>();
    final second = get(
      progress: (_, _) {
        if (!joined.isCompleted) joined.complete();
      },
    );
    await joined.future;
    final cancelled = expectLater(first, throwsA(isA<DownloadCancelled>()));
    token.cancel();
    await cancelled;
    conn.block!.complete();
    final result = await second;
    expect(conn.fetches, 1);
    await result.release();
  });
  for (final switchHost in [false, true]) {
    test(
      'last cancellation removes partial files, switch host $switchHost',
      () async {
        conn.block = Completer();
        final token = DownloadToken();
        final pending = get(token: token);
        await conn.started.future;
        final cancelled = expectLater(
          pending,
          throwsA(isA<DownloadCancelled>()),
        );
        if (switchHost) {
          host = 'two';
          media.clearCache();
        } else {
          token.cancel();
        }
        await cancelled;
        await Future<void>.delayed(const Duration(milliseconds: 50));
        expect(parts(), isEmpty);
        expect(root.listSync(recursive: true).whereType<File>(), isEmpty);
        conn.block!.complete();
      },
    );
  }
  test('LRU refresh keeps the recently read entry', () async {
    final cache = DownloadCache(root: () async => root, maxFiles: 2);
    final client = VfsClient(
      connectionGetter: () => conn,
      hostIdGetter: () => host,
      cache: cache,
    );
    Future<File> read(String session) async {
      final result = await client.downloads.download(
        sessionId: session,
        filePath: 'f',
      );
      await result.release();
      return result.file;
    }

    final a = await read('a');
    final b = await read('b');
    b.setLastModifiedSync(DateTime.now().subtract(const Duration(hours: 1)));
    a.setLastModifiedSync(DateTime.now().subtract(const Duration(hours: 2)));
    await read('a');
    final c = await read('c');
    expect(a.existsSync(), isTrue);
    expect(b.existsSync(), isFalse);
    expect(c.existsSync(), isTrue);
  });
  test('conflict refreshes metadata and retries exactly once', () async {
    conn.conflicts = 1;
    await (await get()).release();
    expect(conn.prepares, 2);
    expect(conn.fetches, 2);
    host = 'two';
    conn.conflicts = 2;
    await expectLater(
      get(),
      throwsA(predicate((e) => e.toString().contains('文件正在被修改，请稍后重试'))),
    );
    expect(conn.fetches, 4);
    expect(parts(), isEmpty);
  });
  test('invalid offsets and truncated output never publish', () async {
    conn.stalled = true;
    await expectLater(get(), throwsStateError);
    conn.stalled = false;
    conn.truncated = true;
    await expectLater(get(), throwsStateError);
    expect(root.listSync(recursive: true).whereType<File>(), isEmpty);
  });
  test(
    'verified attachments can be seeded and reused, bad hashes fail',
    () async {
      const sha =
          'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad';
      final lease = await media.downloads.download(
        sessionId: 's',
        blobId: 'att_x',
        filename: 'a',
        sizeBytes: 3,
        seed: utf8.encode('abc'),
        seedBlobId: 'att_x',
        sha256Hex: sha,
      );
      await lease.release();
      final hit = await media.downloads.download(
        sessionId: 's',
        blobId: 'att_x',
        filename: 'a',
        sizeBytes: 3,
        sha256Hex: sha,
      );
      expect(hit.cacheHit, isTrue);
      expect(conn.fetches, 0);
      await hit.release();
      await expectLater(
        media.downloads.download(
          sessionId: 's',
          blobId: 'att_y',
          filename: 'a',
          sizeBytes: 3,
          sha256Hex: 'bad',
        ),
        throwsStateError,
      );
      expect(parts(), isEmpty);
    },
  );
  test(
    'eviction respects leases, failed launches and persisted share expiry',
    () async {
      final cache = DownloadCache(root: () async => root, maxFiles: 0);
      final client = VfsClient(
        connectionGetter: () => conn,
        hostIdGetter: () => host,
        cache: cache,
      );
      Future<DownloadLease> next() =>
          client.downloads.download(sessionId: 's', filePath: 'f');
      final first = await next();
      await cache.prune();
      expect(first.file.existsSync(), isTrue);
      await first.protectShare(() async => false);
      await first.release();
      expect(first.file.existsSync(), isFalse);
      final shared = await next();
      await shared.protectShare(() async => true);
      await shared.release();
      final restarted = DownloadCache(root: () async => root, maxBytes: 0);
      await restarted.prune();
      expect(shared.file.existsSync(), isTrue);
      final lock = shared.file.parent.listSync().whereType<File>().singleWhere(
        (f) => f.path.contains('.share-'),
      );
      lock.setLastModifiedSync(
        DateTime.now().subtract(const Duration(hours: 25)),
      );
      await restarted.prune();
      expect(shared.file.existsSync(), isFalse);
    },
  );
}
