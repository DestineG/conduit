import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_scope.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import '../automations/automations_page.dart';

/// Restrained Settings screen housing Automations entry, notification toggles,
/// optional Android foreground keep-alive guard (default OFF), list display
/// options, and host/version summary.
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
      listenable: Listenable.merge([scope.preferences, scope.connection]),
      builder: (context, _) {
        final prefs = scope.preferences;
        final notif = prefs.notificationSettings;
        final statusMeta = connectionStatusMeta(scope.connection.status);
        final hostLabel = scope.connection.activeHost?.displayName ?? '未配对电脑';

        return Scaffold(
          appBar: AppBar(title: const Text('设置')),
          body: ListView(
            padding: const EdgeInsets.fromLTRB(16, 10, 16, 32),
            children: [
              const _SettingsSectionLabel('自动化与任务'),
              Card(
                child: ListTile(
                  key: const Key('settings_automations_tile'),
                  leading: const Icon(
                    Icons.schedule_rounded,
                    color: ConduitColors.cyan,
                    size: 20,
                  ),
                  title: const Text(
                    '自动化与后台任务',
                    style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600),
                  ),
                  subtitle: const Text(
                    '查看定时任务与后台服务状态，单次立即执行',
                    style: TextStyle(
                      fontSize: 12,
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                  trailing: const Icon(
                    Icons.chevron_right_rounded,
                    color: ConduitColors.textMuted,
                  ),
                  onTap: () {
                    Navigator.of(context).push(
                      MaterialPageRoute<void>(
                        builder: (_) => AutomationsPage(scope: scope),
                      ),
                    );
                  },
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('通知与后台连接'),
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
                      subtitle: const Text(
                        '任务完成、等待审批或出错时推送系统通知',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: notif.enabled,
                      onChanged: (val) async {
                        final ok = await prefs.updateNotificationSettings(
                          notif.copyWith(enabled: val),
                        );
                        if (!ok && context.mounted) {
                          showConduitSnackBar(
                            ScaffoldMessenger.of(context),
                            '未授予通知权限，请在系统设置中开启 Conduit 通知',
                          );
                        }
                      },
                    ),
                    if (notif.enabled) ...[
                      const Divider(height: 1, indent: 16, endIndent: 16),
                      SwitchListTile(
                        key: const Key('settings_notif_complete_switch'),
                        dense: true,
                        title: const Text(
                          '任务完成（运行 → 空闲）',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.onTaskComplete,
                        onChanged: (v) => prefs.updateNotificationSettings(
                          notif.copyWith(onTaskComplete: v),
                        ),
                      ),
                      SwitchListTile(
                        key: const Key('settings_notif_approval_switch'),
                        dense: true,
                        title: const Text(
                          '等待审批（高优先级）',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.onApprovalRequired,
                        onChanged: (v) => prefs.updateNotificationSettings(
                          notif.copyWith(onApprovalRequired: v),
                        ),
                      ),
                      SwitchListTile(
                        key: const Key('settings_notif_error_switch'),
                        dense: true,
                        title: const Text(
                          '运行出错',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.onError,
                        onChanged: (v) => prefs.updateNotificationSettings(
                          notif.copyWith(onError: v),
                        ),
                      ),
                      const Divider(height: 1, indent: 16, endIndent: 16),
                      SwitchListTile(
                        key: const Key('settings_notif_sound_switch'),
                        dense: true,
                        title: const Text(
                          '提示音',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.sound,
                        onChanged: (v) => prefs.updateNotificationSettings(
                          notif.copyWith(sound: v),
                        ),
                      ),
                      SwitchListTile(
                        key: const Key('settings_notif_vibrate_switch'),
                        dense: true,
                        title: const Text(
                          '振动',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.vibrate,
                        onChanged: (v) => prefs.updateNotificationSettings(
                          notif.copyWith(vibrate: v),
                        ),
                      ),
                    ],
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    SwitchListTile(
                      key: const Key('settings_keep_alive_switch'),
                      title: const Text(
                        '后台实时连接守护',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: const Text(
                        '可选：开启后通过常驻通知保活加密连接，锁屏也能秒收审批与完成提醒；关闭则零后台耗电',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.keepAliveEnabled,
                      onChanged: (val) async {
                        final ok = await prefs.setKeepAliveEnabled(val);
                        if (!ok && context.mounted) {
                          showConduitSnackBar(
                            ScaffoldMessenger.of(context),
                            '需要通知权限以启动后台实时连接守护',
                          );
                          return;
                        }
                        await scope.connection.syncKeepAlive(val);
                      },
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('列表显示'),
              Card(
                child: Column(
                  children: [
                    SwitchListTile(
                      key: const Key('settings_group_view_switch'),
                      title: const Text(
                        '按项目分组展示',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: const Text(
                        '将同项目目录的会话自动聚合在一起',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.groupSessionsView,
                      onChanged: prefs.setGroupSessionsView,
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    SwitchListTile(
                      key: const Key('settings_show_archived_switch'),
                      title: const Text(
                        '显示已归档会话',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: const Text(
                        '在会话页查看已归档的历史对话',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.showArchivedSessions,
                      onChanged: (val) {
                        prefs.setShowArchivedSessions(val);
                        scope.sessions.refreshSessions(includeArchived: val);
                      },
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('关于'),
              Card(
                child: Column(
                  children: [
                    ListTile(
                      key: const Key('settings_current_host_tile'),
                      leading: Container(
                        width: 10,
                        height: 10,
                        decoration: BoxDecoration(
                          color: statusMeta.color,
                          shape: BoxShape.circle,
                        ),
                      ),
                      title: Text(
                        hostLabel,
                        style: const TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: Text(
                        statusMeta.label,
                        style: TextStyle(fontSize: 12, color: statusMeta.color),
                      ),
                      trailing: const Icon(
                        Icons.chevron_right_rounded,
                        color: ConduitColors.textMuted,
                      ),
                      onTap: onOpenPairing,
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    const ListTile(
                      dense: true,
                      title: Text(
                        'Conduit v2.0.0',
                        style: TextStyle(
                          fontSize: 13,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      trailing: Text(
                        'E2EE · Proto v2',
                        style: TextStyle(
                          fontSize: 11.5,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ),
                  ],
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
  const _SettingsSectionLabel(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 2, 4, 8),
      child: Text(
        text,
        style: const TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w700,
          color: ConduitColors.textMuted,
          letterSpacing: 0.4,
        ),
      ),
    );
  }
}
