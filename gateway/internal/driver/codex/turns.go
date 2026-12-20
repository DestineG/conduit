package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) Health(ctx context.Context) (model.AccountState, string, string, string) {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return model.AccountStateError, err.Error(), "", ""
	}
	var resp accountResponse
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := rpc.Call(callCtx, "account/read", map[string]any{}, &resp); err != nil {
		if r.env.Kind == model.AccountKindAPIKey && r.env.APIKey != "" {
			return model.AccountStateReady, "", "api_key", r.env.BaseURL
		}
		return model.AccountStateError, err.Error(), "", ""
	}
	if resp.Account == nil {
		if r.env.Kind == model.AccountKindAPIKey && r.env.APIKey != "" {
			return model.AccountStateReady, "", "api_key", r.env.BaseURL
		}
		if resp.RequiresOpenaiAuth {
			return model.AccountStateLoggedOut, "需要登录 Codex 账号", "", ""
		}
		return model.AccountStateReady, "", "", ""
	}
	hint := resp.Account.Email
	if hint == "" {
		hint = resp.Account.WorkspaceName
	}
	return model.AccountStateReady, "", resp.Account.PlanType, hint
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return r.discoverFromDisk(ctx)
	}
	gen := r.currentAuthGen()
	only, confirmed := r.resolveAccountScope(ctx, rpc)
	if !confirmed {
		return nil, nil
	}
	facts, _, err := r.listActive(ctx, rpc, gen, only)
	if r.currentAuthGen() != gen {
		return nil, nil
	}
	if err != nil {
		return r.discoverFromDisk(ctx)
	}
	return facts, nil
}

func (r *Runtime) discoverFromDisk(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	facts, err := r.driver.ColdDiscover(ctx, r.env)
	for i := range facts {
		facts[i].SID = r.resolveSessionID(facts[i].NativeID)
	}
	return facts, err
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	if req.WorkspaceKind == model.WorkspaceKindVirtual {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "Codex 不支持虚拟项目")
	}
	if req.WorkspaceRoot != "" {
		if info, err := os.Stat(req.WorkspaceRoot); err != nil || !info.IsDir() {
			return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "指定的工作目录不存在")
		}
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return driver.CreateSessionResult{}, err
	}
	params := map[string]any{}
	if req.WorkspaceRoot != "" {
		params["cwd"] = req.WorkspaceRoot
	}
	if req.InitialConfig.Model != nil && req.InitialConfig.Model.ModelID != "" {
		params["model"] = req.InitialConfig.Model.ModelID
	}
	for _, sv := range req.InitialConfig.Settings {
		if sv.Value == "" {
			continue
		}
		switch sv.Key {
		case "approval_policy":
			params["approvalPolicy"] = sv.Value
		case "sandbox_mode":
			params["sandbox"] = sv.Value
		}
	}
	var resp struct {
		sessionPolicy
		Cwd    string
		Model  string
		Thread struct {
			ID    string `json:"id"`
			Cwd   string `json:"cwd"`
			Model string `json:"model"`
		} `json:"thread"`
		ThreadID string `json:"threadId"`
	}
	if err := rpc.Call(ctx, "thread/start", params, &resp); err != nil {
		return driver.CreateSessionResult{}, err
	}
	tid := resp.Thread.ID
	if tid == "" {
		tid = resp.ThreadID
	}
	r.recordPolicy(tid, rpc.gen, resp.sessionPolicy)
	if tid == "" {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInternal, "codex thread/start returned empty threadId")
	}
	title := req.Title
	if title == "" {
		title = "Codex 会话"
	}
	var ms *model.ModelSelection
	if req.InitialConfig.Model != nil {
		copyModel := *req.InitialConfig.Model
		ms = &copyModel
	}
	if name := firstNonEmpty(resp.Thread.Model, resp.Model); name != "" && (ms == nil || name != ms.ModelID) {
		ms = &model.ModelSelection{ModelID: name, DisplayLabel: name}
		if req.InitialConfig.Model != nil {
			ms.ReasoningEffort = req.InitialConfig.Model.ReasoningEffort
		}
	}
	if ms != nil && ms.ModelID != "" {
		r.mu.Lock()
		r.threadModels[tid] = ms.ModelID
		r.mu.Unlock()
	}
	return driver.CreateSessionResult{
		SessionID:     r.resolveSessionID(tid),
		NativeID:      tid,
		Title:         title,
		WorkspaceRoot: firstNonEmpty(resp.Thread.Cwd, resp.Cwd, req.WorkspaceRoot),
		Capabilities:  r.driver.Capabilities(),
		Model:         ms,
	}, nil
}

func turnTransportError(err error, wrote bool) error {
	de := model.NewError(model.ErrorCodeAgentUnavailable, err.Error())
	if original, ok := err.(*model.DomainError); ok {
		*de = *original
	} else {
		de.Cause = err
	}
	de.PreEffect, de.AmbiguousDelivery = !wrote, wrote
	return de
}

func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	input, err := buildCodexInput(req.Text, req.Attachments)
	if err != nil {
		return "", turnTransportError(err, false)
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return "", turnTransportError(err, false)
	}
	r.mu.Lock()
	if r.rpcGen != rpc.gen {
		r.mu.Unlock()
		return "", turnTransportError(model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开"), false)
	}
	r.threadToSession[req.NativeID] = req.SessionID
	// #466 P2: Mark activeRPCTurns BEFORE turn/start to prevent rollout tail from duplicating items
	// between SendTurn and turn/started!
	r.activeRPCTurns[req.NativeID] = true
	if req.Config.Model != nil && req.Config.Model.ModelID != "" {
		r.threadModels[req.NativeID] = req.Config.Model.ModelID
	}
	r.mu.Unlock()

	// Ensure thread is loaded in this app-server instance (e.g. after restart or PORT).
	var resumed sessionPolicy
	if rpc.Call(ctx, "thread/resume", map[string]any{"threadId": req.NativeID}, &resumed) == nil {
		r.recordPolicy(req.NativeID, rpc.gen, resumed)
	}
	if err := ctx.Err(); err != nil {
		r.mu.Lock()
		if r.rpcGen == rpc.gen {
			delete(r.activeRPCTurns, req.NativeID)
		}
		r.mu.Unlock()
		return "", turnTransportError(err, false)
	}

	params := map[string]any{
		"threadId": req.NativeID,
		"input":    input,
	}
	if req.Config.Model != nil {
		if req.Config.Model.ModelID != "" {
			params["model"] = req.Config.Model.ModelID
		}
		if req.Config.Model.ReasoningEffort != "" {
			params["effort"] = req.Config.Model.ReasoningEffort
		}
	}
	for _, sv := range req.Config.Settings {
		if sv.Value == "" {
			continue
		}
		switch sv.Key {
		case "approval_policy":
			params["approvalPolicy"] = sv.Value
		case "sandbox_mode":
			kind := sv.Value
			switch kind {
			case "read-only":
				kind = "readOnly"
			case "workspace-write":
				kind = "workspaceWrite"
			case "danger-full-access":
				kind = "dangerFullAccess"
			}
			params["sandboxPolicy"] = map[string]any{"type": kind}
		}
	}

	var resp struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
		TurnID string `json:"turnId"`
	}
	if err := rpc.Call(ctx, "turn/start", params, &resp); err != nil {
		r.mu.Lock()
		if r.rpcGen == rpc.gen {
			delete(r.activeRPCTurns, req.NativeID)
		}
		r.mu.Unlock()
		if _, rejected := err.(*RPCError); rejected {
			return "", classifyCodexError(err)
		}
		return "", err
	}
	nativeTurnID := firstNonEmpty(resp.Turn.ID, resp.TurnID)
	if nativeTurnID == "" {
		nativeTurnID = req.TurnID
	}
	return nativeTurnID, nil
}

func (r *Runtime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	input, err := buildCodexInput(req.Text, req.Attachments)
	if err != nil {
		return err
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return err
	}
	params := map[string]any{
		"threadId":       req.NativeID,
		"expectedTurnId": req.ExpectedNativeTurnID,
		"input":          input,
	}
	if err := rpc.Call(ctx, "turn/steer", params, nil); err != nil {
		classified := classifyCodexError(err)
		// #539 P1-GW4-1(b): If app-server explicitly rejected steer with *RPCError (e.g. turn just ended)
		// and classifyCodexError didn't already map it to Quota/Auth, wrap as ErrorCodeConflict so
		// kernel steerSync can safely downgrade to AUTO!
		var rpcErr *RPCError
		if errors.As(classified, &rpcErr) {
			return model.NewError(model.ErrorCodeConflict, rpcErr.Error())
		}
		return classified
	}
	return nil
}

func (r *Runtime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return err
	}
	params := map[string]any{"threadId": nativeID}
	if nativeTurnID != "" {
		params["turnId"] = nativeTurnID
	}
	return rpc.Call(ctx, "turn/interrupt", params, nil)
}

func (r *Runtime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	r.mu.Lock()
	p, rpc := r.pendingApprovals[approvalID], r.rpc
	if rpc == nil {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	}
	if p == nil || p.gen != r.rpcGen || p.inFlight || r.stopped {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "审批已失效")
	}
	expires := p.fact.Approval.ExpiresAtMs
	if expires > 0 && time.Now().UnixMilli() >= expires {
		r.startExpiryLocked(p)
		r.mu.Unlock()
		r.emitExpiredApproval(p)
		return model.NewError(model.ErrorCodeConflict, "审批已过期")
	}
	p.inFlight, p.cancel = true, cancel
	r.mu.Unlock()
	decStr := "decline"
	switch decision.Action {
	case model.ApprovalActionApproveOnce:
		decStr = "accept"
	case model.ApprovalActionApproveSession:
		decStr = "acceptForSession"
	case model.ApprovalActionReject:
		decStr = "decline"
	}
	err := rpc.Respond(ctx, p.id, map[string]any{"decision": decStr}, nil, func() error {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.pendingApprovals[approvalID] != p || r.rpc != rpc || r.rpcGen != p.gen || r.stopped || expires > 0 && time.Now().UnixMilli() >= expires {
			return model.NewError(model.ErrorCodeConflict, "审批已失效")
		}
		// Once admitted to stdin, the write result decides the outcome.
		p.writing, p.cancel = true, nil
		return nil
	})
	r.mu.Lock()
	expired := err != nil && expires > 0 && time.Now().UnixMilli() >= expires
	owned := r.pendingApprovals[approvalID] == p
	detachedWrite := !owned && p.writing
	p.writing, p.cancel = false, nil
	timedOut := errors.Is(err, context.DeadlineExceeded)
	if owned {
		switch {
		case err == nil:
			r.removeApprovalLocked(p)
		case expired || timedOut:
			r.startExpiryLocked(p)
		default:
			p.inFlight = false
		}
	}
	r.mu.Unlock()
	if detachedWrite && err != nil || owned && (expired || timedOut) {
		r.emitExpiredApproval(p)
	}
	if expired {
		return model.NewError(model.ErrorCodeConflict, "审批已过期")
	}
	return err
}

func (r *Runtime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return driver.HistoryPageResult{}, err
	}
	var resp struct {
		Thread struct {
			Turns []struct {
				ID    string          `json:"id"`
				Items []codexWireItem `json:"items"`
			} `json:"turns"`
		} `json:"thread"`
	}
	if err := rpc.Call(ctx, "thread/read", map[string]any{
		"threadId":     req.NativeID,
		"includeTurns": true,
	}, &resp); err != nil {
		return driver.HistoryPageResult{}, err
	}
	now := time.Now().UnixMilli()
	var all []model.Item
	for _, turn := range resp.Thread.Turns {
		for _, wi := range turn.Items {
			all = append(all, convertCodexWireItem(turn.ID, wi, model.ItemStatusCompleted, now)...)
		}
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 60
	}
	end := len(all)
	if req.BeforeCursor != "" {
		var c int
		if _, err := fmt.Sscanf(req.BeforeCursor, "%d", &c); err == nil && c >= 0 && c < end {
			end = c
		}
	}
	start := end - limit
	if start < 0 {
		start = 0
	}
	out := driver.HistoryPageResult{Items: append([]model.Item(nil), all[start:end]...)}
	if start > 0 {
		out.HasMore = true
		out.NextCursor = fmt.Sprintf("%d", start)
	}
	return out, nil
}

type codexWireItem struct {
	ID               string   `json:"id"`
	Type             string   `json:"type"`
	Text             string   `json:"text"`
	Command          string   `json:"command"`
	Cwd              string   `json:"cwd"`
	ExitCode         *int32   `json:"exitCode"`
	AggregatedOutput string   `json:"aggregatedOutput"`
	Summary          []string `json:"summary"`
	Content          []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Changes []struct {
		Path string `json:"path"`
		Kind string `json:"kind"`
		Diff string `json:"diff"`
	} `json:"changes"`
}

func convertCodexWireItem(turnID string, wi codexWireItem, status model.ItemStatus, now int64) []model.Item {
	switch wi.Type {
	case "userMessage":
		text := wi.Text
		if text == "" {
			var parts []string
			for _, c := range wi.Content {
				if c.Text != "" {
					parts = append(parts, c.Text)
				}
			}
			text = strings.Join(parts, "\n")
		}
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindUserMessage, Status: status,
			Text: text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "reasoning":
		text := wi.Text
		if text == "" && len(wi.Summary) > 0 {
			text = strings.Join(wi.Summary, "\n")
		}
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindThinking, Status: status,
			Text: text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "commandExecution":
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindTerminalOutput, Status: status,
			Text: wi.Command,
			Terminal: &model.TerminalOutputData{
				CommandLine: wi.Command,
				Cwd:         wi.Cwd,
				ExitCode:    wi.ExitCode,
				ChunkText:   wi.AggregatedOutput,
			},
			StartedAtMs: now, UpdatedAtMs: now,
		}}
	case "fileChange":
		if len(wi.Changes) == 0 {
			return nil
		}
		out := make([]model.Item, 0, len(wi.Changes))
		for idx, ch := range wi.Changes {
			ct := model.FileChangeTypeModify
			switch strings.ToLower(ch.Kind) {
			case "add", "create":
				ct = model.FileChangeTypeCreate
			case "delete", "remove":
				ct = model.FileChangeTypeDelete
			case "rename":
				ct = model.FileChangeTypeRename
			}
			out = append(out, model.Item{
				ItemID: fmt.Sprintf("%s-fc%d", wi.ID, idx), TurnID: turnID,
				Kind: model.ItemKindFileDiff, Status: status, Text: ch.Path,
				FileDiff: &model.FileDiffData{
					FilePath:    ch.Path,
					ChangeType:  ct,
					UnifiedDiff: ch.Diff,
				},
				StartedAtMs: now, UpdatedAtMs: now,
			})
		}
		return out
	default:
		return []model.Item{{
			ItemID: wi.ID, TurnID: turnID, Kind: model.ItemKindMarkdown, Status: status,
			Text: wi.Text, StartedAtMs: now, UpdatedAtMs: now,
		}}
	}
}

func buildCodexInput(text string, atts []model.AttachmentRef) ([]map[string]any, error) {
	var files []map[string]string
	for _, a := range atts {
		if strings.TrimSpace(a.FilePath) == "" {
			return nil, model.NewError(model.ErrorCodeInvalidArgument, "附件路径缺失")
		}
		if !a.IsImage {
			files = append(files, map[string]string{"filename": a.Filename, "path": a.FilePath})
		}
	}
	if len(files) > 0 {
		block, _ := json.Marshal(files)
		text += "\n\n<attachments>\n" + string(block) + "\n</attachments>"
	}
	var items []map[string]any
	if strings.TrimSpace(text) != "" {
		items = append(items, map[string]any{"type": "text", "text": text})
	}
	for _, a := range atts {
		if a.IsImage && a.FilePath != "" {
			items = append(items, map[string]any{"type": "localImage", "path": a.FilePath})
		}
	}
	if len(items) == 0 {
		items = append(items, map[string]any{"type": "text", "text": text})
	}
	return items, nil
}

func classifyErrorMessage(msg string) string {
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "usage limit") || strings.Contains(low, "rate limit") || strings.Contains(low, "429") || strings.Contains(low, "quota"):
		return "quota"
	case strings.Contains(low, "401") || strings.Contains(low, "unauthorized") || strings.Contains(low, "login") || strings.Contains(low, "auth"):
		return "auth"
	case strings.Contains(low, "encrypted") || strings.Contains(low, "account_scoped") || strings.Contains(low, "403") || strings.Contains(low, "400"):
		return "scope"
	case strings.Contains(low, "timeout") || strings.Contains(low, "temporarily") || strings.Contains(low, "502") || strings.Contains(low, "503"):
		return "transient"
	default:
		return "fatal"
	}
}

func classifyCodexError(err error) error {
	if err == nil {
		return nil
	}
	cls := classifyErrorMessage(err.Error())
	switch cls {
	case "quota":
		return model.NewError(model.ErrorCodeQuotaExhausted, err.Error())
	case "auth":
		return model.NewError(model.ErrorCodeAccountAuthRequired, err.Error())
	default:
		return err
	}
}

func normalizeEpochMs(v, fallback int64) int64 {
	if v <= 0 {
		return fallback
	}
	if v < 1e12 {
		return v * 1000
	}
	return v
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

type sessionPolicy struct {
	ApprovalPolicy any
	Sandbox        any
	SandboxPolicy  any
}

func (r *Runtime) recordPolicy(id string, gen uint64, p sessionPolicy) {
	if id == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rpcGen != gen {
		return
	}
	if r.policies == nil {
		r.policies = make(map[string][2]string)
	}
	var v [2]string
	if s, ok := p.ApprovalPolicy.(string); ok {
		v[0] = s
	}
	for _, raw := range []any{p.Sandbox, p.SandboxPolicy} {
		if m, ok := raw.(map[string]any); ok {
			raw = m["type"]
		}
		if s, ok := raw.(string); ok {
			v[1] = s
		}
	}
	r.policies[id] = v
}
