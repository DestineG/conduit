import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';

import '../../../core/intent/upload_and_vfs.dart';
import '../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../theme/conduit_theme.dart';
import 'file_transfer_flow.dart';

/// Unified descriptor for one image in [RemoteImageGalleryPage], supporting
/// local files (drafts), remote VFS `filePath`, and direct `blobId`.
class GalleryImageItem {
  const GalleryImageItem({
    required this.filename,
    this.mimeType = 'image/png',
    this.filePath = '',
    this.blobId = '',
    this.sha256Hex = '',
    this.localFile,
    this.sizeBytes = 0,
  });

  factory GalleryImageItem.fromAttachmentRef(AttachmentRef ref) =>
      GalleryImageItem(
        filename: ref.filename.isNotEmpty ? ref.filename : '图片',
        mimeType: ref.mimeType.isNotEmpty ? ref.mimeType : 'image/png',
        filePath: ref.filePath,
        blobId: ref.blobId,
        sha256Hex: ref.sha256Hex,
        sizeBytes: ref.sizeBytes.toInt(),
      );

  final String filename;
  final String mimeType;
  final String filePath;
  final String blobId, sha256Hex;
  final File? localFile;
  final int sizeBytes;

  String get cacheKey => localFile != null
      ? 'file:${localFile!.path}'
      : (blobId.isNotEmpty ? 'blob:$blobId' : 'path:$filePath');
}

/// Pure-black immersive multi-image swipeable gallery supporting:
/// - Dual-source loading (`localFile`, `blobId`, or `filePath` via VFS)
/// - Bounded 8-entry LRU cache with adjacent-page prefetching
/// - Pinch & double-tap zoom (`1x <-> 2.5x`) that automatically locks outer
///   `PageView` scrolling while zoomed (`scale > 1.02`) and resets on page change
/// - Download/share for remote images and optional delete for draft images.
class RemoteImageGalleryPage extends StatefulWidget {
  const RemoteImageGalleryPage({
    super.key,
    required this.media,
    required this.sessionId,
    required this.images,
    this.initialIndex = 0,
    this.onDeleteAt,
  });

  final VfsClient media;
  final String sessionId;
  final List<GalleryImageItem> images;
  final int initialIndex;
  final ValueChanged<int>? onDeleteAt;

  @override
  State<RemoteImageGalleryPage> createState() => _RemoteImageGalleryPageState();
}

class _RemoteImageGalleryPageState extends State<RemoteImageGalleryPage> {
  static const int _maxCacheEntries = 8;

  late final PageController _pageController;
  late List<GalleryImageItem> _items;
  late int _currentIndex;
  bool _isZoomed = false;

  bool _busy = false;
  final _versions = <String, (String, String)>{};
  Future<void> _transfer(FileAction action) async {
    if (_busy) return;
    final item = _items[_currentIndex];
    final version = _versions[item.cacheKey];
    final bytes = version?.$1 == widget.media.downloads.hostId()
        ? _bytesCache[item.cacheKey]
        : null;
    final directAttachment =
        bytes != null &&
        item.blobId.startsWith('att_') &&
        version?.$2 == item.blobId;
    setState(() => _busy = true);
    try {
      await executeFileTransfer(
        context: context,
        media: widget.media,
        sessionId: widget.sessionId,
        filePath: directAttachment ? '' : item.filePath,
        action: action,
        bytes: bytes,
        seedBlobId: version?.$2 ?? '',
        blobId: item.blobId,
        filename: item.filename,
        mimeType: item.mimeType,
        sha256Hex: item.sha256Hex,
        sizeBytes: item.sizeBytes > 0 ? item.sizeBytes : -1,
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  final Map<String, Uint8List> _bytesCache = {};
  final Map<String, String> _errorCache = {};
  final Set<String> _loadingKeys = {};

  @override
  void initState() {
    super.initState();
    _items = List<GalleryImageItem>.of(widget.images);
    _currentIndex = widget.initialIndex.clamp(
      0,
      _items.isEmpty ? 0 : _items.length - 1,
    );
    _pageController = PageController(initialPage: _currentIndex);
    _prefetchAround(_currentIndex);
  }

  @override
  void dispose() {
    _pageController.dispose();
    _bytesCache.clear();
    super.dispose();
  }

  void _prefetchAround(int idx) {
    if (_items.isEmpty) return;
    _ensureLoaded(idx);
    if (idx - 1 >= 0) _ensureLoaded(idx - 1);
    if (idx + 1 < _items.length) _ensureLoaded(idx + 1);
  }

  void _putCache(String key, Uint8List bytes) {
    _bytesCache.remove(key);
    _bytesCache[key] = bytes;
    while (_bytesCache.length > _maxCacheEntries) {
      _versions.remove(_bytesCache.keys.first);
      _bytesCache.remove(_bytesCache.keys.first);
    }
  }

  Future<void> _ensureLoaded(int idx) async {
    if (idx < 0 || idx >= _items.length) return;
    final item = _items[idx];
    final key = item.cacheKey;
    if (item.localFile != null) return;
    if (_bytesCache.containsKey(key) || _loadingKeys.contains(key)) return;

    _loadingKeys.add(key);
    _errorCache.remove(key);
    if (mounted) setState(() {});

    try {
      Uint8List? bytes;
      final host = widget.media.downloads.hostId();
      var version = item.blobId;
      final canTryDirectBlob =
          item.blobId.isNotEmpty && !item.blobId.startsWith('file_');
      if (canTryDirectBlob) {
        try {
          bytes = await widget.media.fetchBlob(widget.sessionId, item.blobId);
        } catch (_) {
          if (item.filePath.isEmpty) rethrow;
        }
      }
      if (bytes == null) {
        if (item.filePath.isNotEmpty) {
          final meta = await widget.media.prepareFileAccess(
            widget.sessionId,
            item.filePath,
          );
          if (meta.blobId.isEmpty) {
            throw StateError('无法获取图片数据');
          }
          version = meta.blobId;
          bytes = await widget.media.fetchBlob(widget.sessionId, meta.blobId);
        } else if (item.blobId.isNotEmpty) {
          bytes = await widget.media.fetchBlob(widget.sessionId, item.blobId);
        } else {
          throw StateError('图片缺少可用路径');
        }
      }
      _versions[key] = (host, version);
      _putCache(key, bytes);
    } catch (e) {
      _errorCache[key] = e.toString().replaceFirst('Bad state: ', '');
    } finally {
      _loadingKeys.remove(key);
      if (mounted) setState(() {});
    }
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
      _isZoomed = false;
    });
    _prefetchAround(_currentIndex);
  }

  @override
  Widget build(BuildContext context) {
    final current = _items.isEmpty ? null : _items[_currentIndex];
    final canDownload =
        current != null &&
        current.localFile == null &&
        (current.filePath.isNotEmpty || current.blobId.isNotEmpty);

    return Scaffold(
      key: const Key('remote_image_gallery_page'),
      backgroundColor: context.palette.canvas,
      appBar: AppBar(
        backgroundColor: context.palette.canvas,
        foregroundColor: context.palette.textPrimary,
        title: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              current?.filename ?? '图片预览',
              style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w600),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
            if (_items.length > 1)
              Text(
                '${_currentIndex + 1} / ${_items.length}',
                key: const Key('gallery_page_counter'),
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  color: context.palette.textSecondary,
                ),
              ),
          ],
        ),
        actions: [
          if (canDownload) ...transferIcons(_busy ? null : _transfer),
          if (widget.onDeleteAt != null)
            IconButton(
              tooltip: '移除图片',
              icon: Icon(
                Icons.delete_outline_rounded,
                size: 21,
                color: context.palette.rose,
              ),
              onPressed: _handleDelete,
            ),
        ],
      ),
      body: _items.isEmpty
          ? const SizedBox.shrink()
          : PageView.builder(
              key: const Key('gallery_page_view'),
              controller: _pageController,
              physics: _isZoomed
                  ? const NeverScrollableScrollPhysics()
                  : const PageScrollPhysics(),
              itemCount: _items.length,
              onPageChanged: (idx) {
                setState(() {
                  _currentIndex = idx;
                  _isZoomed = false;
                });
                _prefetchAround(idx);
              },
              itemBuilder: (_, idx) {
                final item = _items[idx];
                final key = item.cacheKey;
                final bytes = _bytesCache[key];
                final error = _errorCache[key];
                final loading = _loadingKeys.contains(key);

                return _ZoomableGallerySlide(
                  key: ValueKey('slide_${idx}_$key'),
                  item: item,
                  bytes: bytes,
                  loading: loading,
                  error: error,
                  onRetry: () {
                    _errorCache.remove(key);
                    _ensureLoaded(idx);
                  },
                  onZoomChanged: (zoomed) {
                    if (idx == _currentIndex && zoomed != _isZoomed) {
                      setState(() => _isZoomed = zoomed);
                    }
                  },
                );
              },
            ),
    );
  }
}

class _ZoomableGallerySlide extends StatefulWidget {
  const _ZoomableGallerySlide({
    super.key,
    required this.item,
    required this.bytes,
    required this.loading,
    required this.error,
    required this.onRetry,
    required this.onZoomChanged,
  });

  final GalleryImageItem item;
  final Uint8List? bytes;
  final bool loading;
  final String? error;
  final VoidCallback onRetry;
  final ValueChanged<bool> onZoomChanged;

  @override
  State<_ZoomableGallerySlide> createState() => _ZoomableGallerySlideState();
}

class _ZoomableGallerySlideState extends State<_ZoomableGallerySlide> {
  final TransformationController _transformCtrl = TransformationController();

  @override
  void initState() {
    super.initState();
    _transformCtrl.addListener(_onTransformChanged);
  }

  @override
  void dispose() {
    _transformCtrl.removeListener(_onTransformChanged);
    _transformCtrl.dispose();
    super.dispose();
  }

  void _onTransformChanged() {
    final scale = _transformCtrl.value.getMaxScaleOnAxis();
    widget.onZoomChanged(scale > 1.02);
  }

  void _handleDoubleTap() {
    final scale = _transformCtrl.value.getMaxScaleOnAxis();
    if (scale > 1.02) {
      _transformCtrl.value = Matrix4.identity();
    } else {
      _transformCtrl.value = Matrix4.diagonal3Values(2.5, 2.5, 1.0);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (widget.loading &&
        widget.bytes == null &&
        widget.item.localFile == null) {
      return Center(
        child: CircularProgressIndicator(color: context.palette.cyan),
      );
    }
    if (widget.error != null) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                Icons.broken_image_outlined,
                size: 40,
                color: context.palette.amber,
              ),
              const SizedBox(height: 10),
              Text(
                widget.error!,
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 13,
                  color: context.palette.textSecondary,
                ),
              ),
              const SizedBox(height: 12),
              OutlinedButton.icon(
                onPressed: widget.onRetry,
                icon: const Icon(Icons.refresh_rounded, size: 16),
                label: const Text('重试'),
              ),
            ],
          ),
        ),
      );
    }

    Widget imageWidget;
    if (widget.item.localFile != null) {
      imageWidget = Image.file(widget.item.localFile!, fit: BoxFit.contain);
    } else if (widget.bytes != null) {
      imageWidget = Image.memory(widget.bytes!, fit: BoxFit.contain);
    } else {
      return Center(
        child: CircularProgressIndicator(color: context.palette.cyan),
      );
    }

    return GestureDetector(
      onDoubleTap: _handleDoubleTap,
      child: Center(
        child: InteractiveViewer(
          transformationController: _transformCtrl,
          minScale: 1.0,
          maxScale: 4.0,
          child: imageWidget,
        ),
      ),
    );
  }
}
