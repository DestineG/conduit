package kernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type workspaceSelection struct {
	model.Workspace
	driverID string
	execRoot string
}

// A driver's proof applies only to its own operation. Certify the entire
// create command only until we attempt the claim or the first native write.
func createError(err error, preEffect bool) error {
	if err == nil {
		return nil
	}
	de, ok := err.(*model.DomainError)
	if preEffect {
		if !errors.As(err, &de) {
			return &model.DomainError{Code: model.ErrorCodeInternal, Message: err.Error(), PreEffect: true}
		}
	} else if !ok || !de.PreEffect {
		return err
	}
	copied := *de
	copied.PreEffect = preEffect
	return &copied
}

func (k *Kernel) resolveSelection(id, root string) (workspaceSelection, error) {
	invalid := model.NewError(model.ErrorCodeInvalidArgument, "所选项目目录已失效，请重新选择")
	if id != "" {
		ws, err := k.st.GetWorkspace(id)
		if err != nil || ws.Hidden {
			return workspaceSelection{}, invalid
		}
		driverID := id
		// ResolveVirtual hashes the stable workspace ID and stores the native ID in canonical_path.
		if ws.Kind == model.WorkspaceKindVirtual && ws.CanonicalPath != "" {
			driverID = ws.CanonicalPath
		}
		if ws.Kind == model.WorkspaceKindVirtual {
			ws.CanonicalPath = ""
		} else if ws.CanonicalPath == "" {
			return workspaceSelection{}, invalid
		}
		return workspaceSelection{*ws, driverID, ws.CanonicalPath}, nil
	}

	if root != "" {
		root = strings.TrimSpace(root)
		cleanRoot := filepath.Clean(root)
		if info, err := os.Stat(cleanRoot); root == "" || err != nil || !info.IsDir() {
			return workspaceSelection{}, model.NewError(model.ErrorCodeInvalidArgument, "工作目录不存在或不是文件夹")
		}
		root = cleanRoot
		if ws := k.resolver.Resolve(root); ws != nil {
			return workspaceSelection{*ws, ws.WorkspaceID, root}, nil
		}
	}
	return workspaceSelection{execRoot: root, Workspace: model.Workspace{CanonicalPath: root}}, nil
}

func validateInitialConfig(ctx context.Context, rt driver.Runtime, root string, cfg model.SessionConfig) error {
	if cfg.Model == nil && len(cfg.Settings) == 0 {
		return nil
	}
	cat, err := rt.GetControlCatalog(ctx, "", root)
	if err != nil {
		return err
	}
	if cat == nil {
		return model.NewError(model.ErrorCodeAgentUnavailable, "无法获取智能体配置")
	}
	if m := cfg.Model; m != nil && cat.ModelReadOnlyReason == "" && len(cat.Models) > 0 {
		if err := model.ValidateModelSelection(cat.Models, m.ModelID, m.ReasoningEffort); err != nil {
			return err
		}
	}
	seen := make(map[string]bool)
	for _, sv := range cfg.Settings {
		allowed := false
		for _, d := range cat.Settings {
			if d.Key != sv.Key || d.Scope < model.ControlScopeCreateOnly || d.ReadOnlyReason != "" {
				continue
			}
			for _, o := range d.Options {
				if o.Value == sv.Value {
					allowed = true
					break
				}
			}
		}
		if !allowed || seen[sv.Key] {
			return model.NewError(model.ErrorCodeInvalidArgument, "不支持的初始设置: "+sv.Key)
		}
		seen[sv.Key] = true
	}
	return nil
}

func (k *Kernel) recordInitialTurn(actor *SessionActor, text string) (*SubmitInputResult, error) {
	now := k.clk.NowMs()
	actor.mu.Lock()
	dr, err := k.beginDispatchLocked(actor, dispatchSpec{Text: text}, now)
	if err != nil {
		actor.mu.Unlock()
		return nil, err
	}
	fg := &actor.state.Foreground
	fg.Kind = FGActive
	fg.Dispatched = true
	fg.NativeTurnID = dr.TurnID
	fg.DeadlineMs = 0
	fg.Reason = ""
	fg.LastEvidenceMs = now
	updatePhase(actor.state, now, &ReduceResult{})
	row := BuildSessionRow(actor.state)
	draft := actor.state.Draft
	rev := k.proj.UpsertSessionRow(row, dr.CanSend, true)
	actor.mu.Unlock()
	k.syncHotSessions()
	return &SubmitInputResult{SessionID: dr.SendReq.SessionID, Disposition: model.SubmitDispositionDispatching, TurnID: dr.TurnID, AppliedRev: rev, Queue: dr.Queue, Draft: draft}, nil
}

type createCall struct {
	// Owned by the command executor until first-turn settlement, including
	// the final receipt write even if the requesting client disconnects.
	releaseSource func()
	key           string
	done          chan struct{}
	payload       [32]byte
	sessionID     string
	result        *SubmitInputResult
	err           error
	keep          bool
}

func (c *createCall) release() {
	if c.releaseSource != nil {
		c.releaseSource()
		c.releaseSource = nil
	}
}

type createReceipt struct {
	Status    string             `json:"status"`
	Payload   [32]byte           `json:"payload"`
	SessionID string             `json:"sessionId,omitempty"`
	Result    *SubmitInputResult `json:"result,omitempty"`
}

func createKey(device, cmd string) string {
	identity, _ := json.Marshal([2]string{device, cmd})
	return fmt.Sprintf("create:%x", sha256.Sum256(identity))
}

func (k *Kernel) SubmitInput(ctx context.Context, p SubmitInputParams) (*SubmitInputResult, error) {
	return k.submitWithRecovery(ctx, p, false)
}

// RecoverCreate joins an in-flight creation or reads its receipt. A pending
// parent command must never authorize another native creation.
func (k *Kernel) RecoverCreate(ctx context.Context, p SubmitInputParams) (*SubmitInputResult, error) {
	return k.submitWithRecovery(ctx, p, true)
}

func (k *Kernel) submitWithRecovery(ctx context.Context, p SubmitInputParams, recoveryOnly bool) (*SubmitInputResult, error) {
	cmd := firstNonEmpty(p.CmdID, p.IdempotencyKey)
	if p.NewSession == nil || cmd == "" {
		if recoveryOnly {
			return nil, uncertainCreate()
		}
		return k.submitInput(ctx, p, nil)
	}
	key := createKey(p.DeviceID, cmd)
	p.CmdID, p.IdempotencyKey = "", ""
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	call := &createCall{key: key, done: make(chan struct{}), payload: sha256.Sum256(raw)}
	if value, loaded := k.creates.LoadOrStore(key, call); loaded {
		pending := value.(*createCall)
		if pending.payload != call.payload {
			return nil, model.NewError(model.ErrorCodeConflict, "该指令编号已用于其他请求")
		}
		call = pending
	} else {
		go k.runCreate(call, p, recoveryOnly)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-call.done:
		return call.result, call.err
	}
}

func (k *Kernel) runCreate(call *createCall, p SubmitInputParams, recoveryOnly bool) {
	defer close(call.done)
	defer call.release()
	defer func() {
		if recovered := recover(); recovered != nil {
			k.logger.Printf("panic during session creation for %s: %T", call.key, recovered)
			call.err = model.NewError(model.ErrorCodeInternal, "新建会话时发生内部错误")
		}
		if !call.keep {
			k.creates.Delete(call.key)
		}
	}()
	baseCtx := k.quota.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	execCtx, cancel := context.WithTimeout(baseCtx, 45*time.Second)
	defer cancel()
	cached, found, err := k.st.GetIdempotency(call.key)
	if err != nil {
		call.err = err
		return
	}
	if found {
		call.result, call.err = k.replayCreate(cached, call.payload)
		return
	}
	if recoveryOnly {
		call.err = uncertainCreate()
		return
	}
	call.result, call.err = k.submitInput(execCtx, p, call)
	if call.err == nil {
		err := k.saveCreate(call, "done")
		call.keep = err != nil
		if err != nil {
			k.logger.Printf("could not persist create receipt for %s: %v", call.sessionID, err)
		}
	}
}

func uncertainCreate() error {
	return model.NewError(model.ErrorCodeConflict, "上次新建会话结果未确认，请先检查会话列表后再重试")
}

func (k *Kernel) replayCreate(data []byte, payload [32]byte) (*SubmitInputResult, error) {
	var r createReceipt
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.Payload != payload {
		return nil, model.NewError(model.ErrorCodeConflict, "该指令编号已用于其他请求")
	}
	// Receipts written before staged creation only contained Payload and Result.
	if (r.Status == "done" || r.Status == "") && r.Result != nil {
		return r.Result, nil
	}
	if r.Status != "created" || r.SessionID == "" {
		return nil, uncertainCreate()
	}
	// A foreground turn could belong to a different command.
	return nil, model.NewError(model.ErrorCodeConflict,
		fmt.Sprintf("会话已创建（%s），但首条消息发送状态未确认，请先进入该会话确认后再发送", r.SessionID))
}

func (k *Kernel) claimCreate(call *createCall) error {
	data, err := json.Marshal(createReceipt{Status: "pending", Payload: call.payload})
	if err != nil {
		return err
	}
	ok, err := k.st.ClaimCreate(call.key, data, k.clk.NowMs())
	if err != nil {
		return err
	}
	if !ok {
		return uncertainCreate()
	}
	return nil
}

func (k *Kernel) saveCreate(call *createCall, status string) error {
	data, err := json.Marshal(createReceipt{Status: status, Payload: call.payload, SessionID: call.sessionID, Result: call.result})
	if err != nil {
		return err
	}
	return k.st.UpdateCreate(call.key, call.sessionID, data, k.clk.NowMs())
}

// Transport errors, timeouts and malformed replies do not prove the RPC failed.
func definiteCreateFailure(err error) bool {
	var de *model.DomainError
	if !errors.As(err, &de) {
		return false
	}
	switch de.Code {
	case model.ErrorCodeInvalidArgument, model.ErrorCodeUnsupported, model.ErrorCodeQuotaExhausted, model.ErrorCodeDesktopAuthRequired:
		return true
	}
	return false
}

func (k *Kernel) isEmptyDiscoveryStub(conflict *model.SessionRecord, a *SessionActor) bool {
	if conflict.Origin == model.SessionOriginManaged || conflict.HeadSeq != 0 || conflict.DetachedAtMs != 0 {
		return false
	}
	qs, err := k.st.LoadQueueState(conflict.SessionID)
	if err != nil || len(qs.Items) != 0 {
		return false
	}
	draft, err := k.st.GetDraft(conflict.SessionID)
	if err != nil || draft.Text != "" || len(draft.Attachments) != 0 {
		return false
	}
	if _, err := k.st.GetAnnotation(conflict.SessionID); err != store.ErrNotFound {
		return false
	}
	if a != nil {
		s := a.state
		return !a.hasPendingWritesLocked() && s.Record.Origin != model.SessionOriginManaged &&
			s.Record.HeadSeq == 0 &&
			s.Annotation == nil &&
			len(s.Items) == 0 &&
			len(s.Queue.Items) == 0 &&
			s.Draft.Text == "" &&
			len(s.Draft.Attachments) == 0 &&
			len(s.PendingApprovals) == 0 &&
			len(s.PendingInputs) == 0 &&
			len(s.ChildrenBusy) == 0 &&
			SlotFree(s) &&
			len(s.LiveTasks) == 0 &&
			len(s.ChildrenTasks) == 0
	}
	_, err = k.st.GetSessionSnapshot(conflict.SessionID)
	return err == store.ErrNotFound
}

// bindingMu excludes discovery. Mark the stub unavailable before releasing
// its lock so there is no writable gap before registry removal.
func (k *Kernel) retireStubAndUnlock(id string, stub *SessionActor) {
	k.retireLocked(stub)
	stub.mu.Unlock()
	k.unregisterRetired(id, stub)
	stub.Close()
}
