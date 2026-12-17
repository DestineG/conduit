import 'dart:io';

// Remove each ceiling when W2 splits the corresponding file.
const baseline = {
  'lib/core/link/conduit_connection.dart': 759,
  'lib/core/link/link_store.dart': 749,
  'lib/features/accounts/accounts_page.dart': 803,
  'lib/features/controls/control_bar.dart': 946,
  'lib/features/controls/model_picker_sheet.dart': 1414,
  'lib/features/pairing/pairing_page.dart': 828,
  'lib/features/session_detail/widgets/composer_panel.dart': 2488,
  'lib/features/session_detail/widgets/file_preview_page.dart': 767,
  'lib/features/session_detail/widgets/timeline_widgets.dart': 2222,
  'lib/features/sessions/sessions_page.dart': 1199,
  'lib/features/swarm/swarm_panel_page.dart': 1145,
  'lib/features/usage/usage_stats_page.dart': 840,
};

final retired = RegExp(
  r'conduit_?widget|home_?widget|app_?widget|keep[ _-]?alive|foreground_service|'
  r'widget[_.-]?(auth|secret|sync|summary|provider|service|channel|waiter|prefs|desc|refresh)|'
  r'openBatterySettings|foregroundServiceType|buildWidgetPayload|syncNativeWidgetConfig|widget_bg|widget_item_bg',
  caseSensitive: false,
);
final featureImport = RegExp(
  r'''^\s*(?:import|export)\s+[^;]*?['"][^'"]*features/''',
  multiLine: true,
);

void main() {
  for (final root in ['lib', 'android/app/src/main']) {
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
      final limit = baseline[path] ?? 700;
      if (!generated && lines.length > limit) {
        fail('$path has ${lines.length} lines (limit $limit)');
      }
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
    stdout.writeln(
      'Mobile architecture checks passed (${baseline.length} size baselines).',
    );
  }
}

void fail(String message) {
  stderr.writeln(message);
  exitCode = 1;
}
