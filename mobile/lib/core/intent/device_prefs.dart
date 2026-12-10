import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../platform/notification_service.dart';

/// Pure device-local UI & OS preferences (no server business state).
/// Workspace folders default to COLLAPSED on first open (`_expandedWorkspaces`).
class DevicePrefs extends ChangeNotifier {
  DevicePrefs({NotificationService? notificationService})
      : _notificationService = notificationService ?? NotificationService();

  static const String _notificationsKey = 'conduit.pref.notifications.v1';
  static const String _keepAliveKey = 'conduit.pref.keep_alive.v1';
  static const String _recentActiveExpandedKey =
      'conduit.pref.recent_active_expanded.v1';

  final NotificationService _notificationService;

  bool _notificationsEnabled = true;
  bool _keepAliveEnabled = false;
  bool _recentActiveExpanded = true;
  final Set<String> _expandedWorkspaceIds = {};
  bool _disposed = false;

  bool get notificationsEnabled => _notificationsEnabled;
  bool get keepAliveEnabled => _keepAliveEnabled;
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
    try {
      final prefs = await SharedPreferences.getInstance();
      _notificationsEnabled = prefs.getBool(_notificationsKey) ?? true;
      _keepAliveEnabled = prefs.getBool(_keepAliveKey) ?? false;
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
    if (enabled) {
      await _notificationService.requestPermission();
    }
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_notificationsKey, enabled);
    } catch (_) {}
  }

  Future<void> setKeepAliveEnabled(bool enabled) async {
    if (_keepAliveEnabled == enabled) return;
    _keepAliveEnabled = enabled;
    _notify();
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_keepAliveKey, enabled);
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
