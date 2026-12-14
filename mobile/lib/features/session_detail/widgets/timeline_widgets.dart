import 'dart:io';
import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:markdown/markdown.dart' as md;
import 'package:material_ui/material_ui.dart';

import '../../../core/intent/intent_ledger.dart';
import '../../../gen/proto/conduit/v3/command.pbenum.dart';
import '../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../theme/conduit_theme.dart';
import '../../../widgets/conduit_snackbar.dart';

typedef SubagentTapCallback = void Function(String childSessionId);
typedef FetchBlobCallback = Future<String> Function(String blobId);
typedef FileLinkTapCallback = void Function(String rawHref);
typedef ImagePreviewCallback = void Function(String filePath);
typedef ImageGalleryCallback = void Function(
  List<AttachmentRef> images,
  int initialIndex,
);
typedef ThumbnailFetchCallback = Future<Uint8List?> Function(String filePath);

/// Fine-grained reactive wrapper that listens ONLY to one item's
/// `ValueNotifier<Item>` so 20 Hz streaming `ItemDelta` updates repaint only
/// this single block without rebuilding the timeline list or any other page.
class LiveTimelineItemView extends StatelessWidget {
  const LiveTimelineItemView({
    super.key,
    required this.itemListenable,
    this.onOpenSubagent,
    this.onFetchBlob,
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
    this.validSlashCommands = const {},
  });

  final ValueListenable<Item> itemListenable;
  final SubagentTapCallback? onOpenSubagent;
  final FetchBlobCallback? onFetchBlob;
  final FileLinkTapCallback? onOpenFileLink;
  final ImagePreviewCallback? onPreviewImagePath;
  final ImageGalleryCallback? onPreviewImageGallery;
  final ThumbnailFetchCallback? onFetchThumbnail;
  final Set<String> validSlashCommands;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<Item>(
      valueListenable: itemListenable,
      builder: (_, item, _) => TimelineItemView(
        item: item,
        onOpenSubagent: onOpenSubagent,
        onFetchBlob: onFetchBlob,
        onOpenFileLink: onOpenFileLink,
        onPreviewImagePath: onPreviewImagePath,
        onPreviewImageGallery: onPreviewImageGallery,
        onFetchThumbnail: onFetchThumbnail,
        validSlashCommands: validSlashCommands,
      ),
    );
  }
}

/// Boundary-aware regex matching standalone slash command tokens (half-width
/// `/` or full-width `／`), including directly adjacent CJK/punctuation such as
/// `继续做吧/goal`, `/plan，分三步`, `（/swarm）`, while strictly ignoring paths
/// and URLs (`/usr/bin/env`, `https://a.com/plan`, `file:///C:/plan`, `D:/plan`,
/// `./plan`, `~/plan`).
final RegExp validSlashTokenRegex = RegExp(
  r'(?<![a-zA-Z0-9_.:/\\~-])([/／][a-zA-Z][a-zA-Z0-9_-]{0,31})(?![a-zA-Z0-9_/:\\-])',
);

/// Builds styled inline spans for user messages (both persisted
/// `_UserMessageBlock` and in-flight `GhostSubmitBubble`), turning valid slash
/// command tokens into cyan monospace pills with zero layout jump on settle.
List<InlineSpan> buildUserMessageTextSpans(
  String text,
  Set<String> validSlashCommands,
) {
  const baseStyle = TextStyle(
    color: ConduitColors.textPrimary,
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
      spans.add(TextSpan(text: text.substring(cursor, m.start), style: baseStyle));
    }
    spans.add(
      WidgetSpan(
        alignment: PlaceholderAlignment.middle,
        child: Container(
          key: Key('user_slash_pill_$name'),
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
          decoration: BoxDecoration(
            color: ConduitColors.cyan.withValues(alpha: 0.18),
            borderRadius: BorderRadius.circular(6),
            border: Border.all(
              color: ConduitColors.cyan.withValues(alpha: 0.55),
            ),
          ),
          child: Text(
            '/$name',
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 12.5,
              fontWeight: FontWeight.w700,
              color: ConduitColors.cyan,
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
List<String> extractValidSlashTokens(
  String text,
  Set<String> validCommands,
) {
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

/// View-layer grouping entry for collapsing consecutive completed intermediate
/// steps (Thinking / ToolCall / Terminal) while keeping running steps expanded.
class TimelineDisplayEntry {
  const TimelineDisplayEntry.single(Item this.item)
      : groupItems = null,
        groupId = null;

  const TimelineDisplayEntry.stepGroup({
    required List<Item> items,
    required String this.groupId,
  })  : item = null,
        groupItems = items;

  final Item? item;
  final List<Item>? groupItems;
  final String? groupId;

  bool get isGroup => groupItems != null;
  String get stableKey => isGroup ? groupId! : item!.itemId;
}

bool _isCollapsibleStep(Item item) {
  if (item.status == ItemStatus.ITEM_STATUS_IN_PROGRESS) return false;
  switch (item.kind) {
    case ItemKind.ITEM_KIND_THINKING:
    case ItemKind.ITEM_KIND_TOOL_CALL:
    case ItemKind.ITEM_KIND_TERMINAL_OUTPUT:
    case ItemKind.ITEM_KIND_RETRY_NOTICE:
      return true;
    default:
      return false;
  }
}

/// Groups consecutive completed intermediate steps (count >= 2) into a compact
/// collapsible [TimelineDisplayEntry.stepGroup] while preserving chronological order.
List<TimelineDisplayEntry> groupTimelineItems(List<Item> items) {
  final result = <TimelineDisplayEntry>[];
  final buffer = <Item>[];

  void flush() {
    if (buffer.isEmpty) return;
    if (buffer.length >= 2) {
      final copy = List<Item>.of(buffer);
      result.add(
        TimelineDisplayEntry.stepGroup(
          items: copy,
          groupId: 'steps_${copy.first.itemId}',
        ),
      );
    } else {
      result.add(TimelineDisplayEntry.single(buffer.first));
    }
    buffer.clear();
  }

  for (final item in items) {
    if (_isCollapsibleStep(item)) {
      buffer.add(item);
    } else {
      flush();
      result.add(TimelineDisplayEntry.single(item));
    }
  }
  flush();
  return result;
}

/// Compact collapsible summary card for >=2 consecutive completed intermediate steps.
class StepGroupBlock extends StatefulWidget {
  const StepGroupBlock({
    super.key,
    required this.items,
    this.onOpenSubagent,
    this.onFetchBlob,
  });

  final List<Item> items;
  final SubagentTapCallback? onOpenSubagent;
  final FetchBlobCallback? onFetchBlob;

  @override
  State<StepGroupBlock> createState() => _StepGroupBlockState();
}

class _StepGroupBlockState extends State<StepGroupBlock> {
  bool _expanded = false;

  String _summaryBreakdown() {
    var thinking = 0;
    var tools = 0;
    var terminal = 0;
    var retries = 0;
    for (final it in widget.items) {
      switch (it.kind) {
        case ItemKind.ITEM_KIND_THINKING:
          thinking++;
        case ItemKind.ITEM_KIND_TOOL_CALL:
          tools++;
        case ItemKind.ITEM_KIND_TERMINAL_OUTPUT:
          terminal++;
        case ItemKind.ITEM_KIND_RETRY_NOTICE:
          retries++;
        default:
          break;
      }
    }
    final parts = <String>[];
    if (thinking > 0) parts.add('思考 $thinking');
    if (tools > 0) parts.add('工具 $tools');
    if (terminal > 0) parts.add('终端 $terminal');
    if (retries > 0) parts.add('重试 $retries');
    return parts.join(' · ');
  }

  @override
  Widget build(BuildContext context) {
    final breakdown = _summaryBreakdown();
    return Container(
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated.withValues(alpha: 0.55),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InkWell(
            key: Key('step_group_toggle_${widget.items.first.itemId}'),
            onTap: () => setState(() => _expanded = !_expanded),
            borderRadius: BorderRadius.circular(10),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
              child: Row(
                children: [
                  const Icon(
                    Icons.settings_outlined,
                    size: 15,
                    color: ConduitColors.textSecondary,
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      _expanded
                          ? '已执行 ${widget.items.length} 个步骤（点击收起）'
                          : '已执行 ${widget.items.length} 个步骤（点击展开）',
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textSecondary,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (breakdown.isNotEmpty) ...[
                    const SizedBox(width: 6),
                    Text(
                      breakdown,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                  ],
                  const SizedBox(width: 4),
                  Icon(
                    _expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (_expanded)
            Padding(
              padding: const EdgeInsets.fromLTRB(10, 2, 10, 10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (var i = 0; i < widget.items.length; i++) ...[
                    TimelineItemView(
                      item: widget.items[i],
                      onOpenSubagent: widget.onOpenSubagent,
                      onFetchBlob: widget.onFetchBlob,
                    ),
                    if (i < widget.items.length - 1) const SizedBox(height: 8),
                  ],
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// Dispatches an L1 [Item] to its dedicated developer-UI block widget.
class TimelineItemView extends StatelessWidget {
  const TimelineItemView({
    super.key,
    required this.item,
    this.onOpenSubagent,
    this.onFetchBlob,
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
    this.validSlashCommands = const {},
  });

  final Item item;
  final SubagentTapCallback? onOpenSubagent;
  final FetchBlobCallback? onFetchBlob;
  final FileLinkTapCallback? onOpenFileLink;
  final ImagePreviewCallback? onPreviewImagePath;
  final ImageGalleryCallback? onPreviewImageGallery;
  final ThumbnailFetchCallback? onFetchThumbnail;
  final Set<String> validSlashCommands;

  @override
  Widget build(BuildContext context) {
    switch (item.kind) {
      case ItemKind.ITEM_KIND_USER_MESSAGE:
        return _UserMessageBlock(
          item: item,
          validSlashCommands: validSlashCommands,
          onOpenFileLink: onOpenFileLink,
          onPreviewImagePath: onPreviewImagePath,
          onPreviewImageGallery: onPreviewImageGallery,
          onFetchThumbnail: onFetchThumbnail,
        );
      case ItemKind.ITEM_KIND_MARKDOWN:
        return _MarkdownBlock(
          item: item,
          onOpenFileLink: onOpenFileLink,
        );
      case ItemKind.ITEM_KIND_THINKING:
        return _ThinkingBlock(item: item);
      case ItemKind.ITEM_KIND_TOOL_CALL:
        return _ToolCallBlock(item: item, onFetchBlob: onFetchBlob);
      case ItemKind.ITEM_KIND_FILE_DIFF:
        return _FileDiffBlock(
          item: item,
          onFetchBlob: onFetchBlob,
          onOpenFileLink: onOpenFileLink,
        );
      case ItemKind.ITEM_KIND_TERMINAL_OUTPUT:
        return _TerminalBlock(item: item, onFetchBlob: onFetchBlob);
      case ItemKind.ITEM_KIND_SUBAGENT_SPAWN:
        return _SubagentBlock(item: item, onOpenSubagent: onOpenSubagent);
      case ItemKind.ITEM_KIND_ARTIFACT:
        return _ArtifactBlock(
          item: item,
          onOpenFileLink: onOpenFileLink,
        );
      case ItemKind.ITEM_KIND_ACCOUNT_SWITCHED:
        return _AccountSwitchedDivider(info: item.accountSwitched);
      case ItemKind.ITEM_KIND_RETRY_NOTICE:
        return _RetryNoticeBlock(item: item);
      case ItemKind.ITEM_KIND_SYSTEM_NOTICE:
      default:
        return _SystemNoticeBlock(item: item);
    }
  }
}

class _UserMessageBlock extends StatelessWidget {
  const _UserMessageBlock({
    required this.item,
    this.validSlashCommands = const {},
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
  });

  final Item item;
  final Set<String> validSlashCommands;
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
          ? buildUserMessageTextSpans(bodyText, validSlashCommands)
          : const [],
      attachments: item.attachments,
      isFailed: isFailed,
      onOpenFileLink: onOpenFileLink,
      onPreviewImagePath: onPreviewImagePath,
      onPreviewImageGallery: onPreviewImageGallery,
      onFetchThumbnail: onFetchThumbnail,
      footer: isFailed
          ? const Padding(
              padding: EdgeInsets.only(top: 4),
              child: Row(
                key: Key('user_msg_failed_badge'),
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    Icons.error_outline_rounded,
                    size: 13,
                    color: ConduitColors.rose,
                  ),
                  SizedBox(width: 4),
                  Text(
                    '发送失败',
                    style: TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w700,
                      color: ConduitColors.rose,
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
/// `_UserMessageBlock` and in-flight/failed `GhostSubmitBubble` (zero layout jump):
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
        ? ConduitColors.rose.withValues(alpha: 0.75)
        : ConduitColors.borderStrong;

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
      return _UserImageThumbCard(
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
            _UserImageThumbCard(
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
            _UserImageThumbCard(
              key: Key('user_msg_image_$i'),
              attachment: images[i],
              localFile: _resolveLocalFile(images[i]),
              isSingle: false,
              fixedWidth: tileW,
              fixedHeight: tileH,
              radius: 10,
              borderColor: borderColor,
              cacheWidth: 300,
              overflowBadge:
                  (i == visibleCount - 1 && overflowCount > 0)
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
                _UserAttachmentChip(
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
                  ? ConduitColors.rose.withValues(alpha: 0.14)
                  : ConduitColors.accent.withValues(alpha: 0.18),
              borderRadius: BorderRadius.only(
                topLeft: const Radius.circular(16),
                topRight: Radius.circular(hasMedia ? 8 : 16),
                bottomLeft: const Radius.circular(16),
                bottomRight: const Radius.circular(4),
              ),
              border: Border.all(
                color: isFailed
                    ? ConduitColors.rose.withValues(alpha: 0.55)
                    : ConduitColors.accent.withValues(alpha: 0.4),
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
                            style: const TextStyle(
                              color: ConduitColors.textPrimary,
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
          children: [
            content,
            ?footer,
          ],
        ),
      ),
    );
  }
}

class _UserImageThumbCard extends StatefulWidget {
  const _UserImageThumbCard({
    super.key,
    required this.attachment,
    required this.isSingle,
    required this.onTap,
    this.localFile,
    this.fixedWidth,
    this.fixedHeight,
    this.radius = 12,
    this.borderColor = ConduitColors.borderStrong,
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
  final Color borderColor;
  final int cacheWidth;
  final String? overflowBadge;
  final ThumbnailFetchCallback? onFetchThumbnail;

  @override
  State<_UserImageThumbCard> createState() => _UserImageThumbCardState();
}

class _UserImageThumbCardState extends State<_UserImageThumbCard> {
  Uint8List? _bytes;
  bool _loading = false;
  int _loadGen = 0;

  @override
  void initState() {
    super.initState();
    _kickoff();
  }

  @override
  void didUpdateWidget(covariant _UserImageThumbCard oldWidget) {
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
    fetch(widget.attachment.filePath).then((data) {
      if (!mounted || gen != _loadGen) return;
      setState(() {
        _bytes = (data != null && data.isNotEmpty) ? data : null;
        _loading = false;
      });
    }).catchError((_) {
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
          color: Colors.black,
          borderRadius: BorderRadius.circular(widget.radius),
          border: Border.all(color: widget.borderColor, width: 1),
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
                    color: Colors.black.withValues(alpha: 0.58),
                    child: Center(
                      child: Text(
                        widget.overflowBadge!,
                        style: const TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.w700,
                          color: Colors.white,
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
          errorBuilder: (_, _, _) => _UserAttachmentChip(
            attachment: widget.attachment,
            onTap: widget.onTap,
          ),
        ),
      );
    }

    if (widget.onFetchThumbnail == null) {
      return _UserAttachmentChip(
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
          errorBuilder: (_, _, _) => _UserAttachmentChip(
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
            color: ConduitColors.surfaceElevated.withValues(alpha: 0.72),
            borderRadius: BorderRadius.circular(widget.radius),
            border: Border.all(color: widget.borderColor),
          ),
          child: const Center(
            child: SizedBox(
              width: 18,
              height: 18,
              child: CircularProgressIndicator(
                strokeWidth: 1.8,
                color: ConduitColors.cyan,
              ),
            ),
          ),
        ),
      );
    }

    return _UserAttachmentChip(
      attachment: widget.attachment,
      onTap: widget.onTap,
    );
  }
}

class _UserAttachmentChip extends StatelessWidget {
  const _UserAttachmentChip({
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
          color: ConduitColors.surfaceElevated,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: errorBorder
                ? ConduitColors.rose.withValues(alpha: 0.7)
                : ConduitColors.borderStrong,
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
                  ? ConduitColors.emerald
                  : ConduitColors.cyan,
            ),
            const SizedBox(width: 7),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 190),
              child: Text(
                attachment.filename.isNotEmpty ? attachment.filename : '附件',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(
                  fontSize: 12.5,
                  color: ConduitColors.textPrimary,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ),
            const SizedBox(width: 5),
            const Icon(
              Icons.chevron_right_rounded,
              size: 15,
              color: ConduitColors.textMuted,
            ),
          ],
        ),
      ),
    );
  }
}

class _MarkdownBlock extends StatelessWidget {
  const _MarkdownBlock({
    required this.item,
    this.onOpenFileLink,
  });

  final Item item;
  final FileLinkTapCallback? onOpenFileLink;

  Future<void> _copyText(BuildContext context, String text) async {
    await Clipboard.setData(ClipboardData(text: text));
    if (context.mounted) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '已复制');
    }
  }

  @override
  Widget build(BuildContext context) {
    final isStreaming = item.status == ItemStatus.ITEM_STATUS_IN_PROGRESS;
    final content = isStreaming ? '${item.text} ▍' : item.text;

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 2, vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SelectionArea(
            child: MarkdownBody(
              data: content.isEmpty ? '…' : content,
              selectable: false,
              onTapLink: (text, href, title) {
                final target = (href ?? '').trim();
                if (target.isNotEmpty) {
                  onOpenFileLink?.call(target);
                }
              },
              styleSheet: ConduitTheme.markdownStyleSheet(),
              builders: {
                'pre': _CopyableCodeBlockBuilder(
                  onCopy: (code) => _copyText(context, code),
                ),
              },
            ),
          ),
          if (!isStreaming && item.text.trim().isNotEmpty)
            Align(
              alignment: Alignment.centerRight,
              child: InkWell(
                key: Key('copy_markdown_${item.itemId}'),
                onTap: () => _copyText(context, item.text),
                borderRadius: BorderRadius.circular(6),
                child: const Padding(
                  padding: EdgeInsets.symmetric(horizontal: 6, vertical: 3),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(
                        Icons.copy_rounded,
                        size: 13,
                        color: ConduitColors.textMuted,
                      ),
                      SizedBox(width: 4),
                      Text(
                        '复制',
                        style: TextStyle(
                          fontSize: 11,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _CopyableCodeBlockBuilder extends MarkdownElementBuilder {
  _CopyableCodeBlockBuilder({required this.onCopy});

  final Future<void> Function(String code) onCopy;

  @override
  Widget? visitElementAfter(md.Element element, TextStyle? preferredStyle) {
    final rawCode = element.textContent;
    String language = '';
    if (element.children != null && element.children!.isNotEmpty) {
      final first = element.children!.first;
      if (first is md.Element) {
        final cls = first.attributes['class'] ?? '';
        if (cls.startsWith('language-')) {
          language = cls.substring(9);
        }
      }
    }

    return Container(
      width: double.infinity,
      margin: const EdgeInsets.symmetric(vertical: 6),
      decoration: BoxDecoration(
        color: ConduitColors.codeBg,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
            decoration: const BoxDecoration(
              color: ConduitColors.surfaceElevated,
              borderRadius: BorderRadius.vertical(top: Radius.circular(9)),
              border: Border(bottom: BorderSide(color: ConduitColors.border)),
            ),
            child: Row(
              children: [
                Text(
                  language.isNotEmpty ? language : 'code',
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10.5,
                    color: ConduitColors.textMuted,
                  ),
                ),
                const Spacer(),
                InkWell(
                  onTap: () => onCopy(rawCode.trimRight()),
                  borderRadius: BorderRadius.circular(5),
                  child: const Padding(
                    padding: EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(
                          Icons.copy_rounded,
                          size: 12,
                          color: ConduitColors.textSecondary,
                        ),
                        SizedBox(width: 4),
                        Text(
                          '复制代码',
                          style: TextStyle(
                            fontSize: 10.5,
                            color: ConduitColors.textSecondary,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.all(12),
            child: SelectableText(
              rawCode.trimRight(),
              style: ConduitTheme.monoStyle.copyWith(
                fontSize: 12.2,
                color: ConduitColors.textPrimary,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ThinkingBlock extends StatefulWidget {
  const _ThinkingBlock({required this.item});
  final Item item;

  @override
  State<_ThinkingBlock> createState() => _ThinkingBlockState();
}

class _ThinkingBlockState extends State<_ThinkingBlock> {
  bool _expanded = false;

  @override
  Widget build(BuildContext context) {
    final isStreaming = widget.item.status == ItemStatus.ITEM_STATUS_IN_PROGRESS;

    return Container(
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isStreaming
              ? ConduitColors.violet.withValues(alpha: 0.5)
              : ConduitColors.border,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InkWell(
            onTap: () => setState(() => _expanded = !_expanded),
            borderRadius: BorderRadius.circular(10),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
              child: Row(
                children: [
                  Icon(
                    Icons.psychology_alt_outlined,
                    size: 16,
                    color: ConduitColors.violet,
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      isStreaming ? '正在思考...' : '思考过程 (Thinking)',
                      style: const TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.violet,
                      ),
                    ),
                  ),
                  if (isStreaming)
                    const SizedBox(
                      width: 12,
                      height: 12,
                      child: CircularProgressIndicator(
                        strokeWidth: 1.8,
                        color: ConduitColors.violet,
                      ),
                    ),
                  const SizedBox(width: 6),
                  Icon(
                    _expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (_expanded)
            Container(
              width: double.infinity,
              padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
              child: SelectableText(
                widget.item.text.isEmpty ? '（暂无内容）' : widget.item.text,
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 12,
                  color: ConduitColors.textSecondary,
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _ToolCallBlock extends StatefulWidget {
  const _ToolCallBlock({required this.item, this.onFetchBlob});
  final Item item;
  final FetchBlobCallback? onFetchBlob;

  @override
  State<_ToolCallBlock> createState() => _ToolCallBlockState();
}

class _ToolCallBlockState extends State<_ToolCallBlock> {
  bool _expanded = false;
  String? _loadedFullResult;
  bool _loadingBlob = false;

  Future<void> _loadBlob(String blobId) async {
    if (widget.onFetchBlob == null) return;
    setState(() => _loadingBlob = true);
    try {
      final text = await widget.onFetchBlob!(blobId);
      if (mounted) {
        setState(() => _loadedFullResult = text);
      }
    } finally {
      if (mounted) setState(() => _loadingBlob = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final tc = widget.item.toolCall;
    final status = widget.item.status;
    final statusColor = switch (status) {
      ItemStatus.ITEM_STATUS_IN_PROGRESS => ConduitColors.cyan,
      ItemStatus.ITEM_STATUS_COMPLETED => ConduitColors.emerald,
      ItemStatus.ITEM_STATUS_FAILED => ConduitColors.rose,
      _ => ConduitColors.textSecondary,
    };

    return Container(
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InkWell(
            onTap: () => setState(() => _expanded = !_expanded),
            borderRadius: BorderRadius.circular(10),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
              child: Row(
                children: [
                  Icon(Icons.build_circle_outlined, size: 16, color: statusColor),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      tc.toolName.isNotEmpty ? tc.toolName : 'ToolCall',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.textPrimary,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (tc.durationMs > 0)
                    Padding(
                      padding: const EdgeInsets.only(right: 6),
                      child: Text(
                        '${tc.durationMs}ms',
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ),
                  Icon(
                    _expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (_expanded)
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (tc.argsJson.isNotEmpty) ...[
                    const Text(
                      'ARGS',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                    const SizedBox(height: 4),
                    _CodeBox(text: tc.argsJson),
                  ],
                  if ((_loadedFullResult ?? tc.resultPreview).isNotEmpty) ...[
                    const SizedBox(height: 8),
                    const Text(
                      'RESULT',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                    const SizedBox(height: 4),
                    _CodeBox(text: _loadedFullResult ?? tc.resultPreview),
                  ],
                  if (tc.errorMessage.isNotEmpty) ...[
                    const SizedBox(height: 8),
                    Text(
                      tc.errorMessage,
                      style: const TextStyle(
                        color: ConduitColors.rose,
                        fontSize: 12.5,
                      ),
                    ),
                  ],
                  if (tc.truncated &&
                      tc.resultBlobId.isNotEmpty &&
                      _loadedFullResult == null) ...[
                    const SizedBox(height: 8),
                    TextButton.icon(
                      onPressed:
                          _loadingBlob ? null : () => _loadBlob(tc.resultBlobId),
                      icon: const Icon(Icons.download_rounded, size: 15),
                      label: Text(_loadingBlob ? '加载中...' : '加载完整工具输出'),
                    ),
                  ],
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _FileDiffBlock extends StatefulWidget {
  const _FileDiffBlock({
    required this.item,
    this.onFetchBlob,
    this.onOpenFileLink,
  });
  final Item item;
  final FetchBlobCallback? onFetchBlob;
  final FileLinkTapCallback? onOpenFileLink;

  @override
  State<_FileDiffBlock> createState() => _FileDiffBlockState();
}

class _FileDiffBlockState extends State<_FileDiffBlock> {
  bool _expanded = true;
  String? _fullDiff;
  bool _loading = false;

  String _changeBadge(FileChangeType t) {
    switch (t) {
      case FileChangeType.FILE_CHANGE_TYPE_CREATE:
        return 'NEW';
      case FileChangeType.FILE_CHANGE_TYPE_DELETE:
        return 'DEL';
      case FileChangeType.FILE_CHANGE_TYPE_RENAME:
        return 'REN';
      case FileChangeType.FILE_CHANGE_TYPE_MODIFY:
      default:
        return 'MOD';
    }
  }

  @override
  Widget build(BuildContext context) {
    final diff = widget.item.fileDiff;
    final rawDiff = _fullDiff ?? diff.unifiedDiff;
    final lines = rawDiff.isEmpty ? const <String>[] : rawDiff.split('\n');

    return Container(
      decoration: BoxDecoration(
        color: ConduitColors.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InkWell(
            onTap: () => setState(() => _expanded = !_expanded),
            borderRadius: const BorderRadius.vertical(top: Radius.circular(10)),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
              child: Row(
                children: [
                  Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: ConduitColors.accent.withValues(alpha: 0.16),
                      borderRadius: BorderRadius.circular(5),
                    ),
                    child: Text(
                      _changeBadge(diff.changeType),
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.accent,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      diff.filePath.isNotEmpty ? diff.filePath : 'File Diff',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(
                    '+${diff.additions}',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: ConduitColors.diffAddText,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Text(
                    '-${diff.deletions}',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: ConduitColors.diffDelText,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  if (diff.filePath.isNotEmpty && widget.onOpenFileLink != null) ...[
                    const SizedBox(width: 4),
                    InkWell(
                      key: Key('diff_open_file_${widget.item.itemId}'),
                      borderRadius: BorderRadius.circular(6),
                      onTap: () => widget.onOpenFileLink!(diff.filePath),
                      child: const Padding(
                        padding: EdgeInsets.all(3),
                        child: Icon(
                          Icons.open_in_new_rounded,
                          size: 14,
                          color: ConduitColors.cyan,
                        ),
                      ),
                    ),
                  ],
                  const SizedBox(width: 4),
                  Icon(
                    _expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (_expanded && lines.isNotEmpty)
            Container(
              width: double.infinity,
              decoration: const BoxDecoration(
                color: ConduitColors.codeBg,
                borderRadius:
                    BorderRadius.vertical(bottom: Radius.circular(10)),
                border: Border(top: BorderSide(color: ConduitColors.border)),
              ),
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: lines.map((line) {
                    Color bg = Colors.transparent;
                    Color fg = ConduitColors.textSecondary;
                    if (line.startsWith('+++') || line.startsWith('---')) {
                      fg = ConduitColors.textMuted;
                    } else if (line.startsWith('+')) {
                      bg = ConduitColors.diffAddBg;
                      fg = ConduitColors.diffAddText;
                    } else if (line.startsWith('-')) {
                      bg = ConduitColors.diffDelBg;
                      fg = ConduitColors.diffDelText;
                    } else if (line.startsWith('@@')) {
                      bg = ConduitColors.diffHunkBg;
                      fg = ConduitColors.diffHunkText;
                    }
                    return Container(
                      color: bg,
                      padding: const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 1.5,
                      ),
                      child: Text(
                        line.isEmpty ? ' ' : line,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 12,
                          color: fg,
                        ),
                      ),
                    );
                  }).toList(),
                ),
              ),
            ),
          if (_expanded &&
              diff.truncated &&
              diff.fullBlobId.isNotEmpty &&
              _fullDiff == null &&
              widget.onFetchBlob != null)
            Padding(
              padding: const EdgeInsets.all(8),
              child: TextButton.icon(
                onPressed: _loading
                    ? null
                    : () async {
                        setState(() => _loading = true);
                        try {
                          final text =
                              await widget.onFetchBlob!(diff.fullBlobId);
                          if (mounted) setState(() => _fullDiff = text);
                        } finally {
                          if (mounted) setState(() => _loading = false);
                        }
                      },
                icon: const Icon(Icons.unfold_more_rounded, size: 16),
                label: Text(_loading ? '加载完整 Diff...' : '展开完整 Diff'),
              ),
            ),
        ],
      ),
    );
  }
}

class _TerminalBlock extends StatefulWidget {
  const _TerminalBlock({required this.item, this.onFetchBlob});
  final Item item;
  final FetchBlobCallback? onFetchBlob;

  @override
  State<_TerminalBlock> createState() => _TerminalBlockState();
}

class _TerminalBlockState extends State<_TerminalBlock> {
  String? _fullOutput;
  bool _loading = false;

  @override
  Widget build(BuildContext context) {
    final term = widget.item.terminal;
    final output = _fullOutput ??
        (term.chunkText.isNotEmpty ? term.chunkText : widget.item.text);

    return Container(
      decoration: BoxDecoration(
        color: ConduitColors.codeBg,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            decoration: const BoxDecoration(
              color: ConduitColors.surfaceElevated,
              borderRadius: BorderRadius.vertical(top: Radius.circular(9)),
              border: Border(bottom: BorderSide(color: ConduitColors.border)),
            ),
            child: Row(
              children: [
                const Icon(
                  Icons.terminal_rounded,
                  size: 15,
                  color: ConduitColors.emerald,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    term.commandLine.isNotEmpty
                        ? '\$ ${term.commandLine}'
                        : 'Terminal',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
                if (term.hasExitCode())
                  Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: (term.exitCode == 0
                              ? ConduitColors.emerald
                              : ConduitColors.rose)
                          .withValues(alpha: 0.16),
                      borderRadius: BorderRadius.circular(5),
                    ),
                    child: Text(
                      'exit ${term.exitCode}',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        color: term.exitCode == 0
                            ? ConduitColors.emerald
                            : ConduitColors.rose,
                      ),
                    ),
                  ),
              ],
            ),
          ),
          if (output.isNotEmpty)
            SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.all(12),
              child: SelectableText(
                output,
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 12,
                  color: ConduitColors.textPrimary,
                ),
              ),
            ),
          if (term.truncated &&
              term.fullBlobId.isNotEmpty &&
              _fullOutput == null &&
              widget.onFetchBlob != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(8, 0, 8, 8),
              child: TextButton.icon(
                onPressed: _loading
                    ? null
                    : () async {
                        setState(() => _loading = true);
                        try {
                          final text =
                              await widget.onFetchBlob!(term.fullBlobId);
                          if (mounted) setState(() => _fullOutput = text);
                        } finally {
                          if (mounted) setState(() => _loading = false);
                        }
                      },
                icon: const Icon(Icons.download_rounded, size: 15),
                label: Text(_loading ? '加载中...' : '加载完整终端日志'),
              ),
            ),
        ],
      ),
    );
  }
}

class _SubagentBlock extends StatelessWidget {
  const _SubagentBlock({required this.item, this.onOpenSubagent});
  final Item item;
  final SubagentTapCallback? onOpenSubagent;

  @override
  Widget build(BuildContext context) {
    final sub = item.subagent;
    final meta = sessionPhaseIconMeta(sub.childPhase);

    return InkWell(
      onTap: sub.childSessionId.isNotEmpty && onOpenSubagent != null
          ? () => onOpenSubagent!(sub.childSessionId)
          : null,
      borderRadius: BorderRadius.circular(12),
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: ConduitColors.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: ConduitColors.cyan.withValues(alpha: 0.4),
          ),
        ),
        child: Row(
          children: [
            Container(
              width: 34,
              height: 34,
              decoration: BoxDecoration(
                color: ConduitColors.cyan.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(8),
              ),
              child: const Icon(
                Icons.account_tree_outlined,
                color: ConduitColors.cyan,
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
                      style: const TextStyle(
                        fontSize: 12.5,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(width: 6),
            const Icon(
              Icons.chevron_right_rounded,
              color: ConduitColors.textSecondary,
            ),
          ],
        ),
      ),
    );
  }
}

class _ArtifactBlock extends StatelessWidget {
  const _ArtifactBlock({required this.item, this.onOpenFileLink});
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
            color: ConduitColors.surface,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: ConduitColors.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  const Icon(
                    Icons.article_outlined,
                    size: 16,
                    color: ConduitColors.accent,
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
                        color: ConduitColors.textMuted,
                      ),
                    ),
                ],
              ),
              if (art.previewText.isNotEmpty) ...[
                const SizedBox(height: 8),
                _CodeBox(text: art.previewText),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _SystemNoticeBlock extends StatelessWidget {
  const _SystemNoticeBlock({required this.item});
  final Item item;

  @override
  Widget build(BuildContext context) {
    final isErr = item.status == ItemStatus.ITEM_STATUS_FAILED;
    final color = isErr ? ConduitColors.rose : ConduitColors.textSecondary;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
      decoration: BoxDecoration(
        color: isErr
            ? ConduitColors.rose.withValues(alpha: 0.1)
            : ConduitColors.surfaceElevated.withValues(alpha: 0.75),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isErr
              ? ConduitColors.rose.withValues(alpha: 0.38)
              : ConduitColors.border,
        ),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 1.5),
            child: Icon(
              isErr ? Icons.error_outline_rounded : Icons.history_rounded,
              size: 15,
              color: isErr ? ConduitColors.rose : ConduitColors.textMuted,
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              item.text,
              style: TextStyle(
                color: color,
                fontSize: 12.5,
                height: 1.4,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CodeBox extends StatelessWidget {
  const _CodeBox({required this.text});
  final String text;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: ConduitColors.codeBg,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: ConduitColors.border),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: SelectableText(
          text,
          style: ConduitTheme.monoStyle.copyWith(
            fontSize: 12,
            color: ConduitColors.textSecondary,
          ),
        ),
      ),
    );
  }
}

class _AccountSwitchedDivider extends StatelessWidget {
  const _AccountSwitchedDivider({required this.info});

  final AccountSwitchedInfo info;

  @override
  Widget build(BuildContext context) {
    final from = info.fromLabel.isNotEmpty ? info.fromLabel : info.fromAccountId;
    final to = info.toLabel.isNotEmpty ? info.toLabel : info.toAccountId;
    return Container(
      key: const Key('account_switched_divider'),
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: ConduitColors.cyan.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.cyan.withValues(alpha: 0.35)),
      ),
      child: Row(
        children: [
          const Icon(Icons.bolt_rounded, size: 16, color: ConduitColors.cyan),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              '已切换算力账号：$from → $to（已承接上下文）',
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: ConduitColors.cyan,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _RetryNoticeBlock extends StatelessWidget {
  const _RetryNoticeBlock({required this.item});

  final Item item;

  @override
  Widget build(BuildContext context) {
    final info = item.hasRetryInfo() ? item.retryInfo : null;
    final isRetrying = info?.isRetrying == true;
    final isFailed =
        !isRetrying && item.status == ItemStatus.ITEM_STATUS_FAILED;
    final color = isRetrying
        ? ConduitColors.amber
        : (isFailed ? ConduitColors.rose : ConduitColors.emerald);
    final icon = isRetrying
        ? Icons.sync_rounded
        : (isFailed
            ? Icons.error_outline_rounded
            : Icons.check_circle_outline_rounded);

    final String text;
    if (isRetrying) {
      final attempt = info!.retryingAttempt > 0 ? info.retryingAttempt : 1;
      text = info.maxAttempts > 0
          ? '重试中（$attempt/${info.maxAttempts}）...'
          : '重试中（第 $attempt 次）...';
    } else if (isFailed) {
      final count = info != null && info.retryingAttempt > 0
          ? info.retryingAttempt
          : (info?.recoveredAttempts ?? 0);
      text = count > 0
          ? '自动重试失败（共 $count 次）'
          : (item.text.isNotEmpty ? item.text : '自动重试失败');
    } else {
      text = info != null && info.recoveredAttempts > 0
          ? '已自动重试恢复（${info.recoveredAttempts} 次）'
          : (item.text.isNotEmpty ? item.text : '已自动重试恢复');
    }

    return Container(
      key: Key('retry_notice_${item.itemId}'),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Row(
        children: [
          Icon(icon, size: 14, color: color),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              text,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Ghost bubble overlay rendered from L3 [IntentLedger] while a `SubmitInput`
/// command is in-flight or failed (never mutating L2 mirrors optimistically).
/// Shares `_UserMessageContentStack` with `_UserMessageBlock` for zero layout jump.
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
            ? buildUserMessageTextSpans(intent.text, validSlashCommands)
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
                  const Padding(
                    padding: EdgeInsets.only(right: 5),
                    child: SizedBox(
                      width: 11,
                      height: 11,
                      child: CircularProgressIndicator(
                        strokeWidth: 1.6,
                        color: ConduitColors.accent,
                      ),
                    ),
                  )
                else
                  const Padding(
                    padding: EdgeInsets.only(right: 4),
                    child: Icon(
                      Icons.warning_amber_rounded,
                      size: 13,
                      color: ConduitColors.rose,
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
                          ? ConduitColors.rose
                          : ConduitColors.textSecondary,
                    ),
                  ),
                ),
                if (isFailed) ...[
                  const SizedBox(width: 8),
                  InkWell(
                    onTap: onRetry,
                    child: const Text(
                      '重试',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.cyan,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  InkWell(
                    onTap: onRestoreToDraft,
                    child: const Text(
                      '回填',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.textSecondary,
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
