import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../theme/conduit_theme.dart';
import '../accounts/accounts_page.dart';
import '../automations/automations_page.dart';

/// Restrained v3 Settings screen housing Compute Accounts Center, Automations,
/// notification toggle, Android foreground keep-alive guard (default OFF),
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
                            : '管理多账号池、设备码登录与 API Key',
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
                        '任务完成、等待审批、额度受限或出错时推送系统通知',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.notificationsEnabled,
                      onChanged: (val) => prefs.setNotificationsEnabled(val),
                    ),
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
                        '启用 Android 前台服务以在锁屏/后台保持实时连接（默认关闭）',
                        style: TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                      value: prefs.keepAliveEnabled,
                      onChanged: (val) async {
                        await prefs.setKeepAliveEnabled(val);
                        await scope.link.syncKeepAlive(val);
                      },
                    ),
                    if (!kIsWeb &&
                        defaultTargetPlatform == TargetPlatform.android &&
                        prefs.keepAliveEnabled) ...[
                      const Divider(height: 1, indent: 16, endIndent: 16),
                      ListTile(
                        key: const Key('settings_battery_whitelist_tile'),
                        dense: true,
                        leading: const Icon(
                          Icons.battery_saver_rounded,
                          size: 19,
                          color: ConduitColors.amber,
                        ),
                        title: const Text(
                          '配置系统省电白名单（防止锁屏断连）',
                          style: TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w500,
                            color: ConduitColors.textPrimary,
                          ),
                        ),
                        trailing: const Icon(
                          Icons.chevron_right_rounded,
                          size: 18,
                          color: ConduitColors.textMuted,
                        ),
                        onTap: () => scope.openBatterySettings(),
                      ),
                    ],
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
                    '${statusMeta.label} · Conduit v3.1.3',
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
