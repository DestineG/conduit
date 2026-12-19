part of 'mobile_v33_test.dart';

void _auditRegressions() {
  test('pull flushes the draft and preserves typing during the RPC', () async {
    final conn = _Connection();
    final scope = _makeScope(conn);
    final c = scope.composer;
    c.setLocalText('s', 'before');
    final pending = scope.commands.pullQueueItemToDraft(
      sessionId: 's',
      itemId: 'q',
    );
    expect(conn.pulling.isCompleted, isFalse);
    conn.put.complete(
      CommandResult(
        ok: true,
        putDraft: PutDraftResponse(
          draft: SessionDraft(sessionId: 's', text: 'before', rev: Int64(3)),
        ),
      ),
    );
    expect((await conn.pulling.future).baseDraftRev, Int64(3));
    c.setLocalText('s', 'before plus typing');
    conn.pull.complete(
      CommandResult(
        ok: true,
        pullQueueItemToDraft: PullQueueItemToDraftResponse(
          draft: SessionDraft(
            sessionId: 's',
            text: 'before\nqueued',
            rev: Int64(4),
          ),
        ),
      ),
    );
    await pending;
    expect(c.textFor('s'), 'before plus typing');
    expect(c.isDirtyFor('s'), isTrue);
    expect(c.adoptedBaseRevFor('s'), Int64(3));
    expect(c.draftRevFor('s'), Int64(4));
  });

  testWidgets('token KPIs use compact units', (tester) async {
    await tester.pumpWidget(
      app(
        Scaffold(
          body: UsageTrendChart(
            report: UsageStatsReport(
              totalTokens: Int64(128400000),
              inputTokens: Int64(42100),
              outputTokens: Int64(950),
            ),
          ),
        ),
      ),
    );
    for (final value in ['128.4M', '42.1K', '950']) {
      expect(find.text(value), findsOneWidget);
    }
  });
  test('attachment changes invalidate restoration even after removal', () {
    final c = _makeScope().composer;
    c.setLocalText('s', 'old');
    c.clearLocal('s');
    final after = c.editGenFor('s');
    c.addAttachments('s', [
      LocalPendingAttachment(
        id: 'file',
        filename: 'new',
        mimeType: 'text/plain',
        sizeBytes: 3,
        isImage: false,
      ),
    ]);
    expect(c.editGenFor('s'), after + 1);
    c.removeAttachment('s', 'file');
    expect(c.editGenFor('s'), after + 2);
    c.reconcileSubmittedDraft(
      's',
      SessionDraft(rev: Int64(4)),
      submittedText: 'old',
    );
    expect(c.adoptedBaseRevFor('s'), Int64.ZERO);
    c.clearLocal('s');
    c.reconcileSubmittedDraft(
      's',
      SessionDraft(rev: Int64(5)),
      submittedText: 'old',
    );
    expect(c.adoptedBaseRevFor('s'), Int64(5));
  });

  testWidgets('composer waits for the current account default model', (
    tester,
  ) async {
    final scope = _makeScope();
    scope.sessions
        .mirrorFor('s')
        .applyDetail(
          SessionDetail(
            row: SessionRow(sessionId: 's', agentId: 'a', accountId: 'B'),
            capabilities: Capabilities(sendMessage: true),
          ),
        );
    void putModel(String id) => scope.controls.debugPutCatalog(
      'a',
      ControlCatalog(
        accountId: id,
        models: [ModelDescriptor(modelId: 'model-$id', isDefault: true)],
      ),
      sessionId: 's',
      accountId: id,
    );

    putModel('A');
    await tester.pumpWidget(
      app(SessionDetailPage(scope: scope, sessionId: 's')),
    );
    expect(find.byKey(const Key('control_model_pill')), findsNothing);
    putModel('B');
    await tester.pump();
    expect(find.text('model-B'), findsOneWidget);
    expect(find.text('model-A'), findsNothing);
    await tester.pumpWidget(const SizedBox.shrink());
  });

  test('only built-in commands cross account boundaries', () {
    final cache = _makeScope().controls;
    cache.debugPutCatalog(
      'a',
      ControlCatalog(
        accountId: 'A',
        models: [ModelDescriptor(modelId: 'private', isDefault: true)],
        settings: [SettingDescriptor(key: 'mode', defaultValue: 'private')],
        slashCommands: [
          SlashCommand(
            name: 'goal',
            available: true,
            source: SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN,
          ),
          SlashCommand(
            name: 'private',
            available: true,
            source: SlashCommandSource.SLASH_COMMAND_SOURCE_USER_SKILL,
          ),
        ],
        quotaWindows: [QuotaWindow(windowId: 'secret')],
      ),
      accountId: 'A',
      sessionId: 's',
    );
    for (final (sid, id) in [('s', 'B'), ('other', 'B'), ('s', '')]) {
      final cat = cache.cachedCatalogWithFallback(
        'a',
        sessionId: sid,
        accountId: id,
      )!;
      expect(cat.accountId, id);
      expect(cat.models, isEmpty);
      expect(cat.settings, isEmpty);
      expect(cat.quotaWindows, isEmpty);
      expect(cat.slashCommands.single.name, 'goal');
      expect(cache.cachedCatalog('a', sessionId: sid, accountId: id), isNull);
    }
    final exact = cache.cachedCatalogWithFallback(
      'a',
      accountId: 'A',
      sessionId: 's',
    )!;
    expect(exact.models.single.modelId, 'private');
    expect(exact.models.single.isDefault, isTrue);
    expect(exact.settings.single.defaultValue, 'private');
    expect(exact.quotaWindows, isNotEmpty);
    expect(exact.slashCommands, hasLength(2));
  });

  test(
    'unseen remote edits and merged saves never become the submit base',
    () async {
      for (final preparing in [false, true]) {
        final conn = _Connection();
        final c = _makeScope(conn).composer;
        c.applyServerDraft(
          SessionDraft(sessionId: 's', text: 'start', rev: Int64.ONE),
        );
        c.setLocalText('s', 'local');
        c.setComposingIme('s', true);
        final put = c.flushDraft('s');
        final ready = preparing ? c.prepareForSubmit('s') : null;
        c.applyServerDraft(
          SessionDraft(sessionId: 's', text: 'peer', rev: Int64(2)),
        );
        conn.put.complete(
          CommandResult(
            ok: true,
            putDraft: PutDraftResponse(
              merged: true,
              draft: SessionDraft(
                text: preparing ? 'peer and local' : '',
                rev: Int64(3),
              ),
            ),
          ),
        );
        await put;
        await ready;
        expect(c.draftRevFor('s'), Int64(3));
        expect(c.adoptedBaseRevFor('s'), Int64.ONE);
        expect(c.textFor('s'), 'local');
        expect(c.isDirtyFor('s'), isTrue);
      }
    },
  );

  testWidgets('failed submit respects typing even if erased', (tester) async {
    final conn = _Connection()..submit = Completer<CommandResult>();
    final scope = _makeScope(conn);
    final row = SessionRow(sessionId: 's', agentId: 'a', actionMask: 63);
    scope.directory.applySnapshot(DirectorySnapshot(sessions: [row]));
    scope.sessions
        .mirrorFor('s')
        .applyDetail(
          SessionDetail(
            row: row,
            capabilities: Capabilities(sendMessage: true),
          ),
        );
    await tester.pumpWidget(
      app(SessionDetailPage(scope: scope, sessionId: 's')),
    );
    final editor = find.byKey(const Key('prompt_input_field'));
    await tester.enterText(editor, 'old');
    await tester.pump();
    await tester.tap(find.byKey(const Key('prompt_send_button')));
    await tester.pump();
    expect(scope.composer.textFor('s'), isEmpty);
    await tester.enterText(editor, 'new');
    await tester.enterText(editor, '');
    conn.submit!.complete(CommandResult(ok: false));
    await tester.pump();
    expect(scope.composer.textFor('s'), isEmpty);
    await tester.pumpWidget(const SizedBox());
  });
}
