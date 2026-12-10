import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/event.pb.dart';
import '../platform/file_transfer_service.dart';
import '../transport/conduit_connection.dart';

typedef ActiveConnectionGetter = ConduitConnection? Function();

/// Handles all E2EE media & file transfer operations over `conduit.v2`
/// first-class RPCs (`PrepareFileAccess`, `GetImageThumbnail`, `FetchBlob`,
/// `UploadBlobChunk`) with bounded 80-entry memory LRU + disk thumbnail cache.
class MediaTransferService {
  MediaTransferService({
    required ActiveConnectionGetter connectionGetter,
    FileTransferService? fileTransferService,
  })  : _getConn = connectionGetter,
        fileTransferService = fileTransferService ?? FileTransferService();

  static const _uuid = Uuid();
  static const int chunkSize = 256 * 1024;
  static const int _maxThumbMemoryEntries = 80;
  static const int _maxUploadedBlobCacheEntries = 64;

  final ActiveConnectionGetter _getConn;
  final FileTransferService fileTransferService;

  final Map<String, Uint8List> _thumbMemoryCache = {};
  final Map<String, Future<Uint8List?>> _thumbInFlight = {};
  final Map<String, File> _uploadedBlobLocalFiles = {};

  ConduitConnection _requireConn() {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    return conn;
  }

  /// Cleans up stale thumbnail and download temp files older than 24 hours.
  Future<void> pruneStaleTempCache() async {
    try {
      final cutoff = DateTime.now().subtract(const Duration(hours: 24));
      await for (final entity in Directory.systemTemp.list()) {
        if (entity is! File) continue;
        final base = entity.path.split(Platform.pathSeparator).last;
        if (!base.startsWith('conduit_thumb_') &&
            !base.startsWith('conduit_dl_')) {
          continue;
        }
        final stat = await entity.stat();
        if (stat.modified.isBefore(cutoff)) {
          await entity.delete();
        }
      }
    } catch (e) {
      debugPrint('[MediaTransferService] temp prune skipped: $e');
    }
  }

  void cacheUploadedBlobFile(String blobId, File file) {
    if (blobId.isEmpty) return;
    _uploadedBlobLocalFiles.remove(blobId);
    _uploadedBlobLocalFiles[blobId] = file;
    while (_uploadedBlobLocalFiles.length > _maxUploadedBlobCacheEntries) {
      _uploadedBlobLocalFiles.remove(_uploadedBlobLocalFiles.keys.first);
    }
  }

  File? cachedLocalFileForBlob(String blobId) {
    final f = _uploadedBlobLocalFiles[blobId];
    if (f == null) return null;
    if (!f.existsSync()) {
      _uploadedBlobLocalFiles.remove(blobId);
      return null;
    }
    return f;
  }

  /// Prepares zero-trust read-only file access via `PrepareFileAccess`.
  Future<PrepareFileAccessResponse> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    final conn = _requireConn();
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        prepareFileAccess: PrepareFileAccessRequest(
          sessionId: sessionId,
          path: filePath,
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasPrepareFileAccess()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '无法读取目标文件',
      );
    }
    return res.prepareFileAccess;
  }

  /// Fetches a blob completely into memory (for small diffs/logs/images).
  Future<Uint8List> fetchBlob(String sessionId, String blobId) async {
    final conn = _requireConn();
    final builder = BytesBuilder(copy: false);
    var offset = Int64.ZERO;
    while (true) {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          fetchBlob: FetchBlobRequest(
            sessionId: sessionId,
            blobId: blobId,
            offset: offset,
            maxBytes: chunkSize,
          ),
        ),
        timeout: const Duration(seconds: 30),
      );
      if (!res.ok || !res.hasFetchBlob()) {
        throw StateError(res.hasError() ? res.error.message : '拉取数据失败');
      }
      final chunk = res.fetchBlob;
      if (chunk.data.isNotEmpty) builder.add(chunk.data);
      if (chunk.eof || chunk.data.isEmpty) break;
      offset = chunk.nextOffset;
    }
    return builder.takeBytes();
  }

  /// Streams a blob directly to a local file in 256 KiB chunks (no 20 MiB cap).
  Future<File> downloadBlobToFile({
    required String sessionId,
    required String blobId,
    required String targetPath,
    void Function(int receivedBytes)? onProgress,
  }) async {
    final conn = _requireConn();
    final outFile = File(targetPath);
    await outFile.parent.create(recursive: true);
    final sink = outFile.openWrite();
    var offset = Int64.ZERO;
    var received = 0;
    try {
      while (true) {
        final res = await conn.sendCommand(
          Command(
            cmdId: _uuid.v4(),
            fetchBlob: FetchBlobRequest(
              sessionId: sessionId,
              blobId: blobId,
              offset: offset,
              maxBytes: chunkSize,
            ),
          ),
          timeout: const Duration(seconds: 30),
        );
        if (!res.ok || !res.hasFetchBlob()) {
          throw StateError(res.hasError() ? res.error.message : '下载文件失败');
        }
        final chunk = res.fetchBlob;
        if (chunk.data.isNotEmpty) {
          sink.add(chunk.data);
          received += chunk.data.length;
          onProgress?.call(received);
        }
        if (chunk.eof || chunk.data.isEmpty) break;
        offset = chunk.nextOffset;
      }
      await sink.flush();
      return outFile;
    } catch (_) {
      await sink.close();
      try {
        if (await outFile.exists()) await outFile.delete();
      } catch (_) {}
      rethrow;
    } finally {
      try {
        await sink.close();
      } catch (_) {}
    }
  }

  /// Streams a local file from disk in 256 KiB chunks and returns `AttachmentRef`.
  Future<AttachmentRef> uploadFileStream({
    required String sessionId,
    required String filename,
    required String mimeType,
    required File file,
    void Function(int sentBytes, int totalBytes)? onProgress,
  }) async {
    final conn = _requireConn();
    final total = await file.length();
    if (total <= 0) throw StateError('附件内容为空');

    final uploadId = _uuid.v4();
    var offset = 0;
    AttachmentRef? finalRef;
    final raf = await file.open();
    try {
      while (offset < total) {
        final remaining = total - offset;
        final toRead = remaining < chunkSize ? remaining : chunkSize;
        final chunk = await raf.read(toRead);
        if (chunk.isEmpty) break;
        final nextOffset = offset + chunk.length;
        final isLast = nextOffset >= total;
        final res = await conn.sendCommand(
          Command(
            cmdId: _uuid.v4(),
            uploadBlobChunk: UploadBlobChunkRequest(
              uploadId: uploadId,
              sessionId: sessionId,
              filename: filename,
              mimeType: mimeType,
              totalSizeBytes: Int64(total),
              offset: Int64(offset),
              data: chunk,
              isLast: isLast,
            ),
          ),
          timeout: const Duration(seconds: 30),
        );
        if (!res.ok || !res.hasUploadBlobChunk()) {
          throw StateError(res.hasError() ? res.error.message : '上传附件失败');
        }
        if (isLast) {
          final resp = res.uploadBlobChunk;
          finalRef = resp.hasAttachment()
              ? resp.attachment
              : AttachmentRef(
                  blobId: resp.blobId,
                  filename: filename,
                  mimeType: resp.mimeType.isNotEmpty ? resp.mimeType : mimeType,
                  sizeBytes: resp.sizeBytes > Int64.ZERO
                      ? resp.sizeBytes
                      : Int64(total),
                  sha256Hex: resp.sha256Hex,
                  isImage: mimeType.toLowerCase().startsWith('image/'),
                );
        }
        offset = nextOffset;
        onProgress?.call(offset, total);
      }
    } finally {
      await raf.close();
    }

    if (finalRef == null || finalRef.blobId.isEmpty) {
      throw StateError('附件上传未返回有效标识');
    }
    cacheUploadedBlobFile(finalRef.blobId, file);
    return finalRef;
  }

  /// Uploads an in-memory byte buffer in 256 KiB chunks and returns `AttachmentRef`.
  Future<AttachmentRef> uploadBytes({
    required String sessionId,
    required String filename,
    required String mimeType,
    required Uint8List bytes,
  }) async {
    final conn = _requireConn();
    final total = bytes.length;
    if (total <= 0) throw StateError('附件内容为空');

    final uploadId = _uuid.v4();
    var offset = 0;
    AttachmentRef? finalRef;
    while (offset < total) {
      final end = (offset + chunkSize < total) ? offset + chunkSize : total;
      final isLast = end >= total;
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          uploadBlobChunk: UploadBlobChunkRequest(
            uploadId: uploadId,
            sessionId: sessionId,
            filename: filename,
            mimeType: mimeType,
            totalSizeBytes: Int64(total),
            offset: Int64(offset),
            data: bytes.sublist(offset, end),
            isLast: isLast,
          ),
        ),
        timeout: const Duration(seconds: 20),
      );
      if (!res.ok || !res.hasUploadBlobChunk()) {
        throw StateError(res.hasError() ? res.error.message : '上传附件失败');
      }
      if (isLast) {
        final resp = res.uploadBlobChunk;
        finalRef = resp.hasAttachment()
            ? resp.attachment
            : AttachmentRef(
                blobId: resp.blobId,
                filename: filename,
                mimeType: resp.mimeType.isNotEmpty ? resp.mimeType : mimeType,
                sizeBytes: Int64(total),
                sha256Hex: resp.sha256Hex,
                isImage: mimeType.toLowerCase().startsWith('image/'),
              );
      }
      offset = end;
    }
    if (finalRef == null || finalRef.blobId.isEmpty) {
      throw StateError('附件上传未返回有效标识');
    }
    return finalRef;
  }

  static String _thumbKey(String sessionId, String path, int maxDim) {
    var h = 0x811c9dc5;
    final raw = '$sessionId|$path|$maxDim';
    for (final unit in raw.codeUnits) {
      h ^= unit;
      h = (h * 0x01000193) & 0xFFFFFFFF;
    }
    return '${h.toRadixString(16).padLeft(8, '0')}_${raw.length}';
  }

  void _putThumbMem(String key, Uint8List bytes) {
    _thumbMemoryCache.remove(key);
    _thumbMemoryCache[key] = bytes;
    while (_thumbMemoryCache.length > _maxThumbMemoryEntries) {
      _thumbMemoryCache.remove(_thumbMemoryCache.keys.first);
    }
  }

  /// Fetches a binary image thumbnail via first-class `GetImageThumbnail`
  /// (raw bytes, zero Base64 bloat) with 80-entry memory LRU + disk cache +
  /// in-flight Future deduplication.
  Future<Uint8List?> fetchImageThumbnail(
    String sessionId,
    String filePath, {
    int maxDim = 360,
  }) async {
    final cleanPath = filePath.trim();
    if (cleanPath.isEmpty) return null;
    final cacheKey = _thumbKey(sessionId, cleanPath, maxDim);

    final memHit = _thumbMemoryCache.remove(cacheKey);
    if (memHit != null) {
      _thumbMemoryCache[cacheKey] = memHit;
      return memHit;
    }

    final inflight = _thumbInFlight[cacheKey];
    if (inflight != null) return inflight;

    final future = _fetchThumbnailUncached(
      sessionId: sessionId,
      filePath: cleanPath,
      maxDim: maxDim,
      cacheKey: cacheKey,
    );
    _thumbInFlight[cacheKey] = future;
    try {
      return await future;
    } finally {
      _thumbInFlight.remove(cacheKey);
    }
  }

  Future<Uint8List?> _fetchThumbnailUncached({
    required String sessionId,
    required String filePath,
    required int maxDim,
    required String cacheKey,
  }) async {
    final diskFile = File(
      '${Directory.systemTemp.path}${Platform.pathSeparator}conduit_thumb_$cacheKey.jpg',
    );
    try {
      if (await diskFile.exists()) {
        final bytes = await diskFile.readAsBytes();
        if (bytes.isNotEmpty) {
          _putThumbMem(cacheKey, bytes);
          return bytes;
        }
      }
    } catch (_) {}

    final conn = _getConn();
    if (conn == null || !conn.isConnected) return null;
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          getImageThumbnail: GetImageThumbnailRequest(
            sessionId: sessionId,
            path: filePath,
            maxDim: maxDim,
          ),
        ),
        timeout: const Duration(seconds: 15),
      );
      if (!res.ok || !res.hasGetImageThumbnail()) return null;
      final resp = res.getImageThumbnail;
      Uint8List? bytes;
      if (resp.thumbnailData.isNotEmpty) {
        bytes = Uint8List.fromList(resp.thumbnailData);
      } else if (resp.fallbackBlobId.isNotEmpty) {
        final downloaded = await downloadBlobToFile(
          sessionId: sessionId,
          blobId: resp.fallbackBlobId,
          targetPath: diskFile.path,
        );
        bytes = await downloaded.readAsBytes();
      }
      if (bytes == null || bytes.isEmpty) return null;
      _putThumbMem(cacheKey, bytes);
      try {
        if (!await diskFile.exists()) {
          await diskFile.writeAsBytes(bytes, flush: false);
        }
      } catch (_) {}
      return bytes;
    } catch (e) {
      debugPrint('[MediaTransferService] thumbnail failed: $e');
      return null;
    }
  }
}
