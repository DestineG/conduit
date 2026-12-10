import 'model_picker_sheet.dart';
export 'model_picker_sheet.dart' show showModelPickerSheet;
import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/approval.pbenum.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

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
    this.accountLabel = '',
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
  final String accountLabel;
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
    final modelScope = cat?.modelScope ?? ControlScope.CONTROL_SCOPE_UNSPECIFIED;
    final showModel = modelScope != ControlScope.CONTROL_SCOPE_UNSUPPORTED &&
        (cat != null && cat.models.isNotEmpty ||
            _effectiveModelLabel().isNotEmpty);
    final modelEditable =
        cat != null && cat.models.isNotEmpty && _isEditableScope(modelScope);
    final modelLabel = _effectiveModelLabel();

    final visibleSettings = _visibleSettings();
    final showPermissions = visibleSettings.isNotEmpty;
    final anySettingEditable =
        visibleSettings.any((s) => _isEditableScope(s.scope));

    final showAccount = accountLabel.isNotEmpty || pendingAccountLabel.isNotEmpty;

    if (!showModel && !showPermissions && !showAccount) {
      return const SizedBox.shrink();
    }

    // Pick primary permission/sandbox label & risk color for compact pill
    String permPillLabel = '权限';
    Color permPillColor = ConduitColors.textSecondary;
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
          : primary.label;
      if (val != null) {
        switch (val.riskLevel) {
          case RiskLevel.RISK_LEVEL_CRITICAL:
          case RiskLevel.RISK_LEVEL_HIGH:
            permPillColor = ConduitColors.rose;
          case RiskLevel.RISK_LEVEL_MEDIUM:
            permPillColor = ConduitColors.amber;
          case RiskLevel.RISK_LEVEL_LOW:
            permPillColor = ConduitColors.emerald;
          default:
            permPillColor = ConduitColors.textSecondary;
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
                    ? ConduitColors.cyan
                    : ConduitColors.textMuted,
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
                    ? ConduitColors.accent
                    : ConduitColors.textMuted,
                muted: !modelEditable,
                onTap: () async {
                  FocusManager.instance.primaryFocus?.unfocus();
                  final displayQuotas = cat?.quotaWindows
                          .where(
                            (w) =>
                                (w.source ==
                                        QuotaSource
                                            .QUOTA_SOURCE_OFFICIAL_QUOTA &&
                                    w.hasOfficialQuota) ||
                                w.source ==
                                    QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
                          )
                          .toList() ??
                      const <QuotaWindow>[];
                  final hasTelemetry = cat != null &&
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
                    contextUsage:
                        cat.hasContextUsage() ? cat.contextUsage : null,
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
                accentColor:
                    anySettingEditable ? permPillColor : ConduitColors.textMuted,
                muted: !anySettingEditable,
                onTap: () async {
                  FocusManager.instance.primaryFocus?.unfocus();
                  await showPermissionSettingsSheet(
                    context: context,
                    settings: visibleSettings,
                    isCreateMode: isCreateMode,
                    currentValues: [
                      ...activeSettings,
                      ...pendingSettings,
                    ],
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
          color: ConduitColors.surfaceElevated,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: muted
                ? ConduitColors.border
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
                    ? ConduitColors.textMuted
                    : ConduitColors.textPrimary,
              ),
            ),
            if (badgeText != null) ...[
              const SizedBox(width: 5),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 1),
                decoration: BoxDecoration(
                  color: ConduitColors.cyan.withValues(alpha: 0.2),
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  badgeText!,
                  style: const TextStyle(
                    fontSize: 9.5,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.cyan,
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


/// Opens a schema-driven Permission / Sandbox settings BottomSheet.
/// If a selected option has `requiresConfirmation == true`, closes the sheet
/// cleanly first and then displays a high-risk confirmation dialog.
Future<void> showPermissionSettingsSheet({
  required BuildContext context,
  required List<SettingDescriptor> settings,
  required bool isCreateMode,
  required List<SettingValue> currentValues,
  Future<void> Function(SettingValue value, {required bool confirmed})?
      onSelect,
}) async {
  if (settings.isEmpty) return;
  final messenger = ScaffoldMessenger.of(context);

  String valueOf(SettingDescriptor desc) {
    for (final v in currentValues.reversed) {
      if (v.key == desc.key) return v.value;
    }
    return desc.defaultValue;
  }

  bool isEditable(ControlScope scope) {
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

  final picked = await showModalBottomSheet<
      ({SettingDescriptor? desc, SettingOption? opt, String? readOnlyNotice})>(
    context: context,
    isScrollControlled: true,
    backgroundColor: ConduitColors.surface,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (sheetCtx) {
      return SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 14, 16, 18),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  '权限与运行策略',
                  style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 12),
                for (final desc in settings) ...[
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          desc.label.isNotEmpty ? desc.label : desc.key,
                          style: const TextStyle(
                            fontSize: 13.5,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      if (!isEditable(desc.scope))
                        const Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              Icons.lock_outline_rounded,
                              size: 13,
                              color: ConduitColors.textMuted,
                            ),
                            SizedBox(width: 4),
                            Text(
                              '只读',
                              style: TextStyle(
                                fontSize: 11,
                                color: ConduitColors.textMuted,
                              ),
                            ),
                          ],
                        ),
                    ],
                  ),
                  if (!isEditable(desc.scope) &&
                      desc.readOnlyReason.isNotEmpty) ...[
                    const SizedBox(height: 4),
                    Text(
                      desc.readOnlyReason,
                      style: const TextStyle(
                        fontSize: 11.5,
                        color: ConduitColors.amber,
                      ),
                    ),
                  ] else if (desc.description.isNotEmpty) ...[
                    const SizedBox(height: 3),
                    Text(
                      desc.description,
                      style: const TextStyle(
                        fontSize: 11.5,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ],
                  const SizedBox(height: 8),
                  for (final opt in desc.options) ...[
                    Builder(
                      builder: (_) {
                        final editable = isEditable(desc.scope);
                        final selected = valueOf(desc) == opt.value;
                        final isHighRisk =
                            opt.riskLevel == RiskLevel.RISK_LEVEL_HIGH ||
                                opt.riskLevel == RiskLevel.RISK_LEVEL_CRITICAL;
                        final borderColor = selected
                            ? (isHighRisk
                                ? ConduitColors.rose
                                : ConduitColors.accent)
                            : ConduitColors.border;

                        return Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: InkWell(
                            key: Key('setting_opt_${desc.key}_${opt.value}'),
                            borderRadius: BorderRadius.circular(10),
                            onTap: () {
                              if (!editable) {
                                final reason = desc.readOnlyReason.isNotEmpty
                                    ? desc.readOnlyReason
                                    : '当前策略为只读状态';
                                Navigator.of(sheetCtx).pop((
                                  desc: null,
                                  opt: null,
                                  readOnlyNotice: reason,
                                ));
                                return;
                              }
                              Navigator.of(sheetCtx).pop((
                                desc: desc,
                                opt: opt,
                                readOnlyNotice: null,
                              ));
                            },
                            child: Container(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 12,
                                vertical: 9,
                              ),
                              decoration: BoxDecoration(
                                color: selected
                                    ? borderColor.withValues(alpha: 0.14)
                                    : ConduitColors.surfaceElevated,
                                borderRadius: BorderRadius.circular(10),
                                border: Border.all(color: borderColor),
                              ),
                              child: Row(
                                children: [
                                  Expanded(
                                    child: Column(
                                      crossAxisAlignment:
                                          CrossAxisAlignment.start,
                                      children: [
                                        Row(
                                          children: [
                                            Flexible(
                                              child: Text(
                                                opt.label.isNotEmpty
                                                    ? opt.label
                                                    : opt.value,
                                                style: TextStyle(
                                                  fontWeight: FontWeight.w600,
                                                  fontSize: 13,
                                                  color: isHighRisk
                                                      ? ConduitColors.rose
                                                      : ConduitColors
                                                          .textPrimary,
                                                ),
                                              ),
                                            ),
                                            if (isHighRisk) ...[
                                              const SizedBox(width: 6),
                                              Container(
                                                padding:
                                                    const EdgeInsets.symmetric(
                                                  horizontal: 5,
                                                  vertical: 1,
                                                ),
                                                decoration: BoxDecoration(
                                                  color: ConduitColors.rose
                                                      .withValues(alpha: 0.2),
                                                  borderRadius:
                                                      BorderRadius.circular(4),
                                                ),
                                                child: Text(
                                                  riskLevelMeta(opt.riskLevel)
                                                      .label,
                                                  style: const TextStyle(
                                                    fontSize: 10,
                                                    color: ConduitColors.rose,
                                                    fontWeight: FontWeight.w700,
                                                  ),
                                                ),
                                              ),
                                            ],
                                          ],
                                        ),
                                        if (opt.description.isNotEmpty) ...[
                                          const SizedBox(height: 2),
                                          Text(
                                            opt.description,
                                            style: const TextStyle(
                                              fontSize: 11.5,
                                              color:
                                                  ConduitColors.textSecondary,
                                            ),
                                          ),
                                        ],
                                      ],
                                    ),
                                  ),
                                  if (selected)
                                    Icon(
                                      Icons.check_circle_rounded,
                                      size: 18,
                                      color: isHighRisk
                                          ? ConduitColors.rose
                                          : ConduitColors.accent,
                                    ),
                                ],
                              ),
                            ),
                          ),
                        );
                      },
                    ),
                  ],
                  const SizedBox(height: 8),
                ],
              ],
            ),
          ),
        ),
      );
    },
  );

  if (picked == null) return;
  if (picked.readOnlyNotice != null) {
    showConduitSnackBar(messenger, picked.readOnlyNotice!);
    return;
  }
  final desc = picked.desc;
  final opt = picked.opt;
  if (desc == null || opt == null || onSelect == null) return;

  var confirmed = false;
  if (opt.requiresConfirmation) {
    if (!context.mounted) return;
    final ok = await showDialog<bool>(
      context: context,
      builder: (dialogCtx) => AlertDialog(
        backgroundColor: ConduitColors.surface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(color: ConduitColors.rose.withValues(alpha: 0.55)),
        ),
        title: const Row(
          children: [
            Icon(Icons.warning_amber_rounded, color: ConduitColors.rose),
            SizedBox(width: 8),
            Text('确认高风险权限策略？', style: TextStyle(fontSize: 16)),
          ],
        ),
        content: Text(
          '即将把「${desc.label}」切换为「${opt.label}」。${opt.description.isNotEmpty ? '\n${opt.description}' : ''}',
          style: const TextStyle(
            color: ConduitColors.textSecondary,
            height: 1.45,
            fontSize: 13.5,
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogCtx).pop(false),
            child: const Text('取消'),
          ),
          FilledButton(
            key: const Key('confirm_high_risk_setting_button'),
            style: FilledButton.styleFrom(
              backgroundColor: ConduitColors.rose,
              foregroundColor: Colors.white,
            ),
            onPressed: () => Navigator.of(dialogCtx).pop(true),
            child: const Text('确认切换'),
          ),
        ],
      ),
    );
    if (ok != true) return;
    confirmed = true;
  }

  await onSelect(
    SettingValue(
      key: desc.key,
      value: opt.value,
      displayLabel: opt.label.isNotEmpty ? opt.label : opt.value,
      riskLevel: opt.riskLevel,
    ),
    confirmed: confirmed,
  );
}

/// Floating slash command autocomplete panel rendered above the prompt composer.
class SlashCommandOverlay extends StatelessWidget {
  const SlashCommandOverlay({
    super.key,
    required this.commands,
    required this.query,
    required this.onSelect,
    required this.onDismiss,
  });

  final List<SlashCommand> commands;
  final String query;
  final ValueChanged<SlashCommand> onSelect;
  final VoidCallback onDismiss;

  static String _sourceLabel(SlashCommandSource source) {
    switch (source) {
      case SlashCommandSource.SLASH_COMMAND_SOURCE_WORKSPACE_SKILL:
        return '工作区技能';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_USER_SKILL:
        return '用户技能';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_PLUGIN:
        return '插件命令';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_AGENT_BUILTIN:
        return '内置命令';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN:
        return '网关控制';
      default:
        return '命令';
    }
  }

  /// Filters available slash commands by [query] (normalizing `/` and `／`).
  static List<SlashCommand> filterCommands(
    List<SlashCommand> commands,
    String query,
  ) {
    final cleaned = (query.startsWith('/') || query.startsWith('／'))
        ? query.substring(1)
        : query;
    final lower = cleaned.trim().toLowerCase();
    return commands.where((cmd) {
      if (!cmd.available) return false;
      if (lower.isEmpty) return true;
      return cmd.name.toLowerCase().contains(lower) ||
          cmd.description.toLowerCase().contains(lower);
    }).toList();
  }

  @override
  Widget build(BuildContext context) {
    final filtered = filterCommands(commands, query);

    if (filtered.isEmpty) {
      return const SizedBox.shrink();
    }

    final firstCandidate = filtered.first;

    // Group by source preserving order
    final grouped = <SlashCommandSource, List<SlashCommand>>{};
    for (final cmd in filtered) {
      grouped.putIfAbsent(cmd.source, () => []).add(cmd);
    }

    return Container(
      key: const Key('slash_command_overlay'),
      constraints: const BoxConstraints(maxHeight: 240),
      margin: const EdgeInsets.fromLTRB(12, 0, 12, 6),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
        boxShadow: const [
          BoxShadow(
            color: Colors.black54,
            blurRadius: 12,
            offset: Offset(0, -4),
          ),
        ],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 6, 6, 4),
            child: Row(
              children: [
                const Text(
                  '斜杠命令',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: ConduitColors.textSecondary,
                  ),
                ),
                const Spacer(),
                IconButton(
                  tooltip: '关闭',
                  padding: EdgeInsets.zero,
                  constraints:
                      const BoxConstraints(minWidth: 26, minHeight: 26),
                  iconSize: 16,
                  onPressed: onDismiss,
                  icon: const Icon(
                    Icons.close_rounded,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
          ),
          const Divider(height: 1),
          Flexible(
            child: ListView(
              shrinkWrap: true,
              padding: const EdgeInsets.symmetric(vertical: 4),
              children: [
                for (final entry in grouped.entries) ...[
                  Padding(
                    padding: const EdgeInsets.fromLTRB(12, 6, 12, 3),
                    child: Text(
                      _sourceLabel(entry.key),
                      style: const TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                  ),
                  for (final cmd in entry.value)
                    Builder(
                      builder: (_) {
                        final isFirst = identical(cmd, firstCandidate);
                        return InkWell(
                          key: Key('slash_cmd_${cmd.name}'),
                          onTap: () => onSelect(cmd),
                          child: Container(
                            color: isFirst
                                ? ConduitColors.cyan.withValues(alpha: 0.08)
                                : null,
                            padding: const EdgeInsets.symmetric(
                              horizontal: 12,
                              vertical: 7,
                            ),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.start,
                                    children: [
                                      Row(
                                        children: [
                                          Text(
                                            '/${cmd.name}',
                                            style: ConduitTheme.monoStyle
                                                .copyWith(
                                              fontWeight: FontWeight.w700,
                                              color: ConduitColors.cyan,
                                              fontSize: 12.5,
                                            ),
                                          ),
                                          if (cmd.usageHint.isNotEmpty) ...[
                                            const SizedBox(width: 6),
                                            Flexible(
                                              child: Text(
                                                cmd.usageHint,
                                                style: ConduitTheme.monoStyle
                                                    .copyWith(
                                                  fontSize: 11,
                                                  color:
                                                      ConduitColors.textMuted,
                                                ),
                                                overflow: TextOverflow.ellipsis,
                                              ),
                                            ),
                                          ],
                                        ],
                                      ),
                                      if (cmd.description.isNotEmpty) ...[
                                        const SizedBox(height: 2),
                                        Text(
                                          cmd.description,
                                          maxLines: 1,
                                          overflow: TextOverflow.ellipsis,
                                          style: const TextStyle(
                                            fontSize: 11.5,
                                            color: ConduitColors.textSecondary,
                                          ),
                                        ),
                                      ],
                                    ],
                                  ),
                                ),
                                if (isFirst) ...[
                                  const SizedBox(width: 6),
                                  Text(
                                    '↵',
                                    key: const Key('slash_first_enter_hint'),
                                    style: ConduitTheme.monoStyle.copyWith(
                                      fontSize: 11.5,
                                      color: ConduitColors.textMuted,
                                    ),
                                  ),
                                ],
                                const SizedBox(width: 6),
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 6,
                                    vertical: 2,
                                  ),
                                  decoration: BoxDecoration(
                                    color: (cmd.executionMode ==
                                                SlashCommandExecutionMode
                                                    .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION
                                            ? ConduitColors.amber
                                            : ConduitColors.accent)
                                        .withValues(alpha: 0.14),
                                    borderRadius: BorderRadius.circular(5),
                                  ),
                                  child: Text(
                                    cmd.executionMode ==
                                            SlashCommandExecutionMode
                                                .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION
                                        ? '执行'
                                        : '命令',
                                    style: TextStyle(
                                      fontSize: 10,
                                      fontWeight: FontWeight.w600,
                                      color: cmd.executionMode ==
                                              SlashCommandExecutionMode
                                                  .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION
                                          ? ConduitColors.amber
                                          : ConduitColors.accent,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                          ),
                        );
                      },
                    ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}
