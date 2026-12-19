import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';

/// Grouped view model for one `DIRECTORY_SECTION_WORKSPACE` folder.
class WorkspaceSessionGroup {
  const WorkspaceSessionGroup({
    required this.workspace,
    required this.sessions,
  });

  final WorkspaceRow workspace;
  final List<SessionRow> sessions;

  int get runningCount => workspace.runningCount;
  int get attentionCount => workspace.attentionCount;
}

/// L2 pure read-only mirror of the server-authoritative session directory,
/// workspaces, and host automations. Zero client-side grouping or hiding logic:
/// sections, visibility, and sort order come directly from `SessionRow`.
class DirectoryMirror extends ChangeNotifier {
  final Map<String, SessionRow> _sessions = {};
  final Map<String, WorkspaceRow> _workspaces = {};
  final Map<String, AutomationJob> _automations = {};

  String _hostEpoch = '';
  Int64 _rev = Int64.ZERO;
  List<SessionRow> _preview = const [];
  List<SessionRow> get preview => _preview;

  void applyPreview(List<SessionRow> rows) {
    if (_hasSnapshot) return;
    _preview = List.unmodifiable(rows);
    _notify();
  }

  bool _hasSnapshot = false;
  bool _disposed = false;

  String? _selectedAgentFilter;
  String? _selectedAccountFilter;
  bool _showArchived = false;
  bool _archiveCovered = false;
  bool get archiveCovered => _archiveCovered;
  String? _loadError;
  String? get loadError => _loadError;
  void setLoadError(String? message) {
    if (_loadError == message) return;
    _loadError = message;
    _notify();
  }

  void Function(bool show)? onArchivedChanged;

  String get hostEpoch => _hostEpoch;
  Int64 get rev => _rev;
  bool get hasSnapshot => _hasSnapshot;
  String? get selectedAgentFilter => _selectedAgentFilter;
  String? get selectedAccountFilter => _selectedAccountFilter;
  bool get showArchived => _showArchived;

  List<SessionRow> get allSessions => List.unmodifiable(_sessions.values);
  List<WorkspaceRow> get allWorkspaces {
    final list = _workspaces.values.where((w) => !w.hidden).toList()
      ..sort((a, b) => a.sortKey.compareTo(b.sortKey));
    return list;
  }

  List<AutomationJob> get automations => List.unmodifiable(_automations.values);

  SessionRow? sessionById(String sessionId) => _sessions[sessionId];
  WorkspaceRow? workspaceById(String workspaceId) => _workspaces[workspaceId];

  int get totalPendingInputs =>
      _sessions.values.fold(0, (total, s) => total + s.pendingInputCount);

  int get totalPendingApprovals {
    var total = 0;
    for (final s in _sessions.values) {
      total += s.pendingApprovalCount;
    }
    return total;
  }

  void setAgentFilter(String? agentId) {
    final norm = (agentId == null || agentId.isEmpty) ? null : agentId;
    if (_selectedAgentFilter == norm) return;
    _selectedAgentFilter = norm;
    _selectedAccountFilter = null;
    _notify();
  }

  void setAccountFilter(String? accountId) {
    final norm = (accountId == null || accountId.isEmpty) ? null : accountId;
    if (_selectedAccountFilter == norm) return;
    _selectedAccountFilter = norm;
    _notify();
  }

  void setShowArchived(bool show) {
    if (_showArchived == show) return;
    _showArchived = show;
    onArchivedChanged?.call(show);
    _notify();
  }

  bool _matchesFilters(SessionRow row) {
    if (_showArchived) {
      if (!row.archived) return false;
    } else {
      if (row.archived) return false;
    }
    if (_selectedAgentFilter != null && row.agentId != _selectedAgentFilter) {
      return false;
    }
    if (_selectedAccountFilter != null &&
        row.accountId != _selectedAccountFilter) {
      return false;
    }
    return true;
  }

  List<SessionRow> _sortedFiltered(bool Function(SessionRow) predicate) {
    final list = _sessions.values
        .where((s) => _matchesFilters(s) && predicate(s))
        .toList();
    list.sort((a, b) {
      final cmp = a.sortKey.compareTo(b.sortKey);
      if (cmp != 0) return cmp;
      return b.updatedAtMs.compareTo(a.updatedAtMs);
    });
    return list;
  }

  Map<String, int> get attentionCountByAgent {
    final counts = <String, int>{};
    for (final s in _sessions.values) {
      if (s.visibleInMain &&
          !s.archived &&
          s.section == DirectorySection.DIRECTORY_SECTION_ATTENTION) {
        counts[s.agentId] = (counts[s.agentId] ?? 0) + 1;
      }
    }
    return counts;
  }

  /// Section 1: Running / Needs Attention (`DIRECTORY_SECTION_ATTENTION`).
  List<SessionRow> get attentionSessions => _sortedFiltered(
    (s) =>
        s.visibleInMain &&
        s.section == DirectorySection.DIRECTORY_SECTION_ATTENTION,
  );

  /// Section 2: Pinned (`DIRECTORY_SECTION_PINNED`).
  List<SessionRow> get pinnedSessions => _sortedFiltered(
    (s) =>
        s.visibleInMain &&
        s.section == DirectorySection.DIRECTORY_SECTION_PINNED,
  );

  /// Section 3: Workspace folders (`DIRECTORY_SECTION_WORKSPACE`).
  List<WorkspaceSessionGroup> get workspaceGroups {
    final byWs = <String, List<SessionRow>>{};
    for (final s in _sessions.values) {
      if (!_matchesFilters(s)) continue;
      if (!s.visibleInMain) continue;
      if (s.section != DirectorySection.DIRECTORY_SECTION_WORKSPACE) continue;
      final wsId = s.workspaceId.isNotEmpty
          ? s.workspaceId
          : '_ws_${s.workspaceName}';
      byWs.putIfAbsent(wsId, () => []).add(s);
    }

    final groups = <WorkspaceSessionGroup>[];
    for (final entry in byWs.entries) {
      entry.value.sort((a, b) {
        final cmp = a.sortKey.compareTo(b.sortKey);
        if (cmp != 0) return cmp;
        return b.updatedAtMs.compareTo(a.updatedAtMs);
      });
      final ws =
          _workspaces[entry.key] ??
          WorkspaceRow(
            workspaceId: entry.key,
            displayName: entry.value.first.workspaceName.isNotEmpty
                ? entry.value.first.workspaceName
                : 'Workspace',
            sessionCount: entry.value.length,
          );
      groups.add(WorkspaceSessionGroup(workspace: ws, sessions: entry.value));
    }

    groups.sort((a, b) {
      final ak = a.workspace.sortKey;
      final bk = b.workspace.sortKey;
      if (ak.isEmpty != bk.isEmpty) return ak.isEmpty ? 1 : -1;
      if (ak.isNotEmpty && bk.isNotEmpty) {
        final cmp = ak.compareTo(bk);
        if (cmp != 0) return cmp;
      }
      final aLatest = a.sessions.first.updatedAtMs;
      final bLatest = b.sessions.first.updatedAtMs;
      return bLatest.compareTo(aLatest);
    });
    return groups;
  }

  /// Section 4: Unscoped / standalone sessions (`DIRECTORY_SECTION_UNSCOPED`).
  List<SessionRow> get unscopedSessions => _sortedFiltered(
    (s) =>
        s.visibleInMain &&
        s.section == DirectorySection.DIRECTORY_SECTION_UNSCOPED,
  );

  /// Declarative top-of-list shortcut for recently active idle sessions:
  /// strictly takes `visibleInMain && (WORKSPACE || UNSCOPED)` within [maxAge]
  /// (100% mutually exclusive with `ATTENTION` & `PINNED`), sorted by
  /// authoritative server `updatedAtMs` descending.
  List<SessionRow> recentActiveSessions({
    int limit = 5,
    Duration maxAge = const Duration(hours: 72),
    int? nowMs,
  }) {
    final cutoffMs =
        (nowMs ?? DateTime.now().millisecondsSinceEpoch) -
        maxAge.inMilliseconds;
    final list = _sessions.values.where((s) {
      if (!_matchesFilters(s) || !s.visibleInMain) return false;
      if (s.section != DirectorySection.DIRECTORY_SECTION_WORKSPACE &&
          s.section != DirectorySection.DIRECTORY_SECTION_UNSCOPED) {
        return false;
      }
      return s.updatedAtMs.toInt() >= cutoffMs;
    }).toList();
    list.sort((a, b) => b.updatedAtMs.compareTo(a.updatedAtMs));
    return list.take(limit).toList();
  }

  /// Optional collapsible background / system sessions (`DIRECTORY_SECTION_BACKGROUND`).
  List<SessionRow> get backgroundSessions => _sortedFiltered(
    (s) => s.section == DirectorySection.DIRECTORY_SECTION_BACKGROUND,
  );

  /// Optional readonly sessions (`DIRECTORY_SECTION_READONLY`).
  List<SessionRow> get readonlySessions => _sortedFiltered(
    (s) => s.section == DirectorySection.DIRECTORY_SECTION_READONLY,
  );

  /// All filtered archived sessions when `showArchived == true`.
  List<SessionRow> get archivedSessions =>
      _showArchived ? _sortedFiltered((_) => true) : const [];

  /// Branches belonging to a parent session.
  List<SessionRow> branchesFor(String parentSessionId) => _sortedFiltered(
    (s) =>
        s.parentSessionId == parentSessionId &&
        s.kind == SessionKind.SESSION_KIND_BRANCH,
  );

  /// Flat search across all non-archived (or archived when toggled) sessions.
  List<SessionRow> searchSessions(String query) {
    final q = query.trim().toLowerCase();
    if (q.isEmpty) return _sortedFiltered((_) => true);
    return _sortedFiltered(
      (s) =>
          s.title.toLowerCase().contains(q) ||
          s.workspaceName.toLowerCase().contains(q) ||
          s.accountLabel.toLowerCase().contains(q) ||
          s.activeModelLabel.toLowerCase().contains(q) ||
          s.agentId.toLowerCase().contains(q),
    );
  }

  /// Atomically replaces mirror state from a full `DirectorySnapshot`.
  void applySnapshot(DirectorySnapshot snap, {bool includeArchived = false}) {
    _archiveCovered = includeArchived;
    _loadError = null;
    _preview = const [];
    _sessions.clear();
    for (final s in snap.sessions) {
      _sessions[s.sessionId] = s.deepCopy();
    }
    _workspaces.clear();
    for (final w in snap.workspaces) {
      _workspaces[w.workspaceId] = w.deepCopy();
    }
    _automations.clear();
    for (final j in snap.automations) {
      _automations[j.id] = j.deepCopy();
    }
    _hostEpoch = snap.hostEpoch;
    _rev = snap.rev;
    _hasSnapshot = true;
    _notify();
  }

  /// Applies an incremental `DirectoryPatch` from `HostDelta`.
  void applyPatch(DirectoryPatch patch, {String? hostEpoch, Int64? rev}) {
    for (final id in patch.removedSessionIds) {
      _sessions.remove(id);
    }
    for (final s in patch.upsertedSessions) {
      _sessions[s.sessionId] = s.deepCopy();
    }
    for (final id in patch.removedWorkspaceIds) {
      _workspaces.remove(id);
    }
    for (final w in patch.upsertedWorkspaces) {
      _workspaces[w.workspaceId] = w.deepCopy();
    }
    if (hostEpoch != null && hostEpoch.isNotEmpty) _hostEpoch = hostEpoch;
    if (rev != null && rev > _rev) _rev = rev;
    _notify();
  }

  void upsertSessionRow(SessionRow row) {
    if (row.sessionId.isEmpty) return;
    final copy = row.deepCopy();
    if (copy.section == DirectorySection.DIRECTORY_SECTION_UNSPECIFIED) {
      final existing = _sessions[copy.sessionId];
      if (existing == null) return;
      copy
        ..section = existing.section
        ..visibleInMain = existing.visibleInMain
        ..sortKey = existing.sortKey;
    }
    _sessions[copy.sessionId] = copy;
    _notify();
  }

  void removeSessionRow(String sessionId) {
    if (_sessions.remove(sessionId) != null) {
      _notify();
    }
  }

  void upsertAutomation(AutomationJob job) {
    if (job.id.isEmpty) return;
    _automations[job.id] = job.deepCopy();
    _notify();
  }

  void replaceAutomations(List<AutomationJob> jobs) {
    _automations.clear();
    for (final j in jobs) {
      _automations[j.id] = j.deepCopy();
    }
    _notify();
  }

  void replaceWorkspaces(List<WorkspaceRow> workspaces) {
    _workspaces.clear();
    for (final w in workspaces) {
      _workspaces[w.workspaceId] = w.deepCopy();
    }
    _notify();
  }

  void clear() {
    _archiveCovered = false;
    _loadError = null;
    _preview = const [];
    _sessions.clear();
    _workspaces.clear();
    _automations.clear();
    _hostEpoch = '';
    _rev = Int64.ZERO;
    _hasSnapshot = false;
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
