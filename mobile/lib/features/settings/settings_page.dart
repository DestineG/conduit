import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../theme/conduit_theme.dart';
import '../accounts/accounts_page.dart';
import '../automations/automations_page.dart';

/// Restrained v3 Settings screen housing Compute Accounts Center, Automations,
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
      listenable: Listenable.merge([scope.prefs, scope.link, scope.accounts]),
      builder: (context, _) {
        final prefs = scope.prefs;
        final statusMeta = connectionStatusMeta(scope.link.status);
        final hostLabel = scope.link.activeHost?.displayName ?? '未配对电脑';
        final accountCount = scope.accounts.allAccounts.length;

        return Scaffold(
          appBar: AppBar(title: const Text('设置')),
          body: ListView(
            padding: const EdgeInsets.fromLTRB(16, 10, 16, 32),
            children: [
              const _SettingsSectionLabel('算力与自动化'),
              Card(
                child: Column(
                  children: [
                    ListTile(
                      key: const Key('settings_accounts_tile'),
                      leading: const Icon(
                        Icons.manage_accounts_outlined,
                        color: ConduitColors.accent,
                        size: 20,
                      ),
                      title: const Text(
                        '算力账号中心',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      subtitle: Text(
                        accountCount > 0
                            ? '已配置 $accountCount 个账号 · 查看 5h/7d 余量与默认号'
                            : '请在电脑端添加或登录账号',
                        style: const TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      trailing: const Icon(
                        Icons.chevron_right_rounded,
                        color: ConduitColors.textMuted,
                      ),
                      onTap: () => Navigator.of(context).push(
                        MaterialPageRoute<void>(
                          builder: (_) => AccountsPage(scope: scope),
                        ),
                      ),
                    ),
                    const Divider(height: 1, indent: 16, endIndent: 16),
                    ListTile(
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
                        '任务完成、等待审批或选择 · 系统权限：${prefs.permissionStatus}',
                        style: const TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.notificationsEnabled,
                      onChanged: (val) => prefs.setNotificationsEnabled(val),
                    ),
                    if (prefs.notificationsEnabled &&
                        prefs.permissionStatus != '已授权')
                      Padding(
                        padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            if (prefs.permissionRequested ||
                                prefs.permissionStatus == '部分通知渠道已关闭')
                              const Text('如未弹出授权窗口，请在系统设置中打开 Conduit 通知和所需渠道。'),
                            Wrap(
                              spacing: 8,
                              children: [
                                if (prefs.permissionStatus != '部分通知渠道已关闭')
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
                    '${statusMeta.label} · Conduit v3.2.0',
                    style: const TextStyle(
                      fontSize: 12,
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                  trailing: const Icon(
                    Icons.chevron_right_rounded,
                    color: ConduitColors.textMuted,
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
        style: const TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w700,
          color: ConduitColors.textMuted,
        ),
      ),
    );
  }
}
