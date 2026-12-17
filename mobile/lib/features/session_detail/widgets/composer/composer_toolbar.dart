import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/account.pb.dart';
import '../../../../gen/proto/conduit/v3/approval.pbenum.dart';
import '../../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../../../../widgets/conduit_snackbar.dart';
import '../../../accounts/account_switch_sheet.dart';
import '../../../controls/control_bar.dart';
import '../composer_panel.dart';
import 'composer_editor_draft.dart';
import 'attachment_strip_controller.dart';
import 'submit_queue_actions.dart';

mixin ComposerToolbar
    on
        State<SessionComposerPanel>,
        ComposerEditorDraft,
        AttachmentStripController,
        SubmitQueueActions {
  static bool _isSessionEditableScope(ControlScope scope) {
    return scope == ControlScope.CONTROL_SCOPE_SESSION_LIVE ||
        scope == ControlScope.CONTROL_SCOPE_NEXT_TURN;
  }

  static String _effectiveModelLabel({
    required ControlCatalog? catalog,
    required ModelSelection? activeModel,
    required String fallbackModelName,
  }) {
    if (activeModel != null &&
        (activeModel.displayLabel.isNotEmpty ||
            activeModel.modelId.isNotEmpty)) {
      if (activeModel.displayLabel.isNotEmpty) return activeModel.displayLabel;
      if (activeModel.reasoningEffort.isNotEmpty) {
        return '${activeModel.modelId} · ${activeModel.reasoningEffort}';
      }
      return activeModel.modelId;
    }
    if (fallbackModelName.isNotEmpty) return fallbackModelName;
    if (catalog != null && catalog.models.isNotEmpty) {
      for (final m in catalog.models) {
        if (m.isDefault) {
          return m.displayName.isNotEmpty ? m.displayName : m.modelId;
        }
      }
      final first = catalog.models.first;
      return first.displayName.isNotEmpty ? first.displayName : first.modelId;
    }
    return '';
  }

  static Color _primaryPermissionColor(
    List<SettingDescriptor> visibleSettings,
    List<SettingValue> activeSettings,
  ) {
    if (visibleSettings.isEmpty) return ConduitColors.textSecondary;
    SettingDescriptor primary = visibleSettings.first;
    for (final s in visibleSettings) {
      if (s.category == SettingCategory.SETTING_CATEGORY_PERMISSION) {
        primary = s;
        break;
      }
    }
    SettingValue? val;
    for (final v in activeSettings) {
      if (v.key == primary.key) {
        val = v;
        break;
      }
    }
    if (val == null && primary.defaultValue.isNotEmpty) {
      for (final o in primary.options) {
        if (o.value == primary.defaultValue) {
          val = SettingValue(
            key: primary.key,
            value: o.value,
            riskLevel: o.riskLevel,
          );
          break;
        }
      }
    }
    if (val == null) return ConduitColors.textSecondary;
    switch (val.riskLevel) {
      case RiskLevel.RISK_LEVEL_CRITICAL:
      case RiskLevel.RISK_LEVEL_HIGH:
        return ConduitColors.rose;
      case RiskLevel.RISK_LEVEL_MEDIUM:
        return ConduitColors.amber;
      case RiskLevel.RISK_LEVEL_LOW:
        return ConduitColors.emerald;
      default:
        return ConduitColors.textSecondary;
    }
  }

  Future<void> _openModelPicker({
    required ControlCatalog? cat,
    required ModelSelection? activeModel,
    required bool modelEditable,
    required ControlScope modelScope,
    required String footerNote,
    required String agentId,
    required SessionRow? row,
    required SessionDetail? detail,
  }) async {
    FocusManager.instance.primaryFocus?.unfocus();
    final displayQuotas =
        cat?.quotaWindows
            .where(
              (w) =>
                  (w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                      (w.hasOfficialQuota || w.disabled)) ||
                  w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY,
            )
            .toList() ??
        const <QuotaWindow>[];
    final hasTelemetry =
        cat != null && (cat.hasContextUsage() || displayQuotas.isNotEmpty);
    if (!modelEditable && !hasTelemetry && (cat?.models.isEmpty ?? true)) {
      final reason = (cat?.modelReadOnlyReason ?? '').isNotEmpty
          ? cat!.modelReadOnlyReason
          : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
                ? '当前适配器仅支持在新建会话时选择模型'
                : '当前会话的模型设置仅支持只读查看');
      showConduitSnackBar(ScaffoldMessenger.of(context), reason);
      return;
    }
    final readOnlyReason = (cat?.modelReadOnlyReason ?? '').isNotEmpty
        ? cat!.modelReadOnlyReason
        : (modelScope == ControlScope.CONTROL_SCOPE_CREATE_ONLY
              ? '当前适配器仅支持在新建会话时选择模型'
              : '当前会话的模型设置仅支持只读查看');
    await showModelPickerSheet(
      context: context,
      models: cat?.models ?? const [],
      current: activeModel,
      isNextTurn: modelScope == ControlScope.CONTROL_SCOPE_NEXT_TURN,
      contextUsage: (cat?.hasContextUsage() ?? false)
          ? cat!.contextUsage
          : null,
      quotaWindows: displayQuotas,
      readOnly: !modelEditable,
      readOnlyReason: readOnlyReason,
      footerNote: footerNote,
      onApply: (sel) async {
        final messenger = ScaffoldMessenger.of(context);
        final resp = await widget.scope.commands.setSessionConfig(
          sessionId: widget.sessionId,
          model: sel,
          expectedConfigRev: detail?.config.configRev,
        );
        if (mounted) {
          showConduitSnackBar(
            messenger,
            resp.notice.isNotEmpty ? resp.notice : '已更新模型：${sel.displayLabel}',
          );
        }
      },
      onRefreshCatalog: agentId.isEmpty
          ? null
          : () => widget.scope.controls.getControlCatalog(
              agentId,
              sessionId: widget.sessionId,
              accountId: row?.accountId ?? '',
              workspaceId: row?.workspaceId ?? '',
              forceRefresh: true,
            ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
  }

  Widget buildToolbar({
    required bool isReadOnlySession,
    required bool canInterrupt,
    required bool canSteer,
    required bool canEnqueue,
    required bool canSendNow,
    required bool canDispatchNow,
    required bool canInterruptAndSend,
    required bool isCancelling,
    required bool showStopBtn,
    required bool hasContent,
    required bool hasPendingInput,
    required bool willDirectSteer,
  }) {
    final detail = widget.mirror.detail;
    final row = detail?.hasRow() == true ? detail!.row : null;
    final caps = detail?.hasCapabilities() == true
        ? detail!.capabilities
        : null;
    // Model & permission controls (zero dead/read-only pills!)
    final cat = widget.catalog;
    final activeModel = detail?.config.hasModel() == true
        ? detail!.config.model
        : null;
    final activeSettings = detail?.config.settings ?? const <SettingValue>[];
    final modelScope =
        cat?.modelScope ?? ControlScope.CONTROL_SCOPE_UNSPECIFIED;
    final modelLabel = _effectiveModelLabel(
      catalog: cat,
      activeModel: activeModel,
      fallbackModelName: row?.activeModelLabel ?? '',
    );
    final showModel =
        modelScope != ControlScope.CONTROL_SCOPE_UNSUPPORTED &&
        ((cat != null && cat.models.isNotEmpty) || modelLabel.isNotEmpty);
    final modelEditable =
        cat != null &&
        cat.models.isNotEmpty &&
        _isSessionEditableScope(modelScope);

    final visibleSettings = cat == null
        ? const <SettingDescriptor>[]
        : cat.settings
              .where((s) => s.scope != ControlScope.CONTROL_SCOPE_UNSUPPORTED)
              .toList();
    final anySettingEditable = visibleSettings.any(
      (s) => _isSessionEditableScope(s.scope),
    );
    final permIconColor = _primaryPermissionColor(
      visibleSettings,
      activeSettings,
    );
    String readOnlyPermFooterNote = '';
    if (!anySettingEditable && visibleSettings.isNotEmpty) {
      for (final s in visibleSettings) {
        if (s.readOnlyReason.isNotEmpty) {
          readOnlyPermFooterNote = s.readOnlyReason;
          break;
        }
      }
      if (readOnlyPermFooterNote.isEmpty) {
        readOnlyPermFooterNote = '权限与运行策略由桌面端托管（只读）';
      }
    }

    // Account chip: ONLY shown when switchable (>=2 accounts & not host-managed)
    final agentId = row?.agentId ?? '';
    final agentAccounts = agentId.isNotEmpty
        ? widget.scope.accounts.accountsForAgent(agentId)
        : const <AccountRow>[];
    final canSwitchAccount =
        caps != null &&
        caps.accountSwitchMode !=
            AccountSwitchMode.ACCOUNT_SWITCH_MODE_HOST_MANAGED &&
        caps.accountSwitchMode !=
            AccountSwitchMode.ACCOUNT_SWITCH_MODE_UNSPECIFIED &&
        agentAccounts.length > 1;
    final pendingSwitch = detail?.hasPendingAccountSwitch() == true
        ? detail!.pendingAccountSwitch
        : null;
    final currentAccountLabel = row?.accountLabel ?? '';
    final sessionBusyForSwitch = canInterrupt || canSteer;

    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 0, 7, 6),
      child: SizedBox(
        height: 36,
        child: Row(
          children: [
            SizedBox(
              width: 40,
              height: 36,
              child: IconButton(
                key: const Key('composer_attach_button'),
                padding: EdgeInsets.zero,
                tooltip: '添加图片或文件',
                icon: Icon(
                  Icons.add_circle_outline_rounded,
                  size: 22,
                  color: isReadOnlySession
                      ? ConduitColors.textMuted
                      : ConduitColors.textSecondary,
                ),
                onPressed: isReadOnlySession ? null : showAttachPickerSheet,
              ),
            ),
            Expanded(
              child: Align(
                alignment: Alignment.centerLeft,
                child: showModel
                    ? InkWell(
                        key: const Key('control_model_pill'),
                        borderRadius: BorderRadius.circular(14),
                        onTap: () => _openModelPicker(
                          cat: cat,
                          activeModel: activeModel,
                          modelEditable: modelEditable,
                          modelScope: modelScope,
                          footerNote: readOnlyPermFooterNote,
                          agentId: agentId,
                          row: row,
                          detail: detail,
                        ),
                        child: Container(
                          height: 28,
                          padding: const EdgeInsets.symmetric(horizontal: 6),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Icon(
                                Icons.auto_awesome_outlined,
                                size: 13.5,
                                color: modelEditable
                                    ? ConduitColors.textSecondary
                                    : ConduitColors.textMuted,
                              ),
                              const SizedBox(width: 4),
                              Flexible(
                                child: Text(
                                  modelLabel.isNotEmpty ? modelLabel : '模型',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 12,
                                    fontWeight: FontWeight.w600,
                                    color: modelEditable
                                        ? ConduitColors.textPrimary
                                        : ConduitColors.textSecondary,
                                  ),
                                ),
                              ),
                              const SizedBox(width: 2),
                              const Icon(
                                Icons.keyboard_arrow_down_rounded,
                                size: 15,
                                color: ConduitColors.textMuted,
                              ),
                            ],
                          ),
                        ),
                      )
                    : const SizedBox.shrink(),
              ),
            ),
            if (canSwitchAccount)
              SizedBox(
                width: 36,
                height: 36,
                child: IconButton(
                  key: const Key('control_account_pill'),
                  padding: EdgeInsets.zero,
                  tooltip: pendingSwitch != null
                      ? '下轮切至 ${pendingSwitch.targetAccountLabel}'
                      : (currentAccountLabel.isNotEmpty
                            ? '切换账号（$currentAccountLabel）'
                            : '切换账号'),
                  icon: Stack(
                    clipBehavior: Clip.none,
                    children: [
                      Icon(
                        Icons.person_outline_rounded,
                        size: 19,
                        color: pendingSwitch != null
                            ? ConduitColors.cyan
                            : ConduitColors.textSecondary,
                      ),
                      if (pendingSwitch != null)
                        Positioned(
                          right: -2,
                          top: -2,
                          child: Container(
                            width: 6,
                            height: 6,
                            decoration: const BoxDecoration(
                              color: ConduitColors.cyan,
                              shape: BoxShape.circle,
                            ),
                          ),
                        ),
                    ],
                  ),
                  onPressed: () => showAccountSwitchSheet(
                    context: context,
                    scope: widget.scope,
                    sessionId: widget.sessionId,
                    agentId: agentId,
                    currentAccountId: row?.accountId ?? '',
                    sessionBusy: sessionBusyForSwitch,
                    pendingSwitch: pendingSwitch,
                  ),
                ),
              ),
            if (anySettingEditable)
              SizedBox(
                width: 36,
                height: 36,
                child: IconButton(
                  key: const Key('control_permission_pill'),
                  padding: EdgeInsets.zero,
                  tooltip: '权限与运行策略',
                  icon: Icon(
                    Icons.shield_outlined,
                    size: 18,
                    color: permIconColor,
                  ),
                  onPressed: () async {
                    FocusManager.instance.primaryFocus?.unfocus();
                    await showPermissionSettingsSheet(
                      context: context,
                      settings: visibleSettings,
                      isCreateMode: false,
                      currentValues: activeSettings,
                      onSelect: (val, {required confirmed}) async {
                        await runCommand('setting_${val.key}', () async {
                          final messenger = ScaffoldMessenger.of(context);
                          final resp = await widget.scope.commands
                              .setSessionConfig(
                                sessionId: widget.sessionId,
                                settings: [val],
                                expectedConfigRev: detail?.config.configRev,
                                confirmed: confirmed,
                              );
                          if (mounted) {
                            showConduitSnackBar(
                              messenger,
                              resp.notice.isNotEmpty ? resp.notice : '已更新策略设置',
                            );
                          }
                        }, errorPrefix: '更新策略失败');
                      },
                    );
                    FocusManager.instance.primaryFocus?.unfocus();
                  },
                ),
              ),
            const SizedBox(width: 4),
            _buildPrimaryActionButton(
              isCancelling: isCancelling,
              showStopBtn: showStopBtn,
              hasContent: hasContent,
              isReadOnly: isReadOnlySession,
              hasPendingInput: hasPendingInput,
              canEnqueue: canEnqueue,
              canSendNow: canSendNow,
              willDirectSteer: willDirectSteer,
              canDispatchNow: canDispatchNow,
              canSteer: canSteer,
              canInterruptAndSend: canInterruptAndSend,
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildPrimaryActionButton({
    required bool isCancelling,
    required bool showStopBtn,
    required bool hasContent,
    required bool isReadOnly,
    required bool hasPendingInput,
    required bool canEnqueue,
    required bool canSendNow,
    required bool willDirectSteer,
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
  }) {
    if (isCancelling) {
      return SizedBox(
        width: 36,
        height: 36,
        child: Center(
          child: Container(
            key: const Key('composer_cancelling_button'),
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              color: ConduitColors.amber.withValues(alpha: 0.16),
              shape: BoxShape.circle,
            ),
            child: const Center(
              child: SizedBox(
                width: 16,
                height: 16,
                child: CircularProgressIndicator(
                  strokeWidth: 2,
                  color: ConduitColors.amber,
                ),
              ),
            ),
          ),
        ),
      );
    }

    if (showStopBtn) {
      return SizedBox(
        width: 36,
        height: 36,
        child: Center(
          child: SizedBox(
            width: 34,
            height: 34,
            child: Material(
              color: ConduitColors.rose,
              shape: const CircleBorder(),
              child: InkWell(
                key: const Key('composer_stop_button'),
                customBorder: const CircleBorder(),
                onTap: cancellingRequest ? null : handleCancelTurn,
                child: Center(
                  child: cancellingRequest
                      ? const SizedBox(
                          width: 15,
                          height: 15,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: Colors.white,
                          ),
                        )
                      : const Icon(
                          Icons.stop_rounded,
                          size: 18,
                          color: Colors.white,
                        ),
                ),
              ),
            ),
          ),
        ),
      );
    }

    final ready = !isReadOnly && !submitting && hasContent;
    final enabled = ready && (canSendNow || canEnqueue || willDirectSteer);
    final hasModes =
        canEnqueue || canSteer || canDispatchNow || canInterruptAndSend;
    final directSteerActive = enabled && !hasPendingInput && willDirectSteer;
    final willEnqueueOnAuto =
        enabled && !hasPendingInput && !canSendNow && !willDirectSteer;
    final bgColor = !enabled
        ? ConduitColors.border.withValues(alpha: 0.7)
        : (directSteerActive
              ? ConduitColors.emerald
              : (willEnqueueOnAuto
                    ? ConduitColors.cyan
                    : ConduitColors.ctaFill));

    return SizedBox(
      width: 36,
      height: 36,
      child: Center(
        child: Stack(
          clipBehavior: Clip.none,
          children: [
            SizedBox(
              width: 34,
              height: 34,
              child: Material(
                key: const Key('prompt_send_button_bg'),
                color: bgColor,
                shape: const CircleBorder(),
                child: InkWell(
                  key: const Key('prompt_send_button'),
                  customBorder: const CircleBorder(),
                  onTap: enabled
                      ? () => submitWithMode(
                          SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
                        )
                      : null,
                  onLongPress: ready && hasModes
                      ? () => showExplicitSubmitModeSheet(
                          canEnqueue: canEnqueue,
                          canDispatchNow: canDispatchNow,
                          canSteer: canSteer,
                          canInterruptAndSend: canInterruptAndSend,
                        )
                      : null,
                  child: Center(
                    child: submitting
                        ? const SizedBox(
                            width: 16,
                            height: 16,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                              color: Colors.white,
                            ),
                          )
                        : Icon(
                            directSteerActive
                                ? Icons.bolt_rounded
                                : (willEnqueueOnAuto
                                      ? Icons.schedule_send_rounded
                                      : Icons.arrow_upward_rounded),
                            size: willEnqueueOnAuto ? 17 : 19,
                            color: enabled
                                ? ((willEnqueueOnAuto || directSteerActive)
                                      ? Colors.black
                                      : ConduitColors.ctaForeground)
                                : ConduitColors.textMuted,
                          ),
                  ),
                ),
              ),
            ),
            if (willEnqueueOnAuto)
              Positioned(
                key: const Key('prompt_send_queue_badge'),
                right: -2,
                bottom: -2,
                child: Container(
                  width: 13,
                  height: 13,
                  decoration: BoxDecoration(
                    color: ConduitColors.surfaceElevated,
                    shape: BoxShape.circle,
                    border: Border.all(color: ConduitColors.cyan, width: 1.2),
                  ),
                  child: const Center(
                    child: Icon(
                      Icons.queue_rounded,
                      size: 8,
                      color: ConduitColors.cyan,
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
