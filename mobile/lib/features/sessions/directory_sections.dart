import 'package:material_ui/material_ui.dart';

import '../../core/link/link_store.dart';
import '../../core/mirror/directory_mirror.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import 'session_actions_sheet.dart';
import 'sessions_page.dart';
import 'workspace_folder.dart';
import 'session_row_card.dart';

mixin DirectorySections on State<SessionsPage> {
  bool _backgroundExpanded = false;
  TextEditingController get searchCtrl;
  bool get searchOpen;
  void openSession(String sessionId);
  Future<void> openCreateSheet();
  Widget buildBody(
    BuildContext context,
    LinkStore link,
    DirectoryMirror dir,
    bool showAccountBadge,
  ) {
    if (!dir.hasSnapshot && dir.preview.isNotEmpty) {
      return ListView(
        children: [
          const ListTile(
            leading: Icon(Icons.lock_outline),
            title: Text('上次同步 · 只读'),
          ),
          for (final row in dir.preview)
            ListTile(
              title: Text(row.title.isEmpty ? '未命名会话' : row.title),
              subtitle: Text(
                [
                  row.workspaceName,
                  row.agentId,
                ].where((s) => s.isNotEmpty).join(' · '),
              ),
              trailing: row.pinned ? const Icon(Icons.push_pin_outlined) : null,
            ),
        ],
      );
    }
    final isSyncingInitial =
        !dir.hasSnapshot &&
        link.activeHost != null &&
        (link.isConnected ||
            link.status == ConnectionStatus.connecting ||
            link.status == ConnectionStatus.handshaking ||
            link.status == ConnectionStatus.reconnecting);
    if (isSyncingInitial) {
      return ListView(
        key: const Key('sessions_initial_sync_loading'),
        padding: const EdgeInsets.all(28),
        children: [
          SizedBox(height: 88),
          Center(
            child: SizedBox(
              width: 24,
              height: 24,
              child: CircularProgressIndicator(
                strokeWidth: 2.2,
                color: context.palette.cyan,
              ),
            ),
          ),
          SizedBox(height: 14),
          Text(
            '正在同步会话列表…',
            textAlign: TextAlign.center,
            style: TextStyle(
              fontSize: 13.5,
              color: context.palette.textSecondary,
            ),
          ),
        ],
      );
    }

    if (!link.isConnected && !dir.hasSnapshot) {
      return ListView(
        padding: const EdgeInsets.all(28),
        children: [
          const SizedBox(height: 64),
          Icon(
            Icons.cloud_off_rounded,
            size: 44,
            color: context.palette.textMuted,
          ),
          const SizedBox(height: 12),
          Text(
            link.error ?? '尚未连接到电脑端 Conduit 网关',
            textAlign: TextAlign.center,
            style: TextStyle(
              fontSize: 14,
              color: context.palette.textSecondary,
            ),
          ),
          const SizedBox(height: 16),
          Center(
            child: FilledButton.icon(
              onPressed: widget.onOpenPairing,
              icon: const Icon(Icons.qr_code_scanner_rounded, size: 18),
              label: const Text('前往配对 / 连接'),
            ),
          ),
        ],
      );
    }

    if (searchOpen && searchCtrl.text.trim().isNotEmpty) {
      final matches = dir.searchSessions(searchCtrl.text);
      if (matches.isEmpty) {
        return Center(
          child: Text(
            '没有匹配的会话',
            style: TextStyle(color: context.palette.textMuted),
          ),
        );
      }
      return ConduitScrollbar(
        child: ListView.separated(
          padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
          itemCount: matches.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (_, idx) => SessionRowCard(
            row: matches[idx],
            showAccountBadge: showAccountBadge,
            onTap: () => openSession(matches[idx].sessionId),
            onLongPress: () => showSessionActionsSheet(
              context: context,
              scope: widget.scope,
              row: matches[idx],
            ),
          ),
        ),
      );
    }

    if (dir.showArchived) {
      final archived = dir.archivedSessions;
      return ConduitScrollbar(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
          children: [
            ArchivedBanner(onExit: () => dir.setShowArchived(false)),
            const SizedBox(height: 10),
            if (archived.isEmpty)
              Padding(
                padding: EdgeInsets.only(top: 40),
                child: Center(
                  child: Text(
                    '暂无已归档会话',
                    style: TextStyle(color: context.palette.textMuted),
                  ),
                ),
              )
            else
              for (final row in archived)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: SessionRowCard(
                    row: row,
                    showAccountBadge: showAccountBadge,
                    onTap: () => openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
          ],
        ),
      );
    }

    final attention = dir.attentionSessions;
    final pinned = dir.pinnedSessions;
    final recentActive = dir.recentActiveSessions();
    final workspaces = dir.workspaceGroups;
    final unscoped = dir.unscopedSessions;
    final background = [...dir.backgroundSessions, ...dir.readonlySessions];

    final needsActionCount = attention.where((r) {
      return r.pendingApprovalCount > 0 ||
          r.pendingInputCount > 0 ||
          (r.attentionFlags &
                  (AttentionFlag.ATTENTION_FLAG_APPROVAL.value |
                      AttentionFlag.ATTENTION_FLAG_INPUT.value |
                      AttentionFlag.ATTENTION_FLAG_NEEDS_CONFIRM.value |
                      AttentionFlag.ATTENTION_FLAG_AUTH_REQUIRED.value |
                      AttentionFlag.ATTENTION_FLAG_ERROR.value |
                      AttentionFlag.ATTENTION_FLAG_QUOTA.value)) !=
              0;
    }).length;

    final allEmpty =
        attention.isEmpty &&
        pinned.isEmpty &&
        workspaces.isEmpty &&
        unscoped.isEmpty &&
        background.isEmpty;

    if (allEmpty) {
      return ListView(
        padding: const EdgeInsets.all(28),
        children: [
          const SizedBox(height: 64),
          Icon(
            Icons.chat_bubble_outline_rounded,
            size: 40,
            color: context.palette.textMuted,
          ),
          const SizedBox(height: 10),
          Text(
            '暂无活跃会话',
            textAlign: TextAlign.center,
            style: TextStyle(
              color: context.palette.textSecondary,
              fontSize: 14,
            ),
          ),
          const SizedBox(height: 14),
          Center(
            child: FilledButton.icon(
              onPressed: link.isConnected ? openCreateSheet : null,
              icon: const Icon(Icons.add_rounded, size: 18),
              label: const Text('新建会话'),
            ),
          ),
        ],
      );
    }

    return ConduitScrollbar(
      child: ListView(
        key: const Key('sessions_directory_list'),
        padding: const EdgeInsets.fromLTRB(14, 10, 14, 28),
        children: [
          // Section 1: Running / Needs Attention (calm cyan accent, always expanded)
          if (attention.isNotEmpty) ...[
            SectionHeader(
              key: const Key('section_header_attention'),
              title: needsActionCount > 0
                  ? '⚡ 运行中 · $needsActionCount 待处理'
                  : '⚡ 运行中',
              count: attention.length,
              accent: context.palette.cyan,
            ),
            const SizedBox(height: 8),
            for (final row in attention)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 2: Pinned
          if (pinned.isNotEmpty) ...[
            SectionHeader(
              key: const Key('section_header_pinned'),
              title: '📌 已置顶',
              count: pinned.length,
              accent: context.palette.accent,
            ),
            const SizedBox(height: 8),
            for (final row in pinned)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 2.5: Recently Active Top 5 (72h, collapsible, mutually exclusive with Running & Pinned)
          if (recentActive.isNotEmpty) ...[
            InkWell(
              key: const Key('section_header_recent'),
              borderRadius: BorderRadius.circular(8),
              onTap: () => widget.scope.prefs.toggleRecentActiveExpanded(),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 2),
                child: Row(
                  children: [
                    SectionHeader(
                      title: '🕒 最近活跃',
                      count: recentActive.length,
                      accent: context.palette.textSecondary,
                    ),
                    const Spacer(),
                    Icon(
                      widget.scope.prefs.recentActiveExpanded
                          ? Icons.expand_less_rounded
                          : Icons.expand_more_rounded,
                      size: 18,
                      color: context.palette.textMuted,
                    ),
                  ],
                ),
              ),
            ),
            if (widget.scope.prefs.recentActiveExpanded) ...[
              const SizedBox(height: 8),
              for (final row in recentActive)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: SessionRowCard(
                    key: Key('recent_session_card_${row.sessionId}'),
                    row: row,
                    showAccountBadge: showAccountBadge,
                    showWorkspaceBadge: true,
                    onTap: () => openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
            ],
            const SizedBox(height: 10),
          ],

          // Section 3: Workspaces (collapsed by default!)
          if (workspaces.isNotEmpty) ...[
            SectionHeader(
              key: const Key('section_header_workspace'),
              title: '📁 项目',
              count: workspaces.length,
              accent: context.palette.cyan,
            ),
            const SizedBox(height: 8),
            for (final group in workspaces)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: WorkspaceFolderCard(
                  group: group,
                  expanded: widget.scope.prefs.isWorkspaceExpanded(
                    group.workspace.workspaceId,
                  ),
                  showAccountBadge: showAccountBadge,
                  onToggle: () => widget.scope.prefs.toggleWorkspaceExpanded(
                    group.workspace.workspaceId,
                  ),
                  onOpenSession: openSession,
                  onLongPressSession: (r) => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: r,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Section 4: Unscoped / Standalone
          if (unscoped.isNotEmpty) ...[
            SectionHeader(
              key: const Key('section_header_unscoped'),
              title: '💬 独立对话',
              count: unscoped.length,
              accent: context.palette.textSecondary,
            ),
            const SizedBox(height: 8),
            for (final row in unscoped)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: SessionRowCard(
                  row: row,
                  showAccountBadge: showAccountBadge,
                  onTap: () => openSession(row.sessionId),
                  onLongPress: () => showSessionActionsSheet(
                    context: context,
                    scope: widget.scope,
                    row: row,
                  ),
                ),
              ),
            const SizedBox(height: 10),
          ],

          // Optional collapsible background/system section
          if (background.isNotEmpty) ...[
            InkWell(
              borderRadius: BorderRadius.circular(10),
              onTap: () =>
                  setState(() => _backgroundExpanded = !_backgroundExpanded),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 2),
                child: Row(
                  children: [
                    Icon(
                      _backgroundExpanded
                          ? Icons.expand_less_rounded
                          : Icons.expand_more_rounded,
                      size: 18,
                      color: context.palette.textMuted,
                    ),
                    const SizedBox(width: 6),
                    Text(
                      '后台与系统会话 (${background.length})',
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: context.palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
            ),
            if (_backgroundExpanded) ...[
              const SizedBox(height: 6),
              for (final row in background)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: SessionRowCard(
                    row: row,
                    showAccountBadge: showAccountBadge,
                    onTap: () => openSession(row.sessionId),
                    onLongPress: () => showSessionActionsSheet(
                      context: context,
                      scope: widget.scope,
                      row: row,
                    ),
                  ),
                ),
            ],
          ],

          // Archived toggle footer
          Center(
            child: TextButton.icon(
              onPressed: () => dir.setShowArchived(true),
              icon: const Icon(Icons.archive_outlined, size: 15),
              label: const Text('查看已归档会话', style: TextStyle(fontSize: 12)),
              style: TextButton.styleFrom(
                foregroundColor: context.palette.textMuted,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class SectionHeader extends StatelessWidget {
  const SectionHeader({
    super.key,
    required this.title,
    required this.count,
    required this.accent,
  });

  final String title;
  final int count;
  final Color accent;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Text(
          title,
          style: TextStyle(
            fontSize: 12.5,
            fontWeight: FontWeight.w700,
            color: accent,
          ),
        ),
        const SizedBox(width: 6),
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
          decoration: BoxDecoration(
            color: accent.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(999),
          ),
          child: Text(
            '$count',
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 10.5,
              fontWeight: FontWeight.w700,
              color: accent,
            ),
          ),
        ),
      ],
    );
  }
}
