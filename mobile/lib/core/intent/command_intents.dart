import 'dart:io';

import 'package:fixnum/fixnum.dart';
import 'package:uuid/uuid.dart';

import '../../gen/proto/conduit/v3/sources.pb.dart';
import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';
import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/wire/v1/wire.pb.dart';
import '../link/conduit_connection.dart';
import '../link/rpc_exception.dart';
import '../mirror/agents_mirror.dart';
import '../mirror/sources_mirror.dart';
import '../mirror/control_cache.dart';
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
    required this.sources,
    required this.controls,
    required this.agents,
    required this.sessions,
    required this.intents,
    required this.composer,
  }) : _getConn = connectionGetter,
       _getHostRev = hostRevGetter;

  static const _uuid = Uuid();

  final ConduitConnection? Function() _getConn;
  final Int64 Function() _getHostRev;
  final DirectoryMirror directory;
  final SourcesMirror sources;
  final ControlCache controls;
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
    final effectiveCmdId = (cmdId != null && cmdId.isNotEmpty)
        ? cmdId
        : _uuid.v4();
    final original = intents.addInFlight(
      PendingSubmitIntent(
        cmdId: effectiveCmdId,
        sessionId: sessionId,
        text: text,
        mode: mode,
        createdAtMs: DateTime.now().millisecondsSinceEpoch,
        attachments: attachments,
        baseDraftRev: baseDraftRev ?? Int64.ZERO,
        clearDraft: clearDraft,
        localPreviewFiles: localPreviewFiles,
      ),
    );
    try {
      final res = await conn.sendCommandOrThrow(
        original.toCommand(),
        fallbackError: '发送失败',
      );
      final resp = res.submitInput;
      if (resp.hasQueue()) {
        sessions.existingFor(sessionId)?.applyQueueState(resp.queue);
      }
      if (resp.hasDraft()) {
        // A revision conflict may return the text we just sent.
        composer.reconcileSubmittedDraft(
          sessionId,
          resp.draft,
          submittedText: original.text,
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
      timeout: const Duration(seconds: 55),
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

  Future<List<WorkspaceRow>> listWorkspaces({
    bool includeHidden = false,
  }) async {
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

  Future<UsageStatsReport> getUsageStats({
    required String range,
    String agentIdFilter = '',
    String sourceIdFilter = '',
  }) => controls.getUsageStats(
    range: range,
    agentIdFilter: agentIdFilter,
    sourceIdFilter: sourceIdFilter,
  );

  Future<AgentSources> listDataSources(
    String id, {
    bool rediscover = false,
  }) async {
    final conn = _requireConn();
    final gen = sessions.generation;
    final token = sources.begin(id);
    final reply = await conn.sendCommandOrThrow(
      Command(
        listDataSources: ListDataSourcesRequest(
          agentId: id,
          rediscover: rediscover,
        ),
      ),
      fallbackError: '无法读取数据来源',
    );
    final state = reply.listDataSources.state;
    _install(conn, gen, id, state, token);
    return state;
  }

  void _install(
    ConduitConnection conn,
    int gen,
    String id,
    AgentSources state,
    Object token, {
    bool applied = false,
  }) {
    final agent = agents.agentById(id);
    if (gen != sessions.generation ||
        !identical(conn, _getConn()) ||
        !conn.isConnected ||
        state.agentId != id ||
        agent != null &&
            (state.configRev < agent.sourcesRev ||
                state.usageRev < agent.usageRev) ||
        !sources.install(state, token, applied: applied)) {
      throw StateError('数据来源已更新，请重新加载');
    }
  }

  Future<SetDataSourcesResponse> setDataSources(
    SetDataSourcesRequest request, {
    String? cmdId,
  }) async {
    final conn = _requireConn();
    final gen = sessions.generation;
    final token = sources.begin(request.agentId);
    final reply = await conn.sendCommandOrThrow(
      Command(cmdId: cmdId ?? _uuid.v4(), setDataSources: request),
      fallbackError: '保存数据来源失败',
    );
    final result = reply.setDataSources;
    final id = request.agentId;
    if (gen != sessions.generation ||
        !identical(conn, _getConn()) ||
        !conn.isConnected ||
        result.state.agentId != id) {
      throw StateError('连接已切换');
    }
    controls.invalidateUsage();
    // A receipt can predate another client's edit or an indexing update.
    // Refresh the state after a successful write without resubmitting it.
    final current = agents.agentById(id);
    if (current != null &&
        (result.state.configRev < current.sourcesRev ||
            result.state.usageRev < current.usageRev)) {
      final latest = await listDataSources(id);
      sources.invalidateUsage();
      return result.deepCopy()..state = latest;
    }
    _install(conn, gen, id, result.state, token, applied: true);
    return result;
  }

  final _quotaRequests = <String, Object>{};
  Future<void> refreshAgentQuota(String id) async {
    final conn = _requireConn();
    final gen = sessions.generation;
    final token = _quotaRequests[id] = Object();
    final reply = await conn.sendCommandOrThrow(
      Command(refreshAgentQuota: RefreshAgentQuotaRequest(agentId: id)),
      fallbackError: '刷新额度失败',
    );
    final result = reply.refreshAgentQuota;
    final current = agents.agentById(id);
    if (gen != sessions.generation ||
        !identical(conn, _getConn()) ||
        !conn.isConnected ||
        result.agent.agentId != id ||
        !identical(_quotaRequests[id], token) ||
        result.appliedRev < _getHostRev() ||
        current != null &&
            (result.agent.sourcesRev < current.sourcesRev ||
                result.agent.usageRev < current.usageRev)) {
      return;
    }
    agents.upsertAgent(result.agent);
  }
}
