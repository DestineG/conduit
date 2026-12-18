import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:cryptography/cryptography.dart';
import 'package:uuid/uuid.dart';

String safeDownloadName(String raw) {
  final name = raw
      .split(RegExp(r'[/\\]'))
      .last
      .replaceAll(
        RegExp(r'[/\\:*?"<>|\u0000-\u001F\u202A-\u202E\u2066-\u2069]'),
        '_',
      )
      .replaceAll(RegExp(r'^[ .]+|[ .]+$'), '');
  if (name.isEmpty) return 'conduit_file';
  final dot = name.lastIndexOf('.');
  final suffix = dot > 0 && name.length - dot <= 32 ? name.substring(dot) : '';
  final stem = StringBuffer();
  var bytes = utf8.encode(suffix).length;
  for (final rune in name.substring(0, name.length - suffix.length).runes) {
    final char = String.fromCharCode(rune);
    bytes += utf8.encode(char).length;
    if (bytes > 180 || stem.length + char.length + suffix.length > 120) break;
    stem.write(char);
  }
  return '$stem$suffix'.replaceFirst(RegExp(r'[ .]+$'), '');
}

String _hex(Hash hash) =>
    hash.bytes.map((b) => b.toRadixString(16).padLeft(2, '0')).join();

Future<String> downloadKey(
  String host,
  String session,
  String blob,
  int size,
) async => _hex(
  await Sha256().hash(
    utf8.encode(jsonEncode(['dl-v1', host, session, blob, size.toString()])),
  ),
);

class DownloadCancelled implements Exception {}

class DownloadLease {
  DownloadLease._(
    this._cache,
    this.file,
    this.filename,
    this.mimeType,
    this.sizeBytes,
    this.cacheHit,
  ) {
    _cache._retain(file.parent.uri.toFilePath());
  }
  final DownloadCache _cache;
  final File file;
  final String filename, mimeType;
  final int sizeBytes;
  final bool cacheHit;
  bool _released = false;

  DownloadLease retain() =>
      DownloadLease._(_cache, file, filename, mimeType, sizeBytes, cacheHit);

  Future<void> release() async {
    if (_released) return;
    _released = true;
    _cache._drop(file.parent.uri.toFilePath());
    await _cache.prune();
  }

  // A separate marker per chooser prevents a failed launch from revoking
  // another receiver's permission window. The file mtime survives restarts.
  Future<bool> protectShare(Future<bool> Function() launch) async {
    final marker = File('${file.parent.path}/.share-${const Uuid().v4()}');
    await marker.create(exclusive: true);
    var launched = false;
    try {
      launched = await launch();
      return launched;
    } finally {
      if (!launched && await marker.exists()) await marker.delete();
    }
  }
}

class DownloadCache {
  DownloadCache({
    required this.root,
    this.maxBytes = 384 * 1024 * 1024,
    this.maxFiles = 64,
  });
  final Future<Directory> Function() root;
  final int maxBytes, maxFiles;
  final _active = <String, int>{};
  Future<void> _queue = Future.value();

  // Serialize only directory reservations and eviction, never network I/O.
  Future<T> _locked<T>(Future<T> Function() work) {
    final result = _queue.then((_) => work());
    _queue = result.then<void>((_) {}, onError: (Object _) {});
    return result;
  }

  void _retain(String path) => _active[path] = (_active[path] ?? 0) + 1;
  void _drop(String path) {
    if (_active[path] == 1) {
      _active.remove(path);
    } else {
      _active[path] = _active[path]! - 1;
    }
  }

  Future<bool> _protected(Directory dir) async {
    final cutoff = DateTime.now().subtract(const Duration(hours: 24));
    var locked = false;
    await for (final f in dir.list(followLinks: false)) {
      if (f is File && f.uri.pathSegments.last.startsWith('.share-')) {
        if ((await f.lastModified()).isBefore(cutoff)) {
          await f.delete();
        } else {
          locked = true;
        }
      }
    }
    return locked;
  }

  Future<DownloadLease> acquire({
    required String key,
    required String name,
    required String mime,
    required int size,
    required bool reusable,
    required bool Function() cancelled,
    required Future<void> Function(File) write,
    String digest = '',
  }) async {
    final safe = safeDownloadName(name);
    final base = await root();
    final dir = await _locked(() async {
      var d = Directory('${base.path}/$key');
      if (await FileSystemEntity.isLink(d.path)) throw StateError('下载目录无效');
      await d.create(recursive: true);
      // Mutable handles must never replace bytes behind an outstanding URI.
      if (!reusable &&
          (_active.containsKey(d.uri.toFilePath()) || await _protected(d))) {
        d = await Directory(
          '${base.path}/${await downloadKey(key, const Uuid().v4(), safe, size)}',
        ).create();
      }
      _retain(d.uri.toFilePath());
      return d;
    });
    final target = File('${dir.path}/$safe');
    final part = File('${dir.path}/.${const Uuid().v4()}.part');
    try {
      if (cancelled()) throw DownloadCancelled();
      Future<bool> matchesDigest(File file) async {
        if (digest.isEmpty) return true;
        final sink = Sha256().newHashSink();
        await for (final bytes in file.openRead()) {
          if (cancelled()) throw DownloadCancelled();
          sink.add(bytes);
        }
        sink.close();
        return _hex(await sink.hash()) == digest.toLowerCase();
      }

      final hit =
          reusable &&
          await FileSystemEntity.type(target.path, followLinks: false) ==
              FileSystemEntityType.file &&
          ((size < 0 && digest.isNotEmpty) || await target.length() == size) &&
          await matchesDigest(target);
      if (hit) {
        await target.setLastModified(DateTime.now());
      } else {
        await write(part);
        if (cancelled()) throw DownloadCancelled();
        if (size >= 0 && await part.length() != size) {
          throw StateError('下载文件大小不匹配');
        }
        if (!await matchesDigest(part)) throw StateError('文件校验失败');
        if (cancelled()) throw DownloadCancelled();
        await part.rename(target.path);
      }
      await prune();
      if (cancelled()) throw DownloadCancelled();
      return DownloadLease._(
        this,
        target,
        safe,
        mime,
        await target.length(),
        hit,
      );
    } finally {
      _drop(dir.uri.toFilePath());
      if (await part.exists()) await part.delete();
    }
  }

  Future<void> prune() => _locked(() async {
    try {
      final base = await root();
      final victims = <({File file, DateTime used, int size})>[];
      int bytes = 0, count = 0;
      await for (final dir in base.list(followLinks: false)) {
        if (dir is! Directory ||
            !RegExp(
              r'^[a-f0-9]{64}$',
            ).hasMatch(dir.uri.pathSegments.where((s) => s.isNotEmpty).last)) {
          continue;
        }
        final protected =
            _active.containsKey(dir.uri.toFilePath()) || await _protected(dir);
        await for (final f in dir.list(followLinks: false)) {
          if (f is! File || f.uri.pathSegments.last.startsWith('.')) continue;
          final stat = await f.stat();
          bytes += stat.size;
          count++;
          if (!protected) {
            victims.add((file: f, used: stat.modified, size: stat.size));
          }
        }
        if (!protected && await dir.list().isEmpty) await dir.delete();
      }
      victims.sort((a, b) => a.used.compareTo(b.used));
      for (final entry in victims) {
        if (bytes <= maxBytes && count <= maxFiles) break;
        await entry.file.delete();
        bytes -= entry.size;
        count--;
      }
    } on FileSystemException {
      // Android may reclaim cache files concurrently.
    } on StateError {
      // Startup cleanup is optional when the native cache is unavailable.
    }
  });
}
