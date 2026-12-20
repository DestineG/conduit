import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import '../../core/conduit_scope.dart';
import '../../core/link/rpc_exception.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../widgets/conduit_snackbar.dart';
import 'custom_source_sheet.dart';
import 'source_list.dart';
import 'quota_presentation.dart';

class SourcesTab extends StatefulWidget {
  const SourcesTab({
    super.key,
    required this.scope,
    this.initialAgent = '',
    this.visible = true,
    this.selection = 0,
  });
  final ConduitAppScope scope;
  final String initialAgent;
  final bool visible;
  final int selection;
  @override
  State<SourcesTab> createState() => _SourcesTabState();
}

class _SourcesTabState extends State<SourcesTab> {
  final drafts = <String, SourceDraft>{};
  late String agent = widget.initialAgent;
  ConduitAppScope get scope => widget.scope;
  SourceDraft? get draft => drafts[agent];
  Object? observed;
  int token = 0;
  bool saving = false, loading = false;
  bool needsRefresh = false;
  String? error;
  Timer? debounce;
  final retries = <String, (SetDataSourcesRequest, String)>{};
  Object get version => (
    scope.link.activeHost?.hostId,
    scope.link.activeConnection,
    scope.link.isConnected,
    scope.sessions.generation,
    scope.agents.usageKey(agent),
  );
  @override
  void initState() {
    super.initState();
    scope.link.addListener(dependencies);
    scope.agents.addListener(dependencies);
    choose(agent);
  }

  @override
  void didUpdateWidget(SourcesTab old) {
    super.didUpdateWidget(old);
    if (saving) return;
    if (widget.initialAgent != old.initialAgent ||
        widget.selection != old.selection) {
      choose(widget.initialAgent);
    } else if (widget.visible && !old.visible) {
      choose(agent);
    }
  }

  void choose(String id) {
    debounce?.cancel();
    needsRefresh = false;
    agent =
        scope.agents.agentById(id)?.agentId ??
        scope.agents.allAgents.firstOrNull?.agentId ??
        '';
    token++;
    error = null;
    loading = false;
    observed = version;
    if (agent.isNotEmpty) load();
  }

  void dependencies() {
    if (!mounted || saving || !widget.visible || observed == version) return;
    debounce?.cancel();
    debounce = Timer(const Duration(milliseconds: 200), () {
      if (mounted && !saving) setState(() => choose(agent));
    });
  }

  @override
  void dispose() {
    scope.link.removeListener(dependencies);
    scope.agents.removeListener(dependencies);
    debounce?.cancel();
    token++;
    super.dispose();
  }

  Future<void> load({bool rediscover = false}) async {
    if (agent.isEmpty) return;
    final request = ++token;
    final start = observed = version;
    setState(() {
      loading = true;
      error = null;
    });
    try {
      final next = await scope.commands.listDataSources(
        agent,
        rediscover: rediscover,
      );
      if (!mounted || request != token || start != version) return;
      needsRefresh = false;
      if (draft == null) {
        drafts[agent] = SourceDraft(next);
      } else {
        draft!.rebase(next);
      }
    } catch (e) {
      if (mounted && request == token) {
        error = scope.link.isConnected ? '读取来源失败，请重试' : '主机未连接';
      }
    } finally {
      if (mounted && request == token) {
        setState(() => loading = false);
        dependencies();
      }
    }
  }

  Future<void> save() async {
    if (saving || loading || draft == null) return;
    debounce?.cancel();
    final d = draft!;
    final req = d.request().deepCopy();
    final previous = retries[agent];
    final id = previous != null && previous.$1 == req
        ? previous.$2
        : const Uuid().v4();
    retries[agent] = (req, id);
    setState(() {
      saving = true;
      error = null;
    });
    try {
      final result = await scope.commands.setDataSources(req, cmdId: id);
      if (!mounted) return;
      retries.remove(agent);
      drafts[agent] = SourceDraft(result.state);
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '已应用 · 撤回 ${result.retractedUsageRows} 条，扫入 ${result.scannedUsageRows} 条',
      );
    } on ConduitRpcException catch (e) {
      if (!mounted) return;
      if (!e.retryable || e.isConflict) retries.remove(agent);
      if (e.isConflict) {
        d.conflict = true;
        needsRefresh = true;
        await load();
      } else {
        error = e.isInvalidArgument || e.isForbidden
            ? '目录无效或无访问权限，请检查主机路径'
            : !scope.link.isConnected
            ? '主机未连接'
            : '未能保存，请重试';
      }
    } catch (_) {
      if (mounted) {
        error = '保存结果未确认，请重新加载或重试';
      }
    } finally {
      if (mounted) {
        setState(() => saving = false);
        dependencies();
      }
    }
  }

  void changed() => setState(() {
    error = null;
  });
  @override
  Widget build(BuildContext context) {
    final d = draft;
    final agents = scope.agents.allAgents;
    return AbsorbPointer(
      absorbing: saving,
      child: ListView(
        key: PageStorageKey('sources_$agent'),
        padding: const EdgeInsets.all(12),
        children: [
          Wrap(
            spacing: 8,
            children: [
              for (final a in agents)
                ChoiceChip(
                  label: Text(agentDisplayName(a.agentId, agents: agents)),
                  selected: agent == a.agentId,
                  onSelected: (_) => setState(() => choose(a.agentId)),
                ),
            ],
          ),
          if (agents.isEmpty) const Text('连接主机后查看数据来源'),
          if (agent.isNotEmpty)
            Wrap(
              children: [
                TextButton.icon(
                  onPressed: loading ? null : () => load(rediscover: true),
                  icon: const Icon(Icons.refresh),
                  label: const Text('重新发现'),
                ),
                TextButton.icon(
                  onPressed: d == null
                      ? null
                      : () async {
                          final custom = await customSourceSheet(context);
                          if (!mounted || custom == null || draft != d) return;
                          setState(() => d.added.add(custom));
                        },
                  icon: const Icon(Icons.add),
                  label: const Text('添加自定义目录'),
                ),
              ],
            ),
          if (loading || saving) const LinearProgressIndicator(),
          if (d == null && error != null) Text(error!),
          if (d != null) ...[
            if (d.conflict)
              const Text('配置冲突或标准目录正忙。已保留草稿，请核对最新来源并等待任务与审批完成后再保存。'),
            if (d.missing) const Text('草稿中的来源已移除，请放弃草稿后重新选择。'),
            for (final usage in [false, true])
              SourceList(draft: d, usage: usage, changed: changed),
            const Text('取消会话来源将立即移除相关会话并暂停队列。取消统计来源会立即撤回该目录的用量。'),
            if (d.dirty)
              TextButton(
                onPressed: () {
                  setState(() {
                    drafts[agent] = SourceDraft(d.base);
                    retries.remove(agent);
                    error = null;
                  });
                },
                child: const Text('放弃草稿'),
              ),
            if (d.conflict) const Text('请复核冲突后再应用'),
            if (error != null) Text(error!),
            FilledButton(
              onPressed:
                  !d.dirty ||
                      loading ||
                      saving ||
                      d.missing ||
                      needsRefresh ||
                      !scope.link.isConnected
                  ? null
                  : save,
              child: Text(saving ? '正在保存…' : '保存并应用'),
            ),
          ],
        ],
      ),
    );
  }
}
