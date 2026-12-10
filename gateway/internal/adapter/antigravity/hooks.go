package antigravity

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/transport"
	"github.com/google/uuid"
)

// HookToolCall models tool invocation metadata passed by Antigravity PreToolUse / PostToolUse hooks.
type HookToolCall struct {
	ID         string          `json:"id"`
	ToolCallID string          `json:"toolCallId"`
	Name       string          `json:"name"`
	ToolName   string          `json:"toolName"`
	Args       json.RawMessage `json:"args"`
	Arguments  json.RawMessage `json:"arguments"`
	Input      json.RawMessage `json:"input"`
}

func (tc *HookToolCall) effectiveID() string {
	if tc == nil {
		return ""
	}
	if tc.ToolCallID != "" {
		return tc.ToolCallID
	}
	if tc.ID != "" {
		return tc.ID
	}
	return "tc-" + uuid.NewString()[:8]
}

func (tc *HookToolCall) effectiveName() string {
	if tc == nil {
		return "unknown_tool"
	}
	if tc.ToolName != "" {
		return tc.ToolName
	}
	if tc.Name != "" {
		return tc.Name
	}
	return "unknown_tool"
}

func (tc *HookToolCall) effectiveArgsJSON() string {
	if tc == nil {
		return "{}"
	}
	for _, raw := range []json.RawMessage{tc.Args, tc.Arguments, tc.Input} {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" && trimmed != "null" {
			return trimmed
		}
	}
	return "{}"
}

// HookPayload models the official Antigravity lifecycle hook stdin JSON payload.
type HookPayload struct {
	EventName             string          `json:"eventName"`
	HookEventName         string          `json:"hook_event_name"`
	ConversationID        string          `json:"conversationId"`
	ConversationIDSnake   string          `json:"conversation_id"`
	WorkspacePaths        []string        `json:"workspacePaths"`
	WorkspacePathsSnake   []string        `json:"workspace_paths"`
	TranscriptPath        string          `json:"transcriptPath"`
	TranscriptPathSnake   string          `json:"transcript_path"`
	ArtifactDirectoryPath string          `json:"artifactDirectoryPath"`
	ArtifactDirSnake      string          `json:"artifact_directory_path"`
	ToolCall              *HookToolCall   `json:"toolCall"`
	ToolName              string          `json:"toolName"`
	ToolInput             json.RawMessage `json:"toolInput"`
	ToolResult            json.RawMessage `json:"toolResult"`
	TerminationReason     string          `json:"terminationReason"`
	FullyIdle             bool            `json:"fullyIdle"`
}

func (p *HookPayload) conversationID() string {
	if p.ConversationID != "" {
		return p.ConversationID
	}
	if p.ConversationIDSnake != "" {
		return p.ConversationIDSnake
	}
	return "default"
}

func (p *HookPayload) transcriptPath() string {
	if p.TranscriptPath != "" {
		return p.TranscriptPath
	}
	return p.TranscriptPathSnake
}

func (p *HookPayload) artifactDir() string {
	if p.ArtifactDirectoryPath != "" {
		return p.ArtifactDirectoryPath
	}
	return p.ArtifactDirSnake
}

func (p *HookPayload) workspaceRoot() string {
	if len(p.WorkspacePaths) > 0 {
		return p.WorkspacePaths[0]
	}
	if len(p.WorkspacePathsSnake) > 0 {
		return p.WorkspacePathsSnake[0]
	}
	return ""
}

func (p *HookPayload) effectiveToolCall() *HookToolCall {
	if p.ToolCall != nil {
		return p.ToolCall
	}
	if p.ToolName != "" {
		return &HookToolCall{
			Name:  p.ToolName,
			Input: p.ToolInput,
		}
	}
	return &HookToolCall{Name: "unknown_tool"}
}

// HookDecisionResponse is the strict protojson response expected by Antigravity PreToolUse hooks.
type HookDecisionResponse struct {
	Decision            string          `json:"decision"` // "allow" | "deny" | "ask"
	Reason              string          `json:"reason,omitempty"`
	Overwrite           json.RawMessage `json:"overwrite,omitempty"`
	PermissionOverrides []string        `json:"permissionOverrides,omitempty"`
}

// HookHandler returns an http.Handler serving loopback-only authenticated Antigravity hook callbacks.
func (a *Adapter) HookHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !transport.IsLoopbackAddr(r.RemoteAddr) {
			http.Error(w, "loopback only", http.StatusForbidden)
			return
		}
		gotToken := r.Header.Get(HookTokenHeader)
		if subtle.ConstantTimeCompare([]byte(gotToken), []byte(a.cfg.HookToken)) != 1 {
			http.Error(w, "unauthorized hook token", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}

		var payload HookPayload
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &payload); err != nil {
				http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
				return
			}
		}

		eventName := r.URL.Query().Get("event")
		if eventName == "" {
			eventName = payload.EventName
		}
		if eventName == "" {
			eventName = payload.HookEventName
		}

		resp := a.handleHookEvent(r, eventName, &payload)
		w.Header().Set("Content-Type", "application/json")
		if isPreToolUseEvent(eventName) {
			_ = json.NewEncoder(w).Encode(resp)
		} else {
			_, _ = w.Write([]byte("{}\n"))
		}
	})
}

func isPreToolUseEvent(eventName string) bool {
	switch strings.ToLower(strings.TrimSpace(eventName)) {
	case "pretooluse", "pre_tool_use":
		return true
	default:
		return false
	}
}

func (a *Adapter) ensureAttachedSession(p *HookPayload) *conduitv2.Session {
	convID := p.conversationID()
	wsRoot := p.workspaceRoot()
	tp := PreferFullTranscriptPath(p.transcriptPath())
	now := time.Now().UnixMilli()

	// Preserve BranchCapabilities & branch metadata when a hook fires for a /btw branch.
	if bInfo, isBranch := a.sideQuestions.LookupBranch(convID); isBranch {
		parentSID := CanonicalSessionID(bInfo.ParentID)
		parentTitle := ReadAnnotationTitle(a.sidecar.AnnotationsDir(), bInfo.ParentID)
		a.mu.Lock()
		if ps, ok := a.sessions[parentSID]; ok && ps.Title != "" {
			parentTitle = ps.Title
		}
		a.mu.Unlock()
		canSendBranch := (a.sidecar.Mode() == ModeSidecarFull || a.sidecar.Mode() == ModeSidecarAgentAPI) && a.sidecar.agentAPIBin != ""
		sess := a.upsertMergedSession(sessionMergeOpts{
			ConvID:          convID,
			Title:           bInfo.Title,
			TitlePrio:       titlePrioAnnotation,
			WorkspaceRoot:   wsRoot,
			Status:          conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
			StatusPrio:      statusPrioSidecar,
			Origin:          conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Caps:            BranchCapabilities(canSendBranch),
			CreatedAtMs:     now,
			UpdatedAtMs:     now,
			TranscriptPath:  tp,
			ParentSessionID: parentSID,
			RootSessionID:   parentSID,
			MetadataPatch: map[string]any{
				"child_kind":       "branch",
				"parent_title":     parentTitle,
				"session_category": "user",
			},
		})
		if tp != "" {
			a.ensureActiveWatch(sess.SessionId, tp, false, watchKeepAliveWindow)
		}
		return sess
	}

	title := ""
	if wsRoot != "" {
		title = fmt.Sprintf("Antigravity (%s)", filepath.Base(wsRoot))
	}
	sess := a.upsertMergedSession(sessionMergeOpts{
		ConvID:         convID,
		Title:          title,
		TitlePrio:      titlePrioHook,
		WorkspaceRoot:  wsRoot,
		Status:         conduitv2.SessionStatus_SESSION_STATUS_RUNNING,
		StatusPrio:     statusPrioSidecar,
		Origin:         conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
		Caps:           a.effectiveAttachedCapabilities(),
		CreatedAtMs:    now,
		UpdatedAtMs:    now,
		TranscriptPath: tp,
	})
	if tp != "" {
		a.ensureActiveWatch(sess.SessionId, tp, false, watchKeepAliveWindow)
	}
	return sess
}

// resolveHookParent classifies convID using parentCache -> 400ms GetConversation (Sidecar)
// or annotation/32KiB USER_INPUT check (standalone).
// Returns (parentConvID, allowTopLevel).
func (a *Adapter) resolveHookParent(ctx context.Context, convID, transcriptPath string, isPreToolUse bool) (string, bool) {
	sid := CanonicalSessionID(convID)

	// 0. Priority check: known branch (/btw side question) belongs to the branch itself, NOT an anonymous subagent!
	if _, isBranch := a.sideQuestions.LookupBranch(convID); isBranch {
		return "", true
	}

	// 1. Fast path: already known top-level session in memory.
	a.mu.Lock()
	if existing, ok := a.sessions[sid]; ok {
		parentSID := existing.GetCollaboration().GetParentSessionId()
		a.mu.Unlock()
		if parentSID != "" {
			return strings.TrimPrefix(parentSID, "agy:"), false
		}
		return "", true
	}
	a.mu.Unlock()

	// 2. Bounded parentCache lookup (0ms O(1)).
	if cachedParent, ok := a.lookupCachedParent(convID); ok {
		if cachedParent != "" {
			return cachedParent, false
		}
		return "", true
	}

	// 3. Sidecar mode: 400ms bounded GetConversation check.
	if a.sidecar.HasLS() {
		lookupCtx, cancel := context.WithTimeout(ctx, hookParentLookupLimit)
		defer cancel()
		conv, err := a.sidecar.GetConversation(lookupCtx, convID)
		if err != nil {
			if errors.Is(err, ErrIsSideQuestion) {
				// NTFS modifying an existing .pbtxt may not bump dir mtime: invalidate and re-check index immediately.
				a.sideQuestions.Invalidate()
				if _, isBranch := a.sideQuestions.LookupBranch(convID); isBranch {
					return "", true
				}
				return "", true
			}
			// Timeout or transient error: DO NOT cache and DO NOT blindly create a top-level shell!
			return "", false
		}
		if conv == nil {
			return "", false
		}
		a.cacheParent(convID, conv.Metadata.ParentConversationID)
		if conv.Metadata.ParentConversationID != "" {
			return conv.Metadata.ParentConversationID, false
		}
		return "", true
	}

	// 4. Standalone mode: require annotations/<uuid>.pbtxt OR USER_INPUT in first 32 KiB.
	if isPreToolUse {
		return "", true
	}
	if ReadAnnotationTitle(a.sidecar.AnnotationsDir(), convID) != "" {
		a.cacheParent(convID, "")
		return "", true
	}
	if transcriptPath != "" && HasUserInputInPrefix(transcriptPath, userInputProbeBytes) {
		a.cacheParent(convID, "")
		return "", true
	}
	return "", false
}

func (a *Adapter) handleSubagentHookEvent(parentConvID, eventName string) {
	parentSID := CanonicalSessionID(parentConvID)
	a.mu.Lock()
	parentSess := a.sessions[parentSID]
	parentTP := a.transcriptPaths[parentSID]
	var existingActivity string
	if parentSess != nil && parentSess.Activity != nil {
		existingActivity = parentSess.Activity.Label
	}
	a.mu.Unlock()

	switch strings.ToLower(eventName) {
	case "sessionstart", "session_start", "preinvocation", "pre_invocation", "posttooluse", "post_tool_use":
		label := existingActivity
		if strings.TrimSpace(label) == "" {
			label = "等待子代理执行..."
		}
		if parentSess != nil {
			a.publishActivityState(parentSID, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, label, -1)
		}
		if parentTP != "" {
			a.ensureActiveWatch(parentSID, parentTP, false, watchKeepAliveWindow)
		}
	case "stop":
		go a.reconcileSessionNow(parentSID, parentTP, false)
	}
}

func (a *Adapter) handleHookEvent(r *http.Request, eventName string, p *HookPayload) HookDecisionResponse {
	tp := PreferFullTranscriptPath(p.transcriptPath())
	parentConvID, allowTopLevel := a.resolveHookParent(r.Context(), p.conversationID(), tp, isPreToolUseEvent(eventName))
	if parentConvID != "" {
		// Subagent event: NEVER create a top-level card; link to parent session instead.
		a.handleSubagentHookEvent(parentConvID, eventName)
		if isPreToolUseEvent(eventName) {
			return HookDecisionResponse{Decision: "ask", Reason: "subagent tool approval deferred to desktop"}
		}
		return HookDecisionResponse{}
	}
	if !allowTopLevel {
		// Unknown/timed-out conversation: do not create a polluted top-level shell.
		if isPreToolUseEvent(eventName) {
			return HookDecisionResponse{Decision: "ask", Reason: "conversation lookup timed out"}
		}
		return HookDecisionResponse{}
	}

	sess := a.ensureAttachedSession(p)

	if bInfo, isBranch := a.sideQuestions.LookupBranch(p.conversationID()); isBranch {
		defer a.refreshParentActiveBranchCount(bInfo.ParentID)
	}

	if tp != "" {
		a.syncTranscript(sess.SessionId, tp)
	}
	if ad := p.artifactDir(); ad != "" {
		a.syncArtifacts(sess.SessionId, ad)
	}

	switch strings.ToLower(eventName) {
	case "sessionstart", "session_start":
		a.publishActivityState(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "会话已启动", -1)
		return HookDecisionResponse{}

	case "preinvocation", "pre_invocation":
		a.publishActivityState(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "正在思考...", -1)
		return HookDecisionResponse{}

	case "pretooluse", "pre_tool_use":
		return a.handlePreToolUse(r, sess, p)

	case "posttooluse", "post_tool_use":
		if a.cfg.EnableGitDiff && sess.GetProject().GetWorkspaceRoot() != "" {
			a.publishGitDiff(r.Context(), sess.SessionId, sess.GetProject().GetWorkspaceRoot())
		}
		return HookDecisionResponse{}

	case "stop":
		if !p.FullyIdle {
			a.publishActivityState(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "等待后台任务/子代理...", -1)
			return HookDecisionResponse{}
		}
		if tp != "" {
			a.syncTranscript(sess.SessionId, tp)
		}
		if a.sink != nil {
			_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
				SchemaVersion: 1,
				SessionId:     sess.SessionId,
				TsMs:          time.Now().UnixMilli(),
				Payload: &conduitv2.SessionEvent_TurnCompleted{
					TurnCompleted: &conduitv2.TurnCompletedEvent{
						TerminationReason: p.TerminationReason,
					},
				},
			})
		}
		a.publishActivityState(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_IDLE, "", 0)
		return HookDecisionResponse{}

	default:
		return HookDecisionResponse{}
	}
}

func classifyToolApproval(toolName, argsJSON string) (conduitv2.ApprovalKind, conduitv2.RiskLevel, string, string) {
	lowerName := strings.ToLower(toolName)
	var argsMap map[string]any
	_ = json.Unmarshal([]byte(argsJSON), &argsMap)

	cmdLine := ""
	filePath := ""
	for _, k := range []string{"CommandLine", "command_line", "command", "cmd"} {
		if v, ok := argsMap[k].(string); ok && v != "" {
			cmdLine = v
			break
		}
	}
	for _, k := range []string{"Path", "path", "TargetFile", "file_path", "filePath"} {
		if v, ok := argsMap[k].(string); ok && v != "" {
			filePath = v
			break
		}
	}

	switch {
	case strings.Contains(lowerName, "command") || strings.Contains(lowerName, "shell") || strings.Contains(lowerName, "bash") || strings.Contains(lowerName, "exec"):
		risk := conduitv2.RiskLevel_RISK_LEVEL_HIGH
		lowerCmd := strings.ToLower(cmdLine)
		if strings.Contains(lowerCmd, "rm -rf") || strings.Contains(lowerCmd, "sudo") || strings.Contains(lowerCmd, "format") {
			risk = conduitv2.RiskLevel_RISK_LEVEL_CRITICAL
		}
		return conduitv2.ApprovalKind_APPROVAL_KIND_SHELL_EXEC, risk, cmdLine, filePath

	case strings.Contains(lowerName, "write") || strings.Contains(lowerName, "edit") || strings.Contains(lowerName, "delete") || strings.Contains(lowerName, "replace"):
		return conduitv2.ApprovalKind_APPROVAL_KIND_FILE_WRITE, conduitv2.RiskLevel_RISK_LEVEL_MEDIUM, cmdLine, filePath

	case strings.Contains(lowerName, "mcp"):
		return conduitv2.ApprovalKind_APPROVAL_KIND_MCP_TOOL, conduitv2.RiskLevel_RISK_LEVEL_MEDIUM, cmdLine, filePath

	default:
		return conduitv2.ApprovalKind_APPROVAL_KIND_GENERIC_TOOL, conduitv2.RiskLevel_RISK_LEVEL_LOW, cmdLine, filePath
	}
}

func (a *Adapter) handlePreToolUse(r *http.Request, sess *conduitv2.Session, p *HookPayload) HookDecisionResponse {
	if a.sink == nil {
		return HookDecisionResponse{Decision: "ask", Reason: "gateway sink not initialized"}
	}

	tc := p.effectiveToolCall()
	toolName := tc.effectiveName()
	argsJSON := tc.effectiveArgsJSON()
	kind, risk, cmdLine, filePath := classifyToolApproval(toolName, argsJSON)

	approvalID := "agy-appr-" + uuid.NewString()[:8]
	now := time.Now().UnixMilli()
	expiresAt := now + a.cfg.ApprovalTimeout.Milliseconds()

	waitCh := make(chan *conduitv2.Approval, 1)
	a.mu.Lock()
	a.pendingApprovals[approvalID] = waitCh
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.pendingApprovals, approvalID)
		a.mu.Unlock()
	}()

	appr := &conduitv2.Approval{
		ApprovalId:  approvalID,
		SessionId:   sess.SessionId,
		ToolCallId:  tc.effectiveID(),
		ToolName:    toolName,
		Kind:        kind,
		RiskLevel:   risk,
		Title:       fmt.Sprintf("Approve %s", toolName),
		Summary:     fmt.Sprintf("Antigravity requests permission to run %s", toolName),
		CommandLine: cmdLine,
		FilePath:    filePath,
		DetailJson:  argsJSON,
		AllowedActions: []conduitv2.ApprovalAction{
			conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_ONCE,
			conduitv2.ApprovalAction_APPROVAL_ACTION_APPROVE_SESSION,
			conduitv2.ApprovalAction_APPROVAL_ACTION_REJECT,
			conduitv2.ApprovalAction_APPROVAL_ACTION_EDIT_AND_APPROVE,
			conduitv2.ApprovalAction_APPROVAL_ACTION_DEFER_TO_DESKTOP,
		},
		State:       conduitv2.ApprovalState_APPROVAL_STATE_PENDING,
		Version:     1,
		CreatedAtMs: now,
		ExpiresAtMs: expiresAt,
	}

	if _, err := a.sink.RequestApproval(appr); err != nil {
		return HookDecisionResponse{Decision: "ask", Reason: "failed to enqueue mobile approval"}
	}
	a.mu.Lock()
	if m := a.metas[sess.SessionId]; m != nil {
		m.statusPriority = statusPrioApproval
	}
	if sess.Activity == nil {
		sess.Activity = &conduitv2.ActivityState{}
	}
	sess.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL
	a.mu.Unlock()
	_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL, "waiting for PreToolUse approval")

	timer := time.NewTimer(a.cfg.ApprovalTimeout)
	defer timer.Stop()

	releaseApprovalLock := func() {
		a.mu.Lock()
		if m := a.metas[sess.SessionId]; m != nil {
			m.statusPriority = statusPrioSidecar
		}
		if sess.Activity == nil {
			sess.Activity = &conduitv2.ActivityState{}
		}
		sess.Activity.Status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		a.mu.Unlock()
	}

	select {
	case resolved := <-waitCh:
		releaseApprovalLock()
		_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "approval resolved")
		return mapApprovalToHookResponse(resolved)

	case <-timer.C:
		// Safe pre-timeout fallback: expire approval in gateway and defer to desktop prompt (NEVER silently allow).
		releaseApprovalLock()
		_, _ = a.sink.ExpireApproval(
			approvalID,
			conduitv2.ApprovalState_APPROVAL_STATE_DEFERRED_TO_DESKTOP,
			"Mobile approval timed out",
		)
		_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "approval deferred to desktop on timeout")
		return HookDecisionResponse{
			Decision: "ask",
			Reason:   "Mobile approval timed out",
		}

	case <-r.Context().Done():
		releaseApprovalLock()
		_, _ = a.sink.ExpireApproval(
			approvalID,
			conduitv2.ApprovalState_APPROVAL_STATE_CANCELLED,
			"Hook request cancelled",
		)
		return HookDecisionResponse{
			Decision: "ask",
			Reason:   "Hook request cancelled",
		}
	}
}

func mapApprovalToHookResponse(a *conduitv2.Approval) HookDecisionResponse {
	if a == nil {
		return HookDecisionResponse{Decision: "ask", Reason: "missing approval state"}
	}
	switch a.State {
	case conduitv2.ApprovalState_APPROVAL_STATE_APPROVED:
		reason := a.ResolutionReason
		if reason == "" {
			reason = fmt.Sprintf("Approved on mobile by %s", a.ResolvedBy)
		}
		return HookDecisionResponse{Decision: "allow", Reason: reason}

	case conduitv2.ApprovalState_APPROVAL_STATE_REJECTED:
		reason := a.ResolutionReason
		if reason == "" {
			reason = fmt.Sprintf("Rejected on mobile by %s", a.ResolvedBy)
		}
		return HookDecisionResponse{Decision: "deny", Reason: reason}

	case conduitv2.ApprovalState_APPROVAL_STATE_MODIFIED:
		reason := a.ResolutionReason
		if reason == "" {
			reason = fmt.Sprintf("Modified and approved on mobile by %s", a.ResolvedBy)
		}
		resp := HookDecisionResponse{
			Decision: "allow",
			Reason:   reason,
		}
		if strings.TrimSpace(a.OverwriteArgsJson) != "" && json.Valid([]byte(a.OverwriteArgsJson)) {
			resp.Overwrite = json.RawMessage(a.OverwriteArgsJson)
		}
		return resp

	default:
		reason := a.ResolutionReason
		if reason == "" {
			reason = "Deferred to desktop"
		}
		return HookDecisionResponse{Decision: "ask", Reason: reason}
	}
}
