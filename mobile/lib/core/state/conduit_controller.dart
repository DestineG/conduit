import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v1/approval.pb.dart';
import '../../gen/proto/conduit/v1/command.pb.dart';
import '../../gen/proto/conduit/v1/control.pb.dart';
import '../../gen/proto/conduit/v1/event.pb.dart';
import '../../gen/proto/conduit/v1/session.pb.dart';
import '../crypto/conduit_crypto.dart';
import '../crypto/pairing_uri.dart';
import '../platform/deep_link_service.dart';
import '../platform/file_transfer_service.dart';
import '../platform/home_widget_service.dart';
import '../platform/notification_service.dart';
import '../storage/device_store.dart';
import '../transport/conduit_connection.dart';
import '../transport/lan_discovery.dart';
import 'session_metadata.dart';
import 'session_timeline_state.dart';

/// Metadata returned by `InvokeExtension(namespace: "conduit.file", method: "prepare")`.
class PreparedFileAccess {
  const PreparedFileAccess({
    required this.name,
    required this.resolvedPath,
    required this.sizeBytes,
    required this.mimeType,
    required this.isText,
    required this.canPreview,
    required this.blobId,
    this.previewText,
  });

  final String name;
  final String resolvedPath;
  final int sizeBytes;
  final String mimeType;
  final bool isText;
  final bool canPreview;
  final String blobId;
  final String? previewText;

  bool get isImage => mimeType.toLowerCase().startsWith('image/');
  bool get isMarkdown =>
      name.toLowerCase().endsWith('.md') ||
      name.toLowerCase().endsWith('.markdown') ||
      mimeType.toLowerCase().startsWith('text/markdown');

  static PreparedFileAccess fromJson(Map<String, dynamic> m) {
    return PreparedFileAccess(
      name: (m['name'] as String? ?? '').trim(),
      resolvedPath: (m['resolved_path'] as String? ?? '').trim(),
      sizeBytes: (m['size_bytes'] as num?)?.toInt() ?? 0,
      mimeType: (m['mime_type'] as String? ?? 'application/octet-stream').trim(),
      isText: m['is_text'] == true,
      canPreview: m['can_preview'] == true,
      blobId: (m['blob_id'] as String? ?? '').trim(),
      previewText: m['preview_text'] as String?,
    );
  }
}

/// Metadata for an attachment persisted on a queued message (`conduit.queue.v1`).
class QueuedAttachmentMeta {
  const QueuedAttachmentMeta({
    required this.blobId,
    required this.filename,
    required this.mimeType,
    this.sizeBytes = 0,
    this.filePath = '',
  });

  final String blobId;
  final String filename;
  final String mimeType;
  final int sizeBytes;
  final String filePath;

  bool get isImage {
    final m = mimeType.toLowerCase();
    if (m.startsWith('image/')) return true;
    final lower = filename.toLowerCase();
    return lower.endsWith('.png') ||
        lower.endsWith('.jpg') ||
        lower.endsWith('.jpeg') ||
        lower.endsWith('.webp') ||
        lower.endsWith('.gif') ||
        lower.endsWith('.bmp');
  }

  static QueuedAttachmentMeta fromJson(Map<String, dynamic> m) {
    return QueuedAttachmentMeta(
      blobId: (m['blob_id'] as String? ?? '').trim(),
      filename: (m['filename'] as String? ?? '').trim(),
      mimeType: (m['mime_type'] as String? ?? 'application/octet-stream').trim(),
      sizeBytes: (m['size_bytes'] as num?)?.toInt() ?? 0,
      filePath: (m['file_path'] as String? ?? '').trim(),
    );
  }
}

/// Represents one gateway-persisted queued message (`conduit.queue.v1`).
class QueuedMessageItem {
  const QueuedMessageItem({
    required this.queueId,
    required this.sessionId,
    required this.prompt,
    this.attachmentBlobIds = const [],
    this.attachments = const [],
    this.modelOverride,
    this.settingOverrides = const [],
    this.position = 0,
    this.createdAtMs = 0,
    this.state = 'queued',
  });

  final String queueId;
  final String sessionId;
  final String prompt;
  final List<String> attachmentBlobIds;
  final List<QueuedAttachmentMeta> attachments;
  final ModelSelection? modelOverride;
  final List<SettingValue> settingOverrides;
  final int position;
  final int createdAtMs;
  final String state;

  int get attachmentCount =>
      attachments.isNotEmpty ? attachments.length : attachmentBlobIds.length;

  static QueuedMessageItem fromJson(Map<String, dynamic> m) {
    final rawBlobs = m['attachment_blob_ids'] as List<dynamic>? ?? const [];
    final rawAttachments = m['attachments'] as List<dynamic>? ?? const [];
    ModelSelection? modelOverride;
    final modelB64 = (m['model_override_pb_b64'] as String? ?? '').trim();
    if (modelB64.isNotEmpty) {
      try {
        modelOverride = ModelSelection.fromBuffer(base64Decode(modelB64));
      } catch (_) {}
    }
    final settingOverrides = <SettingValue>[];
    final rawSettings = m['setting_overrides_pb_b64'];
    if (rawSettings is List) {
      for (final item in rawSettings.whereType<String>()) {
        if (item.trim().isEmpty) continue;
        try {
          settingOverrides.add(SettingValue.fromBuffer(base64Decode(item)));
        } catch (_) {}
      }
    }
    return QueuedMessageItem(
      queueId: (m['queue_id'] as String? ?? '').trim(),
      sessionId: (m['session_id'] as String? ?? '').trim(),
      prompt: m['prompt'] as String? ?? '',
      attachmentBlobIds: rawBlobs.whereType<String>().toList(),
      attachments: rawAttachments
          .whereType<Map<String, dynamic>>()
          .map(QueuedAttachmentMeta.fromJson)
          .where((a) => a.blobId.isNotEmpty)
          .toList(),
      modelOverride: modelOverride,
      settingOverrides: settingOverrides,
      position: (m['position'] as num?)?.toInt() ?? 0,
      createdAtMs: (m['created_at_ms'] as num?)?.toInt() ?? 0,
      state: (m['state'] as String? ?? 'queued').trim(),
    );
  }
}

/// Generic automation / scheduled job descriptor (`conduit.automations.v1`).
class AutomationItem {
  const AutomationItem({
    required this.id,
    required this.agentId,
    required this.name,
    this.description = '',
    this.kind = 'schedule',
    this.scheduleText = '',
    this.canRunNow = false,
    this.canToggle = false,
    this.protected = false,
    this.lastRunSessionId = '',
    this.lastRunStatus = '',
    this.lastRunAtMs = 0,
  });

  final String id;
  final String agentId;
  final String name;
  final String description;
  final String kind;
  final String scheduleText;
  final bool canRunNow;
  final bool canToggle;
  final bool protected;
  final String lastRunSessionId;
  final String lastRunStatus;
  final int lastRunAtMs;

  static AutomationItem fromJson(Map<String, dynamic> m) {
    return AutomationItem(
      id: (m['id'] as String? ?? '').trim(),
      agentId: (m['agent_id'] as String? ?? '').trim(),
      name: (m['name'] as String? ?? '').trim(),
      description: (m['description'] as String? ?? '').trim(),
      kind: (m['kind'] as String? ?? 'schedule').trim(),
      scheduleText: (m['schedule_text'] as String? ?? '').trim(),
      canRunNow: m['can_run_now'] == true,
      canToggle: m['can_toggle'] == true,
      protected: m['protected'] == true,
      lastRunSessionId: (m['last_run_session_id'] as String? ?? '').trim(),
      lastRunStatus: (m['last_run_status'] as String? ?? '').trim(),
      lastRunAtMs: (m['last_run_at_ms'] as num?)?.toInt() ?? 0,
    );
  }
}

/// Outcome returned when submitting an approval decision.
class ApprovalOutcome {
  const ApprovalOutcome({
    required this.ok,
    required this.message,
    this.conflict = false,
    this.idempotentReplay = false,
    this.approval,
  });

  final bool ok;
  final String message;
  final bool conflict;
  final bool idempotentReplay;
  final Approval? approval;
}

/// Central application state controller bridging L3 transport & storage to L4 UI.
class ConduitController extends ChangeNotifier {
  ConduitController({
    DeviceStore? store,
    this.connector,
    DeepLinkService? deepLinkService,
    HomeWidgetService? homeWidgetService,
    NotificationService? notificationService,
    FileTransferService? fileTransferService,
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
    HttpClient Function()? httpClientFactory,
  })  : _store = store ?? LocalDeviceStore(),
        _deepLinkService = deepLinkService ?? DeepLinkService(),
        _homeWidgetService = homeWidgetService ?? HomeWidgetService(),
        _notificationService = notificationService ?? NotificationService(),
        _fileTransferService = fileTransferService ?? FileTransferService(),
        _lanDiscoverer = lanDiscoverer ?? LanDiscoveryClient.discover,
        _hostProber = hostProber ?? LanDiscoveryClient.probeHost,
        _subnet24Discoverer =
            subnet24Discoverer ?? LanDiscoveryClient.discoverInSubnet24,
        _httpClientFactory = httpClientFactory ?? HttpClient.new;

  static const _uuid = Uuid();
  static const String _prefGroupViewKey = 'conduit.ui.group_sessions_view.v1';
  static const String _prefCollapsedProjectsKey =
      'conduit.ui.collapsed_projects.v1';
  static const String _prefSectionExpandedKey =
      'conduit.ui.section_expanded.v1';
  static const String _prefDraftsKey = 'conduit.ui.drafts.v1';
  static const String _prefNotificationSettingsKey =
      'conduit.ui.notifications.v1';
  static const int _maxDraftEntries = 50;
  static const int _maxDraftLength = 16384;

  final DeviceStore _store;
  final WebSocketConnector? connector;
  final DeepLinkService _deepLinkService;
  final HomeWidgetService _homeWidgetService;
  final NotificationService _notificationService;
  final FileTransferService _fileTransferService;
  final LanDiscoverer _lanDiscoverer;
  final HostProber _hostProber;
  final Subnet24Discoverer _subnet24Discoverer;
  final HttpClient Function() _httpClientFactory;

  NotificationSettings _notificationSettings = const NotificationSettings();
  bool _hasSeededSessionSnapshot = false;
  final Map<String, SessionStatus> _lastKnownStatus = {};
  final Map<String, DateTime> _lastNotifiedAt = {};
  String? _foregroundSessionId;

  static const Duration _tier3Cooldown = Duration(seconds: 60);
  final Map<String, DateTime> _lastTier3ScanAt = {};

  DeviceIdentity? _identity;
  List<PairedHost> _pairedHosts = [];
  PairedHost? _activeHost;
  HostInfo? _hostInfo;
  String? _connectedUrl;

  List<DiscoveredHost> _discoveredHosts = const [];
  bool _isDiscoveringHosts = false;

  ConnectionStatus _connectionStatus = ConnectionStatus.disconnected;
  String? _connectionError;
  bool _manualDisconnect = false;
  int _reconnectAttempt = 0;
  Timer? _reconnectTimer;

  ConduitConnection? _connection;
  final List<StreamSubscription<dynamic>> _connSubs = [];
  StreamSubscription<String>? _deepLinkSub;

  String? _pendingDeepLinkUri;
  String? _pendingSessionDeepLinkId;

  final Map<String, Session> _sessionsById = {};
  final Map<String, SessionMetadata> _metadataBySessionId = {};
  final Map<String, ControlCatalog> _controlCatalogCache = {};
  final Map<String, SubagentGraph> _subagentGraphCache = {};
  final Map<String, UsageStatsReport> _usageStatsCache = {};
  final Map<String, List<QueuedMessageItem>> _queuedBySession = {};
  final Map<String, bool> _queuePausedBySession = {};
  final Map<String, int> _queueVersionBySession = {};
  final Map<String, int> _fallbackRunStartedAtMs = {};
  final Map<String, Uint8List> _thumbMemoryCache = {};
  final Map<String, Future<Uint8List?>> _thumbInFlight = {};
  final Map<String, File> _uploadedBlobLocalFiles = {};
  static const int _maxThumbMemoryEntries = 80;
  static const int _maxUploadedBlobCacheEntries = 64;
  final Map<String, SessionTimelineState> _timelines = {};
  final Set<String> _attachedSessionIds = {};
  final Map<String, int> _attachRefCounts = {};

  /// Per-session concurrency lock and 250ms cooldown for `fetch_older`.
  final Set<String> _fetchingOlderSessions = {};
  final Map<String, DateTime> _lastOlderFetchAt = {};

  /// Caches `cmd_id` per `(approvalId, action)` so retries are strictly idempotent.
  final Map<String, String> _approvalCmdIds = {};
  final Set<String> _submittingApprovalIds = {};

  String? _selectedAgentFilter;
  bool _isLoadingSessions = false;
  bool _isSilentRefreshing = false;
  bool _appInForeground = true;
  Timer? _listPollTimer;

  /// UI grouping, section/project collapse, and composer draft state (persisted best-effort).
  bool _groupSessionsView = true;
  final Map<String, bool> _projectExpandedOverrides = {};
  final Map<String, bool> _sectionExpandedOverrides = {};
  final Map<String, String> _drafts = {};
  bool _showArchivedSessions = false;

  // --- Public getters ---
  DeviceIdentity? get identity => _identity;
  List<PairedHost> get pairedHosts => List.unmodifiable(_pairedHosts);
  PairedHost? get activeHost => _activeHost;
  HostInfo? get hostInfo => _hostInfo;
  String? get connectedUrl => _connectedUrl;
  List<DiscoveredHost> get discoveredHosts =>
      List.unmodifiable(_discoveredHosts);
  bool get isDiscoveringHosts => _isDiscoveringHosts;
  ConnectionStatus get connectionStatus => _connectionStatus;
  String? get connectionError => _connectionError;
  bool get isConnected => _connectionStatus == ConnectionStatus.connected;
  String? get pendingDeepLinkUri => _pendingDeepLinkUri;
  String? get pendingSessionDeepLinkId => _pendingSessionDeepLinkId;
  String? get selectedAgentFilter => _selectedAgentFilter;
  bool get isLoadingSessions => _isLoadingSessions;
  bool get groupSessionsView => _groupSessionsView;
  bool get backgroundSectionExpanded =>
      isSectionExpanded('background', defaultExpanded: false);
  bool get showArchivedSessions => _showArchivedSessions;
  NotificationSettings get notificationSettings => _notificationSettings;
  FileTransferService get fileTransferService => _fileTransferService;

  String? get foregroundSessionId => _foregroundSessionId;

  void setForegroundSessionId(String? sessionId) {
    _foregroundSessionId = sessionId;
  }

  @visibleForTesting
  void markSessionBaselineSeededForTest(bool seeded) {
    _hasSeededSessionSnapshot = seeded;
  }

  /// Updates notification settings and requests Android 13+ permission when
  /// enabling notifications for the first time.
  Future<bool> updateNotificationSettings(NotificationSettings next) async {
    if (next.enabled && !_notificationSettings.enabled) {
      final granted = await _notificationService.requestPermission();
      if (!granted) {
        return false;
      }
    }
    _notificationSettings = next;
    notifyListeners();
    unawaited(_saveUiPrefs());
    return true;
  }

  /// Evaluates a session status update against the anti-spam baseline state
  /// machine and dispatches a native notification when a real transition occurs.
  @visibleForTesting
  void evaluateSessionNotification(Session session) {
    final sid = session.sessionId;
    final nextStatus = session.status;
    final prevStatus = _lastKnownStatus[sid];
    _lastKnownStatus[sid] = nextStatus;

    if (!_hasSeededSessionSnapshot || prevStatus == null || prevStatus == nextStatus) {
      return;
    }
    final cfg = _notificationSettings;
    if (!cfg.enabled) return;

    final meta = metadataFor(sid);
    String? title;
    String? body;
    var highPriority = false;
    final sessionLabel = session.title.isNotEmpty ? session.title : sid;

    if (nextStatus == SessionStatus.SESSION_STATUS_WAITING_APPROVAL &&
        prevStatus != SessionStatus.SESSION_STATUS_WAITING_APPROVAL &&
        cfg.onApprovalRequired) {
      title = '等待你的审批';
      body = sessionLabel;
      highPriority = true;
    } else if (prevStatus == SessionStatus.SESSION_STATUS_RUNNING &&
        (nextStatus == SessionStatus.SESSION_STATUS_IDLE ||
            nextStatus == SessionStatus.SESSION_STATUS_COMPLETED) &&
        meta.activeSubagents == 0 &&
        cfg.onTaskComplete) {
      title = '任务已完成';
      body = sessionLabel;
    } else if (prevStatus == SessionStatus.SESSION_STATUS_RUNNING &&
        nextStatus == SessionStatus.SESSION_STATUS_ERROR &&
        cfg.onError) {
      title = '任务执行出错';
      body = sessionLabel;
    }

    if (title == null || body == null) return;

    // 3s per-session cooldown deduplication
    final now = DateTime.now();
    final last = _lastNotifiedAt[sid];
    if (last != null && now.difference(last) < const Duration(seconds: 3)) {
      return;
    }
    _lastNotifiedAt[sid] = now;

    // Suppress system banner when user is actively viewing this session in foreground
    if (_appInForeground && _foregroundSessionId == sid) {
      if (cfg.vibrate) {
        unawaited(HapticFeedback.lightImpact());
      }
      return;
    }

    unawaited(
      _notificationService.showNotification(
        sessionId: sid,
        title: title,
        body: body,
        highPriority: highPriority,
        sound: cfg.sound,
        vibrate: cfg.vibrate,
      ),
    );
  }

  List<AgentInfo> get availableAgents =>
      _hostInfo != null ? List.unmodifiable(_hostInfo!.agents) : const [];

  int get totalPendingApprovals {
    var count = 0;
    for (final s in _sessionsById.values) {
      count += s.pendingApprovalCount;
    }
    return count;
  }

  static bool isUrgentOrRunning(Session s) {
    if (s.pendingApprovalCount > 0) return true;
    switch (s.status) {
      case SessionStatus.SESSION_STATUS_WAITING_APPROVAL:
      case SessionStatus.SESSION_STATUS_RUNNING:
      case SessionStatus.SESSION_STATUS_WAITING_INPUT:
      case SessionStatus.SESSION_STATUS_ERROR:
        return true;
      default:
        return false;
    }
  }

  /// Sessions sorted by status urgency (`WAITING_APPROVAL` -> `RUNNING` ->
  /// `WAITING_INPUT` -> `ERROR` -> others), then `updatedAtMs` descending.
  ///
  /// Filters out child sessions (`parentSessionId.isNotEmpty`) from the
  /// top-level list unless they have pending approvals OR are active/urgent
  /// interactive branches (`child_kind == 'branch'`), while keeping all
  /// sessions addressable via [sessionById] and [branchesFor].
  List<Session> get sortedSessions {
    Iterable<Session> list = _sessionsById.values.where(
      (s) =>
          (_showArchivedSessions ? s.archived : !s.archived) &&
          (s.parentSessionId.isEmpty ||
              s.pendingApprovalCount > 0 ||
              (metadataFor(s.sessionId).isBranch && isUrgentOrRunning(s))),
    );
    if (_selectedAgentFilter != null && _selectedAgentFilter!.isNotEmpty) {
      list = list.where((s) => s.agentId == _selectedAgentFilter);
    }
    final sorted = list.toList()
      ..sort((a, b) {
        final pa = _statusSortPriority(a.status);
        final pb = _statusSortPriority(b.status);
        if (pa != pb) return pa.compareTo(pb);
        return b.updatedAtMs.compareTo(a.updatedAtMs);
      });
    return sorted;
  }

  /// Returns all interactive branch child sessions (`child_kind == 'branch'`)
  /// belonging to [parentSessionId], sorted with active/urgent branches first.
  List<Session> branchesFor(String parentSessionId) {
    final branches = _sessionsById.values
        .where(
          (s) =>
              s.parentSessionId == parentSessionId &&
              metadataFor(s.sessionId).isBranch,
        )
        .toList()
      ..sort((a, b) {
        final ua = isUrgentOrRunning(a) ? 0 : 1;
        final ub = isUrgentOrRunning(b) ? 0 : 1;
        if (ua != ub) return ua.compareTo(ub);
        return b.updatedAtMs.compareTo(a.updatedAtMs);
      });
    return branches;
  }

  static String _catalogCacheKey(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
  }) =>
      '$agentId|$sessionId|$workspaceRoot';

  ControlCatalog? cachedControlCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
  }) {
    return _controlCatalogCache[_catalogCacheKey(
          agentId,
          sessionId: sessionId,
          workspaceRoot: workspaceRoot,
        )] ??
        _controlCatalogCache[_catalogCacheKey(agentId)];
  }

  @visibleForTesting
  void seedControlCatalogForTest(
    ControlCatalog catalog, {
    String workspaceRoot = '',
  }) {
    final key = _catalogCacheKey(
      catalog.agentId,
      sessionId: catalog.sessionId,
      workspaceRoot: workspaceRoot,
    );
    _controlCatalogCache[key] = catalog.deepCopy();
    notifyListeners();
  }

  SubagentGraph? cachedSubagentGraph(String sessionId) =>
      _subagentGraphCache[sessionId];

  @visibleForTesting
  void seedSubagentGraphForTest(String sessionId, SubagentGraph graph) {
    _subagentGraphCache[sessionId] = graph.deepCopy();
    notifyListeners();
  }

  @visibleForTesting
  void seedDiscoveredHostsForTest(List<DiscoveredHost> hosts) {
    _discoveredHosts = List<DiscoveredHost>.from(hosts);
    notifyListeners();
  }

  UsageStatsReport? cachedUsageStats({
    String range = '7d',
    String agentIdFilter = '',
  }) =>
      _usageStatsCache['$range|$agentIdFilter'];

  @visibleForTesting
  void seedUsageStatsForTest(
    UsageStatsReport report, {
    String? range,
    String? agentIdFilter,
  }) {
    final r = range ?? (report.range.isNotEmpty ? report.range : '7d');
    final a = agentIdFilter ?? report.agentIdFilter;
    _usageStatsCache['$r|$a'] = report.deepCopy();
    notifyListeners();
  }

  List<QueuedMessageItem> queuedMessagesFor(String sessionId) =>
      List.unmodifiable(_queuedBySession[sessionId] ?? const []);

  bool isQueuePaused(String sessionId) =>
      _queuePausedBySession[sessionId] ?? metadataFor(sessionId).queuePaused;

  @visibleForTesting
  void seedQueuedMessagesForTest(
    String sessionId,
    List<QueuedMessageItem> items, {
    bool paused = false,
  }) {
    _queuedBySession[sessionId] = List<QueuedMessageItem>.from(items);
    _queuePausedBySession[sessionId] = paused;
    notifyListeners();
  }

  static int _statusSortPriority(SessionStatus status) {
    switch (status) {
      case SessionStatus.SESSION_STATUS_WAITING_APPROVAL:
        return 0;
      case SessionStatus.SESSION_STATUS_RUNNING:
        return 1;
      case SessionStatus.SESSION_STATUS_WAITING_INPUT:
        return 2;
      case SessionStatus.SESSION_STATUS_ERROR:
        return 3;
      case SessionStatus.SESSION_STATUS_IDLE:
        return 4;
      case SessionStatus.SESSION_STATUS_PAUSED:
        return 5;
      case SessionStatus.SESSION_STATUS_COMPLETED:
        return 6;
      case SessionStatus.SESSION_STATUS_CANCELLED:
        return 7;
      default:
        return 8;
    }
  }

  Session? sessionById(String sessionId) => _sessionsById[sessionId];

  /// Returns cached parsed [SessionMetadata] for [sessionId].
  SessionMetadata metadataFor(String sessionId) {
    final cached = _metadataBySessionId[sessionId];
    if (cached != null) return cached;
    final fromTimeline = _timelines[sessionId]?.session;
    if (fromTimeline != null) {
      final parsed = SessionMetadata.parse(fromTimeline.metadataJson);
      _metadataBySessionId[sessionId] = parsed;
      return parsed;
    }
    return SessionMetadata.empty;
  }

  int attachRefCount(String sessionId) => _attachRefCounts[sessionId] ?? 0;

  SessionTimelineState timelineFor(String sessionId) {
    return _timelines.putIfAbsent(
      sessionId,
      () => SessionTimelineState(
        sessionId: sessionId,
        session: _sessionsById[sessionId],
      ),
    );
  }

  bool isSubmittingApproval(String approvalId) =>
      _submittingApprovalIds.contains(approvalId);

  bool isProjectExpanded(
    String projectKey, {
    int projectIndex = 0,
    int totalProjects = 0,
  }) {
    // Default collapsed for clean initial session overview (#139 §4).
    return _projectExpandedOverrides[projectKey] ?? false;
  }

  bool isSectionExpanded(String sectionKey, {bool defaultExpanded = false}) {
    return _sectionExpandedOverrides[sectionKey] ?? defaultExpanded;
  }

  void setSectionExpanded(String sectionKey, bool expanded) {
    _sectionExpandedOverrides[sectionKey] = expanded;
    notifyListeners();
    unawaited(_saveUiPrefs());
  }

  void toggleGroupSessionsView() {
    _groupSessionsView = !_groupSessionsView;
    notifyListeners();
    unawaited(_saveUiPrefs());
  }

  void setProjectExpanded(String projectKey, bool expanded) {
    _projectExpandedOverrides[projectKey] = expanded;
    notifyListeners();
    unawaited(_saveUiPrefs());
  }

  void setBackgroundSectionExpanded(bool expanded) {
    setSectionExpanded('background', expanded);
  }

  String draftFor(String sessionId) => _drafts[sessionId] ?? '';

  bool hasDraft(String sessionId) =>
      (_drafts[sessionId] ?? '').trim().isNotEmpty;

  void setDraft(String sessionId, String text, {bool notify = true}) {
    final normalized = text.length > _maxDraftLength
        ? text.substring(0, _maxDraftLength)
        : text;
    final hadBefore = _drafts.containsKey(sessionId);
    final prevText = _drafts[sessionId];
    if (normalized.trim().isEmpty) {
      if (!hadBefore) return;
      _drafts.remove(sessionId);
    } else {
      if (prevText == normalized) return;
      _drafts.remove(sessionId);
      _drafts[sessionId] = normalized;
      while (_drafts.length > _maxDraftEntries) {
        _drafts.remove(_drafts.keys.first);
      }
    }
    if (notify) notifyListeners();
    unawaited(_saveUiPrefs());
  }

  void clearDraft(String sessionId) {
    if (_drafts.remove(sessionId) != null) {
      notifyListeners();
      unawaited(_saveUiPrefs());
    }
  }

  Future<void> retryConnection() async {
    if (_activeHost != null) {
      await connectToHost(_activeHost!);
    }
  }

  Future<void> toggleShowArchivedSessions() async {
    _showArchivedSessions = !_showArchivedSessions;
    notifyListeners();
    if (isConnected) {
      await refreshSessions(includeArchived: _showArchivedSessions);
    }
  }

  /// Initializes device Ed25519 identity, paired hosts, UI prefs, and deep link listener.
  Future<void> initialize() async {
    _identity = await _store.loadOrCreateIdentity();
    _pairedHosts = await _store.loadPairedHosts();
    final activeId = await _store.loadActiveHostId();
    if (activeId != null) {
      for (final h in _pairedHosts) {
        if (h.hostId == activeId) {
          _activeHost = h;
          break;
        }
      }
    }
    _activeHost ??= _pairedHosts.isNotEmpty ? _pairedHosts.first : null;
    await _loadUiPrefs();

    _deepLinkSub = _deepLinkService.links.listen((uri) {
      if (uri.startsWith('conduit://session/')) {
        final rawId = uri.substring('conduit://session/'.length).trim();
        if (rawId.isNotEmpty) {
          _pendingSessionDeepLinkId = Uri.decodeComponent(rawId);
          notifyListeners();
        }
      } else if (uri.startsWith('conduit://open')) {
        unawaited(onAppResumed());
      } else {
        _pendingDeepLinkUri = uri;
        notifyListeners();
      }
    });
    await _deepLinkService.start();
    notifyListeners();

    if (_activeHost != null) {
      unawaited(connectToHost(_activeHost!));
    }
  }

  void consumePendingDeepLink() {
    if (_pendingDeepLinkUri != null) {
      _pendingDeepLinkUri = null;
      notifyListeners();
    }
  }

  void consumePendingSessionDeepLink() {
    if (_pendingSessionDeepLinkId != null) {
      _pendingSessionDeepLinkId = null;
      notifyListeners();
    }
  }

  void setAgentFilter(String? agentId) {
    _selectedAgentFilter = agentId;
    notifyListeners();
  }

  /// Pairs with a gateway using a `conduit://pair?v=1&data=...` URI.
  Future<PairedHost> pairWithUri(String rawUri, {String? overrideUrl}) async {
    _identity ??= await _store.loadOrCreateIdentity();
    final ticket = await PairingUriCodec.parse(rawUri);

    _cancelReconnect();
    await _disposeConnection();

    _manualDisconnect = false;
    _connectionStatus = ConnectionStatus.handshaking;
    _connectionError = null;
    notifyListeners();

    final conn = ConduitConnection(connector: connector);
    try {
      final result = await conn.connectAndPair(
        ticket: ticket,
        identity: _identity!,
        overrideUrl: overrideUrl,
      );

      final host = PairedHost(
        hostId: ticket.hostId,
        displayName: result.hostInfo.displayName.isNotEmpty
            ? result.hostInfo.displayName
            : (ticket.hostDisplayName.isNotEmpty
                ? ticket.hostDisplayName
                : 'Conduit Host'),
        hostEd25519Pub: Uint8List.fromList(ticket.hostEd25519Pub),
        endpoints: result.hostInfo.endpoints.isNotEmpty
            ? List<HostEndpoint>.from(result.hostInfo.endpoints)
            : List<HostEndpoint>.from(ticket.endpoints),
        pairedAtMs: DateTime.now().millisecondsSinceEpoch,
        preferredUrl: overrideUrl?.trim().isNotEmpty == true
            ? PairedHost.normalizeWsUrl(overrideUrl!)
            : result.connectedUrl,
        os: result.hostInfo.os,
        arch: result.hostInfo.arch,
        gatewayVersion: result.hostInfo.gatewayVersion,
      );

      await _store.savePairedHost(host);
      await _store.saveActiveHostId(host.hostId);
      _pairedHosts = await _store.loadPairedHosts();
      _activeHost = host;
      _hostInfo = result.hostInfo;
      _connectedUrl = result.connectedUrl;
      _connection = conn;
      _bindConnectionStreams(conn);

      _connectionStatus = ConnectionStatus.connected;
      _connectionError = null;
      _reconnectAttempt = 0;
      _hasSeededSessionSnapshot = false;
      _ensureListPollTimer();
      notifyListeners();

      await refreshSessions();
      _hasSeededSessionSnapshot = true;
      return host;
    } catch (e) {
      await conn.dispose();
      _connectionStatus = ConnectionStatus.error;
      _connectionError = _friendlyError(e);
      notifyListeners();
      rethrow;
    }
  }

  /// Discovers Conduit Gateways on the local network via UDP 18421.
  Future<List<DiscoveredHost>> discoverLanHosts({
    Duration timeout = const Duration(milliseconds: 1600),
  }) async {
    if (_isDiscoveringHosts) return _discoveredHosts;
    _isDiscoveringHosts = true;
    notifyListeners();
    try {
      final found = await _lanDiscoverer(timeout: timeout);
      _discoveredHosts = found;
      return _discoveredHosts;
    } catch (_) {
      return _discoveredHosts;
    } finally {
      _isDiscoveringHosts = false;
      notifyListeners();
    }
  }

  /// Pairs with a LAN-discovered gateway using a 6-digit one-time PIN,
  /// verifies the host Ed25519 identity/fingerprint, persists the host,
  /// and immediately establishes the standard E2EE WebSocket connection.
  Future<PairedHost> pairWithPin({
    required DiscoveredHost target,
    required String pin,
  }) async {
    _identity ??= await _store.loadOrCreateIdentity();
    final cleanPin = pin.replaceAll(RegExp(r'[\s\-]'), '').trim();
    if (!RegExp(r'^\d{6}$').hasMatch(cleanPin)) {
      throw StateError('请输入 6 位数字配对码');
    }

    final client = _httpClientFactory();
    client.connectionTimeout = const Duration(seconds: 8);
    Map<String, dynamic> body;
    try {
      final req = await client.postUrl(Uri.parse(target.pinPairHttpUrl));
      req.headers.contentType = ContentType.json;
      req.write(jsonEncode({
        'pin': cleanPin,
        'device_id': _identity!.deviceId,
        'device_name': _identity!.deviceName,
        'platform': _identity!.platform,
        'device_ed25519_pub_b64': base64Encode(_identity!.publicKeyBytes),
      }));
      final resp = await req.close().timeout(const Duration(seconds: 10));
      final rawText = await resp.transform(utf8.decoder).join();
      if (resp.statusCode != 200) {
        final trimmed = rawText.trim();
        if (trimmed.contains('invalidated after 3')) {
          throw StateError('PIN 连续输错 3 次已作废，请在桌面端重新生成');
        }
        if (trimmed.contains('invalid PIN')) {
          throw StateError('配对码错误，请核对后重试');
        }
        if (trimmed.contains('expired') || trimmed.contains('no active')) {
          throw StateError('桌面端配对码已过期或未开启，请运行 conduit pair --pin');
        }
        throw StateError(
          trimmed.isNotEmpty ? trimmed : 'PIN 配对失败 (HTTP ${resp.statusCode})',
        );
      }
      final decoded = jsonDecode(rawText);
      if (decoded is! Map<String, dynamic>) {
        throw StateError('配对响应格式异常');
      }
      body = decoded;
    } finally {
      client.close(force: true);
    }

    final hostId = (body['host_id'] as String? ?? '').trim();
    final hostName = (body['host_name'] as String? ?? '').trim();
    final pubB64 = (body['host_ed25519_pub_b64'] as String? ?? '').trim();
    if (hostId.isEmpty || pubB64.isEmpty) {
      throw StateError('配对响应缺少主机公钥信息');
    }

    final pubBytes = Uint8List.fromList(base64Decode(pubB64));
    final derivedHostId = await ConduitCrypto.deriveEntityId(pubBytes);
    if (derivedHostId != hostId) {
      throw StateError('主机公钥与 Host ID 校验失败');
    }
    if (target.ed25519Fingerprint.isNotEmpty) {
      final fp = derivedHostId.substring(0, 16);
      if (fp != target.ed25519Fingerprint.toLowerCase()) {
        throw StateError('主机 Ed25519 指纹不匹配，已中止配对');
      }
    }

    final rawEndpoints = body['endpoints'] as List<dynamic>? ?? const [];
    final endpoints = <HostEndpoint>[];
    for (final item in rawEndpoints) {
      if (item is Map<String, dynamic>) {
        endpoints.add(HostEndpoint(
          kind: EndpointKind.valueOf((item['kind'] as num?)?.toInt() ?? 0) ??
              EndpointKind.ENDPOINT_KIND_LAN,
          url: item['url'] as String? ?? '',
          priority: (item['priority'] as num?)?.toInt() ?? 10,
        ));
      }
    }
    if (!endpoints.any((e) => e.url == target.wsUrl)) {
      endpoints.insert(
        0,
        HostEndpoint(
          kind: EndpointKind.ENDPOINT_KIND_LAN,
          url: target.wsUrl,
          priority: 5,
        ),
      );
    }

    final host = PairedHost(
      hostId: hostId,
      displayName: hostName.isNotEmpty ? hostName : target.displayName,
      hostEd25519Pub: pubBytes,
      endpoints: endpoints,
      pairedAtMs: DateTime.now().millisecondsSinceEpoch,
      preferredUrl: target.wsUrl,
    );

    await _store.savePairedHost(host);
    await _store.saveActiveHostId(host.hostId);
    _pairedHosts = await _store.loadPairedHosts();
    _activeHost = host;
    notifyListeners();

    await connectToHost(host, overrideUrl: target.wsUrl);
    if (!isConnected) {
      throw StateError(_connectionError ?? '配对成功但建立 E2EE 连接失败');
    }
    return _activeHost ?? host;
  }

  /// Pairs directly with a host by IP/port and 6-digit PIN (e.g. from a 10-char
  /// short code or `IP PIN` input). Performs a 150ms unicast UDP pre-probe to
  /// fetch the host fingerprint when reachable, gracefully falling back to
  /// HTTP TOFU + pinned Ed25519 E2EE handshake if UDP is blocked.
  Future<PairedHost> pairWithManualIpAndPin({
    required String ip,
    int port = 18420,
    required String pin,
  }) async {
    DiscoveredHost? probed;
    try {
      probed = await _hostProber(
        ip,
        timeout: const Duration(milliseconds: 150),
        port: LanDiscoveryClient.defaultPort,
      );
    } catch (_) {
      probed = null;
    }

    final target = DiscoveredHost(
      version: probed?.version ?? 1,
      hostId: probed?.hostId ?? '',
      displayName: probed?.displayName ?? ip,
      wsPort: port,
      lanIp: ip,
      ed25519Fingerprint: probed?.ed25519Fingerprint ?? '',
      pairingActive: true,
      seenAt: DateTime.now(),
    );
    return pairWithPin(target: target, pin: pin);
  }

  /// Extracts the first private/CGNAT IPv4 host from a [PairedHost]'s URLs.
  static String? extractLastPrivateIp(PairedHost host) {
    for (final rawUrl in host.candidateUrls()) {
      final uri = Uri.tryParse(rawUrl);
      final h = uri?.host ?? '';
      if (isPrivateOrCgnatIpv4(h)) return h;
    }
    return null;
  }

  /// Connects to an already-paired [host] via `ClientHello` / `ServerHello`.
  /// When [overrideUrl] is omitted and Tier 1 (direct) fails, runs silent
  /// 3-tier DHCP IP self-healing:
  /// - Tier 2: same-subnet UDP 18421 broadcast (500ms)
  /// - Tier 3: rate-limited batched unicast scan of last known private `/24`
  ///   (Early Stop + 60s cooldown on background retries)
  /// Handshake always strictly verifies the pinned Ed25519 host key.
  Future<void> connectToHost(
    PairedHost host, {
    String? overrideUrl,
    bool allowImmediateTier3 = true,
  }) async {
    _identity ??= await _store.loadOrCreateIdentity();
    _cancelReconnect();
    await _disposeConnection();

    _manualDisconnect = false;
    _activeHost = host;
    await _store.saveActiveHostId(host.hostId);
    _connectionStatus = ConnectionStatus.connecting;
    _connectionError = null;
    notifyListeners();

    ConduitConnection conn = ConduitConnection(connector: connector);
    try {
      HandshakeResult result;
      String? effectiveOverride = overrideUrl;
      try {
        result = await conn.connectPaired(
          host: host,
          identity: _identity!,
          overrideUrl: effectiveOverride,
        );
      } catch (_) {
        if (effectiveOverride != null && effectiveOverride.trim().isNotEmpty) {
          rethrow;
        }
        final existingUrls = host.candidateUrls();
        // Tier 2: same-subnet UDP 18421 broadcast (500ms)
        DiscoveredHost? match;
        final beacons = await _lanDiscoverer(
          timeout: const Duration(milliseconds: 500),
        );
        for (final b in beacons) {
          if (b.hostId == host.hostId &&
              b.lanIp.isNotEmpty &&
              b.wsPort > 0 &&
              !existingUrls.contains(b.wsUrl)) {
            match = b;
            break;
          }
        }

        // Tier 3: rate-limited batched unicast scan of last known private /24
        if (match == null) {
          final lastPrivateIp = extractLastPrivateIp(host);
          final lastScan = _lastTier3ScanAt[host.hostId];
          final cooldownElapsed = lastScan == null ||
              DateTime.now().difference(lastScan) >= _tier3Cooldown;
          if (lastPrivateIp != null &&
              (allowImmediateTier3 || cooldownElapsed)) {
            _lastTier3ScanAt[host.hostId] = DateTime.now();
            final fp = host.hostId.length >= 16
                ? host.hostId.substring(0, 16)
                : '';
            final found = await _subnet24Discoverer(
              lastKnownIp: lastPrivateIp,
              targetHostId: host.hostId,
              expectedFingerprint: fp,
              port: LanDiscoveryClient.defaultPort,
            );
            if (found != null &&
                found.lanIp.isNotEmpty &&
                found.wsPort > 0 &&
                !existingUrls.contains(found.wsUrl)) {
              match = found;
            }
          }
        }

        if (match == null) {
          rethrow;
        }
        await conn.dispose();
        conn = ConduitConnection(connector: connector);
        effectiveOverride = match.wsUrl;
        result = await conn.connectPaired(
          host: host,
          identity: _identity!,
          overrideUrl: effectiveOverride,
        );
      }

      final updatedHost = host.copyWith(
        displayName: result.hostInfo.displayName.isNotEmpty
            ? result.hostInfo.displayName
            : host.displayName,
        endpoints: result.hostInfo.endpoints.isNotEmpty
            ? List<HostEndpoint>.from(result.hostInfo.endpoints)
            : host.endpoints,
        preferredUrl: effectiveOverride?.trim().isNotEmpty == true
            ? PairedHost.normalizeWsUrl(effectiveOverride!)
            : result.connectedUrl,
        os: result.hostInfo.os.isNotEmpty ? result.hostInfo.os : host.os,
        arch: result.hostInfo.arch.isNotEmpty ? result.hostInfo.arch : host.arch,
        gatewayVersion: result.hostInfo.gatewayVersion.isNotEmpty
            ? result.hostInfo.gatewayVersion
            : host.gatewayVersion,
      );
      await _store.savePairedHost(updatedHost);
      _pairedHosts = await _store.loadPairedHosts();
      _activeHost = updatedHost;
      _hostInfo = result.hostInfo;
      _connectedUrl = result.connectedUrl;
      _connection = conn;
      _bindConnectionStreams(conn);

      _connectionStatus = ConnectionStatus.connected;
      _connectionError = null;
      _reconnectAttempt = 0;
      _hasSeededSessionSnapshot = false;
      _ensureListPollTimer();
      notifyListeners();

      await refreshSessions();
      _hasSeededSessionSnapshot = true;
      // Losslessly re-attach any currently open sessions using after_seq.
      for (final sid in List<String>.from(_attachedSessionIds)) {
        unawaited(_reattachSession(sid));
      }
    } catch (e) {
      await conn.dispose();
      _connectionStatus = ConnectionStatus.error;
      _connectionError = _friendlyError(e);
      notifyListeners();
      _scheduleReconnect();
    }
  }

  /// Updates a paired host's preferred WebSocket URL (e.g. `127.0.0.1:18420` for adb reverse).
  Future<void> updateHostPreferredUrl(String hostId, String url) async {
    final idx = _pairedHosts.indexWhere((h) => h.hostId == hostId);
    if (idx < 0) return;
    final updated = _pairedHosts[idx].copyWith(
      preferredUrl: PairedHost.normalizeWsUrl(url),
    );
    await _store.savePairedHost(updated);
    _pairedHosts = await _store.loadPairedHosts();
    if (_activeHost?.hostId == hostId) {
      _activeHost = updated;
    }
    notifyListeners();
  }

  Future<void> removeHost(String hostId) async {
    if (_activeHost?.hostId == hostId) {
      await disconnect();
      _activeHost = null;
      _hostInfo = null;
      _sessionsById.clear();
      _metadataBySessionId.clear();
      _timelines.clear();
      _attachedSessionIds.clear();
      _attachRefCounts.clear();
      _queuedBySession.clear();
      _queuePausedBySession.clear();
      _queueVersionBySession.clear();
      _fallbackRunStartedAtMs.clear();
    }
    await _store.removePairedHost(hostId);
    _pairedHosts = await _store.loadPairedHosts();
    notifyListeners();
  }

  Future<void> disconnect() async {
    _manualDisconnect = true;
    _cancelReconnect();
    _stopListPollTimer();
    await _disposeConnection();
    _connectionStatus = ConnectionStatus.disconnected;
    _connectionError = null;
    notifyListeners();
  }

  /// Syncs app foreground/background state to pause/resume 5s list polling.
  void setAppInForeground(bool inForeground) {
    if (_appInForeground == inForeground) return;
    _appInForeground = inForeground;
    if (inForeground) {
      _ensureListPollTimer();
    } else {
      _stopListPollTimer();
    }
  }

  /// Called on `AppLifecycleState.resumed`: probes liveness immediately (2s timeout)
  /// and reconnects with `after_seq` if the socket went stale in background.
  Future<void> onAppResumed() async {
    setAppInForeground(true);
    if (_manualDisconnect || _activeHost == null) return;
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      await connectToHost(_activeHost!);
      return;
    }
    final alive = await conn.probeLiveness(timeout: const Duration(seconds: 2));
    if (!alive && !_manualDisconnect && _activeHost != null) {
      await connectToHost(_activeHost!);
    } else if (alive && _attachedSessionIds.isEmpty) {
      unawaited(refreshSessions(silent: true));
    }
  }

  /// Queries sessions from the connected gateway.
  /// When [silent] is true, suppresses the top loading bar to avoid visual flicker.
  Future<void> refreshSessions({
    bool? includeArchived,
    bool silent = false,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    if (silent && (_isLoadingSessions || _isSilentRefreshing)) return;

    final fetchArchived = includeArchived ?? _showArchivedSessions;
    if (silent) {
      _isSilentRefreshing = true;
    } else {
      _isLoadingSessions = true;
      notifyListeners();
    }
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          listSessions: ListSessionsRequest(
            includeArchived: fetchArchived,
            pageSize: 100,
          ),
        ),
        timeout: const Duration(seconds: 10),
      );
      if (res.ok && res.hasListSessions()) {
        _sessionsById.clear();
        _metadataBySessionId.clear();
        for (final s in res.listSessions.sessions) {
          _cacheSession(s);
          _timelines[s.sessionId]?.updateSessionMeta(s);
        }
        notifyListeners();
      }
    } catch (e) {
      if (!silent) {
        _connectionError = _friendlyError(e);
      }
    } finally {
      if (silent) {
        _isSilentRefreshing = false;
      } else {
        _isLoadingSessions = false;
        notifyListeners();
      }
    }
  }

  /// Partially updates session properties (`title`, `pinned`, `archived`) via
  /// generic `conduit.session.v1 / update`.
  Future<Session> updateSession(
    String sessionId, {
    String? title,
    bool? pinned,
    bool? archived,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final patch = <String, dynamic>{};
    if (title != null) patch['title'] = title;
    if (pinned != null) patch['pinned'] = pinned;
    if (archived != null) patch['archived'] = archived;

    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.session.v1',
          method: 'update',
          payloadJson: jsonEncode(patch),
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '更新会话失败',
      );
    }

    final payload =
        jsonDecode(res.invokeExtension.payloadJson) as Map<String, dynamic>;
    final b64 = payload['session_pb_b64'] as String? ?? '';
    if (b64.isEmpty) {
      throw StateError('网关未返回更新后的会话数据');
    }
    final updated = Session.fromBuffer(base64Decode(b64));
    _cacheSession(updated);
    _timelines[updated.sessionId]?.updateSessionMeta(updated);
    notifyListeners();
    return updated;
  }

  /// Deletes a session via generic `conduit.session.v1 / delete` and purges
  /// local caches. Returns `true` if deleted remotely as well.
  Future<bool> deleteSession(
    String sessionId, {
    bool localOnly = false,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.session.v1',
          method: 'delete',
          payloadJson: jsonEncode({'local_only': localOnly}),
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '删除会话失败',
      );
    }

    final payload =
        jsonDecode(res.invokeExtension.payloadJson) as Map<String, dynamic>;
    final remoteDeleted = payload['remote_deleted'] == true;
    _sessionsById.remove(sessionId);
    _metadataBySessionId.remove(sessionId);
    _timelines.remove(sessionId);
    _attachedSessionIds.remove(sessionId);
    _attachRefCounts.remove(sessionId);
    notifyListeners();
    return remoteDeleted;
  }

  /// Fetches (or validates via ETag revision) the unified [ControlCatalog] for
  /// an agent or specific session.
  Future<ControlCatalog?> getControlCatalog(
    String agentId, {
    String sessionId = '',
    String workspaceRoot = '',
    bool forceRefresh = false,
  }) async {
    final cacheKey = _catalogCacheKey(
      agentId,
      sessionId: sessionId,
      workspaceRoot: workspaceRoot,
    );
    final existing = _controlCatalogCache[cacheKey];
    final conn = _connection;
    if (conn == null || !conn.isConnected) return existing;

    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          getControlCatalog: GetControlCatalogRequest(
            agentId: agentId,
            sessionId: sessionId,
            workspaceRoot: workspaceRoot,
            knownRevision: forceRefresh ? '' : (existing?.revision ?? ''),
            forceRefresh: forceRefresh,
          ),
        ),
        timeout: const Duration(seconds: 8),
      );
      if (res.ok && res.hasGetControlCatalog()) {
        final catalog = res.getControlCatalog.catalog;
        if (catalog.notModified && existing != null) {
          return existing;
        }
        final copy = catalog.deepCopy();
        _controlCatalogCache[cacheKey] = copy;
        notifyListeners();
        return copy;
      }
    } catch (_) {
      // Return cached catalog gracefully on transient error.
    }
    return existing;
  }

  /// Updates session model/effort and/or permission/sandbox settings via
  /// `UpdateSessionConfig`.
  Future<UpdateSessionConfigResponse> updateSessionConfig(
    String sessionId, {
    ModelSelection? model,
    List<SettingValue>? settings,
    bool confirmed = false,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final current = _sessionsById[sessionId] ?? _timelines[sessionId]?.session;
    final req = UpdateSessionConfigRequest(
      sessionId: sessionId,
      expectedControlRevision: current?.controlRevision ?? '',
      confirmed: confirmed,
    );
    if (model != null) {
      req.model = model.deepCopy();
    }
    if (settings != null && settings.isNotEmpty) {
      req.settings.addAll(settings.map((e) => e.deepCopy()));
    }

    final res = await conn.sendCommand(
      Command(cmdId: _uuid.v4(), updateSessionConfig: req),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasUpdateSessionConfig()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '更新配置失败',
      );
    }

    final body = res.updateSessionConfig;
    if (body.hasSession()) {
      _cacheSession(body.session);
      _timelines[sessionId]?.updateSessionMeta(body.session);
    } else if (_sessionsById.containsKey(sessionId)) {
      final s = _sessionsById[sessionId]!;
      if (body.hasActiveModel()) {
        s.activeModel = body.activeModel.deepCopy();
        if (body.activeModel.displayLabel.isNotEmpty) {
          s.modelName = body.activeModel.displayLabel;
        }
      }
      if (body.activeSettings.isNotEmpty) {
        s.activeSettings
          ..clear()
          ..addAll(body.activeSettings.map((e) => e.deepCopy()));
      }
      if (body.controlRevision.isNotEmpty) {
        s.controlRevision = body.controlRevision;
      }
      _timelines[sessionId]?.updateSessionMeta(s);
    }
    notifyListeners();
    return body;
  }

  /// Executes a `CONTROL_ACTION` slash command via `ExecuteSlashCommand`.
  Future<ExecuteSlashCommandResponse> executeSlashCommand(
    String sessionId,
    String commandName, {
    String arguments = '',
    bool confirmed = false,
    String optionsJson = '',
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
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
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasExecuteSlashCommand()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '执行命令失败',
      );
    }
    final body = res.executeSlashCommand;
    if (body.hasUpdatedSession()) {
      _cacheSession(body.updatedSession);
      _timelines[body.updatedSession.sessionId]
          ?.updateSessionMeta(body.updatedSession);
    }
    if (body.hasCreatedSession()) {
      _cacheSession(body.createdSession);
    }
    notifyListeners();
    return body;
  }

  /// Creates a new managed session on the selected agent adapter.
  Future<Session> createSession({
    required String agentId,
    String title = '',
    String workspaceRoot = '',
    String initialPrompt = '',
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final req = CreateSessionRequest(
      agentId: agentId,
      title: title,
      workspaceRoot: workspaceRoot,
      initialPrompt: initialPrompt,
    );
    if (modelOverride != null) {
      req.modelOverride = modelOverride.deepCopy();
    }
    if (settingOverrides != null && settingOverrides.isNotEmpty) {
      req.settingOverrides.addAll(settingOverrides.map((e) => e.deepCopy()));
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        createSession: req,
      ),
    );
    if (!res.ok || !res.hasCreateSession()) {
      throw StateError(
        res.hasError() ? res.error.message : '创建会话失败',
      );
    }
    final created = res.createSession.session.deepCopy();
    _cacheSession(created);
    notifyListeners();
    return created;
  }

  /// Ref-counted attach to [sessionId] starting strictly after persisted `last_acked_seq`.
  Future<void> attachSession(
    String sessionId, {
    bool preferSnapshot = false,
  }) async {
    final nextCount = (_attachRefCounts[sessionId] ?? 0) + 1;
    _attachRefCounts[sessionId] = nextCount;
    _attachedSessionIds.add(sessionId);

    if (nextCount > 1 && !preferSnapshot) {
      return;
    }

    final timeline = timelineFor(sessionId);

    // Load persisted cursor if we haven't loaded any events into memory yet.
    if (timeline.lastAckedSeq == Int64.ZERO && _activeHost != null) {
      final savedSeq =
          await _store.loadLastAckedSeq(_activeHost!.hostId, sessionId);
      if (savedSeq > Int64.ZERO && timeline.liveItems.isEmpty) {
        // Cold start: request a compacted snapshot so full hot timeline is hydrated.
        preferSnapshot = true;
      }
    }

    await _reattachSession(sessionId, preferSnapshot: preferSnapshot);
  }

  Future<void> _reattachSession(
    String sessionId, {
    bool preferSnapshot = false,
    bool retried = false,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;

    final timeline = timelineFor(sessionId);
    timeline.setReplaying(true);
    notifyListeners();

    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          attachSession: AttachSessionRequest(
            sessionId: sessionId,
            afterSeq: preferSnapshot ? Int64.ZERO : timeline.lastAckedSeq,
            preferSnapshot: preferSnapshot,
            maxReplayEvents: 500,
          ),
        ),
      );
      if (res.ok && res.hasAttachSession()) {
        final attach = res.attachSession;
        if (attach.hasSession()) {
          _cacheSession(attach.session);
          timeline.updateSessionMeta(attach.session);
        }

        // P0-2: Gateway DB was reset or rehydrated with smaller headSeq.
        if (!attach.willSendSnapshot &&
            attach.headSeq < timeline.lastAckedSeq &&
            !retried) {
          timeline.resetForResync();
          _persistSeq(sessionId, Int64.ZERO);
          await _reattachSession(
            sessionId,
            preferSnapshot: true,
            retried: true,
          );
          return;
        }

        if (!attach.willSendSnapshot &&
            attach.replayFromSeq > attach.replayToSeq) {
          timeline.markReplayComplete(attach.headSeq);
        }
      } else {
        timeline.setReplaying(false);
      }
    } catch (_) {
      timeline.setReplaying(false);
    }
    notifyListeners();
  }

  /// Ref-counted detach: only sends `DetachSession` when the last listener leaves.
  Future<void> detachSession(String sessionId) async {
    final current = _attachRefCounts[sessionId] ?? 0;
    if (current <= 1) {
      _attachRefCounts.remove(sessionId);
      _attachedSessionIds.remove(sessionId);
    } else {
      _attachRefCounts[sessionId] = current - 1;
      return;
    }

    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    try {
      await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          detachSession: DetachSessionRequest(sessionId: sessionId),
        ),
      );
    } catch (_) {}

    // Returning to the sessions list: immediately sync fresh RUNNING/IDLE states.
    if (_attachedSessionIds.isEmpty && isConnected && _appInForeground) {
      unawaited(refreshSessions(silent: true));
    }
  }

  /// Loads an older page of history via generic `conduit.history.v1 / fetch_older`.
  /// Enforces a per-session lock and 250ms cooldown; never mutates `lastAckedSeq`.
  Future<bool> fetchOlderHistory(
    String sessionId, {
    int limit = 40,
    bool bypassCooldown = false,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return false;

    final timeline = timelineFor(sessionId);
    if (!timeline.supportsHistoryPagination ||
        !timeline.hasOlderHistory ||
        timeline.oldestCursor.isEmpty) {
      return false;
    }
    if (_fetchingOlderSessions.contains(sessionId)) return false;

    final now = DateTime.now();
    final lastAt = _lastOlderFetchAt[sessionId];
    if (!bypassCooldown &&
        lastAt != null &&
        now.difference(lastAt) < const Duration(milliseconds: 250)) {
      return false;
    }

    _fetchingOlderSessions.add(sessionId);
    timeline.setLoadingOlder(true);
    notifyListeners();

    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          invokeExtension: InvokeExtensionRequest(
            sessionId: sessionId,
            namespace: SessionTimelineState.historyExtensionNamespace,
            method: 'fetch_older',
            payloadJson: jsonEncode({
              'before_cursor': timeline.oldestCursor,
              'limit': limit,
            }),
          ),
        ),
      );

      if (!res.ok || !res.hasInvokeExtension()) {
        final msg = res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '加载更早历史失败';
        timeline.setOlderLoadError(msg);
        return false;
      }

      final payload =
          jsonDecode(res.invokeExtension.payloadJson) as Map<String, dynamic>;
      final rawItems = payload['items_pb_b64'] as List<dynamic>? ?? const [];
      final decodedItems = <Item>[];
      for (final entry in rawItems) {
        if (entry is String && entry.isNotEmpty) {
          decodedItems.add(Item.fromBuffer(base64Decode(entry)));
        }
      }
      final hasMore = payload['has_more'] == true;
      final nextCursor = payload['next_cursor'] as String? ?? '';

      timeline.prependOlderItems(
        decodedItems,
        hasMore: hasMore,
        nextCursor: nextCursor,
      );
      return true;
    } catch (e) {
      timeline.setOlderLoadError(_friendlyError(e));
      return false;
    } finally {
      _lastOlderFetchAt[sessionId] = DateTime.now();
      _fetchingOlderSessions.remove(sessionId);
      notifyListeners();
    }
  }

  static const int _uploadChunkSize = 256 * 1024;

  /// Uploads an in-memory attachment in 256 KiB E2EE chunks (`UploadBlobChunk` tag 23)
  /// and returns the gateway-assigned `blob_id` (no 20 MiB hard cap).
  Future<String> uploadBlob({
    required String sessionId,
    required String filename,
    required String mimeType,
    required Uint8List bytes,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    if (bytes.isEmpty) {
      throw StateError('附件内容为空');
    }

    final uploadId = _uuid.v4();
    final total = bytes.length;
    var offset = 0;
    String blobId = '';

    while (offset < total) {
      final end = min(offset + _uploadChunkSize, total);
      final isLast = end >= total;
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          uploadBlobChunk: UploadBlobChunkRequest(
            uploadId: uploadId,
            sessionId: sessionId,
            filename: filename,
            mimeType: mimeType,
            totalSizeBytes: Int64(total),
            offset: Int64(offset),
            data: bytes.sublist(offset, end),
            isLast: isLast,
          ),
        ),
        timeout: const Duration(seconds: 20),
      );
      if (!res.ok || !res.hasUploadBlobChunk()) {
        throw StateError(res.hasError() ? res.error.message : '上传附件失败');
      }
      if (isLast) {
        blobId = res.uploadBlobChunk.blobId;
      }
      offset = end;
    }

    if (blobId.isEmpty) {
      throw StateError('附件上传未返回有效标识');
    }
    return blobId;
  }

  /// Streams a local file from disk in 256 KiB E2EE chunks (`UploadBlobChunk` tag 23)
  /// without loading the entire file into RAM (supports arbitrarily large files).
  Future<String> uploadFileStream({
    required String sessionId,
    required String filename,
    required String mimeType,
    required File file,
    void Function(int sentBytes, int totalBytes)? onProgress,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final total = await file.length();
    if (total <= 0) {
      throw StateError('附件内容为空');
    }

    final uploadId = _uuid.v4();
    var offset = 0;
    String blobId = '';
    final raf = await file.open();
    try {
      while (offset < total) {
        final chunkSize = min(_uploadChunkSize, total - offset);
        final chunk = await raf.read(chunkSize);
        if (chunk.isEmpty) break;
        final nextOffset = offset + chunk.length;
        final isLast = nextOffset >= total;
        final res = await conn.sendCommand(
          Command(
            cmdId: _uuid.v4(),
            uploadBlobChunk: UploadBlobChunkRequest(
              uploadId: uploadId,
              sessionId: sessionId,
              filename: filename,
              mimeType: mimeType,
              totalSizeBytes: Int64(total),
              offset: Int64(offset),
              data: chunk,
              isLast: isLast,
            ),
          ),
          timeout: const Duration(seconds: 30),
        );
        if (!res.ok || !res.hasUploadBlobChunk()) {
          throw StateError(res.hasError() ? res.error.message : '上传附件失败');
        }
        if (isLast) {
          blobId = res.uploadBlobChunk.blobId;
        }
        offset = nextOffset;
        onProgress?.call(offset, total);
      }
    } finally {
      await raf.close();
    }

    if (blobId.isEmpty) {
      throw StateError('附件上传未返回有效标识');
    }
    return blobId;
  }

  /// Prepares safe read-only file access via `InvokeExtension("conduit.file", "prepare")`.
  Future<PreparedFileAccess> prepareFileAccess(
    String sessionId,
    String filePath,
  ) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.file',
          method: 'prepare',
          payloadJson: jsonEncode({'path': filePath}),
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(res.hasError() ? res.error.message : '无法读取目标文件');
    }
    final decoded = jsonDecode(res.invokeExtension.payloadJson);
    if (decoded is! Map<String, dynamic> || decoded['ok'] == false) {
      final err = decoded is Map<String, dynamic>
          ? (decoded['error'] as String? ?? '文件不可访问')
          : '文件响应格式异常';
      throw StateError(err);
    }
    return PreparedFileAccess.fromJson(decoded);
  }

  /// Caches a recently uploaded local [File] by its gateway [blobId] so
  /// pull-to-edit can immediately show the local thumbnail without re-fetching.
  void cacheUploadedBlobFile(String blobId, File file) {
    if (blobId.isEmpty) return;
    _uploadedBlobLocalFiles.remove(blobId);
    _uploadedBlobLocalFiles[blobId] = file;
    while (_uploadedBlobLocalFiles.length > _maxUploadedBlobCacheEntries) {
      _uploadedBlobLocalFiles.remove(_uploadedBlobLocalFiles.keys.first);
    }
  }

  /// Returns a cached local [File] for [blobId] if it still exists on disk.
  File? cachedLocalFileForBlob(String blobId) {
    final f = _uploadedBlobLocalFiles[blobId];
    if (f == null) return null;
    if (!f.existsSync()) {
      _uploadedBlobLocalFiles.remove(blobId);
      return null;
    }
    return f;
  }

  static String _thumbCacheKey(String sessionId, String path, int maxDim) {
    var h = 0x811c9dc5;
    final raw = '$sessionId|$path|$maxDim';
    for (final unit in raw.codeUnits) {
      h ^= unit;
      h = (h * 0x01000193) & 0xFFFFFFFF;
    }
    return '${h.toRadixString(16).padLeft(8, '0')}_${raw.length}';
  }

  void _putThumbMemoryCache(String key, Uint8List bytes) {
    _thumbMemoryCache.remove(key);
    _thumbMemoryCache[key] = bytes;
    while (_thumbMemoryCache.length > _maxThumbMemoryEntries) {
      _thumbMemoryCache.remove(_thumbMemoryCache.keys.first);
    }
  }

  /// Fetches a compact image thumbnail via `InvokeExtension("conduit.file.v1", "thumbnail")`
  /// with bounded in-memory LRU cache (80 entries), temp-dir disk cache, and
  /// in-flight Future deduplication.
  Future<Uint8List?> fetchImageThumbnail(
    String sessionId,
    String filePath, {
    int maxDim = 360,
  }) async {
    final cleanPath = filePath.trim();
    if (cleanPath.isEmpty) return null;
    final cacheKey = _thumbCacheKey(sessionId, cleanPath, maxDim);

    final memHit = _thumbMemoryCache.remove(cacheKey);
    if (memHit != null) {
      _thumbMemoryCache[cacheKey] = memHit;
      return memHit;
    }

    final existingFuture = _thumbInFlight[cacheKey];
    if (existingFuture != null) {
      return existingFuture;
    }

    final future = _fetchImageThumbnailUncached(
      sessionId: sessionId,
      filePath: cleanPath,
      maxDim: maxDim,
      cacheKey: cacheKey,
    );
    _thumbInFlight[cacheKey] = future;
    try {
      return await future;
    } finally {
      _thumbInFlight.remove(cacheKey);
    }
  }

  Future<Uint8List?> _fetchImageThumbnailUncached({
    required String sessionId,
    required String filePath,
    required int maxDim,
    required String cacheKey,
  }) async {
    // 1. Temp-dir disk cache hit
    final diskFile = File(
      '${Directory.systemTemp.path}${Platform.pathSeparator}conduit_thumb_$cacheKey.jpg',
    );
    try {
      if (await diskFile.exists()) {
        final bytes = await diskFile.readAsBytes();
        if (bytes.isNotEmpty) {
          _putThumbMemoryCache(cacheKey, bytes);
          return bytes;
        }
      }
    } catch (_) {}

    // 2. Network RPC via conduit.file.v1 / thumbnail
    final conn = _connection;
    if (conn == null || !conn.isConnected) return null;
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          invokeExtension: InvokeExtensionRequest(
            sessionId: sessionId,
            namespace: 'conduit.file.v1',
            method: 'thumbnail',
            payloadJson: jsonEncode({'path': filePath, 'max_dim': maxDim}),
          ),
        ),
        timeout: const Duration(seconds: 15),
      );
      if (!res.ok || !res.hasInvokeExtension()) return null;
      final decoded = jsonDecode(res.invokeExtension.payloadJson);
      if (decoded is! Map<String, dynamic> || decoded['ok'] == false) {
        return null;
      }

      Uint8List? bytes;
      final b64 = (decoded['thumbnail_b64'] as String? ?? '').trim();
      if (b64.isNotEmpty) {
        bytes = base64Decode(b64);
      } else {
        final blobId = (decoded['blob_id'] as String? ?? '').trim();
        if (blobId.isNotEmpty) {
          final downloaded = await downloadBlobToFile(
            sessionId: sessionId,
            blobId: blobId,
            targetPath: diskFile.path,
          );
          bytes = await downloaded.readAsBytes();
        }
      }
      if (bytes == null || bytes.isEmpty) return null;
      _putThumbMemoryCache(cacheKey, bytes);
      try {
        if (!await diskFile.exists()) {
          await diskFile.writeAsBytes(bytes, flush: false);
        }
      } catch (_) {}
      return bytes;
    } catch (_) {
      return null;
    }
  }

  /// Streams a blob directly to a local file in 256 KiB chunks via `FetchBlob`
  /// without buffering the entire file in memory (zero 20 MiB limit).
  Future<File> downloadBlobToFile({
    required String sessionId,
    required String blobId,
    required String targetPath,
    void Function(int receivedBytes)? onProgress,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final outFile = File(targetPath);
    await outFile.parent.create(recursive: true);
    final sink = outFile.openWrite();
    var offset = Int64.ZERO;
    var received = 0;
    try {
      while (true) {
        final res = await conn.sendCommand(
          Command(
            cmdId: _uuid.v4(),
            fetchBlob: FetchBlobRequest(
              sessionId: sessionId,
              blobId: blobId,
              offset: offset,
              maxBytes: _uploadChunkSize,
            ),
          ),
          timeout: const Duration(seconds: 30),
        );
        if (!res.ok || !res.hasFetchBlob()) {
          throw StateError(res.hasError() ? res.error.message : '下载文件失败');
        }
        final body = res.fetchBlob;
        if (body.data.isNotEmpty) {
          sink.add(body.data);
          received += body.data.length;
          onProgress?.call(received);
        }
        if (body.eof || body.data.isEmpty) break;
        offset = body.nextOffset;
      }
      await sink.flush();
    } catch (_) {
      await sink.close();
      if (await outFile.exists()) {
        try {
          await outFile.delete();
        } catch (_) {}
      }
      rethrow;
    }
    await sink.close();
    return outFile;
  }

  /// Sends a new user prompt turn to [sessionId], optionally applying
  /// `NEXT_TURN` model/setting overrides or E2EE attachment blob IDs.
  Future<void> sendTurn(
    String sessionId,
    String prompt, {
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
    List<String>? attachmentBlobIds,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final trimmed = prompt.trim();
    final blobs = attachmentBlobIds ?? const <String>[];
    if (trimmed.isEmpty && blobs.isEmpty) return;

    final req = SendTurnRequest(
      sessionId: sessionId,
      prompt: trimmed,
    );
    if (blobs.isNotEmpty) {
      req.attachmentBlobIds.addAll(blobs);
    }
    if (modelOverride != null) {
      req.modelOverride = modelOverride.deepCopy();
    }
    if (settingOverrides != null && settingOverrides.isNotEmpty) {
      req.settingOverrides.addAll(settingOverrides.map((e) => e.deepCopy()));
    }

    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        sendTurn: req,
      ),
    );
    if (!res.ok) {
      throw StateError(res.hasError() ? res.error.message : '发送指令失败');
    }
  }

  /// Queries cross-adapter token usage analytics (`GetUsageStats` tag 24).
  Future<UsageStatsReport?> getUsageStats({
    String range = '7d',
    String agentIdFilter = '',
  }) async {
    final key = '$range|$agentIdFilter';
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      return _usageStatsCache[key];
    }
    try {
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
      if (res.ok && res.hasGetUsageStats() && res.getUsageStats.hasReport()) {
        final report = res.getUsageStats.report.deepCopy();
        _usageStatsCache[key] = report;
        notifyListeners();
        return report;
      }
      return _usageStatsCache[key];
    } catch (_) {
      return _usageStatsCache[key];
    }
  }

  /// Lists gateway-persisted queued messages for [sessionId] (`conduit.queue.v1`).
  Future<List<QueuedMessageItem>> listQueuedMessages(String sessionId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      return queuedMessagesFor(sessionId);
    }
    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          invokeExtension: InvokeExtensionRequest(
            sessionId: sessionId,
            namespace: 'conduit.queue.v1',
            method: 'list',
            payloadJson: '{}',
          ),
        ),
        timeout: const Duration(seconds: 8),
      );
      if (res.ok && res.hasInvokeExtension()) {
        _applyQueuePayload(sessionId, res.invokeExtension.payloadJson);
      }
    } catch (_) {
      // Best-effort refresh.
    }
    return queuedMessagesFor(sessionId);
  }

  /// Appends a message to the gateway's persistent queue (`conduit.queue.v1`).
  Future<List<QueuedMessageItem>> enqueueMessage(
    String sessionId,
    String prompt, {
    List<String>? attachmentBlobIds,
    ModelSelection? modelOverride,
    List<SettingValue>? settingOverrides,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final payload = <String, dynamic>{
      'prompt': prompt.trim(),
      if (attachmentBlobIds != null && attachmentBlobIds.isNotEmpty)
        'attachment_blob_ids': attachmentBlobIds,
      if (modelOverride != null)
        'model_override_pb_b64': base64Encode(modelOverride.writeToBuffer()),
      if (settingOverrides != null && settingOverrides.isNotEmpty)
        'setting_overrides_pb_b64': settingOverrides
            .map((e) => base64Encode(e.writeToBuffer()))
            .toList(),
    };
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.queue.v1',
          method: 'enqueue',
          payloadJson: jsonEncode(payload),
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(res.hasError() ? res.error.message : '加入队列失败');
    }
    _applyQueuePayload(sessionId, res.invokeExtension.payloadJson);
    return queuedMessagesFor(sessionId);
  }

  /// Removes one queued message by [queueId].
  Future<void> removeQueuedMessage(String sessionId, String queueId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.queue.v1',
          method: 'remove',
          payloadJson: jsonEncode({'queue_id': queueId}),
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (res.ok && res.hasInvokeExtension()) {
      _applyQueuePayload(sessionId, res.invokeExtension.payloadJson);
    }
  }

  /// Immediately dispatches a queued message (head by default, or specific [queueId]).
  Future<void> flushQueuedMessageNow(
    String sessionId, {
    String? queueId,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.queue.v1',
          method: 'flush_now',
          payloadJson: jsonEncode({
            if (queueId != null && queueId.isNotEmpty) 'queue_id': queueId,
          }),
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok) {
      throw StateError(res.hasError() ? res.error.message : '立即发送失败');
    }
    if (res.hasInvokeExtension()) {
      _applyQueuePayload(sessionId, res.invokeExtension.payloadJson);
    }
  }

  /// Resumes a paused session queue.
  Future<void> resumeQueue(String sessionId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          sessionId: sessionId,
          namespace: 'conduit.queue.v1',
          method: 'resume',
          payloadJson: '{}',
        ),
      ),
      timeout: const Duration(seconds: 8),
    );
    if (res.ok && res.hasInvokeExtension()) {
      _applyQueuePayload(sessionId, res.invokeExtension.payloadJson);
    }
  }

  @visibleForTesting
  void applyQueuePayloadForTest(String sessionId, String payloadJson) =>
      _applyQueuePayload(sessionId, payloadJson);

  void _applyQueuePayload(String sessionId, String payloadJson) {
    if (payloadJson.trim().isEmpty) return;
    try {
      final decoded = jsonDecode(payloadJson);
      if (decoded is! Map<String, dynamic>) return;
      final rawVersion = decoded['queue_version'];
      if (rawVersion is num) {
        final nextVersion = rawVersion.toInt();
        final currentVersion = _queueVersionBySession[sessionId] ?? 0;
        if (nextVersion < currentVersion) {
          return;
        }
        if (nextVersion > currentVersion) {
          _queueVersionBySession[sessionId] = nextVersion;
        }
      }
      if (decoded.containsKey('paused')) {
        _queuePausedBySession[sessionId] = decoded['paused'] == true;
      }
      final rawItems = decoded['items'] as List<dynamic>?;
      if (rawItems != null) {
        _queuedBySession[sessionId] = rawItems
            .whereType<Map<String, dynamic>>()
            .map(QueuedMessageItem.fromJson)
            .toList();
      }
      notifyListeners();
    } catch (_) {
      // Ignore malformed extension JSON.
    }
  }

  /// Lists automations / scheduled jobs via generic `conduit.automations.v1`.
  Future<List<AutomationItem>> listAutomations() async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          namespace: 'conduit.automations.v1',
          method: 'list',
          payloadJson: '{}',
        ),
      ),
      timeout: const Duration(seconds: 10),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '获取自动化任务失败',
      );
    }
    final decoded = jsonDecode(res.invokeExtension.payloadJson);
    if (decoded is! Map<String, dynamic>) return const [];
    final raw = decoded['items'] as List<dynamic>? ?? const [];
    return raw
        .whereType<Map<String, dynamic>>()
        .map(AutomationItem.fromJson)
        .toList();
  }

  /// Triggers an immediate one-off run for a schedule automation via
  /// `conduit.automations.v1 / run_now`. Returns the created `session_id`.
  Future<String> runAutomationNow(String automationId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final res = await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        invokeExtension: InvokeExtensionRequest(
          namespace: 'conduit.automations.v1',
          method: 'run_now',
          payloadJson: jsonEncode({'id': automationId}),
        ),
      ),
      timeout: const Duration(seconds: 15),
    );
    if (!res.ok || !res.hasInvokeExtension()) {
      throw StateError(
        res.hasError() && res.error.message.isNotEmpty
            ? res.error.message
            : '触发自动化任务失败',
      );
    }
    final decoded = jsonDecode(res.invokeExtension.payloadJson);
    if (decoded is Map<String, dynamic>) {
      return (decoded['session_id'] as String? ?? '').trim();
    }
    return '';
  }

  /// Builds a compact (<1.8KB) snapshot for the Android native Home Screen Widgets.
  Map<String, dynamic> buildHomeWidgetSnapshot() {
    final host = _activeHost;
    if (host == null) {
      return {
        'paired': false,
        'host_name': 'Conduit',
        'connected': false,
        'status_label': '未配对',
        'quota_line': '',
        'running_count': 0,
        'waiting_approval_count': 0,
        'sessions': const <Map<String, dynamic>>[],
      };
    }

    // Optional single-line official quota (only when hasOfficialQuota == true)
    var quotaLine = '';
    for (final cat in _controlCatalogCache.values) {
      final official = cat.quotaWindows
          .where(
            (w) =>
                w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                w.hasOfficialQuota,
          )
          .toList();
      if (official.isNotEmpty) {
        quotaLine = official.take(2).map((w) {
          final rem = w.remainingPercent.clamp(0.0, 100.0).toStringAsFixed(0);
          return '${w.label.isNotEmpty ? w.label : w.windowId} 剩 $rem%';
        }).join('  │  ');
        break;
      }
    }

    var runningCount = 0;
    var waitingApprovalCount = 0;
    for (final s in sortedSessions) {
      if (s.pendingApprovalCount > 0 ||
          s.status == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        waitingApprovalCount++;
      } else if (s.status == SessionStatus.SESSION_STATUS_RUNNING) {
        runningCount++;
      }
    }

    final topSessions = sortedSessions.take(5).map((s) {
      String statusKey = 'idle';
      String badge = '';
      if (s.pendingApprovalCount > 0 ||
          s.status == SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
        statusKey = 'waiting_approval';
        badge = '待审批';
      } else if (s.status == SessionStatus.SESSION_STATUS_RUNNING) {
        statusKey = 'running';
        badge = '运行中';
      } else if (s.status == SessionStatus.SESSION_STATUS_ERROR) {
        statusKey = 'error';
        badge = '错误';
      } else {
        final ageMin = DateTime.now()
            .difference(
              DateTime.fromMillisecondsSinceEpoch(s.updatedAtMs.toInt()),
            )
            .inMinutes;
        if (ageMin < 1) {
          badge = '刚刚';
        } else if (ageMin < 60) {
          badge = '${ageMin}m前';
        } else if (ageMin < 1440) {
          badge = '${ageMin ~/ 60}h前';
        } else {
          badge = '${ageMin ~/ 1440}d前';
        }
      }
      return {
        'session_id': s.sessionId,
        'title': s.title.isNotEmpty ? s.title : s.sessionId,
        'status': statusKey,
        'badge': badge,
      };
    }).toList();

    return {
      'paired': true,
      'host_name': host.displayName,
      'connected': isConnected,
      'status_label': isConnected
          ? '已连接'
          : (_connectionStatus == ConnectionStatus.reconnecting
              ? '重连中'
              : '未连接'),
      'quota_line': quotaLine,
      'running_count': runningCount,
      'waiting_approval_count': waitingApprovalCount,
      'sessions': topSessions,
    };
  }

  bool _disposed = false;

  @override
  void notifyListeners() {
    if (_disposed) return;
    super.notifyListeners();
    _homeWidgetService.scheduleUpdate(buildHomeWidgetSnapshot());
  }

  /// Requests interruption of the active turn in [sessionId].
  Future<void> cancelTurn(String sessionId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) return;
    await conn.sendCommand(
      Command(
        cmdId: _uuid.v4(),
        cancelTurn: CancelTurnRequest(
          sessionId: sessionId,
          reason: 'user_requested_mobile',
        ),
      ),
    );
  }

  /// Submits an idempotent approval decision with CAS `expected_version`.
  /// Reuses the same `cmd_id` on retries for the same `(approvalId, action)`.
  Future<ApprovalOutcome> decideApproval(
    Approval approval,
    ApprovalAction action, {
    String reason = '',
    String overwriteArgsJson = '',
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      return const ApprovalOutcome(ok: false, message: '尚未连接到网关');
    }

    final key = '${approval.approvalId}:${action.value}';
    final cmdId = _approvalCmdIds.putIfAbsent(key, _uuid.v4);
    _submittingApprovalIds.add(approval.approvalId);
    notifyListeners();

    try {
      final res = await conn.sendCommand(
        Command(
          cmdId: cmdId,
          decideApproval: DecideApprovalRequest(
            decision: ApprovalDecision(
              approvalId: approval.approvalId,
              sessionId: approval.sessionId,
              action: action,
              expectedVersion: approval.version,
              reason: reason,
              overwriteArgsJson: overwriteArgsJson,
            ),
          ),
        ),
      );

      if (!res.hasDecideApproval()) {
        if (!res.ok && res.hasError()) {
          if (res.error.code == ErrorCode.ERROR_CODE_CONFLICT) {
            return ApprovalOutcome(
              ok: false,
              conflict: true,
              message: res.error.message.isNotEmpty
                  ? res.error.message
                  : '该审批已被其他端处理',
            );
          }
          return ApprovalOutcome(ok: false, message: res.error.message);
        }
        return const ApprovalOutcome(ok: false, message: '审批响应格式异常');
      }

      final dec = res.decideApproval;
      final timeline = timelineFor(approval.sessionId);
      if (dec.hasApproval()) {
        timeline.applyApprovalResolution(dec.approval);
        if (_sessionsById.containsKey(approval.sessionId)) {
          _sessionsById[approval.sessionId]!.pendingApprovalCount =
              timeline.pendingApprovals.length;
        }
      }

      if (dec.conflict) {
        final by = dec.hasApproval() && dec.approval.resolvedBy.isNotEmpty
            ? dec.approval.resolvedBy
            : '桌面端或其他设备';
        return ApprovalOutcome(
          ok: false,
          conflict: true,
          approval: dec.hasApproval() ? dec.approval : null,
          message: '已在 $by 处理',
        );
      }

      _approvalCmdIds.remove(key);
      return ApprovalOutcome(
        ok: true,
        idempotentReplay: dec.idempotentReplay,
        approval: dec.hasApproval() ? dec.approval : null,
        message: dec.idempotentReplay ? '已确认（幂等重放）' : _actionDoneLabel(action),
      );
    } catch (e) {
      return ApprovalOutcome(ok: false, message: _friendlyError(e));
    } finally {
      _submittingApprovalIds.remove(approval.approvalId);
      notifyListeners();
    }
  }

  /// Fetches the multi-agent / Swarm collaboration topology, roster, threads,
  /// and recent board messages for [sessionId].
  Future<SubagentGraph?> getSubagentGraph(
    String sessionId, {
    int boardLimit = 60,
  }) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      return _subagentGraphCache[sessionId];
    }
    try {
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
      if (res.ok && res.hasGetSubagentGraph() && res.getSubagentGraph.hasGraph()) {
        final graph = res.getSubagentGraph.graph.deepCopy();
        _subagentGraphCache[sessionId] = graph;
        notifyListeners();
        return graph;
      }
      return _subagentGraphCache[sessionId];
    } catch (_) {
      return _subagentGraphCache[sessionId];
    }
  }

  /// Lazily fetches a truncated blob (e.g. full diff or terminal log).
  Future<Uint8List> fetchBlob(String sessionId, String blobId) async {
    final conn = _connection;
    if (conn == null || !conn.isConnected) {
      throw StateError('尚未连接到网关');
    }
    final chunks = BytesBuilder(copy: false);
    var offset = Int64.ZERO;
    while (true) {
      final res = await conn.sendCommand(
        Command(
          cmdId: _uuid.v4(),
          fetchBlob: FetchBlobRequest(
            sessionId: sessionId,
            blobId: blobId,
            offset: offset,
            maxBytes: 65536,
          ),
        ),
      );
      if (!res.ok || !res.hasFetchBlob()) {
        throw StateError(res.hasError() ? res.error.message : '拉取完整内容失败');
      }
      final body = res.fetchBlob;
      chunks.add(body.data);
      if (body.eof || body.data.isEmpty) break;
      offset = body.nextOffset;
    }
    return chunks.toBytes();
  }

  /// Resolves the wall-clock anchor timestamp (epoch ms) for the current
  /// active run of [sessionId] with a 3-tier fallback so re-entering a session
  /// or scrolling never resets the timer to 0s:
  /// 1. Gateway authoritative `SessionMetadata.activityStartedAtMs` (> 0)
  /// 2. Latest open `ITEM_KIND_USER_MESSAGE.startedAtMs` in `timeline.liveItems`
  /// 3. Session-scoped in-memory `_fallbackRunStartedAtMs` recorded on RUNNING
  int effectiveActivityStartedAtMs(String sessionId) {
    final meta = metadataFor(sessionId);
    if (meta.activityStartedAtMs > 0) {
      return meta.activityStartedAtMs;
    }
    final live = timelineFor(sessionId).liveItems;
    for (var i = live.length - 1; i >= 0; i--) {
      final item = live[i];
      if (item.kind == ItemKind.ITEM_KIND_MARKDOWN &&
          item.status == ItemStatus.ITEM_STATUS_COMPLETED &&
          item.text.trim().isNotEmpty) {
        break;
      }
      if (item.kind == ItemKind.ITEM_KIND_USER_MESSAGE &&
          item.startedAtMs > Int64.ZERO) {
        return item.startedAtMs.toInt();
      }
    }
    return _fallbackRunStartedAtMs.putIfAbsent(
      sessionId,
      () => DateTime.now().millisecondsSinceEpoch,
    );
  }

  void _cacheSession(Session session) {
    final copy = session.deepCopy();
    _sessionsById[copy.sessionId] = copy;
    _metadataBySessionId[copy.sessionId] =
        SessionMetadata.parse(copy.metadataJson);
    if (copy.status == SessionStatus.SESSION_STATUS_RUNNING) {
      _fallbackRunStartedAtMs.putIfAbsent(
        copy.sessionId,
        () => DateTime.now().millisecondsSinceEpoch,
      );
    } else if (copy.status != SessionStatus.SESSION_STATUS_WAITING_APPROVAL) {
      _fallbackRunStartedAtMs.remove(copy.sessionId);
    }
    evaluateSessionNotification(copy);
  }

  /// Test-only helper to populate sessions into `_sessionsById` directly.
  @visibleForTesting
  void seedSessionsForTest(Iterable<Session> sessions) {
    _sessionsById.clear();
    _metadataBySessionId.clear();
    for (final s in sessions) {
      _cacheSession(s);
    }
    notifyListeners();
  }

  void _bindConnectionStreams(ConduitConnection conn) {
    _queueVersionBySession.clear();
    _connSubs.add(
      conn.sessionSnapshots.listen((snapshot) {
        final sid = snapshot.session.sessionId;
        if (snapshot.hasSession()) {
          _cacheSession(snapshot.session);
        }
        final timeline = timelineFor(sid);
        timeline.applySnapshot(snapshot);
        _persistSeq(sid, timeline.lastAckedSeq);
        notifyListeners();
      }),
    );

    _connSubs.add(
      conn.sessionEvents.listen((event) {
        final sid = event.sessionId;
        final timeline = timelineFor(sid);
        final changed = timeline.applyEvent(event);
        if (!changed) return;

        if (timeline.session != null) {
          _cacheSession(timeline.session!);
        }
        _persistSeq(sid, timeline.lastAckedSeq);
        unawaited(conn.sendEventAck(sid, timeline.lastAckedSeq));
        notifyListeners();
      }),
    );

    _connSubs.add(
      conn.replayCompletes.listen((done) {
        final timeline = timelineFor(done.sessionId);
        timeline.markReplayComplete(done.replayToSeq);
        _persistSeq(done.sessionId, timeline.lastAckedSeq);
        unawaited(conn.sendEventAck(done.sessionId, timeline.lastAckedSeq));
        notifyListeners();
      }),
    );

    _connSubs.add(
      conn.protocolErrors.listen((err) {
        _connectionError = err.message;
        notifyListeners();
      }),
    );

    _connSubs.add(
      conn.disconnections.listen((reason) {
        if (_manualDisconnect) return;
        _connectionStatus = ConnectionStatus.reconnecting;
        _connectionError = reason;
        notifyListeners();
        _scheduleReconnect();
      }),
    );
  }

  void _persistSeq(String sessionId, Int64 seq) {
    final hostId = _activeHost?.hostId;
    if (hostId == null || seq < Int64.ZERO) return;
    unawaited(_store.saveLastAckedSeq(hostId, sessionId, seq));
  }

  Future<void> _loadUiPrefs() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      _groupSessionsView = prefs.getBool(_prefGroupViewKey) ?? true;
      final raw = prefs.getString(_prefCollapsedProjectsKey);
      if (raw != null && raw.isNotEmpty) {
        final map = jsonDecode(raw) as Map<String, dynamic>;
        _projectExpandedOverrides.clear();
        map.forEach((k, v) {
          if (v is bool) _projectExpandedOverrides[k] = v;
        });
      }
      final rawSections = prefs.getString(_prefSectionExpandedKey);
      if (rawSections != null && rawSections.isNotEmpty) {
        final map = jsonDecode(rawSections) as Map<String, dynamic>;
        _sectionExpandedOverrides.clear();
        map.forEach((k, v) {
          if (v is bool) _sectionExpandedOverrides[k] = v;
        });
      }
      final rawDrafts = prefs.getString(_prefDraftsKey);
      if (rawDrafts != null && rawDrafts.isNotEmpty) {
        final map = jsonDecode(rawDrafts) as Map<String, dynamic>;
        _drafts.clear();
        map.forEach((k, v) {
          if (v is String && v.trim().isNotEmpty) {
            _drafts[k] = v.length > _maxDraftLength
                ? v.substring(0, _maxDraftLength)
                : v;
          }
        });
      }
      _notificationSettings = NotificationSettings.fromJsonString(
        prefs.getString(_prefNotificationSettingsKey),
      );
    } catch (_) {
      // Ignore in widget tests without SharedPreferences channel.
    }
  }

  Future<void> _saveUiPrefs() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_prefGroupViewKey, _groupSessionsView);
      await prefs.setString(
        _prefCollapsedProjectsKey,
        jsonEncode(_projectExpandedOverrides),
      );
      await prefs.setString(
        _prefSectionExpandedKey,
        jsonEncode(_sectionExpandedOverrides),
      );
      await prefs.setString(
        _prefDraftsKey,
        jsonEncode(_drafts),
      );
      await prefs.setString(
        _prefNotificationSettingsKey,
        jsonEncode(_notificationSettings.toJson()),
      );
    } catch (_) {
      // Ignore in widget tests.
    }
  }

  void _ensureListPollTimer() {
    if (_listPollTimer != null || !_appInForeground || !isConnected) return;
    _listPollTimer = Timer.periodic(const Duration(seconds: 5), (_) {
      if (isConnected &&
          _appInForeground &&
          _attachedSessionIds.isEmpty &&
          !_isLoadingSessions &&
          !_isSilentRefreshing) {
        unawaited(refreshSessions(silent: true));
      }
    });
  }

  void _stopListPollTimer() {
    _listPollTimer?.cancel();
    _listPollTimer = null;
  }

  void _scheduleReconnect() {
    _stopListPollTimer();
    if (_manualDisconnect || _activeHost == null) return;
    _reconnectTimer?.cancel();
    final delaySec = min(15, 1 << min(_reconnectAttempt, 4));
    _reconnectAttempt++;
    _connectionStatus = ConnectionStatus.reconnecting;
    notifyListeners();

    _reconnectTimer = Timer(Duration(seconds: delaySec), () {
      if (_manualDisconnect || _activeHost == null) return;
      unawaited(connectToHost(_activeHost!, allowImmediateTier3: false));
    });
  }

  void _cancelReconnect() {
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
  }

  Future<void> _disposeConnection() async {
    for (final sub in _connSubs) {
      await sub.cancel();
    }
    _connSubs.clear();
    final conn = _connection;
    _connection = null;
    if (conn != null) {
      await conn.dispose();
    }
  }

  static String _actionDoneLabel(ApprovalAction action) {
    switch (action) {
      case ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE:
        return '已允许本次执行';
      case ApprovalAction.APPROVAL_ACTION_APPROVE_SESSION:
        return '已在本会话内允许';
      case ApprovalAction.APPROVAL_ACTION_REJECT:
        return '已拒绝该操作';
      case ApprovalAction.APPROVAL_ACTION_DEFER_TO_DESKTOP:
        return '已交由桌面端处理';
      case ApprovalAction.APPROVAL_ACTION_EDIT_AND_APPROVE:
        return '已修改并允许';
      default:
        return '操作已提交';
    }
  }

  static String _friendlyError(Object e) {
    final raw = e.toString();
    if (raw.startsWith('Bad state: ')) {
      return raw.substring(11);
    }
    if (raw.startsWith('PairingUriException: ')) {
      return raw.substring(21);
    }
    return raw;
  }

  @override
  void dispose() {
    _disposed = true;
    _cancelReconnect();
    _stopListPollTimer();
    _homeWidgetService.dispose();
    unawaited(_deepLinkSub?.cancel());
    unawaited(_deepLinkService.dispose());
    unawaited(_disposeConnection());
    super.dispose();
  }
}
