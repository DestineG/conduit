import '../../../../widgets/conduit_snackbar.dart';

import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../../theme/conduit_theme.dart';

typedef InputReply = Future<void> Function(String requestId, String text);

class PendingInputPanel extends StatefulWidget {
  const PendingInputPanel({
    super.key,
    required this.inputs,
    required this.pendingCount,
    required this.onReply,
    this.expandSignal = 0,
    this.readOnly = false,
  });

  final List<PendingInput> inputs;
  final int pendingCount;
  final InputReply onReply;
  final int expandSignal;
  final bool readOnly;

  @override
  State<PendingInputPanel> createState() => _PendingInputPanelState();
}

class _PendingInputPanelState extends State<PendingInputPanel> {
  bool _expanded = true;
  final _scroll = ScrollController();

  @override
  void didUpdateWidget(PendingInputPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    final previous = oldWidget.inputs.map((i) => i.requestId).toSet();
    if (widget.expandSignal != oldWidget.expandSignal ||
        widget.inputs.any((i) => !previous.contains(i.requestId))) {
      _expanded = true;
      if (_scroll.hasClients) _scroll.jumpTo(0);
    }
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final inputs = widget.inputs.toList()
      ..sort((a, b) {
        final order = a.createdAtMs.compareTo(b.createdAtMs);
        return order != 0 ? order : a.requestId.compareTo(b.requestId);
      });
    if (inputs.isEmpty && widget.pendingCount == 0) {
      return const SizedBox.shrink();
    }
    final media = MediaQuery.of(context);
    final available =
        (media.size.height - media.viewInsets.bottom - media.padding.vertical)
            .clamp(0.0, media.size.height);
    return ConstrainedBox(
      constraints: BoxConstraints(maxHeight: available * .45),
      child: Material(
        color: ConduitColors.surfaceElevated,
        child: SingleChildScrollView(
          controller: _scroll,
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (inputs.isEmpty)
                const Text(
                  '检测到等待选择，请查看电脑端（或升级桌面网关）',
                  style: TextStyle(color: ConduitColors.amber),
                )
              else ...[
                InkWell(
                  key: const Key('pending_input_toggle'),
                  onTap: () => setState(() => _expanded = !_expanded),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 6),
                    child: Row(
                      children: [
                        Expanded(
                          child: Text(
                            '等待选择 · ${inputs.length}',
                            style: const TextStyle(
                              color: ConduitColors.amber,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                        Icon(_expanded ? Icons.expand_less : Icons.expand_more),
                      ],
                    ),
                  ),
                ),
                Offstage(
                  offstage: !_expanded,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final input in inputs)
                        _RequestCard(
                          key: ValueKey(input.requestId),
                          input: input,
                          readOnly: widget.readOnly,
                          onReply: widget.onReply,
                        ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _RequestCard extends StatefulWidget {
  final bool readOnly;
  const _RequestCard({
    required this.readOnly,
    super.key,
    required this.input,
    required this.onReply,
  });
  final PendingInput input;
  final InputReply onReply;

  @override
  State<_RequestCard> createState() => _RequestCardState();
}

class _RequestCardState extends State<_RequestCard> {
  final _draft = TextEditingController();
  bool _sending = false;
  bool _sent = false;

  @override
  void dispose() {
    _draft.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final text = _draft.text.trim();
    if (_sending || _sent || text.isEmpty) return;
    setState(() => _sending = true);
    try {
      await widget.onReply(widget.input.requestId, text);
      if (mounted) setState(() => _sent = true);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '回复失败，请重试 · $e');
      }
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final input = widget.input;
    final canReply =
        !widget.readOnly &&
        input.replyMode == InputReplyMode.INPUT_REPLY_MODE_TEXT &&
        input.requestId.isNotEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Divider(),
        Text(
          input.title.isEmpty ? '需要你的选择' : input.title,
          style: const TextStyle(fontWeight: FontWeight.bold),
        ),
        if (input.summary.isNotEmpty) Text(input.summary),
        if (!canReply)
          Container(
            margin: const EdgeInsets.symmetric(vertical: 6),
            padding: const EdgeInsets.all(8),
            color: ConduitColors.amber.withValues(alpha: .12),
            child: Text(
              input.desktopHint.trim().isEmpty
                  ? '请在电脑端完成选择，确认后这里会自动同步'
                  : input.desktopHint,
              style: const TextStyle(color: ConduitColors.amber),
            ),
          ),
        if (input.incomplete)
          const Text(
            '部分选项内容被截断，请在桌面端查看完整内容',
            style: TextStyle(color: ConduitColors.amber),
          ),
        for (final (index, q) in input.questions.indexed) ...[
          const SizedBox(height: 8),
          Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: 8,
            children: [
              DecoratedBox(
                decoration: BoxDecoration(
                  color: ConduitColors.cyan.withValues(alpha: .12),
                  borderRadius: BorderRadius.circular(6),
                ),
                child: Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 6),
                  child: Text(
                    q.multiSelect ? '多选' : '单选',
                    style: const TextStyle(color: ConduitColors.cyan),
                  ),
                ),
              ),
              Text('第 ${index + 1} 题 · ${q.prompt}'),
            ],
          ),
          for (final (i, option) in q.options.indexed) ...[
            const SizedBox(height: 6),
            Text(
              '${i + 1}. ${option.label}',
              style: TextStyle(
                color: option.label.contains('(Recommended)')
                    ? ConduitColors.cyan
                    : ConduitColors.textPrimary,
                fontWeight: FontWeight.w600,
              ),
            ),
            if (option.description.isNotEmpty)
              Text(
                option.description,
                style: const TextStyle(color: ConduitColors.textSecondary),
              ),
          ],
        ],
        if (canReply) ...[
          TextField(
            controller: _draft,
            enabled: !_sending && !_sent,
            maxLines: null,
            decoration: const InputDecoration(hintText: '输入回复'),
          ),
          FilledButton(
            onPressed: _sending || _sent ? null : _submit,
            child: Text(
              _sent
                  ? '已提交，等待同步'
                  : _sending
                  ? '提交中…'
                  : '提交回复',
            ),
          ),
        ],
        const SizedBox(height: 8),
      ],
    );
  }
}
