import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/event.pb.dart';
import 'timeline/timeline_item_view.dart';
export 'timeline/user_message_bubble.dart';
export 'timeline/media_artifact_blocks.dart';
export 'timeline/markdown_code_blocks.dart';
export 'timeline/step_tool_blocks.dart';
export 'timeline/timeline_item_view.dart';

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
    this.onRestoreDraft,
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
    this.validSlashCommands = const {},
  });

  final ValueListenable<Item> itemListenable;
  final SubagentTapCallback? onOpenSubagent;
  final FetchBlobCallback? onFetchBlob;
  final ValueChanged<String>? onRestoreDraft;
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
        onRestoreDraft: onRestoreDraft,
        onOpenFileLink: onOpenFileLink,
        onPreviewImagePath: onPreviewImagePath,
        onPreviewImageGallery: onPreviewImageGallery,
        onFetchThumbnail: onFetchThumbnail,
        validSlashCommands: validSlashCommands,
      ),
    );
  }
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
  }) : item = null,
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
