import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';

/// L2 pure read-only mirror of all compute accounts and in-flight login challenges.
class AccountsMirror extends ChangeNotifier {
  final Map<String, AccountRow> _accounts = {};
  final Map<String, AccountLoginChallenge> _activeLogins = {};
  bool _disposed = false;

  List<AccountRow> get allAccounts {
    final list = _accounts.values.toList()
      ..sort((a, b) {
        final agentCmp = a.agentId.compareTo(b.agentId);
        if (agentCmp != 0) return agentCmp;
        if (a.isDefault != b.isDefault) return a.isDefault ? -1 : 1;
        return a.label.compareTo(b.label);
      });
    return list;
  }

  AccountRow? accountById(String accountId) => _accounts[accountId];

  List<AccountRow> accountsForAgent(String agentId) =>
      allAccounts.where((a) => a.agentId == agentId).toList();

  AccountRow? defaultAccountForAgent(String agentId) {
    final list = accountsForAgent(agentId);
    for (final a in list) {
      if (a.isDefault) return a;
    }
    return list.isNotEmpty ? list.first : null;
  }

  AccountLoginChallenge? loginChallengeForAccount(String accountId) =>
      _activeLogins[accountId];

  void applySnapshot(List<AccountRow> accounts) {
    _accounts.clear();
    for (final a in accounts) {
      _accounts[a.accountId] = a.deepCopy();
    }
    _notify();
  }

  void applyPatch(AccountsPatch patch) {
    for (final id in patch.removedAccountIds) {
      _accounts.remove(id);
      _activeLogins.remove(id);
    }
    for (final a in patch.upsertedAccounts) {
      _accounts[a.accountId] = a.deepCopy();
    }
    _notify();
  }

  void upsertAccount(AccountRow account) {
    if (account.accountId.isEmpty) return;
    _accounts[account.accountId] = account.deepCopy();
    _notify();
  }

  void removeAccountLocally(String accountId) {
    _accounts.remove(accountId);
    _activeLogins.remove(accountId);
    _notify();
  }

  void applyLoginChallenge(AccountLoginChallenge challenge) {
    if (challenge.accountId.isEmpty) return;
    _activeLogins[challenge.accountId] = challenge.deepCopy();
    _notify();
  }

  void clearLoginChallenge(String accountId) {
    if (_activeLogins.remove(accountId) != null) {
      _notify();
    }
  }

  void clear() {
    _accounts.clear();
    _activeLogins.clear();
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
