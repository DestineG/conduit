import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import 'picker/model_list.dart';
import 'picker/context_quota_card.dart';

/// Opens Scheme B ("Minimalist Focus Single-Line List") model & reasoning sheet:
/// - Sticky header (`模型与推理` + draft status + `关闭`/`应用`), always-expanded
///   context card (live-refreshed via [onRefreshCatalog]), and optional 1-row
///   official quota strip
/// - Scrollable model list: borderless `44dp` unselected rows with faint effort dots;
///   only the draft-selected row expands smoothly (`200ms easeOutCubic`) into a
///   focus card with a single `36dp` discrete effort rail.
/// - Draft mode: tapping models or sliding effort only updates local draft state
///   with haptic feedback; RPC is only committed when tapping the top-right
///   `应用` / `下轮应用` button. Dismissing via barrier/swipe discards the draft.
Future<ModelSelection?> showModelPickerSheet({
  required BuildContext context,
  required List<ModelDescriptor> models,
  ModelSelection? current,
  bool isNextTurn = false,
  ContextUsageSnapshot? contextUsage,
  List<QuotaWindow> quotaWindows = const [],
  bool readOnly = false,
  String readOnlyReason = '',
  String footerNote = '',
  Future<void> Function(ModelSelection selection)? onApply,
  Future<ControlCatalog?> Function()? onRefreshCatalog,
}) async {
  final officialQuotas = quotaWindows
      .where(
        (w) =>
            w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
            w.hasOfficialQuota,
      )
      .toList();
  final localTelemetryQuotas = quotaWindows
      .where((w) => w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY)
      .toList();
  final hasUsagePanel =
      contextUsage != null && contextUsage.contextWindowTokens > 0;
  if (models.isEmpty &&
      !hasUsagePanel &&
      officialQuotas.isEmpty &&
      localTelemetryQuotas.isEmpty) {
    return null;
  }

  var currentModelId = current?.modelId ?? '';
  if (models.isNotEmpty &&
      (currentModelId.isEmpty ||
          !models.any((m) => m.modelId == currentModelId))) {
    final def = models.firstWhere(
      (m) => m.isDefault,
      orElse: () => models.first,
    );
    currentModelId = def.modelId;
  }

  final initModel = models.isEmpty
      ? null
      : models.firstWhere(
          (m) => m.modelId == currentModelId,
          orElse: () => models.first,
        );
  var currentEffort = current?.reasoningEffort ?? '';
  if (initModel != null &&
      initModel.reasoningEfforts.isNotEmpty &&
      !initModel.reasoningEfforts.any((e) => e.id == currentEffort)) {
    currentEffort = initModel.defaultReasoningEffort.isNotEmpty
        ? initModel.defaultReasoningEffort
        : initModel.reasoningEfforts.first.id;
  }

  return showModalBottomSheet<ModelSelection>(
    context: context,
    isScrollControlled: true,
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (sheetCtx) {
      return _ModelPickerSheetBody(
        models: models,
        initialModelId: currentModelId,
        initialEffortId: currentEffort,
        isNextTurn: isNextTurn,
        contextUsage: hasUsagePanel ? contextUsage : null,
        officialQuotas: officialQuotas,
        localTelemetryQuotas: localTelemetryQuotas,
        readOnly: readOnly,
        readOnlyReason: readOnlyReason,
        footerNote: footerNote,
        onApply: onApply,
        onRefreshCatalog: onRefreshCatalog,
        onClose: (selection) => Navigator.of(sheetCtx).pop(selection),
      );
    },
  );
}

ModelSelection _buildModelSelection(ModelDescriptor model, String effortId) {
  final eff = model.reasoningEfforts.where((e) => e.id == effortId).firstOrNull;
  final baseName = model.displayName.isNotEmpty
      ? model.displayName
      : model.modelId;
  final effLabel = eff != null
      ? (eff.label.isNotEmpty ? eff.label : eff.id)
      : effortId;
  final displayLabel = effLabel.isNotEmpty ? '$baseName · $effLabel' : baseName;
  return ModelSelection(
    modelId: model.modelId,
    reasoningEffort: effortId,
    displayLabel: displayLabel,
  );
}

class _ModelPickerSheetBody extends StatefulWidget {
  const _ModelPickerSheetBody({
    required this.models,
    required this.initialModelId,
    required this.initialEffortId,
    required this.isNextTurn,
    required this.contextUsage,
    required this.officialQuotas,
    required this.localTelemetryQuotas,
    required this.readOnly,
    required this.readOnlyReason,
    required this.footerNote,
    required this.onApply,
    required this.onRefreshCatalog,
    required this.onClose,
  });

  final List<ModelDescriptor> models;
  final String initialModelId;
  final String initialEffortId;
  final bool isNextTurn;
  final ContextUsageSnapshot? contextUsage;
  final List<QuotaWindow> officialQuotas;
  final List<QuotaWindow> localTelemetryQuotas;
  final bool readOnly;
  final String readOnlyReason;
  final String footerNote;
  final Future<void> Function(ModelSelection selection)? onApply;
  final Future<ControlCatalog?> Function()? onRefreshCatalog;
  final ValueChanged<ModelSelection?> onClose;

  @override
  State<_ModelPickerSheetBody> createState() => _ModelPickerSheetBodyState();
}

class _ModelPickerSheetBodyState extends State<_ModelPickerSheetBody> {
  late String _draftModelId;
  late String _draftEffortId;
  late List<ModelDescriptor> _models;
  ContextUsageSnapshot? _contextUsage;
  late List<QuotaWindow> _officialQuotas;
  late List<QuotaWindow> _localTelemetryQuotas;
  final Map<String, String> _rememberedEffortByModel = {};
  int? _draggingEffortIndex;
  bool _isApplying = false;

  bool get _isDirty =>
      !widget.readOnly &&
      _models.isNotEmpty &&
      (_draftModelId != widget.initialModelId ||
          _draftEffortId != widget.initialEffortId);

  @override
  void initState() {
    super.initState();
    _models = widget.models;
    _contextUsage = widget.contextUsage;
    _officialQuotas = widget.officialQuotas;
    _localTelemetryQuotas = widget.localTelemetryQuotas;
    _draftModelId = widget.initialModelId;
    _draftEffortId = widget.initialEffortId;
    if (_draftModelId.isNotEmpty && _draftEffortId.isNotEmpty) {
      _rememberedEffortByModel[_draftModelId] = _draftEffortId;
    }
    if (widget.onRefreshCatalog != null) {
      unawaited(_refreshLiveCatalog());
    }
  }

  Future<void> _refreshLiveCatalog() async {
    try {
      final fresh = await widget.onRefreshCatalog?.call();
      if (fresh == null || !mounted) return;
      final freshQuotas = fresh.quotaWindows
          .where(
            (w) =>
                w.source == QuotaSource.QUOTA_SOURCE_OFFICIAL_QUOTA &&
                w.hasOfficialQuota,
          )
          .toList();
      final freshLocalQuotas = fresh.quotaWindows
          .where((w) => w.source == QuotaSource.QUOTA_SOURCE_LOCAL_TELEMETRY)
          .toList();
      final freshUsage =
          fresh.hasContextUsage() && fresh.contextUsage.contextWindowTokens > 0
          ? fresh.contextUsage
          : _contextUsage;
      setState(() {
        if (fresh.models.isNotEmpty && _models.isEmpty) {
          _models = fresh.models;
        }
        _contextUsage = freshUsage;
        if (freshQuotas.isNotEmpty) {
          _officialQuotas = freshQuotas;
        }
        if (freshLocalQuotas.isNotEmpty) {
          _localTelemetryQuotas = freshLocalQuotas;
        }
      });
    } catch (_) {
      // Best-effort silent refresh; keep cached snapshot.
    }
  }

  String _resolveEffortForModel(ModelDescriptor m) {
    if (m.reasoningEfforts.isEmpty) return '';
    final remembered = _rememberedEffortByModel[m.modelId];
    if (remembered != null &&
        m.reasoningEfforts.any((e) => e.id == remembered)) {
      return remembered;
    }
    if (m.defaultReasoningEffort.isNotEmpty &&
        m.reasoningEfforts.any((e) => e.id == m.defaultReasoningEffort)) {
      return m.defaultReasoningEffort;
    }
    return m.reasoningEfforts.first.id;
  }

  void _selectDraft(ModelDescriptor m, String effortId) {
    setState(() {
      _draftModelId = m.modelId;
      _draftEffortId = effortId;
      _draggingEffortIndex = null;
      if (effortId.isNotEmpty) {
        _rememberedEffortByModel[m.modelId] = effortId;
      }
    });
  }

  Future<void> _applyDraft() async {
    if (_isApplying || !_isDirty) {
      widget.onClose(null);
      return;
    }
    final model = _models.firstWhere(
      (m) => m.modelId == _draftModelId,
      orElse: () => _models.first,
    );
    final selection = _buildModelSelection(model, _draftEffortId);

    if (widget.onApply == null) {
      widget.onClose(selection);
      return;
    }

    setState(() => _isApplying = true);
    try {
      await widget.onApply!(selection);
      if (!mounted) return;
      widget.onClose(null);
    } catch (e) {
      if (!mounted) return;
      setState(() => _isApplying = false);
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '切换失败: ${e.toString().replaceFirst('Bad state: ', '')}',
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final maxHeight = MediaQuery.of(context).size.height * 0.84;

    return SafeArea(
      top: false,
      child: ConstrainedBox(
        constraints: BoxConstraints(maxHeight: maxHeight),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 10, 16, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Sticky top: drag handle + header + always-expanded context card + official quota
              Center(
                child: Container(
                  width: 36,
                  height: 4,
                  margin: const EdgeInsets.only(bottom: 12),
                  decoration: BoxDecoration(
                    color: ConduitColors.borderStrong,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              Row(
                children: [
                  Text(
                    widget.readOnly ? '模型与上下文' : '模型与推理',
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  if (widget.readOnly) ...[
                    const SizedBox(width: 6),
                    const Icon(
                      Icons.lock_outline_rounded,
                      size: 15,
                      color: ConduitColors.textMuted,
                    ),
                  ] else if (_isDirty) ...[
                    const SizedBox(width: 8),
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 6,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.amber.withValues(alpha: 0.14),
                        borderRadius: BorderRadius.circular(6),
                      ),
                      child: const Text(
                        '待应用',
                        style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w600,
                          color: ConduitColors.amber,
                        ),
                      ),
                    ),
                  ] else if (widget.isNextTurn) ...[
                    const SizedBox(width: 8),
                    Text(
                      '下轮生效',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w600,
                        color: ConduitColors.cyan.withValues(alpha: 0.8),
                      ),
                    ),
                  ],
                  const Spacer(),
                  if (_isDirty)
                    FilledButton(
                      key: const Key('model_picker_done_button'),
                      onPressed: _isApplying ? null : _applyDraft,
                      style: FilledButton.styleFrom(
                        backgroundColor: ConduitColors.accent,
                        foregroundColor: Colors.black,
                        padding: const EdgeInsets.symmetric(
                          horizontal: 14,
                          vertical: 6,
                        ),
                        minimumSize: const Size(0, 32),
                        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                        shape: RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(999),
                        ),
                      ),
                      child: _isApplying
                          ? const SizedBox(
                              width: 14,
                              height: 14,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: Colors.black,
                              ),
                            )
                          : Text(
                              widget.isNextTurn ? '下轮应用' : '应用',
                              style: const TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                    )
                  else
                    TextButton(
                      key: const Key('model_picker_done_button'),
                      onPressed: () => widget.onClose(null),
                      style: TextButton.styleFrom(
                        foregroundColor: ConduitColors.textSecondary,
                        padding: const EdgeInsets.symmetric(horizontal: 8),
                        visualDensity: VisualDensity.compact,
                      ),
                      child: const Text(
                        '关闭',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                ],
              ),
              if (widget.readOnly && widget.readOnlyReason.isNotEmpty) ...[
                const SizedBox(height: 2),
                Text(
                  widget.readOnlyReason,
                  style: const TextStyle(
                    fontSize: 11.5,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
              if (_contextUsage != null) ...[
                const SizedBox(height: 10),
                AlwaysExpandedContextCard(snapshot: _contextUsage!),
              ],
              if (_officialQuotas.isNotEmpty) ...[
                const SizedBox(height: 8),
                OfficialQuotaRow(windows: _officialQuotas),
              ] else if (_localTelemetryQuotas.isNotEmpty) ...[
                const SizedBox(height: 8),
                LocalTelemetryQuotaRow(windows: _localTelemetryQuotas),
              ],
              if (_models.isNotEmpty) ...[
                const SizedBox(height: 12),
                Flexible(
                  child: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final m in _models)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 4),
                            child: FocusModelRow(
                              model: m,
                              isSelected: m.modelId == _draftModelId,
                              selectedEffortId: m.modelId == _draftModelId
                                  ? _draftEffortId
                                  : '',
                              draggingIndex: m.modelId == _draftModelId
                                  ? _draggingEffortIndex
                                  : null,
                              readOnly: widget.readOnly,
                              onTapRow: () {
                                if (widget.readOnly ||
                                    !m.available ||
                                    _isApplying) {
                                  return;
                                }
                                if (m.modelId == _draftModelId) return;
                                HapticFeedback.selectionClick();
                                final eff = _resolveEffortForModel(m);
                                _selectDraft(m, eff);
                              },
                              onDragChanged: (idx) {
                                if (_isApplying) return;
                                if (_draggingEffortIndex != idx) {
                                  HapticFeedback.selectionClick();
                                  setState(() => _draggingEffortIndex = idx);
                                }
                              },
                              onDragEnd: (idx) {
                                if (_isApplying) return;
                                setState(() => _draggingEffortIndex = null);
                                if (idx >= 0 &&
                                    idx < m.reasoningEfforts.length) {
                                  _selectDraft(m, m.reasoningEfforts[idx].id);
                                }
                              },
                              onDragCancel: () {
                                setState(() => _draggingEffortIndex = null);
                              },
                              onTapNode: (idx) {
                                if (_isApplying) return;
                                if (idx >= 0 &&
                                    idx < m.reasoningEfforts.length) {
                                  HapticFeedback.selectionClick();
                                  _selectDraft(m, m.reasoningEfforts[idx].id);
                                }
                              },
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ],
              if (widget.footerNote.isNotEmpty) ...[
                const SizedBox(height: 10),
                Row(
                  children: [
                    const Icon(
                      Icons.info_outline_rounded,
                      size: 13,
                      color: ConduitColors.textMuted,
                    ),
                    const SizedBox(width: 5),
                    Expanded(
                      child: Text(
                        widget.footerNote,
                        key: const Key('model_picker_footer_note'),
                        style: const TextStyle(
                          fontSize: 11,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
