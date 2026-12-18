import 'package:conduit_mobile/features/session_detail/widgets/timeline/markdown_code_blocks.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/event.pb.dart';
import 'package:conduit_mobile/theme/conduit_theme.dart';
import 'package:flutter/services.dart';
import 'package:flutter_math_fork/flutter_math.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

Future<void> showMarkdown(
  WidgetTester tester,
  String text, {
  bool dark = true,
  Size size = const Size(320, 480),
  ValueChanged<String>? open,
  bool streaming = false,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: dark ? ConduitTheme.dark() : ConduitTheme.light(),
      home: Scaffold(
        body: SingleChildScrollView(
          child: MarkdownBlock(
            item: Item(
              text: text,
              status: streaming ? ItemStatus.ITEM_STATUS_IN_PROGRESS : null,
            ),
            onOpenFileLink: open,
          ),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
  expect(tester.takeException(), isNull);
  expect(find.byType(ErrorWidget), findsNothing);
}

void main() {
  testWidgets('CUDA timing arrows are inline math', (tester) async {
    await showMarkdown(
      tester,
      r'516×516: v3_split_seq (10.24 μs) $\rightarrow$ 多流 (8.03 μs) $\rightarrow$ CUDA Graph (7.42 μs)',
    );
    expect(find.byType(Math), findsNWidgets(2));
    expect(
      find.textContaining(r'$\rightarrow$', findRichText: true),
      findsNothing,
    );
  });

  for (final dark in [true, false]) {
    for (final size in [const Size(320, 480), const Size(412, 915)]) {
      testWidgets('display and inline math dark=$dark size=$size', (
        tester,
      ) async {
        final wide = List.filled(45, 'x').join('+');
        await showMarkdown(
          tester,
          r'''$O(N^2)$ and \(a_i + b_i\)

$$\sum_{i=1}^{n} x_i$$

\[\frac{1}{2}\]

\[
a^2+b^2
\]
'''
          '\n\$\$\n$wide\n\$\$\n\ninline \$$wide\$',
          dark: dark,
          size: size,
        );
        final formulas = tester.widgetList<Math>(find.byType(Math));
        expect(formulas.map((m) => m.mathStyle), [
          MathStyle.text,
          MathStyle.text,
          ...List.filled(4, MathStyle.display),
          MathStyle.text,
        ]);
        expect(
          formulas.first.textStyle?.color,
          (dark ? ConduitPalette.dark : ConduitPalette.light).textPrimary,
        );
      });
    }
  }

  testWidgets('currency, shell variables, escapes and code stay literal', (
    tester,
  ) async {
    for (final text in [
      r'Costs $10 to $20',
      r'$10 and $20',
      r'$5.99',
      r'$PATH and $HOME',
      r'$10 to twenty$',
      r'`$\rightarrow$`',
      r'\$5',
    ]) {
      await showMarkdown(tester, text);
      expect(find.byType(Math), findsNothing);
      expect(
        find.textContaining(
          text.replaceAll('`', '').replaceAll(r'\$', r'$'),
          findRichText: true,
        ),
        findsWidgets,
      );
    }
  });

  testWidgets('streaming and invalid commands preserve source', (tester) async {
    for (final text in [
      r'$x + 1',
      r'$$x + 1',
      r'$\notarealcommand{',
      r'$\notarealcommand{$',
    ]) {
      await showMarkdown(tester, text, streaming: true);
      expect(find.textContaining(text, findRichText: true), findsWidgets);
    }
  });

  testWidgets('GFM, file navigation and fenced code copy coexist with math', (
    tester,
  ) async {
    String? href;
    String? copied;
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          copied = call.arguments['text'] as String;
        }
        return null;
      },
    );
    await showMarkdown(tester, r'''[file](file:///tmp/a.dart) $x$

| A | B |
|---|---|
| 1 | 2 |

- [x] ~~done~~

```tex
$\rightarrow$
```''', open: (s) => href = s);
    expect(find.byType(Math), findsOneWidget);
    expect(find.byType(Table), findsWidgets);
    expect(find.byIcon(Icons.check_box), findsOneWidget);
    final done = tester.widget<RichText>(
      find.byWidgetPredicate(
        (w) => w is RichText && w.text.toPlainText().contains('done'),
      ),
    );
    expect(
      done.text
          .getSpanForPosition(const TextPosition(offset: 0))
          ?.style
          ?.decoration,
      TextDecoration.lineThrough,
    );
    await tester.tapOnText(find.textRange.ofSubstring('file'));
    expect(href, 'file:///tmp/a.dart');
    await tester.tap(find.byIcon(Icons.copy_rounded).first);
    await tester.pump();
    expect(copied?.trim(), r'$\rightarrow$');
  });
}
