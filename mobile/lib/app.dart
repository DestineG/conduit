import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'core/conduit_scope.dart';
import 'features/pairing/pairing_page.dart';
import 'features/session_detail/session_detail_page.dart';
import 'features/sessions/sessions_page.dart';
import 'features/settings/settings_page.dart';
import 'theme/conduit_theme.dart';
import 'widgets/conduit_snackbar.dart';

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
  final _lightTheme = ConduitTheme.light();
  final _darkTheme = ConduitTheme.dark();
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
    _scope.directory.addListener(_onSessionDeepLink);
    _scope.link.addListener(_onSessionDeepLink);
    _onSessionDeepLink();
    if (_ownsScope) {
      // Hold the first frame only for the saved theme, independent of network startup.
      final binding = WidgetsBinding.instance;
      binding.deferFirstFrame();
      unawaited(_scope.prefs.themeReady.whenComplete(binding.allowFirstFrame));
      unawaited(_scope.initialize());
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _scope.directory.removeListener(_onSessionDeepLink);
    _scope.link.removeListener(_onSessionDeepLink);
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

  bool _scheduled = false;

  void _onSessionDeepLink() {
    if (_scheduled || _scope.pendingSessionDeepLink.value == null || !mounted) {
      return;
    }
    _scheduled = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _scheduled = false;
      if (!mounted) return;
      final target = _scope.pendingSessionDeepLink.value;
      final nav = _navigatorKey.currentState;
      final host = _scope.link.activeHost?.hostId;
      if (target == null ||
          nav == null ||
          host == null ||
          !_scope.link.isConnected ||
          !_scope.directory.hasSnapshot ||
          _scope.snapshotHost != host) {
        return;
      }
      if (_scope.pendingLinkHost != null && _scope.pendingLinkHost != host) {
        showConduitSnackBar(ScaffoldMessenger.of(nav.context), '该通知属于另一台主机');
      } else if (_scope.directory.sessionById(target) == null) {
        showConduitSnackBar(ScaffoldMessenger.of(nav.context), '此会话已不在当前主机目录中');
      } else {
        if (_tabIndex != 0) setState(() => _tabIndex = 0);
        final settings = sessionRouteSettings(_scope, target);
        var found = false;
        nav.popUntil((route) {
          found = route.settings.name == settings.name;
          return found || route.isFirst;
        });
        if (found) {
          _scope.notifications.setForegroundSessionId(target);
          _scope.expandInputs.value++;
          unawaited(_scope.sessions.attachSession(target));
        } else {
          nav.push(
            MaterialPageRoute<void>(
              settings: settings,
              builder: (_) =>
                  SessionDetailPage(scope: _scope, sessionId: target),
            ),
          );
        }
      }
      _scope.pendingSessionDeepLink.value = null;
      _scope.pendingLinkHost = null;
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  @override
  Widget build(BuildContext context) {
    final home = Scaffold(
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
        builder: (context, _) {
          final pendingActions =
              _scope.directory.totalPendingApprovals +
              _scope.directory.totalPendingInputs;
          final statusMeta = connectionStatusMeta(
            _scope.link.status,
            context.palette,
          );
          return DecoratedBox(
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: context.palette.border)),
            ),
            child: Padding(
              padding: const EdgeInsets.only(top: 1),
              child: NavigationBar(
                height: 62,
                elevation: 0,
                selectedIndex: _tabIndex,
                onDestinationSelected: (idx) => setState(() => _tabIndex = idx),
                destinations: [
                  NavigationDestination(
                    icon: Badge(
                      isLabelVisible: pendingActions > 0,
                      backgroundColor: context.palette.amber,
                      textColor: context.palette.ctaForeground,
                      label: Text('$pendingActions'),
                      child: const Icon(Icons.layers_outlined),
                    ),
                    selectedIcon: Badge(
                      isLabelVisible: pendingActions > 0,
                      backgroundColor: context.palette.amber,
                      textColor: context.palette.ctaForeground,
                      label: Text('$pendingActions'),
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
            ),
          );
        },
      ),
    );
    return ListenableBuilder(
      listenable: _scope.prefs,
      child: home,
      builder: (context, child) => MaterialApp(
        navigatorKey: _navigatorKey,
        title: 'Conduit',
        debugShowCheckedModeBanner: false,
        theme: _lightTheme,
        darkTheme: _darkTheme,
        themeMode: _scope.prefs.themeMode,
        themeAnimationDuration: Duration.zero,
        builder: (context, navigator) => AnnotatedRegion<SystemUiOverlayStyle>(
          value: ConduitTheme.overlay(context.palette),
          child: navigator!,
        ),
        home: child,
      ),
    );
  }
}
