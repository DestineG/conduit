import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import '../link/rpc_exception.dart';
import '../storage/download_cache.dart';
import 'upload_and_vfs.dart';

bool shouldPrepareFileAccess(String filePath, String blobId) =>
    filePath.isNotEmpty && (blobId.isEmpty || blobId.startsWith('file_'));

class DownloadToken {
  bool _cancelled = false;
  bool get cancelled => _cancelled;
  void Function()? _abort;
  void cancel() {
    _cancelled = true;
    _abort?.call();
  }
}

class _Flight {
  String? targetPath;
  int? received;
  final waiters =
      <
        DownloadToken,
        ({Completer<DownloadLease> result, void Function(int, int)? progress})
      >{};
  void report(int bytes, int total) {
    received = bytes;
    for (final w in waiters.values.toList()) {
      w.progress?.call(bytes, total);
    }
  }
}

class DownloadCoordinator {
  DownloadCoordinator(this.media, this.cache, this.hostId);
  final VfsClient media;
  final DownloadCache cache;
  final String Function() hostId;
  final _flights = <String, _Flight>{};
  bool get hasActiveDownloads => _flights.isNotEmpty;
  int _generation = 0;

  void abort() {
    _generation++;
    for (final flight in _flights.values.toList()) {
      for (final token in flight.waiters.keys.toList()) {
        token.cancel();
      }
    }
  }

  Future<DownloadLease> download({
    required String sessionId,
    String filePath = '',
    String blobId = '',
    String filename = '',
    String mimeType = '',
    int sizeBytes = -1,
    String sha256Hex = '',
    Uint8List? seed,
    String seedBlobId = '',
    DownloadToken? token,
    void Function(int, int)? onProgress,
  }) async {
    final host = hostId();
    final generation = _generation;
    final request = token ?? DownloadToken();
    final usePath = shouldPrepareFileAccess(filePath, blobId);
    bool stale() => hostId() != host || _generation != generation;
    for (var attempt = 0; ; attempt++) {
      if (stale() || request.cancelled) throw DownloadCancelled();
      try {
        Uint8List? local;
        if (usePath) {
          final meta = await media.prepareFileAccess(sessionId, filePath);
          blobId = meta.blobId;
          filename = meta.name;
          mimeType = meta.mimeType;
          sizeBytes = meta.sizeBytes.toInt();
          if (blobId.isEmpty && meta.previewText.isNotEmpty) {
            local = utf8.encode(meta.previewText);
            blobId = 'preview:$filePath';
          }
        }
        if (blobId.isEmpty) throw StateError('网关未返回可下载的文件句柄');
        final versioned = RegExp(r'^file_.+\.v1\.[a-fA-F0-9]{24}$')
            .hasMatch(blobId);
        final digest = blobId.startsWith('att_') ? sha256Hex : '';
        final reusable = host.isNotEmpty && (versioned || digest.isNotEmpty);
        if (seed != null &&
            seedBlobId == blobId &&
            (versioned || (blobId.startsWith('att_') && seed.isNotEmpty)) &&
            (sizeBytes < 0 || seed.length == sizeBytes)) {
          // Keep unknown sizes stable in the cache key across seeded and
          // unseeded requests. The lease reports the actual file length.
          local = seed;
        }
        final key = await downloadKey(host, sessionId, blobId, sizeBytes);
        if (stale() || request.cancelled) throw DownloadCancelled();
        final flight = _flights.putIfAbsent(key, _Flight.new);
        final result = Completer<DownloadLease>();
        flight.waiters[request] = (result: result, progress: onProgress);
        request._abort = () {
          if (flight.waiters.remove(request) != null) {
            result.completeError(DownloadCancelled());
          }
          if (flight.waiters.isEmpty && _flights[key] == flight) {
            _flights.remove(key);
            final path = flight.targetPath;
            if (path != null) media.cancelPendingChunk(path);
          }
        };
        if (flight.waiters.length == 1) {
          bool stopped() => stale() || flight.waiters.isEmpty;
          final bytes = local;
          final work = cache.acquire(
            key: key,
            name: filename,
            mime: mimeType,
            size: sizeBytes,
            reusable: reusable,
            digest: digest,
            cancelled: stopped,
            write: (part) async {
              if (bytes != null) {
                await part.writeAsBytes(bytes, flush: true);
              } else {
                flight.targetPath = part.path;
                flight.report(0, sizeBytes);
                await media.downloadBlobToFile(
                  sessionId: sessionId,
                  blobId: blobId,
                  targetPath: part.path,
                  isCancelled: stopped,
                  expectedTotalBytes: sizeBytes < 0 ? null : sizeBytes,
                  onProgress: (n) => flight.report(n, sizeBytes),
                );
              }
            },
          );
          unawaited(_finish(key, flight, work));
        } else if (flight.received != null) {
          onProgress?.call(flight.received!, sizeBytes);
        }
        final lease = await result.future;
        if (stale() || request.cancelled) {
          await lease.release();
          throw DownloadCancelled();
        }
        return lease;
      } on ConduitRpcException catch (e) {
        if (!e.isConflict || !usePath) rethrow;
        if (attempt > 0) throw StateError('文件正在被修改，请稍后重试');
      } finally {
        request._abort = null;
      }
    }
  }

  Future<void> _finish(
    String key,
    _Flight flight,
    Future<DownloadLease> work,
  ) async {
    DownloadLease? lease;
    try {
      lease = await work;
      for (final waiter in flight.waiters.values) {
        waiter.result.complete(lease.retain());
      }
    } catch (e, stack) {
      for (final waiter in flight.waiters.values) {
        waiter.result.completeError(e, stack);
      }
    } finally {
      flight.waiters.clear();
      if (_flights[key] == flight) _flights.remove(key);
      await lease?.release();
    }
  }
}
