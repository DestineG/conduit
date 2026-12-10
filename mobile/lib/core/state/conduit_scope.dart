import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v2/event.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../platform/deep_link_service.dart';
import '../platform/file_transfer_service.dart';
import '../platform/home_widget_service.dart';
import '../platform/keep_alive_service.dart';
import '../platform/notification_service.dart';
import '../storage/device_store.dart';
import '../transport/conduit_connection.dart';
import 'connection_store.dart';
import 'control_store.dart';
import 'media_transfer_service.dart';
import 'preferences_store.dart';
import 'queue_and_draft_store.dart';
import 'session_list_store.dart';
import 'session_timeline_store.dart';

/// Clean composition root wiring the 7 single-responsibility Conduit v2 stores
/// and platform services. Deliberately NOT a `ChangeNotifier` so screens listen
/// only to the narrow store(s) they actually depend on.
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
  }) : deepLinkService = deepLinkService ?? DeepLinkService() {
    preferences = PreferencesStore(notificationService: notificationService);
    connection = ConnectionStore(
      store: store ?? LocalDeviceStore(),
      connector: connector,
      keepAliveService: keepAliveService,
      lanDiscoverer: lanDiscoverer,
      hostProber: hostProber,
      subnet24Discoverer: subnet24Discoverer,
    );
    controls = ControlStore(
      connectionGetter: () => connection.activeConnection,
    );
    sessions = SessionListStore(
      connectionStore: connection,
      preferencesStore: preferences,
      controlStore: controls,
      homeWidgetService: homeWidgetService,
    );
    timelines = TimelineHub(connectionStore: connection);
    queues = QueueAndDraftStore(
      connectionGetter: () => connection.activeConnection,
    );
    media = MediaTransferService(
      connectionGetter: () => connection.activeConnection,
      fileTransferService: fileTransferService,
    );

    connection.onConnectedCallback = _handleConnected;
    connection.onHostClearedCallback = _handleHostCleared;
  }

  final DeepLinkService deepLinkService;
  late final PreferencesStore preferences;
  late final ConnectionStore connection;
  late final SessionListStore sessions;
  late final TimelineHub timelines;
  late final QueueAndDraftStore queues;
  late final ControlStore controls;
  late final MediaTransferService media;

  final ValueNotifier<String?> pendingPairUri = ValueNotifier<String?>(null);
  final ValueNotifier<String?> pendingSessionDeepLink =
      ValueNotifier<String?>(null);

  final List<StreamSubscription<dynamic>> _connSubs = [];
  StreamSubscription<String>? _deepLinkSub;
  Timer? _hostAckTimer;

  Future<void> initialize() async {
    await preferences.load();
    await queues.loadDrafts();
    await connection.loadStoredState();
    unawaited(media.pruneStaleTempCache());
    unawaited(connection.syncKeepAlive(preferences.keepAliveEnabled));

    _deepLinkSub = deepLinkService.links.listen(_handleIncomingDeepLink);
    await deepLinkService.start();

    final active = connection.activeHost;
    if (active != null) {
      unawaited(connection.connectToHost(active));
    } else {
      unawaited(sessions.pushHomeWidgetSnapshot());
    }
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

  void _handleConnected(ConduitConnection conn, HandshakeResult result) {
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();
    queues.resetVersionsOnReconnect();

    _connSubs.add(
      conn.hostEvents.listen(_handleHostEvent),
    );
    _connSubs.add(
      conn.sessionSnapshots.listen((snap) {
        final sid = snap.session.sessionId;
        if (snap.hasSession()) sessions.upsertSession(snap.session);
        if (snap.hasQueueState()) queues.applyQueueState(snap.queueState);
        final tl = timelines.timelineFor(sid);
        tl.applySnapshot(snap);
        timelines.scheduleAckAndPersist(sid, tl.lastAckedSeq);
      }),
    );
    _connSubs.add(
      conn.sessionEvents.listen((event) {
        final sid = event.sessionId;
        final tl = timelines.timelineFor(sid);
        final prevStatus = tl.session?.activity.status;
        final res = tl.applyEvent(event);
        if (!res.changed) return;
        if (res.structural && tl.session != null) {
          sessions.upsertSession(tl.session!);
          final nextStatus = tl.session!.activity.status;
          if (prevStatus == SessionStatus.SESSION_STATUS_RUNNING &&
              (nextStatus == SessionStatus.SESSION_STATUS_IDLE ||
                  nextStatus == SessionStatus.SESSION_STATUS_COMPLETED) &&
              tl.session!.agentId.isNotEmpty) {
            unawaited(
              controls.getControlCatalog(
                tl.session!.agentId,
                sessionId: sid,
                workspaceRoot: tl.session!.project.workspaceRoot,
                forceRefresh: true,
              ),
            );
          }
        }
        timelines.scheduleAckAndPersist(sid, tl.lastAckedSeq);
      }),
    );
    _connSubs.add(
      conn.replayCompletes.listen((done) {
        final tl = timelines.timelineFor(done.sessionId);
        tl.markReplayComplete(done.replayToSeq);
        timelines.scheduleAckAndPersist(done.sessionId, tl.lastAckedSeq);
      }),
    );

    unawaited(
      sessions.refreshSessions().then((_) {
        unawaited(timelines.reattachAll());
        unawaited(_warmUpHomeWidgetQuotaIfNeeded());
      }),
    );
  }

  Future<void> _warmUpHomeWidgetQuotaIfNeeded() async {
    if (controls.buildOfficialQuotaLine().isNotEmpty) return;
    final list = sessions.sortedSessions;
    if (list.isEmpty) return;

    final seenAgents = <String>{};
    for (final s in list) {
      if (s.agentId.isEmpty || !seenAgents.add(s.agentId)) continue;
      if (controls.cachedControlCatalog(
            s.agentId,
            sessionId: s.sessionId,
            workspaceRoot: s.project.workspaceRoot,
          ) !=
          null) {
        continue;
      }
      try {
        await controls.getControlCatalog(
          s.agentId,
          sessionId: s.sessionId,
          workspaceRoot: s.project.workspaceRoot,
        );
        if (controls.buildOfficialQuotaLine().isNotEmpty) {
          await sessions.pushHomeWidgetSnapshot();
          break;
        }
      } catch (_) {
        // Best-effort silent warm-up for home widget quota line.
      }
    }
  }

  void _handleHostEvent(HostEvent ev) {
    if (ev.hostSeq > Int64.ZERO) {
      connection.updateLastHostSeq(ev.hostSeq);
      _scheduleHostAck(ev.hostSeq);
    }
    switch (ev.whichPayload()) {
      case HostEvent_Payload.sessionUpserted:
        final s = ev.sessionUpserted.session;
        sessions.upsertSession(s);
        timelines.existingTimelineFor(s.sessionId)?.updateSessionMeta(s);
      case HostEvent_Payload.sessionDeleted:
        sessions.removeSessionLocally(ev.sessionDeleted.sessionId);
      case HostEvent_Payload.approvalUpdated:
        final upd = ev.approvalUpdated;
        sessions.updateSessionApprovalCount(
          upd.approval.sessionId,
          upd.sessionPendingCount,
        );
        timelines
            .existingTimelineFor(upd.approval.sessionId)
            ?.applyApproval(upd.approval);
      case HostEvent_Payload.queueUpdated:
        final q = ev.queueUpdated.queue;
        queues.applyQueueState(q);
        sessions.updateSessionQueueSummary(
          q.sessionId,
          count: q.items.length,
          paused: q.paused,
          pausedReason: q.pausedReason,
          queueVersion: q.queueVersion,
        );
      case HostEvent_Payload.subagentGraphUpdated:
        controls.applySubagentGraphUpdate(ev.subagentGraphUpdated.graph);
      case HostEvent_Payload.automationUpdated:
        controls.applyAutomationUpdate(ev.automationUpdated.job);
      case HostEvent_Payload.agentRuntimeUpdated:
        connection.updateAgentInfo(ev.agentRuntimeUpdated.agent);
      default:
        break;
    }
  }

  void _scheduleHostAck(Int64 hostSeq) {
    _hostAckTimer?.cancel();
    _hostAckTimer = Timer(const Duration(milliseconds: 500), () {
      final conn = connection.activeConnection;
      if (conn != null && conn.isConnected) {
        unawaited(conn.sendEventAck(hostAckedSeq: hostSeq));
      }
    });
  }

  void _handleHostCleared() {
    sessions.clear();
    timelines.clearAll();
    queues.clearHostState();
    controls.clear();
  }

  void dispose() {
    _hostAckTimer?.cancel();
    unawaited(_deepLinkSub?.cancel());
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();
    pendingPairUri.dispose();
    pendingSessionDeepLink.dispose();
    timelines.dispose();
    queues.dispose();
    controls.dispose();
    sessions.dispose();
    connection.dispose();
    preferences.dispose();
  }
}
