import 'dart:io';

final retired = RegExp(
  r'conduit_?widget|home_?widget|app_?widget|conduit_keepalive\b|'
  r'widget[_.-]?(auth|secret|sync|summary|provider|service|channel|waiter|prefs|desc|refresh)|'
  r'openBatterySettings|buildWidgetPayload|syncNativeWidgetConfig|widget_bg|widget_item_bg',
  caseSensitive: false,
);
final featureImport = RegExp(
  r'''^\s*(?:import|export)\s+[^;]*?['"][^'"]*features/''',
  multiLine: true,
);

void main() {
  for (final root in ['lib', 'test', 'tool', 'android/app/src/main']) {
    for (final file in Directory(
      root,
    ).listSync(recursive: true, followLinks: false).whereType<File>()) {
      final path = file.path.replaceAll('\\', '/');
      if (!RegExp(r'\.(dart|kt|java|xml)$').hasMatch(path)) continue;
      final lines = file.readAsLinesSync();
      final generated = path.startsWith('lib/gen/proto/');
      final cleanup =
          path ==
          'android/app/src/main/kotlin/dev/conduit/conduit_mobile/LegacyCleanup.kt';
      const limit = 700;
      if (!generated && lines.length > limit) {
        fail('$path has ${lines.length} lines (limit $limit)');
      }
      if (root == 'test' || root == 'tool') continue;
      if (path.startsWith('lib/core/') &&
          featureImport.hasMatch(lines.join('\n'))) {
        fail('$path imports features from core');
      }
      if (retired.hasMatch(path)) fail('Retired file $path');
      for (var i = 0; i < lines.length; i++) {
        var line = lines[i];
        if (cleanup) {
          line = line
              .replaceAll('"conduit_widget_prefs"', '')
              .replaceAll('"conduit_keepalive"', '');
        }
        if (generated && path.contains('/event.pb')) {
          line = line.replaceAll(
            RegExp(r'widget_?secret', caseSensitive: false),
            '',
          );
        }
        if (retired.hasMatch(line)) {
          fail('$path:${i + 1} contains a retired API');
        }
      }
    }
  }
  if (exitCode == 0) {
    stdout.writeln('Mobile architecture checks passed (0 size baselines).');
  }
}

void fail(String message) {
  stderr.writeln(message);
  exitCode = 1;
}
