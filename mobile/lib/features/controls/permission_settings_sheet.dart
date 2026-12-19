import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/approval.pbenum.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

bool isDesktopPolicy(SettingDescriptor desc) =>
    desc.key == 'approval_policy' || desc.key == 'sandbox_mode';

SettingOption? selectedSettingOption(
  SettingDescriptor desc,
  List<SettingValue> values,
) {
  final value =
      values.reversed.where((v) => v.key == desc.key).firstOrNull?.value ??
      desc.defaultValue;
  return desc.options.where((option) => option.value == value).firstOrNull;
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

  final picked =
      await showModalBottomSheet<
        ({SettingDescriptor? desc, SettingOption? opt, String? readOnlyNotice})
      >(
        context: context,
        isScrollControlled: true,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
          side: BorderSide(color: context.palette.borderStrong),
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
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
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
                          if (isDesktopPolicy(desc) &&
                              (selectedSettingOption(
                                    desc,
                                    currentValues,
                                  )?.value.isEmpty ??
                                  true))
                            Text(
                              '继承桌面',
                              style: TextStyle(
                                fontSize: 12,
                                color: sheetCtx.palette.textSecondary,
                              ),
                            ),
                          if (!isEditable(desc.scope))
                            Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Icon(
                                  Icons.lock_outline_rounded,
                                  size: 13,
                                  color: sheetCtx.palette.textMuted,
                                ),
                                SizedBox(width: 4),
                                Text(
                                  '只读',
                                  style: TextStyle(
                                    fontSize: 11,
                                    color: sheetCtx.palette.textMuted,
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
                          style: TextStyle(
                            fontSize: 11.5,
                            color: sheetCtx.palette.amber,
                          ),
                        ),
                      ] else if (desc.description.isNotEmpty) ...[
                        const SizedBox(height: 3),
                        Text(
                          desc.description,
                          style: TextStyle(
                            fontSize: 11.5,
                            color: sheetCtx.palette.textSecondary,
                          ),
                        ),
                      ],
                      const SizedBox(height: 8),
                      for (final opt in desc.options) ...[
                        Builder(
                          builder: (_) {
                            final editable = isEditable(desc.scope);
                            final selected =
                                selectedSettingOption(desc, currentValues) ==
                                opt;
                            final isHighRisk =
                                opt.value.isNotEmpty &&
                                (opt.riskLevel == RiskLevel.RISK_LEVEL_HIGH ||
                                    opt.riskLevel ==
                                        RiskLevel.RISK_LEVEL_CRITICAL);
                            final borderColor = selected
                                ? (isHighRisk
                                      ? sheetCtx.palette.rose
                                      : sheetCtx.palette.accent)
                                : sheetCtx.palette.border;

                            return Padding(
                              padding: const EdgeInsets.only(bottom: 6),
                              child: InkWell(
                                key: Key(
                                  'setting_opt_${desc.key}_${opt.value}',
                                ),
                                borderRadius: BorderRadius.circular(10),
                                onTap: () {
                                  if (!editable) {
                                    final reason =
                                        desc.readOnlyReason.isNotEmpty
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
                                        : sheetCtx.palette.surfaceElevated,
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
                                                    isDesktopPolicy(desc) &&
                                                            opt.value.isEmpty
                                                        ? '继承桌面默认'
                                                        : opt.label.isNotEmpty
                                                        ? opt.label
                                                        : opt.value,
                                                    style: TextStyle(
                                                      fontWeight:
                                                          FontWeight.w600,
                                                      fontSize: 13,
                                                      color: isHighRisk
                                                          ? sheetCtx
                                                                .palette
                                                                .rose
                                                          : sheetCtx
                                                                .palette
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
                                                      color: sheetCtx
                                                          .palette
                                                          .rose
                                                          .withValues(
                                                            alpha: 0.2,
                                                          ),
                                                      borderRadius:
                                                          BorderRadius.circular(
                                                            4,
                                                          ),
                                                    ),
                                                    child: Text(
                                                      riskLevelMeta(
                                                        opt.riskLevel,
                                                        sheetCtx.palette,
                                                      ).label,
                                                      style: TextStyle(
                                                        fontSize: 10,
                                                        color: sheetCtx
                                                            .palette
                                                            .rose,
                                                        fontWeight:
                                                            FontWeight.w700,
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
                                                style: TextStyle(
                                                  fontSize: 11.5,
                                                  color: sheetCtx
                                                      .palette
                                                      .textSecondary,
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
                                              ? sheetCtx.palette.rose
                                              : sheetCtx.palette.accent,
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
        backgroundColor: dialogCtx.palette.surface,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(
            color: dialogCtx.palette.rose.withValues(alpha: 0.55),
          ),
        ),
        title: Row(
          children: [
            Icon(Icons.warning_amber_rounded, color: dialogCtx.palette.rose),
            SizedBox(width: 8),
            Text('确认高风险权限策略？', style: TextStyle(fontSize: 16)),
          ],
        ),
        content: Text(
          '即将把「${desc.label}」切换为「${opt.label}」。${opt.description.isNotEmpty ? '\n${opt.description}' : ''}',
          style: TextStyle(
            color: dialogCtx.palette.textSecondary,
            height: 1.45,
            fontSize: 13.5,
          ),
        ),
        actions: [
          TextButton(
            style: TextButton.styleFrom(
              foregroundColor: dialogCtx.palette.textSecondary,
            ),
            onPressed: () => Navigator.of(dialogCtx).pop(false),
            child: const Text('取消'),
          ),
          FilledButton(
            key: const Key('confirm_high_risk_setting_button'),
            style: FilledButton.styleFrom(
              backgroundColor: dialogCtx.palette.rose,
              foregroundColor: dialogCtx.palette.ctaForeground,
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
