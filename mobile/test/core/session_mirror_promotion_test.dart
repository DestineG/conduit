import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  for (final delta in [false, true]) {
    test(
      'S4R23 older answer stays above the next turn after ${delta ? "delta" : "upsert"}',
      () {
        final mirror = SessionMirror('s');
        addTearDown(mirror.dispose);
        expect(
          mirror.applySnapshot(
            SessionSnapshot(
              snapshotSeq: Int64.ONE,
              detail: SessionDetail(
                row: SessionRow(sessionId: 's'),
                headSeq: Int64.ONE,
              ),
              items: [
                Item(itemId: 'q', turnId: 'next', text: 'new question'),
                Item(itemId: 'b', turnId: 'next', text: 'new answer'),
              ],
            ),
          ),
          isTrue,
        );
        expect(mirror.markReplayComplete(Int64.ONE), isTrue);
        mirror.prependOlderItems(
          [
            Item(itemId: 'p', turnId: 'first', text: 'old question'),
            Item(itemId: 'a', turnId: 'first', text: 'old'),
            Item(itemId: 'detail', turnId: 'first', text: 'detail'),
          ],
          hasMore: false,
          nextCursor: '',
        );
        final event = SessionEvent(sessionId: 's', seq: Int64(2));
        if (delta) {
          event.itemDelta = ItemDeltaEvent(itemId: 'a', textDelta: ' answer');
        } else {
          event.itemUpsert = ItemUpsertEvent(
            item: Item(itemId: 'a', turnId: 'first', text: 'old answer'),
          );
        }
        expect(mirror.applyEvent(event).changed, isTrue);
        expect(
          [...mirror.olderItems, ...mirror.liveItems].map((row) => row.text),
          [
            'old question',
            'old answer',
            'detail',
            'new question',
            'new answer',
          ],
        );
        mirror.applyEvent(
          SessionEvent(
            sessionId: 's',
            seq: Int64(3),
            itemDelta: ItemDeltaEvent(itemId: 'b', textDelta: '!'),
          ),
        );
        expect(mirror.liveItems.last.text, 'new answer!');
      },
    );
  }

  for (final pageFirst in [true, false]) {
    test(
      'one timeline row when ${pageFirst ? "page" : "live event"} arrives first',
      () {
        final mirror = SessionMirror('s');
        addTearDown(mirror.dispose);
        expect(
          mirror.applySnapshot(
            SessionSnapshot(
              snapshotSeq: Int64.ONE,
              detail: SessionDetail(
                row: SessionRow(sessionId: 's'),
                headSeq: Int64.ONE,
              ),
            ),
          ),
          isTrue,
        );
        expect(mirror.markReplayComplete(Int64.ONE), isTrue);
        void page() => mirror.prependOlderItems(
          [Item(itemId: 'a', text: 'old')],
          hasMore: false,
          nextCursor: '',
        );
        if (pageFirst) page();
        final result = mirror.applyEvent(
          SessionEvent(
            sessionId: 's',
            seq: Int64(2),
            itemUpsert: ItemUpsertEvent(
              item: Item(itemId: 'a', text: 'new'),
            ),
          ),
        );
        if (!pageFirst) page();
        expect(result.changed, isTrue);
        expect(mirror.olderItems, isEmpty);
        expect(mirror.liveItems.single.text, 'new');
        expect(mirror.lastAckedSeq, Int64(2));
      },
    );
  }
}
