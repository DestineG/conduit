import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../timeline_widgets.dart';

/// Compact collapsible summary of consecutive completed steps.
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
class ThinkingBlock extends StatefulWidget {
  const ThinkingBlock({super.key, required this.item});
  final Item item;

  @override
  State<ThinkingBlock> createState() => _ThinkingBlockState();
}

class _ThinkingBlockState extends State<ThinkingBlock> {
  bool _expanded = false;

  @override
  Widget build(BuildContext context) {
    final isStreaming =
        widget.item.status == ItemStatus.ITEM_STATUS_IN_PROGRESS;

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

class ToolCallBlock extends StatefulWidget {
  const ToolCallBlock({super.key, required this.item, this.onFetchBlob});
  final Item item;
  final FetchBlobCallback? onFetchBlob;

  @override
  State<ToolCallBlock> createState() => _ToolCallBlockState();
}

class _ToolCallBlockState extends State<ToolCallBlock> {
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
                  Icon(
                    Icons.build_circle_outlined,
                    size: 16,
                    color: statusColor,
                  ),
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
                    CodeBox(text: tc.argsJson),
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
                    CodeBox(text: _loadedFullResult ?? tc.resultPreview),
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
                      onPressed: _loadingBlob
                          ? null
                          : () => _loadBlob(tc.resultBlobId),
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

class TerminalBlock extends StatefulWidget {
  const TerminalBlock({super.key, required this.item, this.onFetchBlob});
  final Item item;
  final FetchBlobCallback? onFetchBlob;

  @override
  State<TerminalBlock> createState() => _TerminalBlockState();
}

class _TerminalBlockState extends State<TerminalBlock> {
  String? _fullOutput;
  bool _loading = false;

  @override
  Widget build(BuildContext context) {
    final term = widget.item.terminal;
    final output =
        _fullOutput ??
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
                    padding: const EdgeInsets.symmetric(
                      horizontal: 6,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color:
                          (term.exitCode == 0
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
                          final text = await widget.onFetchBlob!(
                            term.fullBlobId,
                          );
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
