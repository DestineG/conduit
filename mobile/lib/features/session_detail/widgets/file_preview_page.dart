import 'dart:async';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/upload_and_vfs.dart';
import '../../../core/link/rpc_exception.dart';
import '../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import 'local_preview_pages.dart';

export 'local_preview_pages.dart';

/// Parsed representation of a link clicked inside a conversation timeline.
class ParsedTimelineLink {
  const ParsedTimelineLink({
    required this.raw,
    this.filePath = '',
    this.startLine,
    this.endLine,
    this.isHttp = false,
    this.conversationId,
  });

  final String raw;
  final String filePath;
  final int? startLine;
  final int? endLine;
  final bool isHttp;
  final String? conversationId;

  bool get isFile => filePath.isNotEmpty;

  String get displayName {
    final normalized = filePath.replaceAll('\\', '/');
    final idx = normalized.lastIndexOf('/');
    return idx >= 0 ? normalized.substring(idx + 1) : normalized;
  }

  String get lineSuffix {
    if (startLine == null) return '';
    if (endLine != null && endLine != startLine) {
      return '#L$startLine-L$endLine';
    }
    return '#L$startLine';
  }

  static final RegExp _lineAnchorRe = RegExp(r'#L(\d+)(?:-L?(\d+))?$');

  static ParsedTimelineLink parse(String href) {
    final trimmed = href.trim();
    if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
      return ParsedTimelineLink(raw: trimmed, isHttp: true);
    }
    if (trimmed.startsWith('conversation://')) {
      return ParsedTimelineLink(
        raw: trimmed,
        conversationId: trimmed.substring('conversation://'.length).trim(),
      );
    }

    var path = trimmed;
    int? startLine;
    int? endLine;
    final anchorMatch = _lineAnchorRe.firstMatch(path);
    if (anchorMatch != null) {
      startLine = int.tryParse(anchorMatch.group(1) ?? '');
      endLine = int.tryParse(anchorMatch.group(2) ?? '');
      path = path.substring(0, anchorMatch.start);
    }

    if (path.startsWith('file://')) {
      try {
        final uri = Uri.parse(path);
        path = Uri.decodeComponent(uri.path);
        if (path.length >= 3 &&
            path[0] == '/' &&
            RegExp(r'[A-Za-z]').hasMatch(path[1]) &&
            path[2] == ':') {
          path = path.substring(1);
        }
      } catch (_) {
        path = path.replaceFirst(RegExp(r'^file://+'), '');
      }
    }

    return ParsedTimelineLink(
      raw: trimmed,
      filePath: path,
      startLine: startLine,
      endLine: endLine,
    );
  }
}

({IconData icon, Color color, String headline}) _classifyPreviewError(
  Object? error,
) {
  if (error is ConduitRpcException) {
    switch (error.code) {
      case ErrorCode.ERROR_CODE_FORBIDDEN:
      case ErrorCode.ERROR_CODE_UNAUTHORIZED:
        return (
          icon: Icons.lock_outline_rounded,
          color: ConduitColors.rose,
          headline: '无权限访问该文件',
        );
      case ErrorCode.ERROR_CODE_NOT_FOUND:
        return (
          icon: Icons.find_in_page_outlined,
          color: ConduitColors.amber,
          headline: '文件不存在或已被移除',
        );
      default:
        return (
          icon: Icons.error_outline_rounded,
          color: ConduitColors.textSecondary,
          headline: '无法加载文件预览',
        );
    }
  }
  return (
    icon: Icons.error_outline_rounded,
    color: ConduitColors.textSecondary,
    headline: '无法加载文件预览',
  );
}

bool _isMarkdownAccess(PrepareFileAccessResponse meta) {
  final lower = meta.name.toLowerCase();
  return lower.endsWith('.md') ||
      lower.endsWith('.markdown') ||
      meta.mimeType.toLowerCase().startsWith('text/markdown');
}

/// Shows the dark-themed File Action BottomSheet for any clicked file/artifact.
Future<void> showFileActionBottomSheet({
  required BuildContext context,
  required VfsClient media,
  required String sessionId,
  required ParsedTimelineLink link,
  required ValueChanged<String> onQuoteIntoComposer,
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
      onQuoteIntoComposer('`${link.filePath}${link.lineSuffix}` ');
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

/// Dark-mode full-screen file preview page supporting Markdown, line-numbered
/// code with `#L` highlight, pinch-to-zoom images, and streaming download handoff.
class FilePreviewPage extends StatefulWidget {
  const FilePreviewPage({
    super.key,
    required this.media,
    required this.sessionId,
    required this.filePath,
    this.startLine,
    this.endLine,
  });

  final VfsClient media;
  final String sessionId;
  final String filePath;
  final int? startLine;
  final int? endLine;

  @override
  State<FilePreviewPage> createState() => _FilePreviewPageState();
}

class _FilePreviewPageState extends State<FilePreviewPage> {
  PrepareFileAccessResponse? _meta;
  Uint8List? _imageBytes;
  Object? _errorObj;
  String? _error;
  bool _loading = true;
  bool _showMarkdownSource = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _errorObj = null;
      _error = null;
    });
    try {
      final meta = await widget.media.prepareFileAccess(
        widget.sessionId,
        widget.filePath,
      );
      Uint8List? imgBytes;
      if (meta.isImage &&
          meta.canPreview &&
          meta.blobId.isNotEmpty &&
          meta.sizeBytes.toInt() <= 16 * 1024 * 1024) {
        imgBytes = await widget.media.fetchBlob(widget.sessionId, meta.blobId);
      }
      if (!mounted) return;
      setState(() {
        _meta = meta;
        _imageBytes = imgBytes;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _errorObj = e;
        _error = e.toString().replaceFirst('Bad state: ', '');
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final meta = _meta;
    final title = meta?.name.isNotEmpty == true
        ? meta!.name
        : ParsedTimelineLink.parse(widget.filePath).displayName;

    return Scaffold(
      backgroundColor:
          (meta?.isImage == true) ? Colors.black : ConduitColors.canvas,
      appBar: AppBar(
        backgroundColor: (meta?.isImage == true) ? Colors.black : null,
        title: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
              overflow: TextOverflow.ellipsis,
            ),
            if (meta != null)
              Text(
                '${formatPreviewBytes(meta.sizeBytes.toInt())} · ${meta.mimeType}',
                style: const TextStyle(
                  fontSize: 11,
                  color: ConduitColors.textMuted,
                ),
              ),
          ],
        ),
        actions: [
          if (meta != null && _isMarkdownAccess(meta) && meta.canPreview)
            IconButton(
              tooltip: _showMarkdownSource ? '渲染预览' : '查看源码',
              icon: Icon(
                _showMarkdownSource
                    ? Icons.article_outlined
                    : Icons.code_rounded,
                size: 20,
              ),
              onPressed: () =>
                  setState(() => _showMarkdownSource = !_showMarkdownSource),
            ),
          if (meta != null && meta.previewText.isNotEmpty)
            IconButton(
              tooltip: '复制内容',
              icon: const Icon(Icons.copy_rounded, size: 19),
              onPressed: () async {
                await Clipboard.setData(ClipboardData(text: meta.previewText));
                if (context.mounted) {
                  showConduitSnackBar(ScaffoldMessenger.of(context), '已复制文件内容');
                }
              },
            ),
          if (meta != null)
            IconButton(
              tooltip: '下载 / 保存',
              icon: const Icon(Icons.download_rounded, size: 20),
              onPressed: () => downloadAndShareOrSaveFile(
                context: context,
                media: widget.media,
                sessionId: widget.sessionId,
                filePath: widget.filePath,
                preloaded: meta,
              ),
            ),
        ],
      ),
      body: _buildBody(meta),
    );
  }

  Widget _buildBody(PrepareFileAccessResponse? meta) {
    if (_loading) {
      return const Center(
        child: CircularProgressIndicator(color: ConduitColors.cyan),
      );
    }
    if (_error != null) {
      final errInfo = _classifyPreviewError(_errorObj);
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                errInfo.icon,
                key: const Key('file_preview_error_icon'),
                size: 38,
                color: errInfo.color,
              ),
              const SizedBox(height: 10),
              Text(
                errInfo.headline,
                textAlign: TextAlign.center,
                style: const TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: ConduitColors.textPrimary,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                _error!,
                textAlign: TextAlign.center,
                style: const TextStyle(
                  fontSize: 12,
                  color: ConduitColors.textMuted,
                ),
              ),
              const SizedBox(height: 14),
              OutlinedButton.icon(
                onPressed: _load,
                icon: const Icon(Icons.refresh_rounded, size: 16),
                label: const Text('重试'),
              ),
            ],
          ),
        ),
      );
    }
    if (meta == null) return const SizedBox.shrink();

    if (meta.isImage && _imageBytes != null) {
      return InteractiveViewer(
        minScale: 0.5,
        maxScale: 5.0,
        child: Center(child: Image.memory(_imageBytes!, fit: BoxFit.contain)),
      );
    }

    if (meta.canPreview && meta.previewText.isNotEmpty) {
      if (_isMarkdownAccess(meta) && !_showMarkdownSource) {
        return SelectionArea(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 36),
            child: MarkdownBody(
              data: meta.previewText,
              selectable: false,
              styleSheet: ConduitTheme.markdownStyleSheet(),
            ),
          ),
        );
      }

      final lines = meta.previewText.split('\n');
      final hiStart = widget.startLine;
      final hiEnd = widget.endLine ?? hiStart;
      return SelectionArea(
        child: ListView.builder(
          padding: const EdgeInsets.fromLTRB(10, 10, 14, 36),
          itemCount: lines.length,
          itemBuilder: (_, idx) {
            final lineNo = idx + 1;
            final highlighted =
                hiStart != null && lineNo >= hiStart && lineNo <= (hiEnd ?? hiStart);
            return Container(
              color: highlighted
                  ? ConduitColors.cyan.withValues(alpha: 0.14)
                  : Colors.transparent,
              padding: const EdgeInsets.symmetric(vertical: 1.5),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: 44,
                    child: Text(
                      '$lineNo',
                      textAlign: TextAlign.right,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11.5,
                        color: highlighted
                            ? ConduitColors.cyan
                            : ConduitColors.textMuted,
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      lines[idx],
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 12,
                        color: ConduitColors.textPrimary,
                        height: 1.45,
                      ),
                    ),
                  ),
                ],
              ),
            );
          },
        ),
      );
    }

    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(
              Icons.insert_drive_file_outlined,
              size: 44,
              color: ConduitColors.cyan,
            ),
            const SizedBox(height: 12),
            Text(
              meta.name,
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 6),
            Text(
              '${formatPreviewBytes(meta.sizeBytes.toInt())} · ${meta.mimeType}\n${meta.isText ? '文件超过 512 KiB 预览上限，请下载后查看' : '二进制文件暂不支持在线预览'}',
              textAlign: TextAlign.center,
              style: const TextStyle(
                fontSize: 12.5,
                color: ConduitColors.textSecondary,
                height: 1.45,
              ),
            ),
            const SizedBox(height: 16),
            FilledButton.icon(
              onPressed: () => downloadAndShareOrSaveFile(
                context: context,
                media: widget.media,
                sessionId: widget.sessionId,
                filePath: widget.filePath,
                preloaded: meta,
              ),
              icon: const Icon(Icons.download_rounded, size: 18),
              label: const Text('下载 / 分享到本机'),
            ),
          ],
        ),
      ),
    );
  }
}
