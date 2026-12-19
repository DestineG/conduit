import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart' show listEquals;
import 'package:material_ui/material_ui.dart';

import '../../../../core/intent/composer_local.dart';
import '../../../../core/link/rpc_exception.dart';
import '../../../../gen/proto/conduit/v3/account.pb.dart';
import '../../../../gen/proto/conduit/v3/command.pb.dart';
import '../../../../gen/proto/conduit/v3/event.pb.dart';
import '../../../../gen/proto/conduit/v3/session.pb.dart';
import '../../../../theme/conduit_theme.dart';
import '../../../../widgets/conduit_sheet.dart';
import '../../../../widgets/conduit_snackbar.dart';
import '../../../accounts/account_switch_sheet.dart';
import '../composer_panel.dart';
import 'attachment_strip_controller.dart';
import 'composer_editor_draft.dart';

mixin SubmitQueueActions
    on
        State<SessionComposerPanel>,
        ComposerEditorDraft,
        AttachmentStripController {
  bool submitting = false;
  bool cancellingRequest = false;
  bool switchingSuggestedAccount = false;
  Future<void> submitWithMode(SubmitInputMode mode) async {
    if (submitting) return;
    final text = widget.promptController.text.trim();
    final atts = List.of(widget.scope.composer.attachmentsFor(widget.sessionId));
    if (text.isEmpty && atts.isEmpty) return;

    final originalRawText = widget.promptController.text;
    final originalAtts = List<LocalPendingAttachment>.from(atts);

    setState(() => submitting = true);
    final messenger = ScaffoldMessenger.of(context);
    final composer = widget.scope.composer;
    final sid = widget.sessionId;
    int? postClearGen;
    try {
      // Ensure all pending files are uploaded before submitting (awaiting any in-flight uploadFuture).
      for (final att in atts) {
        if (!att.isUploaded) {
          if (att.uploadFuture != null) {
            await att.uploadFuture;
          }
          if (!att.isUploaded && att.file != null) {
            await uploadStagedAttachment(att);
          }
          if (!att.isUploaded) {
            throw StateError('附件「${att.filename}」上传失败，请重试');
          }
        }
      }

      final refs = atts.map((a) => a.toAttachmentRef()).toList();
      final localPreviewFiles = <String, File>{};
      for (final a in atts) {
        final f = a.file;
        if (f == null) continue;
        if (a.uploadedBlobId != null && a.uploadedBlobId!.isNotEmpty) {
          localPreviewFiles[a.uploadedBlobId!] = f;
        }
        if (a.remoteFilePath != null && a.remoteFilePath!.isNotEmpty) {
          localPreviewFiles[a.remoteFilePath!] = f;
        }
        if (a.filename.isNotEmpty) {
          localPreviewFiles.putIfAbsent(a.filename, () => f);
        }
      }
      await composer.prepareForSubmit(sid);
      if (!mounted ||
          widget.sessionId != sid ||
          widget.promptController.text != originalRawText ||
          !listEquals(atts, composer.attachmentsFor(sid))) {
        return;
      }
      final baseRev = composer.adoptedBaseRevFor(sid);

      // Clear local composer immediately so user feels instant responsiveness;
      // IntentLedger renders the ghost bubble while RPC completes.
      clearSubmittedEditor();
      widget.scope.composer.clearLocal(sid);
      postClearGen = composer.editGenFor(sid);

      final resp = await widget.scope.commands.submitToSession(
        sessionId: sid,
        text: text,
        attachments: refs,
        localPreviewFiles: localPreviewFiles,
        mode: mode,
        baseDraftRev: baseRev,
        clearDraft: true,
      );
      if (mounted) {
        if (resp.downgraded) {
          if (resp.disposition == SubmitDisposition.SUBMIT_DISPOSITION_QUEUED) {
            showConduitSnackBar(
              messenger,
              '原轮次已变更，已转为排入队列第 #${resp.queuePosition + 1} 位',
            );
          } else if (resp.disposition ==
              SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING) {
            showConduitSnackBar(messenger, '原轮次已结束，已转为直接发送');
          }
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_QUEUED) {
          if (mode == SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND) {
            final headFlush =
                resp.hasQueue() &&
                resp.queue.items.isNotEmpty &&
                resp.queue.items.first.flushOnIdle &&
                resp.queuePosition == 0;
            showConduitSnackBar(
              messenger,
              headFlush
                  ? '正在中断当前回复，停止后将立即发出'
                  : '正在中断上一轮，本条已排在第 #${resp.queuePosition + 1} 位',
            );
          } else {
            showConduitSnackBar(
              messenger,
              '已排入队列第 #${resp.queuePosition + 1} 位',
            );
          }
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_STEERED) {
          showConduitSnackBar(messenger, '已直接发送至当前对话');
        } else if (resp.disposition ==
            SubmitDisposition.SUBMIT_DISPOSITION_INPUT_ANSWERED) {
          showConduitSnackBar(messenger, '已提交回复');
        }
      }
    } catch (e) {
      if (mounted) {
        if (widget.sessionId == sid &&
            composer.editGenFor(sid) == postClearGen &&
            widget.promptController.text.isEmpty &&
            composer.attachmentsFor(sid).isEmpty) {
          if (originalRawText.isNotEmpty) {
            widget.promptController.value = TextEditingValue(
              text: originalRawText,
              selection: TextSelection.collapsed(
                offset: originalRawText.length,
              ),
            );
          }
          if (originalAtts.isNotEmpty) {
            widget.scope.composer.addAttachments(
              widget.sessionId,
              originalAtts,
            );
          }
        }
        final msg = e is ConduitRpcException ? e.message : '$e';
        showConduitSnackBar(messenger, '发送失败: $msg');
      }
    } finally {
      composer.finishSubmit(sid);
      if (mounted) setState(() => submitting = false);
    }
  }

  Future<void> showExplicitSubmitModeSheet({
    required bool canEnqueue,
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
  }) async {
    FocusManager.instance.primaryFocus?.unfocus();

    final mode = await showModalBottomSheet<SubmitInputMode>(
      context: context,
      barrierColor: context.palette.scrim,
      builder: (ctx) => ConduitSheetFrame(
        child: SingleChildScrollView(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 10, 12, 12),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (canDispatchNow)
                  ListTile(
                    key: const Key('submit_mode_dispatch_now'),
                    leading: Icon(
                      Icons.send_rounded,
                      color: ctx.palette.accent,
                    ),
                    title: const Text('立即发送（跳过排队 / 不等子代理）'),
                    subtitle: const Text(
                      '主对话当前空闲，直接向主会话发出本条指令',
                      style: TextStyle(fontSize: 12),
                    ),
                    onTap: () => Navigator.of(ctx)
                        .pop(SubmitInputMode.SUBMIT_INPUT_MODE_DISPATCH_NOW),
                  ),
                if (canSteer)
                  ListTile(
                    key: const Key('submit_mode_steer'),
                    leading: Icon(
                      Icons.bolt_rounded,
                      color: ctx.palette.emerald,
                    ),
                    title: const Text('运行中直接发送'),
                    subtitle: const Text(
                      '不中断当前轮次，直接向正在执行的对话补充指令',
                      style: TextStyle(fontSize: 12),
                    ),
                    onTap: () =>
                        Navigator.of(ctx)
                            .pop(SubmitInputMode.SUBMIT_INPUT_MODE_STEER),
                  ),
                if (canInterruptAndSend)
                  ListTile(
                    key: const Key('submit_mode_interrupt'),
                    leading: Icon(
                      Icons.flash_on_rounded,
                      color: ctx.palette.amber,
                    ),
                    title: const Text('中断当前并立即发送'),
                    subtitle: const Text(
                      '立即取消当前运行轮次并执行本条指令',
                      style: TextStyle(fontSize: 12),
                    ),
                    onTap: () => Navigator.of(
                      ctx,
                    ).pop(SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND),
                  ),
                if (canEnqueue)
                  ListTile(
                    key: const Key('submit_mode_enqueue'),
                    leading: Icon(
                      Icons.playlist_add_rounded,
                      color: ctx.palette.cyan,
                    ),
                    title: const Text('暂存到待发队列'),
                    subtitle: const Text(
                      '固定排入待发队列，按顺序执行',
                      style: TextStyle(fontSize: 12),
                    ),
                    onTap: () =>
                        Navigator.of(ctx)
                            .pop(SubmitInputMode.SUBMIT_INPUT_MODE_ENQUEUE),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
    FocusManager.instance.primaryFocus?.unfocus();
    if (!mounted || mode == null) return;
    await submitWithMode(mode);
  }

  Future<void> handleFlushQueueItem(
    QueueItem item, {
    required bool canDispatchNow,
    required bool canSteer,
    required bool canInterruptAndSend,
    required String actionBlockReason,
  }) async {
    if (canDispatchNow) {
      await runCommand('flush_${item.itemId}', () async {
        await widget.scope.commands.flushQueueItem(
          sessionId: widget.sessionId,
          itemId: item.itemId,
          mode: SubmitInputMode.SUBMIT_INPUT_MODE_DISPATCH_NOW,
        );
      }, errorPrefix: '立即发送失败');
      return;
    }

    if (canSteer) {
      await runCommand('flush_${item.itemId}', () async {
        final messenger = ScaffoldMessenger.of(context);
        await widget.scope.commands.flushQueueItem(
          sessionId: widget.sessionId,
          itemId: item.itemId,
          mode: SubmitInputMode.SUBMIT_INPUT_MODE_STEER,
        );
        if (mounted) {
          showConduitSnackBar(messenger, '已直接发送至当前对话');
        }
      }, errorPrefix: '直接发送失败');
      return;
    }

    if (canInterruptAndSend) {
      FocusManager.instance.primaryFocus?.unfocus();
      final confirmed = await showModalBottomSheet<bool>(
        context: context,
        barrierColor: context.palette.scrim,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
          side: BorderSide(color: context.palette.borderStrong),
        ),
        builder: (ctx) => SafeArea(
          top: false,
          child: Padding(
            key: const Key('confirm_interrupt_flush_sheet'),
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Center(
                  child: Container(
                    width: 36,
                    height: 4,
                    margin: const EdgeInsets.only(bottom: 12),
                    decoration: BoxDecoration(
                      color: ctx.palette.borderStrong,
                      borderRadius: BorderRadius.circular(999),
                    ),
                  ),
                ),
                Text(
                  '主对话正在回复中',
                  style: TextStyle(
                    fontSize: 15.5,
                    fontWeight: FontWeight.w700,
                    color: ctx.palette.textPrimary,
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  '是否中断当前回复并在停止后立即发送这条排队消息？队列中的附件与顺序不会丢失。',
                  style: TextStyle(
                    fontSize: 12.5,
                    color: ctx.palette.textSecondary,
                    height: 1.4,
                  ),
                ),
                const SizedBox(height: 14),
                Row(
                  children: [
                    Expanded(
                      child: OutlinedButton(
                        onPressed: () => Navigator.of(ctx).pop(false),
                        child: const Text('继续排队'),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: FilledButton(
                        key: const Key('confirm_interrupt_flush_button'),
                        style: FilledButton.styleFrom(
                          backgroundColor: ctx.palette.amber,
                          foregroundColor: ctx.palette.ctaForeground,
                        ),
                        onPressed: () => Navigator.of(ctx).pop(true),
                        child: const Text(
                          '中断当前回复并立即发送',
                          style: TextStyle(fontWeight: FontWeight.w700),
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      );
      if (confirmed != true || !mounted) return;
      await runCommand('flush_${item.itemId}', () async {
        final messenger = ScaffoldMessenger.of(context);
        final resp = await widget.scope.commands.flushQueueItem(
          sessionId: widget.sessionId,
          itemId: item.itemId,
          mode: SubmitInputMode.SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND,
        );
        if (mounted) {
          showConduitSnackBar(
            messenger,
            resp.disposition == SubmitDisposition.SUBMIT_DISPOSITION_DISPATCHING
                ? '已立即发送'
                : '正在中断当前回复，停止后将立即发出',
          );
        }
      }, errorPrefix: '中断并发送失败');
      return;
    }

    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      actionBlockReason.isNotEmpty
          ? actionBlockReason
          : '当前状态暂无法立即发送，恢复后将自动按序发出',
    );
  }

  Future<void> handleCancelTurn() async {
    if (cancellingRequest) return;
    setState(() => cancellingRequest = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.scope.commands.cancelTurn(widget.sessionId);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(messenger, '停止失败: $e');
      }
    } finally {
      if (mounted) setState(() => cancellingRequest = false);
    }
  }

  Future<void> oneTapSwitchAccount(AccountSwitchSuggestion suggestion) async {
    if (switchingSuggestedAccount) return;
    setState(() => switchingSuggestedAccount = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      final target = widget.scope.accounts.accountById(
        suggestion.targetAccountId,
      );
      if (target == null) {
        showConduitSnackBar(messenger, '目标配置已不可用');
        return;
      }
      final detail = widget.mirror.detail;
      final mask = detail?.row.actionMask ?? 0;
      final busy =
          (mask &
              (SessionActionFlag.SESSION_ACTION_FLAG_INTERRUPT.value |
                  SessionActionFlag.SESSION_ACTION_FLAG_STEER.value)) !=
          0;
      final confirmed = await confirmSwitchAccountTarget(
        context,
        target,
        isBusy: busy,
        fallbackMode: detail?.capabilities.accountSwitchMode,
      );
      if (!mounted || !confirmed) return;
      final resp = await widget.scope.commands.switchSessionAccount(
        sessionId: widget.sessionId,
        targetAccountId: suggestion.targetAccountId,
        mode: SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
        autoResumeQueue: true,
      );
      if (mounted) {
        showConduitSnackBar(
          messenger,
          resp.notice.isNotEmpty
              ? resp.notice
              : '已切至「${suggestion.targetAccountLabel}」继续执行',
        );
      }
    } catch (e) {
      if (mounted) showConduitSnackBar(messenger, '一键切号失败: $e');
    } finally {
      if (mounted) setState(() => switchingSuggestedAccount = false);
    }
  }
}
