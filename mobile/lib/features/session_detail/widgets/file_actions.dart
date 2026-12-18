import '../../../widgets/conduit_sheet.dart';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/upload_and_vfs.dart';
import 'file_transfer_flow.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import 'file_preview_page.dart';

/// Opens the available actions for a linked file or artifact.
Future<void> showFileActionBottomSheet({
  required BuildContext context,
  required VfsClient media,
  required String sessionId,
  required ParsedTimelineLink link,
  ValueChanged<String>? onQuoteIntoComposer,
}) async {
  FocusManager.instance.primaryFocus?.unfocus();
  final messenger = ScaffoldMessenger.of(context);

  final action = await showModalBottomSheet<String>(
    context: context,
    barrierColor: context.palette.scrim,
    isScrollControlled: true,
    backgroundColor: Colors.transparent,
    builder: (sheetCtx) => Padding(
      padding: MediaQuery.viewInsetsOf(sheetCtx),
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.sizeOf(sheetCtx).height * .85,
        ),
        child: ConduitSheetFrame(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(12, 4, 12, 12),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(12, 2, 12, 8),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${link.displayName}${link.lineSuffix}',
                        style: TextStyle(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                          color: sheetCtx.palette.textPrimary,
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                      const SizedBox(height: 2),
                      Text(
                        link.filePath,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          color: sheetCtx.palette.textMuted,
                        ),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ],
                  ),
                ),
                Divider(height: 1, color: sheetCtx.palette.border),
                ListTile(
                  key: const Key('file_action_preview'),
                  leading: Icon(
                    Icons.visibility_outlined,
                    color: sheetCtx.palette.cyan,
                  ),
                  title: const Text('在线预览'),
                  subtitle: const Text(
                    '查看代码、Markdown 或图片',
                    style: TextStyle(fontSize: 12),
                  ),
                  onTap: () => Navigator.of(sheetCtx).pop('preview'),
                ),
                if (onQuoteIntoComposer != null)
                  ListTile(
                    key: const Key('file_action_quote'),
                    leading: Icon(
                      Icons.format_quote_rounded,
                      color: sheetCtx.palette.accent,
                    ),
                    title: const Text('引用到输入框'),
                    onTap: () => Navigator.of(sheetCtx).pop('quote'),
                  ),
                ListTile(
                  key: const Key('file_action_copy'),
                  leading: Icon(
                    Icons.copy_rounded,
                    color: sheetCtx.palette.textSecondary,
                  ),
                  title: const Text('复制路径'),
                  onTap: () => Navigator.of(sheetCtx).pop('copy'),
                ),
                const SizedBox(height: 8),
                LayoutBuilder(
                  builder: (ctx, box) {
                    final buttons = transferButtons(
                      ctx,
                      (a) => Navigator.of(ctx).pop(a.name),
                    );
                    if (box.maxWidth < 330 ||
                        MediaQuery.textScalerOf(ctx).scale(14) > 19) {
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          buttons.first,
                          const SizedBox(height: 8),
                          buttons.last,
                        ],
                      );
                    }
                    return Row(
                      children: [
                        Expanded(child: buttons.first),
                        const SizedBox(width: 10),
                        Expanded(child: buttons.last),
                      ],
                    );
                  },
                ),
                const SizedBox(height: 6),
                Text(
                  '自动保存到 Download/Conduit/',
                  textAlign: TextAlign.center,
                  style: TextStyle(
                    fontSize: 12,
                    color: sheetCtx.palette.textMuted,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    ),
  );
  FocusManager.instance.primaryFocus?.unfocus();
  if (!context.mounted || action == null) return;

  switch (action) {
    case 'preview':
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            media: media,
            sessionId: sessionId,
            filePath: link.filePath,
            startLine: link.startLine,
            endLine: link.endLine,
          ),
        ),
      );
    case 'save':
    case 'share':
      await executeFileTransfer(
        action: FileAction.values.byName(action),
        context: context,
        media: media,
        sessionId: sessionId,
        filePath: link.filePath,
      );
    case 'quote':
      onQuoteIntoComposer?.call('`${link.filePath}${link.lineSuffix}` ');
    case 'copy':
      await Clipboard.setData(
        ClipboardData(text: '${link.filePath}${link.lineSuffix}'),
      );
      if (context.mounted) {
        showConduitSnackBar(messenger, '已复制文件路径');
      }
  }
}
