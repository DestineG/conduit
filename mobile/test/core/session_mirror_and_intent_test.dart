import 'dart:async';

import 'package:conduit_mobile/core/intent/composer_local.dart';
import 'package:conduit_mobile/core/intent/intent_ledger.dart';
import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/link/link_store.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/core/storage/device_store.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('SessionMirror routes ItemDelta ONLY to per-item ValueNotifier and preserves text on lightweight ItemUpsert', () {
    final m = SessionMirror('s1');
    var listNotifs = 0;
    var itemNotifs = 0;
    m.addListener(() => listNotifs++);

    final startRes = m.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(1),
        itemUpsert: ItemUpsertEvent(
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
    expect(listNotifs, equals(1));

    final itemNotifier = m.notifierForItem(m.liveItems.first);
    itemNotifier.addListener(() => itemNotifs++);

    // Streaming delta -> ZERO list rebuilds!
    final deltaRes = m.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(2),
        itemDelta: ItemDeltaEvent(
          itemId: 'i1',
          kind: ItemKind.ITEM_KIND_MARKDOWN,
          textDelta: ' v3!',
        ),
      ),
    );
    expect(deltaRes.changed, isTrue);
    expect(deltaRes.structural, isFalse);
    expect(listNotifs, equals(1));
    expect(itemNotifs, equals(1));
    expect(itemNotifier.value.text, equals('Hello v3!'));

    // Lightweight terminal ItemUpsert with empty text preserves delta text
    m.applyEvent(
      SessionEvent(
        sessionId: 's1',
        seq: Int64(3),
        itemUpsert: ItemUpsertEvent(
          item: Item(
            itemId: 'i1',
            kind: ItemKind.ITEM_KIND_MARKDOWN,
            status: ItemStatus.ITEM_STATUS_COMPLETED,
          ),
        ),
      ),
    );
    expect(m.liveItems.first.status, equals(ItemStatus.ITEM_STATUS_COMPLETED));
    expect(m.liveItems.first.text, equals('Hello v3!'));
    m.dispose();
  });

  test('SessionMirrorHub.existingFor does not allocate or evict LRU entries', () {
    final link = LinkStore(store: InMemoryDeviceStore());
    final hub = SessionMirrorHub(linkStore: link);
    expect(hub.existingFor('unopened'), isNull);
    final opened = hub.mirrorFor('opened_1');
    expect(hub.existingFor('opened_1'), same(opened));
    expect(hub.existingFor('other'), isNull);
    hub.dispose();
    link.dispose();
  });

  test('IntentLedger overlays in-flight submits and retires cleanly on reconcileHostRev', () {
    final ledger = IntentLedger();
    ledger.addInFlight(
      PendingSubmitIntent(
        cmdId: 'c1',
        sessionId: 's1',
        text: 'Run tests',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        createdAtMs: 1000,
      ),
    );
    expect(ledger.pendingForSession('s1').length, equals(1));

    ledger.markApplied(
      'c1',
      appliedRev: Int64(50),
      disposition: SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING,
      currentHostRev: Int64(49),
    );
    // Still visible until mirror reaches rev 50
    expect(ledger.pendingForSession('s1').length, equals(1));

    ledger.reconcileHostRev(Int64(50));
    expect(ledger.pendingForSession('s1'), isEmpty);

    // Race case: USER_MESSAGE arrives while SubmitInput is still inFlight ->
    // FIFO retires ONLY 1 matching entry and records turnId!
    ledger.addInFlight(
      PendingSubmitIntent(
        cmdId: 'c_dup1',
        sessionId: 's1',
        text: '继续',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        createdAtMs: 1100,
      ),
    );
    ledger.addInFlight(
      PendingSubmitIntent(
        cmdId: 'c_dup2',
        sessionId: 's1',
        text: '继续',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        createdAtMs: 1200,
      ),
    );
    ledger.reconcileUserMessageEvent(
      sessionId: 's1',
      turnId: 'turn_99',
      text: '继续',
    );
    expect(ledger.pendingForSession('s1').map((e) => e.cmdId), equals(['c_dup2']));

    // Even if appliedRev > currentHostRev, matching seen turnId retires immediately
    ledger.markApplied(
      'c_dup2',
      appliedRev: Int64(999),
      disposition: SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING,
      turnId: 'turn_99',
      currentHostRev: Int64(50),
    );
    expect(ledger.pendingForSession('s1'), isEmpty);

    // Failed intent stays until dismissed
    ledger.addInFlight(
      PendingSubmitIntent(
        cmdId: 'c2',
        sessionId: 's1',
        text: 'Retry me',
        mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        createdAtMs: 2000,
      ),
    );
    ledger.markFailed('c2', 'network timeout');
    expect(ledger.pendingForSession('s1').single.state, equals(PendingIntentState.failed));
    ledger.dismiss('c2');
    expect(ledger.pendingForSession('s1'), isEmpty);
    ledger.dispose();
  });

  test('ComposerLocal respects IME guard, defers overwrite when dirty, and adopts server drafts when clean', () {
    final composer = ComposerLocal(
      connectionGetter: () => null,
      debounceDuration: const Duration(milliseconds: 800),
    );
    String? syncedText;
    composer.onTextSyncedFromServer = (_, text, {merged = false}) {
      syncedText = text;
    };

    // Clean state adopts server draft silently
    composer.applyServerDraft(
      SessionDraft(sessionId: 's1', rev: Int64(2), text: 'from desktop'),
    );
    expect(composer.textFor('s1'), equals('from desktop'));
    expect(composer.draftRevFor('s1'), equals(Int64(2)));
    expect(syncedText, equals('from desktop'));

    // Local edit marks dirty -> incoming server draft does NOT clobber local typing
    composer.setLocalText('s1', 'typing on phone', scheduleSync: false);
    expect(composer.isDirtyFor('s1'), isTrue);
    composer.applyServerDraft(
      SessionDraft(sessionId: 's1', rev: Int64(3), text: 'desktop edit'),
    );
    expect(composer.textFor('s1'), equals('typing on phone'));

    // Force adopt (e.g. after PullQueueItemToDraft) replaces cleanly
    composer.applyServerDraft(
      SessionDraft(sessionId: 's1', rev: Int64(4), text: 'pulled item'),
      forceAdopt: true,
    );
    expect(composer.textFor('s1'), equals('pulled item'));
    expect(composer.isDirtyFor('s1'), isFalse);
    composer.dispose();
  });

  test('ComposerLocal filters self-device echo and advances serverDraftRev while typing during in-flight PutDraft', () async {
    final putCompleter = Completer<CommandResult>();
    final fakeConn = _FakeDraftConnection(putCompleter);
    final composer = ComposerLocal(
      connectionGetter: () => fakeConn,
      selfDeviceIdGetter: () => 'dev_self',
      debounceDuration: const Duration(milliseconds: 50),
    );

    // Self-device echo advances rev only without overwriting local text
    composer.setLocalText('s1', 'local draft', scheduleSync: false);
    composer.applyServerDraft(
      SessionDraft(
        sessionId: 's1',
        rev: Int64(2),
        text: 'stale echo',
        updatedByDevice: 'dev_self',
      ),
    );
    expect(composer.textFor('s1'), equals('local draft'));
    expect(composer.draftRevFor('s1'), equals(Int64(2)));

    // Start flushing "abc", then user keeps typing "abcd" before ACK arrives
    composer.setLocalText('s1', 'abc', scheduleSync: false);
    final flushFuture = composer.flushDraft('s1');
    composer.setLocalText('s1', 'abcd', scheduleSync: false);

    putCompleter.complete(
      CommandResult(
        ok: true,
        putDraft: PutDraftResponse(
          merged: false,
          draft: SessionDraft(sessionId: 's1', rev: Int64(3), text: 'abc'),
        ),
      ),
    );
    await flushFuture;

    // serverDraftRev MUST advance to 3 even though user kept typing, preventing self-conflict!
    expect(composer.draftRevFor('s1'), equals(Int64(3)));
    expect(composer.textFor('s1'), equals('abcd'));
    expect(composer.isDirtyFor('s1'), isTrue);
    composer.dispose();
  });
}

class _FakeDraftConnection extends ConduitConnection {
  _FakeDraftConnection(this.nextResult);
  final Completer<CommandResult> nextResult;

  @override
  bool get isConnected => true;

  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) =>
      nextResult.future;
}
