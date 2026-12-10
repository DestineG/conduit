import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v2/event.pb.dart';
import '../../../theme/conduit_theme.dart';

/// Gateway-persisted message queue bar rendered above the composer.
/// Shows `#1/#2...` numbering, compact `📎 N` attachment badges even when
/// prompt text is present, and flush/pull-to-edit/remove/resume actions.
class MessageQueueBar extends StatelessWidget {
  const MessageQueueBar({
    super.key,
    required this.count,
    required this.paused,
    required this.expanded,
    required this.items,
    required this.onToggleExpand,
    required this.onResume,
    required this.onFlushNow,
    required this.onPullToEdit,
    required this.onRemove,
  });

  final int count;
  final bool paused;
  final bool expanded;
  final List<QueuedTurn> items;
  final VoidCallback onToggleExpand;
  final VoidCallback onResume;
  final ValueChanged<QueuedTurn> onFlushNow;
  final ValueChanged<QueuedTurn> onPullToEdit;
  final ValueChanged<QueuedTurn> onRemove;

  @override
  Widget build(BuildContext context) {
    final accent = paused ? ConduitColors.rose : ConduitColors.cyan;
    return Container(
      key: const Key('message_queue_bar'),
      decoration: BoxDecoration(
        color: accent.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: accent.withValues(alpha: 0.4)),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          InkWell(
            key: const Key('message_queue_header'),
            borderRadius: BorderRadius.circular(10),
            onTap: onToggleExpand,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
              child: Row(
                children: [
                  Icon(
                    paused
                        ? Icons.pause_circle_outline_rounded
                        : Icons.queue_rounded,
                    size: 15,
                    color: accent,
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      paused
                          ? '队列已暂停 ($count)'
                          : '队列 ($count) · 完成后自动发送',
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: accent,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (paused)
                    TextButton(
                      key: const Key('queue_resume_button'),
                      onPressed: onResume,
                      style: TextButton.styleFrom(
                        foregroundColor: ConduitColors.emerald,
                        visualDensity: VisualDensity.compact,
                        padding: const EdgeInsets.symmetric(horizontal: 8),
                        minimumSize: Size.zero,
                      ),
                      child: const Text('继续', style: TextStyle(fontSize: 12)),
                    ),
                  Icon(
                    expanded
                        ? Icons.keyboard_arrow_down_rounded
                        : Icons.keyboard_arrow_up_rounded,
                    size: 16,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (expanded && items.isNotEmpty) ...[
            const Divider(height: 1, color: ConduitColors.border),
            ConstrainedBox(
              constraints: const BoxConstraints(maxHeight: 160),
              child: ListView.separated(
                shrinkWrap: true,
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                itemCount: items.length,
                separatorBuilder: (_, _) => const SizedBox(height: 6),
                itemBuilder: (_, idx) {
                  final item = items[idx];
                  final attCount = item.attachments.length;
                  final textPreview = item.prompt.trim().isNotEmpty
                      ? item.prompt.trim()
                      : '[$attCount 个附件]';
                  return Row(
                    key: Key('queued_item_${item.queueId}'),
                    children: [
                      Text(
                        '#${idx + 1}',
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          fontWeight: FontWeight.w600,
                          color: ConduitColors.cyan,
                        ),
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          textPreview,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 12,
                            color: ConduitColors.textPrimary,
                          ),
                        ),
                      ),
                      if (attCount > 0) ...[
                        const SizedBox(width: 4),
                        Container(
                          key: Key('queued_item_att_badge_${item.queueId}'),
                          padding: const EdgeInsets.symmetric(
                            horizontal: 5,
                            vertical: 1,
                          ),
                          decoration: BoxDecoration(
                            color: ConduitColors.surface,
                            borderRadius: BorderRadius.circular(5),
                            border: Border.all(
                              color: ConduitColors.cyan.withValues(alpha: 0.45),
                            ),
                          ),
                          child: Text(
                            '📎 $attCount',
                            style: const TextStyle(
                              fontSize: 10,
                              color: ConduitColors.cyan,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                      IconButton(
                        key: Key('queue_flush_${item.queueId}'),
                        tooltip: '立即发出',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onFlushNow(item),
                        icon: const Icon(
                          Icons.send_rounded,
                          color: ConduitColors.emerald,
                        ),
                      ),
                      IconButton(
                        key: Key('queue_edit_${item.queueId}'),
                        tooltip: '拉回编辑',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onPullToEdit(item),
                        icon: const Icon(
                          Icons.edit_outlined,
                          color: ConduitColors.cyan,
                        ),
                      ),
                      IconButton(
                        key: Key('queue_remove_${item.queueId}'),
                        tooltip: '移除',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onRemove(item),
                        icon: const Icon(
                          Icons.close_rounded,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ],
                  );
                },
              ),
            ),
          ],
        ],
      ),
    );
  }
}
