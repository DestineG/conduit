import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'core/conduit_scope.dart';
import 'features/pairing/pairing_page.dart';
import 'features/session_detail/session_detail_page.dart';
import 'features/sessions/sessions_page.dart';
import 'features/settings/settings_page.dart';
import 'theme/conduit_theme.dart';

/// Root Conduit Mobile v3 application widget.
/// Isolates `NavigationBar` badge updates inside a narrow `ListenableBuilder`
/// so high-frequency streaming events never rebuild the root `IndexedStack`.
class ConduitApp extends StatefulWidget {
  const ConduitApp({super.key, this.scope});

  final ConduitAppScope? scope;

  @override
  State<ConduitApp> createState() => _ConduitAppState();
}

class _ConduitAppState extends State<ConduitApp> with WidgetsBindingObserver {
  final GlobalKey<NavigatorState> _navigatorKey = GlobalKey<NavigatorState>();
  late final ConduitAppScope _scope;
  late final bool _ownsScope;
  int _tabIndex = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _ownsScope = widget.scope == null;
    _scope = widget.scope ?? ConduitAppScope();
    _scope.pendingPairUri.addListener(_onPairDeepLink);
    _scope.pendingSessionDeepLink.addListener(_onSessionDeepLink);
    if (_ownsScope) {
      unawaited(_scope.initialize());
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _scope.pendingPairUri.removeListener(_onPairDeepLink);
    _scope.pendingSessionDeepLink.removeListener(_onSessionDeepLink);
    if (_ownsScope) {
      _scope.dispose();
    }
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      _scope.onAppLifecycleChanged(true);
    } else if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.inactive) {
      _scope.onAppLifecycleChanged(false);
    }
  }

  void _onPairDeepLink() {
    if (_scope.pendingPairUri.value != null && _tabIndex != 1 && mounted) {
      setState(() => _tabIndex = 1);
    }
  }

  void _onSessionDeepLink() {
    final targetId = _scope.pendingSessionDeepLink.value;
    if (targetId == null || targetId.isEmpty || !mounted) return;
    _scope.pendingSessionDeepLink.value = null;
    if (_tabIndex != 0) setState(() => _tabIndex = 0);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final nav = _navigatorKey.currentState;
      if (nav == null) return;
      nav.popUntil((route) => route.isFirst);
      nav.push(
        MaterialPageRoute<void>(
          builder: (_) => SessionDetailPage(
            scope: _scope,
            sessionId: targetId,
          ),
        ),
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      navigatorKey: _navigatorKey,
      title: 'Conduit',
      debugShowCheckedModeBanner: false,
      theme: ConduitTheme.dark(),
      home: Scaffold(
        body: IndexedStack(
          index: _tabIndex,
          children: [
            SessionsPage(
              scope: _scope,
              onOpenPairing: () => setState(() => _tabIndex = 1),
            ),
            PairingPage(
              scope: _scope,
              onPairedSuccess: () => setState(() => _tabIndex = 0),
            ),
            SettingsPage(
              scope: _scope,
              onOpenPairing: () => setState(() => _tabIndex = 1),
            ),
          ],
        ),
        bottomNavigationBar: ListenableBuilder(
          listenable: Listenable.merge([_scope.directory, _scope.link]),
          builder: (_, _) {
            final pendingApprovals = _scope.directory.totalPendingApprovals;
            final statusMeta = connectionStatusMeta(_scope.link.status);
            return NavigationBar(
              selectedIndex: _tabIndex,
              onDestinationSelected: (idx) => setState(() => _tabIndex = idx),
              destinations: [
                NavigationDestination(
                  icon: Badge(
                    isLabelVisible: pendingApprovals > 0,
                    backgroundColor: ConduitColors.amber,
                    textColor: Colors.black,
                    label: Text('$pendingApprovals'),
                    child: const Icon(Icons.layers_outlined),
                  ),
                  selectedIcon: Badge(
                    isLabelVisible: pendingApprovals > 0,
                    backgroundColor: ConduitColors.amber,
                    textColor: Colors.black,
                    label: Text('$pendingApprovals'),
                    child: const Icon(Icons.layers_rounded),
                  ),
                  label: '会话',
                ),
                NavigationDestination(
                  icon: Badge(
                    smallSize: 8,
                    backgroundColor: statusMeta.color,
                    child: const Icon(Icons.dns_outlined),
                  ),
                  selectedIcon: Badge(
                    smallSize: 8,
                    backgroundColor: statusMeta.color,
                    child: const Icon(Icons.dns_rounded),
                  ),
                  label: '连接',
                ),
                const NavigationDestination(
                  icon: Icon(Icons.settings_outlined),
                  selectedIcon: Icon(Icons.settings_rounded),
                  label: '设置',
                ),
              ],
            );
          },
        ),
      ),
    );
  }
}
