import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_controller.dart';
import '../../core/state/session_timeline_state.dart';
import '../../core/transport/conduit_connection.dart';
import '../../gen/proto/conduit/v1/approval.pb.dart';
import '../../gen/proto/conduit/v1/control.pb.dart';
import '../../gen/proto/conduit/v1/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_scrollbar.dart';
import '../../widgets/conduit_snackbar.dart';
import '../controls/control_bar.dart';
import '../sessions/session_actions_sheet.dart';
import '../swarm/swarm_panel_page.dart';
import 'widgets/approval_card.dart';
import 'widgets/file_preview_page.dart';
import 'widgets/timeline_widgets.dart';

/// Live session detail screen featuring:
/// - Multi-frame convergent scroll-to-bottom (eliminating SliverList lazy-layout drift)
/// - Zero-jitter upward history pagination via `CustomScrollView(center: _centerKey)`
/// - Collapsible intermediate step groups (`>=2` consecutive completed Thinking/ToolCall/Terminal)
/// - Capability-driven session management menu (`⋮`)
class SessionDetailPage extends StatefulWidget {
  const SessionDetailPage({
    super.key,
    required this.controller,
    required this.sessionId,
  });

  final ConduitController controller;
  final String sessionId;

  @override
  State<SessionDetailPage> createState() => _SessionDetailPageState();
}

class _SessionDetailPageState extends State<SessionDetailPage> {
  final ScrollController _scrollController = ScrollController();
  final TextEditingController _promptController = TextEditingController();
  final Key _centerKey = UniqueKey();

  bool _stickToBottom = true;
  bool _hasUnreadBelow = false;
  bool _sendingPrompt = false;
  bool _initialScrollSettled = false;
  bool _isAutoScrollingToBottom = false;
  int _scrollGeneration = 0;
  int _lastObservedLiveHash = 0;

  static final RegExp _slashTokenPattern =
      RegExp(r'(?:^|[\s\n])([/／][^\s\n]*)$');
  static final RegExp _leadingSlashPrefixPattern =
      RegExp(r'^[/／][^\s\n]+\s+');

  bool _slashMenuOpen = false;
  String _slashQuery = '';
  int? _slashTokenStart;
  int? _slashTokenEnd;
  bool _suppressNextSlashTrigger = false;
  Timer? _draftDebounceTimer;
  ModelSelection? _pendingNextTurnModel;
  final List<SettingValue> _pendingNextTurnSettings = [];
  String _lastCatalogKey = '';
  final List<_PendingAttachment> _pendingAttachments = [];
  final ImagePicker _imagePicker = ImagePicker();
  late final FocusNode _promptFocusNode;
  bool _queueExpanded = false;
  bool _queueManuallyCollapsed = false;
  int _lastKnownQueueCount = -1;
  SessionStatus? _lastObservedStatus;
  String? _uploadProgressLabel;
  bool _awaitingInitialBottomReveal = true;
  Timer? _initialRevealTimer;

  void _revealInitialTimeline() {
    _initialRevealTimer?.cancel();
    _initialRevealTimer = null;
    if (!_awaitingInitialBottomReveal) return;
    if (mounted) {
      setState(() => _awaitingInitialBottomReveal = false);
    } else {
      _awaitingInitialBottomReveal = false;
    }
  }

  void _unfocusKeyboard() {
    FocusManager.instance.primaryFocus?.unfocus();
  }

  List<SlashCommand> _currentSlashCandidates() {
    if (!_slashMenuOpen) return const [];
    final session = widget.controller.timelineFor(widget.sessionId).session ??
        widget.controller.sessionById(widget.sessionId);
    if (session == null) return const [];
    final cat = widget.controller.cachedControlCatalog(
      session.agentId,
      sessionId: session.sessionId,
      workspaceRoot: session.workspaceRoot,
    );
    if (cat == null || cat.slashCommands.isEmpty) return const [];
    return SlashCommandOverlay.filterCommands(cat.slashCommands, _slashQuery);
  }

  KeyEventResult _handleComposerKeyEvent(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    final isEnter = event.logicalKey == LogicalKeyboardKey.enter ||
        event.logicalKey == LogicalKeyboardKey.numpadEnter;
    final isTab = event.logicalKey == LogicalKeyboardKey.tab;
    if ((isEnter || isTab) && !HardwareKeyboard.instance.isShiftPressed) {
      final candidates = _currentSlashCandidates();
      if (candidates.isNotEmpty) {
        unawaited(_handleSlashCommandSelected(candidates.first));
        return KeyEventResult.handled;
      }
    }
    return KeyEventResult.ignored;
  }

  void _insertQuotedPath(String quotedPath) {
    final existing = _promptController.text;
    final rawOffset = _promptController.selection.baseOffset;
    final cursor =
        rawOffset < 0 ? existing.length : rawOffset.clamp(0, existing.length);
    final insert =
        (cursor > 0 && !existing.substring(0, cursor).endsWith(' '))
            ? ' `$quotedPath` '
            : '`$quotedPath` ';
    final nextText = existing.replaceRange(cursor, cursor, insert);
    _suppressNextSlashTrigger = true;
    _promptController.value = TextEditingValue(
      text: nextText,
      selection: TextSelection.collapsed(offset: cursor + insert.length),
    );
    _scheduleDraftSave();
    setState(() {});
  }

  Future<void> _handleOpenFileLink(String rawHref) async {
    final parsed = ParsedTimelineLink.parse(rawHref);
    if (parsed.conversationId != null && parsed.conversationId!.isNotEmpty) {
      _openSubagent(parsed.conversationId!);
      return;
    }
    if (parsed.isHttp) {
      await Clipboard.setData(ClipboardData(text: parsed.raw));
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '已复制链接');
      }
      return;
    }
    await showFileActionBottomSheet(
      context: context,
      controller: widget.controller,
      sessionId: widget.sessionId,
      rawPath: rawHref,
      startLine: parsed.startLine,
      endLine: parsed.endLine,
      onQuotePath: _insertQuotedPath,
    );
  }

  @override
  void initState() {
    super.initState();
    _promptFocusNode = FocusNode(onKeyEvent: _handleComposerKeyEvent);
    widget.controller.setForegroundSessionId(widget.sessionId);
    final savedDraft = widget.controller.draftFor(widget.sessionId);
    if (savedDraft.isNotEmpty) {
      _suppressNextSlashTrigger = true;
      _promptController.text = savedDraft;
    }
    _scrollController.addListener(_handleScroll);
    _promptController.addListener(_handlePromptChanged);
    widget.controller.addListener(_handleControllerUpdate);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      final timeline = widget.controller.timelineFor(widget.sessionId);
      final session =
          timeline.session ?? widget.controller.sessionById(widget.sessionId);
      final isRunning = session?.status == SessionStatus.SESSION_STATUS_RUNNING;
      if (timeline.liveItems.isNotEmpty ||
          timeline.olderItems.isNotEmpty ||
          timeline.pendingApprovals.isNotEmpty ||
          isRunning) {
        _lastObservedLiveHash = _computeLiveHash(timeline);
        _startConvergentScrollToBottom();
      }
      unawaited(widget.controller.attachSession(widget.sessionId));
      _maybeFetchControlCatalog();
      unawaited(widget.controller.listQueuedMessages(widget.sessionId));
    });
  }

  @override
  void dispose() {
    _scrollGeneration++;
    _isAutoScrollingToBottom = false;
    _initialRevealTimer?.cancel();
    _initialRevealTimer = null;
    _awaitingInitialBottomReveal = false;
    _draftDebounceTimer?.cancel();
    widget.controller.setDraft(
      widget.sessionId,
      _promptController.text,
      notify: true,
    );
    widget.controller.setForegroundSessionId(null);
    widget.controller.removeListener(_handleControllerUpdate);
    _promptController.removeListener(_handlePromptChanged);
    _scrollController.removeListener(_handleScroll);
    _scrollController.dispose();
    _promptFocusNode.dispose();
    _promptController.dispose();
    unawaited(widget.controller.detachSession(widget.sessionId));
    super.dispose();
  }

  void _scheduleDraftSave() {
    _draftDebounceTimer?.cancel();
    _draftDebounceTimer = Timer(const Duration(milliseconds: 300), () {
      if (!mounted) return;
      widget.controller.setDraft(
        widget.sessionId,
        _promptController.text,
        notify: false,
      );
    });
  }

  void _handlePromptChanged() {
    _scheduleDraftSave();
    if (_suppressNextSlashTrigger) {
      _suppressNextSlashTrigger = false;
      return;
    }
    _syncSlashOverlayFromCursor();
  }

  void _syncSlashOverlayFromCursor() {
    final text = _promptController.text;
    final rawOffset = _promptController.selection.baseOffset;
    final cursor =
        rawOffset < 0 ? text.length : rawOffset.clamp(0, text.length);
    final beforeCursor = text.substring(0, cursor);
    final match = _slashTokenPattern.firstMatch(beforeCursor);

    if (match != null) {
      final token = match.group(1)!;
      final tokenStart = cursor - token.length;
      final tokenEnd = cursor;
      _maybeFetchControlCatalog(forceIfMissing: true);
      if (!_slashMenuOpen ||
          _slashQuery != token ||
          _slashTokenStart != tokenStart ||
          _slashTokenEnd != tokenEnd) {
        setState(() {
          _slashMenuOpen = true;
          _slashQuery = token;
          _slashTokenStart = tokenStart;
          _slashTokenEnd = tokenEnd;
        });
      }
    } else if (_slashMenuOpen && _slashTokenStart != null) {
      setState(() {
        _slashMenuOpen = false;
        _slashQuery = '';
        _slashTokenStart = null;
        _slashTokenEnd = null;
      });
    }
  }

  void _maybeFetchControlCatalog({bool forceIfMissing = false}) {
    final session = widget.controller.timelineFor(widget.sessionId).session ??
        widget.controller.sessionById(widget.sessionId);
    if (session == null || session.agentId.isEmpty) return;
    final key = '${session.agentId}|${session.sessionId}|${session.workspaceRoot}';
    final cached = widget.controller.cachedControlCatalog(
      session.agentId,
      sessionId: session.sessionId,
      workspaceRoot: session.workspaceRoot,
    );
    if (key == _lastCatalogKey && (!forceIfMissing || cached != null)) return;
    unawaited(
      widget.controller
          .getControlCatalog(
        session.agentId,
        sessionId: session.sessionId,
        workspaceRoot: session.workspaceRoot,
      )
          .then((cat) {
        if (cat != null && mounted) {
          _lastCatalogKey = key;
        }
      }),
    );
  }

  int _computeLiveHash(SessionTimelineState timeline) {
    final session = timeline.session ?? widget.controller.sessionById(widget.sessionId);
    final meta = widget.controller.metadataFor(widget.sessionId);
    return Object.hash(
      timeline.lastAckedSeq,
      timeline.liveItems.length,
      timeline.pendingApprovals.length,
      session?.status,
      meta.activityLabel,
    );
  }

  void _cancelAutoScrollFromUserTouch() {
    if (_isAutoScrollingToBottom) {
      _isAutoScrollingToBottom = false;
      _scrollGeneration++;
      _initialScrollSettled = true;
    }
    _revealInitialTimeline();
  }

  /// Iteratively converges `jumpTo(maxScrollExtent)` across up to 8 frames
  /// so variable-height lazy SliverList items fully settle at the true bottom
  /// without flipping `_stickToBottom` to false.
  void _startConvergentScrollToBottom() {
    if (!mounted) return;
    _isAutoScrollingToBottom = true;
    final gen = ++_scrollGeneration;
    if (_awaitingInitialBottomReveal) {
      _initialRevealTimer ??= Timer(
        const Duration(milliseconds: 350),
        _revealInitialTimeline,
      );
    }
    if (!_stickToBottom || _hasUnreadBelow) {
      setState(() {
        _stickToBottom = true;
        _hasUnreadBelow = false;
      });
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _convergeScrollFrame(8, gen);
    });
  }

  void _convergeScrollFrame(
    int remainingFrames,
    int gen, {
    int settledStreak = 0,
  }) {
    if (!mounted || gen != _scrollGeneration || !_isAutoScrollingToBottom) {
      return;
    }
    if (!_scrollController.hasClients) {
      _isAutoScrollingToBottom = false;
      _initialScrollSettled = true;
      _revealInitialTimeline();
      return;
    }

    final pos = _scrollController.position;
    final gap = pos.maxScrollExtent - pos.pixels;
    final atBottom = pos.maxScrollExtent <= 0 || gap <= 2.0;
    if (!atBottom) {
      _scrollController.jumpTo(pos.maxScrollExtent);
      if (remainingFrames > 1) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          _convergeScrollFrame(remainingFrames - 1, gen, settledStreak: 0);
        });
        return;
      }
    } else if (settledStreak < 1 && remainingFrames > 1) {
      // Require 2 consecutive settled frames so lazy SliverList growth
      // doesn't immediately detach the viewport right after convergence exits.
      WidgetsBinding.instance.addPostFrameCallback((_) {
        _convergeScrollFrame(
          remainingFrames - 1,
          gen,
          settledStreak: settledStreak + 1,
        );
      });
      return;
    }

    _isAutoScrollingToBottom = false;
    _initialScrollSettled = true;
    final finalPos = _scrollController.position;
    final nearBottom = finalPos.maxScrollExtent <= 0 ||
        (finalPos.maxScrollExtent - finalPos.pixels) <= 72.0;
    if (nearBottom && (!_stickToBottom || _hasUnreadBelow)) {
      setState(() {
        _stickToBottom = true;
        _hasUnreadBelow = false;
      });
    }
    _revealInitialTimeline();
  }

  void _handleScroll() {
    if (!_scrollController.hasClients) return;
    // Never let programmatic layout convergence flip stick-to-bottom or
    // accidentally trigger upward pagination.
    if (_isAutoScrollingToBottom) return;

    final pos = _scrollController.position;
    final nearBottom = pos.maxScrollExtent <= 0 ||
        (pos.maxScrollExtent - pos.pixels) <= 72.0;
    if (nearBottom != _stickToBottom) {
      setState(() {
        _stickToBottom = nearBottom;
        if (nearBottom) _hasUnreadBelow = false;
      });
    }

    // P0-3: Auto-trigger older history fetch ONLY after initial scroll settled
    // and when the user is actively scrolling UP (ScrollDirection.forward).
    if (_initialScrollSettled &&
        pos.userScrollDirection == ScrollDirection.forward &&
        pos.pixels <= pos.minScrollExtent + 240) {
      final timeline = widget.controller.timelineFor(widget.sessionId);
      if (timeline.supportsHistoryPagination &&
          timeline.hasOlderHistory &&
          !timeline.isLoadingOlder &&
          timeline.olderLoadError == null) {
        unawaited(widget.controller.fetchOlderHistory(widget.sessionId));
      }
    }
  }

  bool _handleScrollNotification(ScrollNotification notification) {
    if (notification is UserScrollNotification) {
      if (notification.direction != ScrollDirection.idle) {
        _cancelAutoScrollFromUserTouch();
      }
      return false;
    }
    if (notification is ScrollMetricsNotification) {
      if (_isAutoScrollingToBottom) return false;
      final m = notification.metrics;
      final nearBottom =
          m.maxScrollExtent <= 0 || (m.maxScrollExtent - m.pixels) <= 72.0;
      if (nearBottom) {
        if (!_stickToBottom || _hasUnreadBelow) {
          setState(() {
            _stickToBottom = true;
            _hasUnreadBelow = false;
          });
        }
      } else if (_stickToBottom && _scrollController.hasClients) {
        // Layout grew taller while stuck to bottom: re-pin on post-frame so
        // the bottom pill never falsely pops up.
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted ||
              !_stickToBottom ||
              _isAutoScrollingToBottom ||
              !_scrollController.hasClients) {
            return;
          }
          final pos = _scrollController.position;
          if (pos.maxScrollExtent > pos.pixels) {
            _scrollController.jumpTo(pos.maxScrollExtent);
          }
        });
      }
      return false;
    }
    if (notification is ScrollEndNotification) {
      if (_isAutoScrollingToBottom) return false;
      final m = notification.metrics;
      final nearBottom = m.maxScrollExtent <= 0 ||
          (m.maxScrollExtent - m.pixels) <= 72.0 ||
          (m.atEdge && m.pixels >= m.maxScrollExtent - 2.0);
      if (nearBottom && (!_stickToBottom || _hasUnreadBelow)) {
        setState(() {
          _stickToBottom = true;
          _hasUnreadBelow = false;
        });
      }
    }
    return false;
  }

  void _handleControllerUpdate() {
    _maybeFetchControlCatalog();
    final timeline = widget.controller.timelineFor(widget.sessionId);
    final session =
        timeline.session ?? widget.controller.sessionById(widget.sessionId);
    final currentStatus = session?.status;
    if (_lastObservedStatus == SessionStatus.SESSION_STATUS_RUNNING &&
        (currentStatus == SessionStatus.SESSION_STATUS_IDLE ||
            currentStatus == SessionStatus.SESSION_STATUS_COMPLETED) &&
        session != null &&
        session.agentId.isNotEmpty) {
      // Silently refresh context usage / catalog when a turn finishes.
      unawaited(
        widget.controller.getControlCatalog(
          session.agentId,
          sessionId: session.sessionId,
          workspaceRoot: session.workspaceRoot,
          forceRefresh: true,
        ),
      );
    }
    _lastObservedStatus = currentStatus;

    final meta = widget.controller.metadataFor(widget.sessionId);
    if (meta.queueCount != _lastKnownQueueCount &&
        widget.controller.isConnected) {
      _lastKnownQueueCount = meta.queueCount;
      unawaited(widget.controller.listQueuedMessages(widget.sessionId));
    }
    final queuedLen = widget.controller.queuedMessagesFor(widget.sessionId).length;
    if (queuedLen >= 2 && !_queueExpanded && !_queueManuallyCollapsed && mounted) {
      setState(() => _queueExpanded = true);
    } else if (queuedLen < 2 && _queueManuallyCollapsed) {
      _queueManuallyCollapsed = false;
    }

    // P0-4: Strictly exclude olderItems from live hash so paginating older
    // history NEVER pulls the viewport back to bottom or lights unread badge.
    final hash = _computeLiveHash(timeline);
    if (hash == _lastObservedLiveHash) return;
    _lastObservedLiveHash = hash;

    if (_stickToBottom) {
      _startConvergentScrollToBottom();
    } else if (mounted && !_hasUnreadBelow) {
      setState(() => _hasUnreadBelow = true);
    }
  }

  void _scrollToBottomAnimated() {
    if (!_scrollController.hasClients) return;
    _startConvergentScrollToBottom();
  }

  static const int _maxAttachments = 9;

  Future<List<String>> _uploadPendingAttachments() async {
    if (_pendingAttachments.isEmpty) return const <String>[];
    final ids = <String>[];
    final total = _pendingAttachments.length;
    try {
      for (var i = 0; i < total; i++) {
        final att = _pendingAttachments[i];
        if (att.uploadedBlobId != null && att.uploadedBlobId!.isNotEmpty) {
          ids.add(att.uploadedBlobId!);
          continue;
        }
        if (mounted) {
          setState(() => _uploadProgressLabel = '正在上传 ${i + 1}/$total · 0%');
        }
        final String blobId;
        if (att.file != null) {
          blobId = await widget.controller.uploadFileStream(
            sessionId: widget.sessionId,
            filename: att.filename,
            mimeType: att.mimeType,
            file: att.file!,
            onProgress: (sent, totalBytes) {
              if (!mounted || totalBytes <= 0) return;
              final pct = ((sent * 100) ~/ totalBytes).clamp(0, 100);
              setState(
                () => _uploadProgressLabel = '正在上传 ${i + 1}/$total · $pct%',
              );
            },
          );
          widget.controller.cacheUploadedBlobFile(blobId, att.file!);
        } else {
          blobId = await widget.controller.uploadBlob(
            sessionId: widget.sessionId,
            filename: att.filename,
            mimeType: att.mimeType,
            bytes: att.bytes!,
          );
        }
        ids.add(blobId);
      }
      return ids;
    } finally {
      if (mounted && _uploadProgressLabel != null) {
        setState(() => _uploadProgressLabel = null);
      }
    }
  }

  Future<void> _sendPrompt([String? explicitPrompt]) async {
    final text = (explicitPrompt ?? _promptController.text).trim();
    final hasAttachments =
        explicitPrompt == null && _pendingAttachments.isNotEmpty;
    if ((text.isEmpty && !hasAttachments) || _sendingPrompt) return;
    setState(() {
      _sendingPrompt = true;
      _slashMenuOpen = false;
      _slashQuery = '';
      _slashTokenStart = null;
      _slashTokenEnd = null;
    });
    try {
      final blobIds =
          hasAttachments ? await _uploadPendingAttachments() : const <String>[];
      await widget.controller.sendTurn(
        widget.sessionId,
        text,
        attachmentBlobIds: blobIds.isNotEmpty ? blobIds : null,
        modelOverride: _pendingNextTurnModel,
        settingOverrides: _pendingNextTurnSettings.isNotEmpty
            ? List<SettingValue>.from(_pendingNextTurnSettings)
            : null,
      );
      if (explicitPrompt == null) {
        _draftDebounceTimer?.cancel();
        _suppressNextSlashTrigger = true;
        _promptController.clear();
        widget.controller.clearDraft(widget.sessionId);
        _pendingAttachments.clear();
      }
      if (mounted) {
        setState(() {
          _pendingNextTurnModel = null;
          _pendingNextTurnSettings.clear();
        });
      }
      _startConvergentScrollToBottom();
    } catch (e) {
      if (!mounted) return;
      final msg = e.toString().replaceFirst('Bad state: ', '');
      showConduitSnackBar(ScaffoldMessenger.of(context), '发送失败: $msg');
    } finally {
      if (mounted) setState(() => _sendingPrompt = false);
    }
  }

  Future<void> _enqueuePrompt() async {
    final text = _promptController.text.trim();
    final hasAttachments = _pendingAttachments.isNotEmpty;
    if ((text.isEmpty && !hasAttachments) || _sendingPrompt) return;
    setState(() {
      _sendingPrompt = true;
      _slashMenuOpen = false;
      _slashQuery = '';
      _slashTokenStart = null;
      _slashTokenEnd = null;
    });
    try {
      final blobIds =
          hasAttachments ? await _uploadPendingAttachments() : const <String>[];
      final queued = await widget.controller.enqueueMessage(
        widget.sessionId,
        text,
        attachmentBlobIds: blobIds.isNotEmpty ? blobIds : null,
        modelOverride: _pendingNextTurnModel,
        settingOverrides: _pendingNextTurnSettings.isNotEmpty
            ? List<SettingValue>.from(_pendingNextTurnSettings)
            : null,
      );
      _lastKnownQueueCount = queued.length;
      if (queued.length >= 2 && !_queueManuallyCollapsed) {
        _queueExpanded = true;
      }
      _draftDebounceTimer?.cancel();
      _suppressNextSlashTrigger = true;
      _promptController.clear();
      widget.controller.clearDraft(widget.sessionId);
      _pendingAttachments.clear();
      if (mounted) {
        setState(() {
          _pendingNextTurnModel = null;
          _pendingNextTurnSettings.clear();
        });
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '已加入队列，当前任务完成后自动发送',
        );
      }
    } catch (e) {
      if (!mounted) return;
      final msg = e.toString().replaceFirst('Bad state: ', '');
      showConduitSnackBar(ScaffoldMessenger.of(context), '加入队列失败: $msg');
    } finally {
      if (mounted) setState(() => _sendingPrompt = false);
    }
  }

  Future<void> _openSendOptionsSheet() async {
    _unfocusKeyboard();
    final action = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (sheetCtx) => SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              key: const Key('send_opt_queue'),
              leading: const Icon(
                Icons.playlist_add_rounded,
                color: ConduitColors.cyan,
              ),
              title: const Text('加入队列'),
              subtitle: const Text(
                '等待当前任务完成后自动发送',
                style: TextStyle(fontSize: 12),
              ),
              onTap: () => Navigator.of(sheetCtx).pop('queue'),
            ),
            ListTile(
              key: const Key('send_opt_now'),
              leading: const Icon(
                Icons.send_rounded,
                color: ConduitColors.accent,
              ),
              title: const Text('立即发送'),
              onTap: () => Navigator.of(sheetCtx).pop('now'),
            ),
            const SizedBox(height: 6),
          ],
        ),
      ),
    );
    _unfocusKeyboard();
    if (!mounted || action == null) return;
    if (action == 'queue') {
      await _enqueuePrompt();
    } else if (action == 'now') {
      await _sendPrompt();
    }
  }

  Future<void> _openAttachmentSheet() async {
    _unfocusKeyboard();
    if (_pendingAttachments.length >= _maxAttachments) {
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '单条消息最多附加 $_maxAttachments 个文件',
      );
      return;
    }
    final action = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: ConduitColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (sheetCtx) => SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              key: const Key('attach_opt_camera'),
              leading: const Icon(
                Icons.photo_camera_outlined,
                color: ConduitColors.cyan,
              ),
              title: const Text('拍照'),
              onTap: () => Navigator.of(sheetCtx).pop('camera'),
            ),
            ListTile(
              key: const Key('attach_opt_gallery'),
              leading: const Icon(
                Icons.photo_library_outlined,
                color: ConduitColors.emerald,
              ),
              title: const Text('相册选图'),
              onTap: () => Navigator.of(sheetCtx).pop('gallery'),
            ),
            ListTile(
              key: const Key('attach_opt_file'),
              leading: const Icon(
                Icons.attach_file_rounded,
                color: ConduitColors.accent,
              ),
              title: const Text('选择文件'),
              onTap: () => Navigator.of(sheetCtx).pop('file'),
            ),
            const SizedBox(height: 6),
          ],
        ),
      ),
    );
    _unfocusKeyboard();
    if (!mounted || action == null) return;

    try {
      final remaining = _maxAttachments - _pendingAttachments.length;
      if (action == 'camera') {
        final picked = await _imagePicker.pickImage(
          source: ImageSource.camera,
          maxWidth: 2048,
          maxHeight: 2048,
        );
        if (picked == null || !mounted) return;
        final localFile = picked.path.isNotEmpty ? File(picked.path) : null;
        final size = localFile != null ? await localFile.length() : 0;
        final bytes = localFile == null ? await picked.readAsBytes() : null;
        final name = picked.name.isNotEmpty ? picked.name : 'image.jpg';
        final mime = _guessMimeType(name, fallback: 'image/jpeg');
        if (mounted) {
          setState(() {
            _pendingAttachments.add(
              _PendingAttachment(
                filename: name,
                mimeType: mime,
                bytes: bytes,
                file: localFile,
                sizeBytes: size > 0 ? size : (bytes?.length ?? 0),
                isImage: true,
              ),
            );
          });
        }
      } else if (action == 'gallery') {
        final List<XFile> pickedList;
        if (remaining >= 2) {
          pickedList = await _imagePicker.pickMultiImage(
            maxWidth: 2048,
            maxHeight: 2048,
            limit: remaining,
          );
        } else {
          final single = await _imagePicker.pickImage(
            source: ImageSource.gallery,
            maxWidth: 2048,
            maxHeight: 2048,
          );
          pickedList = single != null ? [single] : const [];
        }
        if (pickedList.isEmpty || !mounted) return;
        var truncated = false;
        for (final picked in pickedList) {
          if (_pendingAttachments.length >= _maxAttachments) {
            truncated = true;
            break;
          }
          final localFile = picked.path.isNotEmpty ? File(picked.path) : null;
          final size = localFile != null ? await localFile.length() : 0;
          final bytes = localFile == null ? await picked.readAsBytes() : null;
          final name = picked.name.isNotEmpty ? picked.name : 'image.jpg';
          final mime = _guessMimeType(name, fallback: 'image/jpeg');
          if (mounted) {
            setState(() {
              _pendingAttachments.add(
                _PendingAttachment(
                  filename: name,
                  mimeType: mime,
                  bytes: bytes,
                  file: localFile,
                  sizeBytes: size > 0 ? size : (bytes?.length ?? 0),
                  isImage: true,
                ),
              );
            });
          }
        }
        if (truncated && mounted) {
          showConduitSnackBar(
            ScaffoldMessenger.of(context),
            '单条消息最多附加 $_maxAttachments 个文件，已保留前 $_maxAttachments 项',
          );
        }
      } else if (action == 'file') {
        final files = await FilePicker.pickFiles();
        if (files.isEmpty || !mounted) return;
        for (final file in files) {
          if (_pendingAttachments.length >= _maxAttachments) {
            if (mounted) {
              showConduitSnackBar(
                ScaffoldMessenger.of(context),
                '单条消息最多附加 $_maxAttachments 个文件',
              );
            }
            break;
          }
          if (file.path == null || file.path!.isEmpty) continue;
          final localFile = File(file.path!);
          final size = await localFile.length();
          if (size <= 0) continue;
          final mime = _guessMimeType(file.name);
          final isImg = mime.startsWith('image/');
          if (mounted) {
            setState(() {
              _pendingAttachments.add(
                _PendingAttachment(
                  filename: file.name,
                  mimeType: mime,
                  file: localFile,
                  sizeBytes: size,
                  isImage: isImg,
                ),
              );
            });
          }
        }
      }
    } catch (e) {
      if (!mounted) return;
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '选择附件失败: ${e.toString().replaceFirst('Bad state: ', '')}',
      );
    }
  }

  static String _guessMimeType(
    String filename, {
    String fallback = 'application/octet-stream',
  }) {
    final lower = filename.toLowerCase();
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.jpg') || lower.endsWith('.jpeg')) return 'image/jpeg';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    if (lower.endsWith('.pdf')) return 'application/pdf';
    if (lower.endsWith('.txt') || lower.endsWith('.md') || lower.endsWith('.log')) {
      return 'text/plain';
    }
    if (lower.endsWith('.json')) return 'application/json';
    return fallback;
  }

  Future<void> _handleModelSelected(
    ControlCatalog? catalog,
    ModelSelection sel,
  ) async {
    final messenger = ScaffoldMessenger.of(context);
    final scope = catalog?.modelScope ?? ControlScope.CONTROL_SCOPE_NEXT_TURN;
    try {
      final resp = await widget.controller.updateSessionConfig(
        widget.sessionId,
        model: sel,
      );
      if (!mounted) return;
      if (resp.effectiveNextTurn || scope == ControlScope.CONTROL_SCOPE_NEXT_TURN) {
        setState(() => _pendingNextTurnModel = sel);
      } else {
        setState(() => _pendingNextTurnModel = null);
      }
      final notice = resp.notice.isNotEmpty
          ? resp.notice
          : (resp.effectiveNextTurn ? '已设置下轮模型：${sel.displayLabel}' : '已切换模型：${sel.displayLabel}');
      showConduitSnackBar(messenger, notice);
    } catch (_) {
      // Rethrow so showModelPickerSheet displays the failure notice, stays
      // open, and preserves the user's draft selection.
      rethrow;
    }
  }

  Future<void> _handleSettingSelected(
    SettingValue val, {
    required bool confirmed,
  }) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      final resp = await widget.controller.updateSessionConfig(
        widget.sessionId,
        settings: [val],
        confirmed: confirmed,
      );
      if (!mounted) return;
      if (resp.effectiveNextTurn) {
        setState(() {
          _pendingNextTurnSettings.removeWhere((e) => e.key == val.key);
          _pendingNextTurnSettings.add(val);
        });
      }
      showConduitSnackBar(
        messenger,
        resp.notice.isNotEmpty ? resp.notice : '已更新策略：${val.displayLabel}',
      );
    } catch (e) {
      if (!mounted) return;
      showConduitSnackBar(
        messenger,
        '更新策略失败: ${e.toString().replaceFirst('Bad state: ', '')}',
      );
    }
  }

  Future<void> _handleSlashCommandSelected(SlashCommand cmd) async {
    final tokenStart = _slashTokenStart;
    final tokenEnd = _slashTokenEnd;
    setState(() {
      _slashMenuOpen = false;
      _slashQuery = '';
      _slashTokenStart = null;
      _slashTokenEnd = null;
    });

    bool isEntireInputJustSlashToken() {
      final text = _promptController.text;
      if (tokenStart == null || tokenEnd == null) return false;
      if (tokenStart < 0 || tokenEnd > text.length || tokenStart > tokenEnd) {
        return false;
      }
      final token = text.substring(tokenStart, tokenEnd).trim();
      return text.trim() == token;
    }

    if (cmd.executionMode ==
        SlashCommandExecutionMode.SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION) {
      if (isEntireInputJustSlashToken()) {
        _suppressNextSlashTrigger = true;
        _promptController.clear();
        widget.controller.clearDraft(widget.sessionId);
      }
      var confirmed = false;
      if (cmd.requiresConfirmation) {
        final ok = await showDialog<bool>(
          context: context,
          builder: (dialogCtx) => AlertDialog(
            backgroundColor: ConduitColors.surface,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
              side: BorderSide(color: ConduitColors.amber.withValues(alpha: 0.5)),
            ),
            title: Text('确认执行 /${cmd.name}？', style: const TextStyle(fontSize: 16)),
            content: Text(
              cmd.description.isNotEmpty ? cmd.description : '确定要执行该控制命令吗？',
              style: const TextStyle(
                color: ConduitColors.textSecondary,
                fontSize: 13.5,
              ),
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.of(dialogCtx).pop(false),
                child: const Text('取消'),
              ),
              FilledButton(
                key: const Key('confirm_slash_action_button'),
                onPressed: () => Navigator.of(dialogCtx).pop(true),
                child: const Text('确认执行'),
              ),
            ],
          ),
        );
        if (ok != true || !mounted) return;
        confirmed = true;
      }

      if (!mounted) return;
      final messenger = ScaffoldMessenger.of(context);
      try {
        final resp = await widget.controller.executeSlashCommand(
          widget.sessionId,
          cmd.name,
          confirmed: confirmed,
        );
        if (!mounted) return;
        if (resp.outputMarkdown.trim().isNotEmpty) {
          await showDialog<void>(
            context: context,
            builder: (dialogCtx) => AlertDialog(
              key: const Key('slash_output_dialog'),
              backgroundColor: ConduitColors.surface,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(14),
                side: const BorderSide(color: ConduitColors.borderStrong),
              ),
              title: Text(
                '/${cmd.name}',
                style: ConduitTheme.monoStyle.copyWith(
                  fontSize: 15,
                  fontWeight: FontWeight.w700,
                  color: ConduitColors.cyan,
                ),
              ),
              content: ConstrainedBox(
                constraints: const BoxConstraints(maxHeight: 360),
                child: SingleChildScrollView(
                  child: MarkdownBody(
                    data: resp.outputMarkdown,
                    selectable: true,
                    styleSheet:
                        ConduitTheme.markdownStyleSheet(baseFontSize: 13.5),
                  ),
                ),
              ),
              actions: [
                TextButton(
                  onPressed: () => Navigator.of(dialogCtx).pop(),
                  child: const Text('关闭'),
                ),
              ],
            ),
          );
        } else if (resp.message.isNotEmpty) {
          showConduitSnackBar(messenger, resp.message);
        }
        if (mounted &&
            resp.hasCreatedSession() &&
            resp.createdSession.sessionId.isNotEmpty) {
          _openSubagent(resp.createdSession.sessionId);
        }
      } catch (e) {
        if (!mounted) return;
        showConduitSnackBar(
          messenger,
          '执行 /${cmd.name} 失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
      return;
    }

    // PROMPT_PREFIX mode
    if (cmd.behavior ==
        SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND) {
      if (isEntireInputJustSlashToken()) {
        _suppressNextSlashTrigger = true;
        _promptController.clear();
        widget.controller.clearDraft(widget.sessionId);
      }
      await _sendPrompt('/${cmd.name}');
    } else {
      final existing = _promptController.text;
      final insert = '/${cmd.name} ';
      String nextText;
      int nextOffset;

      if (tokenStart != null &&
          tokenEnd != null &&
          tokenStart >= 0 &&
          tokenEnd <= existing.length &&
          tokenStart <= tokenEnd) {
        // Completing typed /prefix or ／prefix: replace only [tokenStart, tokenEnd)
        nextText = existing.replaceRange(tokenStart, tokenEnd, insert);
        nextOffset = tokenStart + insert.length;
      } else if (existing.trim().isEmpty) {
        nextText = insert;
        nextOffset = insert.length;
      } else if (_leadingSlashPrefixPattern.hasMatch(existing)) {
        // Replace existing leading /oldCmd prefix while keeping user draft body
        final replaced =
            existing.replaceFirst(_leadingSlashPrefixPattern, insert);
        nextText = replaced;
        nextOffset = insert.length;
      } else {
        // Prepend /cmd before existing user draft body (never clear draft!)
        nextText = '$insert$existing';
        nextOffset = insert.length;
      }

      _suppressNextSlashTrigger = true;
      _promptController.value = TextEditingValue(
        text: nextText,
        selection: TextSelection.collapsed(offset: nextOffset),
      );
      widget.controller.setDraft(widget.sessionId, nextText, notify: false);
    }
  }

  Future<void> _showBranchesSheet(List<Session> branches) async {
    final chosen = await showModalBottomSheet<Session>(
      context: context,
      backgroundColor: ConduitColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(18)),
        side: BorderSide(color: ConduitColors.borderStrong),
      ),
      builder: (sheetCtx) {
        return SafeArea(
          top: false,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 14, 12, 16),
            child: Column(
              key: const Key('branches_bottom_sheet'),
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(6, 0, 6, 10),
                  child: Text(
                    '🔀 分支对话 (${branches.length})',
                    style: const TextStyle(
                      fontSize: 15.5,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
                const Divider(height: 1),
                ConstrainedBox(
                  constraints: const BoxConstraints(maxHeight: 320),
                  child: ListView.separated(
                    shrinkWrap: true,
                    itemCount: branches.length,
                    separatorBuilder: (_, _) => const Divider(height: 1),
                    itemBuilder: (_, index) {
                      final br = branches[index];
                      final st = sessionStatusMeta(br.status);
                      final brMeta = widget.controller.metadataFor(br.sessionId);
                      return ListTile(
                        key: Key('branch_item_${br.sessionId}'),
                        leading: Container(
                          width: 9,
                          height: 9,
                          decoration: BoxDecoration(
                            color: st.color,
                            shape: BoxShape.circle,
                          ),
                        ),
                        title: Text(
                          br.title.isNotEmpty ? br.title : br.sessionId,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        subtitle: Text(
                          brMeta.activityLabel.isNotEmpty
                              ? '${st.label} · ${brMeta.activityLabel}'
                              : st.label,
                          style: TextStyle(fontSize: 12, color: st.color),
                        ),
                        trailing: const Icon(
                          Icons.chevron_right_rounded,
                          color: ConduitColors.textSecondary,
                        ),
                        onTap: () => Navigator.of(sheetCtx).pop(br),
                      );
                    },
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );

    if (chosen != null && mounted) {
      _openSubagent(chosen.sessionId);
    }
  }

  Future<void> _decideApproval(Approval approval, ApprovalAction action) async {
    final outcome = await widget.controller.decideApproval(approval, action);
    if (!mounted) return;
    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      outcome.message,
      backgroundColor:
          outcome.conflict ? ConduitColors.amber.withValues(alpha: 0.25) : null,
    );
  }

  void _openSubagent(String childSessionId) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SessionDetailPage(
          controller: widget.controller,
          sessionId: childSessionId,
        ),
      ),
    );
  }

  String _resolveReadOnlyHint(Session? session, ConduitController ctrl) {
    final cachedHint = ctrl.metadataFor(widget.sessionId).readonlyHint;
    if (cachedHint.isNotEmpty) return cachedHint;

    final rawMeta = session?.metadataJson ?? '';
    if (rawMeta.isNotEmpty) {
      try {
        final decoded = jsonDecode(rawMeta);
        if (decoded is Map<String, dynamic>) {
          final hint = decoded['readonly_hint'];
          if (hint is String && hint.trim().isNotEmpty) {
            return hint.trim();
          }
        }
      } catch (_) {
        // Ignore malformed metadata JSON and fall back cleanly.
      }
    }
    final agentId = session?.agentId ?? '';
    if (agentId.isNotEmpty) {
      for (final agent in ctrl.availableAgents) {
        if (agent.agentId == agentId &&
            agent.unavailableReason.trim().isNotEmpty) {
          return agent.unavailableReason.trim();
        }
      }
    }
    return '当前会话处于只读观察模式，暂不支持远程发送指令';
  }

  Widget _buildTopHistoryHeader(SessionTimelineState timeline) {
    if (timeline.isLoadingOlder) {
      return const Padding(
        key: Key('history_header_loading'),
        padding: EdgeInsets.fromLTRB(14, 14, 14, 6),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            SizedBox(
              width: 14,
              height: 14,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: ConduitColors.cyan,
              ),
            ),
            SizedBox(width: 8),
            Text(
              '正在加载更早历史...',
              style: TextStyle(
                fontSize: 12,
                color: ConduitColors.textSecondary,
              ),
            ),
          ],
        ),
      );
    }

    if (timeline.olderLoadError != null) {
      return Padding(
        key: const Key('history_header_error'),
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Center(
          child: OutlinedButton.icon(
            onPressed: () => widget.controller.fetchOlderHistory(
              widget.sessionId,
              bypassCooldown: true,
            ),
            icon: const Icon(Icons.refresh_rounded, size: 15),
            label: Text(
              '加载失败（${timeline.olderLoadError}）· 点击重试',
              style: const TextStyle(fontSize: 12),
            ),
            style: OutlinedButton.styleFrom(
              foregroundColor: ConduitColors.rose,
              side: BorderSide(color: ConduitColors.rose.withValues(alpha: 0.5)),
              visualDensity: VisualDensity.compact,
            ),
          ),
        ),
      );
    }

    if (timeline.supportsHistoryPagination && timeline.hasOlderHistory) {
      return Padding(
        key: const Key('history_header_more'),
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Center(
          child: TextButton.icon(
            onPressed: () => widget.controller.fetchOlderHistory(
              widget.sessionId,
              bypassCooldown: true,
            ),
            icon: const Icon(Icons.history_rounded, size: 15),
            label: const Text(
              '↑ 点击加载更早历史',
              style: TextStyle(fontSize: 12),
            ),
            style: TextButton.styleFrom(
              foregroundColor: ConduitColors.cyan,
              visualDensity: VisualDensity.compact,
            ),
          ),
        ),
      );
    }

    if (timeline.olderItems.isNotEmpty) {
      return const Padding(
        key: Key('history_header_start'),
        padding: EdgeInsets.fromLTRB(14, 14, 14, 8),
        child: Center(
          child: Text(
            '— 已到达会话起点 —',
            style: TextStyle(
              fontSize: 11.5,
              color: ConduitColors.textMuted,
            ),
          ),
        ),
      );
    }

    return const SizedBox.shrink();
  }

  Widget _buildShortChatOlderPill(SessionTimelineState timeline) {
    if (timeline.olderItems.isNotEmpty ||
        !timeline.supportsHistoryPagination ||
        !timeline.hasOlderHistory) {
      return const SizedBox.shrink();
    }

    if (timeline.isLoadingOlder) {
      return const Padding(
        padding: EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            SizedBox(
              width: 14,
              height: 14,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: ConduitColors.cyan,
              ),
            ),
            SizedBox(width: 8),
            Text(
              '正在加载更早历史...',
              style: TextStyle(
                fontSize: 12,
                color: ConduitColors.textSecondary,
              ),
            ),
          ],
        ),
      );
    }

    return Padding(
      key: const Key('short_chat_load_older_pill'),
      padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
      child: Center(
        child: OutlinedButton.icon(
          onPressed: () => widget.controller.fetchOlderHistory(
            widget.sessionId,
            bypassCooldown: true,
          ),
          icon: const Icon(Icons.arrow_upward_rounded, size: 15),
          label: Text(
            timeline.olderLoadError != null
                ? '加载更早历史失败 · 点击重试'
                : '↑ 点击或上滑加载更早历史',
            style: const TextStyle(fontSize: 12),
          ),
          style: OutlinedButton.styleFrom(
            foregroundColor: timeline.olderLoadError != null
                ? ConduitColors.rose
                : ConduitColors.cyan,
            side: BorderSide(
              color: (timeline.olderLoadError != null
                      ? ConduitColors.rose
                      : ConduitColors.cyan)
                  .withValues(alpha: 0.45),
            ),
            visualDensity: VisualDensity.compact,
          ),
        ),
      ),
    );
  }

  Widget _buildDisplayEntry(
    TimelineDisplayEntry entry,
    String keyPrefix,
    FetchBlobCallback fetchBlobText,
    Set<String> validSlashCommands,
  ) {
    if (entry.isGroup) {
      return StepGroupBlock(
        key: ValueKey('${keyPrefix}_${entry.stableKey}'),
        items: entry.groupItems!,
        onOpenSubagent: _openSubagent,
        onFetchBlob: fetchBlobText,
      );
    }
    return TimelineItemView(
      key: ValueKey('${keyPrefix}_${entry.stableKey}'),
      item: entry.item!,
      onOpenSubagent: _openSubagent,
      onFetchBlob: fetchBlobText,
      onOpenFileLink: _handleOpenFileLink,
      onPreviewImagePath: _handlePreviewSentImage,
      onFetchThumbnail: _fetchThumbnail,
      validSlashCommands: validSlashCommands,
    );
  }

  Future<Uint8List?> _fetchThumbnail(String path) =>
      widget.controller.fetchImageThumbnail(widget.sessionId, path);

  void _handlePreviewSentImage(String filePath) {
    _unfocusKeyboard();
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => FilePreviewPage(
          controller: widget.controller,
          sessionId: widget.sessionId,
          filePath: filePath,
        ),
      ),
    );
  }

  void _openPendingAttachmentPreview(int idx) {
    if (idx < 0 || idx >= _pendingAttachments.length) return;
    _unfocusKeyboard();
    final target = _pendingAttachments[idx];
    if (target.file == null &&
        target.bytes == null &&
        target.remoteFilePath != null &&
        target.remoteFilePath!.isNotEmpty) {
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => FilePreviewPage(
            controller: widget.controller,
            sessionId: widget.sessionId,
            filePath: target.remoteFilePath!,
          ),
        ),
      );
      return;
    }
    if (target.isImage) {
      final imageIndices = <int>[];
      final images = <LocalPreviewItem>[];
      for (var i = 0; i < _pendingAttachments.length; i++) {
        final a = _pendingAttachments[i];
        if (a.isImage && (a.file != null || a.bytes != null)) {
          imageIndices.add(i);
          images.add(
            LocalPreviewItem(
              filename: a.filename,
              mimeType: a.mimeType,
              file: a.file,
              bytes: a.bytes,
              sizeBytes: a.sizeBytes,
            ),
          );
        }
      }
      final initialImgIdx = imageIndices.indexOf(idx).clamp(0, images.length - 1);
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => LocalImagePreviewPage(
            images: images,
            initialIndex: initialImgIdx,
            onDeleteAt: (imgPos) {
              if (imgPos < 0 || imgPos >= imageIndices.length) return;
              final origIdx = imageIndices.removeAt(imgPos);
              for (var j = imgPos; j < imageIndices.length; j++) {
                if (imageIndices[j] > origIdx) imageIndices[j]--;
              }
              if (mounted && origIdx >= 0 && origIdx < _pendingAttachments.length) {
                setState(() => _pendingAttachments.removeAt(origIdx));
              }
            },
          ),
        ),
      );
      return;
    }
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => LocalFilePreviewPage(
          item: LocalPreviewItem(
            filename: target.filename,
            mimeType: target.mimeType,
            file: target.file,
            bytes: target.bytes,
            sizeBytes: target.sizeBytes,
          ),
          onDelete: () {
            if (!mounted) return;
            setState(() => _pendingAttachments.remove(target));
          },
        ),
      ),
    );
  }

  void _openSwarmPanel() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SwarmPanelPage(
          controller: widget.controller,
          parentSessionId: widget.sessionId,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final ctrl = widget.controller;
        final timeline = ctrl.timelineFor(widget.sessionId);
        final session = timeline.session ?? ctrl.sessionById(widget.sessionId);
        final caps = session?.hasCapabilities() == true
            ? session!.capabilities
            : null;
        final statusMeta = sessionStatusMeta(
          session?.status ?? SessionStatus.SESSION_STATUS_IDLE,
        );

        final canSendMessage = caps == null || caps.sendMessage;
        final canInterrupt = caps != null &&
            caps.interrupt != InterruptCapability.INTERRUPT_CAPABILITY_NONE &&
            caps.interrupt !=
                InterruptCapability.INTERRUPT_CAPABILITY_UNSPECIFIED &&
            session?.status == SessionStatus.SESSION_STATUS_RUNNING;

        final groupedOlder = groupTimelineItems(timeline.olderItems);
        final groupedLive = groupTimelineItems(timeline.liveItems);
        final approvals = timeline.pendingApprovals;
        final isRunning = session?.status == SessionStatus.SESSION_STATUS_RUNNING;
        final meta = ctrl.metadataFor(widget.sessionId);
        final activityLabel = meta.activityLabel;
        final hasSwarmEntry =
            meta.hasSubagentGraph || meta.activeSubagents > 0;
        final branches = ctrl.branchesFor(widget.sessionId);
        final hasActiveBranch =
            branches.any(ConduitController.isUrgentOrRunning);
        final parentOrigin = meta.isBranch
            ? (meta.parentTitle.isNotEmpty
                ? meta.parentTitle
                : (ctrl.sessionById(session?.parentSessionId ?? '')?.title ??
                    ''))
            : '';
        final catalog = session != null
            ? ctrl.cachedControlCatalog(
                session.agentId,
                sessionId: session.sessionId,
                workspaceRoot: session.workspaceRoot,
              )
            : null;
        final validSlashCommands = catalog == null
            ? const <String>{}
            : {
                for (final c in catalog.slashCommands)
                  if (c.available && c.name.trim().isNotEmpty)
                    c.name.trim().toLowerCase().replaceFirst(RegExp(r'^/'), ''),
              };
        final isEmpty = groupedOlder.isEmpty &&
            groupedLive.isEmpty &&
            approvals.isEmpty &&
            !isRunning;

        Future<String> fetchBlobText(String blobId) async {
          final bytes = await ctrl.fetchBlob(widget.sessionId, blobId);
          return utf8.decode(bytes, allowMalformed: true);
        }

        return Scaffold(
          appBar: AppBar(
            titleSpacing: 4,
            title: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  session?.title.isNotEmpty == true
                      ? session!.title
                      : widget.sessionId,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(fontSize: 15.5),
                ),
                const SizedBox(height: 2),
                Row(
                  children: [
                    Container(
                      width: 7,
                      height: 7,
                      decoration: BoxDecoration(
                        color: statusMeta.color,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 5),
                    Text(
                      statusMeta.label,
                      style: TextStyle(
                        fontSize: 11.5,
                        color: statusMeta.color,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (parentOrigin.isNotEmpty) ...[
                      const SizedBox(width: 8),
                      Flexible(
                        child: Text(
                          '↳ $parentOrigin',
                          style: const TextStyle(
                            fontSize: 11,
                            color: ConduitColors.violet,
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ] else if (session?.agentId.isNotEmpty == true) ...[
                      const SizedBox(width: 8),
                      Flexible(
                        child: Text(
                          '${session!.agentId}${session.modelName.isNotEmpty ? ' · ${session.modelName}' : ''}',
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
              ],
            ),
            actions: [
              if (hasSwarmEntry)
                IconButton(
                  key: const Key('detail_swarm_button'),
                  tooltip: '多智能体协作',
                  onPressed: _openSwarmPanel,
                  icon: const Icon(
                    Icons.hub_outlined,
                    color: ConduitColors.cyan,
                    size: 20,
                  ),
                ),
              if (branches.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(right: 4),
                  child: Center(
                    child: InkWell(
                      key: const Key('detail_branches_button'),
                      onTap: () async {
                        _unfocusKeyboard();
                        await _showBranchesSheet(branches);
                        _unfocusKeyboard();
                      },
                      borderRadius: BorderRadius.circular(8),
                      child: Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 7,
                          vertical: 4,
                        ),
                        decoration: BoxDecoration(
                          color: hasActiveBranch
                              ? ConduitColors.emerald.withValues(alpha: 0.16)
                              : ConduitColors.surfaceElevated,
                          borderRadius: BorderRadius.circular(8),
                          border: Border.all(
                            color: hasActiveBranch
                                ? ConduitColors.emerald.withValues(alpha: 0.5)
                                : ConduitColors.border,
                          ),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              '🔀 ${branches.length}',
                              style: TextStyle(
                                fontSize: 11.5,
                                fontWeight: FontWeight.w600,
                                color: hasActiveBranch
                                    ? ConduitColors.emerald
                                    : ConduitColors.textSecondary,
                              ),
                            ),
                            if (hasActiveBranch) ...[
                              const SizedBox(width: 4),
                              Container(
                                width: 6,
                                height: 6,
                                decoration: const BoxDecoration(
                                  color: ConduitColors.emerald,
                                  shape: BoxShape.circle,
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              if (canInterrupt)
                IconButton(
                  tooltip: '中断当前任务',
                  onPressed: () => ctrl.cancelTurn(widget.sessionId),
                  icon: const Icon(
                    Icons.stop_circle_outlined,
                    color: ConduitColors.rose,
                  ),
                ),
              Padding(
                padding: EdgeInsets.only(
                  right: session != null && SessionManageCaps.hasAnyAction(session)
                      ? 2
                      : 12,
                ),
                child: Center(
                  child: Container(
                    padding:
                        const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
                    decoration: BoxDecoration(
                      color: ConduitColors.surfaceElevated,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(color: ConduitColors.border),
                    ),
                    child: Text(
                      '#${timeline.lastAckedSeq}',
                      style: ConduitTheme.monoStyle.copyWith(
                        fontSize: 11,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                  ),
                ),
              ),
              if (session != null && SessionManageCaps.hasAnyAction(session))
                IconButton(
                  key: const Key('detail_session_menu_button'),
                  tooltip: '管理会话',
                  onPressed: () async {
                    _unfocusKeyboard();
                    await showSessionActionsSheet(
                      context: context,
                      controller: ctrl,
                      session: session,
                      onDeleted: () {
                        if (mounted) Navigator.of(context).maybePop();
                      },
                    );
                    _unfocusKeyboard();
                  },
                  icon: const Icon(Icons.more_vert_rounded, size: 20),
                ),
            ],
          ),
          body: Column(
            children: [
              if (!ctrl.isConnected &&
                  (ctrl.activeHost != null ||
                      ctrl.connectionStatus == ConnectionStatus.reconnecting ||
                      ctrl.connectionStatus == ConnectionStatus.error))
                Container(
                  key: const Key('detail_disconnect_banner'),
                  height: 28,
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  color: (ctrl.connectionStatus == ConnectionStatus.error
                          ? ConduitColors.rose
                          : ConduitColors.amber)
                      .withValues(alpha: 0.16),
                  child: Row(
                    children: [
                      Icon(
                        Icons.wifi_off_rounded,
                        size: 13.5,
                        color: ctrl.connectionStatus == ConnectionStatus.error
                            ? ConduitColors.rose
                            : ConduitColors.amber,
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          connectionStatusMeta(ctrl.connectionStatus).label,
                          style: TextStyle(
                            fontSize: 11.5,
                            fontWeight: FontWeight.w600,
                            color:
                                ctrl.connectionStatus == ConnectionStatus.error
                                    ? ConduitColors.rose
                                    : ConduitColors.amber,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      InkWell(
                        key: const Key('detail_retry_connect_button'),
                        onTap: () => ctrl.retryConnection(),
                        child: const Padding(
                          padding: EdgeInsets.symmetric(horizontal: 6),
                          child: Text(
                            '点此重试',
                            style: TextStyle(
                              fontSize: 11.5,
                              fontWeight: FontWeight.w700,
                              color: ConduitColors.cyan,
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),

              if (timeline.isReplaying)
                const LinearProgressIndicator(
                  minHeight: 2,
                  color: ConduitColors.cyan,
                  backgroundColor: ConduitColors.surface,
                ),

              // Main timeline + floating "Back to bottom" pill
              Expanded(
                child: Stack(
                  children: [
                    if (isEmpty)
                      const Center(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              Icons.terminal_rounded,
                              size: 36,
                              color: ConduitColors.textMuted,
                            ),
                            SizedBox(height: 10),
                            Text(
                              '等待会话事件流...',
                              style: TextStyle(
                                color: ConduitColors.textSecondary,
                                fontSize: 14,
                              ),
                            ),
                          ],
                        ),
                      )
                    else
                      Opacity(
                        opacity: _awaitingInitialBottomReveal ? 0.0 : 1.0,
                        child: NotificationListener<ScrollNotification>(
                          onNotification: _handleScrollNotification,
                          child: ConduitScrollbar(
                          controller: _scrollController,
                          child: CustomScrollView(
                            key: const Key('session_timeline_list'),
                            controller: _scrollController,
                            center: _centerKey,
                            slivers: [
                            // Above center (farthest up): 4-state history header
                            SliverToBoxAdapter(
                              child: _buildTopHistoryHeader(timeline),
                            ),
                            // Above center (adjacent to center): reverse-indexed groupedOlder
                            // index 0 == groupedOlder.last (closest to center) for 0px jitter!
                            if (groupedOlder.isNotEmpty)
                              SliverPadding(
                                padding:
                                    const EdgeInsets.fromLTRB(14, 10, 14, 0),
                                sliver: SliverList(
                                  delegate: SliverChildBuilderDelegate(
                                    (context, index) {
                                      final entry = groupedOlder[
                                          groupedOlder.length - 1 - index];
                                      return Padding(
                                        padding:
                                            const EdgeInsets.only(bottom: 10),
                                        child: _buildDisplayEntry(
                                          entry,
                                          'older',
                                          fetchBlobText,
                                          validSlashCommands,
                                        ),
                                      );
                                    },
                                    childCount: groupedOlder.length,
                                  ),
                                ),
                              ),
                            // Center anchor: short-chat fallback load-older pill
                            SliverToBoxAdapter(
                              key: _centerKey,
                              child: _buildShortChatOlderPill(timeline),
                            ),
                            // Below center: hot-zone groupedLive
                            if (groupedLive.isNotEmpty)
                              SliverPadding(
                                padding: EdgeInsets.fromLTRB(
                                  14,
                                  10,
                                  14,
                                  approvals.isEmpty ? 24 : 10,
                                ),
                                sliver: SliverList(
                                  delegate: SliverChildBuilderDelegate(
                                    (context, index) {
                                      final entry = groupedLive[index];
                                      return Padding(
                                        padding: EdgeInsets.only(
                                          bottom:
                                              index == groupedLive.length - 1
                                                  ? 0
                                                  : 10,
                                        ),
                                        child: _buildDisplayEntry(
                                          entry,
                                          'live',
                                          fetchBlobText,
                                          validSlashCommands,
                                        ),
                                      );
                                    },
                                    childCount: groupedLive.length,
                                  ),
                                ),
                              ),
                            // Below liveItems: active pending approvals
                            if (approvals.isNotEmpty)
                              SliverPadding(
                                padding: EdgeInsets.fromLTRB(
                                  14,
                                  0,
                                  14,
                                  isRunning ? 10 : 24,
                                ),
                                sliver: SliverList(
                                  delegate: SliverChildBuilderDelegate(
                                    (context, index) {
                                      final approval = approvals[index];
                                      return Padding(
                                        padding: EdgeInsets.only(
                                          bottom: index == approvals.length - 1
                                              ? 0
                                              : 10,
                                        ),
                                        child: ApprovalCard(
                                          approval: approval,
                                          capabilities: caps,
                                          isSubmitting:
                                              ctrl.isSubmittingApproval(
                                            approval.approvalId,
                                          ),
                                          onDecide: _decideApproval,
                                        ),
                                      );
                                    },
                                    childCount: approvals.length,
                                  ),
                                ),
                              ),
                            // Bottom live work indicator when Agent is RUNNING
                              if (isRunning)
                                SliverPadding(
                                  padding:
                                      const EdgeInsets.fromLTRB(14, 0, 14, 24),
                                  sliver: SliverToBoxAdapter(
                                    child: _LiveActivityBar(
                                      key: const Key('live_activity_bar'),
                                      activityLabel: activityLabel,
                                      startedAtMs: ctrl
                                          .effectiveActivityStartedAtMs(
                                        widget.sessionId,
                                      ),
                                      onTap: hasSwarmEntry
                                          ? _openSwarmPanel
                                          : null,
                                      actionHint:
                                          hasSwarmEntry ? '查看协作 ›' : null,
                                    ),
                                  ),
                                ),
                            ],
                          ),
                        ),
                      ),
                    ),

                    // Sticky-bottom unlock pill
                    if (!_stickToBottom && !_awaitingInitialBottomReveal)
                      Positioned(
                        right: 16,
                        bottom: 14,
                        child: FilledButton.icon(
                          key: const Key('scroll_to_bottom_button'),
                          onPressed: _scrollToBottomAnimated,
                          icon: const Icon(
                            Icons.arrow_downward_rounded,
                            size: 16,
                          ),
                          label: Text(
                            _hasUnreadBelow ? '有新输出 · 回到底部' : '回到底部',
                            style: const TextStyle(fontSize: 12.5),
                          ),
                          style: FilledButton.styleFrom(
                            backgroundColor: ConduitColors.surfaceElevated,
                            foregroundColor: ConduitColors.cyan,
                            side: BorderSide(
                              color: ConduitColors.cyan.withValues(alpha: 0.6),
                            ),
                            elevation: 4,
                            padding: const EdgeInsets.symmetric(
                              horizontal: 12,
                              vertical: 8,
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
              ),

              // Slash command autocomplete overlay above composer
              if (canSendMessage &&
                  _slashMenuOpen &&
                  catalog != null &&
                  catalog.slashCommands.isNotEmpty)
                SlashCommandOverlay(
                  commands: catalog.slashCommands,
                  query: _slashQuery,
                  onSelect: _handleSlashCommandSelected,
                  onDismiss: () => setState(() {
                    _slashMenuOpen = false;
                    _slashQuery = '';
                  }),
                ),

              // Capability-gated bottom prompt composer + schema-driven control bar
              if (canSendMessage)
                SafeArea(
                  top: false,
                  child: Builder(
                    builder: (_) {
                      final queuedItems = ctrl.queuedMessagesFor(widget.sessionId);
                      final queueCount = queuedItems.isNotEmpty
                          ? queuedItems.length
                          : meta.queueCount;
                      final queuePaused = ctrl.isQueuePaused(widget.sessionId);
                      final supportsQueue = caps == null ||
                          caps.extensions.contains('conduit.queue.v1');
                      final supportsAttachments =
                          caps != null && caps.supportedAttachments.isNotEmpty;
                      final isBusy = isRunning || meta.activeSubagents > 0;
                      final hasComposerContent =
                          _promptController.text.trim().isNotEmpty ||
                              _pendingAttachments.isNotEmpty;
                      final showStopBtn = canInterrupt && !hasComposerContent;
                      final showQueueBtn =
                          !showStopBtn && isBusy && supportsQueue;
                      final hasSlashSupport = catalog != null &&
                          catalog.slashCommandScope !=
                              ControlScope.CONTROL_SCOPE_UNSUPPORTED;

                      return Container(
                        padding: const EdgeInsets.fromLTRB(12, 8, 12, 10),
                        decoration: const BoxDecoration(
                          color: ConduitColors.surface,
                          border: Border(
                            top: BorderSide(color: ConduitColors.border),
                          ),
                        ),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            // Gateway-persisted message queue bar
                            if (queueCount > 0) ...[
                              _MessageQueueBar(
                                count: queueCount,
                                paused: queuePaused,
                                expanded: _queueExpanded,
                                items: queuedItems,
                                onToggleExpand: () => setState(() {
                                  _queueExpanded = !_queueExpanded;
                                  _queueManuallyCollapsed = !_queueExpanded;
                                }),
                                onResume: () =>
                                    ctrl.resumeQueue(widget.sessionId),
                                onFlushNow: (item) async {
                                  await ctrl.flushQueuedMessageNow(
                                    widget.sessionId,
                                    queueId: item.queueId,
                                  );
                                  _lastKnownQueueCount = ctrl
                                      .queuedMessagesFor(widget.sessionId)
                                      .length;
                                },
                                onPullToEdit: (item) async {
                                  final messenger = ScaffoldMessenger.of(context);
                                  final existing = _promptController.text;
                                  final nextText = existing.trim().isNotEmpty
                                      ? (item.prompt.isNotEmpty
                                          ? '$existing\n${item.prompt}'
                                          : existing)
                                      : item.prompt;
                                  _promptController.text = nextText;
                                  _promptController.selection =
                                      TextSelection.collapsed(
                                    offset: nextText.length,
                                  );

                                  final restoredAttachments =
                                      <_PendingAttachment>[];
                                  final metas = item.attachments.isNotEmpty
                                      ? item.attachments
                                      : item.attachmentBlobIds
                                          .map(
                                            (id) => QueuedAttachmentMeta(
                                              blobId: id,
                                              filename: '附件',
                                              mimeType:
                                                  'application/octet-stream',
                                            ),
                                          )
                                          .toList();
                                  for (final m in metas) {
                                    if (_pendingAttachments.length +
                                            restoredAttachments.length >=
                                        _maxAttachments) {
                                      break;
                                    }
                                    final dup = _pendingAttachments.any(
                                          (p) => p.uploadedBlobId == m.blobId,
                                        ) ||
                                        restoredAttachments.any(
                                          (p) => p.uploadedBlobId == m.blobId,
                                        );
                                    if (dup) continue;
                                    final cachedFile =
                                        ctrl.cachedLocalFileForBlob(m.blobId);
                                    restoredAttachments.add(
                                      _PendingAttachment(
                                        filename: m.filename.isNotEmpty
                                            ? m.filename
                                            : '附件',
                                        mimeType: m.mimeType,
                                        file: cachedFile,
                                        sizeBytes: m.sizeBytes,
                                        isImage: m.isImage,
                                        uploadedBlobId: m.blobId,
                                        remoteFilePath: m.filePath.isNotEmpty
                                            ? m.filePath
                                            : null,
                                      ),
                                    );
                                  }

                                  if (mounted &&
                                      (restoredAttachments.isNotEmpty ||
                                          item.modelOverride != null ||
                                          item.settingOverrides.isNotEmpty)) {
                                    setState(() {
                                      _pendingAttachments
                                          .addAll(restoredAttachments);
                                      if (item.modelOverride != null) {
                                        _pendingNextTurnModel =
                                            item.modelOverride;
                                      }
                                      for (final sv in item.settingOverrides) {
                                        _pendingNextTurnSettings.removeWhere(
                                          (e) => e.key == sv.key,
                                        );
                                        _pendingNextTurnSettings.add(sv);
                                      }
                                    });
                                  }

                                  await ctrl.removeQueuedMessage(
                                    widget.sessionId,
                                    item.queueId,
                                  );
                                  _lastKnownQueueCount = ctrl
                                      .queuedMessagesFor(widget.sessionId)
                                      .length;
                                  if (existing.trim().isNotEmpty && mounted) {
                                    showConduitSnackBar(
                                      messenger,
                                      '已追加到当前草稿末尾',
                                    );
                                  }
                                },
                                onRemove: (item) async {
                                  await ctrl.removeQueuedMessage(
                                    widget.sessionId,
                                    item.queueId,
                                  );
                                  _lastKnownQueueCount = ctrl
                                      .queuedMessagesFor(widget.sessionId)
                                      .length;
                                },
                              ),
                              const SizedBox(height: 8),
                            ],

                            // Upload progress chip while streaming attachments
                            if (_uploadProgressLabel != null) ...[
                              Padding(
                                padding: const EdgeInsets.only(bottom: 6),
                                child: Row(
                                  children: [
                                    const SizedBox(
                                      width: 12,
                                      height: 12,
                                      child: CircularProgressIndicator(
                                        strokeWidth: 1.8,
                                        color: ConduitColors.cyan,
                                      ),
                                    ),
                                    const SizedBox(width: 8),
                                    Text(
                                      _uploadProgressLabel!,
                                      style: const TextStyle(
                                        fontSize: 11.5,
                                        color: ConduitColors.cyan,
                                        fontWeight: FontWeight.w600,
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                            ],

                            // Pending E2EE attachments strip
                            if (_pendingAttachments.isNotEmpty) ...[
                              SizedBox(
                                key: const Key('pending_attachments_strip'),
                                height: 54,
                                child: ListView.separated(
                                  scrollDirection: Axis.horizontal,
                                  itemCount: _pendingAttachments.length,
                                  separatorBuilder: (_, _) =>
                                      const SizedBox(width: 8),
                                  itemBuilder: (_, idx) {
                                    final att = _pendingAttachments[idx];
                                    return Container(
                                      padding: const EdgeInsets.fromLTRB(
                                        6,
                                        4,
                                        4,
                                        4,
                                      ),
                                      decoration: BoxDecoration(
                                        color: ConduitColors.surfaceElevated,
                                        borderRadius: BorderRadius.circular(10),
                                        border: Border.all(
                                          color: ConduitColors.borderStrong,
                                        ),
                                      ),
                                      child: Row(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          InkWell(
                                            key: Key('pending_attachment_preview_$idx'),
                                            borderRadius:
                                                BorderRadius.circular(8),
                                            onTap: () =>
                                                _openPendingAttachmentPreview(
                                              idx,
                                            ),
                                            child: Row(
                                              mainAxisSize: MainAxisSize.min,
                                              children: [
                                                if (att.isImage &&
                                                    att.file != null)
                                                  ClipRRect(
                                                    borderRadius:
                                                        BorderRadius.circular(
                                                      6,
                                                    ),
                                                    child: Image.file(
                                                      att.file!,
                                                      width: 40,
                                                      height: 40,
                                                      cacheWidth: 160,
                                                      fit: BoxFit.cover,
                                                    ),
                                                  )
                                                else if (att.isImage &&
                                                    att.bytes != null)
                                                  ClipRRect(
                                                    borderRadius:
                                                        BorderRadius.circular(
                                                      6,
                                                    ),
                                                    child: Image.memory(
                                                      att.bytes!,
                                                      width: 40,
                                                      height: 40,
                                                      cacheWidth: 160,
                                                      fit: BoxFit.cover,
                                                    ),
                                                  )
                                                else if (att.isImage &&
                                                    att.remoteFilePath !=
                                                        null &&
                                                    att.remoteFilePath!
                                                        .isNotEmpty)
                                                  _PendingRemoteThumb(
                                                    path: att.remoteFilePath!,
                                                    onFetch: _fetchThumbnail,
                                                  )
                                                else
                                                  Icon(
                                                    att.isImage
                                                        ? Icons.image_outlined
                                                        : Icons
                                                            .insert_drive_file_outlined,
                                                    size: 20,
                                                    color: ConduitColors.cyan,
                                                  ),
                                                const SizedBox(width: 6),
                                                ConstrainedBox(
                                                  constraints:
                                                      const BoxConstraints(
                                                    maxWidth: 110,
                                                  ),
                                                  child: Text(
                                                    att.filename,
                                                    overflow:
                                                        TextOverflow.ellipsis,
                                                    style: const TextStyle(
                                                      fontSize: 11.5,
                                                    ),
                                                  ),
                                                ),
                                              ],
                                            ),
                                          ),
                                          IconButton(
                                            padding: EdgeInsets.zero,
                                            constraints: const BoxConstraints(
                                              minWidth: 24,
                                              minHeight: 24,
                                            ),
                                            iconSize: 15,
                                            onPressed: () => setState(
                                              () => _pendingAttachments
                                                  .removeAt(idx),
                                            ),
                                            icon: const Icon(
                                              Icons.close_rounded,
                                              color: ConduitColors.textMuted,
                                            ),
                                          ),
                                        ],
                                      ),
                                    );
                                  },
                                ),
                              ),
                              const SizedBox(height: 8),
                            ],

                            Row(
                              crossAxisAlignment: CrossAxisAlignment.end,
                              children: [
                                if (supportsAttachments) ...[
                                  SizedBox(
                                    height: 44,
                                    width: 38,
                                    child: IconButton(
                                      key: const Key('composer_attach_button'),
                                      tooltip: '添加图片或文件',
                                      padding: EdgeInsets.zero,
                                      onPressed: _sendingPrompt
                                          ? null
                                          : _openAttachmentSheet,
                                      icon: const Icon(
                                        Icons.add_circle_outline_rounded,
                                        size: 23,
                                        color: ConduitColors.textSecondary,
                                      ),
                                    ),
                                  ),
                                  const SizedBox(width: 4),
                                ],
                                Expanded(
                                  child: TextField(
                                    key: const Key('prompt_composer_input'),
                                    controller: _promptController,
                                    focusNode: _promptFocusNode,
                                    minLines: 1,
                                    maxLines: 5,
                                    keyboardType: TextInputType.multiline,
                                    textInputAction: TextInputAction.newline,
                                    inputFormatters: [
                                      _SlashEnterInterceptorFormatter(
                                        getCandidates: _currentSlashCandidates,
                                        onSelectFirst: (cmd) =>
                                            unawaited(_handleSlashCommandSelected(cmd)),
                                      ),
                                    ],
                                    onChanged: (_) {
                                      _syncSlashOverlayFromCursor();
                                      setState(() {});
                                    },
                                    decoration: InputDecoration(
                                      hintText: hasSlashSupport
                                          ? '输入消息，输入 / 唤起命令'
                                          : '输入消息...',
                                      isDense: true,
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 8),
                                SizedBox(
                                  height: 44,
                                  width: 44,
                                  child: showStopBtn
                                      ? FilledButton(
                                          key: const Key(
                                            'composer_stop_button',
                                          ),
                                          onPressed: () =>
                                              ctrl.cancelTurn(widget.sessionId),
                                          style: FilledButton.styleFrom(
                                            backgroundColor: ConduitColors.rose,
                                            foregroundColor: Colors.white,
                                            padding: EdgeInsets.zero,
                                            shape: RoundedRectangleBorder(
                                              borderRadius:
                                                  BorderRadius.circular(10),
                                            ),
                                          ),
                                          child: const Icon(
                                            Icons.stop_rounded,
                                            size: 22,
                                          ),
                                        )
                                      : GestureDetector(
                                          onLongPress: (!_sendingPrompt &&
                                                  supportsQueue &&
                                                  hasComposerContent)
                                              ? _openSendOptionsSheet
                                              : null,
                                          child: FilledButton(
                                            key: Key(
                                              showQueueBtn
                                                  ? 'composer_queue_button'
                                                  : 'prompt_send_button',
                                            ),
                                            onPressed: _sendingPrompt
                                                ? null
                                                : (showQueueBtn
                                                    ? _enqueuePrompt
                                                    : _sendPrompt),
                                            style: FilledButton.styleFrom(
                                              backgroundColor: showQueueBtn
                                                  ? ConduitColors.cyan
                                                  : null,
                                              foregroundColor: showQueueBtn
                                                  ? Colors.black
                                                  : null,
                                              padding: EdgeInsets.zero,
                                              shape: RoundedRectangleBorder(
                                                borderRadius:
                                                    BorderRadius.circular(10),
                                              ),
                                            ),
                                            child: _sendingPrompt
                                                ? const SizedBox(
                                                    width: 18,
                                                    height: 18,
                                                    child:
                                                        CircularProgressIndicator(
                                                      strokeWidth: 2,
                                                      color: Colors.white,
                                                    ),
                                                  )
                                                : Icon(
                                                    showQueueBtn
                                                        ? Icons
                                                            .playlist_add_rounded
                                                        : Icons.send_rounded,
                                                    size: showQueueBtn
                                                        ? 22
                                                        : 19,
                                                  ),
                                          ),
                                        ),
                                ),
                              ],
                            ),
                            ComposerControlBar(
                              catalog: catalog,
                              isCreateMode: false,
                              activeModel: session?.hasActiveModel() == true
                                  ? session!.activeModel
                                  : null,
                              fallbackModelName: session?.modelName ?? '',
                              pendingNextTurnModel: _pendingNextTurnModel,
                              activeSettings:
                                  session?.activeSettings ?? const [],
                              pendingSettings: _pendingNextTurnSettings,
                              onModelSelected: (sel) =>
                                  _handleModelSelected(catalog, sel),
                              onSettingSelected: _handleSettingSelected,
                              onRefreshCatalog: session == null ||
                                      session.agentId.isEmpty
                                  ? null
                                  : () => ctrl.getControlCatalog(
                                        session.agentId,
                                        sessionId: session.sessionId,
                                        workspaceRoot: session.workspaceRoot,
                                        forceRefresh: true,
                                      ),
                            ),
                          ],
                        ),
                      );
                    },
                  ),
                )
              else
                SafeArea(
                  top: false,
                  child: Container(
                    key: const Key('readonly_session_banner'),
                    width: double.infinity,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 14,
                      vertical: 11,
                    ),
                    decoration: const BoxDecoration(
                      color: ConduitColors.surface,
                      border: Border(
                        top: BorderSide(color: ConduitColors.border),
                      ),
                    ),
                    child: Row(
                      children: [
                        Icon(
                          Icons.visibility_outlined,
                          size: 16,
                          color: ConduitColors.amber.withValues(alpha: 0.9),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            _resolveReadOnlyHint(session, ctrl),
                            style: const TextStyle(
                              fontSize: 12,
                              color: ConduitColors.textSecondary,
                              height: 1.35,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}

/// Pulsing live activity indicator rendered at the bottom of the timeline
/// whenever the session is in `RUNNING` state, eliminating blank waiting feel.
/// Becomes a tappable card leading into [SwarmPanelPage] when subagents are active.
class _LiveActivityBar extends StatefulWidget {
  const _LiveActivityBar({
    super.key,
    required this.activityLabel,
    this.startedAtMs = 0,
    this.onTap,
    this.actionHint,
  });

  final String activityLabel;
  final int startedAtMs;
  final VoidCallback? onTap;
  final String? actionHint;

  @override
  State<_LiveActivityBar> createState() => _LiveActivityBarState();
}

class _LiveActivityBarState extends State<_LiveActivityBar>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulseController;
  Timer? _elapsedTimer;
  late int _anchorMs;
  int _elapsedSeconds = 0;

  int _computeElapsedSeconds() {
    final nowMs = DateTime.now().millisecondsSinceEpoch;
    final diff = (nowMs - _anchorMs) ~/ 1000;
    return diff > 0 ? diff : 0;
  }

  @override
  void initState() {
    super.initState();
    _anchorMs = widget.startedAtMs > 0
        ? widget.startedAtMs
        : DateTime.now().millisecondsSinceEpoch;
    _elapsedSeconds = _computeElapsedSeconds();
    _pulseController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 900),
    )..repeat(reverse: true);
    _elapsedTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) {
        final next = _computeElapsedSeconds();
        if (next != _elapsedSeconds) {
          setState(() => _elapsedSeconds = next);
        }
      }
    });
  }

  @override
  void didUpdateWidget(covariant _LiveActivityBar oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.startedAtMs > 0 && widget.startedAtMs != _anchorMs) {
      _anchorMs = widget.startedAtMs;
      _elapsedSeconds = _computeElapsedSeconds();
    }
  }

  @override
  void dispose() {
    _elapsedTimer?.cancel();
    _pulseController.dispose();
    super.dispose();
  }

  String _formatElapsed(int secs) {
    if (secs < 60) return '${secs}s';
    if (secs < 3600) {
      final m = secs ~/ 60;
      final s = secs % 60;
      return '${m}m ${s.toString().padLeft(2, '0')}s';
    }
    final h = secs ~/ 3600;
    final m = (secs % 3600) ~/ 60;
    return '${h}h ${m.toString().padLeft(2, '0')}m';
  }

  @override
  Widget build(BuildContext context) {
    final label = widget.activityLabel.trim().isNotEmpty
        ? widget.activityLabel.trim()
        : 'Agent 正在思考与执行...';

    final card = Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
      decoration: BoxDecoration(
        color: ConduitColors.emerald.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: ConduitColors.emerald.withValues(alpha: 0.35),
        ),
      ),
      child: Row(
        children: [
          FadeTransition(
            opacity: Tween<double>(begin: 0.35, end: 1.0)
                .animate(_pulseController),
            child: Container(
              width: 9,
              height: 9,
              decoration: const BoxDecoration(
                color: ConduitColors.emerald,
                shape: BoxShape.circle,
              ),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w500,
                color: ConduitColors.textPrimary,
              ),
              overflow: TextOverflow.ellipsis,
            ),
          ),
          if (widget.actionHint != null) ...[
            const SizedBox(width: 8),
            Text(
              widget.actionHint!,
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: ConduitColors.cyan,
              ),
            ),
          ],
          const SizedBox(width: 8),
          Text(
            _formatElapsed(_elapsedSeconds),
            style: ConduitTheme.monoStyle.copyWith(
              fontSize: 11.5,
              color: ConduitColors.emerald,
            ),
          ),
        ],
      ),
    );

    if (widget.onTap != null) {
      return Material(
        color: Colors.transparent,
        child: InkWell(
          key: const Key('live_activity_swarm_card'),
          onTap: widget.onTap,
          borderRadius: BorderRadius.circular(12),
          child: card,
        ),
      );
    }
    return card;
  }
}

class _PendingAttachment {
  const _PendingAttachment({
    required this.filename,
    required this.mimeType,
    this.bytes,
    this.file,
    this.sizeBytes = 0,
    required this.isImage,
    this.uploadedBlobId,
    this.remoteFilePath,
  });

  final String filename;
  final String mimeType;
  final Uint8List? bytes;
  final File? file;
  final int sizeBytes;
  final bool isImage;
  final String? uploadedBlobId;
  final String? remoteFilePath;
}

class _PendingRemoteThumb extends StatefulWidget {
  const _PendingRemoteThumb({
    required this.path,
    required this.onFetch,
  });

  final String path;
  final ThumbnailFetchCallback onFetch;

  @override
  State<_PendingRemoteThumb> createState() => _PendingRemoteThumbState();
}

class _PendingRemoteThumbState extends State<_PendingRemoteThumb> {
  Uint8List? _bytes;
  int _loadGen = 0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant _PendingRemoteThumb oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.path != widget.path) {
      _bytes = null;
      _load();
    }
  }

  void _load() {
    final gen = ++_loadGen;
    widget.onFetch(widget.path).then((data) {
      if (!mounted || gen != _loadGen) return;
      if (data != null && data.isNotEmpty) {
        setState(() => _bytes = data);
      }
    }).catchError((_) {});
  }

  @override
  Widget build(BuildContext context) {
    if (_bytes != null) {
      return ClipRRect(
        borderRadius: BorderRadius.circular(6),
        child: Image.memory(
          _bytes!,
          width: 40,
          height: 40,
          cacheWidth: 160,
          fit: BoxFit.cover,
        ),
      );
    }
    return const Icon(
      Icons.image_outlined,
      size: 20,
      color: ConduitColors.cyan,
    );
  }
}

/// Intercepts a single inserted `\n` from soft/hard keyboards when the slash
/// command overlay is open (and IME is not composing) to select the top candidate.
class _SlashEnterInterceptorFormatter extends TextInputFormatter {
  _SlashEnterInterceptorFormatter({
    required this.getCandidates,
    required this.onSelectFirst,
  });

  final List<SlashCommand> Function() getCandidates;
  final ValueChanged<SlashCommand> onSelectFirst;

  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    final candidates = getCandidates();
    if (candidates.isEmpty) return newValue;
    if (oldValue.composing.isValid && !oldValue.composing.isCollapsed) {
      return newValue;
    }
    if (newValue.text.length != oldValue.text.length + 1) {
      return newValue;
    }
    final cursor = newValue.selection.baseOffset;
    final insertedIdx = cursor > 0 && cursor <= newValue.text.length
        ? cursor - 1
        : newValue.text.length - 1;
    if (insertedIdx < 0 || newValue.text[insertedIdx] != '\n') {
      return newValue;
    }
    final first = candidates.first;
    scheduleMicrotask(() => onSelectFirst(first));
    return oldValue;
  }
}

class _MessageQueueBar extends StatelessWidget {
  const _MessageQueueBar({
    required this.count,
    required this.paused,
    required this.expanded,
    required this.items,
    required this.onToggleExpand,
    required this.onResume,
    required this.onFlushNow,
    required this.onPullToEdit,
    required this.onRemove,
  });

  final int count;
  final bool paused;
  final bool expanded;
  final List<QueuedMessageItem> items;
  final VoidCallback onToggleExpand;
  final VoidCallback onResume;
  final ValueChanged<QueuedMessageItem> onFlushNow;
  final ValueChanged<QueuedMessageItem> onPullToEdit;
  final ValueChanged<QueuedMessageItem> onRemove;

  @override
  Widget build(BuildContext context) {
    final accent = paused ? ConduitColors.rose : ConduitColors.cyan;
    return Container(
      key: const Key('message_queue_bar'),
      decoration: BoxDecoration(
        color: accent.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: accent.withValues(alpha: 0.4)),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          InkWell(
            key: const Key('message_queue_header'),
            borderRadius: BorderRadius.circular(10),
            onTap: onToggleExpand,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
              child: Row(
                children: [
                  Icon(
                    paused
                        ? Icons.pause_circle_outline_rounded
                        : Icons.queue_rounded,
                    size: 15,
                    color: accent,
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      paused
                          ? '队列已暂停 ($count)'
                          : '队列 ($count) · 完成后自动发送',
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: accent,
                      ),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (paused)
                    TextButton(
                      key: const Key('queue_resume_button'),
                      onPressed: onResume,
                      style: TextButton.styleFrom(
                        foregroundColor: ConduitColors.emerald,
                        visualDensity: VisualDensity.compact,
                        padding: const EdgeInsets.symmetric(horizontal: 8),
                        minimumSize: Size.zero,
                      ),
                      child: const Text('继续', style: TextStyle(fontSize: 12)),
                    ),
                  Icon(
                    expanded
                        ? Icons.keyboard_arrow_down_rounded
                        : Icons.keyboard_arrow_up_rounded,
                    size: 16,
                    color: ConduitColors.textSecondary,
                  ),
                ],
              ),
            ),
          ),
          if (expanded && items.isNotEmpty) ...[
            const Divider(height: 1, color: ConduitColors.border),
            ConstrainedBox(
              constraints: const BoxConstraints(maxHeight: 160),
              child: ListView.separated(
                shrinkWrap: true,
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                itemCount: items.length,
                separatorBuilder: (_, _) => const SizedBox(height: 6),
                itemBuilder: (_, idx) {
                  final item = items[idx];
                  final textPreview = item.prompt.trim().isNotEmpty
                      ? item.prompt.trim()
                      : '[${item.attachmentCount} 个附件]';
                  return Row(
                    key: Key('queued_item_${item.queueId}'),
                    children: [
                      Text(
                        '#${idx + 1}',
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 11,
                          fontWeight: FontWeight.w600,
                          color: ConduitColors.cyan,
                        ),
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          textPreview,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 12,
                            color: ConduitColors.textPrimary,
                          ),
                        ),
                      ),
                      if (item.attachmentCount > 0) ...[
                        const SizedBox(width: 4),
                        Container(
                          key: Key('queued_item_att_badge_${item.queueId}'),
                          padding: const EdgeInsets.symmetric(
                            horizontal: 5,
                            vertical: 1,
                          ),
                          decoration: BoxDecoration(
                            color: ConduitColors.surface,
                            borderRadius: BorderRadius.circular(5),
                            border: Border.all(
                              color: ConduitColors.cyan.withValues(alpha: 0.45),
                            ),
                          ),
                          child: Text(
                            '📎 ${item.attachmentCount}',
                            style: const TextStyle(
                              fontSize: 10,
                              color: ConduitColors.cyan,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                      IconButton(
                        key: Key('queue_flush_${item.queueId}'),
                        tooltip: '立即发出',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onFlushNow(item),
                        icon: const Icon(
                          Icons.send_rounded,
                          color: ConduitColors.emerald,
                        ),
                      ),
                      IconButton(
                        key: Key('queue_edit_${item.queueId}'),
                        tooltip: '拉回编辑',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onPullToEdit(item),
                        icon: const Icon(
                          Icons.edit_outlined,
                          color: ConduitColors.cyan,
                        ),
                      ),
                      IconButton(
                        key: Key('queue_remove_${item.queueId}'),
                        tooltip: '移除',
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(
                          minWidth: 28,
                          minHeight: 28,
                        ),
                        iconSize: 15,
                        onPressed: () => onRemove(item),
                        icon: const Icon(
                          Icons.close_rounded,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ],
                  );
                },
              ),
            ),
          ],
        ],
      ),
    );
  }
}
