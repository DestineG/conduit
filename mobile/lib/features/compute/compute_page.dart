import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../usage/usage_stats_view.dart';
import 'agent_quota_tab.dart';
import 'sources_tab.dart';

class ComputePage extends StatefulWidget {
  const ComputePage({
    super.key,
    required this.scope,
    this.initialTab = 0,
    this.initialAgent = '',
  });
  final ConduitAppScope scope;
  final int initialTab;
  final String initialAgent;
  @override
  State<ComputePage> createState() => _ComputePageState();
}

class _ComputePageState extends State<ComputePage>
    with SingleTickerProviderStateMixin {
  late final tabs = TabController(
    length: 3,
    vsync: this,
    initialIndex: widget.initialTab,
  );
  late String usage = widget.initialAgent, sources = widget.initialAgent;
  int selection = 0, sourceSelection = 0;
  late final visited = {widget.initialTab};
  @override
  void initState() {
    super.initState();
    tabs.addListener(_changed);
  }

  void _changed() {
    visited.add(tabs.index);
    setState(() {});
  }

  void open(int index, String id) {
    setState(() {
      if (index == 1) {
        usage = id;
        selection++;
      } else {
        sources = id;
        sourceSelection++;
      }
      visited.add(index);
      tabs.animateTo(index);
    });
  }

  @override
  void dispose() {
    tabs.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scope = widget.scope;
    return Scaffold(
      appBar: AppBar(
        title: const Text('算力与用量'),
        bottom: TabBar(
          controller: tabs,
          isScrollable: true,
          tabAlignment: TabAlignment.center,
          tabs: const [
            Tab(text: '实时额度'),
            Tab(text: '历史用量'),
            Tab(text: '数据来源'),
          ],
        ),
      ),
      body: ListenableBuilder(
        listenable: scope.link,
        builder: (context, _) => IndexedStack(
          index: tabs.index,
          key: ValueKey(scope.link.activeHost?.hostId),
          children: [
            AgentQuotaTab(scope: scope, onOpen: open),
            if (visited.contains(1))
              UsageStatsView(
                key: ValueKey(selection),
                scope: scope,
                initialAgentFilter: usage,
                visible: tabs.index == 1,
                onSources: (id) => open(2, id),
              )
            else
              const SizedBox(),
            if (visited.contains(2))
              SourcesTab(
                scope: scope,
                initialAgent: sources,
                selection: sourceSelection,
                visible: tabs.index == 2,
              )
            else
              const SizedBox(),
          ],
        ),
      ),
    );
  }
}
