import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import '../session_detail/session_detail_page.dart';

/// Displays host-level scheduled automations and background services via
/// first-class `ListAutomations` / `TriggerAutomation` RPCs (zero vendor names).
class AutomationsPage extends StatefulWidget {
  const AutomationsPage({
    super.key,
    required this.scope,
  });

  final ConduitAppScope scope;

  @override
  State<AutomationsPage> createState() => _AutomationsPageState();
}

class _AutomationsPageState extends State<AutomationsPage> {
  bool _loading = true;
  String? _error;
  final Set<String> _runningIds = {};

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      await widget.scope.commands.listAutomations();
      if (!mounted) return;
      setState(() => _loading = false);
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString().replaceFirst('Bad state: ', '');
        _loading = false;
      });
    }
  }

  Future<void> _triggerRunNow(AutomationJob job) async {
    if (_runningIds.contains(job.id)) return;
    setState(() => _runningIds.add(job.id));
    final messenger = ScaffoldMessenger.of(context);
    try {
      final resp = await widget.scope.commands.triggerAutomation(
        automationId: job.id,
        agentId: job.agentId,
      );
      final sessionId = resp.sessionId;
      if (!mounted) return;
      showConduitSnackBar(messenger, '已触发「${job.name}」执行');
      if (sessionId.isNotEmpty) {
        await Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => SessionDetailPage(
              scope: widget.scope,
              sessionId: sessionId,
            ),
          ),
        );
      }
      if (mounted) unawaited(_load());
    } catch (e) {
      if (!mounted) return;
      showConduitSnackBar(
        messenger,
        '触发失败: ${e.toString().replaceFirst('Bad state: ', '')}',
      );
    } finally {
      if (mounted) setState(() => _runningIds.remove(job.id));
    }
  }

  void _openLastSession(String sessionId) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          scope: widget.scope,
          sessionId: sessionId,
        ),
      ),
    );
  }

  String _formatLastRun(int ms) {
    if (ms <= 0) return '';
    final diff = DateTime.now()
        .difference(DateTime.fromMillisecondsSinceEpoch(ms));
    if (diff.inMinutes < 1) return '刚刚';
    if (diff.inMinutes < 60) return '${diff.inMinutes}m前';
    if (diff.inHours < 24) return '${diff.inHours}h前';
    return '${diff.inDays}d前';
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.scope.directory,
      builder: (context, _) {
        final items = widget.scope.directory.automations;
        return Scaffold(
          appBar: AppBar(
            title: const Text('自动化与后台任务'),
            actions: [
              IconButton(
                key: const Key('automations_refresh_button'),
                tooltip: '刷新',
                icon: const Icon(Icons.refresh_rounded, size: 20),
                onPressed: _loading ? null : _load,
              ),
            ],
          ),
          body: _loading
              ? const Center(child: CircularProgressIndicator(strokeWidth: 2))
              : _error != null
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(24),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            const Icon(
                              Icons.error_outline_rounded,
                              size: 38,
                              color: ConduitColors.rose,
                            ),
                            const SizedBox(height: 10),
                            Text(
                              _error!,
                              textAlign: TextAlign.center,
                              style: const TextStyle(
                                color: ConduitColors.textSecondary,
                                fontSize: 13,
                              ),
                            ),
                            const SizedBox(height: 14),
                            FilledButton.tonal(
                              onPressed: _load,
                              child: const Text('重试'),
                            ),
                          ],
                        ),
                      ),
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView(
                        padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
                        children: [
                          Container(
                            padding: const EdgeInsets.all(12),
                            decoration: BoxDecoration(
                              color: ConduitColors.surfaceElevated
                                  .withValues(alpha: 0.7),
                              borderRadius: BorderRadius.circular(12),
                              border: Border.all(color: ConduitColors.border),
                            ),
                            child: const Row(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Icon(
                                  Icons.info_outline_rounded,
                                  size: 16,
                                  color: ConduitColors.cyan,
                                ),
                                SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    '可在此查看定时任务与后台服务状态，并对定时任务发起单次立即执行。启停定时计划或修改 Cron 请在电脑端管理面板操作。',
                                    style: TextStyle(
                                      fontSize: 12,
                                      color: ConduitColors.textSecondary,
                                      height: 1.4,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                          ),
                          const SizedBox(height: 14),
                          if (items.isEmpty)
                            const Padding(
                              padding: EdgeInsets.symmetric(vertical: 48),
                              child: Column(
                                children: [
                                  Icon(
                                    Icons.schedule_rounded,
                                    size: 40,
                                    color: ConduitColors.textMuted,
                                  ),
                                  SizedBox(height: 10),
                                  Text(
                                    '当前主机暂无自动化或后台任务',
                                    style: TextStyle(
                                      fontSize: 14,
                                      color: ConduitColors.textSecondary,
                                    ),
                                  ),
                                ],
                              ),
                            )
                          else
                            for (final job in items) ...[
                              _AutomationCard(
                                job: job,
                                isTriggering: _runningIds.contains(job.id),
                                lastRunAge:
                                    _formatLastRun(job.lastRunAtMs.toInt()),
                                onRunNow: job.canRunNow && !job.protected
                                    ? () => _triggerRunNow(job)
                                    : null,
                                onOpenLastSession:
                                    job.lastRunSessionId.isNotEmpty
                                        ? () => _openLastSession(
                                              job.lastRunSessionId,
                                            )
                                        : null,
                              ),
                              const SizedBox(height: 10),
                            ],
                        ],
                      ),
                    ),
        );
      },
    );
  }
}

class _AutomationCard extends StatelessWidget {
  const _AutomationCard({
    required this.job,
    required this.isTriggering,
    required this.lastRunAge,
    this.onRunNow,
    this.onOpenLastSession,
  });

  final AutomationJob job;
  final bool isTriggering;
  final String lastRunAge;
  final VoidCallback? onRunNow;
  final VoidCallback? onOpenLastSession;

  @override
  Widget build(BuildContext context) {
    final isSchedule = job.kind == AutomationKind.AUTOMATION_KIND_SCHEDULE;
    final kindColor = isSchedule ? ConduitColors.cyan : ConduitColors.accent;
    final kindLabel = isSchedule ? '定时任务' : '后台服务';

    return Card(
      key: Key('automation_card_${job.id}'),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(
                  isSchedule
                      ? Icons.schedule_rounded
                      : Icons.settings_input_component_rounded,
                  size: 18,
                  color: kindColor,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    job.name.isNotEmpty ? job.name : job.id,
                    style: const TextStyle(
                      fontSize: 14.5,
                      fontWeight: FontWeight.w700,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                const SizedBox(width: 6),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: kindColor.withValues(alpha: 0.14),
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Text(
                    kindLabel,
                    style: TextStyle(
                      fontSize: 10.5,
                      fontWeight: FontWeight.w600,
                      color: kindColor,
                    ),
                  ),
                ),
                if (job.protected) ...[
                  const SizedBox(width: 6),
                  Container(
                    key: Key('automation_protected_${job.id}'),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 7,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: ConduitColors.emerald.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(6),
                    ),
                    child: const Text(
                      '受保护',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.emerald,
                      ),
                    ),
                  ),
                ],
              ],
            ),
            if (job.description.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                job.description,
                style: const TextStyle(
                  fontSize: 12.5,
                  color: ConduitColors.textSecondary,
                  height: 1.4,
                ),
              ),
            ],
            if (job.scheduleText.isNotEmpty) ...[
              const SizedBox(height: 8),
              Row(
                children: [
                  const Icon(
                    Icons.repeat_rounded,
                    size: 13,
                    color: ConduitColors.textMuted,
                  ),
                  const SizedBox(width: 5),
                  Expanded(
                    child: Text(
                      job.scheduleText,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11.5,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                ],
              ),
            ],
            if (onRunNow != null || onOpenLastSession != null) ...[
              const SizedBox(height: 12),
              Row(
                children: [
                  if (onOpenLastSession != null)
                    Expanded(
                      child: OutlinedButton.icon(
                        key: Key('automation_last_session_${job.id}'),
                        onPressed: onOpenLastSession,
                        style: OutlinedButton.styleFrom(
                          foregroundColor: ConduitColors.textPrimary,
                          side: const BorderSide(
                            color: ConduitColors.borderStrong,
                          ),
                          visualDensity: VisualDensity.compact,
                        ),
                        icon: const Icon(Icons.history_rounded, size: 15),
                        label: Text(
                          lastRunAge.isNotEmpty
                              ? '最近执行 ($lastRunAge)'
                              : '查看最近执行',
                          style: const TextStyle(fontSize: 12),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ),
                  if (onOpenLastSession != null && onRunNow != null)
                    const SizedBox(width: 8),
                  if (onRunNow != null)
                    FilledButton.icon(
                      key: Key('automation_run_now_${job.id}'),
                      onPressed: isTriggering ? null : onRunNow,
                      style: FilledButton.styleFrom(
                        backgroundColor: ConduitColors.cyan,
                        foregroundColor: Colors.black,
                        visualDensity: VisualDensity.compact,
                      ),
                      icon: isTriggering
                          ? const SizedBox(
                              width: 13,
                              height: 13,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: Colors.black,
                              ),
                            )
                          : const Icon(Icons.play_arrow_rounded, size: 16),
                      label: const Text(
                        '立即执行',
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}
