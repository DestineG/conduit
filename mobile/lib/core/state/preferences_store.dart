import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../platform/notification_service.dart';

/// Persisted user preferences: notification toggles, optional Android
/// foreground keep-alive guard, and session list display options.
class PreferencesStore extends ChangeNotifier {
  PreferencesStore({NotificationService? notificationService})
      : _notificationService = notificationService ?? NotificationService();

  static const String _prefGroupViewKey = 'conduit.ui.group_sessions_view.v1';
  static const String _prefCollapsedProjectsKey =
      'conduit.ui.collapsed_projects.v1';
  static const String _prefSectionExpandedKey =
      'conduit.ui.section_expanded.v1';
  static const String _prefNotificationSettingsKey =
      'conduit.ui.notifications.v1';
  static const String _prefKeepAliveKey = 'conduit.ui.keep_alive_enabled.v2';

  final NotificationService _notificationService;

  bool _disposed = false;
  bool _groupSessionsView = true;
  bool _showArchivedSessions = false;
  bool _keepAliveEnabled = false;
  NotificationSettings _notificationSettings = const NotificationSettings();
  final Map<String, bool> _projectExpandedOverrides = {};
  final Map<String, bool> _sectionExpandedOverrides = {};

  NotificationService get notificationService => _notificationService;
  bool get groupSessionsView => _groupSessionsView;
  bool get showArchivedSessions => _showArchivedSessions;
  bool get keepAliveEnabled => _keepAliveEnabled;
  NotificationSettings get notificationSettings => _notificationSettings;

  bool get backgroundSectionExpanded =>
      _sectionExpandedOverrides['background'] ?? false;
  bool get readonlySectionExpanded =>
      _sectionExpandedOverrides['readonly'] ?? false;
  bool get recentSectionExpanded => _sectionExpandedOverrides['recent'] ?? true;

  bool isProjectExpanded(String projectKey, {required bool defaultExpanded}) =>
      _projectExpandedOverrides[projectKey] ?? defaultExpanded;

  Future<void> load() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      _groupSessionsView = prefs.getBool(_prefGroupViewKey) ?? true;
      _keepAliveEnabled = prefs.getBool(_prefKeepAliveKey) ?? false;
      _notificationSettings = NotificationSettings.fromJsonString(
        prefs.getString(_prefNotificationSettingsKey),
      );
      _decodeBoolMap(
        prefs.getString(_prefCollapsedProjectsKey),
        _projectExpandedOverrides,
      );
      _decodeBoolMap(
        prefs.getString(_prefSectionExpandedKey),
        _sectionExpandedOverrides,
      );
      _notify();
    } catch (e) {
      debugPrint('[PreferencesStore] load skipped: $e');
    }
  }

  void _decodeBoolMap(String? raw, Map<String, bool> target) {
    if (raw == null || raw.isEmpty) return;
    final decoded = jsonDecode(raw);
    if (decoded is! Map<String, dynamic>) return;
    target.clear();
    decoded.forEach((k, v) {
      if (v is bool) target[k] = v;
    });
  }

  Future<bool> updateNotificationSettings(NotificationSettings next) async {
    if (next.enabled && !_notificationSettings.enabled) {
      final granted = await _notificationService.requestPermission();
      if (!granted) return false;
    }
    _notificationSettings = next;
    _notify();
    unawaited(_save());
    return true;
  }

  Future<bool> setKeepAliveEnabled(bool enabled) async {
    if (enabled && !_keepAliveEnabled) {
      final granted = await _notificationService.requestPermission();
      if (!granted) return false;
    }
    if (_keepAliveEnabled == enabled) return true;
    _keepAliveEnabled = enabled;
    _notify();
    unawaited(_save());
    return true;
  }

  void setGroupSessionsView(bool grouped) {
    if (_groupSessionsView == grouped) return;
    _groupSessionsView = grouped;
    _notify();
    unawaited(_save());
  }

  void setShowArchivedSessions(bool show) {
    if (_showArchivedSessions == show) return;
    _showArchivedSessions = show;
    _notify();
  }

  void setProjectExpanded(String projectKey, bool expanded) {
    _projectExpandedOverrides[projectKey] = expanded;
    _notify();
    unawaited(_save());
  }

  void setBackgroundSectionExpanded(bool expanded) {
    _sectionExpandedOverrides['background'] = expanded;
    _notify();
    unawaited(_save());
  }

  void setReadonlySectionExpanded(bool expanded) {
    _sectionExpandedOverrides['readonly'] = expanded;
    _notify();
    unawaited(_save());
  }

  void setRecentSectionExpanded(bool expanded) {
    _sectionExpandedOverrides['recent'] = expanded;
    _notify();
    unawaited(_save());
  }

  Future<void> _save() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(_prefGroupViewKey, _groupSessionsView);
      await prefs.setBool(_prefKeepAliveKey, _keepAliveEnabled);
      await prefs.setString(
        _prefCollapsedProjectsKey,
        jsonEncode(_projectExpandedOverrides),
      );
      await prefs.setString(
        _prefSectionExpandedKey,
        jsonEncode(_sectionExpandedOverrides),
      );
      await prefs.setString(
        _prefNotificationSettingsKey,
        jsonEncode(_notificationSettings.toJson()),
      );
    } catch (e) {
      debugPrint('[PreferencesStore] save skipped: $e');
    }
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
