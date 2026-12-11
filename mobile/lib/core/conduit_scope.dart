import 'dart:async';
import 'dart:convert';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../gen/proto/conduit/v3/command.pb.dart';
import '../gen/proto/conduit/v3/event.pb.dart';
import '../gen/proto/conduit/v3/session.pb.dart';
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
import 'platform/home_widget_service.dart';
import 'platform/keep_alive_service.dart';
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
    HomeWidgetService? homeWidgetService,
    NotificationService? notificationService,
    FileTransferService? fileTransferService,
    KeepAliveService? keepAliveService,
    LanDiscoverer? lanDiscoverer,
    HostProber? hostProber,
    Subnet24Discoverer? subnet24Discoverer,
  })  : deepLinkService = deepLinkService ?? DeepLinkService(),
        _keepAliveService = keepAliveService ?? KeepAliveService() {
    prefs = DevicePrefs(notificationService: notificationService);
    link = LinkStore(
      store: store ?? LocalDeviceStore(),
      connector: connector,
      keepAliveService: _keepAliveService,
      lanDiscoverer: lanDiscoverer,
      hostProber: hostProber,
      subnet24Discoverer: subnet24Discoverer,
    );
    directory = DirectoryMirror();
    accounts = AccountsMirror();
    agents = AgentsMirror();
    summary = SummaryMirror(homeWidgetService: homeWidgetService);
    notifications = NotificationInbox(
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

    link.addListener(_syncHomeWidgets);
    prefs.addListener(_onPrefsChanged);
    link.onConnectedCallback = _handleConnected;
    link.onHostClearedCallback = _handleHostCleared;
  }

  final DeepLinkService deepLinkService;
  final KeepAliveService _keepAliveService;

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
  final ValueNotifier<String?> pendingSessionDeepLink =
      ValueNotifier<String?>(null);

  final List<StreamSubscription<dynamic>> _connSubs = [];
  StreamSubscription<String>? _deepLinkSub;
  Timer? _hostAckTimer;
  String? _latestWidgetSecretB64;
  bool _disposed = false;

  Future<bool> openBatterySettings() => _keepAliveService.openBatterySettings();

  Future<void> initialize() async {
    await prefs.load();
    await link.loadStoredState();
    unawaited(vfs.pruneStaleTempCache());
    unawaited(summary.widgetService.setAppInForeground(true));
    _syncNativeWidgetConfig();
    unawaited(link.syncKeepAlive(prefs.keepAliveEnabled));

    _deepLinkSub = deepLinkService.links.listen(_handleIncomingDeepLink);
    await deepLinkService.start();

    final active = link.activeHost;
    _syncHomeWidgets();
    if (active != null) {
      unawaited(link.connectToHost(active));
    }
  }

  void _onPrefsChanged() {
    _syncNativeWidgetConfig();
  }

  void _syncNativeWidgetConfig({bool clearSecret = false}) {
    if (_disposed) return;
    final active = link.activeHost;
    unawaited(
      summary.widgetService.syncNativeConfig(
        hostId: active?.hostId ?? '',
        hostName: active?.displayName ?? 'Conduit',
        deviceId: link.identity?.deviceId ?? '',
        widgetSecretB64: clearSecret ? null : _latestWidgetSecretB64,
        clearSecret: clearSecret,
        endpoints: link.candidateHttpBaseUrls(),
        clockOffsetMs: link.serverClockOffsetMs,
        notificationsEnabled: prefs.notificationsEnabled,
        keepAliveEnabled: prefs.keepAliveEnabled,
      ),
    );
  }

  void _syncHomeWidgets() {
    if (_disposed) return;
    final active = link.activeHost;
    final fallbackRows = <SessionRow>[
      ...directory.attentionSessions,
      ...directory.pinnedSessions,
      ...directory.recentActiveSessions(limit: 5),
    ];
    unawaited(
      summary.pushToHomeWidgets(
        isPaired: active != null,
        isConnected: link.isConnected,
        status: link.status,
        hostName: active?.displayName ?? 'Conduit',
        fallbackSessions: fallbackRows,
      ),
    );
  }

  void _handleIncomingDeepLink(String raw) {
    final uri = Uri.tryParse(raw.trim());
    if (uri == null || uri.scheme != 'conduit') return;
    if (uri.host == 'pair') {
      pendingPairUri.value = raw.trim();
    } else if (uri.host == 'session' && uri.pathSegments.isNotEmpty) {
      final sid = Uri.decodeComponent(uri.pathSegments.first).trim();
      if (sid.isNotEmpty) pendingSessionDeepLink.value = sid;
    }
  }

  /// Computes the `(hostEpoch, afterRev)` cursor for `HostResume`.
  /// On cold start (`!directory.hasSnapshot`), always requests a full baseline
  /// `DirectorySnapshot` (`hostEpoch: '', afterRev: 0`) so the in-memory
  /// [DirectoryMirror] is never left blank even when [LinkStore] holds a
  /// persisted cursor from a previous app launch.
  ({String hostEpoch, Int64 afterRev}) computeResumeCursor() {
    final canIncremental = directory.hasSnapshot &&
        directory.hostEpoch.isNotEmpty &&
        directory.hostEpoch == link.hostEpoch &&
        link.lastHostRev > Int64.ZERO;
    if (canIncremental) {
      return (hostEpoch: link.hostEpoch, afterRev: link.lastHostRev);
    }
    return (hostEpoch: '', afterRev: Int64.ZERO);
  }

  void _handleConnected(ConduitConnection conn, HandshakeResult result) {
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();

    _connSubs.add(conn.hostDeltas.listen(_handleHostDelta));
    _connSubs.add(conn.sessionSnapshots.listen(_handleSessionSnapshot));
    _connSubs.add(conn.sessionEvents.listen(_handleSessionEvent));
    _connSubs.add(conn.replayCompletes.listen(_handleReplayComplete));

    // Resume durable (host_epoch, after_rev) projection stream, forcing a full
    // baseline DirectorySnapshot whenever the in-memory mirror is empty.
    _syncNativeWidgetConfig();
    final resume = computeResumeCursor();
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

  void _handleHostDelta(HostDelta delta) {
    // On ResyncRequired, NEVER persist the new (hostEpoch, rev) before the
    // following DirectorySnapshot arrives — otherwise a disconnect in between
    // would skip the snapshot on reconnect and leave the directory blank!
    if (delta.whichBody() == HostDelta_Body.resync) {
      _clearAllMirrors();
      link.resetHostCursorInMemory();
      return;
    }

    if (delta.hostEpoch.isNotEmpty && delta.rev > Int64.ZERO) {
      link.updateHostCursor(delta.hostEpoch, delta.rev);
      intents.reconcileHostRev(delta.rev);
      _scheduleHostAck(delta.hostEpoch, delta.rev);
    }

    switch (delta.whichBody()) {
      case HostDelta_Body.resync:
        break;
      case HostDelta_Body.directorySnapshot:
        _applyDirectorySnapshot(delta.directorySnapshot);
      case HostDelta_Body.directory:
        final patch = delta.directory;
        directory.applyPatch(
          patch,
          hostEpoch: delta.hostEpoch,
          rev: delta.rev,
        );
        for (final row in patch.upsertedSessions) {
          sessions.existingFor(row.sessionId)?.updateRowFromDirectory(row);
        }
        _syncHomeWidgets();
      case HostDelta_Body.accounts:
        accounts.applyPatch(delta.accounts);
      case HostDelta_Body.agents:
        agents.applyPatch(delta.agents);
      case HostDelta_Body.summary:
        summary.applySummary(
          delta.summary,
          isPaired: link.activeHost != null,
          isConnected: link.isConnected,
          status: link.status,
          hostName: link.activeHost?.displayName ?? 'Conduit',
        );
      case HostDelta_Body.notification:
        notifications.applyNotification(delta.notification);
        if (delta.notification.notifId.isNotEmpty) {
          unawaited(
            summary.widgetService.markNotificationsSeen([
              delta.notification.notifId,
            ]),
          );
        }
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
      case HostDelta_Body.notSet:
        break;
    }
  }

  void _applyDirectorySnapshot(DirectorySnapshot snap) {
    if (snap.widgetSecret.isNotEmpty) {
      _latestWidgetSecretB64 = base64Encode(snap.widgetSecret);
      _syncNativeWidgetConfig();
    }
    directory.applySnapshot(snap);
    accounts.applySnapshot(snap.accounts);
    agents.applySnapshot(snap.agents);
    notifications.applySnapshot(snap.unreadNotifications);
    unawaited(
      summary.widgetService.markNotificationsSeen(
        snap.unreadNotifications.map((n) => n.notifId).toList(),
        forceInit: true,
      ),
    );
    if (snap.hasSummary()) {
      summary.applySummary(
        snap.summary,
        isPaired: link.activeHost != null,
        isConnected: link.isConnected,
        status: link.status,
        hostName: link.activeHost?.displayName ?? 'Conduit',
      );
    } else {
      _syncHomeWidgets();
    }
    if (snap.hostEpoch.isNotEmpty) {
      link.updateHostCursor(snap.hostEpoch, snap.rev);
      intents.reconcileHostRev(snap.rev);
    }
  }

  /// Explicit pull-to-refresh fallback calling `GetDirectorySnapshot`.
  Future<void> refreshDirectory() async {
    final conn = link.activeConnection;
    if (conn == null || !conn.isConnected) return;
    final res = await conn.sendCommandOrThrow(
      Command(
        getDirectorySnapshot: GetDirectorySnapshotRequest(
          includeArchived: true,
        ),
      ),
      fallbackError: '刷新会话列表失败',
    );
    _applyDirectorySnapshot(res.getDirectorySnapshot.snapshot);
  }

  void _handleSessionSnapshot(SessionSnapshot snap) {
    final sid = snap.detail.row.sessionId;
    if (sid.isEmpty) return;
    final mirror = sessions.mirrorFor(sid);
    mirror.onServerDraftUpdated ??= (d) => composer.applyServerDraft(d);
    mirror.applySnapshot(snap);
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
    if (snap.detail.hasRow()) {
      directory.upsertSessionRow(snap.detail.row);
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
    mirror.markReplayComplete(done.replayToSeq);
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

  void _clearAllMirrors() {
    directory.clear();
    accounts.clear();
    agents.clear();
    summary.clear();
    notifications.clear();
    controls.clear();
  }

  void _handleHostCleared() {
    _latestWidgetSecretB64 = null;
    _clearAllMirrors();
    sessions.clearAll();
    intents.clear();
    composer.clearAll();
    vfs.clearCache();
    _syncNativeWidgetConfig(clearSecret: true);
    _syncHomeWidgets();
  }

  void onAppLifecycleChanged(bool resumed) {
    notifications.setAppInForeground(resumed);
    if (resumed) {
      unawaited(summary.widgetService.setAppInForeground(true));
      unawaited(link.onAppResumed());
    } else {
      unawaited(summary.widgetService.flushPending());
      unawaited(summary.widgetService.setAppInForeground(false));
      unawaited(composer.flushAllDirty());
    }
  }

  void dispose() {
    _disposed = true;
    link.removeListener(_syncHomeWidgets);
    prefs.removeListener(_onPrefsChanged);
    _hostAckTimer?.cancel();
    unawaited(_deepLinkSub?.cancel());
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();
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
