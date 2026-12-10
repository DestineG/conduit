import 'package:conduit_mobile/core/state/connection_store.dart';
import 'package:conduit_mobile/core/state/session_timeline_store.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v2/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('SessionTimelineStore routes ItemDelta ONLY to per-item ValueNotifier (zero list-level rebuilds)', () {
    final tl = SessionTimelineStore('s1');
    var listNotifications = 0;
    var itemNotifications = 0;
    tl.addListener(() => listNotifications++);

    // 1. ItemStarted is structural -> triggers list notification once
    final startRes = tl.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(1),
        itemStarted: ItemStartedEvent(
          item: Item(
            itemId: 'i1',
            kind: ItemKind.ITEM_KIND_MARKDOWN,
            status: ItemStatus.ITEM_STATUS_IN_PROGRESS,
            text: 'Hello',
          ),
        ),
      ),
    );
    expect(startRes.changed, isTrue);
    expect(startRes.structural, isTrue);
    expect(listNotifications, equals(1));

    final itemNotifier = tl.notifierForItem(tl.liveItems.first);
    itemNotifier.addListener(() => itemNotifications++);

    // 2. Streaming ItemDelta -> triggers ONLY itemNotifier, NOT list-level notifyListeners()!
    final deltaRes = tl.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(2),
        itemDelta: ItemDeltaEvent(
          itemId: 'i1',
          kind: ItemKind.ITEM_KIND_MARKDOWN,
          textDelta: ' world!',
        ),
      ),
    );
    expect(deltaRes.changed, isTrue);
    expect(deltaRes.structural, isFalse);
    expect(listNotifications, equals(1));
    expect(itemNotifications, equals(1));
    expect(itemNotifier.value.text, equals('Hello world!'));

    // 3. Duplicate seq is ignored
    final dupRes = tl.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(2),
        itemDelta: ItemDeltaEvent(
          itemId: 'i1',
          kind: ItemKind.ITEM_KIND_MARKDOWN,
          textDelta: ' duplicate',
        ),
      ),
    );
    expect(dupRes.changed, isFalse);
    expect(itemNotifier.value.text, equals('Hello world!'));

    // 4. Lightweight ItemCompleted (empty text) MUST preserve accumulated delta text!
    tl.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(3),
        itemCompleted: ItemCompletedEvent(
          item: Item(
            itemId: 'i1',
            kind: ItemKind.ITEM_KIND_MARKDOWN,
            status: ItemStatus.ITEM_STATUS_COMPLETED,
          ),
        ),
      ),
    );
    expect(tl.liveItems.first.status, equals(ItemStatus.ITEM_STATUS_COMPLETED));
    expect(tl.liveItems.first.text, equals('Hello world!'));
    expect(itemNotifier.value.text, equals('Hello world!'));

    tl.dispose();
  });

  test('TimelineHub.existingTimelineFor does not allocate or evict LRU entries', () {
    final hub = TimelineHub(
      connectionStore: ConnectionStore(store: InMemoryDeviceStore()),
    );
    expect(hub.existingTimelineFor('unopened'), isNull);
    final opened = hub.timelineFor('opened_1');
    expect(hub.existingTimelineFor('opened_1'), same(opened));
    expect(hub.existingTimelineFor('bg_other'), isNull);
    hub.dispose();
    hub.connectionStore.dispose();
  });

  test('SessionTimelineStore applies snapshot rollback and deduplicates older history pages', () {
    final tl = SessionTimelineStore('s1');
    tl.applySnapshot(
      SessionSnapshot(
        session: Session(
          sessionId: 's1',
          history: HistoryWindow(hasOlder: true, oldestCursor: 'cur_10'),
        ),
        snapshotSeq: Int64(50),
        items: [
          Item(itemId: 'live_1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Latest'),
        ],
      ),
    );
    expect(tl.lastAckedSeq, equals(Int64(50)));
    expect(tl.hasOlderHistory, isTrue);

    tl.prependOlderItems(
      [
        Item(itemId: 'old_1', kind: ItemKind.ITEM_KIND_USER_MESSAGE, text: 'First'),
        Item(itemId: 'live_1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Dup of live'),
      ],
      hasMore: false,
      nextCursor: '',
    );
    expect(tl.olderItems.length, equals(1));
    expect(tl.olderItems.first.itemId, equals('old_1'));
    expect(tl.hasOlderHistory, isFalse);

    // Snapshot with lower seq rolls back lastAckedSeq & resets olderItems cleanly
    tl.applySnapshot(
      SessionSnapshot(
        session: Session(sessionId: 's1'),
        snapshotSeq: Int64(5),
        items: [
          Item(itemId: 'fresh_1', kind: ItemKind.ITEM_KIND_MARKDOWN, text: 'Fresh'),
        ],
      ),
    );
    expect(tl.lastAckedSeq, equals(Int64(5)));
    expect(tl.olderItems, isEmpty);
    expect(tl.liveItems.single.itemId, equals('fresh_1'));

    tl.dispose();
  });
}
