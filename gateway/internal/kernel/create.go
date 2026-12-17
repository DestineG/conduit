package kernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type workspaceSelection struct {
	model.Workspace
	driverID string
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
		if strings.HasPrefix(ws.CanonicalPath, "agy-project:") {
			driverID = ws.CanonicalPath
		}
		if ws.Kind == model.WorkspaceKindVirtual || strings.HasPrefix(driverID, "agy-project:") {
			ws.CanonicalPath = ""
		} else if ws.CanonicalPath == "" {
			return workspaceSelection{}, invalid
		}
		return workspaceSelection{*ws, driverID}, nil
	}
	if strings.HasPrefix(strings.TrimSpace(root), "agy-project:") {
		return workspaceSelection{}, invalid
	}
	if root != "" {
		if ws := k.resolver.Resolve(root); ws != nil {
			return workspaceSelection{*ws, ws.WorkspaceID}, nil
		}
	}
	return workspaceSelection{Workspace: model.Workspace{CanonicalPath: root}}, nil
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
	if m := cfg.Model; m != nil {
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
	actor.mu.Unlock()
	rev := k.proj.UpsertSessionRow(row, dr.CanSend, true)
	k.syncHotSessions()
	return &SubmitInputResult{SessionID: dr.SendReq.SessionID, Disposition: model.SubmitDispositionDispatching, TurnID: dr.TurnID, AppliedRev: rev, Queue: dr.Queue, Draft: draft}, nil
}

type createCall struct {
	done    chan struct{}
	payload [32]byte
	result  *SubmitInputResult
	err     error
}
type createReceipt struct {
	Payload [32]byte
	Result  *SubmitInputResult
}

func (k *Kernel) SubmitInput(ctx context.Context, p SubmitInputParams) (*SubmitInputResult, error) {
	cmd := firstNonEmpty(p.CmdID, p.IdempotencyKey)
	if p.NewSession == nil || cmd == "" {
		return k.submitInput(ctx, p)
	}
	identity, _ := json.Marshal([2]string{p.DeviceID, cmd})
	key := fmt.Sprintf("create:%x", sha256.Sum256(identity))
	p.CmdID, p.IdempotencyKey = "", ""
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	call := &createCall{done: make(chan struct{}), payload: sha256.Sum256(raw)}
	conflict := model.NewError(model.ErrorCodeConflict, "该指令编号已用于其他请求")
	if value, loaded := k.creates.LoadOrStore(key, call); loaded {
		pending := value.(*createCall)
		if pending.payload != call.payload {
			return nil, conflict
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-pending.done:
			return pending.result, pending.err
		}
	}
	defer close(call.done)
	cached, found, err := k.st.GetIdempotency(key)
	if err != nil {
		call.err = err
	} else if found {
		var receipt createReceipt
		if err := json.Unmarshal(cached, &receipt); err != nil {
			call.err = err
		} else if receipt.Payload != call.payload {
			call.err = conflict
		} else {
			call.result = receipt.Result
		}
	} else {
		call.result, call.err = k.submitInput(ctx, p)
		if call.err == nil {
			data, err := json.Marshal(createReceipt{call.payload, call.result})
			if err != nil || k.st.SaveIdempotency(key, call.result.SessionID, "create", data, k.clk.NowMs()) != nil {
				// Keep a successful native creation available for retries if storage failed.
				k.logger.Printf("could not persist create receipt for %s", call.result.SessionID)
				return call.result, nil
			}
		}
	}
	k.creates.Delete(key)
	return call.result, call.err
}
