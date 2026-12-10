import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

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
    final def = models.firstWhere((m) => m.isDefault, orElse: () => models.first);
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

ModelSelection _buildModelSelection(
  ModelDescriptor model,
  String effortId,
) {
  final eff = model.reasoningEfforts
      .where((e) => e.id == effortId)
      .firstOrNull;
  final baseName =
      model.displayName.isNotEmpty ? model.displayName : model.modelId;
  final effLabel = eff != null
      ? (eff.label.isNotEmpty ? eff.label : eff.id)
      : effortId;
  final displayLabel =
      effLabel.isNotEmpty ? '$baseName · $effLabel' : baseName;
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
                _AlwaysExpandedContextCard(snapshot: _contextUsage!),
              ],
              if (_officialQuotas.isNotEmpty) ...[
                const SizedBox(height: 8),
                _OfficialQuotaRow(windows: _officialQuotas),
              ] else if (_localTelemetryQuotas.isNotEmpty) ...[
                const SizedBox(height: 8),
                _LocalTelemetryQuotaRow(windows: _localTelemetryQuotas),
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
                            child: _FocusModelRow(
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
                                  _selectDraft(
                                    m,
                                    m.reasoningEfforts[idx].id,
                                  );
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
                                  _selectDraft(
                                    m,
                                    m.reasoningEfforts[idx].id,
                                  );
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

class _FocusModelRow extends StatelessWidget {
  const _FocusModelRow({
    required this.model,
    required this.isSelected,
    required this.selectedEffortId,
    required this.draggingIndex,
    required this.readOnly,
    required this.onTapRow,
    required this.onDragChanged,
    required this.onDragEnd,
    required this.onDragCancel,
    required this.onTapNode,
  });

  final ModelDescriptor model;
  final bool isSelected;
  final String selectedEffortId;
  final int? draggingIndex;
  final bool readOnly;
  final VoidCallback onTapRow;
  final ValueChanged<int> onDragChanged;
  final ValueChanged<int> onDragEnd;
  final VoidCallback onDragCancel;
  final ValueChanged<int> onTapNode;

  @override
  Widget build(BuildContext context) {
    final efforts = model.reasoningEfforts;
    final enabled = !readOnly && model.available;
    final name =
        model.displayName.isNotEmpty ? model.displayName : model.modelId;

    var activeIdx = 0;
    if (draggingIndex != null) {
      activeIdx = draggingIndex!;
    } else if (efforts.isNotEmpty) {
      activeIdx = efforts.indexWhere((e) => e.id == selectedEffortId);
      if (activeIdx < 0) activeIdx = 0;
    }

    final activeEffortLabel = (efforts.isNotEmpty &&
            activeIdx >= 0 &&
            activeIdx < efforts.length)
        ? (efforts[activeIdx].label.isNotEmpty
            ? efforts[activeIdx].label
            : efforts[activeIdx].id)
        : '';

    return AnimatedSize(
      duration: const Duration(milliseconds: 200),
      curve: Curves.easeOutCubic,
      alignment: Alignment.topCenter,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        curve: Curves.easeOutCubic,
        decoration: isSelected
            ? BoxDecoration(
                color: ConduitColors.accent.withValues(alpha: 0.11),
                borderRadius: BorderRadius.circular(13),
                border: Border.all(
                  color: ConduitColors.accent.withValues(alpha: 0.42),
                ),
              )
            : BoxDecoration(
                color: Colors.transparent,
                borderRadius: BorderRadius.circular(10),
              ),
        child: isSelected
            ? Padding(
                padding: EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: efforts.isEmpty ? 12 : 11,
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      key: Key('model_option_${model.modelId}'),
                      children: [
                        Container(
                          width: 6,
                          height: 6,
                          decoration: BoxDecoration(
                            color: readOnly
                                ? ConduitColors.textMuted
                                : ConduitColors.accent,
                            shape: BoxShape.circle,
                          ),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            name,
                            style: const TextStyle(
                              fontSize: 14.5,
                              fontWeight: FontWeight.w700,
                              color: ConduitColors.textPrimary,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        if (efforts.isEmpty)
                          const Icon(
                            Icons.check_rounded,
                            size: 18,
                            color: ConduitColors.accent,
                          )
                        else if (activeEffortLabel.isNotEmpty)
                          Container(
                            key: Key('active_effort_badge_${model.modelId}'),
                            padding: const EdgeInsets.symmetric(
                              horizontal: 8,
                              vertical: 2,
                            ),
                            decoration: BoxDecoration(
                              color: (readOnly
                                      ? ConduitColors.textMuted
                                      : ConduitColors.accent)
                                  .withValues(alpha: 0.18),
                              borderRadius: BorderRadius.circular(6),
                            ),
                            child: Text(
                              activeEffortLabel,
                              style: ConduitTheme.monoStyle.copyWith(
                                fontSize: 11,
                                fontWeight: FontWeight.w700,
                                color: readOnly
                                    ? ConduitColors.textSecondary
                                    : ConduitColors.accent,
                              ),
                            ),
                          ),
                      ],
                    ),
                    if (efforts.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      _SingleFocusEffortRail(
                        modelId: model.modelId,
                        efforts: efforts,
                        activeIndex: activeIdx,
                        isDragging: draggingIndex != null,
                        enabled: enabled,
                        onDragChanged: onDragChanged,
                        onDragEnd: onDragEnd,
                        onDragCancel: onDragCancel,
                        onTapNode: onTapNode,
                      ),
                    ],
                  ],
                ),
              )
            : InkWell(
                key: Key('model_option_${model.modelId}'),
                borderRadius: BorderRadius.circular(10),
                onTap: enabled ? onTapRow : null,
                child: SizedBox(
                  height: 44,
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 10),
                    child: Row(
                      children: [
                        Expanded(
                          child: Text(
                            name,
                            style: TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w400,
                              color: model.available
                                  ? const Color(0xFFCBD5E1)
                                  : ConduitColors.textMuted,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        if (efforts.isNotEmpty) ...[
                          const SizedBox(width: 8),
                          Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              for (var i = 0; i < efforts.length; i++)
                                Container(
                                  width: 4.5,
                                  height: 4.5,
                                  margin: EdgeInsets.only(left: i == 0 ? 0 : 5),
                                  decoration: BoxDecoration(
                                    color: ConduitColors.textMuted
                                        .withValues(alpha: 0.45),
                                    shape: BoxShape.circle,
                                  ),
                                ),
                            ],
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
              ),
      ),
    );
  }
}

class _SingleFocusEffortRail extends StatelessWidget {
  const _SingleFocusEffortRail({
    required this.modelId,
    required this.efforts,
    required this.activeIndex,
    required this.isDragging,
    required this.enabled,
    required this.onDragChanged,
    required this.onDragEnd,
    required this.onDragCancel,
    required this.onTapNode,
  });

  final String modelId;
  final List<ReasoningEffortOption> efforts;
  final int activeIndex;
  final bool isDragging;
  final bool enabled;
  final ValueChanged<int> onDragChanged;
  final ValueChanged<int> onDragEnd;
  final VoidCallback onDragCancel;
  final ValueChanged<int> onTapNode;

  int _indexFromDx(double dx, double width) {
    if (efforts.length <= 1 || width <= 0) return 0;
    const pad = 12.0;
    final usable = (width - pad * 2).clamp(1.0, double.infinity);
    final t = ((dx - pad) / usable).clamp(0.0, 1.0);
    return (t * (efforts.length - 1)).round().clamp(0, efforts.length - 1);
  }

  @override
  Widget build(BuildContext context) {
    final firstLabel = efforts.first.label.isNotEmpty
        ? efforts.first.label
        : efforts.first.id;
    final lastLabel = efforts.last.label.isNotEmpty
        ? efforts.last.label
        : efforts.last.id;
    final activeColor =
        enabled ? ConduitColors.accent : ConduitColors.textMuted;

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        LayoutBuilder(
          builder: (context, constraints) {
            final width = constraints.maxWidth;
            var lastDragIdx = activeIndex;

            return GestureDetector(
              key: Key('effort_rail_$modelId'),
              behavior: HitTestBehavior.opaque,
              onTapUp: enabled
                  ? (d) => onTapNode(_indexFromDx(d.localPosition.dx, width))
                  : null,
              onHorizontalDragStart: enabled
                  ? (d) {
                      lastDragIdx = _indexFromDx(d.localPosition.dx, width);
                      onDragChanged(lastDragIdx);
                    }
                  : null,
              onHorizontalDragUpdate: enabled
                  ? (d) {
                      lastDragIdx = _indexFromDx(d.localPosition.dx, width);
                      onDragChanged(lastDragIdx);
                    }
                  : null,
              onHorizontalDragEnd:
                  enabled ? (_) => onDragEnd(lastDragIdx) : null,
              onHorizontalDragCancel: enabled ? onDragCancel : null,
              child: SizedBox(
                height: 36,
                width: width,
                child: Stack(
                  alignment: Alignment.center,
                  children: [
                    Positioned(
                      left: 12,
                      right: 12,
                      child: Container(
                        height: 2.5,
                        decoration: BoxDecoration(
                          color:
                              ConduitColors.borderStrong.withValues(alpha: 0.8),
                          borderRadius: BorderRadius.circular(2),
                        ),
                      ),
                    ),
                    if (activeIndex > 0 && efforts.length > 1)
                      Positioned(
                        left: 12,
                        width: ((width - 24) * activeIndex / (efforts.length - 1))
                            .clamp(0.0, width - 24),
                        child: Container(
                          height: 2.8,
                          decoration: BoxDecoration(
                            color: activeColor,
                            borderRadius: BorderRadius.circular(2),
                          ),
                        ),
                      ),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        for (var i = 0; i < efforts.length; i++)
                          GestureDetector(
                            key: Key('effort_node_${modelId}_${efforts[i].id}'),
                            behavior: HitTestBehavior.opaque,
                            onTap: enabled ? () => onTapNode(i) : null,
                            child: SizedBox(
                              width: 24,
                              height: 36,
                              child: Center(
                                child: i == activeIndex
                                    ? Container(
                                        width: isDragging ? 15 : 13,
                                        height: isDragging ? 15 : 13,
                                        decoration: BoxDecoration(
                                          color: activeColor,
                                          shape: BoxShape.circle,
                                          border: Border.all(
                                            color: ConduitColors.surface,
                                            width: 2,
                                          ),
                                          boxShadow: [
                                            BoxShadow(
                                              color: activeColor
                                                  .withValues(alpha: 0.45),
                                              blurRadius: 8,
                                              spreadRadius: 1,
                                            ),
                                          ],
                                        ),
                                      )
                                    : (i < activeIndex
                                        ? Container(
                                            width: 7,
                                            height: 7,
                                            decoration: BoxDecoration(
                                              color: activeColor,
                                              shape: BoxShape.circle,
                                            ),
                                          )
                                        : Container(
                                            width: 6.5,
                                            height: 6.5,
                                            decoration: BoxDecoration(
                                              color: ConduitColors.surface,
                                              shape: BoxShape.circle,
                                              border: Border.all(
                                                color: ConduitColors.textMuted,
                                                width: 1.4,
                                              ),
                                            ),
                                          )),
                              ),
                            ),
                          ),
                      ],
                    ),
                  ],
                ),
              ),
            );
          },
        ),
        if (efforts.length >= 2)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 6),
            child: Row(
              children: [
                Text(
                  firstLabel,
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
                const Spacer(),
                Text(
                  lastLabel,
                  style: ConduitTheme.monoStyle.copyWith(
                    fontSize: 10,
                    color: ConduitColors.textMuted,
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class _AlwaysExpandedContextCard extends StatelessWidget {
  const _AlwaysExpandedContextCard({required this.snapshot});

  final ContextUsageSnapshot snapshot;

  @override
  Widget build(BuildContext context) {
    final window = snapshot.contextWindowTokens.toInt();
    final used = snapshot.usedTokens.toInt();
    final rem = (window - used).clamp(0, window);
    final usedPct = snapshot.usedPercent.clamp(0.0, 100.0);
    final pctColor = usedPct >= 85
        ? ConduitColors.rose
        : (usedPct >= 70 ? ConduitColors.amber : ConduitColors.textPrimary);

    final input = snapshot.inputTokens.toInt();
    final cacheRead = snapshot.cacheReadTokens.toInt();
    final output = snapshot.outputTokens.toInt();
    final reasoning = snapshot.reasoningTokensAvailable
        ? snapshot.reasoningTokens.toInt()
        : 0;
    final totalInputSide = input + cacheRead;
    final cacheHitPct =
        totalInputSide > 0 ? (cacheRead * 100.0 / totalInputSide) : 0.0;

    final denom = window > used ? window : (used > 0 ? used : 1);
    final fInput =
        input <= 0 ? 0 : ((input * 1000) ~/ denom).clamp(1, 1000);
    final fCache =
        cacheRead <= 0 ? 0 : ((cacheRead * 1000) ~/ denom).clamp(1, 1000);
    final fRem = (1000 - fInput - fCache).clamp(0, 1000);

    final hasSessionTotals = snapshot.sessionTotalInputTokens > 0 ||
        snapshot.sessionTotalCacheReadTokens > 0 ||
        snapshot.sessionTotalOutputTokens > 0;

    return Container(
      key: const Key('context_usage_panel'),
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                '上下文 ${usedPct.toStringAsFixed(0)}% · ${_formatTokenCount(used)} / ${_formatTokenCount(window)}',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                  color: pctColor,
                ),
              ),
              const Spacer(),
              Text(
                '剩 ${_formatTokenCount(rem)}',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 11,
                  color: ConduitColors.textSecondary,
                ),
              ),
            ],
          ),
          const SizedBox(height: 7),
          ClipRRect(
            borderRadius: BorderRadius.circular(3),
            child: SizedBox(
              height: 5,
              child: Row(
                children: [
                  if (fInput > 0)
                    Expanded(
                      flex: fInput,
                      child: Container(
                        color: usedPct >= 85
                            ? ConduitColors.rose
                            : ConduitColors.cyan,
                      ),
                    ),
                  if (fCache > 0)
                    Expanded(
                      flex: fCache,
                      child: Container(
                        color: usedPct >= 85
                            ? ConduitColors.rose.withValues(alpha: 0.7)
                            : (usedPct >= 70
                                ? ConduitColors.amber
                                : ConduitColors.emerald),
                      ),
                    ),
                  if (fRem > 0)
                    Expanded(
                      flex: fRem,
                      child: Container(color: ConduitColors.canvas),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            key: const Key('context_usage_details'),
            spacing: 10,
            runSpacing: 4,
            children: [
              _MiniStat(
                color: ConduitColors.cyan,
                label: '新 ${_formatTokenCount(input)}',
              ),
              _MiniStat(
                color: ConduitColors.emerald,
                label:
                    '缓 ${_formatTokenCount(cacheRead)}(${cacheHitPct.toStringAsFixed(0)}%)',
              ),
              _MiniStat(
                color: ConduitColors.violet,
                label: '出 ${_formatTokenCount(output)}',
              ),
              _MiniStat(
                color: snapshot.reasoningTokensAvailable
                    ? ConduitColors.rose
                    : ConduitColors.textMuted,
                label: snapshot.reasoningTokensAvailable
                    ? '推 ${_formatTokenCount(reasoning)}'
                    : '推 N/A',
              ),
            ],
          ),
          if (hasSessionTotals || snapshot.isWindowEstimated) ...[
            const SizedBox(height: 6),
            Row(
              children: [
                if (hasSessionTotals)
                  Expanded(
                    child: Text(
                      '累计: 输 ${_formatTokenCount(snapshot.sessionTotalInputTokens.toInt())} · '
                      '缓 ${_formatTokenCount(snapshot.sessionTotalCacheReadTokens.toInt())} · '
                      '出 ${_formatTokenCount(snapshot.sessionTotalOutputTokens.toInt())}',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 10.5,
                        color: ConduitColors.textMuted,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  )
                else
                  const Spacer(),
                if (snapshot.isWindowEstimated)
                  const Text(
                    '估算',
                    style: TextStyle(
                      fontSize: 10,
                      color: ConduitColors.textMuted,
                    ),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _MiniStat extends StatelessWidget {
  const _MiniStat({required this.color, required this.label});

  final Color color;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 6,
          height: 6,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 4),
        Text(
          label,
          style: ConduitTheme.monoStyle.copyWith(
            fontSize: 10.5,
            color: ConduitColors.textSecondary,
          ),
        ),
      ],
    );
  }
}

class _OfficialQuotaRow extends StatelessWidget {
  const _OfficialQuotaRow({required this.windows});

  final List<QuotaWindow> windows;

  @override
  Widget build(BuildContext context) {
    return Row(
      key: const Key('official_quota_bar'),
      children: [
        for (var i = 0; i < windows.length; i++) ...[
          if (i > 0) const SizedBox(width: 8),
          Expanded(
            child: Builder(
              builder: (_) {
                final w = windows[i];
                final remPct = w.remainingPercent.clamp(0.0, 100.0);
                final color = remPct <= 15
                    ? ConduitColors.rose
                    : (remPct <= 35
                        ? ConduitColors.amber
                        : ConduitColors.emerald);
                final reset = _formatResetCountdown(w.resetAtMs.toInt());
                return Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 7,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.surfaceElevated,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: Row(
                    children: [
                      Flexible(
                        child: Text(
                          '${w.label.isNotEmpty ? w.label : w.windowId} 剩 ${remPct.toStringAsFixed(0)}%',
                          style: ConduitTheme.monoStyle.copyWith(
                            fontSize: 11,
                            fontWeight: FontWeight.w600,
                            color: color,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (reset.isNotEmpty) ...[
                        const SizedBox(width: 4),
                        Text(
                          reset,
                          style: const TextStyle(
                            fontSize: 10,
                            color: ConduitColors.textMuted,
                          ),
                        ),
                      ],
                    ],
                  ),
                );
              },
            ),
          ),
        ],
      ],
    );
  }
}

class _LocalTelemetryQuotaRow extends StatefulWidget {
  const _LocalTelemetryQuotaRow({required this.windows});

  final List<QuotaWindow> windows;

  @override
  State<_LocalTelemetryQuotaRow> createState() =>
      _LocalTelemetryQuotaRowState();
}

class _LocalTelemetryQuotaRowState extends State<_LocalTelemetryQuotaRow> {
  int? _expandedIndex;

  int _totalTokens(QuotaWindow w) =>
      w.inputTokens.toInt() +
      w.cacheReadTokens.toInt() +
      w.outputTokens.toInt();

  @override
  Widget build(BuildContext context) {
    final visible = widget.windows.take(2).toList();
    final expandedWindow = (_expandedIndex != null &&
            _expandedIndex! >= 0 &&
            _expandedIndex! < visible.length)
        ? visible[_expandedIndex!]
        : null;

    return Column(
      key: const Key('local_telemetry_quota_bar'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            for (var i = 0; i < visible.length; i++) ...[
              if (i > 0) const SizedBox(width: 8),
              Expanded(
                child: Builder(
                  builder: (_) {
                    final w = visible[i];
                    final selected = _expandedIndex == i;
                    final label =
                        w.windowId.isNotEmpty ? w.windowId : w.label;
                    final total = _totalTokens(w);
                    return InkWell(
                      key: Key('local_quota_pill_${w.windowId}'),
                      borderRadius: BorderRadius.circular(8),
                      onTap: () => setState(
                        () => _expandedIndex = selected ? null : i,
                      ),
                      child: Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 10,
                          vertical: 7,
                        ),
                        decoration: BoxDecoration(
                          color: selected
                              ? ConduitColors.cyan.withValues(alpha: 0.1)
                              : ConduitColors.surfaceElevated,
                          borderRadius: BorderRadius.circular(8),
                          border: Border.all(
                            color: selected
                                ? ConduitColors.cyan.withValues(alpha: 0.45)
                                : ConduitColors.border,
                          ),
                        ),
                        child: Row(
                          children: [
                            Expanded(
                              child: Text(
                                '$label 消耗 ${_formatTokenCount(total)} · ${w.calls}次',
                                style: ConduitTheme.monoStyle.copyWith(
                                  fontSize: 11,
                                  fontWeight: FontWeight.w600,
                                  color: ConduitColors.textPrimary,
                                ),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            Icon(
                              selected
                                  ? Icons.expand_less_rounded
                                  : Icons.expand_more_rounded,
                              size: 14,
                              color: ConduitColors.textMuted,
                            ),
                          ],
                        ),
                      ),
                    );
                  },
                ),
              ),
            ],
          ],
        ),
        const SizedBox(height: 4),
        const Align(
          alignment: Alignment.centerRight,
          child: Text(
            '本机统计 · 无官方余量',
            style: TextStyle(
              fontSize: 10,
              color: ConduitColors.textMuted,
            ),
          ),
        ),
        AnimatedSize(
          duration: const Duration(milliseconds: 180),
          curve: Curves.easeOutCubic,
          child: expandedWindow == null
              ? const SizedBox.shrink()
              : Container(
                  key: const Key('local_quota_breakdown'),
                  width: double.infinity,
                  margin: const EdgeInsets.only(top: 6),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 8,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.canvas,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Wrap(
                        spacing: 10,
                        runSpacing: 4,
                        children: [
                          _MiniStat(
                            color: ConduitColors.cyan,
                            label:
                                '输 ${_formatTokenCount(expandedWindow.inputTokens.toInt())}',
                          ),
                          _MiniStat(
                            color: ConduitColors.emerald,
                            label:
                                '缓 ${_formatTokenCount(expandedWindow.cacheReadTokens.toInt())}',
                          ),
                          _MiniStat(
                            color: ConduitColors.violet,
                            label:
                                '出 ${_formatTokenCount(expandedWindow.outputTokens.toInt())}',
                          ),
                          if (expandedWindow.cacheHitRate > 0)
                            _MiniStat(
                              color: ConduitColors.amber,
                              label:
                                  '命中 ${(expandedWindow.cacheHitRate * 100).toStringAsFixed(0)}%',
                            ),
                        ],
                      ),
                      if (expandedWindow.byModel.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        const Divider(height: 1, color: ConduitColors.border),
                        const SizedBox(height: 6),
                        for (final m in expandedWindow.byModel.take(5))
                          Padding(
                            padding: const EdgeInsets.only(bottom: 3),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    m.displayLabel.isNotEmpty
                                        ? m.displayLabel
                                        : m.modelId,
                                    style: ConduitTheme.monoStyle.copyWith(
                                      fontSize: 10.5,
                                      color: ConduitColors.textSecondary,
                                    ),
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                ),
                                const SizedBox(width: 8),
                                Text(
                                  '${_formatTokenCount(m.inputTokens.toInt() + m.cacheReadTokens.toInt() + m.outputTokens.toInt())} · ${m.calls}次',
                                  style: ConduitTheme.monoStyle.copyWith(
                                    fontSize: 10.5,
                                    color: ConduitColors.textMuted,
                                  ),
                                ),
                              ],
                            ),
                          ),
                      ],
                    ],
                  ),
                ),
        ),
      ],
    );
  }
}

String _formatTokenCount(int count) {
  if (count >= 1000000) {
    return '${(count / 1000000).toStringAsFixed(2)}M';
  }
  if (count >= 1000) {
    return '${(count / 1000).toStringAsFixed(1)}K';
  }
  return '$count';
}

String _formatResetCountdown(int resetAtMs) {
  if (resetAtMs <= 0) return '';
  final diff = DateTime.fromMillisecondsSinceEpoch(resetAtMs)
      .difference(DateTime.now());
  if (diff.isNegative) return '即将重置';
  final hours = diff.inHours;
  final minutes = diff.inMinutes % 60;
  if (hours >= 24) return '${hours ~/ 24}d';
  if (hours > 0) return '${hours}h';
  return '${minutes.clamp(1, 59)}m';
}
