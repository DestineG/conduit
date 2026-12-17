import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';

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
        color: context.palette.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: context.palette.borderStrong),
        boxShadow: [
          BoxShadow(
            color: context.palette.scrim,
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
                Text(
                  '斜杠命令',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    color: context.palette.textSecondary,
                  ),
                ),
                const Spacer(),
                IconButton(
                  tooltip: '关闭',
                  padding: EdgeInsets.zero,
                  constraints: const BoxConstraints(
                    minWidth: 26,
                    minHeight: 26,
                  ),
                  iconSize: 16,
                  onPressed: onDismiss,
                  icon: Icon(
                    Icons.close_rounded,
                    color: context.palette.textMuted,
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
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: context.palette.textMuted,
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
                                ? context.palette.cyan.withValues(alpha: 0.08)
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
                                                  color: context.palette.cyan,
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
                                                      color: context
                                                          .palette
                                                          .textMuted,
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
                                          style: TextStyle(
                                            fontSize: 11.5,
                                            color:
                                                context.palette.textSecondary,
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
                                      color: context.palette.textMuted,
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
                                    color:
                                        (cmd.executionMode ==
                                                    SlashCommandExecutionMode
                                                        .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION
                                                ? context.palette.amber
                                                : context.palette.accent)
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
                                      color:
                                          cmd.executionMode ==
                                              SlashCommandExecutionMode
                                                  .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION
                                          ? context.palette.amber
                                          : context.palette.accent,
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
