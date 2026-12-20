import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

/// Long-press action sheet for renaming, pinning, starring, archiving,
/// clearing attention, or deleting a session via `AnnotateSession` / `DeleteSession`.
Future<void> showSessionActionsSheet({
  required BuildContext context,
  required ConduitAppScope scope,
  required SessionRow row,
}) async {
  if (row.sourceReadOnly || row.kind == SessionKind.SESSION_KIND_SUBAGENT) {
    return;
  }
  FocusManager.instance.primaryFocus?.unfocus();
  final messenger = ScaffoldMessenger.of(context);
  final action = await showModalBottomSheet<String>(
    context: context,
    barrierColor: context.palette.scrim,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
      side: BorderSide(color: context.palette.borderStrong),
    ),
    builder: (ctx) => SafeArea(
      top: false,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 36,
            height: 4,
            margin: const EdgeInsets.only(top: 10, bottom: 8),
            decoration: BoxDecoration(
              color: ctx.palette.borderStrong,
              borderRadius: BorderRadius.circular(999),
            ),
          ),
          ListTile(
            leading: Icon(
              row.pinned ? Icons.push_pin_outlined : Icons.push_pin_rounded,
              color: ctx.palette.accent,
            ),
            title: Text(row.pinned ? '取消置顶' : '置顶会话'),
            onTap: () => Navigator.of(ctx).pop('pin'),
          ),
          ListTile(
            leading: Icon(
              Icons.drive_file_rename_outline_rounded,
              color: ctx.palette.cyan,
            ),
            title: const Text('重命名'),
            onTap: () => Navigator.of(ctx).pop('rename'),
          ),
          if (row.attentionFlags != 0)
            ListTile(
              leading: Icon(
                Icons.notifications_off_outlined,
                color: ctx.palette.amber,
              ),
              title: const Text('清除异常提醒角标'),
              onTap: () => Navigator.of(ctx).pop('ack_attention'),
            ),
          ListTile(
            leading: Icon(
              row.archived ? Icons.unarchive_outlined : Icons.archive_outlined,
              color: ctx.palette.textSecondary,
            ),
            title: Text(row.archived ? '取消归档' : '归档会话'),
            onTap: () => Navigator.of(ctx).pop('archive'),
          ),
          ListTile(
            leading: Icon(
              Icons.delete_outline_rounded,
              color: ctx.palette.rose,
            ),
            title: Text('删除会话', style: TextStyle(color: ctx.palette.rose)),
            onTap: () => Navigator.of(ctx).pop('delete'),
          ),
          const SizedBox(height: 6),
        ],
      ),
    ),
  );
  FocusManager.instance.primaryFocus?.unfocus();
  if (!context.mounted || action == null) return;

  try {
    switch (action) {
      case 'pin':
        await scope.commands.annotateSession(
          sessionId: row.sessionId,
          pinned: !row.pinned,
        );
        if (context.mounted) {
          showConduitSnackBar(messenger, row.pinned ? '已取消置顶' : '已置顶会话');
        }
      case 'archive':
        await scope.commands.annotateSession(
          sessionId: row.sessionId,
          archived: !row.archived,
        );
        if (context.mounted) {
          showConduitSnackBar(messenger, row.archived ? '已恢复会话' : '已归档会话');
        }
      case 'ack_attention':
        await scope.commands.ackAttention(row.sessionId);
        if (context.mounted) {
          showConduitSnackBar(messenger, '已清除提醒角标');
        }
      case 'rename':
        final ctrl = TextEditingController(text: row.title);
        final nextTitle = await showDialog<String>(
          context: context,
          builder: (ctx) => AlertDialog(
            backgroundColor: ctx.palette.surface,
            title: const Text('重命名会话', style: TextStyle(fontSize: 16)),
            content: TextField(
              controller: ctrl,
              autofocus: true,
              decoration: const InputDecoration(hintText: '输入新会话标题'),
            ),
            actions: [
              TextButton(
                style: TextButton.styleFrom(
                  foregroundColor: ctx.palette.textSecondary,
                ),
                onPressed: () => Navigator.of(ctx).pop(),
                child: const Text('取消'),
              ),
              FilledButton(
                style: FilledButton.styleFrom(
                  backgroundColor: ctx.palette.ctaFill,
                  foregroundColor: ctx.palette.ctaForeground,
                ),
                onPressed: () => Navigator.of(ctx).pop(ctrl.text.trim()),
                child: const Text('保存'),
              ),
            ],
          ),
        );
        ctrl.dispose();
        if (nextTitle != null && nextTitle.isNotEmpty) {
          await scope.commands.annotateSession(
            sessionId: row.sessionId,
            title: nextTitle,
          );
          if (context.mounted) {
            showConduitSnackBar(messenger, '已重命名为「$nextTitle」');
          }
        }
      case 'delete':
        final ok = await showDialog<bool>(
          context: context,
          builder: (ctx) => AlertDialog(
            backgroundColor: ctx.palette.surface,
            title: const Text('删除会话', style: TextStyle(fontSize: 16)),
            content: Text(
              '确认移除会话「${row.title.isNotEmpty ? row.title : row.sessionId}」？',
              style: TextStyle(color: ctx.palette.textSecondary),
            ),
            actions: [
              TextButton(
                style: TextButton.styleFrom(
                  foregroundColor: ctx.palette.textSecondary,
                ),
                onPressed: () => Navigator.of(ctx).pop(false),
                child: const Text('取消'),
              ),
              FilledButton(
                style: FilledButton.styleFrom(
                  backgroundColor: ctx.palette.rose,
                  foregroundColor: ctx.palette.ctaForeground,
                ),
                onPressed: () => Navigator.of(ctx).pop(true),
                child: const Text('确认删除'),
              ),
            ],
          ),
        );
        if (ok == true) {
          await scope.commands.deleteSession(row.sessionId);
          if (context.mounted) {
            showConduitSnackBar(messenger, '已删除会话');
          }
        }
    }
  } catch (e) {
    if (context.mounted) {
      showConduitSnackBar(messenger, '操作失败: $e');
    }
  }
}
