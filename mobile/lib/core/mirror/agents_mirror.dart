import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';

/// L2 pure read-only mirror of backend agent drivers and their declared capabilities.
class AgentsMirror extends ChangeNotifier {
  final Map<String, AgentRow> _agents = {};
  bool _disposed = false;

  List<AgentRow> get allAgents {
    final list = _agents.values.toList()
      ..sort((a, b) => a.displayName.compareTo(b.displayName));
    return list;
  }

  List<AgentRow> get availableAgents =>
      allAgents.where((a) => a.available).toList();

  AgentRow? agentById(String agentId) => _agents[agentId];

  String displayNameFor(String agentId) {
    final a = _agents[agentId];
    if (a != null && a.displayName.isNotEmpty) return a.displayName;
    return agentId;
  }

  String usageKey(String id) => allAgents
      .where((a) => id.isEmpty || a.agentId == id)
      .map((a) => '${a.agentId}:${a.usageRev}:${a.sourcesRev}:${a.indexing}')
      .join('|');

  void applySnapshot(List<AgentRow> agents) {
    _agents.clear();
    for (final a in agents) {
      _agents[a.agentId] = a.deepCopy();
    }
    _notify();
  }

  void applyPatch(AgentsPatch patch) {
    for (final a in patch.upsertedAgents) {
      _agents[a.agentId] = a.deepCopy();
    }
    _notify();
  }

  void upsertAgent(AgentRow agent) {
    if (agent.agentId.isEmpty) return;
    _agents[agent.agentId] = agent.deepCopy();
    _notify();
  }

  void clear() {
    _agents.clear();
    _notify();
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
