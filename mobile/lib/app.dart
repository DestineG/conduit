import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'core/state/conduit_controller.dart';
import 'features/pairing/pairing_page.dart';
import 'features/session_detail/session_detail_page.dart';
import 'features/sessions/sessions_page.dart';
import 'features/settings/settings_page.dart';
import 'theme/conduit_theme.dart';

/// Root Conduit Mobile application widget.
class ConduitApp extends StatefulWidget {
  const ConduitApp({super.key, this.controller});

  final ConduitController? controller;

  @override
  State<ConduitApp> createState() => _ConduitAppState();
}

class _ConduitAppState extends State<ConduitApp> with WidgetsBindingObserver {
  final GlobalKey<NavigatorState> _navigatorKey = GlobalKey<NavigatorState>();
  late final ConduitController _controller;
  late final bool _ownsController;
  int _tabIndex = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _ownsController = widget.controller == null;
    _controller = widget.controller ?? ConduitController();
    _controller.addListener(_handleControllerChange);
    if (_ownsController) {
      unawaited(_controller.initialize());
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _controller.removeListener(_handleControllerChange);
    if (_ownsController) {
      _controller.dispose();
    }
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      unawaited(_controller.onAppResumed());
    } else if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.inactive ||
        state == AppLifecycleState.hidden) {
      _controller.setAppInForeground(false);
    }
  }

  void _handleControllerChange() {
    if (_controller.pendingDeepLinkUri != null && _tabIndex != 1 && mounted) {
      setState(() => _tabIndex = 1);
    }
    final targetSessionId = _controller.pendingSessionDeepLinkId;
    if (targetSessionId != null && targetSessionId.isNotEmpty && mounted) {
      _controller.consumePendingSessionDeepLink();
      if (_tabIndex != 0) {
        setState(() => _tabIndex = 0);
      }
      if (_controller.foregroundSessionId == targetSessionId) {
        return;
      }
      WidgetsBinding.instance.addPostFrameCallback((_) {
        final nav = _navigatorKey.currentState;
        if (nav == null) return;
        nav.popUntil((route) => route.isFirst);
        nav.push(
          MaterialPageRoute<void>(
            builder: (_) => SessionDetailPage(
              controller: _controller,
              sessionId: targetSessionId,
            ),
          ),
        );
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      navigatorKey: _navigatorKey,
      title: 'Conduit',
      debugShowCheckedModeBanner: false,
      theme: ConduitTheme.dark(),
      home: ListenableBuilder(
        listenable: _controller,
        builder: (context, _) {
          final pendingApprovals = _controller.totalPendingApprovals;
          final statusMeta = connectionStatusMeta(_controller.connectionStatus);

          return Scaffold(
            body: IndexedStack(
              index: _tabIndex,
              children: [
                SessionsPage(
                  controller: _controller,
                  onOpenPairing: () => setState(() => _tabIndex = 1),
                ),
                PairingPage(
                  controller: _controller,
                  onPairedSuccess: () => setState(() => _tabIndex = 0),
                ),
                SettingsPage(
                  controller: _controller,
                  onOpenPairing: () => setState(() => _tabIndex = 1),
                ),
              ],
            ),
            bottomNavigationBar: NavigationBar(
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
            ),
          );
        },
      ),
    );
  }
}
