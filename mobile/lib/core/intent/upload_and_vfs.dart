import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../link/conduit_connection.dart';
import '../link/rpc_exception.dart';
import '../link/transport_limits.dart';
import '../platform/file_transfer_service.dart';
import '../storage/download_cache.dart';
import 'download_coordinator.dart';

typedef _UploadKey = ({
  String host,
  String session,
  String attachment,
  String path,
  String filename,
  String mime,
  int size,
  DateTime modified,
});

bool _isExplicitStagingLoss(ConduitRpcException e) {
  if (e.isNotFound) return true;
  if (!e.isConflict || e.detailJson.isEmpty) return false;
  try {
    final detail = jsonDecode(e.detailJson);
    return detail is Map && detail['reason'] == 'upload_staging_lost';
  } on FormatException {
    return false;
  }
}

class _UploadProtocolError extends StateError {
  _UploadProtocolError() : super('附件上传进度异常');
}

class _PendingUpload {
  final id = const Uuid().v4();
  int offset = 0;
  int? unconfirmedLength;
  DateTime updated = DateTime.now();
  bool active = false;
}

/// L3 VFS & binary transfer client for `UploadBlobChunk`,
/// `PrepareFileAccess`, `ReadFileChunk`, `GetImageThumbnail` (raw bytes),
/// and chunked `FetchBlob` downloads.
class VfsClient {
  VfsClient({
    required ConduitConnection? Function() connectionGetter,
    FileTransferService? fileTransferService,
    String Function()? hostIdGetter,
    Directory? downloadRoot,
    DownloadCache? cache,
  }) : _getConn = connectionGetter,
       _hostId = hostIdGetter ?? (() => ''),
       fileTransferService = fileTransferService ?? FileTransferService() {
    downloads = DownloadCoordinator(
      this,
      cache ??
          DownloadCache(
            root: () async {
              if (downloadRoot != null) return downloadRoot;
              final path = await this.fileTransferService.getDownloadCacheDir();
              if (path == null || path.isEmpty) throw StateError('无法访问下载缓存');
              return Directory(path);
            },
          ),
      _hostId,
    );
  }

  late final DownloadCoordinator downloads;
  int _transfers = 0;
  bool get hasActiveVfsTransfer =>
      _transfers > 0 || downloads.hasActiveDownloads;

  Future<T> _transfer<T>(Future<T> Function() action) async {
    _transfers++;
    try {
      return await action();
    } finally {
      _transfers--;
    }
  }

  Future<DownloadLease> seedCachedBytes({
    required String sessionId,
    required String filePath,
    required String blobId,
    required String filename,
    required String mimeType,
    required int sizeBytes,
    required String sha256Hex,
    required Uint8List bytes,
    required String seedBlobId,
    DownloadToken? token,
    void Function(int, int)? onProgress,
  }) => downloads.download(
    sessionId: sessionId,
    filePath: filePath,
    blobId: blobId,
    filename: filename,
    mimeType: mimeType,
    sizeBytes: sizeBytes,
    sha256Hex: sha256Hex,
    seed: bytes,
    seedBlobId: seedBlobId,
    token: token,
    onProgress: onProgress,
  );

  final String Function() _hostId;
  final _uploads = <_UploadKey, _PendingUpload>{};
  static const int _maxThumbnailCacheEntries = 64;
  static int _chunkBytes(ConduitConnection conn) =>
      conn.activeEndpointKind == EndpointKind.ENDPOINT_KIND_RELAY
      ? kRelayChunkLimitBytes
      : kLanChunkLimitBytes;

  final ConduitConnection? Function() _getConn;
  final FileTransferService fileTransferService;

  final Map<String, Uint8List> _thumbnailCache = {};

  ConduitConnection _requireConn() {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到主机');
    }
    return conn;
  }

  Future<PrepareFileAccessResponse> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        prepareFileAccess: PrepareFileAccessRequest(
          sessionId: sessionId,
          path: filePath,
        ),
      ),
      fallbackError: '无法访问文件',
    );
    return res.prepareFileAccess;
  }

  Future<ReadFileChunkResponse> readFileChunk(
    String sessionId,
    String filePath, {
    int offset = 0,
    int maxBytes = kLanChunkLimitBytes,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        readFileChunk: ReadFileChunkRequest(
          sessionId: sessionId,
          path: filePath,
          offset: Int64(offset),
          maxBytes: maxBytes.clamp(1, _chunkBytes(conn)),
        ),
      ),
      fallbackError: '读取文件分片失败',
    );
    return res.readFileChunk;
  }

  Future<Uint8List?> getImageThumbnail(
    String sessionId,
    String filePath, {
    int maxDim = 512,
  }) async {
    final key = '$sessionId|$filePath|$maxDim';
    final cached = _thumbnailCache.remove(key);
    if (cached != null) {
      _thumbnailCache[key] = cached;
      return cached;
    }

    final conn = _getConn();
    if (conn == null || !conn.isConnected) return null;
    try {
      final res = await conn.sendCommand(
        Command(
          getImageThumbnail: GetImageThumbnailRequest(
            sessionId: sessionId,
            path: filePath,
            maxDim: maxDim,
          ),
        ),
      );
      if (!res.ok || !res.hasGetImageThumbnail()) return null;
      final resp = res.getImageThumbnail;
      if (resp.thumbnailData.isNotEmpty) {
        final bytes = Uint8List.fromList(resp.thumbnailData);
        _putThumbCache(key, bytes);
        return bytes;
      }

      return null;
    } catch (_) {
      return null;
    }
  }

  Future<Uint8List> fetchBlob(String sessionId, String blobId) =>
      _transfer(() async {
        final conn = _requireConn();
        final bb = BytesBuilder(copy: false);
        var offset = 0;
        while (true) {
          final res = await conn.sendCommandOrThrow(
            Command(
              fetchBlob: FetchBlobRequest(
                sessionId: sessionId,
                blobId: blobId,
                offset: Int64(offset),
                maxBytes: _chunkBytes(conn),
              ),
            ),
            fallbackError: '下载数据块失败',
          );
          final chunk = res.fetchBlob;
          if (chunk.data.isNotEmpty) {
            bb.add(chunk.data);
          }
          if (chunk.eof) break;
          if (chunk.data.isEmpty || chunk.nextOffset.toInt() != bb.length) {
            throw StateError("下载偏移量异常");
          }
          offset = chunk.nextOffset.toInt();
        }
        return bb.toBytes();
      });

  Future<String> fetchBlobText(String sessionId, String blobId) async {
    final bytes = await fetchBlob(sessionId, blobId);
    return utf8.decode(bytes, allowMalformed: true);
  }

  // An outstanding RPC may take seconds to time out. Stop waiting for its
  // result as soon as the last consumer leaves, so the part file can close.
  final _chunks = <String, Completer<CommandResult>>{};
  void cancelPendingChunk(String path) {
    _chunks.remove(path)?.completeError(DownloadCancelled());
  }

  Future<File> downloadBlobToFile({
    required String sessionId,
    required String blobId,
    required String targetPath,
    bool Function()? isCancelled,
    int? expectedTotalBytes,
    void Function(int receivedBytes)? onProgress,
  }) => _transfer(() async {
    final conn = _requireConn();
    final file = File(targetPath);
    final sink = file.openWrite();
    var offset = 0;
    var received = 0;
    void check() {
      if (isCancelled?.call() == true) throw DownloadCancelled();
    }

    try {
      while (true) {
        check();
        final interrupted = Completer<CommandResult>();
        _chunks[targetPath] = interrupted;
        final res = await Future.any([
          interrupted.future,
          conn.sendCommandOrThrow(
            Command(
              fetchBlob: FetchBlobRequest(
                sessionId: sessionId,
                blobId: blobId,
                offset: Int64(offset),
                maxBytes: _chunkBytes(conn),
              ),
            ),
            fallbackError: '流式下载失败',
          ),
        ]);
        _chunks.remove(targetPath);
        check();
        final chunk = res.fetchBlob;
        if (chunk.data.isNotEmpty) {
          if (expectedTotalBytes != null &&
              received + chunk.data.length > expectedTotalBytes) {
            throw StateError("下载文件大小不匹配");
          }
          sink.add(chunk.data);
          received += chunk.data.length;
          onProgress?.call(received);
        }
        if (chunk.eof) break;
        if (chunk.data.isEmpty ||
            chunk.nextOffset.toInt() != received ||
            received <= offset) {
          throw StateError("下载偏移量异常");
        }
        offset = received;
      }
      if (expectedTotalBytes != null && received != expectedTotalBytes) {
        throw StateError("下载文件大小不匹配");
      }
      await sink.flush();
      check();
      return file;
    } finally {
      _chunks.remove(targetPath);
      await sink.close();
    }
  });

  /// Streams a local file to the gateway via `UploadBlobChunk` and returns
  /// the authoritative `AttachmentRef`.
  Future<AttachmentRef> uploadFileChunked({
    required String sessionId,
    required File file,
    required String filename,
    required String mimeType,
    String? attachmentId,
    void Function(double progress)? onProgress,
  }) => _transfer(() async {
    final conn = _requireConn();
    final host = _hostId();
    final stat = await file.stat();
    if (stat.type != FileSystemEntityType.file) throw StateError('无法读取附件');
    final totalSize = stat.size;
    final key = (
      host: host,
      session: sessionId,
      attachment: attachmentId ?? '',
      path: file.absolute.path,
      filename: filename,
      mime: mimeType,
      size: totalSize,
      modified: stat.modified,
    );
    final now = DateTime.now();
    // Bound local retry state. The gateway may reclaim staging sooner.
    _uploads.removeWhere(
      (_, upload) =>
          !upload.active && now.difference(upload.updated) >= kUploadIdleTtl,
    );
    var upload = _uploads.putIfAbsent(key, _PendingUpload.new);
    if (upload.active) throw StateError('附件正在上传');
    final chunkBytes = _chunkBytes(conn);
    // A smaller transport cannot resend the exact unconfirmed payload.
    final retriedFromZero = (upload.unconfirmedLength ?? 0) > chunkBytes;
    if (retriedFromZero) {
      _uploads.remove(key);
      upload = _uploads[key] = _PendingUpload();
    }

    Future<UploadBlobChunkResponse> sendChunks(RandomAccessFile raf) async {
      while (true) {
        final offset = upload.offset;
        await raf.setPosition(offset);
        final remaining = totalSize - offset;
        // The gateway compares the entire payload on duplicate cmdId.
        final chunkLen = upload.unconfirmedLength ??= remaining.clamp(
          0,
          chunkBytes,
        );
        final data = chunkLen > 0 ? await raf.read(chunkLen) : Uint8List(0);
        if (data.length != chunkLen) throw StateError("附件读取中断");
        final isLast = offset + data.length >= totalSize;

        final res = await conn.sendCommandOrThrow(
          Command(
            cmdId: '${upload.id}:$offset',
            uploadBlobChunk: UploadBlobChunkRequest(
              uploadId: upload.id,
              sessionId: sessionId,
              filename: filename,
              mimeType: mimeType,
              totalSizeBytes: Int64(totalSize),
              offset: Int64(offset),
              data: data,
              isLast: isLast,
            ),
          ),
          fallbackError: '附件上传失败',
        );
        final lastResp = res.uploadBlobChunk;
        final received = lastResp.receivedBytes.toInt();
        if ((lastResp.uploadId.isNotEmpty && lastResp.uploadId != upload.id) ||
            received < 0 ||
            received > totalSize ||
            (totalSize > 0 && received <= offset) ||
            (received == totalSize) != lastResp.completed) {
          throw _UploadProtocolError();
        }
        upload.offset = received;
        upload.unconfirmedLength = null;
        upload.updated = DateTime.now();
        if (lastResp.completed) _uploads.remove(key);
        onProgress?.call(totalSize == 0 ? 1.0 : received / totalSize);
        if (lastResp.completed) return lastResp;
      }
    }

    upload.active = true;
    RandomAccessFile? raf;
    late final UploadBlobChunkResponse lastResp;
    try {
      raf = await file.open();
      try {
        lastResp = await sendChunks(raf);
      } on ConduitRpcException catch (e) {
        if (retriedFromZero ||
            upload.offset == 0 ||
            !_isExplicitStagingLoss(e)) {
          rethrow;
        }
        _uploads.remove(key);
        upload = _uploads[key] = _PendingUpload()..active = true;
        lastResp = await sendChunks(raf);
      }
    } catch (e) {
      // A transient failure can lose the final ACK even after a restart.
      // Retain the current reservation and exact unconfirmed chunk for replay.
      if (e is _UploadProtocolError ||
          (e is ConduitRpcException &&
              (_isExplicitStagingLoss(e) ||
                  e.isInvalidArgument ||
                  e.isForbidden))) {
        _uploads.remove(key);
      }
      rethrow;
    } finally {
      upload.active = false;
      await raf?.close();
    }

    if (lastResp.hasAttachment()) {
      return lastResp.attachment;
    }
    return AttachmentRef(
      blobId: lastResp.blobId,
      filename: filename,
      mimeType: lastResp.mimeType.isNotEmpty ? lastResp.mimeType : mimeType,
      sizeBytes: lastResp.sizeBytes > Int64.ZERO
          ? lastResp.sizeBytes
          : Int64(totalSize),
      sha256Hex: lastResp.sha256Hex,
      isImage: mimeType.toLowerCase().startsWith('image/'),
    );
  });

  void _putThumbCache(String key, Uint8List bytes) {
    _thumbnailCache.remove(key);
    _thumbnailCache[key] = bytes;
    while (_thumbnailCache.length > _maxThumbnailCacheEntries) {
      _thumbnailCache.remove(_thumbnailCache.keys.first);
    }
  }

  void clearCache() {
    downloads.abort();
    _thumbnailCache.clear();
  }
}
