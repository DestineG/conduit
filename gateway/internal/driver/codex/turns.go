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
	var resp struct {
		Account *struct {
			Type          string `json:"type"`
			Email         string `json:"email"`
			PlanType      string `json:"planType"`
			WorkspaceName string `json:"workspaceName"`
		} `json:"account"`
		RequiresOpenaiAuth bool `json:"requiresOpenaiAuth"`
	}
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
		return r.driver.ColdDiscover(ctx, r.env)
	}
	var resp struct {
		Data []struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Cwd            string `json:"cwd"`
			ForkedFromID   string `json:"forkedFromId"`
			ParentThreadID string `json:"parentThreadId"`
			CreatedAt      int64  `json:"createdAt"`
			UpdatedAt      int64  `json:"updatedAt"`
		} `json:"data"`
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := rpc.Call(callCtx, "thread/list", map[string]any{"limit": 80}, &resp); err != nil {
		return r.driver.ColdDiscover(ctx, r.env)
	}

	now := time.Now().UnixMilli()
	caps := r.driver.Capabilities()
	out := make([]model.FactSessionDiscovered, 0, len(resp.Data))
	for _, th := range resp.Data {
		if th.ID == "" {
			continue
		}
		sid := CanonicalSessionID(th.ID)
		r.mu.Lock()
		r.threadToSession[th.ID] = sid
		r.mu.Unlock()

		cwd := th.Cwd
		forked := th.ForkedFromID
		var accountScoped *bool
		if cwd == "" || forked == "" {
			if rm, err := FindRolloutByThreadID(r.homeDir, th.ID); err == nil {
				if cwd == "" {
					cwd = rm.Cwd
				}
				if forked == "" {
					forked = rm.ForkedFromID
				}
				accountScoped = rm.AccountScoped
			}
		}
		kind := model.SessionKindUser
		if forked != "" || th.ParentThreadID != "" {
			kind = model.SessionKindBranch
		}
		createdMs := normalizeEpochMs(th.CreatedAt, now)
		updatedMs := normalizeEpochMs(th.UpdatedAt, createdMs)
		title := th.Title
		if title == "" {
			title = th.ID
		}
		out = append(out, model.FactSessionDiscovered{
			FactMeta:           model.FactMeta{SID: sid, TsMs: now},
			AgentID:            AgentID,
			AccountID:          r.env.AccountID,
			NativeID:           th.ID,
			Title:              title,
			WorkspaceRoot:      cwd,
			Origin:             model.SessionOriginAttached,
			Kind:               kind,
			ParentNativeID:     th.ParentThreadID,
			ForkedFromID:       forked,
			Capabilities:       &caps,
			CreatedAtMs:        createdMs,
			UpdatedAtMs:        updatedMs,
			HasOlderHistory:    true,
			AccountScoped:      accountScoped,
			TitleAuthoritative: true,
		})
	}
	return out, nil
}

func (r *Runtime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	if strings.HasPrefix(req.WorkspaceID, "agy-project:") || strings.HasPrefix(req.WorkspaceRoot, "agy-project:") {
		return driver.CreateSessionResult{}, model.NewError(model.ErrorCodeInvalidArgument, "Codex 不支持 Antigravity 虚拟项目")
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
		switch sv.Key {
		case "approval_policy":
			params["approvalPolicy"] = sv.Value
		case "sandbox_mode":
			params["sandbox"] = sv.Value
		}
	}
	var resp struct {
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
		SessionID:     CanonicalSessionID(tid),
		NativeID:      tid,
		Title:         title,
		WorkspaceRoot: firstNonEmpty(resp.Thread.Cwd, resp.Cwd, req.WorkspaceRoot),
		Capabilities:  r.driver.Capabilities(),
		Model:         ms,
	}, nil
}

func (r *Runtime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	input, err := buildCodexInput(req.Text, req.Attachments)
	if err != nil {
		return "", err
	}
	rpc, err := r.acquireRPC(ctx)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	if r.rpcGen != rpc.gen {
		r.mu.Unlock()
		return "", model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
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
	_ = rpc.Call(ctx, "thread/resume", map[string]any{"threadId": req.NativeID}, nil)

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
		return "", classifyCodexError(err)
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
	r.mu.Lock()
	reqID, ok := r.pendingApprovals[approvalID]
	delete(r.pendingApprovals, approvalID)
	rpc := r.rpc
	r.mu.Unlock()
	if rpc == nil {
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	}
	if !ok {
		return model.NewError(model.ErrorCodeConflict, "审批已失效")
	}
	decStr := "decline"
	switch decision.Action {
	case model.ApprovalActionApproveOnce:
		decStr = "accept"
	case model.ApprovalActionApproveSession:
		decStr = "acceptForSession"
	case model.ApprovalActionReject:
		decStr = "decline"
	}
	return rpc.Respond(reqID, map[string]any{"decision": decStr}, nil)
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
