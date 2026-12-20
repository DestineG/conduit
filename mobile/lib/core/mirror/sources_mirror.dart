import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/sources.pb.dart';

/// Scoped to the active host and epoch. Only authoritative RPC state lives here.
class SourcesMirror extends ChangeNotifier {
  final _states = <String, AgentSources>{};
  final _pending = <String, Object>{};
  int usageGeneration = 0;
  AgentSources? forAgent(String id) => _states[id];
  Object begin(String id) => _pending[id] = Object();
  bool install(AgentSources state, Object token, {bool applied = false}) {
    final id = state.agentId;
    final old = _states[id];
    if (!identical(_pending[id], token) ||
        old != null &&
            (state.configRev < old.configRev ||
                state.usageRev < old.usageRev)) {
      return false;
    }
    _states[id] = state.deepCopy();
    if (applied) usageGeneration++;
    notifyListeners();
    return true;
  }

  void invalidateUsage() {
    usageGeneration++;
    notifyListeners();
  }

  void clear() {
    _pending.clear();
    _states.clear();
    invalidateUsage();
  }
}
