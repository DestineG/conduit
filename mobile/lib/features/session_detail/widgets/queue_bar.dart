import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../gen/proto/conduit/v3/session.pbenum.dart';
import '../../../theme/conduit_theme.dart';

/// Collapsible gateway message queue bar above the composer.
/// Supports reordering, pause/resume, pull-to-draft (text + attachments),
/// immediate flush, deletion, attachment preview, and crash-recovery
/// `NEEDS_CONFIRM` (resend / discard) actions.
class MessageQueueBar extends StatelessWidget {
  const MessageQueueBar({
    super.key,
    required this.items,
    required this.paused,
    required this.pausedReason,
    required this.expanded,
    required this.onToggleExpand,
    required this.onTogglePause,
    required this.onPullToDraft,
    required this.onMoveUp,
    required this.onMoveDown,
    required this.onFlushNow,
    required this.onRemove,
    required this.onConfirmResend,
    required this.onConfirmDiscard,
    this.actionMask = 0,
    this.actionBlockReason = '',
    this.onPreviewAttachments,
  });

  final List<QueueItem> items;
  final bool paused;
  final String pausedReason;
  final bool expanded;
  final VoidCallback onToggleExpand;
  final VoidCallback onTogglePause;
  final ValueChanged<QueueItem> onPullToDraft;
  final ValueChanged<QueueItem> onMoveUp;
  final ValueChanged<QueueItem> onMoveDown;
  final ValueChanged<QueueItem> onFlushNow;
  final ValueChanged<QueueItem> onRemove;
  final ValueChanged<QueueItem> onConfirmResend;
  final ValueChanged<QueueItem> onConfirmDiscard;
  final int actionMask;
  final String actionBlockReason;
  final void Function(List<AttachmentRef> attachments, int initialIndex)?
      onPreviewAttachments;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();

    final needsConfirmCount = items
        .where((i) => i.state == QueueItemState.QUEUE_ITEM_STATE_NEEDS_CONFIRM)
        .length;
    final accent = needsConfirmCount > 0 || paused
        ? ConduitColors.amber
        : ConduitColors.cyan;

    final canDispatchNow = (actionMask &
            SessionActionFlag.SESSION_ACTION_FLAG_DISPATCH_NOW.value) !=
        0;
    final canSteer =
        (actionMask & SessionActionFlag.SESSION_ACTION_FLAG_STEER.value) != 0;
    final canInterruptAndSend = (actionMask &
            SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT_AND_SEND.value) !=
        0;
    final IconData flushIcon;
    final Color flushColor;
    final String flushTooltip;
    if (canDispatchNow) {
      flushIcon = Icons.send_rounded;
      flushColor = ConduitColors.cyan;
      flushTooltip = '立即发送';
    } else if (canSteer) {
      flushIcon = Icons.bolt_rounded;
      flushColor = ConduitColors.emerald;
      flushTooltip = '运行中直接发送';
    } else if (canInterruptAndSend) {
      flushIcon = Icons.flash_on_rounded;
      flushColor = ConduitColors.amber;
      flushTooltip = '中断当前并立即发送';
    } else {
      flushIcon = Icons.send_rounded;
      flushColor = ConduitColors.textMuted.withValues(alpha: 0.45);
      flushTooltip = actionBlockReason.isNotEmpty
          ? actionBlockReason
          : '当前暂无法立即发送';
    }

    return Container(
      key: const Key('message_queue_bar'),
      margin: const EdgeInsets.only(bottom: 8),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: accent.withValues(alpha: 0.45)),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          InkWell(
            key: const Key('queue_bar_header'),
            borderRadius: BorderRadius.circular(12),
            onTap: onToggleExpand,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
              child: Row(
                children: [
                  Icon(
                    paused
                        ? Icons.pause_circle_outline_rounded
                        : Icons.queue_rounded,
                    size: 16,
                    color: accent,
                  ),
                  const SizedBox(width: 7),
                  Expanded(
                    child: Text(
                      needsConfirmCount > 0
                          ? '队列有 $needsConfirmCount 项待确认 · 共 ${items.length} 条'
                          : (paused
                              ? '队列已暂停 (${items.length})${pausedReason.isNotEmpty ? " · $pausedReason" : ""}'
                              : '待发送队列 (${items.length})'),
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: accent,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  TextButton(
                    key: const Key('queue_pause_resume_button'),
                    onPressed: onTogglePause,
                    style: TextButton.styleFrom(
                      visualDensity: VisualDensity.compact,
                      padding: const EdgeInsets.symmetric(horizontal: 6),
                      foregroundColor: accent,
                    ),
                    child: Text(
                      paused ? '恢复' : '暂停',
                      style: const TextStyle(fontSize: 11.5),
                    ),
                  ),
                  Icon(
                    expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textMuted,
                  ),
                ],
              ),
            ),
          ),
          if (expanded) ...[
            const Divider(height: 1, color: ConduitColors.border),
            ConstrainedBox(
              constraints: const BoxConstraints(maxHeight: 220),
              child: ListView.separated(
                shrinkWrap: true,
                padding: const EdgeInsets.all(8),
                itemCount: items.length,
                separatorBuilder: (_, _) => const SizedBox(height: 6),
                itemBuilder: (_, idx) {
                  final item = items[idx];
                  final needsConfirm = item.state ==
                      QueueItemState.QUEUE_ITEM_STATE_NEEDS_CONFIRM;
                  final dispatching = item.state ==
                      QueueItemState.QUEUE_ITEM_STATE_DISPATCHING;
                  return Container(
                    key: Key('queue_item_${item.itemId}'),
                    padding: const EdgeInsets.fromLTRB(9, 7, 6, 7),
                    decoration: BoxDecoration(
                      color: ConduitColors.canvas,
                      borderRadius: BorderRadius.circular(9),
                      border: Border.all(
                        color: needsConfirm
                            ? ConduitColors.amber.withValues(alpha: 0.55)
                            : ConduitColors.border,
                      ),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            Text(
                              '#${idx + 1}',
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 11,
                                fontWeight: FontWeight.w700,
                                color: accent,
                              ),
                            ),
                            const SizedBox(width: 6),
                            Expanded(
                              child: Text(
                                item.text.trim().isNotEmpty
                                    ? item.text.trim()
                                    : '(仅附件)',
                                style: const TextStyle(
                                  fontSize: 12.5,
                                  color: ConduitColors.textPrimary,
                                ),
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            if (item.attachments.isNotEmpty)
                              InkWell(
                                borderRadius: BorderRadius.circular(6),
                                onTap: onPreviewAttachments == null
                                    ? null
                                    : () => onPreviewAttachments!(
                                          item.attachments,
                                          0,
                                        ),
                                child: Container(
                                  margin: const EdgeInsets.only(left: 4),
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 6,
                                    vertical: 2,
                                  ),
                                  decoration: BoxDecoration(
                                    color: ConduitColors.cyan
                                        .withValues(alpha: 0.14),
                                    borderRadius: BorderRadius.circular(6),
                                  ),
                                  child: Text(
                                    '📎 ${item.attachments.length}',
                                    style: const TextStyle(
                                      fontSize: 10.5,
                                      color: ConduitColors.cyan,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                ),
                              ),
                            if (!dispatching && !needsConfirm) ...[
                              IconButton(
                                key: Key('queue_pull_${item.itemId}'),
                                tooltip: '拉回编辑',
                                icon: const Icon(
                                  Icons.edit_outlined,
                                  size: 16,
                                  color: ConduitColors.textSecondary,
                                ),
                                visualDensity: VisualDensity.compact,
                                constraints: const BoxConstraints(),
                                padding: const EdgeInsets.all(4),
                                onPressed: () => onPullToDraft(item),
                              ),
                              if (idx > 0)
                                IconButton(
                                  tooltip: '上移',
                                  icon: const Icon(
                                    Icons.arrow_upward_rounded,
                                    size: 15,
                                    color: ConduitColors.textMuted,
                                  ),
                                  visualDensity: VisualDensity.compact,
                                  constraints: const BoxConstraints(),
                                  padding: const EdgeInsets.all(4),
                                  onPressed: () => onMoveUp(item),
                                ),
                              if (idx < items.length - 1)
                                IconButton(
                                  tooltip: '下移',
                                  icon: const Icon(
                                    Icons.arrow_downward_rounded,
                                    size: 15,
                                    color: ConduitColors.textMuted,
                                  ),
                                  visualDensity: VisualDensity.compact,
                                  constraints: const BoxConstraints(),
                                  padding: const EdgeInsets.all(4),
                                  onPressed: () => onMoveDown(item),
                                ),
                              IconButton(
                                key: Key('queue_flush_${item.itemId}'),
                                tooltip: flushTooltip,
                                icon: Icon(
                                  flushIcon,
                                  size: 15,
                                  color: flushColor,
                                ),
                                visualDensity: VisualDensity.compact,
                                constraints: const BoxConstraints(),
                                padding: const EdgeInsets.all(4),
                                onPressed: () => onFlushNow(item),
                              ),
                              IconButton(
                                tooltip: '删除',
                                icon: const Icon(
                                  Icons.close_rounded,
                                  size: 16,
                                  color: ConduitColors.rose,
                                ),
                                visualDensity: VisualDensity.compact,
                                constraints: const BoxConstraints(),
                                padding: const EdgeInsets.all(4),
                                onPressed: () => onRemove(item),
                              ),
                            ],
                          ],
                        ),
                        if (item.flushOnIdle && !needsConfirm && !dispatching) ...[
                          const SizedBox(height: 4),
                          Row(
                            key: Key('queue_flush_on_idle_${item.itemId}'),
                            children: const [
                              Icon(
                                Icons.hourglass_top_rounded,
                                size: 12,
                                color: ConduitColors.amber,
                              ),
                              SizedBox(width: 4),
                              Text(
                                '等待当前停止后即刻发送…',
                                style: TextStyle(
                                  fontSize: 11,
                                  fontWeight: FontWeight.w600,
                                  color: ConduitColors.amber,
                                ),
                              ),
                            ],
                          ),
                        ],
                        if (needsConfirm) ...[
                          const SizedBox(height: 6),
                          Row(
                            children: [
                              const Expanded(
                                child: Text(
                                  '网关重启前该指令正在派发，请确认是否重发：',
                                  style: TextStyle(
                                    fontSize: 11,
                                    color: ConduitColors.amber,
                                  ),
                                ),
                              ),
                              TextButton(
                                key: Key('queue_confirm_discard_${item.itemId}'),
                                onPressed: () => onConfirmDiscard(item),
                                style: TextButton.styleFrom(
                                  visualDensity: VisualDensity.compact,
                                  foregroundColor: ConduitColors.rose,
                                ),
                                child: const Text(
                                  '丢弃',
                                  style: TextStyle(fontSize: 11.5),
                                ),
                              ),
                              FilledButton(
                                key: Key('queue_confirm_resend_${item.itemId}'),
                                onPressed: () => onConfirmResend(item),
                                style: FilledButton.styleFrom(
                                  visualDensity: VisualDensity.compact,
                                  backgroundColor: ConduitColors.amber,
                                  foregroundColor: Colors.black,
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 10,
                                  ),
                                ),
                                child: const Text(
                                  '重发',
                                  style: TextStyle(
                                    fontSize: 11.5,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ],
                      ],
                    ),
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
