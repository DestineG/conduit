import 'package:material_ui/material_ui.dart';

import '../../../gen/proto/conduit/v3/approval.pb.dart';
import '../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../theme/conduit_theme.dart';

typedef ApprovalDecisionCallback = Future<void> Function(
  Approval approval,
  ApprovalAction action,
);

/// High-contrast interactive approval card for pending host actions.
/// Respects `Session.capabilities.interactiveApproval` and `approval.allowedActions`.
class ApprovalCard extends StatefulWidget {
  const ApprovalCard({
    super.key,
    required this.approval,
    required this.capabilities,
    required this.isSubmitting,
    required this.onDecide,
  });

  final Approval approval;
  final Capabilities? capabilities;
  final bool isSubmitting;
  final ApprovalDecisionCallback onDecide;

  @override
  State<ApprovalCard> createState() => _ApprovalCardState();
}

class _ApprovalCardState extends State<ApprovalCard> {
  bool _showDetailJson = false;

  bool get _isInteractive {
    final cap = widget.capabilities?.interactiveApproval;
    if (cap == ApprovalCapability.APPROVAL_CAPABILITY_NONE) {
      return false;
    }
    return true;
  }

  bool _actionAllowed(ApprovalAction action) {
    final allowed = widget.approval.allowedActions;
    if (allowed.isEmpty) {
      return action == ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE ||
          action == ApprovalAction.APPROVAL_ACTION_APPROVE_SESSION ||
          action == ApprovalAction.APPROVAL_ACTION_REJECT;
    }
    return allowed.contains(action);
  }

  String _kindLabel(ApprovalKind kind) {
    switch (kind) {
      case ApprovalKind.APPROVAL_KIND_SHELL_EXEC:
        return 'SHELL';
      case ApprovalKind.APPROVAL_KIND_FILE_WRITE:
        return 'FILE WRITE';
      case ApprovalKind.APPROVAL_KIND_NETWORK:
        return 'NETWORK';
      case ApprovalKind.APPROVAL_KIND_MCP_TOOL:
        return 'MCP TOOL';
      case ApprovalKind.APPROVAL_KIND_PLAN_REVIEW:
        return 'PLAN';
      case ApprovalKind.APPROVAL_KIND_USER_QUESTION:
        return 'QUESTION';
      case ApprovalKind.APPROVAL_KIND_GENERIC_TOOL:
      default:
        return 'TOOL';
    }
  }

  @override
  Widget build(BuildContext context) {
    final approval = widget.approval;
    final risk = riskLevelMeta(approval.riskLevel);

    return Container(
      key: Key('approval_card_${approval.approvalId}'),
      decoration: BoxDecoration(
        color: Color.alphaBlend(
          risk.color.withValues(alpha: 0.08),
          ConduitColors.surface,
        ),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(
          color: risk.color.withValues(alpha: 0.65),
          width: 1.3,
        ),
      ),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Header row: Risk pill + Kind + Tool name
            Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 6,
              runSpacing: 6,
              children: [
                Icon(Icons.shield_outlined, color: risk.color, size: 18),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: risk.color.withValues(alpha: 0.2),
                    borderRadius: BorderRadius.circular(6),
                    border: Border.all(
                      color: risk.color.withValues(alpha: 0.5),
                    ),
                  ),
                  child: Text(
                    risk.label,
                    style: TextStyle(
                      color: risk.color,
                      fontSize: 11,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: ConduitColors.surfaceElevated,
                    borderRadius: BorderRadius.circular(6),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: Text(
                    _kindLabel(approval.kind),
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 10.5,
                      color: ConduitColors.textSecondary,
                    ),
                  ),
                ),
                if (approval.toolName.isNotEmpty)
                  Text(
                    approval.toolName,
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: ConduitColors.cyan,
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
              ],
            ),
            const SizedBox(height: 10),

            // Title & summary
            Text(
              approval.title.isNotEmpty ? approval.title : '请求执行操作',
              style: const TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w700,
                color: ConduitColors.textPrimary,
              ),
            ),
            if (approval.summary.isNotEmpty) ...[
              const SizedBox(height: 4),
              Text(
                approval.summary,
                style: const TextStyle(
                  fontSize: 13,
                  color: ConduitColors.textSecondary,
                  height: 1.4,
                ),
              ),
            ],

            // Command line or file path
            if (approval.commandLine.isNotEmpty) ...[
              const SizedBox(height: 10),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: ConduitColors.codeBg,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: ConduitColors.border),
                ),
                child: SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: SelectableText(
                    '\$ ${approval.commandLine}',
                    style: ConduitTheme.monoStyle.copyWith(
                      color: ConduitColors.amber,
                    ),
                  ),
                ),
              ),
            ],
            if (approval.filePath.isNotEmpty) ...[
              const SizedBox(height: 8),
              Row(
                children: [
                  const Icon(
                    Icons.description_outlined,
                    size: 14,
                    color: ConduitColors.textMuted,
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      approval.filePath,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 12,
                        color: ConduitColors.textSecondary,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                ],
              ),
            ],

            // Expandable detail JSON
            if (approval.detailJson.isNotEmpty) ...[
              const SizedBox(height: 6),
              InkWell(
                onTap: () => setState(() => _showDetailJson = !_showDetailJson),
                borderRadius: BorderRadius.circular(6),
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: 4),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(
                        _showDetailJson
                            ? Icons.expand_less_rounded
                            : Icons.expand_more_rounded,
                        size: 16,
                        color: ConduitColors.textSecondary,
                      ),
                      const SizedBox(width: 4),
                      Text(
                        _showDetailJson ? '收起参数详情' : '查看参数详情',
                        style: const TextStyle(
                          fontSize: 12,
                          color: ConduitColors.textSecondary,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              if (_showDetailJson)
                Container(
                  width: double.infinity,
                  margin: const EdgeInsets.only(top: 4),
                  padding: const EdgeInsets.all(10),
                  decoration: BoxDecoration(
                    color: ConduitColors.codeBg,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: ConduitColors.border),
                  ),
                  child: SingleChildScrollView(
                    scrollDirection: Axis.horizontal,
                    child: SelectableText(
                      approval.detailJson,
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11.5,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                ),
            ],

            const SizedBox(height: 12),

            // Capability-gated action buttons
            if (!_isInteractive)
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 8,
                ),
                decoration: BoxDecoration(
                  color: ConduitColors.surfaceElevated,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: ConduitColors.border),
                ),
                child: const Text(
                  '当前会话不支持移动端交互审批，请在桌面端处理',
                  style: TextStyle(
                    fontSize: 12.5,
                    color: ConduitColors.textSecondary,
                  ),
                ),
              )
            else if (widget.isSubmitting)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: 6),
                child: Wrap(
                  children: [
                    SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    ),
                    SizedBox(width: 10),
                    Text(
                      '正在幂等提交审批决策...',
                      style: TextStyle(
                        fontSize: 13,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ],
                ),
              )
            else
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  if (_actionAllowed(
                    ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE,
                  ))
                    FilledButton.icon(
                      key: Key('approve_once_${approval.approvalId}'),
                      onPressed: () => widget.onDecide(
                        approval,
                        ApprovalAction.APPROVAL_ACTION_APPROVE_ONCE,
                      ),
                      icon: const Icon(Icons.check_rounded, size: 16),
                      label: const Text('允许本次'),
                      style: FilledButton.styleFrom(
                        backgroundColor: ConduitColors.emerald,
                        foregroundColor: Colors.black,
                        padding: const EdgeInsets.symmetric(
                          horizontal: 14,
                          vertical: 9,
                        ),
                      ),
                    ),
                  if (_actionAllowed(
                    ApprovalAction.APPROVAL_ACTION_APPROVE_SESSION,
                  ))
                    FilledButton.tonalIcon(
                      key: Key('approve_session_${approval.approvalId}'),
                      onPressed: () => widget.onDecide(
                        approval,
                        ApprovalAction.APPROVAL_ACTION_APPROVE_SESSION,
                      ),
                      icon: const Icon(Icons.done_all_rounded, size: 16),
                      label: const Text('本会话允许'),
                      style: FilledButton.styleFrom(
                        backgroundColor: ConduitColors.accent.withValues(
                          alpha: 0.2,
                        ),
                        foregroundColor: ConduitColors.accent,
                        padding: const EdgeInsets.symmetric(
                          horizontal: 12,
                          vertical: 9,
                        ),
                      ),
                    ),
                  if (_actionAllowed(ApprovalAction.APPROVAL_ACTION_REJECT))
                    OutlinedButton.icon(
                      key: Key('reject_${approval.approvalId}'),
                      onPressed: () => widget.onDecide(
                        approval,
                        ApprovalAction.APPROVAL_ACTION_REJECT,
                      ),
                      icon: const Icon(Icons.close_rounded, size: 16),
                      label: const Text('拒绝'),
                      style: OutlinedButton.styleFrom(
                        foregroundColor: ConduitColors.rose,
                        side: BorderSide(
                          color: ConduitColors.rose.withValues(alpha: 0.55),
                        ),
                        padding: const EdgeInsets.symmetric(
                          horizontal: 12,
                          vertical: 9,
                        ),
                      ),
                    ),
                  if (_actionAllowed(
                    ApprovalAction.APPROVAL_ACTION_DEFER_TO_DESKTOP,
                  ))
                    OutlinedButton.icon(
                      onPressed: () => widget.onDecide(
                        approval,
                        ApprovalAction.APPROVAL_ACTION_DEFER_TO_DESKTOP,
                      ),
                      icon: const Icon(
                        Icons.desktop_windows_outlined,
                        size: 15,
                      ),
                      label: const Text('交由桌面端'),
                      style: OutlinedButton.styleFrom(
                        foregroundColor: ConduitColors.textSecondary,
                        side: const BorderSide(
                          color: ConduitColors.borderStrong,
                        ),
                        padding: const EdgeInsets.symmetric(
                          horizontal: 12,
                          vertical: 9,
                        ),
                      ),
                    ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}
