import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../timeline_widgets.dart';

class UserImageThumbCard extends StatefulWidget {
  const UserImageThumbCard({
    super.key,
    required this.attachment,
    required this.isSingle,
    required this.onTap,
    this.localFile,
    this.fixedWidth,
    this.fixedHeight,
    this.radius = 12,
    this.borderColor,
    this.cacheWidth = 360,
    this.overflowBadge,
    this.onFetchThumbnail,
  });

  final AttachmentRef attachment;
  final bool isSingle;
  final VoidCallback onTap;
  final File? localFile;
  final double? fixedWidth;
  final double? fixedHeight;
  final double radius;
  final Color? borderColor;
  final int cacheWidth;
  final String? overflowBadge;
  final ThumbnailFetchCallback? onFetchThumbnail;

  @override
  State<UserImageThumbCard> createState() => _UserImageThumbCardState();
}

class _UserImageThumbCardState extends State<UserImageThumbCard> {
  Uint8List? _bytes;
  bool _loading = false;
  int _loadGen = 0;

  @override
  void initState() {
    super.initState();
    _kickoff();
  }

  @override
  void didUpdateWidget(covariant UserImageThumbCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.attachment.filePath != widget.attachment.filePath ||
        oldWidget.localFile?.path != widget.localFile?.path ||
        (oldWidget.onFetchThumbnail == null &&
            widget.onFetchThumbnail != null)) {
      _bytes = null;
      _kickoff();
    }
  }

  void _kickoff() {
    if (widget.localFile != null) {
      _loading = false;
      return;
    }
    final fetch = widget.onFetchThumbnail;
    if (fetch == null || widget.attachment.filePath.isEmpty) {
      _loading = false;
      return;
    }
    final gen = ++_loadGen;
    _loading = true;
    fetch(widget.attachment.filePath)
        .then((data) {
          if (!mounted || gen != _loadGen) return;
          setState(() {
            _bytes = (data != null && data.isNotEmpty) ? data : null;
            _loading = false;
          });
        })
        .catchError((_) {
          if (!mounted || gen != _loadGen) return;
          setState(() {
            _bytes = null;
            _loading = false;
          });
        });
  }

  Widget _wrapImageWidget(Widget imgWidget) {
    final constraints = widget.isSingle
        ? const BoxConstraints(
            minWidth: 120,
            minHeight: 96,
            maxWidth: 220,
            maxHeight: 260,
          )
        : BoxConstraints.tightFor(
            width: widget.fixedWidth ?? 96,
            height: widget.fixedHeight ?? 96,
          );
    return InkWell(
      borderRadius: BorderRadius.circular(widget.radius),
      onTap: widget.onTap,
      child: Container(
        constraints: constraints,
        decoration: BoxDecoration(
          color: context.palette.canvas,
          borderRadius: BorderRadius.circular(widget.radius),
          border: Border.all(
            color: widget.borderColor ?? context.palette.borderStrong,
            width: 1,
          ),
        ),
        child: ClipRRect(
          borderRadius: BorderRadius.circular(widget.radius - 1),
          child: Stack(
            fit: StackFit.passthrough,
            children: [
              imgWidget,
              if (widget.overflowBadge != null)
                Positioned.fill(
                  child: Container(
                    color: context.palette.canvas.withValues(alpha: 0.92),
                    child: Center(
                      child: Text(
                        widget.overflowBadge!,
                        style: TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.w700,
                          color: context.palette.textPrimary,
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (widget.localFile != null) {
      return _wrapImageWidget(
        Image.file(
          widget.localFile!,
          cacheWidth: widget.cacheWidth,
          fit: BoxFit.cover,
          errorBuilder: (_, _, _) => UserAttachmentChip(
            attachment: widget.attachment,
            onTap: widget.onTap,
          ),
        ),
      );
    }

    if (widget.onFetchThumbnail == null) {
      return UserAttachmentChip(
        attachment: widget.attachment,
        onTap: widget.onTap,
      );
    }

    if (_bytes != null) {
      return _wrapImageWidget(
        Image.memory(
          _bytes!,
          cacheWidth: widget.cacheWidth,
          fit: BoxFit.cover,
          errorBuilder: (_, _, _) => UserAttachmentChip(
            attachment: widget.attachment,
            onTap: widget.onTap,
          ),
        ),
      );
    }

    if (_loading) {
      final w = widget.isSingle ? 156.0 : (widget.fixedWidth ?? 96.0);
      final h = widget.isSingle ? 196.0 : (widget.fixedHeight ?? 96.0);
      return InkWell(
        borderRadius: BorderRadius.circular(widget.radius),
        onTap: widget.onTap,
        child: Container(
          width: w,
          height: h,
          decoration: BoxDecoration(
            color: context.palette.surfaceElevated.withValues(alpha: 0.72),
            borderRadius: BorderRadius.circular(widget.radius),
            border: Border.all(
              color: widget.borderColor ?? context.palette.borderStrong,
            ),
          ),
          child: Center(
            child: SizedBox(
              width: 18,
              height: 18,
              child: CircularProgressIndicator(
                strokeWidth: 1.8,
                color: context.palette.cyan,
              ),
            ),
          ),
        ),
      );
    }

    return UserAttachmentChip(
      attachment: widget.attachment,
      onTap: widget.onTap,
    );
  }
}

class UserAttachmentChip extends StatelessWidget {
  const UserAttachmentChip({
    super.key,
    required this.attachment,
    required this.onTap,
    this.errorBorder = false,
  });

  final AttachmentRef attachment;
  final VoidCallback onTap;
  final bool errorBorder;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(12),
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 8),
        decoration: BoxDecoration(
          color: context.palette.surfaceElevated,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: errorBorder
                ? context.palette.rose.withValues(alpha: 0.7)
                : context.palette.borderStrong,
          ),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              attachment.isImage
                  ? Icons.image_outlined
                  : Icons.insert_drive_file_outlined,
              size: 16,
              color: attachment.isImage
                  ? context.palette.emerald
                  : context.palette.cyan,
            ),
            const SizedBox(width: 7),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 190),
              child: Text(
                attachment.filename.isNotEmpty ? attachment.filename : '附件',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 12.5,
                  color: context.palette.textPrimary,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ),
            const SizedBox(width: 5),
            Icon(
              Icons.chevron_right_rounded,
              size: 15,
              color: context.palette.textMuted,
            ),
          ],
        ),
      ),
    );
  }
}

class SubagentBlock extends StatelessWidget {
  const SubagentBlock({super.key, required this.item, this.onOpenSubagent});
  final Item item;
  final SubagentTapCallback? onOpenSubagent;

  @override
  Widget build(BuildContext context) {
    final sub = item.subagent;
    final meta = sessionPhaseIconMeta(sub.childPhase, context.palette);

    return InkWell(
      onTap: sub.childSessionId.isNotEmpty && onOpenSubagent != null
          ? () => onOpenSubagent!(sub.childSessionId)
          : null,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: context.palette.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: context.palette.cyan.withValues(alpha: 0.4),
          ),
        ),
        child: Row(
          children: [
            Container(
              width: 34,
              height: 34,
              decoration: BoxDecoration(
                color: context.palette.cyan.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(8),
              ),
              child: Icon(
                Icons.account_tree_outlined,
                color: context.palette.cyan,
                size: 18,
              ),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Flexible(
                        child: Text(
                          sub.roleName.isNotEmpty
                              ? 'Subagent · ${sub.roleName}'
                              : 'Subagent',
                          style: const TextStyle(
                            fontWeight: FontWeight.w600,
                            fontSize: 13.5,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      const SizedBox(width: 8),
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 6,
                          vertical: 2,
                        ),
                        decoration: BoxDecoration(
                          color: meta.color.withValues(alpha: 0.16),
                          borderRadius: BorderRadius.circular(6),
                        ),
                        child: Text(
                          meta.label,
                          style: TextStyle(
                            color: meta.color,
                            fontSize: 10.5,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ],
                  ),
                  if (sub.taskSummary.isNotEmpty) ...[
                    const SizedBox(height: 4),
                    Text(
                      sub.taskSummary,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 12.5,
                        color: context.palette.textSecondary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(width: 6),
            Icon(
              Icons.chevron_right_rounded,
              color: context.palette.textSecondary,
            ),
          ],
        ),
      ),
    );
  }
}

class ArtifactBlock extends StatelessWidget {
  const ArtifactBlock({super.key, required this.item, this.onOpenFileLink});
  final Item item;
  final FileLinkTapCallback? onOpenFileLink;

  @override
  Widget build(BuildContext context) {
    final art = item.artifact;
    final path = art.relativePath.isNotEmpty ? art.relativePath : art.title;
    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: Key('artifact_card_${item.itemId}'),
        borderRadius: BorderRadius.circular(10),
        onTap: (path.isNotEmpty && onOpenFileLink != null)
            ? () => onOpenFileLink!(path)
            : null,
        child: Container(
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: context.palette.surface,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: context.palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(
                    Icons.article_outlined,
                    size: 16,
                    color: context.palette.accent,
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      art.title.isNotEmpty ? art.title : art.relativePath,
                      style: const TextStyle(
                        fontWeight: FontWeight.w600,
                        fontSize: 13.5,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (art.mimeType.isNotEmpty)
                    Text(
                      art.mimeType,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        color: context.palette.textMuted,
                      ),
                    ),
                ],
              ),
              if (art.previewText.isNotEmpty) ...[
                const SizedBox(height: 8),
                CodeBox(text: art.previewText),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
