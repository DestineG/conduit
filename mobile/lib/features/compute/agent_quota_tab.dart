import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../core/link/rpc_exception.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/v3/sources.pb.dart';
import '../../widgets/conduit_snackbar.dart';
import 'agent_quota_strip.dart';
import 'quota_presentation.dart';

class AgentQuotaTab extends StatefulWidget {
  const AgentQuotaTab({super.key, required this.scope, required this.onOpen});
  final ConduitAppScope scope;
  final void Function(int, String) onOpen;
  @override
  State<AgentQuotaTab> createState() => _AgentQuotaTabState();
}

class _AgentQuotaTabState extends State<AgentQuotaTab> {
  final busy = <String>{};
  Future<void> refresh(String id) async {
    if (!busy.add(id)) return;
    setState(() {});
    try {
      await widget.scope.commands.refreshAgentQuota(id);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          e is ConduitRpcException && e.isDesktopAuthRequired
              ? '请在桌面端登录'
              : '刷新失败，请检查主机连接',
        );
      }
    } finally {
      if (mounted) setState(() => busy.remove(id));
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([
      widget.scope.agents,
      widget.scope.sources,
      widget.scope.link,
    ]),
    builder: (context, _) {
      final agents = widget.scope.agents.allAgents;
      return RefreshIndicator(
        onRefresh: () async {
          await Future.wait(agents.map((a) => refresh(a.agentId)));
        },
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(12),
          children: [
            if (agents.isEmpty) const Center(child: Text('连接主机后查看实时额度')),
            for (final a in agents) card(a),
          ],
        ),
      );
    },
  );
  Widget card(AgentRow a) {
    final q = a.quota;
    final id = a.agentId;
    final signal = switch (q.signal) {
      QuotaSignal.QUOTA_SIGNAL_DESKTOP_RPC ||
      QuotaSignal.QUOTA_SIGNAL_DESKTOP_CLI => '桌面端实时',
      QuotaSignal.QUOTA_SIGNAL_ROLLOUT => '最近活跃目录',
      QuotaSignal.QUOTA_SIGNAL_LOCAL => '本地统计',
      _ => '暂无信号',
    };
    final local = q.signal == QuotaSignal.QUOTA_SIGNAL_LOCAL;
    final windows = q.windows
        .where((w) => w.hasOfficialQuota || w.disabled)
        .toList();
    final state = widget.scope.sources.forAgent(id);
    final updated = state != null && state.configRev >= a.sourcesRev;
    final s = updated
        ? state.sources.where((s) => s.sessionsEnabled).length
        : a.sessionSourceCount;
    final u = updated
        ? state.sources.where((s) => s.usageEnabled).length
        : a.usageSourceCount;
    final hint = {
      q.sourceLabel,
      q.sourceNote,
    }.where((v) => v.isNotEmpty && v != signal).join(' · ');
    final auth =
        q.statusCode.toLowerCase().contains('auth') ||
        a.unavailableReason.toLowerCase().contains('auth');
    return Card(
      key: ValueKey('quota_$id'),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    agentDisplayName(id, agents: [a]),
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                IconButton(
                  tooltip: '刷新额度',
                  onPressed: busy.contains(id) ? null : () => refresh(id),
                  icon: busy.contains(id)
                      ? const SizedBox.square(
                          dimension: 18,
                          child: CircularProgressIndicator(),
                        )
                      : const Icon(Icons.refresh),
                ),
              ],
            ),
            Wrap(
              spacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Chip(label: Text(signal)),
                if (!a.available || !widget.scope.link.isConnected)
                  const Text('离线'),
                Text(quotaUpdated(q.observedMs.toInt())),
              ],
            ),
            if (!auth && hint.isNotEmpty) Text(hint),
            if (auth) const Text('请在桌面端登录'),
            if (local ? q.windows.isEmpty : windows.isEmpty)
              const Text('暂无可用额度'),
            AgentQuotaStrip(
              officialWindows: local ? const [] : windows,
              localWindows: local ? q.windows : const [],
              stale: q.stale,
            ),
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              children: [
                TextButton(
                  key: ValueKey('sources_$id'),
                  onPressed: () => widget.onOpen(2, id),
                  child: Text('数据来源（会话 $s · 用量 $u）'),
                ),
                TextButton(
                  key: ValueKey('usage_$id'),
                  onPressed: () => widget.onOpen(1, id),
                  child: const Text('历史用量'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
