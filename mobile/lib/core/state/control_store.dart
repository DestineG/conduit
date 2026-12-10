import 'package:flutter/foundation.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v2/command.pb.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../transport/conduit_connection.dart';

typedef ControlConnGetter = ConduitConnection? Function();

/// Manages revisioned `ControlCatalog` caches, model/setting mutations, slash
/// command execution, live `SubagentGraph` snapshots, `UsageStatsReport`, and
/// host-level `AutomationJob` listing/triggering.
class ControlStore extends ChangeNotifier {
  ControlStore({required ControlConnGetter connectionGetter})
      : _getConn = connectionGetter;

  static const _uuid = Uuid();
  static const int _maxCatalogEntries = 32;
  static const int _maxGraphEntries = 24;

  final ControlConnGetter _getConn;
  bool _disposed = false;

  final Map<String, ControlCatalog> _catalogCache = {};
  final Map<String, SubagentGraph> _subagentGraphs = {};
  final Map<String, UsageStatsReport> _usageReports = {};
  List<AutomationJob> _automations = const [];

  List<AutomationJob> get automations => List.unmodifiable(_automations);

  bool get hasAnyCachedCatalog => _catalogCache.isNotEmpty;

  String _catalogKey(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
  }) =>
      '$agentId|$sessionId|$workspaceRoot';

  ControlCatalog? cachedControlCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
  }) =>
      _catalogCache[_catalogKey(
        agentId,
        sessionId: sessionId,
        workspaceRoot: workspaceRoot,
      )];

  /// Extracts all available slash command names (lowercased, without `/`).
  Set<String> validSlashCommandsFor(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
  }) {
    final cat = cachedControlCatalog(
      agentId,
      sessionId: sessionId,
      workspaceRoot: workspaceRoot,
    );
    if (cat == null || cat.slashCommands.isEmpty) return const {};
    return {
      for (final c in cat.slashCommands)
        if (c.available && c.name.trim().isNotEmpty)
          c.name.trim().toLowerCase().replaceFirst(RegExp(r'^/'), ''),
    };
  }

  /// First available official quota summary line for Android home screen widgets.
  String buildOfficialQuotaLine() {
    for (final cat in _catalogCache.values) {
      final official = cat.quotaWindows
          .where(
            (w) =>
                w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                w.hasOfficialQuota,
          )
          .toList();
      if (official.isNotEmpty) {
        return official.take(2).map((w) {
          final rem = w.remainingPercent.clamp(0.0, 100.0).toStringAsFixed(0);
          return '${w.label.isNotEmpty ? w.label : w.windowId} 剩 $rem%';
        }).join('  │  ');
      }
    }
    return '';
  }

  SubagentGraph? cachedSubagentGraph(String sessionId) =>
      _subagentGraphs[sessionId];

  UsageStatsReport? cachedUsageStats(String range, {String agentIdFilter = ''}) =>
      _usageReports['$range|$agentIdFilter'];

  void applySubagentGraphUpdate(SubagentGraph graph) {
    if (graph.parentSessionId.isEmpty) return;
    _putLru(_subagentGraphs, graph.parentSessionId, graph, _maxGraphEntries);
    _notify();
  }

  void applyAutomationUpdate(AutomationJob job) {
    if (job.id.isEmpty) return;
    final list = List<AutomationJob>.of(_automations);
    final idx = list.indexWhere((j) => j.id == job.id);
    if (idx >= 0) {
      list[idx] = job;
    } else {
      list.add(job);
    }
    _automations = list;
    _notify();
  }

  void clear() {
    _catalogCache.clear();
    _subagentGraphs.clear();
    _usageReports.clear();
    _automations = const [];
    _notify();
  }

  Future<ControlCatalog?> getControlCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
    bool forceRefresh = false,
  }) async {
    final conn = _getConn();
    final key = _catalogKey(
      agentId,
      sessionId: sessionId,
      workspaceRoot: workspaceRoot,
    );
    final cached = _catalogCache[key];
    if (conn == null || !conn.isConnected) return cached;

    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        getControlCatalog: GetControlCatalogRequest(
          agentId: agentId,
          sessionId: sessionId,
          workspaceRoot: workspaceRoot,
          knownRevision: forceRefresh ? '' : (cached?.revision ?? ''),
          forceRefresh: forceRefresh,
        ),
      ),
      timeout: const Duration(seconds: 12),
    );
    if (!res.ok || !res.hasGetControlCatalog()) return cached;
    final incoming = res.getControlCatalog.catalog;
    if (incoming.notModified && cached != null) return cached;
    _putLru(_catalogCache, key, incoming, _maxCatalogEntries);
    _notify();
    return incoming;
  }

  Future<UpdateSessionConfigResponse> updateSessionConfig(
    String sessionId, {
    ModelSelection? model,
    List<SettingValue>? settings,
    String expectedControlRevision = '',
    bool confirmed = false,
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        updateSessionConfig: UpdateSessionConfigRequest(
          sessionId: sessionId,
          model: model,
          settings: settings,
          expectedControlRevision: expectedControlRevision,
          confirmed: confirmed,
        ),
      ),
      timeout: const Duration(seconds: 12),
    );
    if (!res.ok || !res.hasUpdateSessionConfig()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '更新会话配置失败',
      );
    }
    return res.updateSessionConfig;
  }

  Future<ExecuteSlashCommandResponse> executeSlashCommand(
    String sessionId,
    String commandName, {
    String arguments = '',
    bool confirmed = false,
    String optionsJson = '',
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        executeSlashCommand: ExecuteSlashCommandRequest(
          sessionId: sessionId,
          commandName: commandName,
          arguments: arguments,
          confirmed: confirmed,
          optionsJson: optionsJson,
        ),
      ),
      timeout: const Duration(seconds: 20),
    );
    if (!res.ok || !res.hasExecuteSlashCommand()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '执行斜杠命令失败',
      );
    }
    return res.executeSlashCommand;
  }

  Future<SubagentGraph?> getSubagentGraph(
    String sessionId, {
    int boardLimit = 60,
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) return _subagentGraphs[sessionId];
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        getSubagentGraph: GetSubagentGraphRequest(
          sessionId: sessionId,
          boardLimit: boardLimit,
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasGetSubagentGraph()) return _subagentGraphs[sessionId];
    final graph = res.getSubagentGraph.graph;
    _putLru(_subagentGraphs, sessionId, graph, _maxGraphEntries);
    _notify();
    return graph;
  }

  Future<UsageStatsReport> getUsageStats({
    String range = '7d',
    String agentIdFilter = '',
  }) async {
    final conn = _getConn();
    final key = '$range|$agentIdFilter';
    if (conn == null || !conn.isConnected) {
      final cached = _usageReports[key];
      if (cached != null) return cached;
      throw StateError('尚未连接到网关');
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        getUsageStats: GetUsageStatsRequest(
          range: range,
          agentIdFilter: agentIdFilter,
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasGetUsageStats()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '获取用量统计失败',
      );
    }
    final report = res.getUsageStats.report;
    _usageReports[key] = report;
    _notify();
    return report;
  }

  Future<List<AutomationJob>> listAutomations({String agentIdFilter = ''}) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        listAutomations: ListAutomationsRequest(agentIdFilter: agentIdFilter),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasListAutomations()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '获取自动化任务失败',
      );
    }
    _automations = List<AutomationJob>.of(res.listAutomations.jobs);
    _notify();
    return _automations;
  }

  Future<String> triggerAutomation(
    String automationId, {
    String agentId = '',
  }) async {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) throw StateError('尚未连接到网关');
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        triggerAutomation: TriggerAutomationRequest(
          automationId: automationId,
          agentId: agentId,
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasTriggerAutomation()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '触发自动化任务失败',
      );
    }
    return res.triggerAutomation.sessionId;
  }

  void _putLru<V>(Map<String, V> map, String key, V value, int maxLen) {
    map.remove(key);
    map[key] = value;
    while (map.length > maxLen) {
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
