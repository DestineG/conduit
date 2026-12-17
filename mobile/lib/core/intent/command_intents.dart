import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v3/account.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../link/conduit_connection.dart';
import '../link/rpc_exception.dart';
import '../mirror/accounts_and_agents_mirror.dart';
import '../mirror/directory_mirror.dart';
import '../mirror/session_mirror.dart';
import 'composer_local.dart';
import 'intent_ledger.dart';

/// Stateless L3 write-intent dispatcher wrapping all Conduit v3 `Command` RPCs.
/// Never mutates L2 mirrors optimistically — only applies authoritative RPC
/// responses or overlays pending submits onto [IntentLedger].
class CommandIntents {
  CommandIntents({
    required ConduitConnection? Function() connectionGetter,
    required Int64 Function() hostRevGetter,
    required this.directory,
    required this.accounts,
    required this.agents,
    required this.sessions,
    required this.intents,
    required this.composer,
  })  : _getConn = connectionGetter,
        _getHostRev = hostRevGetter;

  static const _uuid = Uuid();

  final ConduitConnection? Function() _getConn;
  final Int64 Function() _getHostRev;
  final DirectoryMirror directory;
  final AccountsMirror accounts;
  final AgentsMirror agents;
  final SessionMirrorHub sessions;
  final IntentLedger intents;
  final ComposerLocal composer;

  ConduitConnection _requireConn() {
    final conn = _getConn();
    if (conn == null || !conn.isConnected) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_INTERNAL,
        message: '尚未连接到主机',
        retryable: true,
      );
    }
    return conn;
  }

  /// Submits user input (AUTO / ENQUEUE / STEER / INTERRUPT_AND_SEND) to an
  /// existing session, overlaying a ghost bubble in [IntentLedger] until
  /// reconciled by the gateway.
  Future<SubmitInputResponse> submitToSession({
    required String sessionId,
    required String text,
    required List<AttachmentRef> attachments,
    Map<String, File> localPreviewFiles = const {},
    SubmitInputMode mode = SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
    Int64? baseDraftRev,
    bool clearDraft = true,
    String? cmdId,
  }) async {
    final conn = _requireConn();
    final effectiveCmdId =
        (cmdId != null && cmdId.isNotEmpty) ? cmdId : _uuid.v4();
    intents.addInFlight(
      PendingSubmitIntent(
        cmdId: effectiveCmdId,
        sessionId: sessionId,
        text: text,
        mode: mode,
        createdAtMs: DateTime.now().millisecondsSinceEpoch,
        attachments: attachments,
        localPreviewFiles: localPreviewFiles,
      ),
    );
    try {
      final res = await conn.sendCommandOrThrow(
        Command(
          cmdId: effectiveCmdId,
          submitInput: SubmitInputRequest(
            sessionId: sessionId,
            text: text,
            blobIds: attachments.map((a) => a.blobId).where((id) => id.isNotEmpty),
            mode: mode,
            baseDraftRev: baseDraftRev ?? Int64.ZERO,
            clearDraft: clearDraft,
          ),
        ),
        fallbackError: '发送失败',
      );
      final resp = res.submitInput;
      if (resp.hasQueue()) {
        sessions.existingFor(sessionId)?.applyQueueState(resp.queue);
      }
      if (resp.hasDraft()) {
        // A revision conflict may return the text we just sent.
        composer.reconcileSubmittedDraft(
          sessionId, resp.draft, submittedText: text,
        );
      }
      intents.markApplied(
        effectiveCmdId,
        appliedRev: resp.appliedRev,
        disposition: resp.disposition,
        turnId: resp.turnId,
        currentHostRev: _getHostRev(),
      );
      return resp;
    } catch (e) {
      intents.markFailed(effectiveCmdId, e.toString());
      rethrow;
    }
  }

  /// Atomically creates a new session and sends its initial prompt.
  Future<SubmitInputResponse> createSessionAndSubmit({
    required NewSessionTarget target,
    String? cmdId,
    required String text,
    List<String> blobIds = const [],
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        cmdId: cmdId == null || cmdId.isEmpty ? _uuid.v4() : cmdId,
        submitInput: SubmitInputRequest(
          newSession: target,
          text: text,
          blobIds: blobIds,
          mode: SubmitInputMode.SUBMIT_INPUT_MODE_AUTO,
        ),
      ),
      fallbackError: '创建会话失败',
    );
    return res.submitInput;
  }

  // ---- Queue management intents ----

  Future<QueueState> editQueueItem({
    required String sessionId,
    required String itemId,
    required Int64 expectedQueueVersion,
    required String text,
    List<String> attachmentBlobIds = const [],
    QueueConfigMode configMode = QueueConfigMode.QUEUE_CONFIG_MODE_INHERIT,
    SessionConfig? configSnapshot,
    String pinnedAccountId = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        editQueueItem: EditQueueItemRequest(
          sessionId: sessionId,
          itemId: itemId,
          expectedQueueVersion: expectedQueueVersion,
          text: text,
          attachmentBlobIds: attachmentBlobIds,
          configMode: configMode,
          configSnapshot: configSnapshot,
          pinnedAccountId: pinnedAccountId,
        ),
      ),
      fallbackError: '更新队列项失败',
    );
    final q = res.editQueueItem.queue;
    sessions.existingFor(sessionId)?.applyQueueState(q);
    return q;
  }

  Future<QueueState> moveQueueItem({
    required String sessionId,
    required String itemId,
    required int targetIndex,
    required Int64 expectedQueueVersion,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        moveQueueItem: MoveQueueItemRequest(
          sessionId: sessionId,
          itemId: itemId,
          targetIndex: targetIndex,
          expectedQueueVersion: expectedQueueVersion,
        ),
      ),
      fallbackError: '调整队列顺序失败',
    );
    final q = res.moveQueueItem.queue;
    sessions.existingFor(sessionId)?.applyQueueState(q);
    return q;
  }

  Future<QueueState> removeQueueItem({
    required String sessionId,
    required String itemId,
    required Int64 expectedQueueVersion,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        removeQueueItem: RemoveQueueItemRequest(
          sessionId: sessionId,
          itemId: itemId,
          expectedQueueVersion: expectedQueueVersion,
        ),
      ),
      fallbackError: '移除队列项失败',
    );
    final q = res.removeQueueItem.queue;
    sessions.existingFor(sessionId)?.applyQueueState(q);
    return q;
  }

  Future<PullQueueItemToDraftResponse> pullQueueItemToDraft({
    required String sessionId,
    required String itemId,
  }) async {
    final conn = _requireConn();
    await composer.flushDraft(sessionId);
    if (composer.isDirtyFor(sessionId)) {
      throw const ConduitRpcException(
        code: ErrorCode.ERROR_CODE_CONFLICT,
        message: '草稿尚未同步，请稍后重试',
        retryable: true,
      );
    }
    final editGen = composer.editGenFor(sessionId);
    final res = await conn.sendCommandOrThrow(
      Command(
        pullQueueItemToDraft: PullQueueItemToDraftRequest(
          sessionId: sessionId,
          itemId: itemId,
          baseDraftRev: composer.adoptedBaseRevFor(sessionId),
        ),
      ),
      fallbackError: '拉回编辑失败',
    );
    final resp = res.pullQueueItemToDraft;
    if (resp.hasQueue()) {
      sessions.existingFor(sessionId)?.applyQueueState(resp.queue);
    }
    if (resp.hasDraft()) {
      composer.applyPulledDraft(sessionId, resp.draft, editGen);
    }
    return resp;
  }

  Future<FlushQueueItemResponse> flushQueueItem({
    required String sessionId,
    required String itemId,
    SubmitInputMode mode = SubmitInputMode.SUBMIT_INPUT_MODE_DISPATCH_NOW,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        flushQueueItem: FlushQueueItemRequest(
          sessionId: sessionId,
          itemId: itemId,
          mode: mode,
        ),
      ),
      fallbackError: '立即派发队列项失败',
    );
    final resp = res.flushQueueItem;
    if (resp.hasQueue()) {
      sessions.existingFor(sessionId)?.applyQueueState(resp.queue);
    }
    return resp;
  }

  Future<RespondInputResponse> respondInput({
    required String sessionId,
    required String requestId,
    required String text,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        respondInput: RespondInputRequest(
          sessionId: sessionId,
          requestId: requestId,
          text: text,
        ),
      ),
      fallbackError: '提交回复失败',
    );
    return res.respondInput;
  }

  Future<QueueState> setQueuePaused({
    required String sessionId,
    required bool paused,
    String reason = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        setQueuePaused: SetQueuePausedRequest(
          sessionId: sessionId,
          paused: paused,
          reason: reason,
        ),
      ),
      fallbackError: paused ? '暂停队列失败' : '恢复队列失败',
    );
    final q = res.setQueuePaused.queue;
    sessions.existingFor(sessionId)?.applyQueueState(q);
    return q;
  }

  Future<QueueState> resolveDispatchConfirmation({
    required String sessionId,
    required String itemId,
    required DispatchConfirmAction action,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        resolveDispatchConfirmation: ResolveDispatchConfirmationRequest(
          sessionId: sessionId,
          itemId: itemId,
          action: action,
        ),
      ),
      fallbackError: '处理待确认项失败',
    );
    final q = res.resolveDispatchConfirmation.queue;
    sessions.existingFor(sessionId)?.applyQueueState(q);
    return q;
  }

  // ---- Session & control intents ----

  Future<CancelTurnResponse> cancelTurn(
    String sessionId, {
    String turnId = '',
    String reason = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        cancelTurn: CancelTurnRequest(
          sessionId: sessionId,
          turnId: turnId,
          reason: reason,
        ),
      ),
      fallbackError: '停止当前轮次失败',
    );
    return res.cancelTurn;
  }

  Future<AckAttentionResponse> ackAttention(
    String sessionId, {
    int flagsMask = 0,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        ackAttention: AckAttentionRequest(
          sessionId: sessionId,
          flagsMask: flagsMask,
        ),
      ),
      fallbackError: '清除提醒失败',
    );
    return res.ackAttention;
  }

  Future<SetSessionConfigResponse> setSessionConfig({
    required String sessionId,
    ModelSelection? model,
    List<SettingValue> settings = const [],
    Int64? expectedConfigRev,
    bool confirmed = false,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        setSessionConfig: SetSessionConfigRequest(
          sessionId: sessionId,
          model: model,
          settings: settings,
          expectedConfigRev: expectedConfigRev ?? Int64.ZERO,
          confirmed: confirmed,
        ),
      ),
      fallbackError: '更新会话配置失败',
    );
    return res.setSessionConfig;
  }

  Future<ExecuteSlashCommandResponse> executeSlashCommand({
    required String sessionId,
    required String commandName,
    String arguments = '',
    bool confirmed = false,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        executeSlashCommand: ExecuteSlashCommandRequest(
          sessionId: sessionId,
          commandName: commandName,
          arguments: arguments,
          confirmed: confirmed,
        ),
      ),
      fallbackError: '执行命令失败',
    );
    final resp = res.executeSlashCommand;
    if (resp.hasUpdatedSession()) {
      directory.upsertSessionRow(resp.updatedSession);
    }
    if (resp.hasCreatedSession()) {
      directory.upsertSessionRow(resp.createdSession);
    }
    return resp;
  }

  Future<SessionRow> annotateSession({
    required String sessionId,
    String? title,
    bool? pinned,
    bool? starred,
    bool? archived,
  }) async {
    final conn = _requireConn();
    final req = AnnotateSessionRequest(sessionId: sessionId);
    if (title != null) req.title = title;
    if (pinned != null) req.pinned = pinned;
    if (starred != null) req.starred = starred;
    if (archived != null) req.archived = archived;

    final res = await conn.sendCommandOrThrow(
      Command(annotateSession: req),
      fallbackError: '更新会话属性失败',
    );
    final row = res.annotateSession.session;
    directory.upsertSessionRow(row);
    sessions.existingFor(sessionId)?.updateRowFromDirectory(row);
    return row;
  }

  Future<DeleteSessionResponse> deleteSession(
    String sessionId, {
    bool localOnly = false,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        deleteSession: DeleteSessionRequest(
          sessionId: sessionId,
          localOnly: localOnly,
        ),
      ),
      fallbackError: '删除会话失败',
    );
    directory.removeSessionRow(sessionId);
    return res.deleteSession;
  }

  Future<List<WorkspaceRow>> listWorkspaces({bool includeHidden = false}) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        listWorkspaces: ListWorkspacesRequest(includeHidden: includeHidden),
      ),
      fallbackError: '获取项目列表失败',
    );
    directory.replaceWorkspaces(res.listWorkspaces.workspaces);
    return res.listWorkspaces.workspaces;
  }

  Future<List<AutomationJob>> listAutomations({
    String agentIdFilter = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        listAutomations: ListAutomationsRequest(agentIdFilter: agentIdFilter),
      ),
      fallbackError: '获取自动化任务失败',
    );
    directory.replaceAutomations(res.listAutomations.jobs);
    return res.listAutomations.jobs;
  }

  Future<TriggerAutomationResponse> triggerAutomation({
    required String automationId,
    required String agentId,
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        triggerAutomation: TriggerAutomationRequest(
          automationId: automationId,
          agentId: agentId,
        ),
      ),
      fallbackError: '触发自动化任务失败',
    );
    return res.triggerAutomation;
  }

  // ---- P3 Multi-Account & Switching intents ----

  Future<AccountRow> addAccount({
    required String agentId,
    required String label,
    required AccountKind kind,
    String apiKey = '',
    String baseUrl = '',
    bool setAsDefault = false,
    String badgeColor = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        addAccount: AddAccountRequest(
          agentId: agentId,
          label: label,
          kind: kind,
          apiKey: apiKey,
          baseUrl: baseUrl,
          setAsDefault: setAsDefault,
          badgeColor: badgeColor,
        ),
      ),
      fallbackError: '添加账号失败',
    );
    final acc = res.addAccount.account;
    accounts.upsertAccount(acc);
    return acc;
  }

  Future<AccountRow> updateAccount({
    required String accountId,
    String? label,
    String? apiKey,
    String? baseUrl,
    bool? disabled,
    String? badgeColor,
  }) async {
    final conn = _requireConn();
    final req = UpdateAccountRequest(accountId: accountId);
    if (label != null) req.label = label;
    if (apiKey != null) req.apiKey = apiKey;
    if (baseUrl != null) req.baseUrl = baseUrl;
    if (disabled != null) req.disabled = disabled;
    if (badgeColor != null) req.badgeColor = badgeColor;
    final res = await conn.sendCommandOrThrow(
      Command(updateAccount: req),
      fallbackError: '更新账号失败',
    );
    final acc = res.updateAccount.account;
    accounts.upsertAccount(acc);
    return acc;
  }

  Future<void> removeAccount(
    String accountId, {
    bool purgeHomeDir = false,
  }) async {
    final conn = _requireConn();
    await conn.sendCommandOrThrow(
      Command(
        removeAccount: RemoveAccountRequest(
          accountId: accountId,
          purgeHomeDir: purgeHomeDir,
        ),
      ),
      fallbackError: '删除账号失败',
    );
    accounts.removeAccountLocally(accountId);
  }

  Future<AccountLoginChallenge> startAccountLogin({
    required String accountId,
    required AccountLoginMethod method,
    String apiKey = '',
  }) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        startAccountLogin: StartAccountLoginRequest(
          accountId: accountId,
          method: method,
          apiKey: apiKey,
        ),
      ),
      fallbackError: '启动账号登录失败',
    );
    final challenge = res.startAccountLogin.challenge;
    accounts.applyLoginChallenge(challenge);
    return challenge;
  }

  Future<void> cancelAccountLogin({
    required String accountId,
    required String loginId,
  }) async {
    final conn = _requireConn();
    await conn.sendCommandOrThrow(
      Command(
        cancelAccountLogin: CancelAccountLoginRequest(
          accountId: accountId,
          loginId: loginId,
        ),
      ),
      fallbackError: '取消登录失败',
    );
    accounts.clearLoginChallenge(accountId);
  }

  Future<AgentRow> setAgentDefaultAccount({
    required String agentId,
    required String accountId,
    bool? autoFailover,
  }) async {
    final conn = _requireConn();
    final req = SetAgentDefaultAccountRequest(
      agentId: agentId,
      accountId: accountId,
    );
    if (autoFailover != null) req.autoFailover = autoFailover;
    final res = await conn.sendCommandOrThrow(
      Command(setAgentDefaultAccount: req),
      fallbackError: '设置默认账号失败',
    );
    final agent = res.setAgentDefaultAccount.agent;
    agents.upsertAgent(agent);
    return agent;
  }

  Future<SwitchSessionAccountResponse> switchSessionAccount({
    required String sessionId,
    required String targetAccountId,
    SwitchAccountMode mode = SwitchAccountMode.SWITCH_ACCOUNT_MODE_AFTER_CURRENT,
    bool autoResumeQueue = true,
    bool autoContinueAfterInterrupt = false,
  }) async {
    final conn = _requireConn();
    final generation = sessions.generation;
    final res = await conn.sendCommandOrThrow(
      Command(
        switchSessionAccount: SwitchSessionAccountRequest(
          sessionId: sessionId,
          targetAccountId: targetAccountId,
          mode: mode,
          autoResumeQueue: autoResumeQueue,
          autoContinueAfterInterrupt: autoContinueAfterInterrupt,
        ),
      ),
      fallbackError: '切换算力账号失败',
    );
    final resp = res.switchSessionAccount;
    if (generation == sessions.generation && resp.hasDetail() &&
        (sessions.existingFor(sessionId)?.applyDetail(resp.detail) ?? true)) {
      if (resp.detail.hasRow()) {
        directory.upsertSessionRow(resp.detail.row);
      }
    }
    return resp;
  }

  Future<AccountRow> refreshAccountQuota(String accountId) async {
    final conn = _requireConn();
    final res = await conn.sendCommandOrThrow(
      Command(
        refreshAccountQuota: RefreshAccountQuotaRequest(accountId: accountId),
      ),
      fallbackError: '刷新配额失败',
    );
    final acc = res.refreshAccountQuota.account;
    accounts.upsertAccount(acc);
    return acc;
  }
}
