import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import 'usage_stats_view.dart';

class UsageStatsPage extends StatelessWidget {
  const UsageStatsPage({super.key, required this.scope});
  final ConduitAppScope scope;
  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('历史用量')),
    body: UsageStatsView(scope: scope),
  );
}
