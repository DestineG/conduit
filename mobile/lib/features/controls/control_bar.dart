import '../accounts/account_presentation.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import 'model_picker_sheet.dart';
export 'model_picker_sheet.dart' show showModelPickerSheet;

import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/approval.pbenum.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import 'permission_settings_sheet.dart';
export 'permission_settings_sheet.dart';
export 'slash_command_overlay.dart';

/// Compact schema-driven control bar placed under the session composer and
/// inside the Create Session sheet. Automatically hides `UNSUPPORTED` controls
/// and renders `READ_ONLY` controls with a lock indicator.
class ComposerControlBar extends StatelessWidget {
  const ComposerControlBar({
    super.key,
    required this.catalog,
    required this.isCreateMode,
    this.activeModel,
    this.fallbackModelName = '',
    this.pendingNextTurnModel,
    this.activeSettings = const [],
    this.pendingSettings = const [],
    this.slashMenuOpen = false,
    this.agentId = '',
    this.accounts = const [],
    this.accountId = '',
    this.pendingAccountLabel = '',
    this.canSwitchAccount = false,
    this.onTapAccount,
    this.onModelSelected,
    this.onSettingSelected,
    this.onToggleSlashMenu,
    this.onRefreshCatalog,
  });

  final ControlCatalog? catalog;
  final bool isCreateMode;
  final ModelSelection? activeModel;
  final String fallbackModelName;
  final ModelSelection? pendingNextTurnModel;
  final List<SettingValue> activeSettings;
  final List<SettingValue> pendingSettings;
  final bool slashMenuOpen;
  final String agentId, accountId;
  final List<AccountRow> accounts;
  final String pendingAccountLabel;
  final bool canSwitchAccount;
  final VoidCallback? onTapAccount;
  final Future<void> Function(ModelSelection selection)? onModelSelected;
  final Future<void> Function(SettingValue value, {required bool confirmed})?
  onSettingSelected;
  final VoidCallback? onToggleSlashMenu;
  final Future<ControlCatalog?> Function()? onRefreshCatalog;

  bool _isEditableScope(ControlScope scope) {
    switch (scope) {
      case ControlScope.CONTROL_SCOPE_SESSION_LIVE:
      case ControlScope.CONTROL_SCOPE_NEXT_TURN:
        return true;
      case ControlScope.CONTROL_SCOPE_CREATE_ONLY:
        return isCreateMode;
      default:
        return false;
    }
  }

  String _effectiveModelLabel() {
    if (pendingNextTurnModel != null) {
      return _formatModelSelection(pendingNextTurnModel!);
    }
    if (activeModel != null &&
        (activeModel!.displayLabel.isNotEmpty ||
            activeModel!.modelId.isNotEmpty)) {
      return _formatModelSelection(activeModel!);
    }
    if (fallbackModelName.isNotEmpty) return fallbackModelName;
    if (catalog != null && catalog!.models.isNotEmpty) {
      for (final m in catalog!.models) {
        if (m.isDefault) {
          return m.displayName.isNotEmpty ? m.displayName : m.modelId;
        }
      }
      final first = catalog!.models.first;
      return first.displayName.isNotEmpty ? first.displayName : first.modelId;
    }
    return '';
  }

  static String _formatModelSelection(ModelSelection sel) {
    if (sel.displayLabel.isNotEmpty) return sel.displayLabel;
    if (sel.reasoningEffort.isNotEmpty) {
      return '${sel.modelId} · ${sel.reasoningEffort}';
    }
    return sel.modelId;
  }

  List<SettingDescriptor> _visibleSettings() {
    if (catalog == null) return const [];
    return catalog!.settings
        .where((s) => s.scope != ControlScope.CONTROL_SCOPE_UNSUPPORTED)
        .toList();
  }

  SettingValue? _currentValueFor(SettingDescriptor desc) {
    if (isDesktopPolicy(desc)) {
      final option = selectedSettingOption(desc, [
        ...activeSettings,
        ...pendingSettings,
      ]);
      if (option == null || option.value.isEmpty) return null;
      return SettingValue(
        key: desc.key,
        value: option.value,
        displayLabel: option.label.isEmpty ? option.value : option.label,
        riskLevel: option.riskLevel,
      );
    }
    for (final v in pendingSettings) {
      if (v.key == desc.key) return v;
    }
    for (final v in activeSettings) {
      if (v.key == desc.key) return v;
    }
    if (desc.defaultValue.isNotEmpty) {
      for (final o in desc.options) {
        if (o.value == desc.defaultValue) {
          return SettingValue(
            key: desc.key,
            value: o.value,
            displayLabel: o.label.isNotEmpty ? o.label : o.value,
            riskLevel: o.riskLevel,
          );
        }
      }
      return SettingValue(
        key: desc.key,
        value: desc.defaultValue,
        displayLabel: desc.defaultValue,
      );
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final cat = catalog;
    final modelScope =
        cat?.modelScope ?? ControlScope.CONTROL_SCOPE_UNSPECIFIED;
    final showModel =
        modelScope != ControlScope.CONTROL_SCOPE_UNSUPPORTED &&
        (cat != null && cat.models.isNotEmpty ||
            _effectiveModelLabel().isNotEmpty);
    final modelEditable =
        cat != null && cat.models.isNotEmpty && _isEditableScope(modelScope);
    final modelLabel = _effectiveModelLabel();

    final visibleSettings = _visibleSettings();
    final showPermissions = visibleSettings.isNotEmpty;
    final anySettingEditable = visibleSettings.any(
      (s) => _isEditableScope(s.scope),
    );

    final showAccount = isMultiSlotAgent(agentId, accounts);
    final current = accounts
        .where((a) => a.agentId == agentId && a.accountId == accountId)
        .firstOrNull;
    final accountLabel = current == null
        ? agentDisplayName(agentId)
        : accountEffectiveTitle(
            current,
            sameAgentCount: accounts.where((a) => a.agentId == agentId).length,
          );
    if (!showModel && !showPermissions && !showAccount) {
      return const SizedBox.shrink();
    }

    // Pick primary permission/sandbox label & risk color for compact pill
    String permPillLabel = '权限';
    Color permPillColor = context.palette.textSecondary;
    if (visibleSettings.isNotEmpty) {
      SettingDescriptor primary = visibleSettings.first;
      for (final s in visibleSettings) {
        if (s.category == SettingCategory.SETTING_CATEGORY_PERMISSION) {
          primary = s;
          break;
        }
      }
      final val = _currentValueFor(primary);
      permPillLabel = val != null && val.displayLabel.isNotEmpty
          ? val.displayLabel
          : isDesktopPolicy(primary)
          ? '继承桌面'
          : primary.label;
      if (val != null) {
        switch (val.riskLevel) {
          case RiskLevel.RISK_LEVEL_CRITICAL:
          case RiskLevel.RISK_LEVEL_HIGH:
            permPillColor = context.palette.rose;
          case RiskLevel.RISK_LEVEL_MEDIUM:
            permPillColor = context.palette.amber;
          case RiskLevel.RISK_LEVEL_LOW:
            permPillColor = context.palette.emerald;
          default:
            permPillColor = context.palette.textSecondary;
        }
      }
    }

    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(
          children: [
            if (showAccount) ...[
              _ControlPill(
                key: const Key('control_account_pill'),
                icon: canSwitchAccount
                    ? Icons.swap_horiz_rounded
                    : Icons.person_outline_rounded,
                label: pendingAccountLabel.isNotEmpty
                    ? '下轮切至 $pendingAccountLabel'
                    : accountLabel,
                badgeText: pendingAccountLabel.isNotEmpty ? '待切换' : null,
                accentColor: canSwitchAccount
                    ? context.palette.cyan
                    : context.palette.textMuted,
                muted: !canSwitchAccount,
                onTap: canSwitchAccount ? (onTapAccount ?? () {}) : () {},
              ),
              const SizedBox(width: 6),
            ],
            if (showModel) ...[
              _ControlPill(
                key: const Key('control_model_pill'),
                icon: modelEditable
                    ? Icons.auto_awesome_outlined
                    : Icons.lock_outline_rounded,
                label: modelLabel.isNotEmpty ? modelLabel : '模型',
                badgeText: pendingNextTurnModel != null ? '下轮' : null,
                accentColor: modelEditable
                    ? context.palette.accent
                    : context.palette.textMuted,
                muted: !modelEditable,
                onTap: () async {
                  FocusManager.instance.primaryFocus?.unfocus();
                  final displayQuotas =
                      cat?.quotaWindows
                          .where(
                            (w) =>
                                (w.source ==
                                        QuotaSource
                                            .QUOTA_SOURCE_OFFICIAL_QUOTA &&
                                    (w.hasOfficialQuota || w.disabled)) ||
                                w.source ==
                                    QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
                          )
                          .toList() ??
                      const <QuotaWindow>[];
                  final hasTelemetry =
                      cat != null &&
                      (cat.hasContextUsage() || displayQuotas.isNotEmpty);
                  if (!modelEditable && !hasTelemetry) {
                    final reason = (cat?.modelReadOnlyReason ?? '').isNotEmpty
                        ? cat!.modelReadOnlyReason
                        : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
                              ? '当前适配器仅支持在新建会话时选择模型'
                              : '当前会话的模型设置仅支持只读查看');
                    showConduitSnackBar(ScaffoldMessenger.of(context), reason);
                    return;
                  }
                  final readOnlyReason = cat.modelReadOnlyReason.isNotEmpty
                      ? cat.modelReadOnlyReason
                      : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
                            ? '当前适配器仅支持在新建会话时选择模型'
                            : '当前会话的模型设置仅支持只读查看');
                  final picked = await showModelPickerSheet(
                    context: context,
                    models: cat.models,
                    current: pendingNextTurnModel ?? activeModel,
                    isNextTurn:
                        !isCreateMode &&
                        modelScope == ControlScope.CONTROL_SCOPE_NEXT_TURN,
                    contextUsage: cat.hasContextUsage()
                        ? cat.contextUsage
                        : null,
                    quotaWindows: displayQuotas,
                    readOnly: !modelEditable,
                    readOnlyReason: readOnlyReason,
                    onApply: onModelSelected,
                    onRefreshCatalog: onRefreshCatalog,
                  );
                  FocusManager.instance.primaryFocus?.unfocus();
                  if (picked != null && onModelSelected != null) {
                    await onModelSelected!(picked);
                  }
                },
              ),
              const SizedBox(width: 6),
            ],
            if (showPermissions)
              _ControlPill(
                key: const Key('control_permission_pill'),
                icon: anySettingEditable
                    ? Icons.shield_outlined
                    : Icons.lock_outline_rounded,
                label: permPillLabel,
                accentColor: anySettingEditable
                    ? permPillColor
                    : context.palette.textMuted,
                muted: !anySettingEditable,
                onTap: () async {
                  FocusManager.instance.primaryFocus?.unfocus();
                  await showPermissionSettingsSheet(
                    context: context,
                    settings: visibleSettings,
                    isCreateMode: isCreateMode,
                    currentValues: [...activeSettings, ...pendingSettings],
                    onSelect: onSettingSelected,
                  );
                  FocusManager.instance.primaryFocus?.unfocus();
                },
              ),
          ],
        ),
      ),
    );
  }
}

class _ControlPill extends StatelessWidget {
  const _ControlPill({
    super.key,
    required this.icon,
    required this.label,
    required this.accentColor,
    required this.onTap,
    this.badgeText,
    this.muted = false,
  });

  final IconData icon;
  final String label;
  final Color accentColor;
  final VoidCallback onTap;
  final String? badgeText;
  final bool muted;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
        decoration: BoxDecoration(
          color: context.palette.surfaceElevated,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: muted
                ? context.palette.border
                : accentColor.withValues(alpha: 0.35),
          ),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 13.5, color: accentColor),
            const SizedBox(width: 5),
            Text(
              label,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: muted
                    ? context.palette.textMuted
                    : context.palette.textPrimary,
              ),
            ),
            if (badgeText != null) ...[
              const SizedBox(width: 5),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 1),
                decoration: BoxDecoration(
                  color: context.palette.cyan.withValues(alpha: 0.2),
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  badgeText!,
                  style: TextStyle(
                    fontSize: 9.5,
                    fontWeight: FontWeight.w700,
                    color: context.palette.cyan,
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
