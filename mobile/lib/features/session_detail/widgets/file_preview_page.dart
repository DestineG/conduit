import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/state/conduit_controller.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';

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

    var working = trimmed;
    int? startLine;
    int? endLine;
    final anchorMatch = _lineAnchorRe.firstMatch(working);
    if (anchorMatch != null) {
      startLine = int.tryParse(anchorMatch.group(1) ?? '');
      endLine = int.tryParse(anchorMatch.group(2) ?? '');
      working = working.substring(0, anchorMatch.start);
    }

    if (working.startsWith('file://')) {
      try {
        final uri = Uri.parse(working);
        working = uri.toFilePath(windows: working.contains(':'));
      } catch (_) {
        working = working.replaceFirst(RegExp(r'^file:///+'), '');
        if (working.length >= 2 && working[1] == ':') {
          // Windows drive path
        } else if (!working.startsWith('/')) {
          working = '/$working';
        }
        try {
          working = Uri.decodeFull(working);
        } catch (_) {}
      }
    }

    return ParsedTimelineLink(
      raw: trimmed,
      filePath: working,
      startLine: startLine,
      endLine: endLine,
    );
  }
}

/// Unified dark-mode File Action BottomSheet (4 actions: Preview, Download/Share,
/// Quote into composer, Copy path).
Future<void> showFileActionBottomSheet({
  required BuildContext context,
  required ConduitController controller,
  required String sessionId,
  required String rawPath,
  int? startLine,
  int? endLine,
  ValueChanged<String>? onQuotePath,
}) async {
  FocusManager.instance.primaryFocus?.unfocus();
  final parsed = ParsedTimelineLink.parse(rawPath);
  final effectivePath = parsed.isFile ? parsed.filePath : rawPath.trim();
  final sLine = startLine ?? parsed.startLine;
  final eLine = endLine ?? parsed.endLine;
  final displayName = parsed.displayName.isNotEmpty
      ? parsed.displayName
      : effectivePath;
  final lineTag = sLine != null
      ? (eLine != null && eLine != sLine ? '#L$sLine-L$eLine' : '#L$sLine')
      : '';

  final action = await showModalBottomSheet<String>(
    context: context,
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (sheetCtx) {
      return SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 14),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Center(
                child: Container(
                  width: 36,
                  height: 4,
                  margin: const EdgeInsets.only(bottom: 12),
                  decoration: BoxDecoration(
                    color: ConduitColors.borderStrong,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              Row(
                children: [
                  Container(
                    width: 34,
                    height: 34,
                    decoration: BoxDecoration(
                      color: ConduitColors.cyan.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(9),
                    ),
                    child: const Icon(
                      Icons.description_outlined,
                      size: 18,
                      color: ConduitColors.cyan,
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '$displayName$lineTag',
                          style: const TextStyle(
                            fontSize: 14.5,
                            fontWeight: FontWeight.w700,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                        const SizedBox(height: 2),
                        Text(
                          effectivePath,
                          style: ConduitTheme.monoStyle.copyWith(
                            fontSize: 11,
                            color: ConduitColors.textSecondary,
                          ),
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              const Divider(height: 1, color: ConduitColors.border),
              ListTile(
                key: const Key('file_action_preview'),
                contentPadding: const EdgeInsets.symmetric(horizontal: 4),
                leading: const Icon(
                  Icons.visibility_outlined,
                  color: ConduitColors.cyan,
                ),
                title: const Text('在线预览'),
                onTap: () => Navigator.of(sheetCtx).pop('preview'),
              ),
              ListTile(
                key: const Key('file_action_download'),
                contentPadding: const EdgeInsets.symmetric(horizontal: 4),
                leading: const Icon(
                  Icons.download_rounded,
                  color: ConduitColors.emerald,
                ),
                title: const Text('下载 / 分享到本机'),
                onTap: () => Navigator.of(sheetCtx).pop('download'),
              ),
              if (onQuotePath != null)
                ListTile(
                  key: const Key('file_action_quote'),
                  contentPadding: const EdgeInsets.symmetric(horizontal: 4),
                  leading: const Icon(
                    Icons.format_quote_rounded,
                    color: ConduitColors.accent,
                  ),
                  title: const Text('引用到输入框'),
                  onTap: () => Navigator.of(sheetCtx).pop('quote'),
                ),
              ListTile(
                key: const Key('file_action_copy'),
                contentPadding: const EdgeInsets.symmetric(horizontal: 4),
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
      );
    },
  );
  FocusManager.instance.primaryFocus?.unfocus();

  if (!context.mounted || action == null) return;
  final messenger = ScaffoldMessenger.of(context);

  switch (action) {
    case 'preview':
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            controller: controller,
            sessionId: sessionId,
            filePath: effectivePath,
            startLine: sLine,
            endLine: eLine,
          ),
        ),
      );
    case 'download':
      await _downloadAndShareOrSave(
        context: context,
        controller: controller,
        sessionId: sessionId,
        filePath: effectivePath,
      );
    case 'quote':
      onQuotePath?.call('$effectivePath$lineTag');
    case 'copy':
      await Clipboard.setData(ClipboardData(text: effectivePath));
      if (context.mounted) {
        showConduitSnackBar(messenger, '已复制路径');
      }
  }
}

Future<void> _downloadAndShareOrSave({
  required BuildContext context,
  required ConduitController controller,
  required String sessionId,
  required String filePath,
  PreparedFileAccess? preloaded,
}) async {
  final messenger = ScaffoldMessenger.of(context);
  final receivedNotifier = ValueNotifier<int>(0);
  var totalBytes = preloaded?.sizeBytes ?? 0;

  var dialogOpen = true;
  unawaited(
    showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (_) => AlertDialog(
        backgroundColor: ConduitColors.surface,
        content: ValueListenableBuilder<int>(
          valueListenable: receivedNotifier,
          builder: (_, rec, _) {
            final pct = totalBytes > 0
                ? (rec * 100 / totalBytes).clamp(0, 100).toStringAsFixed(0)
                : '';
            return Row(
              children: [
                const SizedBox(
                  width: 20,
                  height: 20,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: ConduitColors.cyan,
                  ),
                ),
                const SizedBox(width: 14),
                Expanded(
                  child: Text(
                    totalBytes > 0
                        ? '正在加密流式下载 ($pct% · ${_fmtBytes(rec)} / ${_fmtBytes(totalBytes)})'
                        : '正在准备下载...',
                    style: const TextStyle(fontSize: 13),
                  ),
                ),
              ],
            );
          },
        ),
      ),
    ).then((_) => dialogOpen = false),
  );

  // Best-effort cleanup of stale conduit_dl_* temp files (>1h old).
  try {
    final cutoff = DateTime.now().subtract(const Duration(hours: 1));
    await for (final entity in Directory.systemTemp.list()) {
      if (entity is File) {
        final base = entity.path.split(Platform.pathSeparator).last;
        if (base.startsWith('conduit_dl_')) {
          final stat = await entity.stat();
          if (stat.modified.isBefore(cutoff)) {
            await entity.delete();
          }
        }
      }
    }
  } catch (_) {}

  File? downloaded;
  PreparedFileAccess? meta;
  try {
    meta = preloaded ?? await controller.prepareFileAccess(sessionId, filePath);
    totalBytes = meta.sizeBytes;
    final safeName = meta.name.isNotEmpty
        ? meta.name.replaceAll(RegExp(r'[/\\:*?"<>|]'), '_')
        : 'conduit_file';
    final tempPath =
        '${Directory.systemTemp.path}${Platform.pathSeparator}conduit_dl_${DateTime.now().millisecondsSinceEpoch}_$safeName';
    if (meta.blobId.isNotEmpty) {
      downloaded = await controller.downloadBlobToFile(
        sessionId: sessionId,
        blobId: meta.blobId,
        targetPath: tempPath,
        onProgress: (r) => receivedNotifier.value = r,
      );
    } else if (meta.previewText != null) {
      downloaded = await File(tempPath).writeAsString(meta.previewText!);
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
              '${meta!.name} (${_fmtBytes(meta.sizeBytes)})',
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
    final saved = await controller.fileTransferService.saveFileToDevice(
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
    final ok = await controller.fileTransferService.shareFile(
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

/// Dark-mode full-screen file preview page supporting Markdown, code with line
/// numbers & `#L` highlight, pinch-to-zoom images, and download handoff.
class FilePreviewPage extends StatefulWidget {
  const FilePreviewPage({
    super.key,
    required this.controller,
    required this.sessionId,
    required this.filePath,
    this.startLine,
    this.endLine,
  });

  final ConduitController controller;
  final String sessionId;
  final String filePath;
  final int? startLine;
  final int? endLine;

  @override
  State<FilePreviewPage> createState() => _FilePreviewPageState();
}

class _FilePreviewPageState extends State<FilePreviewPage> {
  PreparedFileAccess? _meta;
  File? _imageFile;
  bool _loading = true;
  String? _error;
  bool _showRawMarkdown = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void dispose() {
    if (_imageFile != null) {
      unawaited(_imageFile!.delete().catchError((_) => _imageFile!));
    }
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final meta = await widget.controller.prepareFileAccess(
        widget.sessionId,
        widget.filePath,
      );
      File? img;
      if (meta.isImage && meta.canPreview && meta.blobId.isNotEmpty) {
        final tmp =
            '${Directory.systemTemp.path}${Platform.pathSeparator}conduit_img_${DateTime.now().millisecondsSinceEpoch}_${meta.name.replaceAll(RegExp(r'[^a-zA-Z0-9._-]'), '_')}';
        img = await widget.controller.downloadBlobToFile(
          sessionId: widget.sessionId,
          blobId: meta.blobId,
          targetPath: tmp,
        );
      }
      if (!mounted) return;
      setState(() {
        _meta = meta;
        _imageFile = img;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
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
          meta?.isImage == true ? Colors.black : ConduitColors.canvas,
      appBar: AppBar(
        title: Text(title, overflow: TextOverflow.ellipsis),
        actions: [
          if (meta != null && meta.isMarkdown && meta.canPreview)
            IconButton(
              tooltip: _showRawMarkdown ? '切换渲染视图' : '查看源码',
              onPressed: () =>
                  setState(() => _showRawMarkdown = !_showRawMarkdown),
              icon: Icon(
                _showRawMarkdown
                    ? Icons.article_outlined
                    : Icons.code_rounded,
                size: 20,
              ),
            ),
          if (meta != null && meta.previewText != null)
            IconButton(
              tooltip: '复制全文',
              onPressed: () async {
                await Clipboard.setData(ClipboardData(text: meta.previewText!));
                if (context.mounted) {
                  showConduitSnackBar(
                    ScaffoldMessenger.of(context),
                    '已复制文件内容',
                  );
                }
              },
              icon: const Icon(Icons.copy_rounded, size: 19),
            ),
          if (meta != null)
            IconButton(
              tooltip: '下载 / 分享',
              onPressed: () => _downloadAndShareOrSave(
                context: context,
                controller: widget.controller,
                sessionId: widget.sessionId,
                filePath: widget.filePath,
                preloaded: meta,
              ),
              icon: const Icon(Icons.download_rounded, size: 20),
            ),
        ],
      ),
      body: _buildBody(meta),
    );
  }

  Widget _buildBody(PreparedFileAccess? meta) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Text(
            _error!,
            style: const TextStyle(color: ConduitColors.rose),
            textAlign: TextAlign.center,
          ),
        ),
      );
    }
    if (meta == null) return const SizedBox.shrink();

    if (meta.isImage && _imageFile != null) {
      return Center(
        child: InteractiveViewer(
          minScale: 0.5,
          maxScale: 5.0,
          child: Image.file(_imageFile!),
        ),
      );
    }

    if (meta.canPreview && meta.previewText != null) {
      if (meta.isMarkdown && !_showRawMarkdown) {
        return SelectionArea(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: MarkdownBody(
              data: meta.previewText!,
              selectable: false,
              styleSheet: ConduitTheme.markdownStyleSheet(baseFontSize: 14),
            ),
          ),
        );
      }
      final lines = meta.previewText!.split('\n');
      final sLine = widget.startLine;
      final eLine = widget.endLine ?? sLine;
      return SelectionArea(
        child: Container(
          color: ConduitColors.codeBg,
          child: ListView.builder(
            padding: const EdgeInsets.symmetric(vertical: 12),
            itemCount: lines.length,
            itemBuilder: (_, idx) {
              final lineNo = idx + 1;
              final highlighted = sLine != null &&
                  eLine != null &&
                  lineNo >= sLine &&
                  lineNo <= eLine;
              return Container(
                color: highlighted
                    ? ConduitColors.cyan.withValues(alpha: 0.14)
                    : null,
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 1.5),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: 42,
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
                    const SizedBox(width: 12),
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
              '${_fmtBytes(meta.sizeBytes)} · ${meta.mimeType}\n${meta.isText ? '文件超过 512 KiB 预览上限，请下载后查看' : '二进制文件暂不支持在线预览'}',
              textAlign: TextAlign.center,
              style: const TextStyle(
                fontSize: 12.5,
                color: ConduitColors.textSecondary,
                height: 1.45,
              ),
            ),
            const SizedBox(height: 16),
            FilledButton.icon(
              onPressed: () => _downloadAndShareOrSave(
                context: context,
                controller: widget.controller,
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

String _fmtBytes(int bytes) {
  if (bytes >= 1024 * 1024) {
    return '${(bytes / (1024 * 1024)).toStringAsFixed(1)} MB';
  }
  if (bytes >= 1024) {
    return '${(bytes / 1024).toStringAsFixed(1)} KB';
  }
  return '$bytes B';
}

/// Descriptor for a local pending attachment previewed before sending.
class LocalPreviewItem {
  const LocalPreviewItem({
    required this.filename,
    required this.mimeType,
    this.file,
    this.bytes,
    this.sizeBytes = 0,
  });

  final String filename;
  final String mimeType;
  final File? file;
  final Uint8List? bytes;
  final int sizeBytes;
}

/// Pure-black full-screen swipeable image viewer for unsent pending images.
/// Supports `PageView` swipe, `InteractiveViewer(1x–5x)` zoom, `i / N` header,
/// and top-right delete action.
class LocalImagePreviewPage extends StatefulWidget {
  const LocalImagePreviewPage({
    super.key,
    required this.images,
    this.initialIndex = 0,
    this.onDeleteAt,
  });

  final List<LocalPreviewItem> images;
  final int initialIndex;
  final ValueChanged<int>? onDeleteAt;

  @override
  State<LocalImagePreviewPage> createState() => _LocalImagePreviewPageState();
}

class _LocalImagePreviewPageState extends State<LocalImagePreviewPage> {
  late final PageController _pageController;
  late List<LocalPreviewItem> _items;
  late int _currentIndex;

  @override
  void initState() {
    super.initState();
    _items = List<LocalPreviewItem>.of(widget.images);
    _currentIndex = widget.initialIndex.clamp(0, _items.isEmpty ? 0 : _items.length - 1);
    _pageController = PageController(initialPage: _currentIndex);
  }

  @override
  void dispose() {
    _pageController.dispose();
    super.dispose();
  }

  void _handleDelete() {
    if (_items.isEmpty) return;
    final idx = _currentIndex;
    widget.onDeleteAt?.call(idx);
    setState(() {
      _items.removeAt(idx);
      if (_items.isEmpty) {
        Navigator.of(context).pop();
        return;
      }
      if (_currentIndex >= _items.length) {
        _currentIndex = _items.length - 1;
        _pageController.jumpToPage(_currentIndex);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_items.isEmpty) {
      return const Scaffold(backgroundColor: Colors.black);
    }
    final current = _items[_currentIndex];
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
        backgroundColor: Colors.black,
        surfaceTintColor: Colors.transparent,
        title: Text(
          '${_currentIndex + 1} / ${_items.length}',
          style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w600),
        ),
        actions: [
          if (widget.onDeleteAt != null)
            IconButton(
              key: const Key('local_image_preview_delete'),
              tooltip: '移除这张图片',
              icon: const Icon(Icons.delete_outline_rounded, color: ConduitColors.rose),
              onPressed: _handleDelete,
            ),
        ],
      ),
      body: Column(
        children: [
          Expanded(
            child: PageView.builder(
              controller: _pageController,
              itemCount: _items.length,
              onPageChanged: (i) => setState(() => _currentIndex = i),
              itemBuilder: (_, i) {
                final item = _items[i];
                final Widget img;
                if (item.file != null) {
                  img = Image.file(item.file!, fit: BoxFit.contain);
                } else if (item.bytes != null) {
                  img = Image.memory(item.bytes!, fit: BoxFit.contain);
                } else {
                  img = const Icon(
                    Icons.broken_image_outlined,
                    size: 48,
                    color: ConduitColors.textMuted,
                  );
                }
                return Center(
                  child: InteractiveViewer(
                    minScale: 1.0,
                    maxScale: 5.0,
                    child: img,
                  ),
                );
              },
            ),
          ),
          SafeArea(
            top: false,
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
              color: Colors.black.withValues(alpha: 0.78),
              child: Text(
                current.sizeBytes > 0
                    ? '${current.filename} · ${_fmtBytes(current.sizeBytes)}'
                    : current.filename,
                textAlign: TextAlign.center,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(
                  fontSize: 12.5,
                  color: ConduitColors.textSecondary,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Dark local preview page for an unsent non-image file attachment (<=512 KiB
/// UTF-8 text/Markdown preview or metadata card + top-right delete action).
class LocalFilePreviewPage extends StatefulWidget {
  const LocalFilePreviewPage({
    super.key,
    required this.item,
    this.onDelete,
  });

  final LocalPreviewItem item;
  final VoidCallback? onDelete;

  @override
  State<LocalFilePreviewPage> createState() => _LocalFilePreviewPageState();
}

class _LocalFilePreviewPageState extends State<LocalFilePreviewPage> {
  static const int _maxPreviewBytes = 512 * 1024;
  String? _textContent;
  bool _loading = true;
  bool _showMarkdownRendered = true;

  bool get _isMarkdown =>
      widget.item.filename.toLowerCase().endsWith('.md') ||
      widget.item.filename.toLowerCase().endsWith('.markdown') ||
      widget.item.mimeType.toLowerCase().startsWith('text/markdown');

  @override
  void initState() {
    super.initState();
    _loadLocal();
  }

  Future<void> _loadLocal() async {
    try {
      Uint8List? data = widget.item.bytes;
      if (data == null && widget.item.file != null) {
        final len = await widget.item.file!.length();
        if (len > 0 && len <= _maxPreviewBytes) {
          data = await widget.item.file!.readAsBytes();
        }
      }
      if (data != null && data.length <= _maxPreviewBytes) {
        // Heuristic: reject files with NUL bytes as binary.
        final hasNul = data.any((b) => b == 0);
        if (!hasNul) {
          _textContent = String.fromCharCodes(data);
          try {
            _textContent = const Utf8Decoder().convert(data);
          } catch (_) {
            _textContent = null;
          }
        }
      }
    } catch (_) {
      _textContent = null;
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: ConduitColors.canvas,
      appBar: AppBar(
        title: Text(
          widget.item.filename,
          style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
        ),
        actions: [
          if (_isMarkdown && _textContent != null)
            IconButton(
              tooltip: _showMarkdownRendered ? '查看源码' : '查看渲染',
              icon: Icon(
                _showMarkdownRendered
                    ? Icons.code_rounded
                    : Icons.article_outlined,
                size: 20,
              ),
              onPressed: () => setState(
                () => _showMarkdownRendered = !_showMarkdownRendered,
              ),
            ),
          if (widget.onDelete != null)
            IconButton(
              key: const Key('local_file_preview_delete'),
              tooltip: '移除该附件',
              icon: const Icon(
                Icons.delete_outline_rounded,
                color: ConduitColors.rose,
              ),
              onPressed: () {
                widget.onDelete!();
                Navigator.of(context).pop();
              },
            ),
        ],
      ),
      body: _loading
          ? const Center(child: CircularProgressIndicator(strokeWidth: 2))
          : _textContent != null
              ? (_isMarkdown && _showMarkdownRendered
                  ? SingleChildScrollView(
                      padding: const EdgeInsets.all(16),
                      child: SelectionArea(
                        child: MarkdownBody(
                          data: _textContent!,
                          selectable: false,
                          styleSheet: ConduitTheme.markdownStyleSheet(),
                        ),
                      ),
                    )
                  : SelectionArea(
                      child: SingleChildScrollView(
                        padding: const EdgeInsets.all(14),
                        child: Text(
                          _textContent!,
                          style: ConduitTheme.monoStyle.copyWith(
                            fontSize: 12.5,
                            color: ConduitColors.textPrimary,
                            height: 1.5,
                          ),
                        ),
                      ),
                    ))
              : Center(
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
                          widget.item.filename,
                          style: const TextStyle(
                            fontSize: 15,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const SizedBox(height: 6),
                        Text(
                          '${widget.item.sizeBytes > 0 ? '${_fmtBytes(widget.item.sizeBytes)} · ' : ''}${widget.item.mimeType}\n暂不支持本地在线预览，发送后可下载查看',
                          textAlign: TextAlign.center,
                          style: const TextStyle(
                            fontSize: 12.5,
                            color: ConduitColors.textSecondary,
                            height: 1.45,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
    );
  }
}
