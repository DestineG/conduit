package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

const replyTimeout = 15 * time.Second

type inputKey struct{ thread, item string }
type pendingApproval struct {
	id       json.RawMessage
	fact     model.FactApprovalRequested
	gen      uint64
	timer    *time.Timer
	cancel   context.CancelFunc
	writing  bool
	inFlight bool
}

func (r *Runtime) emitExpiredApproval(p *pendingApproval) {
	ap := p.fact.Approval
	ap.Version++
	ap.State = model.ApprovalStateExpired
	ap.ResolvedAtMs = time.Now().UnixMilli()
	meta := p.fact.FactMeta
	meta.TsMs = ap.ResolvedAtMs
	r.emitFact(model.FactApprovalResolved{FactMeta: meta, Approval: ap})
}

type pendingInput struct {
	id       json.RawMessage
	input    model.PendingInput
	cancel   context.CancelFunc
	gen      uint64
	inFlight bool
}

func (r *Runtime) RespondInput(ctx context.Context, nativeID, requestID, answer string) error {
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	suffix, currentGen := strings.CutPrefix(requestID, fmt.Sprintf("rpc:%d:", r.rpcGen))
	_, item, ok := strings.Cut(suffix, ":")
	if !currentGen || !ok {
		r.mu.Unlock()
		return model.NewError(model.ErrorCodeConflict, "提问来自已结束的连接")
	}
	key := inputKey{nativeID, item}
	p := r.pendingInputs[key]
	rpc := r.rpc
	if p == nil || p.input.RequestID != requestID || p.gen != r.rpcGen || p.inFlight || rpc == nil {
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
	p.cancel = cancel
	r.mu.Unlock()

	qid := p.input.Questions[0].ID
	err := rpc.Respond(ctx, p.id, map[string]any{"answers": map[string]any{qid: map[string][]string{"answers": {answer}}}}, nil, func() error {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.pendingInputs[key] != p || p.gen != r.rpcGen || r.rpc != rpc || r.stopped {
			return model.NewError(model.ErrorCodeConflict, "请求已失效")
		}
		p.cancel = nil
		return nil
	})
	r.mu.Lock()
	defer r.mu.Unlock()
	p.cancel = nil
	// A successful Respond passed the generation check at write admission.
	// Completion may already have retired or replaced this request.
	if err == nil {
		if r.pendingInputs[key] == p {
			delete(r.pendingInputs, key)
		}
		return nil
	}
	if ctx.Err() != nil {
		p.inFlight = false
		return ctx.Err()
	}
	if r.pendingInputs[key] != p || r.rpc != rpc || p.gen != r.rpcGen {
		return model.NewError(model.ErrorCodeConflict, "请求已失效")
	}
	p.inFlight = false
	return err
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
		r.inputMu.Lock()
		defer r.inputMu.Unlock()
		apID := ids.NewPrefixed("ap")
		kind := model.ApprovalKindShellExec
		title := "命令执行审批"
		if method == "item/fileChange/requestApproval" {
			kind = model.ApprovalKindFileWrite
			title = "文件修改审批"
		} else if method == "item/permissions/requestApproval" {
			kind = model.ApprovalKindGenericTool
			title = "权限申请审批"
		}
		fact := model.FactApprovalRequested{
			FactMeta: r.sessionMeta(p.ThreadID, now),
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
		}
		r.mu.Lock()
		if gen != r.rpcGen || r.rpc == nil || r.stopped {
			r.mu.Unlock()
			return
		}
		if r.pendingApprovals == nil {
			r.pendingApprovals = make(map[string]*pendingApproval)
		}
		ap := &pendingApproval{id: bytes.Clone(id), fact: fact, gen: gen}
		r.pendingApprovals[apID] = ap
		r.mu.Unlock()
		r.emitFact(fact)
		r.mu.Lock()
		if expires := fact.Approval.ExpiresAtMs; expires > 0 && r.pendingApprovals[apID] == ap {
			ap.timer = time.AfterFunc(time.Until(time.UnixMilli(expires)), func() { r.expireApproval(ap) })
		}
		r.mu.Unlock()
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
	decodeErr := json.Unmarshal(params, &req)
	rpc, err := r.snapshotRPC()
	if err != nil || rpc.gen != gen {
		return
	}
	reject := func(code int, reason string) {
		// This stdio connection has no desktop handler to take over. A terminal
		// error lets the planner recover without fabricating an answer.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := rpc.Respond(ctx, id, nil, &RPCError{Code: code, Message: reason}, nil); err != nil {
			r.disconnect(rpc.RPCClient, true)
			_ = rpc.Close()
		}
		if req.ThreadID == "" {
			log.Print(reason)
			return
		}
		r.emitFact(model.FactItemUpsert{FactMeta: r.sessionMeta(req.ThreadID, now), Item: model.Item{
			ItemID: ids.NewPrefixed("notice"), TurnID: req.TurnID, Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed, Text: reason, StartedAtMs: now, UpdatedAtMs: now,
		}})
	}
	if decodeErr != nil || strings.TrimSpace(req.ThreadID) == "" || strings.TrimSpace(req.ItemID) == "" || len(req.Questions) == 0 {
		reject(-32602, "Codex 提问格式无效，已拒绝请求，请重新发起单题文本提问")
		return
	}
	q := req.Questions[0]
	if len(req.Questions) != 1 || q.MultiSelect || q.IsMultiSelect || q.MultiSnake || q.MultiSelectSnake || q.IsSecret || q.IsOther || len(q.Options) > 0 {
		reject(-32601, "当前连接仅支持单题文本回答，已拒绝此提问，请改为单题文本输入")
		return
	}
	if strings.TrimSpace(q.ID) == "" || strings.TrimSpace(q.Question) == "" {
		reject(-32602, "Codex 提问缺少题目或标识，已拒绝请求")
		return
	}
	key := inputKey{req.ThreadID, req.ItemID}
	in := model.PendingInput{
		TurnID: req.TurnID, CreatedAtMs: now,
		Source: model.InputSourceLiveRPC, ExactResolution: true, Generation: gen, ReplyMode: model.InputReplyModeText,
		Title: q.Header, Summary: q.Question, Questions: []model.InputQuestion{{ID: q.ID, Prompt: q.Question}},
	}
	r.inputMu.Lock()
	r.mu.Lock()
	if r.rpc != rpc.RPCClient || gen != r.rpcGen || r.stopped {
		r.mu.Unlock()
		r.inputMu.Unlock()
		return
	}
	if r.pendingInputs == nil {
		r.pendingInputs = make(map[inputKey]*pendingInput)
	}
	if old, exists := r.pendingInputs[key]; exists {
		r.mu.Unlock()
		r.inputMu.Unlock()
		if !bytes.Equal(old.id, id) {
			reject(-32602, "同一提问已有待处理请求，已拒绝重复请求")
		}
		return
	}
	defer r.inputMu.Unlock()
	// A later turn can reuse the same thread and item on this connection.
	// Only the full ID identifies the prompt that the user actually saw.
	in.RequestID = fmt.Sprintf("rpc:%d:%s:%s", gen, ids.NewUUID(), req.ItemID)
	// Bind an unkeyed question at publication. An older turn may
	// complete while the new question is still answerable.
	if owner := r.turnOwners[req.ThreadID]; in.TurnID == "" && owner != nil {
		in.TurnID = owner.latest
	}
	r.pendingInputs[key] = &pendingInput{id: bytes.Clone(id), input: in, gen: gen}
	r.mu.Unlock()
	r.emitFact(model.FactInputRequested{FactMeta: r.sessionMeta(req.ThreadID, now), RequestID: in.RequestID, TurnID: in.TurnID, Input: in})
}

func (r *Runtime) LiveInputs(id string) []model.PendingInput {
	r.mu.Lock()
	defer r.mu.Unlock()
	var inputs []model.PendingInput
	if r.rpc != nil && !r.stopped {
		for key, in := range r.pendingInputs {
			if key.thread == id && in.gen == r.rpcGen && !in.inFlight && in.input.RequestID != "" {
				inputs = append(inputs, in.input)
			}
		}
	}
	return inputs
}

func (r *Runtime) LiveApprovals(id string) []model.Approval {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped || r.rpc == nil {
		return nil
	}
	now := time.Now().UnixMilli()
	var live []model.Approval
	for _, p := range r.pendingApprovals {
		ap := p.fact.Approval
		if p.gen == r.rpcGen && p.fact.NativeID == id && !p.inFlight && !p.writing &&
			ap.State == model.ApprovalStatePending && (ap.ExpiresAtMs == 0 || ap.ExpiresAtMs > now) {
			live = append(live, ap)
		}
	}
	return live
}
