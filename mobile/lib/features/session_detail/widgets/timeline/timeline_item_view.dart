import '../../../../gen/proto/conduit/v3/account.pb.dart';
import '../../../accounts/account_presentation.dart';

import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../timeline_widgets.dart';

class TimelineItemView extends StatelessWidget {
  const TimelineItemView({
    super.key,
    required this.item,
    this.onOpenSubagent,
    this.onFetchBlob,
    this.onRestoreDraft,
    this.onOpenFileLink,
    this.onPreviewImagePath,
    this.onPreviewImageGallery,
    this.onFetchThumbnail,
    this.validSlashCommands = const {},
  });

  final Item item;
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
    switch (item.kind) {
      case ItemKind.ITEM_KIND_USER_MESSAGE:
        return UserMessageBlock(
          item: item,
          validSlashCommands: validSlashCommands,
          onRestoreDraft: onRestoreDraft,
          onOpenFileLink: onOpenFileLink,
          onPreviewImagePath: onPreviewImagePath,
          onPreviewImageGallery: onPreviewImageGallery,
          onFetchThumbnail: onFetchThumbnail,
        );
      case ItemKind.ITEM_KIND_MARKDOWN:
        return MarkdownBlock(item: item, onOpenFileLink: onOpenFileLink);
      case ItemKind.ITEM_KIND_THINKING:
        return ThinkingBlock(item: item);
      case ItemKind.ITEM_KIND_TOOL_CALL:
        return ToolCallBlock(item: item, onFetchBlob: onFetchBlob);
      case ItemKind.ITEM_KIND_FILE_DIFF:
        return FileDiffBlock(
          item: item,
          onFetchBlob: onFetchBlob,
          onOpenFileLink: onOpenFileLink,
        );
      case ItemKind.ITEM_KIND_TERMINAL_OUTPUT:
        return TerminalBlock(item: item, onFetchBlob: onFetchBlob);
      case ItemKind.ITEM_KIND_SUBAGENT_SPAWN:
        return SubagentBlock(item: item, onOpenSubagent: onOpenSubagent);
      case ItemKind.ITEM_KIND_ARTIFACT:
        return ArtifactBlock(item: item, onOpenFileLink: onOpenFileLink);
      case ItemKind.ITEM_KIND_ACCOUNT_SWITCHED:
        return AccountSwitchedDivider(info: item.accountSwitched);
      case ItemKind.ITEM_KIND_RETRY_NOTICE:
        return RetryNoticeBlock(item: item);
      case ItemKind.ITEM_KIND_SYSTEM_NOTICE:
      default:
        return SystemNoticeBlock(item: item);
    }
  }
}

class FileDiffBlock extends StatefulWidget {
  const FileDiffBlock({
    super.key,
    required this.item,
    this.onFetchBlob,
    this.onOpenFileLink,
  });
  final Item item;
  final FetchBlobCallback? onFetchBlob;
  final FileLinkTapCallback? onOpenFileLink;

  @override
  State<FileDiffBlock> createState() => _FileDiffBlockState();
}

class _FileDiffBlockState extends State<FileDiffBlock> {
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
        color: context.palette.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: context.palette.border),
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
                    padding: const EdgeInsets.symmetric(
                      horizontal: 6,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: context.palette.accent.withValues(alpha: 0.16),
                      borderRadius: BorderRadius.circular(5),
                    ),
                    child: Text(
                      _changeBadge(diff.changeType),
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: context.palette.accent,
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
                      color: context.palette.diffAddText,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Text(
                    '-${diff.deletions}',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: context.palette.diffDelText,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  if (diff.filePath.isNotEmpty &&
                      widget.onOpenFileLink != null) ...[
                    const SizedBox(width: 4),
                    InkWell(
                      key: Key('diff_open_file_${widget.item.itemId}'),
                      borderRadius: BorderRadius.circular(6),
                      onTap: () => widget.onOpenFileLink!(diff.filePath),
                      child: Padding(
                        padding: EdgeInsets.all(3),
                        child: Icon(
                          Icons.open_in_new_rounded,
                          size: 14,
                          color: context.palette.cyan,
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
                    color: context.palette.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (_expanded && lines.isNotEmpty)
            Container(
              width: double.infinity,
              decoration: BoxDecoration(
                color: context.palette.codeBg,
                borderRadius: BorderRadius.vertical(
                  bottom: Radius.circular(10),
                ),
                border: Border(top: BorderSide(color: context.palette.border)),
              ),
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: lines.map((line) {
                    Color bg = Colors.transparent;
                    Color fg = context.palette.textSecondary;
                    if (line.startsWith('+++') || line.startsWith('---')) {
                      fg = context.palette.textMuted;
                    } else if (line.startsWith('+')) {
                      bg = context.palette.diffAddBg;
                      fg = context.palette.diffAddText;
                    } else if (line.startsWith('-')) {
                      bg = context.palette.diffDelBg;
                      fg = context.palette.diffDelText;
                    } else if (line.startsWith('@@')) {
                      bg = context.palette.diffHunkBg;
                      fg = context.palette.diffHunkText;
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
                          final text = await widget.onFetchBlob!(
                            diff.fullBlobId,
                          );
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

class SystemNoticeBlock extends StatelessWidget {
  const SystemNoticeBlock({super.key, required this.item});
  final Item item;

  @override
  Widget build(BuildContext context) {
    final isErr = item.status == ItemStatus.ITEM_STATUS_FAILED;
    final color = isErr ? context.palette.rose : context.palette.textSecondary;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
      decoration: BoxDecoration(
        color: isErr
            ? context.palette.rose.withValues(alpha: 0.1)
            : context.palette.surfaceElevated.withValues(alpha: 0.75),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isErr
              ? context.palette.rose.withValues(alpha: 0.38)
              : context.palette.border,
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
              color: isErr ? context.palette.rose : context.palette.textMuted,
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              item.text,
              style: TextStyle(color: color, fontSize: 12.5, height: 1.4),
            ),
          ),
        ],
      ),
    );
  }
}

class AccountSwitchedDivider extends StatelessWidget {
  const AccountSwitchedDivider({super.key, required this.info});

  final AccountSwitchedInfo info;

  @override
  Widget build(BuildContext context) {
    String label(String value) =>
        isPlaceholderAccountLabel(value) ? '本机登录' : value.trim();
    final from = label(info.fromLabel);
    final to = label(info.toLabel);
    final notice = switch (info.mode) {
      AccountSwitchMode.ACCOUNT_SWITCH_MODE_PORT => '已迁移记录，下一轮验证（不兼容时将自动新建线程）',
      AccountSwitchMode.ACCOUNT_SWITCH_MODE_REBIND => '已在新线程继续，可能需要补充背景',
      AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOT => '已热切换配置',
      _ => '已切换配置',
    };
    return Container(
      key: const Key('account_switched_divider'),
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: context.palette.cyan.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: context.palette.cyan.withValues(alpha: 0.35)),
      ),
      child: Row(
        children: [
          Icon(Icons.bolt_rounded, size: 16, color: context.palette.cyan),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              '$from → $to · $notice',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: context.palette.cyan,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class RetryNoticeBlock extends StatelessWidget {
  const RetryNoticeBlock({super.key, required this.item});

  final Item item;

  @override
  Widget build(BuildContext context) {
    final info = item.hasRetryInfo() ? item.retryInfo : null;
    final isRetrying = info?.isRetrying == true;
    final isFailed =
        !isRetrying && item.status == ItemStatus.ITEM_STATUS_FAILED;
    final color = isRetrying
        ? context.palette.amber
        : (isFailed ? context.palette.rose : context.palette.emerald);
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
