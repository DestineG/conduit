import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../core/conduit_scope.dart';
import '../../../core/intent/composer_local.dart';
import '../../../core/mirror/session_mirror.dart';
import '../../../gen/proto/conduit/v3/account.pb.dart';
import '../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../theme/conduit_theme.dart';
import 'file_preview_page.dart';
import 'queue_bar.dart';
import 'remote_image_gallery_page.dart';
import 'composer/composer_editor_draft.dart';
import 'composer/slash_token_menu.dart';
import 'composer/attachment_strip_controller.dart';
import 'composer/submit_queue_actions.dart';
import 'composer/composer_toolbar.dart';
export 'composer/slash_token_menu.dart';

class ReadOnlySubagentBar extends StatelessWidget {
  const ReadOnlySubagentBar({super.key});
  @override
  Widget build(BuildContext context) => const SafeArea(
    top: false,
    child: Padding(
      padding: EdgeInsets.all(10),
      child: Text('子代理会话 · 只读', key: Key('subagent_read_only')),
    ),
  );
}

/// Thin L3 Session Composer Panel:
/// - **NEVER** branches send vs enqueue on `phase == ...`! Primary send tap
///   ALWAYS sends `SubmitInput(SUBMIT_INPUT_MODE_AUTO)` so the gateway actor
///   atomically arbitrates execution vs queueing.
/// - Long-press send button opens explicit intent sheet (`ENQUEUE`, `STEER`
///   when `caps.steer == true`, `INTERRUPT_AND_SEND`).
/// - 800ms debounced `PutDraft` sync via [ComposerLocal] with IME composition
///   guard & non-destructive merge.
/// - Quota Exhausted one-tap switch recovery bar above the composer.
/// - Slash command autocomplete (Enter selects first match without sending).
/// - Multi-image & file upload with full-screen preview on pending/queued items.
class SessionComposerPanel extends StatefulWidget {
  const SessionComposerPanel({
    super.key,
    required this.scope,
    required this.sessionId,
    required this.mirror,
    required this.catalog,
    required this.promptController,
    required this.promptFocusNode,
    this.onEnsureCatalog,
  });

  final ConduitAppScope scope;
  final String sessionId;
  final SessionMirror mirror;
  final ControlCatalog? catalog;
  final TextEditingController promptController;
  final FocusNode promptFocusNode;
  final VoidCallback? onEnsureCatalog;

  @override
  State<SessionComposerPanel> createState() => _SessionComposerPanelState();
}

class _SessionComposerPanelState extends State<SessionComposerPanel>
    with
        ComposerEditorDraft,
        AttachmentStripController,
        SubmitQueueActions,
        ComposerToolbar {
  bool _queueExpanded = false;
  int _lastQueueCount = 0;
  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Listenable.merge([
        widget.mirror,
        widget.scope.directory,
        widget.scope.composer,
        widget.scope.accounts,
        widget.scope.notifications,
      ]),
      builder: (context, _) {
        if (widget.mirror.row?.kind == SessionKind.SESSION_KIND_SUBAGENT ||
            widget.scope.directory.sessionById(widget.sessionId)?.kind ==
                SessionKind.SESSION_KIND_SUBAGENT) {
          return const ReadOnlySubagentBar();
        }
        final detail = widget.mirror.detail;
        final row = detail?.hasRow() == true ? detail!.row : null;
        final caps = detail?.hasCapabilities() == true
            ? detail!.capabilities
            : null;
        final queue = widget.mirror.queue;
        final queueItems = queue?.items ?? const <QueueItem>[];
        if (queueItems.length > _lastQueueCount) {
          _queueExpanded = true;
        }
        _lastQueueCount = queueItems.length;

        final stagedAtts = widget.scope.composer.attachmentsFor(
          widget.sessionId,
        );
        final hasContent =
            widget.promptController.text.trim().isNotEmpty ||
            stagedAtts.isNotEmpty;

        // Authoritative server-computed 6-bit action_mask: zero phase== business branching!
        final actionMask = row?.actionMask ?? 0;
        final actionBlockReason = row?.actionBlockReason ?? '';
        final canInterrupt =
            (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value) !=
            0;
        final canSteer =
            (actionMask & SessionActionFlag.SESSION_ACTION_FLAG_STEER.value) !=
            0;
        final canEnqueue =
            (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_ENQUEUE.value) !=
            0;
        final canSendNow =
            row == null ||
            (actionMask &
                    SessionActionFlag.SESSION_ACTION_FLAG_SEND_NOW.value) !=
                0;
        final canDispatchNow =
            (actionMask &
                SessionActionFlag.SESSION_ACTION_FLAG_DISPATCH_NOW.value) !=
            0;
        final canInterruptAndSend =
            (actionMask &
                SessionActionFlag
                    .SESSION_ACTION_FLAG_INTERRUPT_AND_SEND
                    .value) !=
            0;
        final isReadOnlySession =
            (caps != null && !caps.sendMessage) ||
            (row != null &&
                row.section == DirectorySection.DIRECTORY_SECTION_READONLY) ||
            actionBlockReason.contains('只读');
        final hasPendingInput = (row?.pendingInputCount ?? 0) > 0;
        final isCancelling =
            row?.phase == SessionPhase.SESSION_PHASE_CANCELLING;
        final isUnknown = row?.phase == SessionPhase.SESSION_PHASE_UNKNOWN;
        final queuePaused = queue?.paused ?? false;
        final willDirectSteer =
            !canSendNow && canSteer && queueItems.isEmpty && !queuePaused;
        final showStopBtn = canInterrupt && !hasContent && !isCancelling;

        // Quota exhaustion suggestion bar
        final suggestion = detail?.hasAccountSwitchSuggestion() == true
            ? detail!.accountSwitchSuggestion
            : widget.scope.notifications
                  .latestQuotaSuggestionForSession(widget.sessionId)
                  ?.switchAccountSuggestion;
        final hasQuotaAttention =
            row != null &&
            (row.attentionFlags & AttentionFlag.ATTENTION_FLAG_QUOTA.value) !=
                0;

        final slashCandidates = slashMenuOpen
            ? filteredSlashCommands()
            : const <SlashCommand>[];

        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (slashMenuOpen && widget.catalog == null)
              SlashCommandLoadingBar(onDismiss: dismissSlashMenu)
            else if (slashMenuOpen && slashCandidates.isNotEmpty)
              SlashCommandDropdown(
                commands: slashCandidates,
                onSelect: selectSlashCommand,
                onDismiss: dismissSlashMenu,
              ),
            SafeArea(
              top: false,
              child: Container(
                color: ConduitColors.canvas,
                padding: const EdgeInsets.fromLTRB(12, 4, 12, 10),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (suggestion != null &&
                        suggestion.targetAccountId.isNotEmpty &&
                        (hasQuotaAttention ||
                            suggestion.summary.isNotEmpty)) ...[
                      _QuotaRecoveryBanner(
                        suggestion: suggestion,
                        loading: switchingSuggestedAccount,
                        onTap: () => oneTapSwitchAccount(suggestion),
                      ),
                      const SizedBox(height: 8),
                    ],
                    if (queueItems.isNotEmpty) ...[
                      MessageQueueBar(
                        items: queueItems,
                        paused: queue?.paused ?? false,
                        pausedReason: queue?.pausedReason ?? '',
                        expanded: _queueExpanded,
                        actionMask: actionMask,
                        actionBlockReason: actionBlockReason,
                        onToggleExpand: () =>
                            setState(() => _queueExpanded = !_queueExpanded),
                        onTogglePause: () {
                          unawaited(
                            runCommand(
                              'queue_pause',
                              () async {
                                await widget.scope.commands.setQueuePaused(
                                  sessionId: widget.sessionId,
                                  paused: !(queue?.paused ?? false),
                                );
                              },
                              errorPrefix: (queue?.paused ?? false)
                                  ? '恢复队列失败'
                                  : '暂停队列失败',
                            ),
                          );
                        },
                        onPullToDraft: (item) {
                          unawaited(
                            runCommand('pull_${item.itemId}', () async {
                              await widget.scope.commands.pullQueueItemToDraft(
                                sessionId: widget.sessionId,
                                itemId: item.itemId,
                              );
                            }, errorPrefix: '拉回编辑失败'),
                          );
                        },
                        onMoveUp: (item) {
                          final idx = queueItems.indexWhere(
                            (e) => e.itemId == item.itemId,
                          );
                          if (idx > 0 && queue != null) {
                            unawaited(
                              runCommand('move_${item.itemId}', () async {
                                await widget.scope.commands.moveQueueItem(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                  targetIndex: idx - 1,
                                  expectedQueueVersion: queue.version,
                                );
                              }, errorPrefix: '调整顺序失败'),
                            );
                          }
                        },
                        onMoveDown: (item) {
                          final idx = queueItems.indexWhere(
                            (e) => e.itemId == item.itemId,
                          );
                          if (idx >= 0 &&
                              idx < queueItems.length - 1 &&
                              queue != null) {
                            unawaited(
                              runCommand('move_${item.itemId}', () async {
                                await widget.scope.commands.moveQueueItem(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                  targetIndex: idx + 1,
                                  expectedQueueVersion: queue.version,
                                );
                              }, errorPrefix: '调整顺序失败'),
                            );
                          }
                        },
                        onFlushNow: (item) {
                          unawaited(
                            handleFlushQueueItem(
                              item,
                              canDispatchNow: canDispatchNow,
                              canSteer: canSteer,
                              canInterruptAndSend: canInterruptAndSend,
                              actionBlockReason: actionBlockReason,
                            ),
                          );
                        },
                        onRemove: (item) {
                          if (queue != null) {
                            unawaited(
                              runCommand('remove_${item.itemId}', () async {
                                await widget.scope.commands.removeQueueItem(
                                  sessionId: widget.sessionId,
                                  itemId: item.itemId,
                                  expectedQueueVersion: queue.version,
                                );
                              }, errorPrefix: '删除队列项失败'),
                            );
                          }
                        },
                        onConfirmResend: (item) {
                          unawaited(
                            runCommand('confirm_${item.itemId}', () async {
                              await widget.scope.commands
                                  .resolveDispatchConfirmation(
                                    sessionId: widget.sessionId,
                                    itemId: item.itemId,
                                    action: DispatchConfirmAction
                                        .DISPATCH_CONFIRM_ACTION_RESEND,
                                  );
                            }, errorPrefix: '重发失败'),
                          );
                        },
                        onConfirmDiscard: (item) {
                          unawaited(
                            runCommand('confirm_${item.itemId}', () async {
                              await widget.scope.commands
                                  .resolveDispatchConfirmation(
                                    sessionId: widget.sessionId,
                                    itemId: item.itemId,
                                    action: DispatchConfirmAction
                                        .DISPATCH_CONFIRM_ACTION_DISCARD,
                                  );
                            }, errorPrefix: '丢弃失败'),
                          );
                        },
                        onPreviewAttachments: (atts, initialIndex) {
                          final imgs = atts.where((a) => a.isImage).toList();
                          if (imgs.isNotEmpty) {
                            Navigator.of(context).push(
                              MaterialPageRoute<void>(
                                builder: (_) => RemoteImageGalleryPage(
                                  media: widget.scope.vfs,
                                  sessionId: widget.sessionId,
                                  images: imgs
                                      .map(GalleryImageItem.fromAttachmentRef)
                                      .toList(),
                                  initialIndex: initialIndex.clamp(
                                    0,
                                    imgs.length - 1,
                                  ),
                                ),
                              ),
                            );
                            return;
                          }
                          final first = atts.first;
                          final target = first.filePath.isNotEmpty
                              ? first.filePath
                              : first.filename;
                          if (target.isEmpty) return;
                          Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => FilePreviewPage(
                                media: widget.scope.vfs,
                                sessionId: widget.sessionId,
                                filePath: target,
                              ),
                            ),
                          );
                        },
                      ),
                      const SizedBox(height: 6),
                    ],
                    // Unified Rounded-20 Dark Composer Card
                    Container(
                      key: const Key('unified_composer_card'),
                      decoration: BoxDecoration(
                        color: ConduitColors.surfaceElevated,
                        borderRadius: BorderRadius.circular(20),
                        border: Border.all(
                          color: ConduitColors.border,
                          width: 1,
                        ),
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (stagedAtts.isNotEmpty)
                            Padding(
                              padding: const EdgeInsets.fromLTRB(10, 10, 10, 2),
                              child: SizedBox(
                                height: 60,
                                child: ListView.separated(
                                  scrollDirection: Axis.horizontal,
                                  itemCount: stagedAtts.length,
                                  separatorBuilder: (_, _) =>
                                      const SizedBox(width: 8),
                                  itemBuilder: (_, idx) {
                                    final att = stagedAtts[idx];
                                    return PendingAttachmentChip(
                                      attachment: att,
                                      onTap: () =>
                                          previewPendingAttachment(att),
                                      onRemove: () => widget.scope.composer
                                          .removeAttachment(
                                            widget.sessionId,
                                            att.id,
                                          ),
                                    );
                                  },
                                ),
                              ),
                            ),
                          Focus(
                            onKeyEvent: (_, event) {
                              if (event is KeyDownEvent &&
                                  event.logicalKey ==
                                      LogicalKeyboardKey.enter &&
                                  slashMenuOpen &&
                                  slashCandidates.isNotEmpty) {
                                unawaited(
                                  selectSlashCommand(slashCandidates.first),
                                );
                                return KeyEventResult.handled;
                              }
                              return KeyEventResult.ignored;
                            },
                            child: TextField(
                              key: const Key('prompt_input_field'),
                              controller: widget.promptController,
                              focusNode: widget.promptFocusNode,
                              enabled: !isReadOnlySession,
                              maxLines: 6,
                              minLines: 1,
                              textInputAction: TextInputAction.newline,
                              style: const TextStyle(
                                fontSize: 14.5,
                                color: ConduitColors.textPrimary,
                                height: 1.4,
                              ),
                              decoration: InputDecoration(
                                hintText: isReadOnlySession
                                    ? (actionBlockReason.isNotEmpty
                                          ? actionBlockReason
                                          : '当前会话仅支持只读查看')
                                    : (hasPendingInput
                                          ? '请在上方查看待处理问题…'
                                          : (isUnknown
                                                ? '桌面端未连接，消息将自动排队…'
                                                : (willDirectSteer
                                                      ? '对话运行中，点击直接补充发送（长按可暂存队列）'
                                                      : '输入指令，或输入 / 查看命令...'))),
                                hintStyle: TextStyle(
                                  color: hasPendingInput
                                      ? ConduitColors.cyan
                                      : (isUnknown
                                            ? ConduitColors.amber.withValues(
                                                alpha: 0.75,
                                              )
                                            : (willDirectSteer
                                                  ? ConduitColors.emerald
                                                        .withValues(alpha: 0.8)
                                                  : ConduitColors.textMuted)),
                                  fontSize: 14,
                                ),
                                filled: false,
                                isDense: true,
                                border: InputBorder.none,
                                enabledBorder: InputBorder.none,
                                focusedBorder: InputBorder.none,
                                contentPadding: const EdgeInsets.fromLTRB(
                                  14,
                                  11,
                                  14,
                                  5,
                                ),
                              ),
                            ),
                          ),
                          buildToolbar(
                            isReadOnlySession: isReadOnlySession,
                            canInterrupt: canInterrupt,
                            canSteer: canSteer,
                            canEnqueue: canEnqueue,
                            canSendNow: canSendNow,
                            canDispatchNow: canDispatchNow,
                            canInterruptAndSend: canInterruptAndSend,
                            isCancelling: isCancelling,
                            showStopBtn: showStopBtn,
                            hasContent: hasContent,
                            hasPendingInput: hasPendingInput,
                            willDirectSteer: willDirectSteer,
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}

class _QuotaRecoveryBanner extends StatelessWidget {
  const _QuotaRecoveryBanner({
    required this.suggestion,
    required this.loading,
    required this.onTap,
  });

  final AccountSwitchSuggestion suggestion;
  final bool loading;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('quota_recovery_banner'),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: ConduitColors.amber.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.amber.withValues(alpha: 0.5)),
      ),
      child: Row(
        children: [
          const Icon(Icons.bolt_rounded, size: 16, color: ConduitColors.amber),
          const SizedBox(width: 6),
          Expanded(
            child: Text(
              suggestion.summary.isNotEmpty
                  ? suggestion.summary
                  : '当前账号额度受限 · 一键切至 ${suggestion.targetAccountLabel} 继续',
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: ConduitColors.amber,
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ),
          ),
          const SizedBox(width: 8),
          FilledButton(
            key: const Key('quota_recovery_switch_button'),
            onPressed: loading ? null : onTap,
            style: FilledButton.styleFrom(
              backgroundColor: ConduitColors.amber,
              foregroundColor: Colors.black,
              visualDensity: VisualDensity.compact,
              padding: const EdgeInsets.symmetric(horizontal: 10),
            ),
            child: loading
                ? const SizedBox(
                    width: 13,
                    height: 13,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: Colors.black,
                    ),
                  )
                : const Text(
                    '一键切换',
                    style: TextStyle(
                      fontSize: 11.5,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
          ),
        ],
      ),
    );
  }
}
