import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../compute/compute_page.dart';

class UsageStatsPage extends StatelessWidget {
  const UsageStatsPage({super.key, required this.scope});
  final ConduitAppScope scope;
  @override
  Widget build(BuildContext context) =>
      ComputePage(scope: scope, initialTab: 1);
}
