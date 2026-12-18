import 'package:material_ui/material_ui.dart';

import '../../core/mirror/directory_mirror.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import 'session_row_card.dart';

class WorkspaceFolderCard extends StatelessWidget {
  const WorkspaceFolderCard({
    super.key,
    required this.group,
    required this.expanded,
    required this.accountBadge,
    required this.onToggle,
    required this.onOpenSession,
    required this.onLongPressSession,
  });

  final WorkspaceSessionGroup group;
  final bool expanded;
  final String Function(SessionRow) accountBadge;
  final VoidCallback onToggle;
  final ValueChanged<String> onOpenSession;
  final ValueChanged<SessionRow> onLongPressSession;

  @override
  Widget build(BuildContext context) {
    final ws = group.workspace;
    return Container(
      key: Key('workspace_folder_${ws.workspaceId}'),
      decoration: BoxDecoration(
        color: context.palette.surface,
        borderRadius: BorderRadius.circular(13),
        border: Border.all(color: context.palette.border),
      ),
      child: Column(
        children: [
          InkWell(
            borderRadius: BorderRadius.circular(13),
            onTap: onToggle,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
              child: Row(
                children: [
                  Icon(
                    expanded ? Icons.folder_open_rounded : Icons.folder_rounded,
                    size: 18,
                    color: context.palette.cyan,
                  ),
                  const SizedBox(width: 9),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          ws.displayName.isNotEmpty
                              ? ws.displayName
                              : ws.workspaceId,
                          style: TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w700,
                            color: context.palette.textPrimary,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                        if (ws.gitBranch.isNotEmpty)
                          Text(
                            ws.gitBranch,
                            style: ConduitTheme.monoStyle.copyWith(
                              fontSize: 10.5,
                              color: context.palette.textMuted,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                      ],
                    ),
                  ),
                  if (group.attentionCount > 0)
                    MiniBadge(
                      label: '${group.attentionCount}',
                      color: context.palette.amber,
                    ),
                  if (group.runningCount > 0) ...[
                    const SizedBox(width: 4),
                    MiniBadge(
                      label: '⚡${group.runningCount}',
                      color: context.palette.cyan,
                    ),
                  ],
                  const SizedBox(width: 6),
                  Text(
                    '${group.sessions.length}',
                    style: ConduitTheme.monoStyle.copyWith(
                      fontSize: 11.5,
                      color: context.palette.textMuted,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Icon(
                    expanded
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 18,
                    color: context.palette.textMuted,
                  ),
                ],
              ),
            ),
          ),
          if (expanded) ...[
            Divider(height: 1, color: context.palette.border),
            Padding(
              padding: const EdgeInsets.all(8),
              child: Column(
                children: [
                  for (var i = 0; i < group.sessions.length; i++) ...[
                    if (i > 0) const SizedBox(height: 6),
                    SessionRowCard(
                      row: group.sessions[i],
                      accountBadge: accountBadge,
                      compact: true,
                      onTap: () => onOpenSession(group.sessions[i].sessionId),
                      onLongPress: () => onLongPressSession(group.sessions[i]),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}
