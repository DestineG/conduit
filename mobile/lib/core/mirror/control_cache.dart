import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../link/conduit_connection.dart';

/// Lightweight L2 read-through cache for `ControlCatalog`, `SubagentGraph`,
/// and `UsageStatsReport`. Zero client-side heuristics or mutations.
class ControlCache extends ChangeNotifier {
  ControlCache({required ConduitConnection? Function() connectionGetter})
      : _getConn = connectionGetter;

  static const int _maxCatalogs = 32;
  static const int _maxGraphs = 24;

  final ConduitConnection? Function() _getConn;
  final Map<String, ControlCatalog> _catalogs = {};
  final Map<String, SubagentGraph> _graphs = {};
  final Map<String, UsageStatsReport> _usageReports = {};
  bool _disposed = false;

  String _catalogKey(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) =>
      '$agentId|$sessionId|$accountId|$workspaceId';

  ControlCatalog? cachedCatalog(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) =>
      _catalogs[_catalogKey(
        agentId,
        sessionId: sessionId,
        accountId: accountId,
        workspaceId: workspaceId,
      )];

  Set<String> validSlashCommandsFor(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
  }) {
    final cat = cachedCatalog(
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

  SubagentGraph? cachedSubagentGraph(String sessionId) => _graphs[sessionId];

  UsageStatsReport? cachedUsageStats(
    String range, {
    String agentIdFilter = '',
    String accountIdFilter = '',
  }) =>
      _usageReports['$range|$agentIdFilter|$accountIdFilter'];

  Future<ControlCatalog?> getControlCatalog(
    String agentId, {
    String sessionId = '',
    String accountId = '',
    String workspaceId = '',
    String workspaceRoot = '',
    bool forceRefresh = false,
  }) async {
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      accountId: accountId,
      workspaceId: workspaceId,
    );
    final cached = _catalogs[key];
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return cached;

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
      final cat = res.getControlCatalog.catalog;
      if (cat.notModified && cached != null) return cached;
      _putLru(_catalogs, key, cat.deepCopy(), _maxCatalogs);
      _notify();
      return _catalogs[key];
    } catch (_) {
      return cached;
    }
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
    _usageReports['$range|$agentIdFilter|$accountIdFilter'] = report;
    _notify();
    return report;
  }

  void clear() {
    _catalogs.clear();
    _graphs.clear();
    _usageReports.clear();
    _notify();
  }

  static void _putLru<V>(Map<String, V> map, String key, V value, int cap) {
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
