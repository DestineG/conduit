import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../core/state/conduit_scope.dart';
import '../../gen/proto/conduit/v2/control.pb.dart';
import '../../gen/proto/conduit/v2/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';
import '../controls/control_bar.dart';

/// Bottom sheet for spawning a new managed session with agent selection,
/// workspace root, initial prompt, and schema-driven model/permission controls.
class CreateSessionSheet extends StatefulWidget {
  const CreateSessionSheet({super.key, required this.scope});

  final ConduitAppScope scope;

  @override
  State<CreateSessionSheet> createState() => _CreateSessionSheetState();
}

class _CreateSessionSheetState extends State<CreateSessionSheet> {
  final TextEditingController _workspaceController = TextEditingController();
  final TextEditingController _titleController = TextEditingController();
  final TextEditingController _promptController = TextEditingController();

  String _selectedAgentId = '';
  ModelSelection? _selectedModel;
  final List<SettingValue> _selectedSettings = [];
  bool _creating = false;

  @override
  void initState() {
    super.initState();
    final agents = _creatableAgents();
    if (agents.isNotEmpty) {
      _selectedAgentId = agents.first.agentId;
      unawaited(_fetchCatalog());
    }
  }

  @override
  void dispose() {
    _workspaceController.dispose();
    _titleController.dispose();
    _promptController.dispose();
    super.dispose();
  }

  List<AgentInfo> _creatableAgents() {
    final all = widget.scope.connection.hostInfo?.agents ?? const <AgentInfo>[];
    final available = all
        .where((a) => a.available && a.defaultCapabilities.createSession)
        .toList();
    return available.isNotEmpty ? available : all.where((a) => a.available).toList();
  }

  Future<ControlCatalog?> _fetchCatalog({bool forceRefresh = false}) async {
    if (_selectedAgentId.isEmpty) return null;
    return widget.scope.controls.getControlCatalog(
      _selectedAgentId,
      workspaceRoot: _workspaceController.text.trim(),
      forceRefresh: forceRefresh,
    );
  }

  Future<void> _submit() async {
    if (_creating || _selectedAgentId.isEmpty) return;
    setState(() => _creating = true);
    final messenger = ScaffoldMessenger.of(context);
    try {
      final created = await widget.scope.sessions.createSession(
        agentId: _selectedAgentId,
        workspaceRoot: _workspaceController.text.trim(),
        title: _titleController.text.trim(),
        initialPrompt: _promptController.text.trim(),
        modelOverride: _selectedModel,
        settingOverrides:
            _selectedSettings.isNotEmpty ? _selectedSettings : null,
      );
      if (mounted) Navigator.of(context).pop(created);
    } catch (e) {
      if (mounted) {
        showConduitSnackBar(
          messenger,
          '创建会话失败: ${e.toString().replaceFirst('Bad state: ', '')}',
        );
      }
    } finally {
      if (mounted) setState(() => _creating = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final agents = _creatableAgents();
    return ListenableBuilder(
      listenable: widget.scope.controls,
      builder: (context, _) {
        final catalog = _selectedAgentId.isNotEmpty
            ? widget.scope.controls.cachedControlCatalog(
                _selectedAgentId,
                workspaceRoot: _workspaceController.text.trim(),
              )
            : null;
        return Padding(
          padding: EdgeInsets.fromLTRB(
            16,
            14,
            16,
            MediaQuery.of(context).viewInsets.bottom + 16,
          ),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    const Text(
                      '新建会话',
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    const Spacer(),
                    IconButton(
                      onPressed: () => Navigator.of(context).pop(),
                      icon: const Icon(Icons.close_rounded, size: 20),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                if (agents.isEmpty)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 16),
                    child: Text(
                      '当前主机没有可用的 Agent，请先确认已连接电脑。',
                      style: TextStyle(
                        color: ConduitColors.textSecondary,
                        fontSize: 13,
                      ),
                    ),
                  )
                else ...[
                  Wrap(
                    spacing: 8,
                    runSpacing: 6,
                    children: [
                      for (final a in agents)
                        ChoiceChip(
                          label: Text(
                            a.displayName.isNotEmpty
                                ? a.displayName
                                : a.agentId,
                          ),
                          selected: _selectedAgentId == a.agentId,
                          onSelected: (_) {
                            setState(() {
                              _selectedAgentId = a.agentId;
                              _selectedModel = null;
                              _selectedSettings.clear();
                            });
                            unawaited(_fetchCatalog());
                          },
                        ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _workspaceController,
                    decoration: const InputDecoration(
                      labelText: '工作区目录（可选）',
                      hintText: '例如 D:\\Projects\\my-app',
                      isDense: true,
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _titleController,
                    decoration: const InputDecoration(
                      labelText: '会话标题（可选）',
                      isDense: true,
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _promptController,
                    minLines: 2,
                    maxLines: 4,
                    decoration: const InputDecoration(
                      labelText: '初始指令（可选）',
                      hintText: '直接输入要让 Agent 执行的任务...',
                      isDense: true,
                    ),
                  ),
                  const SizedBox(height: 8),
                  ComposerControlBar(
                    catalog: catalog,
                    isCreateMode: true,
                    activeModel: _selectedModel,
                    activeSettings: _selectedSettings,
                    onModelSelected: (sel) async {
                      setState(() => _selectedModel = sel);
                    },
                    onSettingSelected: (val, {required confirmed}) async {
                      setState(() {
                        _selectedSettings.removeWhere((e) => e.key == val.key);
                        _selectedSettings.add(val);
                      });
                    },
                    onRefreshCatalog: () => _fetchCatalog(forceRefresh: true),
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
                                color: Colors.black,
                              ),
                            )
                          : const Text('创建并进入'),
                    ),
                  ),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}
