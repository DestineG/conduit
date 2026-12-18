import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/download_coordinator.dart';
import '../../../core/intent/upload_and_vfs.dart';
import '../../../core/storage/download_cache.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import 'file_preview_page.dart';

enum FileAction { share, save }

List<Widget> transferIcons(ValueChanged<FileAction>? run) => [
  IconButton(
    tooltip: '分享',
    icon: const Icon(Icons.share_outlined, size: 20),
    onPressed: run == null ? null : () => run(FileAction.share),
  ),
  IconButton(
    tooltip: '保存到手机',
    icon: const Icon(Icons.save_alt_rounded, size: 20),
    onPressed: run == null ? null : () => run(FileAction.save),
  ),
];

List<Widget> transferButtons(
  BuildContext context,
  ValueChanged<FileAction>? run,
) => [
  OutlinedButton.icon(
    key: const Key('file_action_share'),
    style: OutlinedButton.styleFrom(minimumSize: const Size(0, 48)),
    onPressed: run == null ? null : () => run(FileAction.share),
    icon: const Icon(Icons.share_outlined),
    label: const Text('分享'),
  ),
  FilledButton.icon(
    key: const Key('file_action_download'),
    style: FilledButton.styleFrom(
      minimumSize: const Size(0, 48),
      backgroundColor: context.palette.ctaFill,
      foregroundColor: context.palette.ctaForeground,
    ),
    onPressed: run == null ? null : () => run(FileAction.save),
    icon: const Icon(Icons.save_alt_rounded),
    label: const Text('保存到手机'),
  ),
];

Future<void> executeFileTransfer({
  required BuildContext context,
  required VfsClient media,
  required String sessionId,
  required FileAction action,
  required String filePath,
  String blobId = '',
  String filename = '',
  String mimeType = '',
  int sizeBytes = -1,
  String sha256Hex = '',
  Uint8List? bytes,
  String seedBlobId = '',
}) async {
  final messenger = ScaffoldMessenger.of(context);
  final token = DownloadToken();
  final progress = ValueNotifier((0, 0));
  Timer? timer;
  DialogRoute<void>? route;
  void report(int received, int total) {
    progress.value = (received, total);
    timer ??= Timer(const Duration(milliseconds: 250), () {
      if (!context.mounted) return;
      final dialog = DialogRoute<void>(
        context: context,
        barrierDismissible: false,
        barrierColor: context.palette.scrim,
        builder: (ctx) => PopScope(
          canPop: false,
          child: AlertDialog(
            backgroundColor: ctx.palette.surface,
            title: const Text('正在下载'),
            content: ValueListenableBuilder(
              valueListenable: progress,
              builder: (_, value, _) {
                final (n, total) = value;
                return Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    LinearProgressIndicator(
                      value: total > 0 ? (n / total).clamp(0.0, 1.0) : null,
                      color: ctx.palette.cyan,
                    ),
                    const SizedBox(height: 12),
                    Text(
                      total > 0
                          ? '${formatPreviewBytes(n)} / ${formatPreviewBytes(total)}'
                          : '已下载 ${formatPreviewBytes(n)}',
                    ),
                  ],
                );
              },
            ),
            actions: [
              TextButton(onPressed: token.cancel, child: const Text('取消')),
            ],
          ),
        ),
      );
      route = dialog;
      unawaited(Navigator.of(context, rootNavigator: true).push(dialog));
    });
  }

  DownloadLease? lease;
  try {
    try {
      lease = bytes == null
          ? await media.downloads.download(
              sessionId: sessionId,
              filePath: filePath,
              blobId: blobId,
              filename: filename,
              mimeType: mimeType,
              sizeBytes: sizeBytes,
              sha256Hex: sha256Hex,
              token: token,
              onProgress: report,
            )
          : await media.seedCachedBytes(
              sessionId: sessionId,
              filePath: filePath,
              blobId: blobId,
              filename: filename,
              mimeType: mimeType,
              sizeBytes: sizeBytes,
              sha256Hex: sha256Hex,
              bytes: bytes,
              seedBlobId: seedBlobId,
              token: token,
              onProgress: report,
            );
    } finally {
      timer?.cancel();
      final dialog = route;
      if (dialog != null && dialog.isActive) {
        dialog.navigator?.removeRoute(dialog);
      }
      progress.dispose();
    }
    if (!context.mounted || token.cancelled) return;
    if (action == FileAction.share) {
      await _share(media, messenger, lease);
      return;
    }
    final saved = await media.fileTransferService.saveFileToDevice(
      sourcePath: lease.file.path,
      filename: lease.filename,
      mimeType: lease.mimeType,
      expectedSize: lease.sizeBytes,
    );
    if (!context.mounted || saved.cancelled) return;
    if (!saved.ok) {
      showConduitSnackBar(messenger, saved.errorMessage);
      return;
    }
    final path = saved.displayPath.isEmpty ? '手机' : saved.displayPath;
    final label = saved.alreadySaved
        ? '已保存在 $path'
        : '已保存到 $path${saved.appSpecific ? '（应用专属目录）' : ''}';
    final cached = lease.retain();
    showConduitSnackBar(
      messenger,
      label,
      onClosed: cached.release,
      action: SnackBarAction(
        label: '分享',
        onPressed: () => _share(media, messenger, cached),
      ),
    );
  } on DownloadCancelled {
    return;
  } catch (e) {
    if (context.mounted) {
      showConduitSnackBar(
        messenger,
        e.toString().replaceFirst('Bad state: ', ''),
      );
    }
  } finally {
    await lease?.release();
  }
}

Future<void> _share(
  VfsClient media,
  ScaffoldMessengerState messenger,
  DownloadLease cached,
) async {
  final lease = cached.retain();
  try {
    await lease.protectShare(() async {
      final result = await media.fileTransferService.shareFile(
        sourcePath: lease.file.path,
        filename: lease.filename,
        mimeType: lease.mimeType,
        expectedSize: lease.sizeBytes,
      );
      if (!result.ok && messenger.mounted) {
        showConduitSnackBar(messenger, result.errorMessage);
      }
      return result.ok && result.chooserLaunched;
    });
  } catch (_) {
    if (messenger.mounted) showConduitSnackBar(messenger, '无法读取分享缓存，请重试');
  } finally {
    await lease.release();
  }
}
