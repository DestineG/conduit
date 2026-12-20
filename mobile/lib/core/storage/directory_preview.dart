import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:fixnum/fixnum.dart';

import '../../gen/proto/conduit/v3/session.pb.dart';

/// No protobuf serialization here. A new wire field must never enter the cache
/// implicitly. These rows are display-only and have no projection cursor.
class DirectoryPreview {
  DirectoryPreview({FlutterSecureStorage? storage})
    : _storage = storage ?? const FlutterSecureStorage();
  final FlutterSecureStorage _storage;
  static const limit = 50;
  String _key(String hostId) => 'conduit.preview.v2.$hostId';
  Future<void> _writes = Future.value();

  // A host may derive even a short title from a private prompt. No title
  // provenance bit exists, so never use a wire title for offline display.
  static const _placeholder = '最近会话';
  String _workspace(String name) {
    final value = name.trim();
    if (!RegExp(r'^[a-zA-Z0-9_一-鿿 .-]{1,40}$').hasMatch(value)) return '';
    return value;
  }

  Future<void> _dropLegacy(String hostId) =>
      _storage.delete(key: 'conduit.preview.v1.$hostId');

  Future<void> purgeLegacy(String hostId) async {
    try {
      await _dropLegacy(hostId);
    } catch (_) {
      // Retry on the next launch or access after device unlock.
    }
  }

  Future<void> save(String hostId, Iterable<SessionRow> sessions) {
    if (hostId.isEmpty) return Future.value();
    final rows =
        sessions.where((r) => r.sessionId.isNotEmpty && !r.archived).toList()
          ..sort((a, b) => b.updatedAtMs.compareTo(a.updatedAtMs));
    final value = jsonEncode([
      for (final row in rows.take(limit))
        {
          'sessionId': row.sessionId,
          'title': _placeholder,
          'workspaceName': _workspace(row.workspaceName),
          'agentId': row.agentId,
          'section': row.section.value,
          'updatedAtMs': row.updatedAtMs.toInt(),
          'pinned': row.pinned,
        },
    ]);
    return _writes = _writes.then((_) async {
      try {
        await _dropLegacy(hostId);
        await _storage.write(key: _key(hostId), value: value);
      } catch (_) {
        // Cache failures must not affect host acknowledgement.
      }
    });
  }

  Future<void> remove(String hostId) {
    // Serialize deletion after pending saves so unpairing cannot revive a row.
    return _writes = _writes.then((_) async {
      try {
        await _dropLegacy(hostId);
        await _storage.delete(key: _key(hostId));
      } catch (_) {
        // A locked keystore must not prevent disconnecting the host.
      }
    });
  }

  Future<List<SessionRow>> load(String hostId) async {
    if (hostId.isEmpty) return const [];
    try {
      final pending = _writes;
      await pending;
      await _dropLegacy(hostId);
      final raw = await _storage.read(key: _key(hostId));
      if (raw == null) return const [];
      final entries = jsonDecode(raw) as List;
      final rows = [
        for (final row in entries.take(limit))
          SessionRow(
            sessionId: row['sessionId'] as String,
            title: _placeholder,
            workspaceName: _workspace(row['workspaceName'] as String),
            agentId: row['agentId'] as String,
            section: DirectorySection.valueOf(row['section'] as int),
            updatedAtMs: Int64(row['updatedAtMs'] as int),
            pinned: row['pinned'] as bool,
          ),
      ];
      if (!identical(pending, _writes)) return const [];
      await save(hostId, rows);
      return rows;
    } catch (_) {
      return const [];
    }
  }
}
