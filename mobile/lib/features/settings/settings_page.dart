import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_controller.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import '../automations/automations_page.dart';

/// Clean, restrained Settings screen housing notification toggles,
/// session list display options, and host/version summary.
class SettingsPage extends StatelessWidget {
  const SettingsPage({
    super.key,
    required this.controller,
    required this.onOpenPairing,
  });

  final ConduitController controller;
  final VoidCallback onOpenPairing;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final notif = controller.notificationSettings;
        final statusMeta = connectionStatusMeta(controller.connectionStatus);
        final hostLabel = controller.activeHost?.displayName ?? '未配对电脑';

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
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                    ),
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
                        builder: (_) => AutomationsPage(controller: controller),
                      ),
                    );
                  },
                ),
              ),
              const SizedBox(height: 18),
              const _SettingsSectionLabel('通知提醒'),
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
                        final ok = await controller.updateNotificationSettings(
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
                        onChanged: (v) => controller.updateNotificationSettings(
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
                        onChanged: (v) => controller.updateNotificationSettings(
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
                        onChanged: (v) => controller.updateNotificationSettings(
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
                        onChanged: (v) => controller.updateNotificationSettings(
                          notif.copyWith(sound: v),
                        ),
                      ),
                      SwitchListTile(
                        key: const Key('settings_notif_vibrate_switch'),
                        dense: true,
                        title: const Text(
                          '震动反馈',
                          style: TextStyle(fontSize: 13.5),
                        ),
                        value: notif.vibrate,
                        onChanged: (v) => controller.updateNotificationSettings(
                          notif.copyWith(vibrate: v),
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const Padding(
                padding: EdgeInsets.fromLTRB(4, 8, 4, 18),
                child: Text(
                  '局域网直连实时推送；锁屏数分钟后若被系统休眠，通知可能延迟至亮屏恢复。',
                  style: TextStyle(
                    fontSize: 11.5,
                    color: ConduitColors.textMuted,
                    height: 1.4,
                  ),
                ),
              ),

              const _SettingsSectionLabel('列表显示'),
              Card(
                child: Column(
                  children: [
                    SwitchListTile(
                      key: const Key('settings_group_view_switch'),
                      title: const Text(
                        '按项目分组展示',
                        style: TextStyle(fontSize: 14),
                      ),
                      value: controller.groupSessionsView,
                      onChanged: (_) => controller.toggleGroupSessionsView(),
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    SwitchListTile(
                      key: const Key('settings_show_archived_switch'),
                      title: const Text(
                        '显示已归档会话',
                        style: TextStyle(fontSize: 14),
                      ),
                      value: controller.showArchivedSessions,
                      onChanged: (_) => controller.toggleShowArchivedSessions(),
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
                      title: const Text(
                        '当前主机',
                        style: TextStyle(fontSize: 14),
                      ),
                      trailing: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Container(
                            width: 7,
                            height: 7,
                            decoration: BoxDecoration(
                              color: statusMeta.color,
                              shape: BoxShape.circle,
                            ),
                          ),
                          const SizedBox(width: 6),
                          Text(
                            '$hostLabel · ${statusMeta.label}',
                            style: const TextStyle(
                              fontSize: 12.5,
                              color: ConduitColors.textSecondary,
                            ),
                          ),
                          const SizedBox(width: 4),
                          const Icon(
                            Icons.chevron_right_rounded,
                            size: 18,
                            color: ConduitColors.textMuted,
                          ),
                        ],
                      ),
                      onTap: onOpenPairing,
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    ListTile(
                      title: const Text(
                        '版本',
                        style: TextStyle(fontSize: 14),
                      ),
                      trailing: Text(
                        'Conduit v1.0.0 · E2EE',
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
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
  const _SettingsSectionLabel(this.title);
  final String title;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(left: 4, bottom: 8),
      child: Text(
        title,
        style: const TextStyle(
          fontSize: 12.5,
          fontWeight: FontWeight.w600,
          color: ConduitColors.textSecondary,
        ),
      ),
    );
  }
}
