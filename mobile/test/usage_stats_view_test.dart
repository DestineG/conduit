import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/session.pb.dart';
import 'package:conduit_mobile/core/conduit_scope.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:conduit_mobile/core/mirror/control_cache.dart';
import 'package:conduit_mobile/core/mirror/accounts_and_agents_mirror.dart';
import 'package:conduit_mobile/core/mirror/directory_mirror.dart';
import 'package:conduit_mobile/features/usage/usage_stats_view.dart';
import 'package:conduit_mobile/features/usage/usage_trend_chart.dart';
import 'package:conduit_mobile/widgets/conduit_segmented.dart';
import 'package:fixnum/fixnum.dart';

class _Cache extends ControlCache {
  _Cache() : super(connectionGetter: () => null);
  String filter = '';
  @override
  Future<UsageStatsReport> getUsageStats({
    required String range,
    String agentIdFilter = '',
    String accountIdFilter = '',
  }) async {
    filter = '$agentIdFilter/$accountIdFilter';
    return UsageStatsReport(
      range: range,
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
        for (final id in ['a', 'b'])
          ModelUsageBreakdown(
            agentId: 'codex',
            accountId: id,
            modelId: 'merged',
            displayLabel: 'Shared model',
            calls: Int64(2),
            inputTokens: Int64(35),
            cacheReadTokens: Int64(315),
          ),
      ],
      availableAccounts: [
        for (final id in ['a', 'b'])
          AccountUsageSummary(
            accountId: id,
            agentId: 'codex',
            label: id == 'b' ? 'Codex · 历史配置' : '默认账号',
            totalTokens: Int64(350),
          ),
      ],
      topSessions: [
        SessionUsageSummary(sessionId: 'gone', title: 'Gone', accountId: 'a'),
        SessionUsageSummary(sessionId: 'archived', title: 'Archive'),
      ],
    );
  }
}

class _Scope implements ConduitAppScope {
  @override
  final _Cache controls = _Cache();
  @override
  final agents = AgentsMirror()
    ..applySnapshot([
      AgentRow(agentId: 'codex'),
      AgentRow(agentId: 'antigravity'),
    ]);
  @override
  final accounts = AccountsMirror();
  @override
  final directory = DirectoryMirror();
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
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
        final scope = _Scope();
        scope.directory.upsertSessionRow(
          SessionRow(
            sessionId: 'archived',
            section: DirectorySection.DIRECTORY_SECTION_UNSCOPED,
            archived: true,
          ),
        );
        final slots = [
          AccountRow(
            agentId: 'antigravity',
            accountId: 'host',
            kind: AccountKind.ACCOUNT_KIND_HOST_MANAGED,
          ),
          AccountRow(agentId: 'codex', accountId: 'a', label: 'Work'),
        ];
        scope.accounts.applySnapshot(slots);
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

        expect(find.text('全部账号'), findsNothing);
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
        expect(find.text('全部 Codex'), findsNothing);
        await tap('Antigravity');
        scope.accounts.applySnapshot([
          ...slots,
          AccountRow(agentId: 'codex', accountId: 'b', label: 'Home'),
        ]);
        await t.pumpAndSettle();
        expect(find.text('Work'), findsNothing);
        await tap('Codex');
        expect(find.text('全部 Codex'), findsOneWidget);
        await tap('Home');
        expect(scope.controls.filter, 'codex/b');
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
        expect(find.textContaining('多配置'), findsOneWidget);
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
        await tap('来源');
        await tap('Codex · Work');
        expect(scope.controls.filter, 'codex/a');
        scope.accounts.applySnapshot(slots);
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
        expect(scope.controls.filter, 'codex/');
        await scrollTo(end: true);
        if (find.text('Codex · 历史配置').evaluate().isEmpty) await tap('来源');
        await tap('Codex · 历史配置');
        expect(scope.controls.filter, 'codex/b');
        await scrollTo(end: false);
        expect(find.text('筛选：历史配置'), findsOneWidget);
        final close = find.descendant(
          of: find.byType(InputChip),
          matching: find.byIcon(Icons.close),
        );
        await t.ensureVisible(close);
        await t.pumpAndSettle();
        await t.tap(close);
        await t.pumpAndSettle();
        expect(scope.controls.filter, 'codex/');
        expect(find.byType(InputChip), findsNothing);
        await scrollTo(end: true);
        if (find.text('Codex · 历史配置').evaluate().isEmpty) await tap('来源');
        await t.ensureVisible(find.text('Codex').last);
        await t.pumpAndSettle();
        scope.controls.filter = 'pending';
        await t.tap(find.text('Codex').last);
        await t.pumpAndSettle();
        expect(scope.controls.filter, 'codex/');
        expect(t.takeException(), isNull);
      });
    }
  }
}
