import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:flutter_math_fork/flutter_math.dart';
import 'package:markdown/markdown.dart' as md;
import 'package:material_ui/material_ui.dart';

import '../theme/conduit_theme.dart';

List<md.BlockSyntax> conduitMarkdownBlockSyntaxes() => [_DisplaySyntax()];

List<md.InlineSyntax> conduitMarkdownInlineSyntaxes() => [
  _InlineSyntax(),
  _MathLinkSyntax(),
];

Map<String, MarkdownElementBuilder> conduitMarkdownMathBuilders(
  ConduitPalette palette,
) => {
  'latex-block': _MathBuilder(palette, block: true),
  'latex-inline': _MathBuilder(palette, block: false),
};

class _DisplaySyntax extends md.BlockSyntax {
  static final _fence = RegExp(r'^ {0,3}(```|~~~)');
  @override
  final pattern = RegExp(r'^ {0,3}(\$\$|\\\[)');

  @override
  bool canParse(md.BlockParser parser) => _closingLine(parser) != null;

  int? _closingLine(md.BlockParser parser) {
    if (!pattern.hasMatch(parser.current.content)) return null;
    final first = parser.current.content.trimLeft();
    final close = first.startsWith(r'$$') ? r'$$' : r'\]';
    // Look ahead without consuming a partial equation during streaming.
    for (var i = 0; ; i++) {
      final line = parser.peek(i)?.content;
      if (line == null || line.trim().isEmpty || _fence.hasMatch(line)) {
        return null;
      }
      final end = line.trimRight();
      if (!end.endsWith(close) || (i == 0 && first.trimRight().length < 5)) {
        continue;
      }
      return i;
    }
  }

  @override
  md.Node parse(md.BlockParser parser) {
    final end = _closingLine(parser)!;
    final lines = <String>[];
    for (var i = 0; i <= end; i++) {
      lines.add(parser.current.content);
      parser.advance();
    }
    return md.Element.text('latex-block', lines.join('\n').trim());
  }
}

// Markdown's link recognizer only covers text runs. Carry the parsed link
// through to embedded widgets without replacing the normal anchor builder.
class _MathLinkSyntax extends md.LinkSyntax {
  @override
  md.Node createNode(
    String destination,
    String? title, {
    required List<md.Node> Function() getChildren,
  }) {
    final link = super.createNode(
      destination,
      title,
      getChildren: getChildren,
    ) as md.Element;
    void annotate(md.Element node) {
      if (node.tag == 'latex-inline') {
        node.attributes.addAll(link.attributes);
        node.attributes['label'] = link.textContent;
      } else {
        node.children?.whereType<md.Element>().forEach(annotate);
      }
    }

    annotate(link);
    return link;
  }
}

class _InlineSyntax extends md.InlineSyntax {
  _InlineSyntax()
    : super(
        r'\\\(([^\r\n]+?)\\\)'
        r'|(?<![\\$])\$(?![\s$])((?:\\\$|[^$\r\n`])+?)(?<![\\\s])\$(?![A-Za-z0-9_$])',
      );

  static final _numericProse = RegExp(r'^[0-9].*\s');
  static final _signal = RegExp(r'[\\^_{}=<>+*/-]');

  @override
  bool onMatch(md.InlineParser parser, Match match) {
    final raw = match[0]!;
    final dollar = match[2];
    if (dollar != null &&
        _numericProse.hasMatch(dollar) &&
        !_signal.hasMatch(dollar)) {
      parser.addNode(md.Text(raw));
    } else {
      parser.addNode(md.Element.text('latex-inline', raw));
    }
    return true;
  }
}

class _MathBuilder extends MarkdownElementBuilder {
  _MathBuilder(this.palette, {required this.block});
  final ConduitPalette palette;
  final bool block;

  @override
  bool isBlockElement() => block;

  @override
  Widget visitElementAfterWithContext(
    BuildContext context,
    md.Element element,
    TextStyle? preferredStyle,
    TextStyle? parentStyle,
  ) {
    final raw = element.textContent;
    final width = block || raw.startsWith('\\') ? 2 : 1;
    final tex = raw.substring(width, raw.length - width).trim();
    final style = TextStyle(
      color: palette.textPrimary,
      fontSize: 14.5,
    ).merge(block ? null : parentStyle).merge(preferredStyle);
    final math = Math.tex(
      tex,
      mathStyle: block ? MathStyle.display : MathStyle.text,
      textStyle: style,
      onErrorFallback: (_) => Text(raw, style: style),
    );
    if (!block) {
      Widget child = FittedBox(fit: BoxFit.scaleDown, child: math);
      final href = element.attributes['href'];
      if (href != null && context.widget is MarkdownWidget) {
        final markdown = context.widget as MarkdownWidget;
        child = GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: () => markdown.onTapLink?.call(
            element.attributes['label']!,
            href,
            element.attributes['title'] ?? '',
          ),
          child: child,
        );
      }
      return Text.rich(
        TextSpan(
          children: [
            WidgetSpan(alignment: PlaceholderAlignment.middle, child: child),
          ],
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Center(
        child: SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: math,
        ),
      ),
    );
  }
}
