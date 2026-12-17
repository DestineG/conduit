import '../../widgets/conduit_snackbar.dart';

import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../session_detail/session_detail_page.dart';

class SwarmPanelPage extends StatefulWidget {
  const SwarmPanelPage({
    super.key,
    required this.scope,
    required this.parentSessionId,
    this.onOpenSession,
  });

  final ConduitAppScope scope;
  final String parentSessionId;
  final ValueChanged<String>? onOpenSession;

  @override
  State<SwarmPanelPage> createState() => _SwarmPanelPageState();
}

class _SwarmPanelPageState extends State<SwarmPanelPage> {
  @override
  void initState() {
    super.initState();
    unawaited(_refresh());
  }

  Future<void> _refresh() async {
    try {
      await widget.scope.controls.getSubagentGraph(
        widget.parentSessionId,
        boardLimit: 0,
      );
    } catch (_) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '无法更新任务进度，请下拉重试');
      }
    }
  }

  void _openWorkerSession(String sessionId) {
    if (sessionId.isEmpty) return;
    if (widget.onOpenSession != null) {
      widget.onOpenSession!(sessionId);
      return;
    }
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        settings: sessionRouteSettings(widget.scope, sessionId),
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: sessionId,
          forceReadOnly: true,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.scope.controls,
      builder: (context, _) {
        final graph = widget.scope.controls.cachedSubagentGraph(
          widget.parentSessionId,
        );
        final nodes = graph?.nodes ?? const <SubagentNode>[];
        final workingCount = nodes
            .where((n) => _isActiveStatus(n.status))
            .length;
        final title = (graph?.title.isNotEmpty == true)
            ? graph!.title
            : ((graph?.goalTitle.isNotEmpty == true)
                  ? graph!.goalTitle
                  : '多智能体协作');

        final sorted = nodes.toList()
          ..sort(
            (a, b) => _statusOrder(a.status).compareTo(_statusOrder(b.status)),
          );
        return Scaffold(
          appBar: AppBar(title: Text(title)),
          body: RefreshIndicator(
            onRefresh: _refresh,
            child: ListView(
              padding: const EdgeInsets.all(14),
              physics: const AlwaysScrollableScrollPhysics(),
              children: [
                Text('子代理与后台任务 · 运行中 $workingCount / ${nodes.length}'),
                const SizedBox(height: 12),
                if (nodes.isEmpty) const Text('暂无成员信息'),
                for (final node in sorted)
                  _MemberRowCard(node: node, onOpenSession: _openWorkerSession),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _MemberRowCard extends StatelessWidget {
  const _MemberRowCard({required this.node, required this.onOpenSession});

  final SubagentNode node;
  final ValueChanged<String> onOpenSession;

  @override
  Widget build(BuildContext context) {
    final color = _swarmStatusColor(context, node.status);
    final label = _swarmStatusLabel(node.status);
    final clickable = node.sessionId.isNotEmpty;

    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: InkWell(
        key: Key('swarm_member_${node.name}'),
        onTap: clickable ? () => onOpenSession(node.sessionId) : null,
        borderRadius: BorderRadius.circular(11),
        child: Container(
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: context.palette.surface,
            borderRadius: BorderRadius.circular(11),
            border: Border.all(
              color: node.isCoordinator
                  ? context.palette.accent.withValues(alpha: 0.5)
                  : context.palette.borderStrong,
            ),
          ),
          child: Row(
            children: [
              Container(
                width: 9,
                height: 9,
                decoration: BoxDecoration(color: color, shape: BoxShape.circle),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Flexible(
                          child: Text(
                            node.name.isNotEmpty ? node.name : node.sessionId,
                            style: const TextStyle(
                              fontSize: 13.5,
                              fontWeight: FontWeight.w700,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        const SizedBox(width: 6),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 6,
                            vertical: 1.5,
                          ),
                          decoration: BoxDecoration(
                            color: color.withValues(alpha: 0.14),
                            borderRadius: BorderRadius.circular(5),
                          ),
                          child: Text(
                            label,
                            style: TextStyle(
                              fontSize: 10,
                              fontWeight: FontWeight.w600,
                              color: color,
                            ),
                          ),
                        ),
                      ],
                    ),
                    if (node.model.isNotEmpty) ...[
                      const SizedBox(height: 3),
                      Text(
                        node.model,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          color: context.palette.cyan,
                        ),
                      ),
                    ],
                    if (node.taskSummary.isNotEmpty) ...[
                      const SizedBox(height: 3),
                      Text(
                        node.taskSummary,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 12,
                          color: context.palette.textSecondary,
                          height: 1.35,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              if (clickable) ...[
                const SizedBox(width: 8),
                Icon(
                  Icons.chevron_right_rounded,
                  size: 18,
                  color: context.palette.textSecondary,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

bool _isActiveStatus(SubagentStatus status) {
  switch (status) {
    case SubagentStatus.SUBAGENT_STATUS_WORKING:
    case SubagentStatus.SUBAGENT_STATUS_WAITING_APPROVAL:
      return true;
    default:
      return false;
  }
}

int _statusOrder(SubagentStatus status) {
  switch (status) {
    case SubagentStatus.SUBAGENT_STATUS_WORKING:
      return 0;
    case SubagentStatus.SUBAGENT_STATUS_WAITING_APPROVAL:
      return 1;
    case SubagentStatus.SUBAGENT_STATUS_WAITING:
    case SubagentStatus.SUBAGENT_STATUS_IDLE:
      return 2;
    case SubagentStatus.SUBAGENT_STATUS_ERROR:
      return 3;
    case SubagentStatus.SUBAGENT_STATUS_COMPLETED:
      return 4;
    case SubagentStatus.SUBAGENT_STATUS_STOPPED:
      return 5;
    case SubagentStatus.SUBAGENT_STATUS_KILLED:
      return 6;
    default:
      return 7;
  }
}

Color _swarmStatusColor(BuildContext context, SubagentStatus status) {
  switch (status) {
    case SubagentStatus.SUBAGENT_STATUS_WORKING:
      return context.palette.emerald;
    case SubagentStatus.SUBAGENT_STATUS_WAITING_APPROVAL:
      return context.palette.amber;
    case SubagentStatus.SUBAGENT_STATUS_WAITING:
    case SubagentStatus.SUBAGENT_STATUS_IDLE:
      return context.palette.cyan;
    case SubagentStatus.SUBAGENT_STATUS_ERROR:
      return context.palette.rose;
    case SubagentStatus.SUBAGENT_STATUS_COMPLETED:
      return context.palette.accent;
    default:
      return context.palette.textMuted;
  }
}

String _swarmStatusLabel(SubagentStatus status) {
  switch (status) {
    case SubagentStatus.SUBAGENT_STATUS_WORKING:
      return '工作中';
    case SubagentStatus.SUBAGENT_STATUS_WAITING_APPROVAL:
      return '待审批';
    case SubagentStatus.SUBAGENT_STATUS_WAITING:
      return '待命';
    case SubagentStatus.SUBAGENT_STATUS_IDLE:
      return '空闲';
    case SubagentStatus.SUBAGENT_STATUS_COMPLETED:
      return '已完成';
    case SubagentStatus.SUBAGENT_STATUS_ERROR:
      return '错误';
    case SubagentStatus.SUBAGENT_STATUS_STOPPED:
      return '已停止';
    case SubagentStatus.SUBAGENT_STATUS_KILLED:
      return '已销毁';
    default:
      return '未知';
  }
}
