import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../../../core/link/rpc_exception.dart';
import '../../../../gen/proto/conduit/v3/control.pb.dart';
import '../../../../widgets/conduit_snackbar.dart';
import '../composer_panel.dart';

mixin ComposerEditorDraft on State<SessionComposerPanel> {
  late final SlashOverlayController slashController;
  bool slashMenuOpen = false;
  String _slashQuery = '';
  ActiveSlashToken? _activeSlashToken;
  TextEditingValue _prevTextValue = TextEditingValue.empty;
  bool _handlingSlashReplace = false;
  final Set<String> _busyCommands = <String>{};

  Future<void> runCommand(
    String lockKey,
    Future<void> Function() action, {
    String? errorPrefix,
  }) async {
    if (_busyCommands.contains(lockKey)) return;
    _busyCommands.add(lockKey);
    final messenger = ScaffoldMessenger.of(context);
    try {
      await action();
    } catch (e) {
      if (mounted) {
        final detailMsg = e is ConduitRpcException ? e.message : '$e';
        showConduitSnackBar(
          messenger,
          errorPrefix != null ? '$errorPrefix: $detailMsg' : detailMsg,
        );
      }
    } finally {
      _busyCommands.remove(lockKey);
    }
  }

  @override
  void initState() {
    super.initState();
    slashController = widget.slashOverlay ?? SlashOverlayController();
    slashController
      ..select = selectSlashCommand
      ..dismiss = dismissSlashMenu;

    widget.promptFocusNode.addListener(_onFocusChanged);
    widget.scope.composer.onTextSyncedFromServer = _onServerTextSynced;
    final initial = widget.scope.composer.textFor(widget.sessionId);
    if (initial.isNotEmpty && widget.promptController.text != initial) {
      widget.promptController.text = initial;
    }
    _prevTextValue = widget.promptController.value;
    widget.promptController.addListener(_onTextChanged);
  }

  @override
  void dispose() {
    if (widget.scope.composer.onTextSyncedFromServer == _onServerTextSynced) {
      widget.scope.composer.onTextSyncedFromServer = null;
    }
    widget.promptController.removeListener(_onTextChanged);
    widget.promptFocusNode.removeListener(_onFocusChanged);
    unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    if (widget.slashOverlay == null) slashController.dispose();
    super.dispose();
  }

  void _onServerTextSynced(
    String sessionId,
    String newText, {
    bool merged = false,
  }) {
    if (!mounted || sessionId != widget.sessionId) return;
    if (widget.promptController.text != newText) {
      widget.promptController.value = TextEditingValue(
        text: newText,
        selection: TextSelection.collapsed(offset: newText.length),
      );
    }
    if (merged) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '已合并来自其他设备的最新草稿');
    }
  }

  void _onFocusChanged() {
    if (!widget.promptFocusNode.hasFocus) {
      unawaited(widget.scope.composer.flushDraft(widget.sessionId));
    }
  }

  void clearSubmittedEditor() {
    widget.promptController.removeListener(_onTextChanged);
    try {
      widget.promptController.clear();
      _prevTextValue = widget.promptController.value;
      dismissSlashMenu();
    } finally {
      widget.promptController.addListener(_onTextChanged);
    }
  }

  void _onTextChanged() {
    final val = widget.promptController.value;
    final prevVal = _prevTextValue;
    _prevTextValue = val;

    final isComposing = val.composing.isValid && !val.composing.isCollapsed;
    widget.scope.composer.setComposingIme(widget.sessionId, isComposing);
    widget.scope.composer.setLocalText(widget.sessionId, val.text);

    if (_handlingSlashReplace) return;

    // Android soft keyboard Enter (`TextInputAction.newline`): when the slash
    // menu is open and the user inserts a single `\n` right at the end of the
    // active slash token (outside IME composition), select the first candidate
    // instead of inserting a newline.
    final prevToken = _activeSlashToken;
    if (!isComposing &&
        slashMenuOpen &&
        prevToken != null &&
        val.text.length == prevVal.text.length + 1 &&
        val.selection.isValid &&
        val.selection.isCollapsed &&
        val.selection.baseOffset == prevToken.end + 1 &&
        prevToken.end <= prevVal.text.length &&
        val.text.codeUnitAt(prevToken.end) == 0x0A &&
        val.text.substring(0, prevToken.end) ==
            prevVal.text.substring(0, prevToken.end) &&
        val.text.substring(prevToken.end + 1) ==
            prevVal.text.substring(prevToken.end)) {
      final candidates = _filteredSlashCommandsFor(prevToken.query);
      if (candidates.isNotEmpty) {
        unawaited(
          selectSlashCommand(
            candidates.first,
            tokenOverride: ActiveSlashToken(
              start: prevToken.start,
              end: prevToken.end + 1,
              query: prevToken.query,
            ),
          ),
        );
        return;
      }
    }

    // Slash command detection at collapsed cursor (supports start, mid-line,
    // after newline, or directly after CJK/punctuation, while ignoring paths/URLs).
    final token = isComposing
        ? null
        : detectActiveSlashToken(val.text, val.selection);
    if (token != null) {
      if (widget.catalog == null) {
        widget.onEnsureCatalog?.call();
      }
      if (!slashMenuOpen ||
          _slashQuery != token.query ||
          _activeSlashToken != token) {
        setState(() {
          slashMenuOpen = true;
          _slashQuery = token.query;
          _activeSlashToken = token;
          slashController.value = token;
        });
      }
    } else {
      dismissSlashMenu();
    }
  }

  void dismissSlashMenu() {
    if (!slashMenuOpen && _activeSlashToken == null) return;
    setState(() {
      slashMenuOpen = false;
      _slashQuery = '';
      _activeSlashToken = null;
      slashController.value = null;
    });
  }

  List<SlashCommand> _filteredSlashCommandsFor(String query) =>
      matchingCommands(widget.catalog, query);
  List<SlashCommand> filteredSlashCommands() =>
      _filteredSlashCommandsFor(_slashQuery);

  Future<void> selectSlashCommand(
    SlashCommand cmd, {
    ActiveSlashToken? tokenOverride,
  }) async {
    final curVal = widget.promptController.value;
    if (curVal.composing.isValid && !curVal.composing.isCollapsed) return;
    final token =
        tokenOverride ?? detectActiveSlashToken(curVal.text, curVal.selection);
    if (token == null ||
        (tokenOverride == null &&
            (token != _activeSlashToken ||
                !filteredSlashCommands().contains(cmd)))) {
      return;
    }
    final before = curVal.text.substring(0, token.start);
    final after = curVal.text.substring(token.end);
    final isSoleToken = before.trim().isEmpty && after.trim().isEmpty;

    dismissSlashMenu();

    if (isSoleToken &&
        cmd.executionMode ==
            SlashCommandExecutionMode
                .SLASH_COMMAND_EXECUTION_MODE_CONTROL_ACTION &&
        cmd.behavior ==
            SlashCommandBehavior.SLASH_COMMAND_BEHAVIOR_IMMEDIATE_SEND) {
      _handlingSlashReplace = true;
      try {
        widget.promptController.clear();
        _prevTextValue = widget.promptController.value;
      } finally {
        _handlingSlashReplace = false;
      }
      widget.scope.composer.clearLocal(widget.sessionId);
      final messenger = ScaffoldMessenger.of(context);
      try {
        final resp = await widget.scope.commands.executeSlashCommand(
          sessionId: widget.sessionId,
          commandName: cmd.name,
        );
        if (mounted && resp.message.isNotEmpty) {
          showConduitSnackBar(messenger, resp.message);
        }
      } catch (e) {
        if (mounted) showConduitSnackBar(messenger, '执行命令失败: $e');
      }
      return;
    }

    final insertion = '/${cmd.name} ';
    final nextText = '$before$insertion$after';
    final nextOffset = before.length + insertion.length;
    _handlingSlashReplace = true;
    try {
      widget.promptController.value = TextEditingValue(
        text: nextText,
        selection: TextSelection.collapsed(offset: nextOffset),
      );
      _prevTextValue = widget.promptController.value;
    } finally {
      _handlingSlashReplace = false;
    }
    widget.promptFocusNode.requestFocus();
  }
}
