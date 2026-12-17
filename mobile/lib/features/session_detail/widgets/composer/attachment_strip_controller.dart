import 'dart:async';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import '../../../../core/intent/composer_local.dart';
import '../../../../theme/conduit_theme.dart';
import '../../../../widgets/conduit_snackbar.dart';
import '../file_preview_page.dart';
import '../remote_image_gallery_page.dart';
import '../composer_panel.dart';

mixin AttachmentStripController on State<SessionComposerPanel> {
  static const _uuid = Uuid();
  final ImagePicker _imagePicker = ImagePicker();
  Future<void> _pickImages() async {
    try {
      final images = await _imagePicker.pickMultiImage(imageQuality: 90);
      if (images.isEmpty || !mounted) return;
      final staged = <LocalPendingAttachment>[];
      for (final x in images) {
        final f = File(x.path);
        final size = await f.length();
        staged.add(
          LocalPendingAttachment(
            id: _uuid.v4(),
            filename: x.name,
            mimeType: _guessMime(x.name, fallback: 'image/jpeg'),
            sizeBytes: size,
            isImage: true,
            file: f,
          ),
        );
      }
      widget.scope.composer.addAttachments(widget.sessionId, staged);
      for (final att in staged) {
        unawaited(uploadStagedAttachment(att));
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '选择图片失败: $e');
      }
    }
  }

  Future<void> _pickFiles() async {
    try {
      final files = await FilePicker.pickFiles();
      if (files.isEmpty || !mounted) return;
      final staged = <LocalPendingAttachment>[];
      for (final pf in files) {
        if (pf.path == null) continue;
        final f = File(pf.path!);
        final size = await f.length();
        final mime = _guessMime(pf.name);
        staged.add(
          LocalPendingAttachment(
            id: _uuid.v4(),
            filename: pf.name,
            mimeType: mime,
            sizeBytes: size,
            isImage: mime.startsWith('image/'),
            file: f,
          ),
        );
      }
      if (staged.isEmpty) return;
      widget.scope.composer.addAttachments(widget.sessionId, staged);
      for (final att in staged) {
        unawaited(uploadStagedAttachment(att));
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '选择文件失败: $e');
      }
    }
  }

  Future<void> uploadStagedAttachment(LocalPendingAttachment att) {
    if (att.file == null || att.isUploaded) return Future<void>.value();
    if (att.uploadFuture != null) return att.uploadFuture!;
    final future = _doUploadStagedAttachment(att);
    att.uploadFuture = future;
    return future;
  }

  Future<void> _doUploadStagedAttachment(LocalPendingAttachment att) async {
    att.uploading = true;
    att.uploadError = null;
    widget.scope.composer.notifyAttachmentProgress();
    try {
      final ref = await widget.scope.vfs.uploadFileChunked(
        sessionId: widget.sessionId,
        file: att.file!,
        filename: att.filename,
        mimeType: att.mimeType,
        onProgress: (p) {
          att.uploadProgress = p;
          widget.scope.composer.notifyAttachmentProgress();
        },
      );
      att.uploadedBlobId = ref.blobId;
      att.remoteFilePath = ref.filePath.isNotEmpty ? ref.filePath : null;
      att.sha256Hex = ref.sha256Hex.isNotEmpty ? ref.sha256Hex : null;
      att.uploading = false;
      att.uploadProgress = 1.0;
      widget.scope.composer.notifyAttachmentProgress();
      unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    } catch (e) {
      att.uploading = false;
      att.uploadError = e.toString();
      widget.scope.composer.notifyAttachmentProgress();
    } finally {
      att.uploadFuture = null;
    }
  }

  Future<void> showAttachPickerSheet() async {
    FocusManager.instance.primaryFocus?.unfocus();
    final choice = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surface,
      barrierColor: Colors.black.withValues(alpha: 0.65),
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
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
                color: ConduitColors.borderStrong,
                borderRadius: BorderRadius.circular(999),
              ),
            ),
            ListTile(
              key: const Key('attach_pick_images'),
              leading: const Icon(
                Icons.photo_library_outlined,
                color: ConduitColors.cyan,
              ),
              title: const Text('选择图片（支持多选）'),
              onTap: () => Navigator.of(ctx).pop('images'),
            ),
            ListTile(
              key: const Key('attach_pick_files'),
              leading: const Icon(
                Icons.attach_file_rounded,
                color: ConduitColors.accent,
              ),
              title: const Text('选择任意文件'),
              onTap: () => Navigator.of(ctx).pop('files'),
            ),
            const SizedBox(height: 6),
          ],
        ),
      ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
    if (!mounted || choice == null) return;
    if (choice == 'images') {
      await _pickImages();
    } else if (choice == 'files') {
      await _pickFiles();
    }
  }

  void previewPendingAttachment(LocalPendingAttachment att) {
    if (att.isImage) {
      final allImages = widget.scope.composer
          .attachmentsFor(widget.sessionId)
          .where((a) => a.isImage)
          .toList();
      final idx = allImages.indexWhere((a) => a.id == att.id);
      final initialIndex = idx >= 0 ? idx : 0;

      if (allImages.isNotEmpty) {
        Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => RemoteImageGalleryPage(
              media: widget.scope.vfs,
              sessionId: widget.sessionId,
              images: allImages
                  .map(
                    (img) => GalleryImageItem(
                      filename: img.filename,
                      mimeType: img.mimeType,
                      localFile: img.file,
                      filePath: img.remoteFilePath ?? '',
                      blobId: img.uploadedBlobId ?? '',
                      sizeBytes: img.sizeBytes,
                    ),
                  )
                  .toList(),
              initialIndex: initialIndex,
              onDeleteAt: (delIdx) {
                if (delIdx >= 0 && delIdx < allImages.length) {
                  final removed = allImages.removeAt(delIdx);
                  widget.scope.composer.removeAttachment(
                    widget.sessionId,
                    removed.id,
                  );
                }
              },
            ),
          ),
        );
        return;
      }
    }
    if (att.file != null) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => LocalFilePreviewPage(
            item: LocalPreviewItem(
              filename: att.filename,
              mimeType: att.mimeType,
              file: att.file,
              sizeBytes: att.sizeBytes,
            ),
          ),
        ),
      );
      return;
    }
    if (att.remoteFilePath != null && att.remoteFilePath!.isNotEmpty) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            media: widget.scope.vfs,
            sessionId: widget.sessionId,
            filePath: att.remoteFilePath!,
          ),
        ),
      );
    }
  }

  static String _guessMime(
    String filename, {
    String fallback = 'application/octet-stream',
  }) {
    final lower = filename.toLowerCase();
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.jpg') || lower.endsWith('.jpeg')) return 'image/jpeg';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    if (lower.endsWith('.md')) return 'text/markdown';
    if (lower.endsWith('.json')) return 'application/json';
    if (lower.endsWith('.txt') || lower.endsWith('.log')) return 'text/plain';
    return fallback;
  }
}

class PendingAttachmentChip extends StatelessWidget {
  const PendingAttachmentChip({
    super.key,
    required this.attachment,
    required this.onTap,
    required this.onRemove,
  });

  final LocalPendingAttachment attachment;
  final VoidCallback onTap;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(10),
      child: Container(
        padding: const EdgeInsets.fromLTRB(6, 6, 4, 6),
        decoration: BoxDecoration(
          color: ConduitColors.surfaceElevated,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(
            color: attachment.uploadError != null
                ? ConduitColors.rose
                : ConduitColors.border,
          ),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (attachment.isImage && attachment.file != null)
              ClipRRect(
                borderRadius: BorderRadius.circular(6),
                child: Image.file(
                  attachment.file!,
                  width: 46,
                  height: 46,
                  fit: BoxFit.cover,
                ),
              )
            else
              const Padding(
                padding: EdgeInsets.symmetric(horizontal: 6),
                child: Icon(
                  Icons.insert_drive_file_outlined,
                  size: 20,
                  color: ConduitColors.cyan,
                ),
              ),
            const SizedBox(width: 6),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 110),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    attachment.filename,
                    style: const TextStyle(
                      fontSize: 11.5,
                      color: ConduitColors.textPrimary,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  if (attachment.uploading)
                    Text(
                      '上传 ${(attachment.uploadProgress * 100).toStringAsFixed(0)}%',
                      style: const TextStyle(
                        fontSize: 10,
                        color: ConduitColors.cyan,
                      ),
                    )
                  else if (attachment.uploadError != null)
                    const Text(
                      '上传失败',
                      style: TextStyle(fontSize: 10, color: ConduitColors.rose),
                    ),
                ],
              ),
            ),
            IconButton(
              icon: const Icon(Icons.close_rounded, size: 15),
              visualDensity: VisualDensity.compact,
              padding: EdgeInsets.zero,
              constraints: const BoxConstraints(minWidth: 26, minHeight: 26),
              onPressed: onRemove,
            ),
          ],
        ),
      ),
    );
  }
}
