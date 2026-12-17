import 'package:material_ui/material_ui.dart';

import '../../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../../theme/conduit_theme.dart';

/// Active slash command token located immediately before the collapsed cursor.
class ActiveSlashToken {
  const ActiveSlashToken({
    required this.start,
    required this.end,
    required this.query,
  });

  /// Inclusive index of the leading `/` or `／`.
  final int start;

  /// Exclusive end index (current collapsed cursor offset).
  final int end;

  /// Lowercased query substring after `/` up to [end].
  final String query;

  @override
  bool operator ==(Object other) =>
      other is ActiveSlashToken &&
      other.start == start &&
      other.end == end &&
      other.query == query;

  @override
  int get hashCode => Object.hash(start, end, query);
}

bool _isSlashQueryCodeUnit(int cu) {
  return (cu >= 0x30 && cu <= 0x39) || // 0-9
      (cu >= 0x41 && cu <= 0x5A) || // A-Z
      (cu >= 0x61 && cu <= 0x7A) || // a-z
      cu == 0x5F || // _
      cu == 0x2D; // -
}

bool _isBlockedSlashPrefixCodeUnit(int cu) {
  return (cu >= 0x30 && cu <= 0x39) || // 0-9
      (cu >= 0x41 && cu <= 0x5A) || // A-Z
      (cu >= 0x61 && cu <= 0x7A) || // a-z
      cu == 0x5F || // _
      cu == 0x2E || // .
      cu == 0x3A || // :
      cu == 0x2F || // /
      cu == 0x5C || // \
      cu == 0x7E || // ~
      cu == 0x2D; // -
}

/// Detects an active `/token` (half-width `/` or full-width `／`) ending at the
/// collapsed cursor in [text]. Returns `null` when the selection is expanded or
/// when the preceding character indicates a path/URL (`https://`, `file:///`,
/// `/usr/bin`, `D:/path`, `a/b`, `./foo`, `~/bar`).
ActiveSlashToken? detectActiveSlashToken(String text, TextSelection selection) {
  if (text.isEmpty) return null;
  if (selection.isValid && !selection.isCollapsed) return null;
  final cursor = selection.isValid
      ? selection.baseOffset.clamp(0, text.length)
      : text.length;
  if (cursor == 0) return null;

  var i = cursor - 1;
  while (i >= 0 && _isSlashQueryCodeUnit(text.codeUnitAt(i))) {
    i--;
  }
  if (i < 0) return null;
  final slashCu = text.codeUnitAt(i);
  if (slashCu != 0x2F && slashCu != 0xFF0F) return null; // '/' or '／'
  if (i > 0 && _isBlockedSlashPrefixCodeUnit(text.codeUnitAt(i - 1))) {
    return null;
  }
  return ActiveSlashToken(
    start: i,
    end: cursor,
    query: text.substring(i + 1, cursor).toLowerCase(),
  );
}

List<SlashCommand> matchingCommands(ControlCatalog? catalog, String query) =>
    (catalog?.slashCommands ?? const <SlashCommand>[])
        .where(
          (cmd) =>
              cmd.available &&
              (cmd.name.toLowerCase().contains(query) ||
                  cmd.description.toLowerCase().contains(query)),
        )
        .toList();

class SlashOverlayController extends ValueNotifier<ActiveSlashToken?> {
  SlashOverlayController() : super(null);
  late ValueChanged<SlashCommand> select;
  late VoidCallback dismiss;
}

class SlashOverlay extends StatelessWidget {
  const SlashOverlay({
    super.key,
    required this.controller,
    required this.catalog,
    required this.loading,
    required this.retry,
    required this.height,
  });
  final SlashOverlayController controller;
  final ControlCatalog? catalog;
  final bool loading;
  final VoidCallback retry;
  final double height;
  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: controller,
    builder: (context, token, _) {
      if (token == null || height < 40) return const SizedBox.shrink();
      final commands = matchingCommands(catalog, token.query);
      final empty = !(catalog?.slashCommands.any((c) => c.available) ?? false);
      return ConstrainedBox(
        constraints: BoxConstraints(maxHeight: height),
        child: commands.isNotEmpty
            ? SlashCommandDropdown(
                commands: commands,
                onSelect: controller.select,
                onDismiss: controller.dismiss,
                showHeader: height >= 84,
              )
            : SingleChildScrollView(
                child: loading && empty
                    ? SlashCommandLoadingBar(onDismiss: controller.dismiss)
                    : Material(
                        color: ConduitColors.surfaceElevated,
                        child: Row(
                          children: [
                            const SizedBox(width: 16),
                            Expanded(
                              child: Text(
                                empty ? '暂无可用命令' : '无匹配命令',
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            if (empty)
                              TextButton(
                                onPressed: retry,
                                child: const Text('重试'),
                              ),
                            IconButton(
                              onPressed: controller.dismiss,
                              icon: const Icon(Icons.close, size: 16),
                            ),
                          ],
                        ),
                      ),
              ),
      );
    },
  );
}

class SlashCommandLoadingBar extends StatelessWidget {
  const SlashCommandLoadingBar({super.key, required this.onDismiss});

  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('slash_command_loading'),
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      padding: const EdgeInsets.fromLTRB(12, 8, 6, 8),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
      ),
      child: Row(
        children: [
          const SizedBox(
            width: 13,
            height: 13,
            child: CircularProgressIndicator(
              strokeWidth: 1.8,
              color: ConduitColors.cyan,
            ),
          ),
          const SizedBox(width: 8),
          const Expanded(
            child: Text(
              '加载命令中...',
              style: TextStyle(
                fontSize: 12,
                color: ConduitColors.textSecondary,
              ),
            ),
          ),
          IconButton(
            key: const Key('slash_command_dismiss_button'),
            tooltip: '关闭',
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 26, minHeight: 26),
            iconSize: 16,
            onPressed: onDismiss,
            icon: const Icon(
              Icons.close_rounded,
              color: ConduitColors.textMuted,
            ),
          ),
        ],
      ),
    );
  }
}

class SlashCommandDropdown extends StatelessWidget {
  const SlashCommandDropdown({
    super.key,
    required this.commands,
    this.showHeader = true,
    required this.onSelect,
    required this.onDismiss,
  });

  final bool showHeader;
  final List<SlashCommand> commands;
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
        return '内置';
      case SlashCommandSource.SLASH_COMMAND_SOURCE_GATEWAY_BUILTIN:
        return '网关';
      default:
        return '命令';
    }
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('slash_command_overlay'),
      constraints: const BoxConstraints(maxHeight: 230),
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      decoration: BoxDecoration(
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: ConduitColors.borderStrong),
        boxShadow: const [
          BoxShadow(
            color: Colors.black45,
            blurRadius: 10,
            offset: Offset(0, -3),
          ),
        ],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (showHeader)
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 5, 6, 4),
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
                    key: const Key('slash_command_dismiss_button'),
                    tooltip: '关闭',
                    padding: EdgeInsets.zero,
                    constraints: const BoxConstraints(
                      minWidth: 26,
                      minHeight: 26,
                    ),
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
          const Divider(height: 1, color: ConduitColors.border),
          Flexible(
            child: ListView.separated(
              shrinkWrap: true,
              padding: const EdgeInsets.symmetric(vertical: 4),
              itemCount: commands.length,
              separatorBuilder: (_, _) =>
                  const Divider(height: 1, color: ConduitColors.border),
              itemBuilder: (_, idx) {
                final cmd = commands[idx];
                final isFirst = idx == 0;
                const srcColor = ConduitColors.accent;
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
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Flexible(
                                    child: Text(
                                      '/${cmd.name}',
                                      overflow: TextOverflow.ellipsis,
                                      maxLines: 1,
                                      style: ConduitTheme.monoStyle.copyWith(
                                        fontSize: 13,
                                        fontWeight: FontWeight.w700,
                                        color: ConduitColors.cyan,
                                      ),
                                    ),
                                  ),
                                  if (cmd.usageHint.isNotEmpty) ...[
                                    const SizedBox(width: 6),
                                    Flexible(
                                      child: Text(
                                        cmd.usageHint,
                                        style: ConduitTheme.monoStyle.copyWith(
                                          fontSize: 11,
                                          color: ConduitColors.textMuted,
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
                                  style: const TextStyle(
                                    fontSize: 11.5,
                                    color: ConduitColors.textSecondary,
                                  ),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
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
                            color: srcColor.withValues(alpha: 0.14),
                            borderRadius: BorderRadius.circular(5),
                          ),
                          child: Text(
                            _sourceLabel(cmd.source),
                            style: TextStyle(
                              fontSize: 10,
                              fontWeight: FontWeight.w600,
                              color: srcColor,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
