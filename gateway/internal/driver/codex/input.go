package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

type inputKey struct{ thread, item string }
type pendingInput struct {
	id       json.RawMessage
	input    model.PendingInput
	gen      uint64
	inFlight bool
}

func (r *Runtime) RespondInput(ctx context.Context, nativeID, requestID, answer string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	item, ok := strings.CutPrefix(requestID, fmt.Sprintf("rpc:%d:", r.rpcGen))
	if !ok {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "提问来自已结束的连接")
	}
	key := inputKey{nativeID, item}
	p := r.pendingInputs[key]
	rpc := r.rpc
	if p == nil || p.gen != r.rpcGen || p.inFlight || rpc == nil {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "待回答请求已失效或正在提交")
	}
	if p.input.ReplyMode != model.InputReplyModeText {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeUnsupported, "请在电脑端完成选择")
	}
	select {
	case <-rpc.Done():
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "Codex 已断开")
	default:
	}
	p.inFlight = true
	r.mu.Unlock()

	qid := p.input.Questions[0].ID
	err := rpc.Respond(p.id, map[string]any{"answers": map[string]any{qid: map[string][]string{"answers": {answer}}}}, nil)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pendingInputs[key] != p || r.rpc != rpc || p.gen != r.rpcGen {
		return model.NewError(model.ErrorCodeConflict, "请求已失效")
	}
	if err != nil {
		p.inFlight = false
		return err
	}
	delete(r.pendingInputs, key)
	return nil
}

func (r *Runtime) handleServerRequest(gen uint64, id json.RawMessage, method string, params json.RawMessage) {
	now := time.Now().UnixMilli()
	switch method {
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval", "item/permissions/requestApproval":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Command  string `json:"command"`
			Reason   string `json:"reason"`
		}
		_ = json.Unmarshal(params, &p)
		apID := ids.NewPrefixed("ap")
		r.mu.Lock()
		r.pendingApprovals[apID] = id
		r.mu.Unlock()
		kind := model.ApprovalKindShellExec
		title := "命令执行审批"
		if method == "item/fileChange/requestApproval" {
			kind = model.ApprovalKindFileWrite
			title = "文件修改审批"
		} else if method == "item/permissions/requestApproval" {
			kind = model.ApprovalKindGenericTool
			title = "权限申请审批"
		}
		r.emitFact(model.FactApprovalRequested{
			FactMeta: model.FactMeta{SID: r.resolveSessionID(p.ThreadID), TsMs: now},
			Approval: model.Approval{
				ApprovalID:  apID,
				SessionID:   r.resolveSessionID(p.ThreadID),
				TurnID:      p.TurnID,
				ToolCallID:  p.ItemID,
				Kind:        kind,
				RiskLevel:   model.RiskLevelMedium,
				Title:       title,
				Summary:     firstNonEmpty(p.Reason, p.Command),
				CommandLine: p.Command,
				State:       model.ApprovalStatePending,
				Version:     1,
				CreatedAtMs: now,
				ExpiresAtMs: now + r.driver.cfg.ApprovalTimeout.Milliseconds(),
				AllowedActions: []model.ApprovalAction{
					model.ApprovalActionApproveOnce,
					model.ApprovalActionApproveSession,
					model.ApprovalActionReject,
				},
			},
		})
	case "item/tool/requestUserInput":
		r.requestInput(gen, id, params, now)
	}
}

func (r *Runtime) requestInput(gen uint64, id, params json.RawMessage, now int64) {
	var req struct {
		ThreadID, TurnID, ItemID string
		Questions                []struct {
			ID, Header, Question                          string
			Options                                       []model.InputOption
			MultiSelectSnake                              bool `json:"multi_select"`
			IsOther, IsSecret, MultiSelect, IsMultiSelect bool
			MultiSnake                                    bool `json:"is_multi_select"`
		}
	}
	if json.Unmarshal(params, &req) != nil || req.ThreadID == "" || req.ItemID == "" {
		return
	}
	key := inputKey{req.ThreadID, req.ItemID}
	in := model.PendingInput{RequestID: fmt.Sprintf("rpc:%d:%s", gen, req.ItemID), TurnID: req.TurnID, CreatedAtMs: now, Source: model.InputSourceLiveRPC, Generation: gen, ReplyMode: model.InputReplyModeDesktopOnly, DesktopHint: "请在电脑端 Codex 完成选择", Incomplete: len(req.Questions) == 0}
	for i, q := range req.Questions {
		if i == 0 {
			in.Title = q.Header
			in.Summary = q.Question
		}
		for j := range q.Options {
			if q.Options[j].ID == "" {
				q.Options[j].ID = fmt.Sprintf("o%d", j)
			}
		}
		multi := q.MultiSelect || q.IsMultiSelect || q.MultiSnake || q.MultiSelectSnake
		if q.ID == "" || strings.TrimSpace(q.Question) == "" {
			in.Incomplete = true
		}
		if len(req.Questions) == 1 && !in.Incomplete && !multi && !q.IsSecret && !q.IsOther && len(q.Options) == 0 {
			in.ReplyMode = model.InputReplyModeText
			in.DesktopHint = ""
		}
		in.Questions = append(in.Questions, model.InputQuestion{ID: q.ID, Prompt: q.Question, MultiSelect: multi, Options: q.Options})
	}
	r.inputMu.Lock()
	defer r.inputMu.Unlock()
	r.mu.Lock()
	if gen != r.rpcGen || r.rpc == nil || r.stopped {
		r.mu.Unlock()
		return
	}
	select {
	case <-r.rpc.Done():
		r.mu.Unlock()
		return
	default:
	}
	if r.pendingInputs == nil {
		r.pendingInputs = make(map[inputKey]*pendingInput)
	}
	if _, exists := r.pendingInputs[key]; exists {
		r.mu.Unlock()
		return
	}
	r.pendingInputs[key] = &pendingInput{id: bytes.Clone(id), input: in, gen: gen}
	r.mu.Unlock()
	r.emitFact(model.FactInputRequested{FactMeta: model.FactMeta{SID: r.resolveSessionID(req.ThreadID), TsMs: now}, RequestID: in.RequestID, TurnID: in.TurnID, Input: in})
}
