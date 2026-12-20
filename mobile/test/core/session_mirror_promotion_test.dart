import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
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
