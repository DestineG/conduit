import 'dart:async';
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_scope.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../session_detail/session_detail_page.dart';

/// Multi-agent / Swarm collaboration panel with 3 tabs:
/// 1. Radial topology graph (center coordinator + outer workers, tap to drill in)
/// 2. Member roster grouped by workstream threads / status
/// 3. Ordered shared collaboration board messages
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
  final ScrollController _topologyScrollController = ScrollController();
  final ScrollController _membersScrollController = ScrollController();
  final ScrollController _boardScrollController = ScrollController();
  Timer? _pollTimer;
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    unawaited(_refresh());
    _pollTimer = Timer.periodic(const Duration(seconds: 3), (_) {
      unawaited(_refresh(silent: true));
    });
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    _topologyScrollController.dispose();
    _membersScrollController.dispose();
    _boardScrollController.dispose();
    super.dispose();
  }

  Future<void> _refresh({bool silent = false}) async {
    if (!silent && mounted) {
      setState(() => _loading = true);
    }
    try {
      await widget.scope.controls.getSubagentGraph(widget.parentSessionId);
    } finally {
      if (!silent && mounted) {
        setState(() => _loading = false);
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
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: sessionId,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.scope.controls,
      builder: (context, _) {
        final graph =
            widget.scope.controls.cachedSubagentGraph(widget.parentSessionId);
        final nodes = graph?.nodes ?? const <SubagentNode>[];
        final workingCount =
            nodes.where((n) => _isActiveStatus(n.status)).length;
        final title = (graph?.title.isNotEmpty == true)
            ? graph!.title
            : ((graph?.goalTitle.isNotEmpty == true)
                ? graph!.goalTitle
                : '多智能体协作');

        return DefaultTabController(
          length: 3,
          child: Scaffold(
            appBar: AppBar(
              title: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: const TextStyle(fontSize: 15.5),
                    overflow: TextOverflow.ellipsis,
                  ),
                  Text(
                    nodes.isEmpty
                        ? '等待协作拓扑数据...'
                        : '$workingCount 活跃 · ${nodes.length} 成员 · ${graph?.boardMessages.length ?? 0} 条协作消息',
                    style: const TextStyle(
                      fontSize: 11,
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                ],
              ),
              actions: [
                IconButton(
                  tooltip: '刷新协作状态',
                  onPressed: _loading ? null : () => _refresh(),
                  icon: _loading
                      ? const SizedBox(
                          width: 16,
                          height: 16,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: ConduitColors.cyan,
                          ),
                        )
                      : const Icon(Icons.refresh_rounded, size: 20),
                ),
              ],
              bottom: const TabBar(
                indicatorColor: ConduitColors.cyan,
                labelColor: ConduitColors.cyan,
                unselectedLabelColor: ConduitColors.textSecondary,
                tabs: [
                  Tab(key: Key('swarm_tab_topology'), text: '拓扑'),
                  Tab(key: Key('swarm_tab_members'), text: '成员'),
                  Tab(key: Key('swarm_tab_board'), text: '协作板'),
                ],
              ),
            ),
            body: graph == null && _loading
                ? const Center(child: CircularProgressIndicator())
                : TabBarView(
                    children: [
                      _TopologyTab(
                        graph: graph,
                        scrollController: _topologyScrollController,
                        onRefresh: _refresh,
                        onOpenSession: _openWorkerSession,
                      ),
                      _MembersTab(
                        graph: graph,
                        scrollController: _membersScrollController,
                        onRefresh: _refresh,
                        onOpenSession: _openWorkerSession,
                      ),
                      _BoardTab(
                        graph: graph,
                        scrollController: _boardScrollController,
                        onRefresh: _refresh,
                      ),
                    ],
                  ),
          ),
        );
      },
    );
  }
}

class _TopologyTab extends StatelessWidget {
  const _TopologyTab({
    required this.graph,
    required this.scrollController,
    required this.onRefresh,
    required this.onOpenSession,
  });

  final SubagentGraph? graph;
  final ScrollController scrollController;
  final Future<void> Function() onRefresh;
  final ValueChanged<String> onOpenSession;

  @override
  Widget build(BuildContext context) {
    final g = graph;
    if (g == null || g.nodes.isEmpty) {
      return RefreshIndicator(
        onRefresh: onRefresh,
        child: ListView(
          padding: const EdgeInsets.all(24),
          children: const [
            SizedBox(height: 60),
            Icon(
              Icons.hub_outlined,
              size: 42,
              color: ConduitColors.textMuted,
            ),
            SizedBox(height: 12),
            Center(
              child: Text(
                '当前会话暂无活跃的多智能体拓扑',
                style: TextStyle(color: ConduitColors.textSecondary),
              ),
            ),
          ],
        ),
      );
    }

    SubagentNode? coordinator;
    final workers = <SubagentNode>[];
    for (final n in g.nodes) {
      if (coordinator == null && n.isCoordinator) {
        coordinator = n;
      } else {
        workers.add(n);
      }
    }
    coordinator ??= SubagentNode(
      sessionId: g.parentSessionId,
      name: 'coordinator',
      role: 'coordinator',
      status: SubagentStatus.SUBAGENT_STATUS_WORKING,
      isCoordinator: true,
    );

    return RefreshIndicator(
      onRefresh: onRefresh,
      child: ConduitScrollbar(
        controller: scrollController,
        child: ListView(
          controller: scrollController,
          primary: false,
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 24),
          children: [
            if (g.goalTitle.isNotEmpty || g.goalLine.isNotEmpty) ...[
              Container(
                key: const Key('swarm_goal_card'),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: ConduitColors.surface,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: ConduitColors.borderStrong),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (g.goalTitle.isNotEmpty)
                      Text(
                        g.goalTitle,
                        style: const TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    if (g.goalLine.isNotEmpty) ...[
                      if (g.goalTitle.isNotEmpty) const SizedBox(height: 4),
                      Text(
                        g.goalLine,
                        style: const TextStyle(
                          fontSize: 12.5,
                          color: ConduitColors.textSecondary,
                          height: 1.4,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const SizedBox(height: 12),
            ],
            // Radial topology canvas
            Container(
              key: const Key('swarm_radial_graph'),
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: ConduitColors.surface,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: ConduitColors.borderStrong),
              ),
              child: LayoutBuilder(
                builder: (context, constraints) {
                  final width = constraints.maxWidth;
                  final graphHeight = workers.length <= 4 ? 340.0 : 400.0;
                  final center = Offset(width / 2, graphHeight / 2);
                  final radiusX = math.max(92.0, (width - 138) / 2);
                  final radiusY = math.max(95.0, (graphHeight - 108) / 2);

                  final workerOffsets = <Offset>[];
                  for (var i = 0; i < workers.length; i++) {
                    final angle = -math.pi / 2 +
                        (2 * math.pi * i) / math.max(1, workers.length);
                    workerOffsets.add(
                      Offset(
                        center.dx + radiusX * math.cos(angle),
                        center.dy + radiusY * math.sin(angle),
                      ),
                    );
                  }

                  return SizedBox(
                    height: graphHeight,
                    width: width,
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        Positioned.fill(
                          child: CustomPaint(
                            painter: _RadialTopologyPainter(
                              center: center,
                              targets: workerOffsets,
                              statuses: workers.map((w) => w.status).toList(),
                            ),
                          ),
                        ),
                        // Center Coordinator Node
                        Positioned(
                          left: (center.dx - 64).clamp(0.0, width - 128),
                          top: (center.dy - 36).clamp(0.0, graphHeight - 72),
                          width: 128,
                          child: _TopologyNodeCard(
                            key: Key('swarm_node_${coordinator!.name}'),
                            node: coordinator,
                            isCenter: true,
                            onTap: coordinator.sessionId.isNotEmpty
                                ? () => onOpenSession(coordinator!.sessionId)
                                : null,
                          ),
                        ),
                        // Outer Worker Nodes
                        for (var i = 0; i < workers.length; i++)
                          Positioned(
                            left: (workerOffsets[i].dx - 64)
                                .clamp(0.0, math.max(0.0, width - 128)),
                            top: (workerOffsets[i].dy - 38)
                                .clamp(0.0, math.max(0.0, graphHeight - 76)),
                            width: 128,
                            child: _TopologyNodeCard(
                              key: Key('swarm_node_${workers[i].name}'),
                              node: workers[i],
                              isCenter: false,
                              onTap: workers[i].sessionId.isNotEmpty
                                  ? () => onOpenSession(workers[i].sessionId)
                                  : null,
                            ),
                          ),
                      ],
                    ),
                  );
                },
              ),
            ),
            const SizedBox(height: 10),
            const Wrap(
              spacing: 12,
              runSpacing: 6,
              alignment: WrapAlignment.center,
              children: [
                _LegendDot(color: ConduitColors.emerald, label: '工作中'),
                _LegendDot(color: ConduitColors.cyan, label: '待命/空闲'),
                _LegendDot(color: ConduitColors.amber, label: '待审批'),
                _LegendDot(color: ConduitColors.textMuted, label: '已停止/销毁'),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _RadialTopologyPainter extends CustomPainter {
  _RadialTopologyPainter({
    required this.center,
    required this.targets,
    required this.statuses,
  });

  final Offset center;
  final List<Offset> targets;
  final List<SubagentStatus> statuses;

  @override
  void paint(Canvas canvas, Size size) {
    for (var i = 0; i < targets.length; i++) {
      final color = _swarmStatusColor(statuses[i]);
      final active = _isActiveStatus(statuses[i]);
      final paint = Paint()
        ..color = color.withValues(alpha: active ? 0.55 : 0.25)
        ..strokeWidth = active ? 2.0 : 1.2
        ..style = PaintingStyle.stroke;
      canvas.drawLine(center, targets[i], paint);
    }
  }

  @override
  bool shouldRepaint(covariant _RadialTopologyPainter oldDelegate) => true;
}

class _TopologyNodeCard extends StatelessWidget {
  const _TopologyNodeCard({
    super.key,
    required this.node,
    required this.isCenter,
    this.onTap,
  });

  final SubagentNode node;
  final bool isCenter;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final statusColor = _swarmStatusColor(node.status);
    final clickable = onTap != null;

    return Material(
      color: Colors.transparent,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(11),
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 7),
          decoration: BoxDecoration(
            color: isCenter
                ? ConduitColors.accent.withValues(alpha: 0.16)
                : ConduitColors.surfaceElevated,
            borderRadius: BorderRadius.circular(11),
            border: Border.all(
              color: isCenter
                  ? ConduitColors.accent.withValues(alpha: 0.75)
                  : statusColor.withValues(alpha: 0.55),
              width: isCenter ? 1.4 : 1.0,
            ),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Container(
                    width: 7,
                    height: 7,
                    decoration: BoxDecoration(
                      color: statusColor,
                      shape: BoxShape.circle,
                    ),
                  ),
                  const SizedBox(width: 5),
                  Expanded(
                    child: Text(
                      node.name.isNotEmpty ? node.name : node.sessionId,
                      style: const TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (clickable)
                    const Icon(
                      Icons.chevron_right_rounded,
                      size: 13,
                      color: ConduitColors.textMuted,
                    ),
                ],
              ),
              if (node.model.isNotEmpty) ...[
                const SizedBox(height: 2),
                Text(
                  node.model,
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 9.5,
                    color: ConduitColors.cyan,
                  ),
                  overflow: TextOverflow.ellipsis,
                ),
              ],
              if (node.taskSummary.isNotEmpty) ...[
                const SizedBox(height: 2),
                Text(
                  node.taskSummary,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontSize: 10,
                    color: ConduitColors.textSecondary,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _MembersTab extends StatelessWidget {
  const _MembersTab({
    required this.graph,
    required this.scrollController,
    required this.onRefresh,
    required this.onOpenSession,
  });

  final SubagentGraph? graph;
  final ScrollController scrollController;
  final Future<void> Function() onRefresh;
  final ValueChanged<String> onOpenSession;

  @override
  Widget build(BuildContext context) {
    final g = graph;
    if (g == null || g.nodes.isEmpty) {
      return RefreshIndicator(
        onRefresh: onRefresh,
        child: ListView(
          padding: const EdgeInsets.all(24),
          children: const [
            SizedBox(height: 60),
            Center(
              child: Text(
                '暂无成员信息',
                style: TextStyle(color: ConduitColors.textSecondary),
              ),
            ),
          ],
        ),
      );
    }

    final nodeByName = <String, SubagentNode>{
      for (final n in g.nodes) n.name: n,
    };
    final assignedNames = <String>{};

    final children = <Widget>[];
    for (final thread in g.threads) {
      final members = <SubagentNode>[];
      for (final name in thread.memberNames) {
        final node = nodeByName[name];
        if (node != null) {
          members.add(node);
          assignedNames.add(name);
        }
      }
      if (members.isEmpty) continue;
      children.add(
        Padding(
          padding: const EdgeInsets.only(top: 10, bottom: 6),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                thread.title.isNotEmpty ? thread.title : thread.id,
                style: const TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                  color: ConduitColors.cyan,
                ),
              ),
              if (thread.goal.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 2),
                  child: Text(
                    thread.goal,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                ),
            ],
          ),
        ),
      );
      for (final m in members) {
        children.add(_MemberRowCard(node: m, onOpenSession: onOpenSession));
      }
    }

    final remaining = g.nodes
        .where((n) => !assignedNames.contains(n.name))
        .toList()
      ..sort((a, b) => _statusOrder(a.status).compareTo(_statusOrder(b.status)));

    if (remaining.isNotEmpty) {
      if (g.threads.isNotEmpty) {
        children.add(
          const Padding(
            padding: EdgeInsets.only(top: 12, bottom: 6),
            child: Text(
              '全部成员',
              style: TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w700,
                color: ConduitColors.textSecondary,
              ),
            ),
          ),
        );
      }
      for (final m in remaining) {
        children.add(_MemberRowCard(node: m, onOpenSession: onOpenSession));
      }
    }

    return RefreshIndicator(
      onRefresh: onRefresh,
      child: ConduitScrollbar(
        controller: scrollController,
        child: ListView(
          controller: scrollController,
          primary: false,
          padding: const EdgeInsets.fromLTRB(14, 8, 14, 24),
          children: children,
        ),
      ),
    );
  }
}

class _MemberRowCard extends StatelessWidget {
  const _MemberRowCard({
    required this.node,
    required this.onOpenSession,
  });

  final SubagentNode node;
  final ValueChanged<String> onOpenSession;

  @override
  Widget build(BuildContext context) {
    final color = _swarmStatusColor(node.status);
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
            color: ConduitColors.surface,
            borderRadius: BorderRadius.circular(11),
            border: Border.all(
              color: node.isCoordinator
                  ? ConduitColors.accent.withValues(alpha: 0.5)
                  : ConduitColors.borderStrong,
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
                          color: ConduitColors.cyan,
                        ),
                      ),
                    ],
                    if (node.taskSummary.isNotEmpty) ...[
                      const SizedBox(height: 3),
                      Text(
                        node.taskSummary,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                          height: 1.35,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              if (clickable) ...[
                const SizedBox(width: 8),
                const Icon(
                  Icons.chevron_right_rounded,
                  size: 18,
                  color: ConduitColors.textSecondary,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _BoardTab extends StatefulWidget {
  const _BoardTab({
    required this.graph,
    required this.scrollController,
    required this.onRefresh,
  });

  final SubagentGraph? graph;
  final ScrollController scrollController;
  final Future<void> Function() onRefresh;

  @override
  State<_BoardTab> createState() => _BoardTabState();
}

class _BoardTabState extends State<_BoardTab> {
  List<SwarmBoardMessage> _displayedMessages = const [];
  List<SwarmBoardMessage> _latestMessages = const [];
  int _pendingNewCount = 0;

  @override
  void initState() {
    super.initState();
    _latestMessages = _sortedDesc(widget.graph);
    _displayedMessages = _latestMessages;
    widget.scrollController.addListener(_onScroll);
  }

  @override
  void didUpdateWidget(covariant _BoardTab oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.scrollController != widget.scrollController) {
      oldWidget.scrollController.removeListener(_onScroll);
      widget.scrollController.addListener(_onScroll);
    }
    final incoming = _sortedDesc(widget.graph);
    _latestMessages = incoming;

    final isScrolledDown = widget.scrollController.hasClients &&
        widget.scrollController.offset > 24.0;
    if (!isScrolledDown || _displayedMessages.isEmpty) {
      _displayedMessages = incoming;
      _pendingNewCount = 0;
    } else {
      final displayedHeadSeq = _displayedMessages.first.seq;
      final newer = incoming.where((m) => m.seq > displayedHeadSeq).length;
      if (newer > 0) {
        _pendingNewCount = newer;
      } else {
        _displayedMessages = incoming;
        _pendingNewCount = 0;
      }
    }
  }

  @override
  void dispose() {
    widget.scrollController.removeListener(_onScroll);
    super.dispose();
  }

  List<SwarmBoardMessage> _sortedDesc(SubagentGraph? g) {
    final list = List<SwarmBoardMessage>.from(
      g?.boardMessages ?? const <SwarmBoardMessage>[],
    )..sort((a, b) => b.seq.compareTo(a.seq));
    return list;
  }

  void _onScroll() {
    if (_pendingNewCount > 0 &&
        widget.scrollController.hasClients &&
        widget.scrollController.offset <= 24.0) {
      setState(() {
        _displayedMessages = _latestMessages;
        _pendingNewCount = 0;
      });
    }
  }

  void _jumpToLatestAndMerge() {
    setState(() {
      _displayedMessages = _latestMessages;
      _pendingNewCount = 0;
    });
    if (widget.scrollController.hasClients) {
      widget.scrollController.animateTo(
        0,
        duration: const Duration(milliseconds: 220),
        curve: Curves.easeOut,
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final messages = _displayedMessages;

    if (messages.isEmpty) {
      return RefreshIndicator(
        onRefresh: widget.onRefresh,
        child: ListView(
          padding: const EdgeInsets.all(24),
          children: const [
            SizedBox(height: 60),
            Center(
              child: Text(
                '协作板暂无消息',
                style: TextStyle(color: ConduitColors.textSecondary),
              ),
            ),
          ],
        ),
      );
    }

    return Stack(
      children: [
        RefreshIndicator(
          onRefresh: () async {
            await widget.onRefresh();
            if (mounted) {
              setState(() {
                _displayedMessages = _sortedDesc(widget.graph);
                _latestMessages = _displayedMessages;
                _pendingNewCount = 0;
              });
            }
          },
          child: ConduitScrollbar(
            controller: widget.scrollController,
            child: ListView.separated(
              controller: widget.scrollController,
              primary: false,
              padding: const EdgeInsets.fromLTRB(14, 12, 14, 24),
              itemCount: messages.length,
              separatorBuilder: (_, _) => const SizedBox(height: 8),
              itemBuilder: (_, index) {
                final msg = messages[index];
                final isLatest = index == 0;
                final senderColor = _senderPillColor(msg.sender);
                final ts = _formatBoardTime(msg.timestampMs.toInt());
                return Container(
                  key: Key('swarm_board_msg_${msg.seq}'),
                  padding: const EdgeInsets.all(11),
                  decoration: BoxDecoration(
                    color: ConduitColors.surface,
                    borderRadius: BorderRadius.circular(11),
                    border: Border.all(
                      color: isLatest
                          ? ConduitColors.cyan.withValues(alpha: 0.45)
                          : ConduitColors.borderStrong,
                    ),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Text(
                            '#${msg.seq}',
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 11,
                              color: ConduitColors.textMuted,
                            ),
                          ),
                          const SizedBox(width: 6),
                          Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 7,
                              vertical: 2,
                            ),
                            decoration: BoxDecoration(
                              color: senderColor.withValues(alpha: 0.16),
                              borderRadius: BorderRadius.circular(6),
                            ),
                            child: Text(
                              msg.sender.isNotEmpty ? msg.sender : 'system',
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 11,
                                fontWeight: FontWeight.w700,
                                color: senderColor,
                              ),
                            ),
                          ),
                          if (isLatest) ...[
                            const SizedBox(width: 6),
                            Container(
                              key: const Key('swarm_board_latest_badge'),
                              padding: const EdgeInsets.symmetric(
                                horizontal: 5,
                                vertical: 1.5,
                              ),
                              decoration: BoxDecoration(
                                color: ConduitColors.cyan.withValues(alpha: 0.16),
                                borderRadius: BorderRadius.circular(4),
                              ),
                              child: const Text(
                                '最新',
                                style: TextStyle(
                                  fontSize: 9.5,
                                  fontWeight: FontWeight.w700,
                                  color: ConduitColors.cyan,
                                ),
                              ),
                            ),
                          ],
                          const Spacer(),
                          if (ts.isNotEmpty)
                            Text(
                              ts,
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 10.5,
                                color: ConduitColors.textMuted,
                              ),
                            ),
                        ],
                      ),
                      const SizedBox(height: 7),
                      SelectableText(
                        msg.text,
                        style: const TextStyle(
                          fontSize: 12.5,
                          color: ConduitColors.textPrimary,
                          height: 1.45,
                        ),
                      ),
                    ],
                  ),
                );
              },
            ),
          ),
        ),
        if (_pendingNewCount > 0)
          Positioned(
            top: 10,
            left: 0,
            right: 0,
            child: Center(
              child: FilledButton.icon(
                key: const Key('swarm_board_new_pill'),
                onPressed: _jumpToLatestAndMerge,
                style: FilledButton.styleFrom(
                  backgroundColor: ConduitColors.cyan,
                  foregroundColor: Colors.black,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 7,
                  ),
                  visualDensity: VisualDensity.compact,
                ),
                icon: const Icon(Icons.arrow_upward_rounded, size: 15),
                label: Text(
                  '$_pendingNewCount 条新消息',
                  style: const TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

class _LegendDot extends StatelessWidget {
  const _LegendDot({required this.color, required this.label});

  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 7,
          height: 7,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 4),
        Text(
          label,
          style: const TextStyle(
            fontSize: 11,
            color: ConduitColors.textSecondary,
          ),
        ),
      ],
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

Color _swarmStatusColor(SubagentStatus status) {
  switch (status) {
    case SubagentStatus.SUBAGENT_STATUS_WORKING:
      return ConduitColors.emerald;
    case SubagentStatus.SUBAGENT_STATUS_WAITING_APPROVAL:
      return ConduitColors.amber;
    case SubagentStatus.SUBAGENT_STATUS_WAITING:
    case SubagentStatus.SUBAGENT_STATUS_IDLE:
      return ConduitColors.cyan;
    case SubagentStatus.SUBAGENT_STATUS_ERROR:
      return ConduitColors.rose;
    case SubagentStatus.SUBAGENT_STATUS_COMPLETED:
      return ConduitColors.accent;
    default:
      return ConduitColors.textMuted;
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

Color _senderPillColor(String sender) {
  const palette = <Color>[
    ConduitColors.cyan,
    ConduitColors.emerald,
    ConduitColors.violet,
    ConduitColors.amber,
    ConduitColors.accent,
  ];
  if (sender == 'coordinator') return ConduitColors.accent;
  final hash = sender.codeUnits.fold<int>(0, (acc, c) => acc + c);
  return palette[hash % palette.length];
}

String _formatBoardTime(int ms) {
  if (ms <= 0) return '';
  final dt = DateTime.fromMillisecondsSinceEpoch(ms).toLocal();
  final hh = dt.hour.toString().padLeft(2, '0');
  final mm = dt.minute.toString().padLeft(2, '0');
  final ss = dt.second.toString().padLeft(2, '0');
  return '$hh:$mm:$ss';
}
