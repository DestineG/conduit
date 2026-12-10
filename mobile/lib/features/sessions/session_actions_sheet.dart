import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_controller.dart';
import '../../gen/proto/conduit/v1/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

/// Standard `conduit.session.v1` capability extension identifiers.
class SessionManageCaps {
  SessionManageCaps._();

  static const String rename = 'conduit.session.v1:rename';
  static const String pin = 'conduit.session.v1:pin';
  static const String archive = 'conduit.session.v1:archive';
  static const String delete = 'conduit.session.v1:delete';

  static bool canRename(Session s) =>
      s.hasCapabilities() && s.capabilities.extensions.contains(rename);

  static bool canPin(Session s) =>
      s.hasCapabilities() && s.capabilities.extensions.contains(pin);

  static bool canArchive(Session s) =>
      s.hasCapabilities() && s.capabilities.extensions.contains(archive);

  static bool canDelete(Session s) =>
      (s.hasCapabilities() && s.capabilities.extensions.contains(delete)) ||
      s.status == SessionStatus.SESSION_STATUS_ERROR;

  static bool hasAnyAction(Session s) =>
      canRename(s) || canPin(s) || canArchive(s) || canDelete(s);
}

enum _SessionMenuAction { pin, rename, archive, delete }

/// Opens the unified capability-driven session management bottom sheet.
/// Returns the selected action from the sheet before opening any follow-up
/// dialog so route transitions never overlap.
Future<void> showSessionActionsSheet({
  required BuildContext context,
  required ConduitController controller,
  required Session session,
  VoidCallback? onDeleted,
}) async {
  final canPin = SessionManageCaps.canPin(session);
  final canRename = SessionManageCaps.canRename(session);
  final canArchive = SessionManageCaps.canArchive(session);
  final canDelete = SessionManageCaps.canDelete(session);
  final isErrorOrphanOnly =
      !(session.hasCapabilities() &&
          session.capabilities.extensions.contains(SessionManageCaps.delete)) &&
      session.status == SessionStatus.SESSION_STATUS_ERROR;

  final messenger = ScaffoldMessenger.of(context);
  messenger.clearSnackBars();

  if (!canPin && !canRename && !canArchive && !canDelete) {
    if (!context.mounted) return;
    showConduitSnackBar(messenger, '当前会话暂不支持管理操作');
    return;
  }

  final selected = await showModalBottomSheet<_SessionMenuAction>(
    context: context,
    backgroundColor: ConduitColors.surface,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (sheetCtx) {
      return SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(8, 12, 8, 12),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(14, 2, 14, 10),
                child: Text(
                  session.title.isNotEmpty ? session.title : session.sessionId,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.textSecondary,
                  ),
                ),
              ),
              const Divider(height: 1),
              if (canPin)
                ListTile(
                  key: const Key('session_action_pin'),
                  leading: Icon(
                    session.pinned
                        ? Icons.push_pin_outlined
                        : Icons.push_pin_rounded,
                    color: ConduitColors.cyan,
                  ),
                  title: Text(session.pinned ? '取消置顶' : '置顶会话'),
                  onTap: () =>
                      Navigator.of(sheetCtx).pop(_SessionMenuAction.pin),
                ),
              if (canRename)
                ListTile(
                  key: const Key('session_action_rename'),
                  leading: const Icon(
                    Icons.edit_outlined,
                    color: ConduitColors.accent,
                  ),
                  title: const Text('重命名'),
                  onTap: () =>
                      Navigator.of(sheetCtx).pop(_SessionMenuAction.rename),
                ),
              if (canArchive)
                ListTile(
                  key: const Key('session_action_archive'),
                  leading: Icon(
                    session.archived
                        ? Icons.unarchive_outlined
                        : Icons.archive_outlined,
                    color: ConduitColors.amber,
                  ),
                  title: Text(session.archived ? '取消归档' : '归档会话'),
                  onTap: () =>
                      Navigator.of(sheetCtx).pop(_SessionMenuAction.archive),
                ),
              if (canDelete)
                ListTile(
                  key: const Key('session_action_delete'),
                  leading: const Icon(
                    Icons.delete_outline_rounded,
                    color: ConduitColors.rose,
                  ),
                  title: Text(
                    isErrorOrphanOnly ? '清理记录' : '删除会话',
                    style: const TextStyle(color: ConduitColors.rose),
                  ),
                  onTap: () =>
                      Navigator.of(sheetCtx).pop(_SessionMenuAction.delete),
                ),
            ],
          ),
        ),
      );
    },
  );

  if (selected == null) return;

  switch (selected) {
    case _SessionMenuAction.pin:
      try {
        await controller.updateSession(
          session.sessionId,
          pinned: !session.pinned,
        );
        showConduitSnackBar(
          messenger,
          session.pinned ? '已取消置顶' : '已置顶会话',
        );
      } catch (e) {
        showConduitSnackBar(
          messenger,
          '操作失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
      return;

    case _SessionMenuAction.rename:
      if (!context.mounted) return;
      final nextTitle = await showDialog<String>(
        context: context,
        builder: (_) => _RenameSessionDialog(initialTitle: session.title),
      );
      if (nextTitle == null || nextTitle.trim().isEmpty) return;
      try {
        await controller.updateSession(
          session.sessionId,
          title: nextTitle.trim(),
        );
        showConduitSnackBar(messenger, '已更新会话标题');
      } catch (e) {
        showConduitSnackBar(
          messenger,
          '重命名失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
      return;

    case _SessionMenuAction.archive:
      final nextArchived = !session.archived;
      try {
        await controller.updateSession(
          session.sessionId,
          archived: nextArchived,
        );
        showConduitSnackBar(
          messenger,
          nextArchived ? '已归档会话' : '已取消归档',
          action: nextArchived
              ? SnackBarAction(
                  label: '撤销',
                  onPressed: () async {
                    try {
                      await controller.updateSession(
                        session.sessionId,
                        archived: false,
                      );
                    } catch (_) {}
                  },
                )
              : null,
        );
      } catch (e) {
        showConduitSnackBar(
          messenger,
          '归档失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
      return;

    case _SessionMenuAction.delete:
      if (!context.mounted) return;
      final confirmed = await showDialog<bool>(
        context: context,
        builder: (dialogCtx) => AlertDialog(
          backgroundColor: ConduitColors.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(14),
            side: BorderSide(color: ConduitColors.rose.withValues(alpha: 0.5)),
          ),
          title: Row(
            children: [
              const Icon(Icons.warning_amber_rounded,
                  color: ConduitColors.rose),
              const SizedBox(width: 8),
              Text(
                isErrorOrphanOnly ? '确认清理记录？' : '确认永久删除？',
                style: const TextStyle(fontSize: 16),
              ),
            ],
          ),
          content: Text(
            isErrorOrphanOnly
                ? '将清理该异常会话的本地记录，清理后不会再次出现。'
                : '删除后将永久移除该对话及全部记录，不可恢复；若仅需隐藏请使用归档。',
            style: const TextStyle(
              color: ConduitColors.textSecondary,
              height: 1.45,
              fontSize: 13.5,
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(dialogCtx).pop(false),
              child: const Text('取消'),
            ),
            FilledButton(
              key: const Key('delete_session_confirm'),
              style: FilledButton.styleFrom(
                backgroundColor: ConduitColors.rose,
                foregroundColor: Colors.white,
              ),
              onPressed: () => Navigator.of(dialogCtx).pop(true),
              child: Text(isErrorOrphanOnly ? '确认清理' : '确认删除'),
            ),
          ],
        ),
      );
      if (confirmed != true) return;
      try {
        await controller.deleteSession(
          session.sessionId,
          localOnly: isErrorOrphanOnly,
        );
        showConduitSnackBar(
          messenger,
          isErrorOrphanOnly ? '已清理异常记录' : '已删除会话',
        );
        onDeleted?.call();
      } catch (e) {
        showConduitSnackBar(
          messenger,
          '删除失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
      return;
  }
}

/// Dedicated stateful rename dialog so its [TextEditingController] is disposed
/// only after the dialog route exit animation fully unmounts the [TextField].
class _RenameSessionDialog extends StatefulWidget {
  const _RenameSessionDialog({required this.initialTitle});

  final String initialTitle;

  @override
  State<_RenameSessionDialog> createState() => _RenameSessionDialogState();
}

class _RenameSessionDialogState extends State<_RenameSessionDialog> {
  late final TextEditingController _controller;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.initialTitle);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _submit() {
    final trimmed = _controller.text.trim();
    if (trimmed.isEmpty) return;
    Navigator.of(context).pop(trimmed);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      backgroundColor: ConduitColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: const BorderSide(color: ConduitColors.borderStrong),
      ),
      title: const Text('重命名会话', style: TextStyle(fontSize: 16)),
      content: TextField(
        key: const Key('rename_session_input'),
        controller: _controller,
        autofocus: true,
        textInputAction: TextInputAction.done,
        onSubmitted: (_) => _submit(),
        decoration: const InputDecoration(
          hintText: '输入新标题...',
          isDense: true,
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('取消'),
        ),
        FilledButton(
          key: const Key('rename_session_confirm'),
          onPressed: _submit,
          child: const Text('保存'),
        ),
      ],
    );
  }
}
