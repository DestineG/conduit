import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:conduit_mobile/widgets/markdown_math.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../../../theme/conduit_theme.dart';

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

String formatPreviewBytes(int bytes) {
  if (bytes >= 1024 * 1024) {
    return '${(bytes / (1024 * 1024)).toStringAsFixed(1)} MB';
  }
  if (bytes >= 1024) {
    return '${(bytes / 1024).toStringAsFixed(1)} KB';
  }
  return '$bytes B';
}

/// Pure-black full-screen swipeable image viewer for unsent pending images.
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
    _currentIndex = widget.initialIndex.clamp(
      0,
      _items.isEmpty ? 0 : _items.length - 1,
    );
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
      return Scaffold(backgroundColor: context.palette.canvas);
    }
    final current = _items[_currentIndex];
    return Scaffold(
      backgroundColor: context.palette.canvas,
      appBar: AppBar(
        backgroundColor: context.palette.canvas,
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
              icon: Icon(
                Icons.delete_outline_rounded,
                color: context.palette.rose,
              ),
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
                  img = Icon(
                    Icons.broken_image_outlined,
                    size: 48,
                    color: context.palette.textMuted,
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
              color: context.palette.canvas.withValues(alpha: 0.92),
              child: Text(
                current.sizeBytes > 0
                    ? '${current.filename} · ${formatPreviewBytes(current.sizeBytes)}'
                    : current.filename,
                textAlign: TextAlign.center,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 12.5,
                  color: context.palette.textSecondary,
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
  const LocalFilePreviewPage({super.key, required this.item, this.onDelete});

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
      if (data != null &&
          data.length <= _maxPreviewBytes &&
          !data.any((b) => b == 0)) {
        try {
          _textContent = const Utf8Decoder().convert(data);
        } catch (_) {
          _textContent = null;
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
      backgroundColor: context.palette.canvas,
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
              icon: Icon(
                Icons.delete_outline_rounded,
                color: context.palette.rose,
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
                        blockSyntaxes: conduitMarkdownBlockSyntaxes(),
                        inlineSyntaxes: conduitMarkdownInlineSyntaxes(),
                        builders: conduitMarkdownMathBuilders(context.palette),
                        data: _textContent!,
                        selectable: false,
                        styleSheet: ConduitTheme.markdownStyleSheet(
                          context.palette,
                        ),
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
                          color: context.palette.textPrimary,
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
                    Icon(
                      Icons.insert_drive_file_outlined,
                      size: 44,
                      color: context.palette.cyan,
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
                      '${widget.item.sizeBytes > 0 ? '${formatPreviewBytes(widget.item.sizeBytes)} · ' : ''}${widget.item.mimeType}\n暂不支持本地在线预览，发送后可下载查看',
                      textAlign: TextAlign.center,
                      style: TextStyle(
                        fontSize: 12.5,
                        color: context.palette.textSecondary,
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
