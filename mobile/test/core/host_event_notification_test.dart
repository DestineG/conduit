import 'package:conduit_mobile/core/platform/notification_service.dart';
import 'package:conduit_mobile/core/state/conduit_scope.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

class _RecordingNotificationService extends NotificationService {
  final List<(String sid, String title)> shown = [];

  @override
  Future<bool> requestPermission() async => true;

  @override
  Future<void> showNotification({
    required String sessionId,
    required String title,
    required String body,
    required bool highPriority,
    bool sound = true,
    bool vibrate = true,
  }) async {
    shown.add((sessionId, title));
  }
}

void main() {
  test('SessionListStore anti-spam notifications fire for background sessions while viewing another session', () async {
    final notifSvc = _RecordingNotificationService();
    final scope = ConduitAppScope(
      store: InMemoryDeviceStore(),
      notificationService: notifSvc,
    );
    await scope.preferences.updateNotificationSettings(
      const NotificationSettings(enabled: true),
    );

    final sA = Session(
      sessionId: 'sess_a',
      agentId: 'mock',
      title: 'Session A',
      activity: ActivityState(status: SessionStatus.SESSION_STATUS_RUNNING),
      updatedAtMs: Int64(DateTime.now().millisecondsSinceEpoch),
    );
    final sB = Session(
      sessionId: 'sess_b',
      agentId: 'mock',
      title: 'Session B',
      activity: ActivityState(status: SessionStatus.SESSION_STATUS_RUNNING),
      updatedAtMs: Int64(DateTime.now().millisecondsSinceEpoch),
    );

    // Baseline seeding must NEVER fire notifications
    scope.sessions.seedSessionsForTest([sA, sB]);
    expect(notifSvc.shown, isEmpty);

    // User is currently viewing Session A
    scope.sessions.setForegroundSessionId('sess_a');

    // Session A finishes -> suppressed because foreground
    scope.sessions.upsertSession(
      sA.deepCopy()..activity.status = SessionStatus.SESSION_STATUS_IDLE,
    );
    expect(notifSvc.shown, isEmpty);

    // Session B finishes in background -> MUST notify immediately!
    scope.sessions.upsertSession(
      sB.deepCopy()..activity.status = SessionStatus.SESSION_STATUS_IDLE,
    );
    expect(notifSvc.shown.length, equals(1));
    expect(notifSvc.shown.first.$1, equals('sess_b'));
    expect(notifSvc.shown.first.$2, equals('任务已完成'));

    // Rapid flapping on Session B within 3s cooldown -> suppressed
    scope.sessions.upsertSession(
      sB.deepCopy()..activity.status = SessionStatus.SESSION_STATUS_ERROR,
    );
    expect(notifSvc.shown.length, equals(1));

    // Widget snapshot includes running_count & waiting_approval_count
    final snap = scope.sessions.buildHomeWidgetSnapshot();
    expect(snap.containsKey('running_count'), isTrue);
    expect(snap.containsKey('waiting_approval_count'), isTrue);

    scope.dispose();
  });

  test('SessionListStore hides idle subagents & idle branches while floating running branches', () {
    final scope = ConduitAppScope(store: InMemoryDeviceStore());
    final now = Int64(DateTime.now().millisecondsSinceEpoch);

    scope.sessions.seedSessionsForTest([
      Session(
        sessionId: 'parent',
        agentId: 'mock',
        kind: SessionKind.SESSION_KIND_USER,
        title: 'Parent',
        activity: ActivityState(status: SessionStatus.SESSION_STATUS_IDLE),
        updatedAtMs: now,
      ),
      Session(
        sessionId: 'sub_idle',
        agentId: 'mock',
        kind: SessionKind.SESSION_KIND_SUBAGENT,
        title: 'Worker',
        activity: ActivityState(status: SessionStatus.SESSION_STATUS_IDLE),
        updatedAtMs: now,
      ),
      Session(
        sessionId: 'branch_idle',
        agentId: 'mock',
        kind: SessionKind.SESSION_KIND_BRANCH,
        title: 'Idle Branch',
        collaboration: CollaborationSummary(parentSessionId: 'parent'),
        activity: ActivityState(status: SessionStatus.SESSION_STATUS_IDLE),
        updatedAtMs: now,
      ),
      Session(
        sessionId: 'branch_run',
        agentId: 'mock',
        kind: SessionKind.SESSION_KIND_BRANCH,
        title: 'Running Branch',
        collaboration: CollaborationSummary(parentSessionId: 'parent'),
        activity: ActivityState(status: SessionStatus.SESSION_STATUS_RUNNING),
        updatedAtMs: now,
      ),
    ]);

    final ids = scope.sessions.sortedSessions.map((s) => s.sessionId).toList();
    expect(ids, contains('parent'));
    expect(ids, contains('branch_run'));
    expect(ids, isNot(contains('sub_idle')));
    expect(ids, isNot(contains('branch_idle')));
    expect(scope.sessions.branchesFor('parent').length, equals(2));

    scope.dispose();
  });
}
