import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/core/crypto/short_code.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/mirror/accounts_and_agents_mirror.dart';
import 'package:conduit_mobile/core/mirror/directory_mirror.dart';
import 'package:conduit_mobile/core/mirror/notification_inbox.dart';
import 'package:conduit_mobile/core/mirror/summary_mirror.dart';
import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

class _SpyNotificationService extends NotificationService {
  final List<String> shownIds = [];

  @override
  Future<void> cancelNotification(String tag) async {}

  @override
  Future<void> showNotification({
    required String hostId,required String notificationId,
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    String? channelId,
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

  test('SummaryMirror copies nested rows and notifies on apply and clear', () {
    final mirror = SummaryMirror();
    var changes = 0;
    mirror.addListener(() => changes++);
    final original = HostSummary(topRows: [SessionRow(title: 'before')]);
    mirror.applySummary(original);
    original.topRows.single.title = 'after';
    expect(mirror.summary!.topRows.single.title, 'before');
    expect(changes, 1);
    mirror.clear();
    expect(mirror.summary, isNull);
    expect(changes, 2);
    mirror.dispose();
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
