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
import 'link/link_store.dart';
import 'mirror/accounts_and_agents_mirror.dart';
import 'mirror/control_cache.dart';
import 'mirror/directory_mirror.dart';
import 'mirror/notification_inbox.dart';
import 'mirror/session_mirror.dart';
import 'mirror/summary_mirror.dart';
import 'platform/deep_link_service.dart';
import 'platform/file_transfer_service.dart';
import 'platform/notification_service.dart';
import 'storage/device_store.dart';

/// Thin 3-layer Conduit v3 composition root:
/// - **L1 Link**: [link] (`conduit.wire.v1` E2EE, `(host_epoch, after_rev)` resume)
/// - **L2 Mirror**: [directory], [accounts], [agents], [summary], [notifications], [sessions], [controls]
/// - **L3 Intent & Ephemeral**: [intents], [composer], [vfs], [prefs], [commands]
///
/// Deliberately NOT a `ChangeNotifier` so UI widgets listen only to the exact
/// narrow mirror or ephemeral store they depend on.
class ConduitAppScope {
  ConduitAppScope({
    DeviceStore? store,
    WebSocketConnector? connector,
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
      lanDiscoverer: lanDiscoverer,
      hostProber: hostProber,
      subnet24Discoverer: subnet24Discoverer,
    );
    directory = DirectoryMirror();
    accounts = AccountsMirror();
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
    sessions = SessionMirrorHub(linkStore: link);
    controls = ControlCache(connectionGetter: () => link.activeConnection);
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
      accounts: accounts,
      agents: agents,
      sessions: sessions,
      intents: intents,
      composer: composer,
    );

    link.onConnectedCallback = _handleConnected;
    link.onHostClearedCallback = _handleHostCleared;
    link.onHostRemoved = previewStore.remove;
  }

  final DeepLinkService deepLinkService;

  // L1 Link
  late final LinkStore link;

  // L2 Mirror
  late final DirectoryMirror directory;
  late final AccountsMirror accounts;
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

  void _handleConnected(ConduitConnection conn, HandshakeResult result) {
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();

    _hostAckTimer?.cancel();
    final epoch = result.hostEpoch;
    if (epoch.isNotEmpty &&
        directory.hostEpoch.isNotEmpty &&
        directory.hostEpoch != epoch) {
      _clearAllMirrors();
      link.resetHostCursorInMemory();
    }
    sessions.beginConnection(
      epoch,
      hostId: link.activeHost?.hostId ?? result.hostInfo.hostId,
      bootId: result.bootId,
    );
    final generation = ++_connectionGeneration;
    void bind<T>(Stream<T> stream, void Function(T) apply) {
      _connSubs.add(
        stream.listen((frame) {
          if (!_disposed &&
              generation == _connectionGeneration &&
              identical(conn, link.activeConnection)) {
            apply(frame);
          }
        }),
      );
    }

    bind(conn.hostDeltas, _handleHostDelta);
    bind(conn.sessionSnapshots, _handleSessionSnapshot);
    bind(conn.sessionEvents, _handleSessionEvent);
    bind(conn.replayCompletes, _handleReplayComplete);

    // Resume durable (host_epoch, after_rev) projection stream, forcing a full
    // baseline DirectorySnapshot whenever the in-memory mirror is empty.
    final resume = computeResumeCursor();
    _awaitingSnapshot = resume.hostEpoch.isEmpty;
    unawaited(
      conn.sendHostResume(
        hostEpoch: resume.hostEpoch,
        afterRev: resume.afterRev,
        includeArchived: true,
      ),
    );
    unawaited(sessions.reattachAll());
    unawaited(composer.migrateLegacyDraftsOnce());
  }

  bool _awaitingSnapshot = false;
  int _projectionGeneration = 0;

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
      _projectionGeneration++;
      _awaitingSnapshot = true;
      _hostAckTimer?.cancel();
      _clearAllMirrors();
      link.resetHostCursorInMemory();
      final epoch = delta.resync.hostEpoch.isEmpty
          ? delta.hostEpoch
          : delta.resync.hostEpoch;
      if (sessions.observeEpoch(epoch)) unawaited(sessions.reattachAll());
      return;
    }

    if (!delta.hasDirectorySnapshot()) {
      if (_awaitingSnapshot) return;
      if (delta.rev > Int64.ZERO && delta.hostEpoch.isNotEmpty) {
        if (delta.hostEpoch == link.hostEpoch &&
            delta.rev <= link.lastHostRev) {
          return;
        }
        if (delta.hostEpoch != link.hostEpoch ||
            delta.rev != link.lastHostRev + Int64.ONE) {
          _projectionGeneration++;
          _awaitingSnapshot = true;
          _hostAckTimer?.cancel();
          unawaited(
            link.activeConnection?.sendHostResume(
              hostEpoch: '',
              afterRev: Int64.ZERO,
            ),
          );
          return;
        }
      }
    }

    switch (delta.whichBody()) {
      case HostDelta_Body.resync:
        break;
      case HostDelta_Body.directorySnapshot:
        final snap = delta.directorySnapshot;
        if (directory.hasSnapshot &&
            snap.hostEpoch == link.hostEpoch &&
            snap.rev < link.lastHostRev) {
          return;
        }
        _applyDirectorySnapshot(snap);
        _awaitingSnapshot = false;
        return;
      case HostDelta_Body.directory:
        if (_previewTimer?.isActive != true) {
          _previewTimer = Timer(const Duration(seconds: 2), _savePreview);
        }
        final patch = delta.directory;
        directory.applyPatch(patch, hostEpoch: delta.hostEpoch, rev: delta.rev);
        notifications.reconcileRows(patch.upsertedSessions);
        for (final id in patch.removedSessionIds) {
          notifications.reconcileSession(id, removed: true);
        }
        for (final row in patch.upsertedSessions) {
          sessions.existingFor(row.sessionId)?.updateRowFromDirectory(row);
        }
      case HostDelta_Body.accounts:
        accounts.applyPatch(delta.accounts);
      case HostDelta_Body.agents:
        agents.applyPatch(delta.agents);
      case HostDelta_Body.summary:
        summary.applySummary(delta.summary);
      case HostDelta_Body.notification:
        notifications.applyNotification(delta.notification);
      case HostDelta_Body.notificationAcked:
        notifications.applyAcked(delta.notificationAcked);
      case HostDelta_Body.accountLoginUpdated:
        accounts.applyLoginChallenge(delta.accountLoginUpdated.challenge);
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

  void _applyDirectorySnapshot(DirectorySnapshot snap) {
    if (sessions.observeEpoch(snap.hostEpoch)) {
      unawaited(sessions.reattachAll());
    }
    snapshotHost = link.activeHost?.hostId;
    directory.applySnapshot(snap);
    _savePreview();
    accounts.applySnapshot(snap.accounts);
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

  /// Explicit pull-to-refresh fallback calling `GetDirectorySnapshot`.
  Future<void> refreshDirectory() async {
    final conn = link.activeConnection;
    if (conn == null || !conn.isConnected) return;
    final generation = sessions.generation;
    final projection = _projectionGeneration;
    final res = await conn.sendCommandOrThrow(
      Command(
        getDirectorySnapshot: GetDirectorySnapshotRequest(
          includeArchived: true,
        ),
      ),
      fallbackError: '刷新会话列表失败',
    );
    if (!_disposed &&
        generation == sessions.generation &&
        identical(conn, link.activeConnection)) {
      final snap = res.getDirectorySnapshot.snapshot;
      if (_awaitingSnapshot ||
          projection != _projectionGeneration ||
          (link.hostEpoch.isNotEmpty &&
              (snap.hostEpoch != link.hostEpoch ||
                  snap.rev < link.lastHostRev))) {
        return;
      }
      _applyDirectorySnapshot(snap);
    }
  }

  void _handleSessionSnapshot(SessionSnapshot snap) {
    final sid = snap.detail.row.sessionId;
    if (sid.isEmpty) return;
    final mirror = sessions.mirrorFor(sid);
    mirror.onServerDraftUpdated ??= (d) => composer.applyServerDraft(d);
    if (!mirror.applySnapshot(snap)) return;
    notifications.reconcileSession(
      sid,
      inputIds: snap.detail.pendingInputs.map((q) => q.requestId).toSet(),
      approvalIds: snap.pendingApprovals.map((a) => a.approvalId).toSet(),
    );
    for (final item in snap.items) {
      if (item.kind == ItemKind.ITEM_KIND_USER_MESSAGE) {
        intents.reconcileUserMessageEvent(
          sessionId: sid,
          turnId: item.turnId,
          text: item.text,
          attachmentCount: item.attachments.length,
        );
      }
    }
    if (snap.detail.hasRow() && mirror.row != null) {
      directory.upsertSessionRow(mirror.row!);
    }
    sessions.scheduleAckAndPersist(sid, mirror.lastAckedSeq);
  }

  void _handleSessionEvent(SessionEvent event) {
    final sid = event.sessionId;
    if (sid.isEmpty) return;
    final mirror = sessions.mirrorFor(sid);
    mirror.onServerDraftUpdated ??= (d) => composer.applyServerDraft(d);
    final res = mirror.applyEvent(event);
    if (!res.changed) return;
    if (event.hasDetailPatch() && event.detailPatch.hasDetail()) {
      final detail = event.detailPatch.detail;
      notifications.reconcileSession(
        sid,
        inputIds: detail.pendingInputs.map((q) => q.requestId).toSet(),
      );
    }
    if (event.hasApprovalResolved()) {
      notifications.resolveApproval(
        sid,
        event.approvalResolved.approval.approvalId,
      );
    }

    if (event.whichPayload() == SessionEvent_Payload.itemUpsert &&
        event.itemUpsert.item.kind == ItemKind.ITEM_KIND_USER_MESSAGE) {
      final item = event.itemUpsert.item;
      intents.reconcileUserMessageEvent(
        sessionId: sid,
        turnId: item.turnId.isNotEmpty ? item.turnId : event.turnId,
        text: item.text,
        attachmentCount: item.attachments.length,
      );
    }
    if (event.whichPayload() == SessionEvent_Payload.detailPatch &&
        event.detailPatch.hasQueue()) {
      intents.reconcileSessionEvent(sid);
    }
    sessions.scheduleAckAndPersist(sid, mirror.lastAckedSeq);
  }

  void _handleReplayComplete(ReplayComplete done) {
    final mirror = sessions.mirrorFor(done.sessionId);
    if (!mirror.markReplayComplete(done.replayToSeq)) return;
    sessions.scheduleAckAndPersist(done.sessionId, mirror.lastAckedSeq);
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
    snapshotHost = null;
    directory.clear();
    accounts.clear();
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
    accounts.dispose();
    directory.dispose();
    link.dispose();
    prefs.dispose();
  }
}
