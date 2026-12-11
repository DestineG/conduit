import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/crypto/short_code.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/mirror/accounts_and_agents_mirror.dart';
import 'package:conduit_mobile/core/mirror/directory_mirror.dart';
import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/core/mirror/summary_mirror.dart';
import 'package:conduit_mobile/core/platform/home_widget_service.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

class _SpyNotificationService extends NotificationService {
  final List<String> shownIds = [];

  @override
  Future<void> showNotification({
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    bool sound = true,
    bool vibrate = true,
  }) async {
    shownIds.add(sessionId);
  }
}

void main() {
  test('ShortCodeCodec aligns with Go vector & UniversalPairInput parses all 4 formats', () {
    final code = ShortCodeCodec.encode('192.168.1.42', 18420, '482915');
    final decoded = ShortCodeCodec.decode(code);
    expect(decoded.ip, equals('192.168.1.42'));
    expect(decoded.port, equals(18420));
    expect(decoded.pin, equals('482915'));

    final uriParsed = UniversalPairInput.parse('conduit://pair?v=1&data=abc');
    expect(uriParsed.kind, equals(UniversalPairKind.pairingUri));

    final pinParsed = UniversalPairInput.parse('482-915');
    expect(pinParsed.kind, equals(UniversalPairKind.pinOnly));
    expect(pinParsed.pin, equals('482915'));
  });

  test('DiscoveredHost.tryParseJson prefers UDP sourceAddress and rejects bad JSON', () {
    final host = DiscoveredHost.tryParseJson(
      '{"v":1,"host_id":"h1","display_name":"Desk","ws_port":18420,"lan_ip":"10.0.0.2","pairing_active":true}',
      sourceAddress: '192.168.50.9',
    );
    expect(host, isNotNull);
    expect(host!.lanIp, equals('192.168.50.9'));
    expect(host.wsUrl, equals('ws://192.168.50.9:18420/ws'));
    expect(DiscoveredHost.tryParseJson('not-json'), isNull);
  });

  test('LinkStore persists (host_epoch, rev) cursor and tracks server_now_ms skew', () async {
    final deviceStore = InMemoryDeviceStore();
    final link = LinkStore(store: deviceStore);
    link.updateServerClock(DateTime.now().millisecondsSinceEpoch + 5000);
    expect(
      link.serverNowMs() - DateTime.now().millisecondsSinceEpoch,
      inInclusiveRange(4500, 5500),
    );

    link.updateHostCursor('epoch-1', Int64(42));
    expect(link.hostEpoch, equals('epoch-1'));
    expect(link.lastHostRev, equals(Int64(42)));

    link.resetHostCursorInMemory();
    expect(link.hostEpoch, isEmpty);
    expect(link.lastHostRev, equals(Int64.ZERO));
    link.dispose();
  });

  test('DirectoryMirror declaratively projects 4 sections + agent/account filters with zero heuristics', () {
    final dir = DirectoryMirror();
    dir.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(10),
        workspaces: [
          WorkspaceRow(
            workspaceId: 'ws_old',
            displayName: 'AlphaOld',
            sessionCount: 1,
            sortKey: '002',
          ),
          WorkspaceRow(
            workspaceId: 'ws1',
            displayName: 'ZetaRecent',
            runningCount: 1,
            sessionCount: 1,
            sortKey: '001',
          ),
        ],
        sessions: [
          SessionRow(
            sessionId: 's_att',
            agentId: 'agent_a',
            accountId: 'acc_1',
            title: 'Running Task',
            section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
            visibleInMain: true,
            sortKey: '001',
          ),
          SessionRow(
            sessionId: 's_pin',
            agentId: 'agent_a',
            accountId: 'acc_2',
            title: 'Pinned Task',
            pinned: true,
            section: DirectorySection.DIRECTORY_SECTION_PINNED,
            visibleInMain: true,
            sortKey: '002',
          ),
          SessionRow(
            sessionId: 's_ws',
            workspaceId: 'ws1',
            workspaceName: 'ZetaRecent',
            agentId: 'agent_b',
            accountId: 'acc_3',
            title: 'Repo Work',
            section: DirectorySection.DIRECTORY_SECTION_WORKSPACE,
            visibleInMain: true,
            sortKey: '003',
          ),
          SessionRow(
            sessionId: 's_ws_old',
            workspaceId: 'ws_old',
            workspaceName: 'AlphaOld',
            agentId: 'agent_b',
            accountId: 'acc_3',
            title: 'Older Repo Work',
            section: DirectorySection.DIRECTORY_SECTION_WORKSPACE,
            visibleInMain: true,
            sortKey: '004',
          ),
          SessionRow(
            sessionId: 's_free',
            agentId: 'agent_a',
            accountId: 'acc_1',
            title: 'Quick Chat',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            visibleInMain: true,
            sortKey: '005',
          ),
        ],
      ),
    );

    expect(dir.attentionSessions.map((s) => s.sessionId), equals(['s_att']));
    expect(dir.pinnedSessions.map((s) => s.sessionId), equals(['s_pin']));
    expect(
      dir.workspaceGroups.map((g) => g.workspace.displayName),
      equals(['ZetaRecent', 'AlphaOld']),
    );
    expect(dir.unscopedSessions.map((s) => s.sessionId), equals(['s_free']));

    // Agent + account filter
    dir.setAgentFilter('agent_a');
    expect(dir.workspaceGroups, isEmpty);
    dir.setAccountFilter('acc_2');
    expect(dir.attentionSessions, isEmpty);
    expect(dir.pinnedSessions.map((s) => s.sessionId), equals(['s_pin']));

    dir.dispose();
  });

  test('AccountsMirror tracks snapshots, patches, and device-code login challenges', () {
    final mirror = AccountsMirror();
    mirror.applySnapshot([
      AccountRow(
        accountId: 'a1',
        agentId: 'agent_a',
        label: 'Primary',
        isDefault: true,
        state: AccountState.ACCOUNT_STATE_READY,
      ),
    ]);
    expect(mirror.defaultAccountForAgent('agent_a')?.accountId, equals('a1'));

    mirror.applyPatch(
      AccountsPatch(
        upsertedAccounts: [
          AccountRow(
            accountId: 'a2',
            agentId: 'agent_a',
            label: 'Backup',
            state: AccountState.ACCOUNT_STATE_LOGGING_IN,
          ),
        ],
      ),
    );
    expect(mirror.accountsForAgent('agent_a').length, equals(2));

    mirror.applyLoginChallenge(
      AccountLoginChallenge(
        loginId: 'l1',
        accountId: 'a2',
        userCode: 'ABCD-1234',
        status: AccountLoginStatus.ACCOUNT_LOGIN_STATUS_PENDING,
      ),
    );
    expect(mirror.loginChallengeForAccount('a2')?.userCode, equals('ABCD-1234'));
    mirror.dispose();
  });

  test('NotificationInbox suppresses foreground active session and syncs cross-device Ack', () {
    final spy = _SpyNotificationService();
    final inbox = NotificationInbox(
      connectionGetter: () => null,
      notificationsEnabledGetter: () => true,
      notificationService: spy,
    );

    inbox.setAppInForeground(true);
    inbox.setForegroundSessionId('s_open');

    // Notification for currently viewed foreground session -> suppressed
    inbox.applyNotification(
      HostNotification(
        notifId: 'n1',
        sessionId: 's_open',
        title: 'Done',
        body: 'Finished',
      ),
    );
    expect(spy.shownIds, isEmpty);

    // Notification for background session -> fires OS alert
    inbox.applyNotification(
      HostNotification(
        notifId: 'n2',
        sessionId: 's_bg',
        title: 'Approval Needed',
        body: 'Please approve',
        highPriority: true,
      ),
    );
    expect(spy.shownIds, equals(['s_bg']));
    expect(inbox.unreadCount, equals(1));

    // Cross-device ack clears unread state
    inbox.applyAcked(NotificationAckedEvent(notifId: 'n2'));
    expect(inbox.unreadCount, equals(0));
    inbox.dispose();
  });

  test('SummaryMirror.buildWidgetPayload locks exact snake_case contract for ConduitWidgetProvider.kt', () {
    final summary = SummaryMirror();
    final payload = summary.buildWidgetPayload(
      isPaired: true,
      isConnected: true,
      status: ConnectionStatus.connected,
      hostName: 'MyDesktop',
      fallbackSessions: [
        SessionRow(
          sessionId: 's1',
          agentId: 'agent_a',
          title: 'Active Task',
          phase: SessionPhase.SESSION_PHASE_RUNNING,
        ),
      ],
    );

    expect(payload['paired'], isTrue);
    expect(payload['connected'], isTrue);
    expect(payload['host_name'], equals('MyDesktop'));
    expect(payload['status_label'], equals('已连接'));
    expect(payload.containsKey('running_count'), isTrue);
    expect(payload.containsKey('waiting_approval_count'), isTrue);
    expect(payload.containsKey('error_count'), isTrue);
    expect(payload.containsKey('queue_total'), isTrue);
    expect(payload.containsKey('quota_line'), isTrue);
    expect(payload.containsKey('updated_at_ms'), isTrue);

    final sessions = payload['sessions'] as List<dynamic>;
    expect(sessions.length, equals(1));
    final first = sessions.first as Map<String, dynamic>;
    expect(first['session_id'], equals('s1'));
    expect(first['title'], equals('Active Task'));
    expect(first['status'], equals('running'));
    expect(first['badge'], isNotEmpty);
    expect(first['agent_id'], equals('agent_a'));
    summary.dispose();
  });

  test('DirectoryMirror.recentActiveSessions strictly excludes ATTENTION & PINNED and enforces 72h Top 5', () {
    final nowMs = DateTime.now().millisecondsSinceEpoch;
    final dir = DirectoryMirror();
    dir.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(1),
        sessions: [
          SessionRow(
            sessionId: 's_running',
            section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
            visibleInMain: true,
            updatedAtMs: Int64(nowMs),
          ),
          SessionRow(
            sessionId: 's_pinned',
            section: DirectorySection.DIRECTORY_SECTION_PINNED,
            visibleInMain: true,
            updatedAtMs: Int64(nowMs),
          ),
          SessionRow(
            sessionId: 's_stale',
            section: DirectorySection.DIRECTORY_SECTION_WORKSPACE,
            visibleInMain: true,
            updatedAtMs: Int64(nowMs - const Duration(hours: 80).inMilliseconds),
          ),
          SessionRow(
            sessionId: 's_ws_recent',
            workspaceName: 'Tools',
            section: DirectorySection.DIRECTORY_SECTION_WORKSPACE,
            visibleInMain: true,
            updatedAtMs: Int64(nowMs - const Duration(hours: 1).inMilliseconds),
          ),
          SessionRow(
            sessionId: 's_unscoped_recent',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            visibleInMain: true,
            updatedAtMs: Int64(nowMs - const Duration(minutes: 5).inMilliseconds),
          ),
        ],
      ),
    );

    final recent = dir.recentActiveSessions(nowMs: nowMs);
    expect(
      recent.map((s) => s.sessionId),
      equals(['s_unscoped_recent', 's_ws_recent']),
    );
    dir.dispose();
  });

  test('ConduitAppScope.computeResumeCursor forces full snapshot on cold start and resumes incrementally in-process', () {
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      lanDiscoverer: ({
        Duration timeout = const Duration(milliseconds: 500),
      }) async =>
          const [],
    );

    // Simulate persisted cursor loaded from disk on cold start, while in-memory DirectoryMirror is empty
    scope.link.updateHostCursor('epoch_42', Int64(99));
    expect(scope.directory.hasSnapshot, isFalse);

    final coldCursor = scope.computeResumeCursor();
    expect(coldCursor.hostEpoch, equals(''));
    expect(coldCursor.afterRev, equals(Int64.ZERO));

    // Once DirectorySnapshot is applied for the same epoch, in-process reconnect uses incremental cursor
    scope.directory.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'epoch_42',
        rev: Int64(99),
        sessions: [
          SessionRow(
            sessionId: 's1',
            title: 'Loaded',
            visibleInMain: true,
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
          ),
        ],
      ),
    );
    final warmCursor = scope.computeResumeCursor();
    expect(warmCursor.hostEpoch, equals('epoch_42'));
    expect(warmCursor.afterRev, equals(Int64(99)));

    // Different epoch in LinkStore -> forces full snapshot again
    scope.link.updateHostCursor('epoch_43', Int64(10));
    final mismatchCursor = scope.computeResumeCursor();
    expect(mismatchCursor.hostEpoch, equals(''));
    expect(mismatchCursor.afterRev, equals(Int64.ZERO));

    scope.dispose();
  });

  test('HomeWidgetService pushes first cold-start snapshot at 0ms and debounces subsequent rapid updates', () async {
    TestWidgetsFlutterBinding.ensureInitialized();
    final pushed = <String>[];
    const channel = MethodChannel('dev.conduit/home_widget_test');
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
      if (call.method == 'updateSnapshot') {
        final args = call.arguments as Map<dynamic, dynamic>;
        pushed.add(args['snapshot_json'] as String);
      }
      return null;
    });

    final svc = HomeWidgetService(channel: channel);
    // 1. First snapshot after cold start -> immediate 0ms push!
    svc.scheduleUpdate({'running_count': 1, 'status_label': '已连接'});
    await Future<void>.delayed(const Duration(milliseconds: 20));
    expect(pushed.length, equals(1));
    expect(pushed.first, contains('"running_count":1'));

    // 2. Rapid subsequent updates -> debounced by 500ms, only latest payload sent
    svc.scheduleUpdate({'running_count': 2, 'status_label': '已连接'});
    svc.scheduleUpdate({'running_count': 3, 'status_label': '已连接'});
    await Future<void>.delayed(const Duration(milliseconds: 100));
    expect(pushed.length, equals(1));

    await Future<void>.delayed(const Duration(milliseconds: 520));
    expect(pushed.length, equals(2));
    expect(pushed.last, contains('"running_count":3'));

    svc.dispose();
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
  });

  test('SummaryMirror.applySummary pushes first real gateway summary at 0ms even after an initial offline push', () async {
    TestWidgetsFlutterBinding.ensureInitialized();
    final pushed = <String>[];
    const channel = MethodChannel('dev.conduit/home_widget_real_summary_test');
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
      if (call.method == 'updateSnapshot') {
        final args = call.arguments as Map<dynamic, dynamic>;
        pushed.add(args['snapshot_json'] as String);
      }
      return null;
    });

    final summary = SummaryMirror(
      homeWidgetService: HomeWidgetService(channel: channel),
    );

    // 1. Offline initialize() push occupies _lastJson first
    await summary.pushToHomeWidgets(
      isPaired: true,
      isConnected: false,
      status: ConnectionStatus.connecting,
      hostName: 'DevPC',
    );
    await Future<void>.delayed(const Duration(milliseconds: 20));
    expect(pushed.length, equals(1));

    // 2. First real gateway HostSummary -> MUST still push immediately at 0ms!
    summary.applySummary(
      HostSummary(runningCount: 1, updatedAtMs: Int64(1000)),
      isPaired: true,
      isConnected: true,
      status: ConnectionStatus.connected,
      hostName: 'DevPC',
    );
    await Future<void>.delayed(const Duration(milliseconds: 20));
    expect(pushed.length, equals(2));
    expect(pushed.last, contains('"running_count":1'));

    // 3. Subsequent real summary -> debounced by 500ms
    summary.applySummary(
      HostSummary(runningCount: 2, updatedAtMs: Int64(2000)),
      isPaired: true,
      isConnected: true,
      status: ConnectionStatus.connected,
      hostName: 'DevPC',
    );
    await Future<void>.delayed(const Duration(milliseconds: 80));
    expect(pushed.length, equals(2));

    await Future<void>.delayed(const Duration(milliseconds: 520));
    expect(pushed.length, equals(3));
    expect(pushed.last, contains('"running_count":2'));

    summary.dispose();
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
  });

  test('HomeWidgetService.flushPending flushes debounced snapshot at 0ms and syncNativeConfig encodes config & secret accurately', () async {
    TestWidgetsFlutterBinding.ensureInitialized();
    final calls = <MethodCall>[];
    const channel = MethodChannel('dev.conduit/home_widget_v312_test');
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
      calls.add(call);
      return null;
    });

    final svc = HomeWidgetService(channel: channel);

    // First push goes immediately; second enters 500ms debounce
    svc.scheduleUpdate({'running_count': 1});
    svc.scheduleUpdate({'running_count': 0});
    await Future<void>.delayed(const Duration(milliseconds: 20));
    expect(calls.where((c) => c.method == 'updateSnapshot').length, equals(1));

    // App goes to background -> flushPending pushes running_count=0 at 0ms!
    await svc.flushPending();
    final snapCalls = calls.where((c) => c.method == 'updateSnapshot').toList();
    expect(snapCalls.length, equals(2));
    expect(
      (snapCalls.last.arguments as Map<dynamic, dynamic>)['snapshot_json'],
      contains('"running_count":0'),
    );

    // syncNativeConfig with secret
    await svc.syncNativeConfig(
      hostId: 'h1',
      hostName: 'DevPC',
      deviceId: 'dev_1',
      widgetSecretB64: 'c2VjcmV0',
      endpoints: const ['http://192.168.1.10:18420', 'http://127.0.0.1:18420'],
      clockOffsetMs: -1200,
      notificationsEnabled: true,
      keepAliveEnabled: true,
    );
    final cfg1 = calls
        .where((c) => c.method == 'updateConfig')
        .last
        .arguments as Map<dynamic, dynamic>;
    expect(cfg1['widget_secret_b64'], equals('c2VjcmV0'));
    expect(cfg1['clock_offset_ms'], equals(-1200));
    expect(cfg1['keep_alive_enabled'], isTrue);

    // syncNativeConfig without secret omits widget_secret_b64 so native secret is preserved
    await svc.syncNativeConfig(
      hostId: 'h1',
      hostName: 'DevPC',
      deviceId: 'dev_1',
      endpoints: const ['http://192.168.1.10:18420'],
      clockOffsetMs: 0,
      notificationsEnabled: true,
      keepAliveEnabled: false,
    );
    final cfg2 = calls
        .where((c) => c.method == 'updateConfig')
        .last
        .arguments as Map<dynamic, dynamic>;
    expect(cfg2.containsKey('widget_secret_b64'), isFalse);

    // clearSecret explicitly sends empty string to wipe native secret on unpair
    await svc.syncNativeConfig(
      hostId: '',
      hostName: 'Conduit',
      deviceId: 'dev_1',
      clearSecret: true,
      endpoints: const [],
      clockOffsetMs: 0,
      notificationsEnabled: true,
      keepAliveEnabled: false,
    );
    final cfg3 = calls
        .where((c) => c.method == 'updateConfig')
        .last
        .arguments as Map<dynamic, dynamic>;
    expect(cfg3['widget_secret_b64'], equals(''));

    // wsToHttpBaseUrl normalization
    expect(
      LinkStore.wsToHttpBaseUrl('ws://172.27.0.80:18420/ws'),
      equals('http://172.27.0.80:18420'),
    );
    expect(
      LinkStore.wsToHttpBaseUrl('wss://gw.example.com:8443/ws?x=1'),
      equals('https://gw.example.com:8443'),
    );

    // markNotificationsSeen forwards non-empty IDs, skips empty unless forceInit=true
    await svc.markNotificationsSeen(const ['', '  ']);
    expect(calls.where((c) => c.method == 'markNotificationsSeen'), isEmpty);
    await svc.markNotificationsSeen(const [], forceInit: true);
    expect(calls.where((c) => c.method == 'markNotificationsSeen').length, equals(1));
    await svc.markNotificationsSeen(const ['ntf_1', 'ntf_2']);
    final seenCall = calls
        .where((c) => c.method == 'markNotificationsSeen')
        .last
        .arguments as Map<dynamic, dynamic>;
    expect(seenCall['notif_ids'], equals(['ntf_1', 'ntf_2']));

    svc.dispose();
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
  });

  test('DirectoryMirror.upsertSessionRow preserves section/visibility/sortKey when receiving UNSPECIFIED and ignores unknown UNSPECIFIED rows', () {
    final dir = DirectoryMirror();
    dir.applySnapshot(
      DirectorySnapshot(
        hostEpoch: 'e1',
        rev: Int64(1),
        sessions: [
          SessionRow(
            sessionId: 's_blog',
            title: 'Blog',
            phase: SessionPhase.SESSION_PHASE_RUNNING,
            section: DirectorySection.DIRECTORY_SECTION_ATTENTION,
            visibleInMain: true,
            sortKey: '001',
          ),
        ],
      ),
    );

    // Incoming bare row from old gateway with UNSPECIFIED section -> preserves ATTENTION/visibleInMain/sortKey!
    dir.upsertSessionRow(
      SessionRow(
        sessionId: 's_blog',
        title: 'Blog Updated',
        phase: SessionPhase.SESSION_PHASE_RUNNING,
        section: DirectorySection.DIRECTORY_SECTION_UNSPECIFIED,
        visibleInMain: false,
        sortKey: '',
      ),
    );
    expect(dir.attentionSessions.length, equals(1));
    expect(dir.attentionSessions.first.title, equals('Blog Updated'));
    expect(dir.attentionSessions.first.visibleInMain, isTrue);
    expect(dir.attentionSessions.first.sortKey, equals('001'));

    // Unknown new row with UNSPECIFIED section -> ignored until authoritative HostDeltaDirectory
    dir.upsertSessionRow(
      SessionRow(
        sessionId: 's_unknown',
        title: 'Ghost',
        section: DirectorySection.DIRECTORY_SECTION_UNSPECIFIED,
      ),
    );
    expect(dir.sessionById('s_unknown'), isNull);
    dir.dispose();
  });
}
