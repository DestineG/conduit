import 'dart:convert';

/// Strongly-typed view of standard generic keys inside `Session.metadata_json`.
class SessionMetadata {
  const SessionMetadata({
    this.projectId = '',
    this.projectName = '',
    this.sessionCategory = 'user',
    this.starred = false,
    this.conversationGroupId = '',
    this.readonlyHint = '',
    this.hasOlderHistory = false,
    this.oldestCursor = '',
    this.activityLabel = '',
    this.activityStartedAtMs = 0,
    this.activeSubagents = 0,
    this.childKind = '',
    this.parentTitle = '',
    this.branchCount = 0,
    this.activeBranchCount = 0,
    this.hasSubagentGraph = false,
    this.queueCount = 0,
    this.queuePaused = false,
  });

  static const SessionMetadata empty = SessionMetadata();

  final String projectId;
  final String projectName;
  final String sessionCategory;
  final bool starred;
  final String conversationGroupId;
  final String readonlyHint;
  final bool hasOlderHistory;
  final String oldestCursor;
  final String activityLabel;
  final int activityStartedAtMs;
  final int activeSubagents;
  final String childKind;
  final String parentTitle;
  final int branchCount;
  final int activeBranchCount;
  final bool hasSubagentGraph;
  final int queueCount;
  final bool queuePaused;

  bool get isBackground => sessionCategory == 'background';
  bool get isBranch => childKind == 'branch';
  bool get hasProject => projectId.isNotEmpty || projectName.isNotEmpty;
  String get effectiveProjectKey =>
      projectId.isNotEmpty ? projectId : projectName;
  String get effectiveProjectLabel =>
      projectName.isNotEmpty ? projectName : projectId;

  static SessionMetadata parse(String rawJson) {
    if (rawJson.trim().isEmpty) return empty;
    try {
      final decoded = jsonDecode(rawJson);
      if (decoded is! Map<String, dynamic>) return empty;
      return SessionMetadata(
        projectId: _asString(decoded['project_id']),
        projectName: _asString(decoded['project_name']),
        sessionCategory: _asString(decoded['session_category']).isNotEmpty
            ? _asString(decoded['session_category'])
            : 'user',
        starred: decoded['starred'] == true,
        conversationGroupId: _asString(decoded['conversation_group_id']),
        readonlyHint: _asString(decoded['readonly_hint']),
        hasOlderHistory: decoded['has_older_history'] == true,
        oldestCursor: _asString(decoded['oldest_cursor']),
        activityLabel: _asString(decoded['activity_label']),
        activityStartedAtMs: _asInt(decoded['activity_started_at_ms']),
        activeSubagents: _asInt(decoded['active_subagents']),
        childKind: _asString(decoded['child_kind']),
        parentTitle: _asString(decoded['parent_title']),
        branchCount: _asInt(decoded['branch_count']),
        activeBranchCount: _asInt(decoded['active_branch_count']),
        hasSubagentGraph: decoded['has_subagent_graph'] == true,
        queueCount: _asInt(decoded['queue_count']),
        queuePaused: decoded['queue_paused'] == true,
      );
    } catch (_) {
      return empty;
    }
  }

  static String _asString(dynamic value) {
    if (value is String) return value.trim();
    return '';
  }

  static int _asInt(dynamic value) {
    if (value is int) return value;
    if (value is num) return value.toInt();
    return 0;
  }
}
