import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../link/conduit_connection.dart';

typedef _CatalogKey = ({
  String agentId,
  Object? owner,
  String sessionId,
  String workspaceId,
  String workspaceRoot,
});

/// Lightweight L2 read-through cache for `ControlCatalog`, `SubagentGraph`,
/// and `UsageStatsReport`. Zero client-side heuristics or mutations.
class ControlCache extends ChangeNotifier {
  ControlCache({
    required ConduitConnection? Function() connectionGetter,
    DateTime Function()? now,
    this.ownerFor,
    this.usageOwner,
    this.usageRevision,
  }) : _getConn = connectionGetter,
       _now = now ?? DateTime.now;

  static const int _maxCatalogs = 32;
  static const int _maxGraphs = 24;
  static const Duration failureCooldown = Duration(seconds: 3);

  final ConduitConnection? Function() _getConn;
  final DateTime Function() _now;
  final Object? Function(String agent, String session)? ownerFor;
  final Object? Function(String agent)? usageOwner;
  final int Function(String agent)? usageRevision;
  Object _usageKey(String range, String agent, String source) =>
      (range, agent, source, usageOwner?.call(agent));
  final Map<_CatalogKey, ControlCatalog> _catalogs = {};
  final Map<_CatalogKey, Future<ControlCatalog?>> _inFlightCatalogs = {};
  final Map<_CatalogKey, DateTime> _failedCatalogAt = {};
  final Map<String, SubagentGraph> _graphs = {};
  final Map<Object, Object> _usageRequests = {};
  final Map<Object, UsageStatsReport> _usageReports = {};
  int _generation = 0;
  bool _disposed = false;

  _CatalogKey _catalogKey(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
    String workspaceRoot = '',
  }) => (
    owner: ownerFor?.call(agentId, sessionId),
    agentId: agentId,
    sessionId: sessionId,
    workspaceId: sessionId.isEmpty ? workspaceId : '',
    workspaceRoot: sessionId.isEmpty ? workspaceRoot : '',
  );

  ControlCatalog? cachedCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
    String workspaceRoot = '',
  }) =>
      _catalogs[_catalogKey(
        agentId,
        sessionId: sessionId,
        workspaceId: workspaceId,
        workspaceRoot: workspaceRoot,
      )];

  ControlCatalog? cachedCatalogWithFallback(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
  }) {
    if (agentId.isEmpty) return null;
    final exact = cachedCatalog(
      agentId,
      sessionId: sessionId,
      workspaceId: workspaceId,
    );
    return exact;
  }

  /// Whether a fetch for the exact catalog key is currently in flight.
  bool isCatalogInFlight(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
  }) => _inFlightCatalogs.containsKey(
    _catalogKey(agentId, sessionId: sessionId, workspaceId: workspaceId),
  );

  Set<String> validSlashCommandsFor(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
  }) {
    final cat = cachedCatalogWithFallback(
      agentId,
      sessionId: sessionId,
      workspaceId: workspaceId,
    );
    if (cat == null || cat.slashCommands.isEmpty) return const {};
    return {
      for (final c in cat.slashCommands)
        if (c.available && c.name.trim().isNotEmpty)
          c.name.trim().toLowerCase().replaceFirst(RegExp(r'^/'), ''),
    };
  }

  @visibleForTesting
  void debugPutCatalog(
    String agentId,
    ControlCatalog catalog, {
    String sessionId = '',
    String workspaceId = '',
  }) {
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      workspaceId: workspaceId,
    );
    _failedCatalogAt.remove(key);
    _putLru(_catalogs, key, catalog.deepCopy(), _maxCatalogs);
    _notify();
  }

  SubagentGraph? cachedSubagentGraph(String sessionId) => _graphs[sessionId];

  UsageStatsReport? cachedUsageStats(
    String range, {
    String agentIdFilter = '',
    String sourceIdFilter = '',
  }) => _usageReports[_usageKey(range, agentIdFilter, sourceIdFilter)];

  Future<ControlCatalog?> getControlCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceId = '',
    String workspaceRoot = '',
    bool forceRefresh = false,
  }) {
    if (agentId.isEmpty) return Future<ControlCatalog?>.value(null);
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      workspaceId: workspaceId,
      workspaceRoot: workspaceRoot,
    );
    final cached = _catalogs[key];
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      return Future<ControlCatalog?>.value(cached);
    }

    if (!forceRefresh) {
      final existing = _inFlightCatalogs[key];
      if (existing != null) return existing;
      final failedAt = _failedCatalogAt[key];
      if (failedAt != null && _now().difference(failedAt) < failureCooldown) {
        return Future<ControlCatalog?>.value(cached);
      }
    }

    final gen = _generation;
    late final Future<ControlCatalog?> future;
    future = () async {
      try {
        final res = await conn.sendCommandOrThrow(
          Command(
            getControlCatalog: GetControlCatalogRequest(
              agentId: agentId,
              sessionId: sessionId,
              workspaceId: workspaceId,
              workspaceRoot: workspaceRoot,
              knownRevision: forceRefresh ? '' : (cached?.revision ?? ''),
              forceRefresh: forceRefresh,
            ),
          ),
          fallbackError: '获取控制面板选项失败',
        );
        if (_disposed ||
            gen != _generation ||
            !identical(_getConn(), conn) ||
            !identical(_inFlightCatalogs[key], future) ||
            key.owner != ownerFor?.call(agentId, sessionId)) {
          return null;
        }
        final cat = res.getControlCatalog.catalog;
        _failedCatalogAt.remove(key);
        if (cat.agentId.isNotEmpty && cat.agentId != agentId) {
          _failedCatalogAt[key] = _now();
          return null;
        }
        if (cat.notModified) {
          final existing = cached;
          if (existing != null) return existing;
        }
        _putLru(_catalogs, key, cat.deepCopy(), _maxCatalogs);
        return _catalogs[key];
      } catch (_) {
        if (_disposed ||
            gen != _generation ||
            !identical(_getConn(), conn) ||
            key.owner != ownerFor?.call(agentId, sessionId) ||
            !identical(_inFlightCatalogs[key], future)) {
          return null;
        }
        _failedCatalogAt[key] = _now();
        return _catalogs[key] ?? cached;
      } finally {
        if (identical(_inFlightCatalogs[key], future)) {
          _inFlightCatalogs.remove(key);
          _notify();
        }
      }
    }();
    _inFlightCatalogs[key] = future;
    scheduleMicrotask(() {
      if (identical(_inFlightCatalogs[key], future)) _notify();
    });
    return future;
  }

  Future<SubagentGraph?> getSubagentGraph(
    String sessionId, {
    int boardLimit = 60,
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return _graphs[sessionId];
    final res = await conn.sendCommandOrThrow(
      Command(
        getSubagentGraph: GetSubagentGraphRequest(
          sessionId: sessionId,
          boardLimit: boardLimit,
        ),
      ),
      fallbackError: '获取协作视图失败',
    );
    final graph = res.getSubagentGraph.graph.deepCopy();
    _putLru(_graphs, sessionId, graph, _maxGraphs);
    _notify();
    return graph;
  }

  void applySubagentGraphUpdate(SubagentGraph graph) {
    if (graph.parentSessionId.isEmpty) return;
    _putLru(_graphs, graph.parentSessionId, graph.deepCopy(), _maxGraphs);
    _notify();
  }

  Future<UsageStatsReport> getUsageStats({
    required String range,
    String agentIdFilter = '',
    String sourceIdFilter = '',
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      final cached = cachedUsageStats(
        range,
        agentIdFilter: agentIdFilter,
        sourceIdFilter: sourceIdFilter,
      );
      if (cached != null) return cached;
      throw StateError('尚未连接到主机');
    }
    final key = _usageKey(range, agentIdFilter, sourceIdFilter);
    final request = _usageRequests[key] = Object();
    final generation = _generation;
    final owner = usageOwner?.call(agentIdFilter);
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          getUsageStats: GetUsageStatsRequest(
            range: range,
            agentIdFilter: agentIdFilter,
            sourceIdFilter: sourceIdFilter,
          ),
        ),
        fallbackError: '获取用量统计失败',
      );
      final report = res.getUsageStats.report.deepCopy();
      if (_disposed ||
          generation != _generation ||
          owner != usageOwner?.call(agentIdFilter) ||
          !identical(_usageRequests[key], request) ||
          (_usageReports[key]?.revision.toInt() ?? 0) >
              report.revision.toInt() ||
          !identical(conn, _getConn())) {
        throw StateError('连接已切换');
      }
      if (report.revision.toInt() < (usageRevision?.call(agentIdFilter) ?? 0) ||
          (report.range.isNotEmpty && report.range != range) ||
          report.agentIdFilter != agentIdFilter ||
          report.sourceIdFilter != sourceIdFilter) {
        throw StateError('用量统计已更新，请重试');
      }
      _putLru(_usageReports, key, report, 24);
      _notify();
      return report;
    } finally {
      if (identical(_usageRequests[key], request)) {
        _usageRequests.remove(key);
      }
    }
  }

  void removeSession(String id) {
    _catalogs.removeWhere((k, v) => k.sessionId == id);
    _inFlightCatalogs.removeWhere((k, v) => k.sessionId == id);
    _failedCatalogAt.removeWhere((k, v) => k.sessionId == id);
    _graphs.remove(id);
  }

  void invalidateUsage() {
    _usageRequests.clear();
    _usageReports.clear();
    _notify();
  }

  void clear() {
    _generation++;
    _catalogs.clear();
    _inFlightCatalogs.clear();
    _failedCatalogAt.clear();
    _graphs.clear();
    _usageRequests.clear();
    _usageReports.clear();
    _notify();
  }

  static void _putLru<K, V>(Map<K, V> map, K key, V value, int cap) {
    map.remove(key);
    map[key] = value;
    while (map.length > cap) {
      map.remove(map.keys.first);
    }
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
