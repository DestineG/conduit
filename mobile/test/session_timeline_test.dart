import 'package:conduit_mobile/core/platform/deep_link_service.dart';
import 'package:conduit_mobile/core/state/conduit_controller.dart';
import 'package:conduit_mobile/core/state/session_metadata.dart';
import 'package:conduit_mobile/core/state/session_timeline_state.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/approval.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v1/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

class _NoopDeepLink extends DeepLinkService {
  @override
  Future<void> start() async {}
}

void main() {
  group('SessionTimelineState', () {
    test('Folds ItemStarted + micro-batched ItemDelta + ItemCompleted and deduplicates seq',
        () {
      final state = SessionTimelineState(
        sessionId: 'sess-1',
        session: Session(
          sessionId: 'sess-1',
          title: 'Demo',
          status: SessionStatus.SESSION_STATUS_RUNNING,
        ),
      );

      expect(
        state.applyEvent(
          SessionEvent(
            sessionId: 'sess-1',
            seq: Int64(1),
            itemStarted: ItemStartedEvent(
              item: Item(
                itemId: 'item-1',
                kind: ItemKind.ITEM_KIND_MARKDOWN,
                status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
                text: 'Hello ',
              ),
            ),
          ),
        ),
        isTrue,
      );

      expect(
        state.applyEvent(
          SessionEvent(
            sessionId: 'sess-1',
            seq: Int64(2),
            itemDelta: ItemDeltaEvent(
              itemId: 'item-1',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              textDelta: 'Conduit!',
              isBatched: true,
            ),
          ),
        ),
        isTrue,
      );

      // Duplicate seq 2 MUST be ignored (0 duplicates)
      expect(
        state.applyEvent(
          SessionEvent(
            sessionId: 'sess-1',
            seq: Int64(2),
            itemDelta: ItemDeltaEvent(
              itemId: 'item-1',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              textDelta: 'DUPLICATE',
            ),
          ),
        ),
        isFalse,
      );

      expect(state.items.length, equals(1));
      expect(state.items.first.text, equals('Hello Conduit!'));
      expect(state.lastAckedSeq, equals(Int64(2)));

      state.applyEvent(
        SessionEvent(
          sessionId: 'sess-1',
          seq: Int64(3),
          itemCompleted: ItemCompletedEvent(
            item: Item(
              itemId: 'item-1',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              status: ItemStatus.ITEM_STATUS_COMPLETED,
            ),
          ),
        ),
      );

      expect(state.items.first.status, equals(ItemStatus.ITEM_STATUS_COMPLETED));
      expect(state.items.first.text, equals('Hello Conduit!'));
    });

    test('Applies SessionSnapshot compaction and updates approval lifecycle', () {
      final state = SessionTimelineState(sessionId: 'sess-2');
      state.applySnapshot(
        SessionSnapshot(
          session: Session(
            sessionId: 'sess-2',
            status: SessionStatus.SESSION_STATUS_WAITING_APPROVAL,
            pendingApprovalCount: 1,
          ),
          snapshotSeq: Int64(50),
          items: [
            Item(
              itemId: 'folded-1',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              status: ItemStatus.ITEM_STATUS_COMPLETED,
              text: 'Compacted summary',
            ),
          ],
          pendingApprovals: [
            Approval(
              approvalId: 'apr-1',
              sessionId: 'sess-2',
              title: 'Run rm -rf dist',
              state: ApprovalState.APPROVAL_STATE_PENDING,
              version: Int64(1),
            ),
          ],
        ),
      );

      expect(state.lastAckedSeq, equals(Int64(50)));
      expect(state.items.length, equals(1));
      expect(state.pendingApprovals.length, equals(1));

      // Event seq <= 50 ignored
      expect(
        state.applyEvent(
          SessionEvent(
            sessionId: 'sess-2',
            seq: Int64(50),
            itemStarted: ItemStartedEvent(
              item: Item(itemId: 'old', text: 'old'),
            ),
          ),
        ),
        isFalse,
      );

      // Approval resolved event at seq 51 removes pending card
      state.applyEvent(
        SessionEvent(
          sessionId: 'sess-2',
          seq: Int64(51),
          approvalResolved: ApprovalResolvedEvent(
            approval: Approval(
              approvalId: 'apr-1',
              sessionId: 'sess-2',
              state: ApprovalState.APPROVAL_STATE_APPROVED,
              version: Int64(2),
              resolvedBy: 'desktop',
            ),
          ),
        ),
      );

      expect(state.pendingApprovals, isEmpty);
      expect(state.resolvedApprovals.first.resolvedBy, equals('desktop'));
      expect(
        state.session?.status,
        equals(SessionStatus.SESSION_STATUS_RUNNING),
      );
    });

    test('P0-2: applySnapshot unconditionally rolls back lastAckedSeq when headSeq regresses',
        () {
      final state = SessionTimelineState(
        sessionId: 'sess-rollback',
        initialLastSeq: Int64(100),
      );

      // Gateway DB was rebuilt so new snapshotSeq is 12 (< 100).
      state.applySnapshot(
        SessionSnapshot(
          session: Session(sessionId: 'sess-rollback'),
          snapshotSeq: Int64(12),
          items: [
            Item(
              itemId: 'item-12',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              text: 'Rehydrated item',
            ),
          ],
        ),
      );

      expect(state.lastAckedSeq, equals(Int64(12)));

      // Subsequent event at seq=13 MUST NOT be silently dropped!
      final applied = state.applyEvent(
        SessionEvent(
          sessionId: 'sess-rollback',
          seq: Int64(13),
          itemStarted: ItemStartedEvent(
            item: Item(
              itemId: 'item-13',
              kind: ItemKind.ITEM_KIND_MARKDOWN,
              text: 'Fresh live event',
            ),
          ),
        ),
      );
      expect(applied, isTrue);
      expect(state.lastAckedSeq, equals(Int64(13)));
      expect(state.liveItems.length, equals(2));
    });

    test('P0-4: olderItems pagination stays separate from liveItems and preserves lastAckedSeq',
        () {
      final state = SessionTimelineState(
        sessionId: 'sess-page',
        session: Session(
          sessionId: 'sess-page',
          capabilities: Capabilities(extensions: ['conduit.history.v1']),
          metadataJson:
              '{"has_older_history":true,"oldest_cursor":"off:4096","project_id":"p1","project_name":"Tools","session_category":"user"}',
        ),
      );

      state.applySnapshot(
        SessionSnapshot(
          session: state.session!,
          snapshotSeq: Int64(40),
          items: [
            Item(itemId: 'hot-1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Hot 1'),
          ],
        ),
      );

      expect(state.supportsHistoryPagination, isTrue);
      expect(state.hasOlderHistory, isTrue);
      expect(state.oldestCursor, equals('off:4096'));

      // Page 1 (closest to hot zone): [old-3, old-4] + duplicate hot-1
      state.prependOlderItems(
        [
          Item(itemId: 'old-3', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Old 3'),
          Item(itemId: 'old-4', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Old 4'),
          Item(itemId: 'hot-1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Dup'),
        ],
        hasMore: true,
        nextCursor: 'off:2048',
      );
      // Page 2 (even older): [old-1, old-2]
      state.prependOlderItems(
        [
          Item(itemId: 'old-1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Old 1'),
          Item(itemId: 'old-2', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Old 2'),
        ],
        hasMore: false,
        nextCursor: 'off:0',
      );

      expect(state.lastAckedSeq, equals(Int64(40))); // untouched
      expect(
        state.olderItems.map((e) => e.itemId).toList(),
        equals(['old-1', 'old-2', 'old-3', 'old-4']),
      );
      expect(state.liveItems.map((e) => e.itemId).toList(), equals(['hot-1']));
      expect(state.hasOlderHistory, isFalse);

      // Normal reconnect snapshot at seq=45 preserves olderItems
      state.applySnapshot(
        SessionSnapshot(
          session: state.session!,
          snapshotSeq: Int64(45),
          items: [
            Item(itemId: 'hot-1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Hot 1'),
          ],
        ),
      );
      expect(state.olderItems.length, equals(4));

      // Regression snapshot at seq=10 resets olderItems
      state.applySnapshot(
        SessionSnapshot(
          session: state.session!,
          snapshotSeq: Int64(10),
          items: [
            Item(itemId: 'reset-1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Reset'),
          ],
        ),
      );
      expect(state.olderItems, isEmpty);
      expect(state.lastAckedSeq, equals(Int64(10)));
    });

    test('SessionMetadata parses all standard keys cleanly', () {
      final meta = SessionMetadata.parse(
        '{"project_id":"proj-1","project_name":"Workspace","session_category":"background","starred":true,"conversation_group_id":"grp-9","readonly_hint":"只读","has_older_history":true,"oldest_cursor":"off:128","activity_label":"等待子代理执行 (2)","active_subagents":2}',
      );
      expect(meta.projectId, equals('proj-1'));
      expect(meta.projectName, equals('Workspace'));
      expect(meta.isBackground, isTrue);
      expect(meta.starred, isTrue);
      expect(meta.conversationGroupId, equals('grp-9'));
      expect(meta.readonlyHint, equals('只读'));
      expect(meta.hasOlderHistory, isTrue);
      expect(meta.oldestCursor, equals('off:128'));
      expect(meta.activityLabel, equals('等待子代理执行 (2)'));
      expect(meta.activeSubagents, equals(2));
    });

    test('ConduitController ref-counted attachSession / detachSession', () async {
      final ctrl = ConduitController(
        store: InMemoryDeviceStore(),
        deepLinkService: _NoopDeepLink(),
      );
      await ctrl.initialize();

      await ctrl.attachSession('sess-ref');
      expect(ctrl.attachRefCount('sess-ref'), equals(1));
      await ctrl.attachSession('sess-ref');
      expect(ctrl.attachRefCount('sess-ref'), equals(2));

      await ctrl.detachSession('sess-ref');
      expect(ctrl.attachRefCount('sess-ref'), equals(1));
      await ctrl.detachSession('sess-ref');
      expect(ctrl.attachRefCount('sess-ref'), equals(0));

      ctrl.dispose();
    });

    test('ConduitController.sortedSessions hides child subagents unless pendingApprovalCount > 0 while preserving sessionById',
        () async {
      final ctrl = ConduitController(
        store: InMemoryDeviceStore(),
        deepLinkService: _NoopDeepLink(),
      );
      await ctrl.initialize();

      ctrl.seedSessionsForTest([
        Session(
          sessionId: 'parent-1',
          title: 'Top-Level Session',
          status: SessionStatus.SESSION_STATUS_IDLE,
          updatedAtMs: Int64(100),
        ),
        Session(
          sessionId: 'child-idle',
          parentSessionId: 'parent-1',
          title: 'Idle Subagent',
          status: SessionStatus.SESSION_STATUS_RUNNING,
          pendingApprovalCount: 0,
          updatedAtMs: Int64(200),
        ),
        Session(
          sessionId: 'child-approval',
          parentSessionId: 'parent-1',
          title: 'Subagent Waiting Approval',
          status: SessionStatus.SESSION_STATUS_WAITING_APPROVAL,
          pendingApprovalCount: 1,
          updatedAtMs: Int64(300),
        ),
      ]);

      final visibleIds = ctrl.sortedSessions.map((s) => s.sessionId).toList();
      expect(visibleIds, equals(['child-approval', 'parent-1']));
      expect(visibleIds, isNot(contains('child-idle')));

      // All sessions including hidden subagent remain addressable for detail jump
      expect(ctrl.sessionById('child-idle')?.title, equals('Idle Subagent'));
      expect(ctrl.sessionById('child-approval')?.pendingApprovalCount, equals(1));
      expect(ctrl.sessionById('parent-1')?.title, equals('Top-Level Session'));

      ctrl.dispose();
    });

    test('Track 1: running interactive branch floats in sortedSessions while idle branch stays tucked under branchesFor',
        () async {
      final ctrl = ConduitController(
        store: InMemoryDeviceStore(),
        deepLinkService: _NoopDeepLink(),
      );
      await ctrl.initialize();

      ctrl.seedSessionsForTest([
        Session(
          sessionId: 'parent-main',
          title: 'Main Session',
          status: SessionStatus.SESSION_STATUS_IDLE,
          updatedAtMs: Int64(100),
          metadataJson: '{"branch_count":2,"active_branch_count":1}',
        ),
        Session(
          sessionId: 'branch-running',
          parentSessionId: 'parent-main',
          title: 'Active Branch',
          status: SessionStatus.SESSION_STATUS_RUNNING,
          updatedAtMs: Int64(300),
          metadataJson:
              '{"child_kind":"branch","parent_title":"Main Session","activity_label":"等待子代理执行 (1)"}',
        ),
        Session(
          sessionId: 'branch-idle',
          parentSessionId: 'parent-main',
          title: 'Idle Branch',
          status: SessionStatus.SESSION_STATUS_IDLE,
          updatedAtMs: Int64(200),
          metadataJson: '{"child_kind":"branch","parent_title":"Main Session"}',
        ),
      ]);

      final visibleIds = ctrl.sortedSessions.map((s) => s.sessionId).toList();
      expect(visibleIds, equals(['branch-running', 'parent-main']));
      expect(visibleIds, isNot(contains('branch-idle')));

      final branches = ctrl.branchesFor('parent-main');
      expect(
        branches.map((b) => b.sessionId).toList(),
        equals(['branch-running', 'branch-idle']),
      );

      ctrl.dispose();
    });

    test('Track 2: SessionControlsChangedEvent updates activeModel, activeSettings, and controlRevision',
        () {
      final state = SessionTimelineState(
        sessionId: 'sess-ctrl',
        session: Session(sessionId: 'sess-ctrl', modelName: 'old-model'),
      );
      final applied = state.applyEvent(
        SessionEvent(
          sessionId: 'sess-ctrl',
          seq: Int64(5),
          sessionControlsChanged: SessionControlsChangedEvent(
            activeModel: ModelSelection(
              modelId: 'model-pro',
              reasoningEffort: 'high',
              displayLabel: 'Model Pro · High',
            ),
            activeSettings: [
              SettingValue(
                key: 'permission_mode',
                value: 'ask',
                displayLabel: 'Ask Every Time',
              ),
            ],
            controlRevision: 'rev-42',
          ),
        ),
      );
      expect(applied, isTrue);
      expect(state.session?.activeModel.modelId, equals('model-pro'));
      expect(state.session?.activeModel.reasoningEffort, equals('high'));
      expect(state.session?.controlRevision, equals('rev-42'));
      expect(state.session?.activeSettings.first.value, equals('ask'));
    });
  });
}
