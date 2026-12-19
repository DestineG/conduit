import 'dart:async';

import 'package:flutter/services.dart';
import 'package:conduit_mobile/widgets/markdown_math.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/upload_and_vfs.dart';
import '../../../core/link/rpc_exception.dart';
import '../../../core/link/transport_limits.dart';
import '../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../gen/proto/conduit/wire/v1/wire.pbenum.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';
import 'local_preview_pages.dart';
import 'file_transfer_flow.dart';
export 'file_actions.dart';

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
  BuildContext context,
  Object? error,
) {
  if (error is ConduitRpcException) {
    switch (error.code) {
      case ErrorCode.ERROR_CODE_FORBIDDEN:
      case ErrorCode.ERROR_CODE_UNAUTHORIZED:
        return (
          icon: Icons.lock_outline_rounded,
          color: context.palette.rose,
          headline: '无权限访问该文件',
        );
      case ErrorCode.ERROR_CODE_NOT_FOUND:
        return (
          icon: Icons.find_in_page_outlined,
          color: context.palette.amber,
          headline: '文件不存在或已被移除',
        );
      default:
        return (
          icon: Icons.error_outline_rounded,
          color: context.palette.textSecondary,
          headline: '无法加载文件预览',
        );
    }
  }
  return (
    icon: Icons.error_outline_rounded,
    color: context.palette.textSecondary,
    headline: '无法加载文件预览',
  );
}

bool isMarkdownAccess(PrepareFileAccessResponse meta) {
  final lower = meta.name.toLowerCase();
  return lower.endsWith('.md') ||
      lower.endsWith('.markdown') ||
      meta.mimeType.toLowerCase().startsWith('text/markdown');
}

/// Full-screen Markdown, code and image preview with download handoff.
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
  String? _imageHost;
  Object? _errorObj;
  String? _error;
  bool _loading = true;
  bool _busy = false;
  Future<void> _transfer(FileAction action) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await executeFileTransfer(
        context: context,
        media: widget.media,
        sessionId: widget.sessionId,
        filePath: widget.filePath,
        action: action,
        bytes: _imageHost == widget.media.downloads.hostId()
            ? _imageBytes
            : null,
        seedBlobId: _meta?.blobId ?? '',
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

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
      final host = widget.media.downloads.hostId();
      final meta = await widget.media.prepareFileAccess(
        widget.sessionId,
        widget.filePath,
      );
      Uint8List? imgBytes;
      if (meta.isImage &&
          meta.canPreview &&
          meta.blobId.isNotEmpty &&
          meta.sizeBytes.toInt() <= kLanFrameLimitBytes) {
        imgBytes = await widget.media.fetchBlob(widget.sessionId, meta.blobId);
      }
      if (!mounted) return;
      setState(() {
        _meta = meta;
        _imageBytes = imgBytes;
        _imageHost = host;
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
      backgroundColor: context.palette.canvas,
      appBar: AppBar(
        backgroundColor: (meta?.isImage == true)
            ? context.palette.canvas
            : null,
        title: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              maxLines: 1,
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
              overflow: TextOverflow.ellipsis,
            ),
            if (meta != null && MediaQuery.textScalerOf(context).scale(15) < 22)
              Text(
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                '${formatPreviewBytes(meta.sizeBytes.toInt())} · ${meta.mimeType}',
                style: TextStyle(
                  fontSize: 11,
                  color: context.palette.textMuted,
                ),
              ),
          ],
        ),
        actions: [
          if (meta != null && isMarkdownAccess(meta) && meta.canPreview)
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
          if (meta != null) ...transferIcons(_busy ? null : _transfer),
        ],
      ),
      body: _buildBody(meta),
    );
  }

  Widget _buildBody(PrepareFileAccessResponse? meta) {
    if (_loading) {
      return Center(
        child: CircularProgressIndicator(color: context.palette.cyan),
      );
    }
    if (_error != null) {
      final errInfo = _classifyPreviewError(context, _errorObj);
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
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: context.palette.textPrimary,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                _error!,
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 12,
                  color: context.palette.textMuted,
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
      if (isMarkdownAccess(meta) && !_showMarkdownSource) {
        return SelectionArea(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 36),
            child: MarkdownBody(
              blockSyntaxes: conduitMarkdownBlockSyntaxes(),
              inlineSyntaxes: conduitMarkdownInlineSyntaxes(),
              builders: conduitMarkdownMathBuilders(context.palette),
              data: meta.previewText,
              selectable: false,
              styleSheet: ConduitTheme.markdownStyleSheet(context.palette),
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
                hiStart != null &&
                lineNo >= hiStart &&
                lineNo <= (hiEnd ?? hiStart);
            return Container(
              color: highlighted
                  ? context.palette.cyan.withValues(alpha: 0.14)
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
                            ? context.palette.cyan
                            : context.palette.textMuted,
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      lines[idx],
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 12,
                        color: context.palette.textPrimary,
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
      child: SingleChildScrollView(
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
              meta.name,
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 6),
            Text(
              '${formatPreviewBytes(meta.sizeBytes.toInt())} · ${meta.mimeType}\n${meta.isText ? '文件超过 512 KiB 预览上限，请下载后查看' : '二进制文件暂不支持在线预览'}',
              textAlign: TextAlign.center,
              style: TextStyle(
                fontSize: 12.5,
                color: context.palette.textSecondary,
                height: 1.45,
              ),
            ),
            const SizedBox(height: 16),
            Wrap(
              spacing: 10,
              runSpacing: 8,
              alignment: WrapAlignment.center,
              children: transferButtons(context, _busy ? null : _transfer),
            ),
          ],
        ),
      ),
    );
  }
}
