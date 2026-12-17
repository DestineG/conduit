import 'dart:async';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/upload_and_vfs.dart';
import '../../../gen/proto/conduit/v3/command.pb.dart';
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
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (sheetCtx) => SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(8, 10, 8, 10),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Center(
              child: Container(
                width: 36,
                height: 4,
                margin: const EdgeInsets.only(bottom: 10),
                decoration: BoxDecoration(
                  color: ConduitColors.borderStrong,
                  borderRadius: BorderRadius.circular(999),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 2, 12, 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '${link.displayName}${link.lineSuffix}',
                    style: const TextStyle(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: ConduitColors.textPrimary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 2),
                  Text(
                    link.filePath,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11,
                      color: ConduitColors.textMuted,
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ),
            ),
            const Divider(height: 1, color: ConduitColors.border),
            ListTile(
              key: const Key('file_action_preview'),
              leading: const Icon(
                Icons.visibility_outlined,
                color: ConduitColors.cyan,
              ),
              title: const Text('在线预览'),
              subtitle: const Text(
                '暗黑模式查看代码、Markdown 或图片',
                style: TextStyle(fontSize: 12),
              ),
              onTap: () => Navigator.of(sheetCtx).pop('preview'),
            ),
            ListTile(
              key: const Key('file_action_download'),
              leading: const Icon(
                Icons.download_rounded,
                color: ConduitColors.emerald,
              ),
              title: const Text('下载 / 保存到手机'),
              subtitle: const Text(
                '不限大小流式下载，支持保存到本机或分享',
                style: TextStyle(fontSize: 12),
              ),
              onTap: () => Navigator.of(sheetCtx).pop('download'),
            ),
            if (onQuoteIntoComposer != null)
              ListTile(
                key: const Key('file_action_quote'),
                leading: const Icon(
                  Icons.format_quote_rounded,
                  color: ConduitColors.accent,
                ),
                title: const Text('引用到输入框'),
                onTap: () => Navigator.of(sheetCtx).pop('quote'),
              ),
            ListTile(
              key: const Key('file_action_copy'),
              leading: const Icon(
                Icons.copy_rounded,
                color: ConduitColors.textSecondary,
              ),
              title: const Text('复制路径'),
              onTap: () => Navigator.of(sheetCtx).pop('copy'),
            ),
          ],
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
    case 'download':
      await downloadAndShareOrSaveFile(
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

Future<void> downloadAndShareOrSaveFile({
  required BuildContext context,
  required VfsClient media,
  required String sessionId,
  required String filePath,
  PrepareFileAccessResponse? preloaded,
}) async {
  final messenger = ScaffoldMessenger.of(context);
  final receivedNotifier = ValueNotifier<int>(0);
  int totalBytes = preloaded?.sizeBytes.toInt() ?? 0;
  var dialogOpen = true;

  unawaited(
    showDialog<void>(
      context: context,
      barrierDismissible: false,
      barrierColor: Colors.black.withValues(alpha: 0.65),
      builder: (_) => AlertDialog(
        backgroundColor: ConduitColors.surface,
        title: const Text('正在流式下载', style: TextStyle(fontSize: 15)),
        content: ValueListenableBuilder<int>(
          valueListenable: receivedNotifier,
          builder: (_, received, _) {
            final pct = totalBytes > 0
                ? (received / totalBytes).clamp(0.0, 1.0)
                : null;
            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                LinearProgressIndicator(value: pct, color: ConduitColors.cyan),
                const SizedBox(height: 10),
                Text(
                  totalBytes > 0
                      ? '${formatPreviewBytes(received)} / ${formatPreviewBytes(totalBytes)}'
                      : '已下载 ${formatPreviewBytes(received)}',
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 12,
                    color: ConduitColors.textSecondary,
                  ),
                ),
              ],
            );
          },
        ),
      ),
    ).then((_) => dialogOpen = false),
  );

  File? downloaded;
  PrepareFileAccessResponse? meta;
  try {
    meta = preloaded ?? await media.prepareFileAccess(sessionId, filePath);
    totalBytes = meta.sizeBytes.toInt();
    final safeName = meta.name.isNotEmpty
        ? meta.name.replaceAll(RegExp(r'[/\\:*?"<>|]'), '_')
        : 'conduit_file';
    final tempPath =
        '${Directory.systemTemp.path}${Platform.pathSeparator}conduit_dl_${DateTime.now().millisecondsSinceEpoch}_$safeName';
    if (meta.blobId.isNotEmpty) {
      downloaded = await media.downloadBlobToFile(
        sessionId: sessionId,
        blobId: meta.blobId,
        targetPath: tempPath,
        onProgress: (r) => receivedNotifier.value = r,
      );
    } else if (meta.previewText.isNotEmpty) {
      downloaded = await File(tempPath).writeAsString(meta.previewText);
    } else {
      throw StateError('网关未返回可下载的文件句柄');
    }
  } catch (e) {
    if (context.mounted && dialogOpen) {
      Navigator.of(context, rootNavigator: true).pop();
    }
    receivedNotifier.dispose();
    if (context.mounted) {
      showConduitSnackBar(
        messenger,
        '下载失败: ${e.toString().replaceFirst('Bad state: ', '')}',
      );
    }
    return;
  }

  if (context.mounted && dialogOpen) {
    Navigator.of(context, rootNavigator: true).pop();
  }
  receivedNotifier.dispose();
  if (!context.mounted) {
    try {
      await downloaded.delete();
    } catch (_) {}
    return;
  }

  final destAction = await showModalBottomSheet<String>(
    context: context,
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    builder: (sheetCtx) => SafeArea(
      top: false,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          ListTile(
            leading: const Icon(
              Icons.save_alt_rounded,
              color: ConduitColors.emerald,
            ),
            title: const Text('保存到手机'),
            subtitle: Text(
              '${meta!.name} (${formatPreviewBytes(meta.sizeBytes.toInt())})',
              style: const TextStyle(fontSize: 12),
            ),
            onTap: () => Navigator.of(sheetCtx).pop('save'),
          ),
          ListTile(
            leading: const Icon(
              Icons.share_outlined,
              color: ConduitColors.cyan,
            ),
            title: const Text('分享 / 用其他应用打开'),
            onTap: () => Navigator.of(sheetCtx).pop('share'),
          ),
          const SizedBox(height: 6),
        ],
      ),
    ),
  );

  if (!context.mounted || destAction == null) {
    try {
      await downloaded.delete();
    } catch (_) {}
    return;
  }
  if (destAction == 'save') {
    final saved = await media.fileTransferService.saveFileToDevice(
      sourcePath: downloaded.path,
      filename: meta.name,
      mimeType: meta.mimeType,
    );
    try {
      await downloaded.delete();
    } catch (_) {}
    if (context.mounted) {
      showConduitSnackBar(messenger, saved ? '已保存到手机' : '已取消保存');
    }
  } else if (destAction == 'share') {
    final ok = await media.fileTransferService.shareFile(
      sourcePath: downloaded.path,
      filename: meta.name,
      mimeType: meta.mimeType,
    );
    if (!ok) {
      try {
        await downloaded.delete();
      } catch (_) {}
      if (context.mounted) {
        showConduitSnackBar(messenger, '无法调起系统分享');
      }
    }
  }
}
