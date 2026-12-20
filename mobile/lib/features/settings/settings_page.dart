import 'package:material_ui/material_ui.dart';

import '../../core/app_version.dart';
import '../../core/conduit_scope.dart';
import '../../core/intent/device_prefs.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../../widgets/conduit_snackbar.dart';
import '../compute/compute_page.dart';
import '../pairing/access_mode_control.dart';
import '../automations/automations_page.dart';

/// Restrained v3 Settings screen housing Compute Center, Automations,
/// notification toggle,
/// and paired host / version summary.
class SettingsPage extends StatelessWidget {
  const SettingsPage({
    super.key,
    required this.scope,
    required this.onOpenPairing,
  });

  final ConduitAppScope scope;
  final VoidCallback onOpenPairing;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([scope.prefs, scope.link]),
      builder: (context, _) {
        final prefs = scope.prefs;
        final permissionLabel = switch (prefs.permissionStatus) {
          NotificationPermissionState.granted => '已授权',
          NotificationPermissionState.denied => '未授权',
          NotificationPermissionState.channelsDisabled => '部分通知渠道已关闭',
          NotificationPermissionState.unknown => '未知',
        };
        final gateway = scope.link.isConnected
            ? scope.link.activeHostInfo?.gatewayVersion
            : null;
        final statusMeta = connectionStatusMeta(
          scope.link.status,
          context.palette,
        );
        final hostLabel = scope.link.activeHost?.displayName ?? '未配对电脑';

        return Scaffold(
          appBar: AppBar(title: const Text('设置')),
          body: ListView(
            padding: const EdgeInsets.fromLTRB(16, 10, 16, 32),
            children: [
              const _SettingsSectionLabel('外观'),
              ConduitSegmentedControl<ThemeMode>(
                value: prefs.themeMode,
                options: const {
                  ThemeMode.system: '跟随系统',
                  ThemeMode.dark: '深色',
                  ThemeMode.light: '浅色',
                },
                segmentKey: (mode) => Key('theme_mode_${mode.name}'),
                onChanged: prefs.setThemeMode,
              ),
              const SizedBox(height: 16),
              AccessModeControl(scope.link),
              const _SettingsSectionLabel('算力与自动化'),
              Card(
                child: Column(
                  children: [
                    LayoutBuilder(
                      builder: (context, bounds) {
                        final compute = ListTile(
                          key: const Key('settings_compute_tile'),
                          leading: Icon(
                            Icons.speed_outlined,
                            color: context.palette.textSecondary,
                            size: 20,
                          ),
                          title: const Text(
                            '算力与用量',
                            style: TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          subtitle: Text(
                            '实时额度、历史用量与数据来源',
                            style: TextStyle(
                              fontSize: 12,
                              color: context.palette.textSecondary,
                            ),
                          ),
                          trailing: Icon(
                            Icons.chevron_right_rounded,
                            color: context.palette.textMuted,
                          ),
                          onTap: () => Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => ComputePage(scope: scope),
                            ),
                          ),
                        );
                        final sources = ListTile(
                          key: const Key('settings_sources_tile'),
                          leading: const Icon(Icons.storage_outlined),
                          title: const Text('数据来源'),
                          trailing: const Icon(Icons.chevron_right_rounded),
                          onTap: () => Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) =>
                                  ComputePage(scope: scope, initialTab: 2),
                            ),
                          ),
                        );
                        return bounds.maxWidth >= 640
                            ? Row(
                                children: [
                                  Expanded(flex: 3, child: compute),
                                  Expanded(flex: 2, child: sources),
                                ],
                              )
                            : Column(
                                children: [
                                  compute,
                                  const Divider(height: 1),
                                  sources,
                                ],
                              );
                      },
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    ListTile(
                      key: const Key('settings_automations_tile'),
                      leading: Icon(
                        Icons.schedule_rounded,
                        color: context.palette.textSecondary,
                        size: 20,
                      ),
                      title: const Text(
                        '自动化与后台任务',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: Text(
                        '查看定时任务与后台服务状态，单次立即执行',
                        style: TextStyle(
                          fontSize: 12,
                          color: context.palette.textSecondary,
                        ),
                      ),
                      trailing: Icon(
                        Icons.chevron_right_rounded,
                        color: context.palette.textMuted,
                      ),
                      onTap: () => Navigator.of(context).push(
                        MaterialPageRoute<void>(
                          builder: (_) => AutomationsPage(scope: scope),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('通知'),
              Card(
                child: Column(
                  children: [
                    SwitchListTile(
                      key: const Key('settings_notif_master_switch'),
                      title: const Text(
                        '任务状态提醒',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: Text(
                        '任务完成、等待审批或选择 · 系统权限：$permissionLabel',
                        style: TextStyle(
                          fontSize: 12,
                          color: context.palette.textSecondary,
                        ),
                      ),
                      value: prefs.notificationsEnabled,
                      onChanged: (val) => prefs.setNotificationsEnabled(val),
                    ),
                    if (prefs.notificationsEnabled &&
                        prefs.permissionStatus !=
                            NotificationPermissionState.granted)
                      Padding(
                        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            if (prefs.permissionRequested ||
                                prefs.permissionStatus ==
                                    NotificationPermissionState
                                        .channelsDisabled)
                              const Text('如未弹出授权窗口，请在系统设置中打开 Conduit 通知和所需渠道。'),
                            Wrap(
                              spacing: 8,
                              children: [
                                if (prefs.permissionStatus !=
                                    NotificationPermissionState
                                        .channelsDisabled)
                                  TextButton(
                                    onPressed: prefs.requestingPermission
                                        ? null
                                        : prefs.requestNotifications,
                                    child: const Text('授予通知权限'),
                                  ),
                                TextButton(
                                  onPressed: prefs.openNotificationSettings,
                                  child: const Text('打开系统通知设置'),
                                ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    _KeepAliveToggle(prefs),
                  ],
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('主机与版本'),
              Card(
                child: ListTile(
                  leading: Icon(
                    Icons.dns_outlined,
                    color: statusMeta.color,
                    size: 20,
                  ),
                  title: Text(
                    hostLabel,
                    style: const TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  subtitle: Text(
                    '${statusMeta.label} · Conduit v$kAppVersion'
                    '${gateway == null || gateway.isEmpty ? '' : ' · 网关 $gateway'}',
                    style: TextStyle(
                      fontSize: 12,
                      color: context.palette.textSecondary,
                    ),
                  ),
                  trailing: Icon(
                    Icons.chevron_right_rounded,
                    color: context.palette.textMuted,
                  ),
                  onTap: onOpenPairing,
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

class _SettingsSectionLabel extends StatelessWidget {
  const _SettingsSectionLabel(this.title);

  final String title;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(left: 4, bottom: 8),
      child: Text(
        title,
        style: TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w700,
          color: context.palette.textMuted,
        ),
      ),
    );
  }
}

class _KeepAliveToggle extends StatefulWidget {
  const _KeepAliveToggle(this.preferences);
  final DevicePrefs preferences;
  @override
  State<_KeepAliveToggle> createState() => _KeepAliveToggleState();
}

class _KeepAliveToggleState extends State<_KeepAliveToggle> {
  bool busy = false;
  Future<void> toggle(bool enabled) async {
    final prefs = widget.preferences;
    final service = prefs.notificationService;
    setState(() => busy = true);
    try {
      if (!await service.setBackgroundKeepAlive(enabled)) {
        throw StateError('系统未允许后台服务');
      }
      try {
        await prefs.setBackgroundKeepAliveEnabled(enabled);
      } catch (_) {
        await service.setBackgroundKeepAlive(!enabled);
        rethrow;
      }
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '保活设置失败 · $e');
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => Column(
    children: [
      const Divider(height: 1, indent: 16, endIndent: 16),
      SwitchListTile(
        title: const Text('后台实时通知保活', style: TextStyle(fontSize: 14)),
        subtitle: Text(
          '开启后切后台或锁屏也能实时收到完成与审批通知，状态栏会显示可折叠静音保活条',
          style: TextStyle(fontSize: 12, color: context.palette.textSecondary),
        ),
        value: widget.preferences.backgroundKeepAliveEnabled,
        onChanged: busy ? null : toggle,
      ),
      if (widget.preferences.backgroundKeepAliveEnabled)
        ListTile(
          dense: true,
          title: const Text('关闭电池优化（推荐）'),
          trailing: const Icon(Icons.open_in_new, size: 16),
          onTap: () async {
            final ok = await widget.preferences.notificationService
                .openBatteryOptimizationSettings();
            if (!ok && context.mounted) {
              showConduitSnackBar(ScaffoldMessenger.of(context), '无法打开系统设置');
            }
          },
        ),
    ],
  );
}
