import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../platform/notification_service.dart';

enum NotificationPermissionState {
  granted,
  denied,
  channelsDisabled,
  unknown;

  static NotificationPermissionState parse(String raw) => switch (raw) {
    'granted' || '已授权' => granted,
    'denied' || '未授权' => denied,
    'channels_disabled' || '部分通知渠道已关闭' => channelsDisabled,
    _ => unknown,
  };
}

/// Pure device-local UI & OS preferences (no server business state).
/// Workspace folders default to COLLAPSED on first open (`_expandedWorkspaces`).
class DevicePrefs extends ChangeNotifier {
  DevicePrefs({NotificationService? notificationService})
    : _notificationService = notificationService ?? NotificationService();

  static const String _notificationsKey = 'conduit.pref.notifications.v1';
  static const String _recentActiveExpandedKey =
      'conduit.pref.recent_active_expanded.v1';

  final NotificationService _notificationService;

  static const _agentKey = 'conduit.pref.last_agent_filter.v1';
  String _lastAgentFilter = '';
  String get lastAgentFilter => _lastAgentFilter;
  Future<void> setLastAgentFilter(String agentId) async {
    _lastAgentFilter = agentId;
    _notify();
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString(_agentKey, agentId);
    } catch (_) {
      // The current selection still works without platform storage.
    }
  }

  static const _themeKey = 'conduit.pref.theme_mode.v1';
  ThemeMode _themeMode = ThemeMode.dark;
  ThemeMode get themeMode => _themeMode;

  late final Future<void> themeReady = _loadThemeMode();

  Future<void> _loadThemeMode() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      _themeMode = switch (prefs.getString(_themeKey)) {
        'system' => ThemeMode.system,
        'light' => ThemeMode.light,
        _ => ThemeMode.dark,
      };
      _notify();
    } catch (_) {
      // Keep the current mode when platform storage is unavailable.
    }
  }

  Future<void> setThemeMode(ThemeMode mode) async {
    _themeMode = mode;
    _notify();
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString(_themeKey, mode.name);
    } catch (_) {
      // The selection remains usable for this session.
    }
  }

  static const _keepAliveKey = 'conduit.pref.bg_keepalive.v1';
  bool _keepAlive = false;
  bool get backgroundKeepAliveEnabled => _keepAlive;
  NotificationService get notificationService => _notificationService;
  Future<void> setBackgroundKeepAliveEnabled(bool value) async {
    final prefs = await SharedPreferences.getInstance();
    if (!await prefs.setBool(_keepAliveKey, value)) {
      throw StateError('无法保存后台通知设置');
    }
    _keepAlive = value;
    _notify();
  }

  static const _askedKey = 'conduit.pref.notificationPermissionAsked.v1';
  NotificationPermissionState permissionStatus =
      NotificationPermissionState.unknown;
  bool requestingPermission = false;
  bool permissionRequested = false;

  Future<void> requestNotifications() async {
    if (requestingPermission || _disposed) return;
    requestingPermission = true;
    permissionRequested = true;
    _notify();
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_askedKey, true);
    } catch (_) {
      // The permission dialog is still usable without preferences.
    }
    try {
      if (!_disposed) await _notificationService.requestPermission();
      await refreshPermission();
    } finally {
      requestingPermission = false;
      _notify();
    }
  }

  Future<void> openNotificationSettings() =>
      _notificationService.openNotificationSettings();

  Future<void> refreshPermission() async {
    permissionStatus = NotificationPermissionState.parse(
      await _notificationService.permissionStatus(),
    );
    _notify();
  }

  bool _notificationsEnabled = true;
  bool _recentActiveExpanded = true;
  final Set<String> _expandedWorkspaceIds = {};
  bool _disposed = false;

  bool get notificationsEnabled => _notificationsEnabled;
  bool get recentActiveExpanded => _recentActiveExpanded;

  Future<void> toggleRecentActiveExpanded() async {
    _recentActiveExpanded = !_recentActiveExpanded;
    _notify();
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_recentActiveExpandedKey, _recentActiveExpanded);
    } catch (_) {}
  }

  /// Workspaces default to collapsed on first open!
  bool isWorkspaceExpanded(String workspaceId) =>
      _expandedWorkspaceIds.contains(workspaceId);

  void toggleWorkspaceExpanded(String workspaceId) {
    if (!_expandedWorkspaceIds.remove(workspaceId)) {
      _expandedWorkspaceIds.add(workspaceId);
    }
    _notify();
  }

  void setWorkspaceExpanded(String workspaceId, bool expanded) {
    final changed = expanded
        ? _expandedWorkspaceIds.add(workspaceId)
        : _expandedWorkspaceIds.remove(workspaceId);
    if (changed) _notify();
  }

  Future<void> load() async {
    await themeReady;
    await refreshPermission();
    try {
      final prefs = await SharedPreferences.getInstance();
      _lastAgentFilter = prefs.getString(_agentKey) ?? '';
      _keepAlive = prefs.getBool(_keepAliveKey) ?? false;
      _notificationsEnabled = prefs.getBool(_notificationsKey) ?? true;
      permissionRequested = prefs.getBool(_askedKey) ?? false;
      if (_notificationsEnabled &&
          permissionStatus == NotificationPermissionState.denied &&
          !permissionRequested) {
        unawaited(requestNotifications());
      }
      _recentActiveExpanded = prefs.getBool(_recentActiveExpandedKey) ?? true;
      _notify();
    } catch (_) {
      // Safe fallback in unit tests without platform bindings.
    }
  }

  Future<void> setNotificationsEnabled(bool enabled) async {
    if (_notificationsEnabled == enabled) return;
    _notificationsEnabled = enabled;
    _notify();
    if (enabled && permissionStatus != NotificationPermissionState.granted) {
      unawaited(requestNotifications());
    }
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_notificationsKey, enabled);
    } catch (_) {}
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
