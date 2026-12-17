import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_sheet.dart';
import '../../widgets/conduit_snackbar.dart';
import 'picker/context_quota_card.dart';
import 'picker/model_list.dart';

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
            (w.hasOfficialQuota || w.disabled),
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
  var currentEffort = initModel?.reasoningEfforts.isEmpty == true
      ? ''
      : current?.reasoningEffort ?? '';
  if (initModel != null &&
      initModel.reasoningEfforts.isNotEmpty &&
      !initModel.reasoningEfforts.any((e) => e.id == currentEffort)) {
    currentEffort =
        initModel.reasoningEfforts.any(
          (e) => e.id == initModel.defaultReasoningEffort,
        )
        ? initModel.defaultReasoningEffort
        : initModel.reasoningEfforts.first.id;
  }

  return showModalBottomSheet<ModelSelection>(
    context: context,
    isScrollControlled: true,
    barrierColor: context.palette.scrim,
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
  bool _isApplying = false;

  bool get _isDirty =>
      !widget.readOnly &&
      _models.any((m) => m.available && m.modelId == _draftModelId) &&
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
                (w.hasOfficialQuota || w.disabled),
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
        if (fresh.models.isNotEmpty) {
          _models = fresh.models;
          final draft = _models
              .where((m) => m.modelId == _draftModelId)
              .firstOrNull;
          if (draft != null) {
            _draftEffortId = _resolveEffortForModel(draft);
          } else if (_draftModelId.isEmpty) {
            _draftModelId = _models.first.modelId;
            _draftEffortId = _resolveEffortForModel(_models.first);
          }
        }
        _contextUsage = freshUsage;
        if (fresh.quotaWindows.isNotEmpty) {
          _officialQuotas = freshQuotas;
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
    return ConstrainedBox(
      constraints: BoxConstraints(
        maxHeight: MediaQuery.sizeOf(context).height * .86,
      ),
      child: ConduitSheetFrame(
        header: Row(
          children: [
            const Expanded(
              child: Text(
                '模型与推理',
                style: TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
              ),
            ),
            if (_isDirty) ...[
              Text(
                '待应用',
                style: TextStyle(
                  fontSize: 11,
                  color: context.palette.textMuted,
                ),
              ),
              const SizedBox(width: 8),
              FilledButton(
                key: const Key('model_picker_done_button'),
                style: FilledButton.styleFrom(
                  backgroundColor: context.palette.ctaFill,
                  foregroundColor: context.palette.ctaForeground,
                ),
                onPressed: _isApplying ? null : _applyDraft,
                child: Text(widget.isNextTurn ? '下轮应用' : '应用'),
              ),
            ] else
              TextButton(
                key: const Key('model_picker_done_button'),
                onPressed: () => widget.onClose(null),
                style: TextButton.styleFrom(
                  foregroundColor: context.palette.textSecondary,
                ),
                child: const Text('关闭'),
              ),
          ],
        ),
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (widget.readOnly && widget.readOnlyReason.isNotEmpty)
                Text(widget.readOnlyReason),
              ContextQuotaCard(
                draftModelId: _draftModelId,
                knownModel: _models.any((m) => m.modelId == _draftModelId),
                snapshot: _contextUsage,
                official: _officialQuotas,
                local: _localTelemetryQuotas,
              ),
              const SizedBox(height: 10),
              ModelList(
                models: _models,
                selected: _draftModelId,
                effort: _draftEffortId,
                readOnly: widget.readOnly || _isApplying,
                onSelect: (m, id) {
                  final next = id ?? _resolveEffortForModel(m);
                  if (m.modelId == _draftModelId && next == _draftEffortId) {
                    return;
                  }
                  HapticFeedback.selectionClick();
                  _selectDraft(m, next);
                },
              ),
              if (widget.footerNote.isNotEmpty)
                Text(
                  widget.footerNote,
                  key: const Key('model_picker_footer_note'),
                  style: TextStyle(
                    fontSize: 12,
                    color: context.palette.textMuted,
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
