import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../link/conduit_connection.dart';

typedef _CatalogKey = ({
  String agentId,
  String sessionId,
  String accountId,
  String workspaceId,
  String workspaceRoot,
});

/// Lightweight L2 read-through cache for `ControlCatalog`, `SubagentGraph`,
/// and `UsageStatsReport`. Zero client-side heuristics or mutations.
class ControlCache extends ChangeNotifier {
  ControlCache({
    required ConduitConnection? Function() connectionGetter,
    DateTime Function()? now,
  }) : _getConn = connectionGetter,
       _now = now ?? DateTime.now;

  static const int _maxCatalogs = 32;
  static const int _maxGraphs = 24;
  static const Duration failureCooldown = Duration(seconds: 3);

  final ConduitConnection? Function() _getConn;
  final DateTime Function() _now;
  final Map<_CatalogKey, ControlCatalog> _catalogs = {};
  final Map<_CatalogKey, Future<ControlCatalog?>> _inFlightCatalogs = {};
  final Map<_CatalogKey, DateTime> _failedCatalogAt = {};
  final Map<String, SubagentGraph> _graphs = {};
  final Map<String, Object> _usageRequests = {};
  final Map<String, UsageStatsReport> _usageReports = {};
  int _generation = 0;
  bool _disposed = false;

  _CatalogKey _catalogKey(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
    String workspaceRoot = '',
  }) => (
    agentId: agentId,
    sessionId: sessionId,
    accountId: accountId,
    workspaceId: workspaceId,
    workspaceRoot: workspaceRoot,
  );

  ControlCatalog? cachedCatalog(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
    String workspaceRoot = '',
  }) =>
      _catalogs[_catalogKey(
        agentId,
        sessionId: sessionId,
        accountId: accountId,
        workspaceId: workspaceId,
        workspaceRoot: workspaceRoot,
      )];

  /// Prefer the exact key, then this account's latest session or agent catalog.
  /// Only built-in commands can bridge accounts while the catalog loads.
  ControlCatalog? cachedCatalogWithFallback(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) {
    if (agentId.isEmpty) return null;
    final exact = cachedCatalog(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
      workspaceId: workspaceId,
    );
    if (exact != null) return exact;

    ControlCatalog? accountSession, accountAgent, sharedSession, sharedAgent;
    for (final entry in _catalogs.entries) {
      if (entry.key.agentId != agentId) continue;
      final sameSession =
          sessionId.isNotEmpty && entry.key.sessionId == sessionId;
      final cat = entry.value;
      if (entry.key.accountId == accountId) {
        accountAgent = cat;
        if (sameSession) accountSession = cat;
      } else {
        sharedAgent = cat;
        if (sameSession) sharedSession = cat;
      }
    }
    final account = accountSession ?? accountAgent;
    if (account != null) return account;
    final shared = sharedSession ?? sharedAgent;
    if (shared == null) return null;
    return ControlCatalog(
      agentId: agentId,
      accountId: accountId,
      slashCommands: [
        for (final command in shared.slashCommands)
          if (command.source ==
                  SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN ||
              command.source ==
                  SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN)
            command.deepCopy(),
      ],
    );
  }

  /// Whether a fetch for the exact catalog key is currently in flight.
  bool isCatalogInFlight(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) => _inFlightCatalogs.containsKey(
    _catalogKey(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
      workspaceId: workspaceId,
    ),
  );

  Set<String> validSlashCommandsFor(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) {
    final cat = cachedCatalogWithFallback(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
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
    String accountId = '',
    String workspaceId = '',
  }) {
    if (catalog.accountId != accountId) return;
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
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
    String accountIdFilter = '',
  }) => _usageReports['$range|$agentIdFilter|$accountIdFilter'];

  Future<ControlCatalog?> getControlCatalog(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
    String workspaceRoot = '',
    bool forceRefresh = false,
  }) {
    if (agentId.isEmpty) return Future<ControlCatalog?>.value(null);
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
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
              accountId: accountId,
              workspaceId: workspaceId,
              workspaceRoot: workspaceRoot,
              knownRevision: forceRefresh ? '' : (cached?.revision ?? ''),
              forceRefresh: forceRefresh,
            ),
          ),
          fallbackError: '获取控制面板选项失败',
        );
        if (_disposed || gen != _generation) return _catalogs[key];
        final cat = res.getControlCatalog.catalog;
        if (accountId.isNotEmpty && cat.accountId != accountId) {
          _failedCatalogAt[key] = _now();
          return null;
        }
        // The gateway may resolve an omitted account to the session or default.
        final resolvedKey = _catalogKey(
          agentId,
          sessionId: sessionId,
          accountId: cat.accountId,
          workspaceId: workspaceId,
          workspaceRoot: workspaceRoot,
        );
        _failedCatalogAt.remove(key);
        if (resolvedKey != key) _failedCatalogAt.remove(resolvedKey);
        if (cat.notModified) {
          final existing = resolvedKey == key ? cached : _catalogs[resolvedKey];
          if (existing != null) return existing;
        }
        _putLru(_catalogs, resolvedKey, cat.deepCopy(), _maxCatalogs);
        return _catalogs[resolvedKey];
      } catch (_) {
        if (!_disposed && gen == _generation) {
          _failedCatalogAt[key] = _now();
        }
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
    String accountIdFilter = '',
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      final cached = cachedUsageStats(
        range,
        agentIdFilter: agentIdFilter,
        accountIdFilter: accountIdFilter,
      );
      if (cached != null) return cached;
      throw StateError('尚未连接到主机');
    }
    final key = '$range|$agentIdFilter|$accountIdFilter';
    final request = _usageRequests[key] = Object();
    final generation = _generation;
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          getUsageStats: GetUsageStatsRequest(
            range: range,
            agentIdFilter: agentIdFilter,
            accountIdFilter: accountIdFilter,
          ),
        ),
        fallbackError: '获取用量统计失败',
      );
      final report = res.getUsageStats.report.deepCopy();
      if (_disposed ||
          generation != _generation ||
          !identical(conn, _getConn())) {
        throw StateError('连接已切换');
      }
      if (identical(_usageRequests[key], request)) {
        _usageReports[key] = report;
        _notify();
      }
      return report;
    } finally {
      if (identical(_usageRequests[key], request)) {
        _usageRequests.remove(key);
      }
    }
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
