import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/conduit_scope.dart';
import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

/// Capability-driven Add Account wizard supporting OAuth Device-Code profiles
/// and API Key / Custom Base URL profiles with zero vendor hardcoding.
Future<void> showAddAccountSheet({
  required BuildContext context,
  required ConduitAppScope scope,
  String? initialAgentId,
}) async {
  final eligibleAgents = scope.agents.allAgents.where((a) {
    final c = a.defaultCapabilities;
    return c.oauthHomeProfile || c.apiKeyProfile || c.deviceCodeLogin;
  }).toList();

  if (eligibleAgents.isEmpty) {
    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      '当前已连接的 Agent 均为桌面端全局托管模式，无需手动添加账号',
    );
    return;
  }

  final result =
      await showModalBottomSheet<({AccountRow account, bool startDeviceLogin})>(
    context: context,
    isScrollControlled: true,
    backgroundColor: ConduitColors.surface,
    barrierColor: Colors.black.withValues(alpha: 0.65),
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      side: BorderSide(color: ConduitColors.borderStrong),
    ),
    builder: (ctx) => _AddAccountSheetBody(
      scope: scope,
      agents: eligibleAgents,
      initialAgentId: initialAgentId,
    ),
  );
  if (result == null || !context.mounted) return;
  if (result.startDeviceLogin) {
    await showDeviceCodeLoginDialog(
      context: context,
      scope: scope,
      account: result.account,
    );
  } else {
    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      '已添加账号「${result.account.label}」',
    );
  }
}

class _AddAccountSheetBody extends StatefulWidget {
  const _AddAccountSheetBody({
    required this.scope,
    required this.agents,
    this.initialAgentId,
  });

  final ConduitAppScope scope;
  final List<AgentRow> agents;
  final String? initialAgentId;

  @override
  State<_AddAccountSheetBody> createState() => _AddAccountSheetBodyState();
}

class _AddAccountSheetBodyState extends State<_AddAccountSheetBody> {
  late String _agentId;
  AccountKind _kind = AccountKind.ACCOUNT_KIND_OAUTH_HOME;
  final _labelCtrl = TextEditingController();
  final _apiKeyCtrl = TextEditingController();
  final _baseUrlCtrl = TextEditingController();
  bool _setAsDefault = false;
  bool _submitting = false;

  AgentRow get _selectedAgent => widget.agents.firstWhere(
        (a) => a.agentId == _agentId,
        orElse: () => widget.agents.first,
      );

  @override
  void initState() {
    super.initState();
    _agentId = widget.initialAgentId != null &&
            widget.agents.any((a) => a.agentId == widget.initialAgentId)
        ? widget.initialAgentId!
        : widget.agents.first.agentId;
    _syncDefaultKind();
  }

  void _syncDefaultKind() {
    final caps = _selectedAgent.defaultCapabilities;
    if (caps.oauthHomeProfile || caps.deviceCodeLogin) {
      _kind = AccountKind.ACCOUNT_KIND_OAUTH_HOME;
    } else if (caps.apiKeyProfile) {
      _kind = AccountKind.ACCOUNT_KIND_API_KEY;
    }
  }

  @override
  void dispose() {
    _labelCtrl.dispose();
    _apiKeyCtrl.dispose();
    _baseUrlCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final label = _labelCtrl.text.trim();
    if (label.isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '请输入账号备注名');
      return;
    }
    if (_kind == AccountKind.ACCOUNT_KIND_API_KEY &&
        _apiKeyCtrl.text.trim().isEmpty) {
      showConduitSnackBar(ScaffoldMessenger.of(context), '请输入 API Key');
      return;
    }

    setState(() => _submitting = true);
    final messenger = ScaffoldMessenger.of(context);
    final nav = Navigator.of(context);
    try {
      final account = await widget.scope.commands.addAccount(
        agentId: _agentId,
        label: label,
        kind: _kind,
        apiKey: _kind == AccountKind.ACCOUNT_KIND_API_KEY
            ? _apiKeyCtrl.text.trim()
            : '',
        baseUrl: _kind == AccountKind.ACCOUNT_KIND_API_KEY
            ? _baseUrlCtrl.text.trim()
            : '',
        setAsDefault: _setAsDefault,
      );
      if (!mounted) return;
      final startDeviceLogin = _kind == AccountKind.ACCOUNT_KIND_OAUTH_HOME &&
          _selectedAgent.defaultCapabilities.deviceCodeLogin;
      nav.pop((account: account, startDeviceLogin: startDeviceLogin));
    } catch (e) {
      if (mounted) {
        setState(() => _submitting = false);
        showConduitSnackBar(messenger, '添加失败: $e');
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final caps = _selectedAgent.defaultCapabilities;
    final supportsOAuth = caps.oauthHomeProfile || caps.deviceCodeLogin;
    final supportsApiKey = caps.apiKeyProfile;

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
                '添加算力账号',
                style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 12),
              if (widget.agents.length > 1) ...[
                const Text(
                  '所属 Agent',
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
                    for (final a in widget.agents)
                      ChoiceChip(
                        label: Text(
                          a.displayName.isNotEmpty ? a.displayName : a.agentId,
                        ),
                        selected: _agentId == a.agentId,
                        onSelected: (_) => setState(() {
                          _agentId = a.agentId;
                          _syncDefaultKind();
                        }),
                      ),
                  ],
                ),
                const SizedBox(height: 12),
              ],
              if (supportsOAuth && supportsApiKey) ...[
                const Text(
                  '登录方式',
                  style: TextStyle(
                    fontSize: 12,
                    color: ConduitColors.textSecondary,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 8,
                  children: [
                    ChoiceChip(
                      key: const Key('add_account_kind_oauth'),
                      label: const Text('OAuth 设备码登录'),
                      selected: _kind == AccountKind.ACCOUNT_KIND_OAUTH_HOME,
                      onSelected: (_) => setState(
                        () => _kind = AccountKind.ACCOUNT_KIND_OAUTH_HOME,
                      ),
                    ),
                    ChoiceChip(
                      key: const Key('add_account_kind_apikey'),
                      label: const Text('API Key / 中转站'),
                      selected: _kind == AccountKind.ACCOUNT_KIND_API_KEY,
                      onSelected: (_) => setState(
                        () => _kind = AccountKind.ACCOUNT_KIND_API_KEY,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
              ],
              TextField(
                key: const Key('add_account_label_field'),
                controller: _labelCtrl,
                decoration: const InputDecoration(
                  labelText: '账号备注名（如：主力号 / 备用号 / 中转站）',
                ),
              ),
              if (_kind == AccountKind.ACCOUNT_KIND_API_KEY) ...[
                const SizedBox(height: 10),
                TextField(
                  key: const Key('add_account_apikey_field'),
                  controller: _apiKeyCtrl,
                  obscureText: true,
                  decoration: const InputDecoration(
                    labelText: 'API Key（网关本地加密保存）',
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  key: const Key('add_account_baseurl_field'),
                  controller: _baseUrlCtrl,
                  decoration: const InputDecoration(
                    labelText: '自定义 Base URL（可选，留空走官方端点）',
                  ),
                ),
              ],
              const SizedBox(height: 6),
              SwitchListTile.adaptive(
                contentPadding: EdgeInsets.zero,
                title: const Text(
                  '设为新建会话默认账号',
                  style: TextStyle(fontSize: 13.5),
                ),
                value: _setAsDefault,
                onChanged: (v) => setState(() => _setAsDefault = v),
              ),
              const SizedBox(height: 10),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  key: const Key('add_account_submit_button'),
                  onPressed: _submitting ? null : _submit,
                  child: _submitting
                      ? const SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: Colors.white,
                          ),
                        )
                      : Text(
                          _kind == AccountKind.ACCOUNT_KIND_OAUTH_HOME
                              ? '创建并获取设备码'
                              : '保存并启用',
                        ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Interactive Device-Code login dialog that requests `StartAccountLogin`,
/// displays `userCode` with one-tap copy & open browser, and listens to
/// `AccountsMirror` for real-time completion.
Future<void> showDeviceCodeLoginDialog({
  required BuildContext context,
  required ConduitAppScope scope,
  required AccountRow account,
}) async {
  await showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (ctx) => _DeviceCodeLoginDialog(scope: scope, account: account),
  );
}

class _DeviceCodeLoginDialog extends StatefulWidget {
  const _DeviceCodeLoginDialog({
    required this.scope,
    required this.account,
  });

  final ConduitAppScope scope;
  final AccountRow account;

  @override
  State<_DeviceCodeLoginDialog> createState() => _DeviceCodeLoginDialogState();
}

class _DeviceCodeLoginDialogState extends State<_DeviceCodeLoginDialog> {
  AccountLoginChallenge? _challenge;
  String? _error;
  bool _loading = true;
  bool _closedOnSuccess = false;

  @override
  void initState() {
    super.initState();
    widget.scope.accounts.addListener(_onAccountsChanged);
    _start();
  }

  @override
  void dispose() {
    widget.scope.accounts.removeListener(_onAccountsChanged);
    super.dispose();
  }

  Future<void> _start() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final ch = await widget.scope.commands.startAccountLogin(
        accountId: widget.account.accountId,
        method: AccountLoginMethod.ACCOUNT_LOGIN_METHOD_CHATGPT_DEVICE_CODE,
      );
      if (!mounted) return;
      setState(() {
        _challenge = ch;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  void _onAccountsChanged() {
    if (!mounted || _closedOnSuccess) return;
    final liveCh =
        widget.scope.accounts.loginChallengeForAccount(widget.account.accountId);
    final liveAcc = widget.scope.accounts.accountById(widget.account.accountId);
    if (liveCh != null &&
        liveCh.status == AccountLoginStatus.ACCOUNT_LOGIN_STATUS_COMPLETED) {
      _completeAndClose();
      return;
    }
    if (liveAcc != null &&
        liveAcc.state == AccountState.ACCOUNT_STATE_READY &&
        _challenge != null) {
      _completeAndClose();
      return;
    }
    if (liveCh != null) {
      setState(() => _challenge = liveCh);
    }
  }

  void _completeAndClose() {
    _closedOnSuccess = true;
    showConduitSnackBar(
      ScaffoldMessenger.of(context),
      '账号「${widget.account.label}」登录成功',
    );
    Navigator.of(context).pop();
  }

  Future<void> _copyAndOpen(AccountLoginChallenge ch) async {
    final payload = ch.userCode.isNotEmpty
        ? ch.userCode
        : ch.verificationUrl;
    if (payload.isNotEmpty) {
      await Clipboard.setData(ClipboardData(text: payload));
    }
    if (mounted) {
      final urlHint = ch.verificationUrl.isNotEmpty
          ? '\n授权地址：${ch.verificationUrl}'
          : '';
      showConduitSnackBar(
        ScaffoldMessenger.of(context),
        '已复制验证码 ${ch.userCode}，请在浏览器完成授权$urlHint',
      );
    }
  }

  Future<void> _cancel() async {
    final ch = _challenge;
    if (ch != null && ch.loginId.isNotEmpty) {
      try {
        await widget.scope.commands.cancelAccountLogin(
          accountId: widget.account.accountId,
          loginId: ch.loginId,
        );
      } catch (_) {}
    }
    if (mounted) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final ch = _challenge;
    return AlertDialog(
      backgroundColor: ConduitColors.surface,
      title: Text(
        '设备码登录 · ${widget.account.label}',
        style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
      ),
      content: _loading
          ? const SizedBox(
              height: 80,
              child: Center(
                child: CircularProgressIndicator(color: ConduitColors.cyan),
              ),
            )
          : _error != null
              ? Text(
                  _error!,
                  style: const TextStyle(
                    fontSize: 13,
                    color: ConduitColors.rose,
                  ),
                )
              : Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    const Text(
                      '在浏览器打开授权页并输入下方一次性验证码，授权完成后将自动生效：',
                      style: TextStyle(
                        fontSize: 12.5,
                        color: ConduitColors.textSecondary,
                      ),
                    ),
                    const SizedBox(height: 14),
                    Container(
                      width: double.infinity,
                      padding: const EdgeInsets.symmetric(
                        vertical: 14,
                        horizontal: 12,
                      ),
                      decoration: BoxDecoration(
                        color: ConduitColors.surfaceElevated,
                        borderRadius: BorderRadius.circular(12),
                        border: Border.all(
                          color: ConduitColors.cyan.withValues(alpha: 0.45),
                        ),
                      ),
                      child: SelectableText(
                        ch?.userCode.isNotEmpty == true ? ch!.userCode : '----',
                        textAlign: TextAlign.center,
                        style: ConduitTheme.monoStyle.copyWith(
                          fontSize: 24,
                          fontWeight: FontWeight.w800,
                          letterSpacing: 3,
                          color: ConduitColors.cyan,
                        ),
                      ),
                    ),
                    if (ch?.message.isNotEmpty == true) ...[
                      const SizedBox(height: 8),
                      Text(
                        ch!.message,
                        style: const TextStyle(
                          fontSize: 11.5,
                          color: ConduitColors.textMuted,
                        ),
                      ),
                    ],
                    const SizedBox(height: 14),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton.icon(
                        key: const Key('device_code_copy_open_button'),
                        onPressed: ch == null ? null : () => _copyAndOpen(ch),
                        icon: const Icon(Icons.open_in_new_rounded, size: 16),
                        label: const Text('复制验证码并打开授权页'),
                        style: FilledButton.styleFrom(
                          backgroundColor: ConduitColors.cyan,
                          foregroundColor: Colors.black,
                        ),
                      ),
                    ),
                  ],
                ),
      actions: [
        TextButton(
          onPressed: _cancel,
          child: const Text('取消'),
        ),
      ],
    );
  }
}
