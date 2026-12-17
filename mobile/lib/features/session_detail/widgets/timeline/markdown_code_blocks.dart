import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:markdown/markdown.dart' as md;
import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../../../../widgets/conduit_snackbar.dart';
import '../timeline_widgets.dart';

class MarkdownBlock extends StatelessWidget {
  const MarkdownBlock({super.key, required this.item, this.onOpenFileLink});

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

class CodeBox extends StatelessWidget {
  const CodeBox({super.key, required this.text});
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
