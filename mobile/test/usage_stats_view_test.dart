import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:conduit_mobile/features/usage/usage_stats_view.dart';
import 'package:conduit_mobile/features/usage/usage_trend_chart.dart';
import 'package:conduit_mobile/widgets/conduit_segmented.dart';
import 'package:fixnum/fixnum.dart';

import 'package:conduit_mobile/core/link/conduit_connection.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/command.pb.dart';

class _Cache extends ConduitConnection {
  @override
  bool get isConnected => true;
  String filter = '';
  @override
  Future<CommandResult> sendCommand(
    Command command, {
    Duration timeout = const Duration(seconds: 25),
  }) async {
    final r = command.getUsageStats;
    final range = r.range,
        agentIdFilter = r.agentIdFilter,
        sourceIdFilter = r.sourceIdFilter;
    filter = '$agentIdFilter/$sourceIdFilter';
    return CommandResult(
      ok: true,
      getUsageStats: GetUsageStatsResponse(
        report: UsageStatsReport(
          range: range,
          agentIdFilter: agentIdFilter,
          sourceIdFilter: sourceIdFilter,
          totalTokens: Int64(700),
          inputTokens: Int64(70),
          cacheReadTokens: Int64(630),
          calls: Int64(7),
          buckets: [
            for (int i = 0; i < (range == '7d' ? 7 : 30); i++)
              UsageBucket(
                label: '12-${12 + i}',
                inputTokens: Int64(10),
                cacheReadTokens: Int64(90),
                totalTokens: Int64(100),
              ),
          ],
          byModel: [
            for (var i = 0; i < 2; i++)
              ModelUsageBreakdown(
                agentId: 'codex',
                modelId: 'merged',
                displayLabel: 'Shared model',
                calls: Int64(2),
                inputTokens: Int64(35),
                cacheReadTokens: Int64(315),
              ),
          ],
          bySource: [
            for (final id in ['a', 'b'])
              SourceUsageSummary(
                sourceId: id,
                agentId: 'codex',
                label: id == 'b' ? 'Codex · 历史配置' : 'Work',
                totalTokens: Int64(350),
              ),
          ],
          topSessions: [
            SessionUsageSummary(
              sessionId: 'gone',
              title: 'Gone',
              sourceId: 'a',
            ),
            SessionUsageSummary(sessionId: 'archived', title: 'Archive'),
          ],
        ),
      ),
    );
  }
}

void main() {
  for (final size in [
    const Size(320, 480),
    const Size(480, 320),
    const Size(412, 915),
    const Size(915, 412),
  ]) {
    for (final dark in [true, false]) {
      testWidgets('daily layout, interaction and filters $size dark=$dark', (
        t,
      ) async {
        await t.binding.setSurfaceSize(size);
        addTearDown(() => t.binding.setSurfaceSize(null));
        final scope = ConduitAppScope();
        addTearDown(scope.dispose);
        final cache = _Cache();
        scope.link.debugSetConnectionState(connection: cache);
        scope.agents.applySnapshot([
          AgentRow(agentId: 'codex', usageSourceCount: 2),
          AgentRow(agentId: 'antigravity', usageSourceCount: 1),
        ]);
        scope.directory.upsertSessionRow(
          SessionRow(
            sessionId: 'archived',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            archived: true,
          ),
        );
        await t.pumpWidget(
          MaterialApp(
            theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
            home: Scaffold(body: UsageStatsView(scope: scope)),
          ),
        );
        await t.pumpAndSettle();
        Future<void> tap(String label) async {
          final f = find.text(label);
          await t.ensureVisible(f);
          await t.pumpAndSettle();
          await t.tap(f);
          await t.pumpAndSettle();
        }

        await tap('30天');
        final chartList = find.descendant(
          of: find.byType(UsageTrendChart),
          matching: find.byType(ListView),
        );
        final position = t.widget<ListView>(chartList).controller!.position;
        expect(position.pixels, position.maxScrollExtent);
        expect(position.pixels, greaterThan(0));
        await tap('7天');
        await tap('Codex');
        await tap('Antigravity');
        await tap('Codex');
        final toggle = find.descendant(
          of: find.byType(UsageTrendChart),
          matching: find.byType(ConduitSegmentedControl<bool>),
        );
        expect(t.widget<ConduitSegmentedControl<bool>>(toggle).value, isFalse);
        await tap('含缓存');
        expect(t.widget<ConduitSegmentedControl<bool>>(toggle).value, isTrue);
        for (int i = 12; i <= 18; i++) {
          final rect = t.getRect(find.text('12-$i'));
          expect(rect.left, greaterThanOrEqualTo(0));
          expect(rect.right, lessThanOrEqualTo(size.width));
        }
        await tap('12-18');
        expect(find.textContaining('12-18 · 有效'), findsOneWidget);
        await tap('12-18');
        expect(find.text('每日趋势'), findsOneWidget);
        expect(find.text('Shared model'), findsOneWidget);
        expect(find.text('Codex · 4 次 · 有效 70'), findsOneWidget);
        expect(find.text('已归档'), findsOneWidget);
        expect(find.text('已清理'), findsOneWidget);
        for (final label in ['Archive', 'Gone']) {
          expect(
            t
                .widget<InkWell>(
                  find
                      .ancestor(
                        of: find.text(label),
                        matching: find.byType(InkWell),
                      )
                      .first,
                )
                .onTap,
            isNull,
          );
        }
        await tap('按数据来源拆分');
        await tap('Work');
        expect(cache.filter, 'codex/a');
        await t.pumpAndSettle();
        Future<void> scrollTo({required bool end}) async {
          final pos = t
              .state<ScrollableState>(find.byType(Scrollable).first)
              .position;
          pos.jumpTo(end ? pos.maxScrollExtent : 0);
          await t.pumpAndSettle();
        }

        await scrollTo(end: false);
        await tap('筛选：Work');
        expect(cache.filter, 'codex/');
        await scrollTo(end: true);
        if (find.text('Codex · 历史配置').evaluate().isEmpty) await tap('按数据来源拆分');
        await tap('Codex · 历史配置');
        expect(cache.filter, 'codex/b');
        await scrollTo(end: false);
        expect(find.text('筛选：Codex · 历史配置'), findsOneWidget);
        final close = find.descendant(
          of: find.byType(InputChip),
          matching: find.byIcon(Icons.close),
        );
        await t.ensureVisible(close);
        await t.pumpAndSettle();
        await t.tap(close);
        await t.pumpAndSettle();
        expect(cache.filter, 'codex/');
        expect(find.byType(InputChip), findsNothing);
        expect(t.takeException(), isNull);
      });
    }
  }
}
