import 'storage/directory_preview.dart';

import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../gen/proto/conduit/v3/command.pb.dart';
import '../gen/proto/conduit/v3/approval.pb.dart';
import '../gen/proto/conduit/v3/event.pb.dart';
import 'intent/command_intents.dart';
import 'intent/composer_local.dart';
import 'intent/device_prefs.dart';
import 'intent/intent_ledger.dart';
import 'intent/upload_and_vfs.dart';
import 'link/conduit_connection.dart';
import 'link/endpoint_racer.dart';
import 'link/link_store.dart';
import 'link/rpc_exception.dart';
import 'mirror/sources_mirror.dart';
import 'mirror/agents_mirror.dart';
import 'mirror/control_cache.dart';
import 'mirror/directory_mirror.dart';
import 'mirror/notification_inbox.dart';
import 'mirror/session_mirror.dart';
import 'mirror/summary_mirror.dart';
import 'platform/deep_link_service.dart';
import 'platform/file_transfer_service.dart';
import 'platform/notification_service.dart';
import 'storage/device_store.dart';

part 'scope_connection.dart';

/// Thin 3-layer Conduit v3 composition root:
/// - **L1 Link**: [link] (`conduit.wire.v1` E2EE, `(host_epoch, after_rev)` resume)
/// - **L2 Mirror**: [directory], [sources], [agents], [summary], [notifications], [sessions], [controls]
/// - **L3 Intent & Ephemeral**: [intents], [composer], [vfs], [prefs], [commands]
///
/// Deliberately NOT a `ChangeNotifier` so UI widgets listen only to the exact
/// narrow mirror or ephemeral store they depend on.
class ConduitAppScope {
  ConduitAppScope({
    DeviceStore? store,
    WebSocketConnector? connector,
    ConnectionFactory? connectionFactory,
    bool? Function()? hasWifi,
    DeepLinkService? deepLinkService,
    NotificationService? notificationService,
    FileTransferService? fileTransferService,
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
  }) : deepLinkService = deepLinkService ?? DeepLinkService() {
    prefs = DevicePrefs(notificationService: notificationService);
    link = LinkStore(
      store: store ?? LocalDeviceStore(),
      connector: connector,
      connectionFactory: connectionFactory,
      hasWifi: hasWifi,
      lanDiscoverer: lanDiscoverer,
      hostProber: hostProber,
      subnet24Discoverer: subnet24Discoverer,
    );
    directory = DirectoryMirror();
    sources = SourcesMirror();
    agents = AgentsMirror();
    summary = SummaryMirror();
    notifications = NotificationInbox(
      hostIdGetter: () => link.activeHost?.hostId ?? "",
      isCurrent: (n) {
        final row = directory.sessionById(n.sessionId);
        return n.kind == NotificationKind.NOTIFICATION_KIND_NEEDS_INPUT
            ? (row?.pendingInputCount ?? 0) > 0
            : (row?.pendingApprovalCount ?? 0) > 0;
      },
      connectionGetter: () => link.activeConnection,
      notificationsEnabledGetter: () => prefs.notificationsEnabled,
      notificationService: notificationService,
    );
    sessions = SessionMirrorHub(
      linkStore: link,
      alertWatermark: () => notifications.alertWatermark,
    );
    controls = ControlCache(
      connectionGetter: () => link.activeConnection,
      ownerFor: (id, sid) => (
        link.activeHost?.hostId,
        directory.hostEpoch,
        sid.isEmpty ? agents.agentById(id)?.catalogRev : null,
      ),
      usageRevision: (id) => agents.allAgents
          .where((a) => id.isEmpty || a.agentId == id)
          .fold<int>(
            0,
            (rev, a) => rev > a.usageRev.toInt() ? rev : a.usageRev.toInt(),
          ),
      usageOwner: (id) => (
        link.activeHost?.hostId,
        directory.hostEpoch,
        sessions.generation,
        agents.usageKey(id),
        sources.usageGeneration,
      ),
    );
    intents = IntentLedger();
    composer = ComposerLocal(
      connectionGetter: () => link.activeConnection,
      selfDeviceIdGetter: () => link.identity?.deviceId,
    );
    vfs = VfsClient(
      hostIdGetter: () => link.activeHost?.hostId ?? '',
      connectionGetter: () => link.activeConnection,
      fileTransferService: fileTransferService,
    );
    commands = CommandIntents(
      connectionGetter: () => link.activeConnection,
      hostRevGetter: () => link.lastHostRev,
      directory: directory,
      sources: sources,
      controls: controls,
      agents: agents,
      sessions: sessions,
      intents: intents,
      composer: composer,
    );

    link.isAppIdle = () =>
        !_awaitingSnapshot &&
        link.lastHostRev >= _resumeThrough &&
        !vfs.hasActiveVfsTransfer &&
        !sessions.isReplaying &&
        !sessions.hasPendingApprovals &&
        directory.totalPendingApprovals == 0;
    directory.onArchivedChanged = (show) {
      _refreshGeneration++;
      if (!show &&
          link.activeHost != null &&
          (!link.isConnected || link.directoryTooLarge)) {
        directory.setLoadError(null);
        unawaited(link.reconnectNow());
      } else if ((show && !_awaitingSnapshot) || directory.loadError != null) {
        unawaited(refreshDirectory());
      }
    };
    link.onConnectionDisposed = _resetSnapshotState;
    link.onConnectedCallback = _handleConnected;
    link.onHostClearedCallback = _handleHostCleared;
    link.onHostRemoved = previewStore.remove;
  }

  final DeepLinkService deepLinkService;

  // L1 Link
  late final LinkStore link;

  // L2 Mirror
  late final DirectoryMirror directory;
  late final SourcesMirror sources;
  late final AgentsMirror agents;
  late final SummaryMirror summary;
  late final NotificationInbox notifications;
  late final SessionMirrorHub sessions;
  late final ControlCache controls;

  // L3 Intent & Ephemeral
  late final IntentLedger intents;
  late final ComposerLocal composer;
  late final VfsClient vfs;
  late final DevicePrefs prefs;
  late final CommandIntents commands;

  final ValueNotifier<String?> pendingPairUri = ValueNotifier<String?>(null);
  final ValueNotifier<String?> pendingSessionDeepLink = ValueNotifier<String?>(
    null,
  );

  final List<StreamSubscription<dynamic>> _connSubs = [];
  StreamSubscription<String>? _deepLinkSub;
  final previewStore = DirectoryPreview();
  Timer? _previewTimer;
  Timer? _hostAckTimer;
  final expandInputs = ValueNotifier<int>(0);
  String? pendingLinkHost;
  String? snapshotHost;

  void _savePreview() {
    final host = snapshotHost;
    if (host == null ||
        host != link.activeHost?.hostId ||
        !directory.hasSnapshot) {
      return;
    }
    unawaited(previewStore.save(host, directory.allSessions));
  }

  bool _disposed = false;

  Future<void> initialize() async {
    await notifications.load();
    await prefs.load();
    directory.setAgentFilter(prefs.lastAgentFilter);
    await prefs.notificationService.setBackgroundKeepAlive(
      prefs.backgroundKeepAliveEnabled,
    );
    await link.loadStoredState();
    for (final host in link.pairedHosts) {
      if (host.hostId != link.activeHost?.hostId) {
        unawaited(previewStore.purgeLegacy(host.hostId));
      }
    }
    unawaited(vfs.downloads.cache.prune());

    _deepLinkSub = deepLinkService.links.listen(_handleIncomingDeepLink);
    await deepLinkService.start();

    final active = link.activeHost;
    if (active != null) {
      unawaited(link.connectToHost(active));
      final rows = await previewStore.load(active.hostId);
      if (!_disposed && link.activeHost?.hostId == active.hostId) {
        directory.applyPreview(rows);
      }
    }
  }

  void _handleIncomingDeepLink(String raw) {
    final uri = Uri.tryParse(raw.trim());
    if (uri == null || uri.scheme != 'conduit') return;
    if (uri.host == 'pair') {
      pendingPairUri.value = raw.trim();
    } else {
      final target = DeepLinkService.parseSession(raw);
      if (target == null) return;
      pendingLinkHost = target.hostId ?? link.activeHost?.hostId;
      pendingSessionDeepLink.value = target.sessionId;
    }
  }

  /// Computes the `(hostEpoch, afterRev)` cursor for `HostResume`.
  /// On cold start (`!directory.hasSnapshot`), always requests a full baseline
  /// `DirectorySnapshot` (`hostEpoch: '', afterRev: 0`) so the in-memory
  /// [DirectoryMirror] is never left blank even when [LinkStore] holds a
  /// persisted cursor from a previous app launch.
  ({String hostEpoch, Int64 afterRev}) computeResumeCursor() {
    final canIncremental =
        !_awaitingSnapshot &&
        (!directory.showArchived || directory.archiveCovered) &&
        directory.hasSnapshot &&
        directory.hostEpoch.isNotEmpty &&
        directory.hostEpoch == link.hostEpoch &&
        link.lastHostRev > Int64.ZERO;
    if (canIncremental) {
      return (hostEpoch: link.hostEpoch, afterRev: link.lastHostRev);
    }
    return (hostEpoch: '', afterRev: Int64.ZERO);
  }

  int _connectionGeneration = 0;

  Int64 _resumeThrough = Int64.ZERO;
  bool _awaitingSnapshot = false;
  bool _resumeArchived = false;
  DirectorySnapshot? _stagedDirectorySnapshot;
  bool _expectingZeroRevSnapshot = false;
  int _projectionGeneration = 0;

  void _resetSnapshotState() {
    _stagedDirectorySnapshot = null;
    _expectingZeroRevSnapshot = false;
  }

  void _commitRevision(String epoch, Int64 rev) {
    if (epoch.isEmpty || rev <= Int64.ZERO) return;
    link.updateHostCursor(epoch, rev);
    intents.reconcileHostRev(rev);
    _scheduleHostAck(epoch, rev);
  }

  void _handleHostDelta(HostDelta delta) {
    // On ResyncRequired, NEVER persist the new (hostEpoch, rev) before the
    // following DirectorySnapshot arrives — otherwise a disconnect in between
    // would skip the snapshot on reconnect and leave the directory blank!
    if (delta.whichBody() == HostDelta_Body.resync) {
      _stagedDirectorySnapshot = null;
      _projectionGeneration++;
      _resumeThrough = Int64.ZERO;
      _awaitingSnapshot = true;
      final host = snapshotHost ?? link.activeHost?.hostId;
      snapshotHost = null;
      if (!directory.hasSnapshot) directory.applyPreview(const []);
      if (host != null) unawaited(previewStore.remove(host));
      _previewTimer?.cancel();
      _hostAckTimer?.cancel();
      link.resetHostCursorInMemory();
      final epoch = delta.resync.hostEpoch.isEmpty
          ? delta.hostEpoch
          : delta.resync.hostEpoch;
      // Keep the last valid projection until its replacement arrives.
      if (epoch.isNotEmpty && epoch != directory.hostEpoch) _clearAllMirrors();
      _expectingZeroRevSnapshot = delta.resync.currentRev == Int64.ZERO;
      if (sessions.observeEpoch(epoch)) unawaited(sessions.reattachAll());
      return;
    }

    if (delta.hasDirectorySnapshot()) {
      final snap = delta.directorySnapshot;
      // Zero marks a split baseline unless the host itself is at revision zero.
      if (snap.rev == Int64.ZERO && !_expectingZeroRevSnapshot) {
        _projectionGeneration++;
        _awaitingSnapshot = true;
        _stagedDirectorySnapshot = snap.deepCopy();
      } else {
        _completeResume(snap);
      }
      return;
    }

    // Split snapshots bypass incremental revision checks. The last page
    // carries the revision for the entire baseline, which may jump ahead.
    final staged = _stagedDirectorySnapshot;
    if (staged != null && delta.hasDirectory()) {
      if (delta.hostEpoch.isNotEmpty && delta.hostEpoch != staged.hostEpoch) {
        return;
      }
      staged.sessions.addAll(delta.directory.upsertedSessions);
      if (delta.rev > Int64.ZERO) {
        staged.rev = delta.rev;
        _completeResume(staged);
      }
      return;
    }
    if (_awaitingSnapshot) return;
    if (delta.rev > Int64.ZERO && delta.hostEpoch.isNotEmpty) {
      if (delta.hostEpoch == link.hostEpoch && delta.rev <= link.lastHostRev) {
        return;
      }
      if (delta.hostEpoch != link.hostEpoch ||
          delta.rev != link.lastHostRev + Int64.ONE) {
        _projectionGeneration++;
        _awaitingSnapshot = true;
        _resumeArchived = directory.showArchived;
        _hostAckTimer?.cancel();
        unawaited(
          link.activeConnection?.sendHostResume(
            hostEpoch: '',
            afterRev: Int64.ZERO,
            includeArchived: _resumeArchived,
          ),
        );
        return;
      }
    }

    switch (delta.whichBody()) {
      case HostDelta_Body.resync:
      case HostDelta_Body.directorySnapshot:
        return;
      case HostDelta_Body.directory:
        if (_previewTimer?.isActive != true) {
          _previewTimer = Timer(const Duration(seconds: 2), _savePreview);
        }
        if (delta.rev == Int64.ZERO &&
            delta.hostEpoch.isNotEmpty &&
            delta.hostEpoch != directory.hostEpoch) {
          return;
        }
        final patch = delta.directory;
        directory.applyPatch(patch, hostEpoch: delta.hostEpoch, rev: delta.rev);
        notifications.reconcileRows(patch.upsertedSessions);
        for (final id in patch.removedSessionIds) {
          _removeSession(id);
        }
        if (patch.removedSessionIds.isNotEmpty) _savePreview();
        for (final row in patch.upsertedSessions) {
          sessions.existingFor(row.sessionId)?.updateRowFromDirectory(row);
        }
      case HostDelta_Body.agents:
        agents.applyPatch(delta.agents);
      case HostDelta_Body.summary:
        summary.applySummary(delta.summary);
      case HostDelta_Body.notification:
        notifications.applyNotification(delta.notification);
      case HostDelta_Body.notificationAcked:
        notifications.applyAcked(delta.notificationAcked);
      case HostDelta_Body.subagentGraph:
        final graph = delta.subagentGraph.graph;
        controls.applySubagentGraphUpdate(graph);
        sessions.existingFor(graph.parentSessionId)?.applySubagentGraph(graph);
      case HostDelta_Body.automation:
        directory.upsertAutomation(delta.automation.job);
      case HostDelta_Body.approval:
        final a = delta.approval.approval;
        sessions.existingFor(a.sessionId)?.applyApproval(a);
        if (a.state != ApprovalState.APPROVAL_STATE_PENDING) {
          notifications.resolveApproval(a.sessionId, a.approvalId);
        }
      case HostDelta_Body.notSet:
        return;
    }
    _commitRevision(delta.hostEpoch, delta.rev);
  }

  void _completeResume(DirectorySnapshot snap) {
    final wasStaged = _stagedDirectorySnapshot != null;
    _resetSnapshotState();
    if (directory.hasSnapshot &&
        snap.hostEpoch == link.hostEpoch &&
        snap.rev < link.lastHostRev) {
      if (wasStaged) _awaitingSnapshot = false;
      return;
    }
    _awaitingSnapshot = false;
    _applyDirectorySnapshot(snap, includeArchived: _resumeArchived);
    // The archive filter may have been enabled while the baseline arrived.
    if (directory.showArchived && !directory.archiveCovered) {
      unawaited(refreshDirectory());
    }
  }

  void _applyDirectorySnapshot(
    DirectorySnapshot snap, {
    required bool includeArchived,
  }) {
    _projectionGeneration++;
    if (sessions.observeEpoch(snap.hostEpoch)) {
      unawaited(sessions.reattachAll());
    }
    final visible = snap.sessions.map((r) => r.sessionId).toSet();
    for (final id in {
      ...directory.allSessions.map((r) => r.sessionId),
      ...sessions.sourceSessions,
    }) {
      if (!visible.contains(id)) _removeSession(id);
    }
    snapshotHost = link.activeHost?.hostId;
    directory.applySnapshot(snap, includeArchived: includeArchived);
    _savePreview();
    agents.applySnapshot(snap.agents);
    final selected = directory.selectedAgentFilter;
    if (selected != null &&
        agents.allAgents.isNotEmpty &&
        agents.agentById(selected) == null) {
      directory.setAgentFilter('');
      unawaited(prefs.setLastAgentFilter(''));
    }
    notifications.reconcileRows(snap.sessions, completeDirectory: true);
    notifications.applySnapshot(snap.unreadNotifications);
    if (snap.hasSummary()) {
      summary.applySummary(snap.summary);
    }
    if (snap.hostEpoch.isNotEmpty && snap.rev == Int64.ZERO) {
      link.updateHostCursor(snap.hostEpoch, Int64.ZERO);
    } else {
      _commitRevision(snap.hostEpoch, snap.rev);
    }
  }

  void _removeSession(String id) {
    sessions.removeSession(id);
    controls.removeSession(id);
    composer.clearLocal(id);
    notifications.reconcileSession(id, removed: true);
  }

  int _refreshGeneration = 0;

  void _directoryTooLarge() {
    _refreshGeneration++;
    directory.setLoadError(directoryTooLargeMessage);
  }

  Future<void> refreshDirectory() async {
    final conn = link.activeConnection;
    if (conn == null || !conn.isConnected) return;
    final request = ++_refreshGeneration;
    final includeArchived = directory.showArchived;
    final host = link.activeHost?.hostId;
    final generation = sessions.generation;
    final projection = _projectionGeneration;
    final epoch = sessions.connectedHostEpoch.isNotEmpty
        ? sessions.connectedHostEpoch
        : link.hostEpoch;
    bool current() =>
        !_disposed &&
        request == _refreshGeneration &&
        host == link.activeHost?.hostId &&
        generation == sessions.generation &&
        projection == _projectionGeneration &&
        identical(conn, link.activeConnection) &&
        conn.isConnected;
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          getDirectorySnapshot: GetDirectorySnapshotRequest(
            includeArchived: includeArchived,
          ),
        ),
        fallbackError: '刷新会话列表失败',
      );
      if (!current()) return;
      final snap = res.getDirectorySnapshot.snapshot;
      if (_stagedDirectorySnapshot != null ||
          (_awaitingSnapshot && directory.loadError == null) ||
          (epoch.isNotEmpty && snap.hostEpoch != epoch) ||
          snap.rev < link.lastHostRev) {
        return;
      }
      _awaitingSnapshot = false;
      _applyDirectorySnapshot(snap, includeArchived: includeArchived);
    } on ConduitRpcException catch (error) {
      if (!current()) return;
      if (isDirectoryTooLarge(error.detailJson)) {
        _directoryTooLarge();
      } else {
        directory.setLoadError(error.message);
      }
    } catch (_) {
      if (current()) directory.setLoadError('刷新会话列表失败，请下拉重试');
    }
  }

  void _scheduleHostAck(String hostEpoch, Int64 hostRev) {
    _hostAckTimer?.cancel();
    _hostAckTimer = Timer(const Duration(milliseconds: 500), () {
      if (_disposed) return;
      final conn = link.activeConnection;
      if (conn != null && conn.isConnected) {
        unawaited(
          conn.sendEventAck(hostEpoch: hostEpoch, hostAckedRev: hostRev),
        );
      }
    });
  }

  void _clearAllMirrors({bool preserveForeground = true}) {
    _resetSnapshotState();
    snapshotHost = null;
    directory.clear();
    sources.clear();
    agents.clear();
    summary.clear();
    notifications.clear(preserveForeground: preserveForeground);
    controls.clear();
  }

  void _handleHostCleared() {
    _hostAckTimer?.cancel();
    _previewTimer?.cancel();
    for (final sub in _connSubs) {
      unawaited(sub.cancel());
    }
    _connSubs.clear();
    _connectionGeneration++;
    _clearAllMirrors(preserveForeground: false);
    sessions.clearAll();
    intents.clear();
    composer.clearAll();
    vfs.clearCache();
  }

  void onAppLifecycleChanged(bool resumed) {
    notifications.setAppInForeground(resumed);
    if (resumed) {
      unawaited(prefs.refreshPermission());
      unawaited(link.onAppResumed());
    } else {
      unawaited(composer.flushAllDirty());
    }
  }

  void dispose() {
    _disposed = true;
    _hostAckTimer?.cancel();
    unawaited(_deepLinkSub?.cancel());
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();
    _previewTimer?.cancel();
    expandInputs.dispose();
    pendingPairUri.dispose();
    pendingSessionDeepLink.dispose();
    sessions.dispose();
    intents.dispose();
    composer.dispose();
    controls.dispose();
    notifications.dispose();
    summary.dispose();
    agents.dispose();
    sources.dispose();
    directory.dispose();
    link.dispose();
    prefs.dispose();
  }
}
