import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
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
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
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

  @override
  void initState() {
    super.initState();
    final agents = widget.scope.agents.availableAgents
        .where((a) => a.defaultCapabilities.createSession)
        .toList();
    if (agents.isNotEmpty) {
      _agentId = agents.first.agentId;
      _syncDefaultAccount();
      _loadCatalog();
    }
  }

  void _syncDefaultAccount() {
    final def = widget.scope.accounts.defaultAccountForAgent(_agentId);
    _accountId = def?.accountId ?? '';
  }

  Future<void> _loadCatalog() async {
    if (_agentId.isEmpty) return;
    final cat = await widget.scope.controls.getControlCatalog(
      _agentId,
      accountId: _accountId,
      workspaceId: _selectedWorkspaceId,
      workspaceRoot: _workspaceCtrl.text.trim(),
    );
    if (!mounted) return;
    setState(() => _catalog = cat);
  }

  @override
  void dispose() {
    _promptCtrl.dispose();
    _workspaceCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final prompt = _promptCtrl.text.trim();
    if (_agentId.isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '没有可用的 Agent');
      return;
    }
    if (prompt.isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '请输入首条指令');
      return;
    }

    setState(() => _creating = true);
    final messenger = ScaffoldMessenger.of(context);
    final nav = Navigator.of(context);
    try {
      final config = SessionConfig(
        model: _selectedModel,
        settings: _selectedSettings.values,
      );
      final resp = await widget.scope.commands.createSessionAndSubmit(
        target: NewSessionTarget(
          agentId: _agentId,
          accountId: _accountId,
          workspaceId: _selectedWorkspaceId,
          workspaceRoot: _workspaceCtrl.text.trim(),
          initialConfig: (_selectedModel != null || _selectedSettings.isNotEmpty)
              ? config
              : null,
        ),
        text: prompt,
      );
      if (!mounted) return;
      nav.pop(resp.sessionId);
    } catch (e) {
      if (mounted) {
        setState(() => _creating = false);
        showConduitSnackBar(messenger, '创建会话失败: $e');
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final agents = widget.scope.agents.availableAgents
        .where((a) => a.defaultCapabilities.createSession)
        .toList();
    final accounts = widget.scope.accounts.accountsForAgent(_agentId);
    final workspaces = widget.scope.directory.allWorkspaces;

    return SafeArea(
      top: false,
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          16,
          12,
          16,
          MediaQuery.of(context).viewInsets.bottom + 16,
        ),
        child: SingleChildScrollView(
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
                    color: ConduitColors.borderStrong,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              const Text(
                '新建会话',
                style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 12),
              if (agents.isNotEmpty) ...[
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  children: [
                    for (final a in agents)
                      ChoiceChip(
                        label: Text(
                          a.displayName.isNotEmpty ? a.displayName : a.agentId,
                        ),
                        selected: _agentId == a.agentId,
                        onSelected: (_) {
                          setState(() {
                            _agentId = a.agentId;
                            _selectedModel = null;
                            _selectedSettings.clear();
                            _syncDefaultAccount();
                          });
                          _loadCatalog();
                        },
                      ),
                  ],
                ),
                const SizedBox(height: 10),
              ],
              if (accounts.length > 1) ...[
                const Text(
                  '算力账号',
                  style: TextStyle(
                    fontSize: 12,
                    color: ConduitColors.textSecondary,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  children: [
                    for (final acc in accounts)
                      ChoiceChip(
                        label: Text(
                          acc.label.isNotEmpty ? acc.label : acc.accountId,
                        ),
                        selected: _accountId == acc.accountId,
                        onSelected: (_) {
                          setState(() => _accountId = acc.accountId);
                          _loadCatalog();
                        },
                      ),
                  ],
                ),
                const SizedBox(height: 10),
              ],
              if (workspaces.isNotEmpty) ...[
                const Text(
                  '快捷项目目录',
                  style: TextStyle(
                    fontSize: 12,
                    color: ConduitColors.textSecondary,
                  ),
                ),
                const SizedBox(height: 6),
                SizedBox(
                  height: 34,
                  child: ListView.separated(
                    scrollDirection: Axis.horizontal,
                    itemCount: workspaces.length,
                    separatorBuilder: (_, _) => const SizedBox(width: 6),
                    itemBuilder: (_, idx) {
                      final ws = workspaces[idx];
                      final sel = _selectedWorkspaceId == ws.workspaceId;
                      return ChoiceChip(
                        label: Text(
                          ws.displayName,
                          style: const TextStyle(fontSize: 12),
                        ),
                        selected: sel,
                        onSelected: (_) {
                          setState(() {
                            if (sel) {
                              _selectedWorkspaceId = '';
                            } else {
                              _selectedWorkspaceId = ws.workspaceId;
                              _workspaceCtrl.text = ws.rootDisplay;
                            }
                          });
                          _loadCatalog();
                        },
                      );
                    },
                  ),
                ),
                const SizedBox(height: 8),
              ],
              TextField(
                controller: _workspaceCtrl,
                decoration: const InputDecoration(
                  labelText: '工作目录路径（可选，留空为独立对话）',
                  prefixIcon: Icon(Icons.folder_outlined, size: 18),
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                key: const Key('create_session_prompt_field'),
                controller: _promptCtrl,
                maxLines: 4,
                minLines: 2,
                decoration: const InputDecoration(
                  labelText: '首条任务指令',
                  hintText: '描述你想让 Agent 完成的工作...',
                ),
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
                  onSettingSelected: (val, {required confirmed}) async {
                    setState(() => _selectedSettings[val.key] = val);
                  },
                ),
              const SizedBox(height: 14),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  key: const Key('create_session_submit_button'),
                  onPressed: _creating ? null : _submit,
                  child: _creating
                      ? const SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: Colors.white,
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
