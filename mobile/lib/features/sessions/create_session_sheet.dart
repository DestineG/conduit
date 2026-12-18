import '../accounts/account_health.dart';

import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:uuid/uuid.dart';

import '../../core/conduit_scope.dart';
import '../../core/link/rpc_exception.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_segmented.dart';
import '../../widgets/conduit_sheet.dart';
import '../../widgets/conduit_snackbar.dart';
import '../accounts/account_presentation.dart';
import '../controls/control_bar.dart';

/// Opens the v3 Create Session sheet backed by `SubmitInput(NewSessionTarget)`
/// with Agent picker, Account picker (when multi-account), Workspace picker,
/// schema-driven Model/Permission controls, and initial prompt.
Future<String?> showCreateSessionSheet({
  required BuildContext context,
  required ConduitAppScope scope,
}) {
  return showModalBottomSheet<String>(
    context: context,
    isScrollControlled: true,
    barrierColor: context.palette.scrim,
    backgroundColor: Colors.transparent,
    builder: (ctx) => _CreateSessionSheetBody(scope: scope),
  );
}

class _CreateSessionSheetBody extends StatefulWidget {
  const _CreateSessionSheetBody({required this.scope});

  final ConduitAppScope scope;

  @override
  State<_CreateSessionSheetBody> createState() =>
      _CreateSessionSheetBodyState();
}

class _CreateSessionSheetBodyState extends State<_CreateSessionSheetBody> {
  final _promptCtrl = TextEditingController();
  final _workspaceCtrl = TextEditingController();

  String _agentId = '';
  String _accountId = '';
  String _selectedWorkspaceId = '';
  ControlCatalog? _catalog;
  ModelSelection? _selectedModel;
  final Map<String, SettingValue> _selectedSettings = {};
  bool _creating = false;
  String? _pendingCmdId;
  NewSessionTarget? _pendingTarget;
  String? _pendingPrompt;
  String? _error;
  int _generation = 0;
  Timer? _debounce;
  bool _catalogFailed = false;

  List<AgentRow> get _creatableAgents => widget.scope.agents.availableAgents
      .where((a) => a.defaultCapabilities.createSession)
      .toList();

  List<AccountRow> get _accounts => widget.scope.accounts
      .accountsForAgent(_agentId)
      .where(isAccountSwitchEligible)
      .toList();

  List<WorkspaceRow> get _workspaces {
    final directory = widget.scope.directory;
    final known = <String>{}, compatible = <String>{};
    for (final row in directory.allSessions) {
      if (row.agentId.isEmpty || row.workspaceId.isEmpty) continue;
      known.add(row.workspaceId);
      if (row.agentId == _agentId) compatible.add(row.workspaceId);
    }
    return directory.allWorkspaces
        .where(
          (ws) =>
              ws.kind != WorkspaceKind.WORKSPACE_KIND_VIRTUAL ||
              !known.contains(ws.workspaceId) ||
              compatible.contains(ws.workspaceId),
        )
        .toList();
  }

  String get _root =>
      _selectedWorkspaceId.isEmpty ? _workspaceCtrl.text.trim() : '';

  void _changeTarget(VoidCallback update, {bool typing = false}) {
    _debounce?.cancel();
    setState(() {
      update();
      _generation++;
      _selectedModel = null;
      _selectedSettings.clear();
      _catalog = null;
      _catalogFailed = false;
      _error = null;
    });
    if (typing) {
      _debounce = Timer(const Duration(milliseconds: 300), _loadCatalog);
    } else {
      _loadCatalog();
    }
  }

  @override
  void initState() {
    super.initState();
    final agents = _creatableAgents;
    if (agents.isNotEmpty) {
      final directory = widget.scope.directory;
      final selected = directory.selectedAccountFilter;
      final account = selected == null
          ? null
          : widget.scope.accounts.accountById(selected);
      if (account != null &&
          isAccountSwitchEligible(account) &&
          agents.any((agent) => agent.agentId == account.agentId)) {
        _agentId = account.agentId;
        _accountId = account.accountId;
      } else {
        final preferred = directory.selectedAgentFilter;
        _agentId =
            agents.where((a) => a.agentId == preferred).firstOrNull?.agentId ??
            agents.first.agentId;
        _syncDefaultAccount();
      }
      _loadCatalog();
    }
  }

  void _syncDefaultAccount() {
    // The mirror sorts the default account first.
    _accountId = _accounts.firstOrNull?.accountId ?? '';
  }

  Future<void> _loadCatalog({bool retry = false}) async {
    if (_agentId.isEmpty) return;
    final generation = ++_generation;
    if (retry) setState(() => _catalogFailed = false);
    final cat = await widget.scope.controls.getControlCatalog(
      _agentId,
      accountId: _accountId,
      workspaceId: _selectedWorkspaceId,
      workspaceRoot: _root,
      forceRefresh: retry,
    );
    if (!mounted || generation != _generation) return;
    setState(() {
      _catalog = cat;
      _catalogFailed = cat == null;
    });
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _promptCtrl.dispose();
    _workspaceCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_creating) return;
    final prompt = _promptCtrl.text.trim();
    if (_agentId.isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '没有可用的 Agent');
      return;
    }
    if (prompt.isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '请输入首条指令');
      return;
    }

    setState(() {
      _creating = true;
      _error = null;
    });
    final nav = Navigator.of(context);
    try {
      final config = SessionConfig(
        model: _selectedModel,
        settings: _selectedSettings.values,
      );
      final target = NewSessionTarget(
        agentId: _agentId,
        accountId: _accountId,
        workspaceId: _selectedWorkspaceId.isEmpty ? null : _selectedWorkspaceId,
        workspaceRoot: _root.isEmpty ? null : _root,
        initialConfig: _selectedModel != null || _selectedSettings.isNotEmpty
            ? config
            : null,
      );
      // Compare the actual protobuf payload to keep retries idempotent even after editing back.
      if (_pendingTarget != target || _pendingPrompt != prompt) {
        _pendingTarget = target.deepCopy();
        _pendingPrompt = prompt;
        _pendingCmdId = const Uuid().v4();
      }
      final resp = await widget.scope.commands.createSessionAndSubmit(
        target: target,
        cmdId: _pendingCmdId,
        text: prompt,
      );
      if (!mounted) return;
      final createdId = resp.sessionId.trim();
      if (createdId.isEmpty) {
        throw StateError('创建失败：网关未返回会话 ID');
      }
      nav.pop(createdId);
    } catch (e) {
      if (mounted) {
        setState(() {
          _creating = false;
          _error = switch (e) {
            ConduitRpcException() => e.message,
            StateError() => e.message,
            _ => '创建会话失败，请重试',
          };
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final agents = _creatableAgents;
    final accounts = widget.scope.accounts.accountsForAgent(_agentId);
    final workspaces = _workspaces;

    final p = context.palette;
    return Padding(
      padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
      child: ConduitSheetFrame(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 10),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Flexible(
                child: SingleChildScrollView(
                  child: AbsorbPointer(
                    absorbing: _creating,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        const Text(
                          '新建会话',
                          style: TextStyle(
                            fontSize: 17,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const SizedBox(height: 12),
                        if (agents.isNotEmpty) ...[
                          ConduitSegmentedControl<String>(
                            options: {
                              for (final a in agents)
                                a.agentId: agentDisplayName(
                                  a.agentId,
                                  agents: agents,
                                ),
                            },
                            value: _agentId,
                            scroll: agents.length > 3,
                            onChanged: (id) {
                              if (id != _agentId) {
                                _changeTarget(() {
                                  _agentId = id;
                                  _syncDefaultAccount();
                                  _selectedWorkspaceId = '';
                                  _workspaceCtrl.clear();
                                });
                              }
                            },
                          ),
                          const SizedBox(height: 10),
                        ],
                        if (isMultiSlotAgent(_agentId, accounts)) ...[
                          Text(
                            '算力账号',
                            style: TextStyle(
                              fontSize: 12,
                              color: p.textSecondary,
                            ),
                          ),
                          const SizedBox(height: 6),
                          SingleChildScrollView(
                            scrollDirection: Axis.horizontal,
                            child: Row(
                              children: [
                                for (final a in accounts)
                                  Padding(
                                    padding: const EdgeInsets.only(right: 6),
                                    child: ChoiceChip(
                                      showCheckmark: false,
                                      label: Column(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          Text(
                                            accountEffectiveTitle(
                                              a,
                                              sameAgentCount: accounts.length,
                                            ),
                                          ),
                                          AccountHealth(a),
                                        ],
                                      ),
                                      selected: a.accountId == _accountId,
                                      onSelected: !isAccountSwitchEligible(a)
                                          ? null
                                          : (_) {
                                              if (a.accountId != _accountId) {
                                                _changeTarget(
                                                  () =>
                                                      _accountId = a.accountId,
                                                );
                                              }
                                            },
                                    ),
                                  ),
                              ],
                            ),
                          ),
                          const SizedBox(height: 10),
                        ],
                        if (workspaces.isNotEmpty) ...[
                          Text(
                            '快捷项目目录',
                            style: TextStyle(
                              fontSize: 12,
                              color: context.palette.textSecondary,
                            ),
                          ),
                          const SizedBox(height: 6),
                          SizedBox(
                            height: 52,
                            child: ListView.separated(
                              scrollDirection: Axis.horizontal,
                              itemCount: workspaces.length,
                              separatorBuilder: (_, _) =>
                                  const SizedBox(width: 6),
                              itemBuilder: (_, idx) {
                                final ws = workspaces[idx];
                                final sel =
                                    _selectedWorkspaceId == ws.workspaceId;
                                return Center(
                                  child: InkWell(
                                    borderRadius: BorderRadius.circular(24),
                                    onTap: () => _changeTarget(() {
                                      _selectedWorkspaceId = sel
                                          ? ''
                                          : ws.workspaceId;
                                      _workspaceCtrl.clear();
                                    }),
                                    child: AnimatedContainer(
                                      duration: const Duration(
                                        milliseconds: 160,
                                      ),
                                      decoration: BoxDecoration(
                                        borderRadius: BorderRadius.circular(24),
                                        color: sel
                                            ? p.accentSoft
                                            : p.surfaceElevated,
                                        border: Border.all(
                                          color: sel ? p.accent : p.border,
                                        ),
                                      ),
                                      padding: const EdgeInsets.symmetric(
                                        horizontal: 12,
                                        vertical: 7,
                                      ),
                                      child: Text(
                                        ws.displayName,
                                        maxLines: 1,
                                        style: TextStyle(
                                          fontSize: 12,
                                          color: sel
                                              ? p.accent
                                              : p.textSecondary,
                                        ),
                                      ),
                                    ),
                                  ),
                                );
                              },
                            ),
                          ),
                          const SizedBox(height: 8),
                        ],
                        TextField(
                          key: const Key('create_workspace_path'),
                          controller: _workspaceCtrl,
                          onChanged: (_) => _changeTarget(
                            () => _selectedWorkspaceId = '',
                            typing: true,
                          ),
                          decoration: const InputDecoration(
                            labelText: '工作目录路径（可选）',
                            prefixIcon: Icon(Icons.folder_outlined, size: 18),
                          ),
                        ),
                        const SizedBox(height: 10),
                        TextField(
                          key: const Key('create_session_prompt_field'),
                          controller: _promptCtrl,
                          onChanged: (_) {
                            if (_error != null) setState(() => _error = null);
                          },
                          maxLines: 4,
                          minLines: 2,
                          decoration: const InputDecoration(
                            labelText: '首条任务指令',
                            hintText: '描述你想让 Agent 完成的工作...',
                          ),
                        ),
                        if (_catalogFailed)
                          TextButton(
                            onPressed: () => _loadCatalog(retry: true),
                            child: const Text('模型选项加载失败，重试'),
                          ),
                        if (_catalog != null)
                          ComposerControlBar(
                            catalog: _catalog,
                            isCreateMode: true,
                            activeModel: _selectedModel,
                            activeSettings: _selectedSettings.values.toList(),
                            onModelSelected: (sel) async {
                              setState(() => _selectedModel = sel);
                            },
                            onSettingSelected:
                                (val, {required confirmed}) async {
                                  setState(
                                    () => _selectedSettings[val.key] = val,
                                  );
                                },
                          ),
                      ],
                    ),
                  ),
                ),
              ),
              if (_error != null)
                ConstrainedBox(
                  constraints: const BoxConstraints(maxHeight: 56),
                  child: SingleChildScrollView(
                    child: Text(
                      _error!,
                      style: TextStyle(fontSize: 12, color: p.rose),
                    ),
                  ),
                ),
              const SizedBox(height: 8),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  key: const Key('create_session_submit_button'),
                  style: FilledButton.styleFrom(
                    minimumSize: const Size(48, 48),
                    backgroundColor: p.ctaFill,
                    foregroundColor: p.ctaForeground,
                  ),
                  onPressed:
                      _creating ||
                          _agentId.isEmpty ||
                          (accounts.isNotEmpty &&
                              !accounts.any(
                                (a) =>
                                    a.accountId == _accountId &&
                                    isAccountSwitchEligible(a),
                              ))
                      ? null
                      : _submit,
                  child: _creating
                      ? SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: context.palette.ctaForeground,
                          ),
                        )
                      : const Text('创建并开始'),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
