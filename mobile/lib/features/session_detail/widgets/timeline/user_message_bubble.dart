import 'dart:io';
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

import '../../../../core/intent/intent_ledger.dart';
import '../../../../gen/proto/conduit/v3/command.pbenum.dart';
import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../timeline_widgets.dart';

/// Boundary-aware regex matching standalone slash command tokens (half-width
/// `/` or full-width `／`), including directly adjacent CJK/punctuation such as
/// `继续做吧/goal`, `/plan，分三步`, `（/swarm）`, while strictly ignoring paths
/// and URLs (`/usr/bin/env`, `https://a.com/plan`, `file:///C:/plan`, `D:/plan`,
/// `./plan`, `~/plan`).
final RegExp validSlashTokenRegex = RegExp(
  r'(?<![a-zA-Z0-9_.:/\\~-])([/／][a-zA-Z][a-zA-Z0-9_-]{0,31})(?![a-zA-Z0-9_/:\\-])',
);

/// Builds styled inline spans for user messages (both persisted
/// `UserMessageBlock` and in-flight `GhostSubmitBubble`), turning valid slash
/// command tokens into cyan monospace pills with zero layout jump on settle.
List<InlineSpan> buildUserMessageTextSpans(
  BuildContext context,
  String text,
  Set<String> validSlashCommands,
) {
  final baseStyle = TextStyle(
    color: context.palette.textPrimary,
    fontSize: 14,
    height: 1.45,
  );
  if (validSlashCommands.isEmpty) {
    return [TextSpan(text: text, style: baseStyle)];
  }

  final spans = <InlineSpan>[];
  var cursor = 0;
  for (final m in validSlashTokenRegex.allMatches(text)) {
    final token = m.group(1);
    if (token == null || token.length < 2) continue;
    final name = token.substring(1).toLowerCase();
    if (!validSlashCommands.contains(name)) continue;

    if (m.start > cursor) {
      spans.add(
        TextSpan(text: text.substring(cursor, m.start), style: baseStyle),
      );
    }
    spans.add(
      WidgetSpan(
        alignment: PlaceholderAlignment.middle,
        child: Container(
          key: Key('user_slash_pill_$name'),
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
          decoration: BoxDecoration(
            color: context.palette.accent.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(6),
            border: Border.all(
              color: context.palette.cyan.withValues(alpha: 0.55),
            ),
          ),
          child: Text(
            '/$name',
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 12.5,
              fontWeight: FontWeight.w700,
              color: context.palette.cyan,
              height: 1.2,
            ),
          ),
        ),
      ),
    );
    cursor = m.end;
  }

  if (cursor < text.length) {
    spans.add(TextSpan(text: text.substring(cursor), style: baseStyle));
  }
  return spans.isEmpty ? [TextSpan(text: text, style: baseStyle)] : spans;
}

/// Extracts matched command names (lowercased, without leading slash) that are
/// present in [validCommands]. Pure helper for UI & unit tests.
List<String> extractValidSlashTokens(String text, Set<String> validCommands) {
  if (text.isEmpty || validCommands.isEmpty) return const [];
  final out = <String>[];
  for (final m in validSlashTokenRegex.allMatches(text)) {
    final token = m.group(1);
    if (token == null || token.length < 2) continue;
    final name = token.substring(1).toLowerCase();
    if (validCommands.contains(name)) {
      out.add(name);
    }
  }
  return out;
}

class UserMessageBlock extends StatelessWidget {
  const UserMessageBlock({
    super.key,
    required this.item,
    this.validSlashCommands = const {},
    this.onRestoreDraft,
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
  });

  final Item item;
  final Set<String> validSlashCommands;
  final ValueChanged<String>? onRestoreDraft;
  final FileLinkTapCallback? onOpenFileLink;
  final ImagePreviewCallback? onPreviewImagePath;
  final ImageGalleryCallback? onPreviewImageGallery;
  final ThumbnailFetchCallback? onFetchThumbnail;

  @override
  Widget build(BuildContext context) {
    final bodyText = item.text;
    final isFailed = item.status == ItemStatus.ITEM_STATUS_FAILED;

    return _UserMessageContentStack(
      bodyText: bodyText,
      textSpans: bodyText.trim().isNotEmpty
          ? buildUserMessageTextSpans(context, bodyText, validSlashCommands)
          : const [],
      attachments: item.attachments,
      isFailed: isFailed,
      onOpenFileLink: onOpenFileLink,
      onPreviewImagePath: onPreviewImagePath,
      onPreviewImageGallery: onPreviewImageGallery,
      onFetchThumbnail: onFetchThumbnail,
      footer: isFailed
          ? Padding(
              padding: EdgeInsets.only(top: 4),
              child: Wrap(
                key: const Key('user_msg_failed_badge'),
                crossAxisAlignment: WrapCrossAlignment.center,
                alignment: WrapAlignment.end,
                children: [
                  Icon(
                    Icons.error_outline_rounded,
                    size: 13,
                    color: context.palette.rose,
                  ),
                  SizedBox(width: 4),
                  Text(
                    '发送失败',
                    style: TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w700,
                      color: context.palette.rose,
                    ),
                  ),
                  if (bodyText.trim().isNotEmpty && onRestoreDraft != null)
                    InkWell(
                      onTap: () => onRestoreDraft!(bodyText),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 8,
                          vertical: 6,
                        ),
                        child: Text(
                          '恢复到输入框',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: FontWeight.w600,
                            color: context.palette.accent,
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            )
          : null,
    );
  }
}

/// Shared right-aligned 3-layer separated stack used by both committed
/// `UserMessageBlock` and in-flight/failed `GhostSubmitBubble` (zero layout jump):
/// 1. Bare image grid/card (no blue container wrapper)
/// 2. Independent dark file attachment cards
/// 3. Pure text bubble (omitted completely when text is empty)
class _UserMessageContentStack extends StatelessWidget {
  const _UserMessageContentStack({
    required this.bodyText,
    required this.textSpans,
    required this.attachments,
    required this.isFailed,
    this.localPreviewFiles = const {},
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
    this.footer,
    this.contentOpacity = 1.0,
  });

  final String bodyText;
  final List<InlineSpan> textSpans;
  final List<AttachmentRef> attachments;
  final bool isFailed;
  final Map<String, File> localPreviewFiles;
  final FileLinkTapCallback? onOpenFileLink;
  final ImagePreviewCallback? onPreviewImagePath;
  final ImageGalleryCallback? onPreviewImageGallery;
  final ThumbnailFetchCallback? onFetchThumbnail;
  final Widget? footer;
  final double contentOpacity;

  File? _resolveLocalFile(AttachmentRef att) {
    if (localPreviewFiles.isEmpty) return null;
    if (att.blobId.isNotEmpty && localPreviewFiles.containsKey(att.blobId)) {
      return localPreviewFiles[att.blobId];
    }
    if (att.filePath.isNotEmpty &&
        localPreviewFiles.containsKey(att.filePath)) {
      return localPreviewFiles[att.filePath];
    }
    if (att.filename.isNotEmpty &&
        localPreviewFiles.containsKey(att.filename)) {
      return localPreviewFiles[att.filename];
    }
    return null;
  }

  Widget _buildImageGroup(
    BuildContext context,
    List<AttachmentRef> images,
    bool highlightErrorBorder,
  ) {
    final screenW = MediaQuery.of(context).size.width;
    final mediaMaxW = math.min(screenW * 0.78, 296.0);
    final borderColor = highlightErrorBorder
        ? context.palette.rose.withValues(alpha: 0.75)
        : context.palette.borderStrong;

    void openGalleryAt(int idx) {
      final att = images[idx];
      if (onPreviewImageGallery != null) {
        onPreviewImageGallery!(images, idx);
      } else if (onPreviewImagePath != null) {
        onPreviewImagePath!(att.filePath);
      } else if (onOpenFileLink != null) {
        onOpenFileLink!(att.filePath);
      }
    }

    if (images.length == 1) {
      return UserImageThumbCard(
        key: const Key('user_msg_image_0'),
        attachment: images.first,
        localFile: _resolveLocalFile(images.first),
        isSingle: true,
        radius: 14,
        borderColor: borderColor,
        cacheWidth: 640,
        onFetchThumbnail: onFetchThumbnail,
        onTap: () => openGalleryAt(0),
      );
    }

    if (images.length == 2) {
      final tileW = math.min((mediaMaxW - 6.0) / 2.0, 136.0);
      final tileH = tileW * 1.25;
      return Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (var i = 0; i < 2; i++) ...[
            if (i > 0) const SizedBox(width: 6),
            UserImageThumbCard(
              key: Key('user_msg_image_$i'),
              attachment: images[i],
              localFile: _resolveLocalFile(images[i]),
              isSingle: false,
              fixedWidth: tileW,
              fixedHeight: tileH,
              radius: 12,
              borderColor: borderColor,
              cacheWidth: 360,
              onFetchThumbnail: onFetchThumbnail,
              onTap: () => openGalleryAt(i),
            ),
          ],
        ],
      );
    }

    final isThreeOnly = images.length == 3;
    final visibleCount = math.min(images.length, 9);
    final overflowCount = images.length - visibleCount;
    final tileW = math.min((mediaMaxW - 8.0) / 3.0, 96.0);
    final tileH = isThreeOnly ? tileW * 1.25 : tileW;

    return ConstrainedBox(
      constraints: BoxConstraints(maxWidth: tileW * 3 + 8.0),
      child: Wrap(
        alignment: WrapAlignment.end,
        spacing: 4,
        runSpacing: 4,
        children: [
          for (var i = 0; i < visibleCount; i++)
            UserImageThumbCard(
              key: Key('user_msg_image_$i'),
              attachment: images[i],
              localFile: _resolveLocalFile(images[i]),
              isSingle: false,
              fixedWidth: tileW,
              fixedHeight: tileH,
              radius: 10,
              borderColor: borderColor,
              cacheWidth: 300,
              overflowBadge: (i == visibleCount - 1 && overflowCount > 0)
                  ? '+$overflowCount'
                  : null,
              onFetchThumbnail: onFetchThumbnail,
              onTap: () => openGalleryAt(i),
            ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final screenW = MediaQuery.of(context).size.width;
    final maxStackW = math.min(screenW * 0.85, 340.0);
    final imageAttachments = attachments.where((a) => a.isImage).toList();
    final fileAttachments = attachments.where((a) => !a.isImage).toList();
    final hasText = bodyText.trim().isNotEmpty;
    final hasMedia = imageAttachments.isNotEmpty || fileAttachments.isNotEmpty;
    final highlightMediaError = isFailed && !hasText;

    Widget content = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        if (imageAttachments.isNotEmpty)
          _buildImageGroup(context, imageAttachments, highlightMediaError),
        if (fileAttachments.isNotEmpty) ...[
          if (imageAttachments.isNotEmpty) const SizedBox(height: 6),
          Wrap(
            alignment: WrapAlignment.end,
            spacing: 6,
            runSpacing: 6,
            children: [
              for (var i = 0; i < fileAttachments.length; i++)
                UserAttachmentChip(
                  key: Key('user_msg_attachment_$i'),
                  attachment: fileAttachments[i],
                  errorBorder: highlightMediaError,
                  onTap: () {
                    final att = fileAttachments[i];
                    if (onOpenFileLink != null) {
                      onOpenFileLink!(att.filePath);
                    }
                  },
                ),
            ],
          ),
        ],
        if (hasText) ...[
          if (hasMedia) const SizedBox(height: 6),
          Container(
            key: const Key('user_msg_text_bubble'),
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            decoration: BoxDecoration(
              color: isFailed
                  ? context.palette.rose.withValues(alpha: 0.14)
                  : context.palette.surfaceElevated,
              borderRadius: BorderRadius.only(
                topLeft: const Radius.circular(16),
                topRight: const Radius.circular(16),
                bottomLeft: const Radius.circular(16),
                bottomRight: const Radius.circular(4),
              ),
              border: Border.all(
                color: isFailed
                    ? context.palette.rose.withValues(alpha: 0.55)
                    : context.palette.borderStrong,
              ),
            ),
            child: SelectionArea(
              child: Text.rich(
                TextSpan(
                  children: textSpans.isNotEmpty
                      ? textSpans
                      : [
                          TextSpan(
                            text: bodyText,
                            style: TextStyle(
                              color: context.palette.textPrimary,
                              fontSize: 14.5,
                              height: 1.45,
                            ),
                          ),
                        ],
                ),
              ),
            ),
          ),
        ],
      ],
    );

    if (contentOpacity < 1.0) {
      content = Opacity(opacity: contentOpacity, child: content);
    }

    return Align(
      alignment: Alignment.centerRight,
      child: ConstrainedBox(
        constraints: BoxConstraints(maxWidth: maxStackW),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [content, ?footer],
        ),
      ),
    );
  }
}

/// Ghost bubble overlay rendered from L3 [IntentLedger] while a `SubmitInput`
/// command is in-flight or failed (never mutating L2 mirrors optimistically).
/// Shares `_UserMessageContentStack` with `UserMessageBlock` for zero layout jump.
class GhostSubmitBubble extends StatelessWidget {
  const GhostSubmitBubble({
    super.key,
    required this.intent,
    required this.onRetry,
    required this.onRestoreToDraft,
    this.validSlashCommands = const {},
    this.onPreviewImageGallery,
    this.onOpenFileLink,
    this.onFetchThumbnail,
  });

  final PendingSubmitIntent intent;
  final VoidCallback onRetry;
  final VoidCallback onRestoreToDraft;
  final Set<String> validSlashCommands;
  final ImageGalleryCallback? onPreviewImageGallery;
  final FileLinkTapCallback? onOpenFileLink;
  final ThumbnailFetchCallback? onFetchThumbnail;

  @override
  Widget build(BuildContext context) {
    final isFailed = intent.state == PendingIntentState.failed;
    final statusLabel = isFailed
        ? '发送失败：${intent.errorMessage ?? "请重试"}'
        : (intent.mode == SubmitInputMode.SUBMIT_INPUT_MODE_ENQUEUE
              ? '入队中...'
              : '发送中...');

    return KeyedSubtree(
      key: Key('ghost_submit_${intent.cmdId}'),
      child: _UserMessageContentStack(
        bodyText: intent.text,
        textSpans: intent.text.trim().isNotEmpty
            ? buildUserMessageTextSpans(
                context,
                intent.text,
                validSlashCommands,
              )
            : const [],
        attachments: intent.attachments,
        localPreviewFiles: intent.localPreviewFiles,
        isFailed: isFailed,
        contentOpacity: isFailed ? 1.0 : 0.72,
        onPreviewImageGallery: onPreviewImageGallery,
        onOpenFileLink: onOpenFileLink,
        onFetchThumbnail: onFetchThumbnail,
        footer: Padding(
          padding: const EdgeInsets.only(top: 4),
          child: SizedBox(
            height: 18,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (!isFailed)
                  Padding(
                    padding: EdgeInsets.only(right: 5),
                    child: SizedBox(
                      width: 11,
                      height: 11,
                      child: CircularProgressIndicator(
                        strokeWidth: 1.6,
                        color: context.palette.accent,
                      ),
                    ),
                  )
                else
                  Padding(
                    padding: EdgeInsets.only(right: 4),
                    child: Icon(
                      Icons.warning_amber_rounded,
                      size: 13,
                      color: context.palette.rose,
                    ),
                  ),
                Flexible(
                  child: Text(
                    statusLabel,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      fontSize: 11,
                      color: isFailed
                          ? context.palette.rose
                          : context.palette.textSecondary,
                    ),
                  ),
                ),
                if (isFailed) ...[
                  const SizedBox(width: 8),
                  InkWell(
                    onTap: onRetry,
                    child: Text(
                      '重试',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: context.palette.cyan,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  InkWell(
                    onTap: onRestoreToDraft,
                    child: Text(
                      '回填',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: context.palette.textSecondary,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
