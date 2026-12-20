import 'dart:io';

import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/core/mirror/session_mirror.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/sources.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/wire/v1/wire.pb.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';

const _agent = 'codex';

String _usageEvent(int tokens) =>
    '{"type":"event_msg","timestamp":"${DateTime.now().toUtc().toIso8601String()}",'
    '"payload":{"type":"token_count","info":{"last_token_usage":'
    '{"input_tokens":$tokens}}}}\n';

Future<void> checkExternalSources(ConduitConnection c, Directory root) async {
  final external = await root.createTemp('external-');
  final sessions = await Directory('${external.path}/sessions').create();
  final rollout = await File('${sessions.path}/rollout-test.jsonl')
      .writeAsString(
        '{"type":"session_meta","payload":{"id":"example","source":"cli"}}\n'
        '{"type":"response_item","payload":{"type":"message","role":"user",'
        '"content":[{"text":"External conversation"}]}}\n'
        '${_usageEvent(3)}',
      );
  final list = await c.sendCommandOrThrow(
    Command(listDataSources: ListDataSourcesRequest(agentId: _agent)),
  );
  final before = list.listDataSources.state;
  final standard = before.sources.singleWhere(
    (d) => d.kind == SourceKind.SOURCE_KIND_STANDARD,
  );
  expect(standard.sessionsEnabled && standard.usageEnabled, isTrue);
  final added = await c.sendCommandOrThrow(
    Command(
      setDataSources: SetDataSourcesRequest(
        agentId: _agent,
        expectedConfigRev: before.configRev,
        add: [CustomSource(root: external.path, usageEnabled: true)],
      ),
    ),
  );
  final after = added.setDataSources.state;
  expect(after.configRev, greaterThan(before.configRev));
  final source = after.sources.singleWhere(
    (d) => d.kind == SourceKind.SOURCE_KIND_CUSTOM,
  );
  expect(source.readOnly, isTrue);
  expect(source.sessionsEnabled, isFalse);
  expect(source.usageEnabled, isTrue);

  Command select(Int64 rev, {bool sessions = false}) => Command(
    setDataSources: SetDataSourcesRequest(
      agentId: _agent,
      expectedConfigRev: rev,
      selections: [
        SourceSelection(
          sourceId: source.sourceId,
          sessionsEnabled: sessions,
          usageEnabled: false,
        ),
      ],
    ),
  );
  final stale = await c.sendCommand(select(before.configRev));
  expect(stale.error.code, ErrorCode.ERROR_CODE_CONFLICT);

  Future<List<SessionRow>> visible() async {
    final result = await c.sendCommandOrThrow(
      Command(getDirectorySnapshot: GetDirectorySnapshotRequest()),
    );
    return result.getDirectorySnapshot.snapshot.sessions
        .where((s) => s.sourceId == source.sourceId)
        .toList();
  }

  Future<int> total(String id) async {
    final result = await c.sendCommandOrThrow(
      Command(
        getUsageStats: GetUsageStatsRequest(
          range: 'all',
          agentIdFilter: _agent,
          sourceIdFilter: id,
        ),
      ),
    );
    final report = result.getUsageStats.report;
    expect(report.sourceIdFilter, id);
    return report.totalTokens.toInt();
  }

  Future<void> waitForScan(int expected) async {
    final clock = Stopwatch()..start();
    var actual = await total(source.sourceId);
    while (actual < expected && clock.elapsed < const Duration(seconds: 10)) {
      await Future<void>.delayed(const Duration(milliseconds: 150));
      actual = await total(source.sourceId);
    }
    expect(actual, expected);
  }

  await waitForScan(3);
  await rollout.writeAsString(_usageEvent(4), mode: FileMode.append);
  await waitForScan(7);
  expect(await total(standard.sourceId), 0);
  expect(await visible(), isEmpty);
  final quota = await c.sendCommandOrThrow(
    Command(refreshAgentQuota: RefreshAgentQuotaRequest(agentId: _agent)),
  );
  expect(quota.refreshAgentQuota.agent.agentId, _agent);
  expect(
    quota.refreshAgentQuota.agent.quota.signal,
    QuotaSignal.QUOTA_SIGNAL_LOCAL,
  );

  final changed = await c.sendCommandOrThrow(
    select(after.configRev, sessions: true),
  );
  final result = changed.setDataSources;
  expect(result.retractedUsageRows, Int64(2));
  expect(await total(source.sourceId), 0);
  expect(await total(''), 0);
  // The gateway may defer discovery to its background scan.
  final clock = Stopwatch()..start();
  var rows = await visible();
  while (rows.isEmpty && clock.elapsed < const Duration(seconds: 10)) {
    await Future<void>.delayed(const Duration(milliseconds: 150));
    rows = await visible();
  }
  final row = rows.single;
  expect(row.sourceReadOnly, isTrue);
  expect(row.title, 'External conversation');

  // Use the real directory row for the mobile draft guard, then bypass
  // the UI and verify that the gateway independently rejects writes.
  final sid = row.sessionId;
  final mirror = SessionMirror(sid)..updateRowFromDirectory(row);
  addTearDown(mirror.dispose);
  mirror.applyDraft(SessionDraft(sessionId: sid, text: 'edit'));
  expect(mirror.draft, isNull);
  for (final command in [
    Command(
      putDraft: PutDraftRequest(sessionId: sid, text: 'edit'),
    ),
    Command(
      submitInput: SubmitInputRequest(sessionId: sid, text: 'send'),
    ),
  ]) {
    final denied = await c.sendCommand(command);
    expect(denied.error.code, ErrorCode.ERROR_CODE_FORBIDDEN);
  }

  await c.sendCommandOrThrow(select(result.state.configRev));
  expect(await visible(), isEmpty);
}
