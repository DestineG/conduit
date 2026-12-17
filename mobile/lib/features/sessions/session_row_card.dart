import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import 'sessions_page.dart';

class SessionRowCard extends StatelessWidget {
  const SessionRowCard({
    super.key,
    required this.row,
    required this.showAccountBadge,
    required this.onTap,
    required this.onLongPress,
    this.compact = false,
    this.showWorkspaceBadge = false,
  });

  final SessionRow row;
  final bool showAccountBadge;
  final VoidCallback onTap;
  final VoidCallback onLongPress;
  final bool compact;
  final bool showWorkspaceBadge;

  @override
  Widget build(BuildContext context) {
    final meta = sessionPhaseMeta(context, row.phase, row.attentionFlags);
    final hasError =
        (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_ERROR.value) != 0;
    final hasQuota =
        (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_QUOTA.value) != 0;

    return InkWell(
      key: Key('session_card_${row.sessionId}'),
      borderRadius: BorderRadius.circular(14),
      onTap: onTap,
      onLongPress: row.kind == SessionKind.SESSION_KIND_SUBAGENT
          ? null
          : onLongPress,
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: 12,
          vertical: compact ? 9 : 11,
        ),
        decoration: BoxDecoration(
          color: compact
              ? context.palette.surfaceElevated
              : context.palette.surface,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: context.palette.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                SessionPhaseDot(phase: row.phase, color: meta.color, size: 8),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    row.title.isNotEmpty ? row.title : '未命名会话',
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: context.palette.textPrimary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                if (row.pinned)
                  Padding(
                    padding: EdgeInsets.only(left: 4),
                    child: Icon(
                      Icons.push_pin_rounded,
                      size: 13,
                      color: context.palette.accent,
                    ),
                  ),
                const SizedBox(width: 6),
                Text(
                  formatRelativeTime(row.updatedAtMs.toInt()),
                  style: ConduitTheme.tabularMonoStyle.copyWith(
                    fontSize: 11,
                    color: context.palette.textMuted,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                MiniBadge(
                  label: row.phaseLabel.isNotEmpty
                      ? row.phaseLabel
                      : meta.label,
                  color: meta.color,
                ),
                if (row.phaseReason.isNotEmpty)
                  Text(
                    row.phaseReason,
                    style: TextStyle(
                      fontSize: 10.5,
                      color: context.palette.textSecondary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                if (row.pendingInputCount > 0)
                  MiniBadge(
                    label: '待选择 ${row.pendingInputCount}',
                    color: context.palette.amber,
                  ),
                if (row.pendingApprovalCount > 0)
                  MiniBadge(
                    label: '待审批 ${row.pendingApprovalCount}',
                    color: context.palette.amber,
                  ),
                if (hasQuota)
                  MiniBadge(label: '额度受限', color: context.palette.amber),
                if (hasError)
                  MiniBadge(label: '出错', color: context.palette.rose),
                if (row.queueCount > 0)
                  MiniBadge(
                    label: row.queuePaused
                        ? '队列已暂停(${row.queueCount})'
                        : '排队 ${row.queueCount}',
                    color: context.palette.cyan,
                  ),
                if (row.hasDraft)
                  MiniBadge(label: '草稿', color: context.palette.textSecondary),
                if (showWorkspaceBadge && row.workspaceName.isNotEmpty)
                  Text(
                    row.workspaceName,
                    style: TextStyle(
                      fontSize: 11,
                      color: context.palette.textMuted,
                    ),
                  ),
                if (showAccountBadge && row.accountLabel.isNotEmpty)
                  MiniBadge(
                    label: row.accountLabel,
                    color: context.palette.textSecondary,
                  ),
                if (row.activeModelLabel.isNotEmpty)
                  Text(
                    row.activeModelLabel,
                    style: ConduitTheme.tabularMonoStyle.copyWith(
                      fontSize: 10.5,
                      color: context.palette.textMuted,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class MiniBadge extends StatelessWidget {
  const MiniBadge({super.key, required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(5),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}

String formatRelativeTime(int ms) {
  if (ms <= 0) return '';
  final diff = DateTime.now().difference(
    DateTime.fromMillisecondsSinceEpoch(ms),
  );
  if (diff.inSeconds < 60) return '刚刚';
  if (diff.inMinutes < 60) return '${diff.inMinutes}m前';
  if (diff.inHours < 24) return '${diff.inHours}h前';
  return '${diff.inDays}d前';
}
