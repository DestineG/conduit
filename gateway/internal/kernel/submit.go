package kernel

import (
	"context"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type SubmitInputParams struct {
	CmdID          string
	IdempotencyKey string
	SessionID      string
	NewSession     *NewSessionParams
	Text           string
	BlobIDs        []string
	Mode           model.SubmitInputMode
	BaseDraftRev   uint64
	ClearDraft     bool
	DeviceID       string
	SkipUserItem   bool
}

type NewSessionParams struct {
	AgentID       string
	WorkspaceID   string
	WorkspaceRoot string

	Title         string
	InitialConfig model.SessionConfig
}

type SubmitInputResult struct {
	Disposition   model.SubmitDisposition
	SessionID     string
	TurnID        string
	QueueItemID   string
	QueuePosition int32
	AppliedRev    uint64
	Queue         model.QueueState
	Draft         model.SessionDraft
	Downgraded    bool
}

func (k *Kernel) submitInput(ctx context.Context, p SubmitInputParams, call *createCall) (*SubmitInputResult, error) {
	if p.NewSession != nil {
		if len(p.BlobIDs) > 0 {
			return nil, createError(model.NewError(model.ErrorCodeInvalidArgument, "请先创建会话，再上传附件"), true)
		}
		if p.Mode == model.SubmitInputModeSteer {
			if drv, ok := k.agents.Driver(p.NewSession.AgentID); ok && !drv.Capabilities().Steer {
				return nil, createError(model.NewError(model.ErrorCodeUnsupported, "this agent does not support mid-turn steer"), true)
			}
		}
		actor, dispatched, err := k.createManagedSession(ctx, *p.NewSession, p.Text, call)
		if err != nil {
			return nil, err
		}
		result, err := k.submitToActor(ctx, actor, p, dispatched)
		return result, createError(err, false)
	}
	actor, ok := k.getActor(p.SessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found: "+p.SessionID)
	}
	return k.submitToActor(ctx, actor, p, false)
}

func (k *Kernel) submitToActor(ctx context.Context, actor *SessionActor, p SubmitInputParams, dispatched bool) (*SubmitInputResult, error) {
	now := k.clk.NowMs()
	if dispatched {
		return k.recordInitialTurn(actor, p.Text)
	}
	if err := k.lockForSubmit(actor); err != nil {
		return nil, err
	}
	atts, err := k.resolveAttachmentRefs(actor.state.Record.SessionID, p.BlobIDs)
	if err != nil {
		actor.mu.Unlock()
		return nil, err
	}
	mode := p.Mode
	if mode == model.SubmitInputModeUnspecified {
		mode = model.SubmitInputModeAuto
	}

	caps := actor.state.Record.Capabilities

	// #520 N7: Pre-validate BEFORE clearing draft so rejected submissions NEVER lose draft text!
	if !CanEnqueue(actor.state) {
		reason := firstNonEmpty(actor.state.Record.ReadonlyHint, "只读会话，不支持发送消息")
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeUnsupported, reason)
	}
	if mode == model.SubmitInputModeSteer && !caps.Steer {
		actor.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeUnsupported, "this agent does not support mid-turn steer")
	}

	if mode == model.SubmitInputModeDispatchNow && !CanAcceptForegroundTurn(actor.state) {
		reason := firstNonEmpty(ComputeActionBlockReason(actor.state), "当前状态无法立即发送")
		actor.mu.Unlock()
		return nil, &model.DomainError{Code: model.ErrorCodeConflict, Message: reason, PreEffect: p.NewSession == nil}
	}

	sid := actor.state.Record.SessionID

	// Only a single unambiguous plain-text request can consume AUTO.
	// Clear draft ONLY AFTER RespondInput RPC succeeds so failed replies never lose draft text!
	if id := uniqueTextRequest(actor.state); mode == model.SubmitInputModeAuto && id != "" && len(p.BlobIDs) == 0 {
		actor.mu.Unlock()
		_, _, rErr := k.RespondInput(ctx, sid, id, p.Text)
		if rErr == errNoResponder {
			// A misdeclared capability cannot authorize a send or discard the draft.
			p.NewSession = nil
			p.SessionID = sid
			p.Mode = model.SubmitInputModeEnqueue
			p.ClearDraft = false
			return k.SubmitInput(ctx, p)
		}
		if rErr != nil {
			return nil, rErr
		}
		if err := k.lockForSubmit(actor); err != nil {
			return nil, err
		}
		if nextDraft, cleared := ClearDraftOnSubmit(actor.state.Draft, p.ClearDraft, p.BaseDraftRev, p.DeviceID, p.Text, now); cleared {
			actor.state.Draft = nextDraft
			_ = k.st.SaveDraft(&nextDraft)
		}
		draftCopy := actor.state.Draft
		qCopy := actor.state.Queue
		qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
		actor.appendEventsLocked([]model.SessionEvent{{
			TsMs:        now,
			Kind:        model.EventDetailPatch,
			DetailPatch: &model.SessionDetailPatch{Draft: &draftCopy},
		}})
		row := BuildSessionRow(actor.state)
		rev := k.proj.UpsertSessionRow(row, caps.SendMessage, true)
		actor.mu.Unlock()
		return &SubmitInputResult{
			Disposition: model.SubmitDispositionInputAnswered,
			SessionID:   sid,
			AppliedRev:  rev,
			Queue:       qCopy,
			Draft:       draftCopy,
		}, nil
	}

	// Failed queue writes must leave the previous error visible.
	clearAttention := func() {
		actor.state.AttentionFlags &^= model.AttentionError
		actor.state.AttentionSummary = ""
	}
	downgraded := false

	// #534/#535: Handle explicit STEER OR AUTO direct steer (when queue is empty & unpaused & CanSteer)!
	// Draft is cleared ONLY AFTER steerSync succeeds so timeouts/errors NEVER lose draft text!
	tryDirectSteer := mode == model.SubmitInputModeSteer ||
		(mode == model.SubmitInputModeAuto && canAutoSteer(actor.state))
	if tryDirectSteer {
		clearAttention()
		if !CanSteer(actor.state) {
			mode = model.SubmitInputModeAuto
			downgraded = true
		} else {
			nativeTurnID := actor.state.Foreground.NativeTurnID
			turnID := actor.state.Foreground.TurnID
			foregroundGen := actor.state.ForegroundGen
			nativeID := actor.state.Record.NativeID
			sourceID := actor.state.Record.SourceID
			cfg := actor.state.Record.ActiveConfig
			isLifecycle := caps.TurnLifecycleEvents
			actor.mu.Unlock()

			qCopy, draftOut, rev, shouldDowngrade, sErr := k.steerSync(ctx, actor, foregroundGen, sourceID, nativeID, nativeTurnID, turnID, p.Text, atts, cfg, isLifecycle, nil, mode, p.ClearDraft, p.BaseDraftRev, p.DeviceID, p.SkipUserItem, now)
			if sErr != nil {
				return nil, sErr
			}
			if !shouldDowngrade {
				return &SubmitInputResult{
					Disposition: model.SubmitDispositionSteered,
					SessionID:   sid,
					TurnID:      firstNonEmpty(nativeTurnID, turnID),
					AppliedRev:  rev,
					Queue:       qCopy,
					Draft:       draftOut,
				}, nil
			}
			// Explicit Conflict/Unsupported (e.g. turn just ended): atomically downgrade to AUTO.
			mode = model.SubmitInputModeAuto
			downgraded = true
			if err := k.lockForSubmit(actor); err != nil {
				return nil, err
			}
		}
	}

	// Handle INTERRUPT_AND_SEND (#520 N3 + #535 synchronous cancelTurnSync).
	if mode == model.SubmitInputModeInterruptAndSend {
		clearAttention()
		if !HardGate(actor.state) || len(actor.state.PendingApprovals) > 0 || len(actor.state.PendingInputs) > 0 {
			mode = model.SubmitInputModeEnqueue
			downgraded = true
		} else if CanAcceptForegroundTurn(actor.state) {
			if nextDraft, cleared := ClearDraftOnSubmit(actor.state.Draft, p.ClearDraft, p.BaseDraftRev, p.DeviceID, p.Text, now); cleared {
				actor.state.Draft = nextDraft
				_ = k.st.SaveDraft(&nextDraft)
			}
			draftCopy := actor.state.Draft
			dr, dErr := k.beginDispatchLocked(actor, dispatchSpec{
				Text:         p.Text,
				Attachments:  atts,
				Draft:        &draftCopy,
				SkipUserItem: p.SkipUserItem,
			}, now)
			if dErr != nil {
				actor.mu.Unlock()
				return nil, dErr
			}
			rev := k.proj.UpsertSessionRow(dr.Row, dr.CanSend, true)
			actor.mu.Unlock()
			go k.dispatchTurnEffect(actor, dr)
			return &SubmitInputResult{
				Disposition: model.SubmitDispositionDispatching,
				SessionID:   sid,
				TurnID:      dr.TurnID,
				AppliedRev:  rev,
				Queue:       dr.Queue,
				Draft:       draftCopy,
			}, nil
		} else if CanInterruptAndSend(actor.state) || actor.state.Foreground.Kind == FGCancelling {
			// If the original turn ends during cancellation, the replacement
			// can reserve dispatch before this call receives its reply.
			item, attempt, sourceID, nativeID, nativeTurnID, saveErr := k.enqueueCancelThenDispatchLocked(actor, "", p.Text, atts, p.DeviceID, nil, now)
			if saveErr != nil {
				actor.mu.Unlock()
				return nil, saveErr
			}
			if attempt != nil && p.ClearDraft {
				if draft, ok := ClearDraftOnSubmit(actor.state.Draft, true, p.BaseDraftRev, p.DeviceID, p.Text, now); ok {
					attempt.draft = &draft
				}
			}
			row := BuildSessionRow(actor.state)
			canSend := caps.SendMessage
			cancelSaved := actor.state.Foreground.Saved
			agentID := actor.state.Record.AgentID
			k.proj.UpsertSessionRow(row, canSend, true)
			actor.mu.Unlock()
			if attempt != nil {
				if cErr := k.cancelTurnSync(ctx, actor, cancelSaved, agentID, sourceID, nativeID, nativeTurnID, attempt); cErr != nil {
					return nil, cErr
				}
			}
			if err := k.lockForSubmit(actor); err != nil {
				return nil, err
			}
			if attempt != nil {
				// A dispatch already committed its clear. Never clear another
				// draft written between that commit and the cancel reply.
				p.ClearDraft = p.ClearDraft && !attempt.dispatched
				attempt.draft = nil
			}
			if nextDraft, cleared := ClearDraftOnSubmit(actor.state.Draft, p.ClearDraft, p.BaseDraftRev, p.DeviceID, p.Text, now); cleared {
				if err := k.st.SaveDraft(&nextDraft); err != nil {
					// The interrupt was accepted. A retry could duplicate the send.
					k.logger.Printf("persist interrupt draft clear: %v", err)
				} else {
					actor.state.Draft = nextDraft
				}
			}
			draftCopy := actor.state.Draft
			qCopy := actor.state.Queue
			qCopy.Items = append([]model.QueueItem(nil), actor.state.Queue.Items...)
			actor.appendEventsLocked([]model.SessionEvent{{
				TsMs:        now,
				Kind:        model.EventDetailPatch,
				DetailPatch: &model.SessionDetailPatch{Draft: &draftCopy},
			}})
			actor.mu.Unlock()
			return &SubmitInputResult{
				Disposition:   model.SubmitDispositionQueued,
				SessionID:     sid,
				QueueItemID:   item.ItemID,
				QueuePosition: int32(item.Position),
				AppliedRev:    k.proj.CurrentRev(),
				Queue:         qCopy,
				Draft:         draftCopy,
			}, nil
		} else {
			mode = model.SubmitInputModeEnqueue
			downgraded = true
		}
	}

	// Clear draft atomically for DISPATCH_NOW / AUTO dispatch / ENQUEUE paths.
	if mode == model.SubmitInputModeAuto && (actor.state.AwaitingInputScan || len(actor.state.PendingInputs) > 0) {
		p.ClearDraft = false
	}
	// Prepare the resume and the draft clear without publishing either. A
	// rejected append must leave existing work paused and the draft intact.
	s := actor.state
	q := s.Queue
	resume := mode == model.SubmitInputModeAuto && q.Paused && s.QueuePausedBySystem &&
		!q.NeedsReview && s.AttentionFlags&model.AttentionNeedsConfirm == 0 && !s.RuntimeBlocked
	if resume {
		q.Paused, q.PausedBySystem, q.PausedForQuota = false, false, false
		q.PausedReason = ""
	}
	draftCopy, cleared := ClearDraftOnSubmit(s.Draft, p.ClearDraft, p.BaseDraftRev, p.DeviceID, p.Text, now)
	var draftUpdate *model.SessionDraft
	if cleared {
		draftUpdate = &draftCopy
	}
	if mode == model.SubmitInputModeDispatchNow || (mode == model.SubmitInputModeAuto && canAutoDispatchWithQueue(s, q)) {
		if resume {
			q.Version++
			if err := k.saveQueueWithDraftLocked(actor, q, draftUpdate); err != nil {
				actor.mu.Unlock()
				return nil, err
			}
		} else if cleared {
			if err := k.st.SaveDraft(draftUpdate); err != nil {
				actor.mu.Unlock()
				return nil, model.NewError(model.ErrorCodeInternal, "failed to persist draft")
			}
			s.Draft = draftCopy
		}
		dr, dErr := k.beginDispatchLocked(actor, dispatchSpec{
			QueueResumed: resume,
			Text:         p.Text,
			Attachments:  atts,
			Draft:        &draftCopy,
			SkipUserItem: p.SkipUserItem,
		}, now)
		if dErr != nil {
			actor.mu.Unlock()
			return nil, dErr
		}
		rev := k.proj.UpsertSessionRow(dr.Row, dr.CanSend, true)
		actor.mu.Unlock()
		go k.dispatchTurnEffect(actor, dr)
		return &SubmitInputResult{
			Disposition: model.SubmitDispositionDispatching,
			SessionID:   sid,
			TurnID:      dr.TurnID,
			AppliedRev:  rev,
			Queue:       dr.Queue,
			Draft:       draftCopy,
			Downgraded:  downgraded,
		}, nil
	}

	// Enqueue (explicit ENQUEUE, or AUTO when CanAutoDispatch == false).
	item := model.QueueItem{
		ItemID:          ids.NewPrefixed("qi"),
		SessionID:       sid,
		Position:        int64(len(actor.state.Queue.Items)),
		Text:            p.Text,
		Attachments:     atts,
		ConfigMode:      model.QueueConfigModeInherit,
		State:           model.QueueItemStateQueued,
		CreatedByDevice: p.DeviceID,
		CreatedAtMs:     now,
		UpdatedAtMs:     now,
	}

	q = cloneQueue(q)
	q.Items = append(q.Items, item)
	q.Version++
	if err := k.saveQueueWithDraftLocked(actor, q, draftUpdate); err != nil {
		actor.mu.Unlock()
		return nil, err
	}

	clearAttention()
	qCopy := cloneQueue(s.Queue)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Queue: &qCopy, Draft: &draftCopy},
	}})
	RefreshDerivedFlags(actor.state)
	actor.ensureDequeueScheduledLocked(now)
	row := BuildSessionRow(actor.state)
	canSend := caps.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return &SubmitInputResult{
		Disposition:   model.SubmitDispositionQueued,
		SessionID:     sid,
		QueueItemID:   item.ItemID,
		QueuePosition: int32(item.Position),
		AppliedRev:    rev,
		Queue:         qCopy,
		Draft:         draftCopy,
		Downgraded:    downgraded,
	}, nil
}

func (k *Kernel) createManagedSession(ctx context.Context, p NewSessionParams, prompt string, call *createCall) (_ *SessionActor, _ bool, err error) {
	preEffect := true
	defer func() { err = createError(err, preEffect) }()
	if strings.TrimSpace(prompt) == "" {
		return nil, false, model.NewError(model.ErrorCodeInvalidArgument, "首条指令不能为空")
	}
	if p.AgentID == "" {
		return nil, false, model.NewError(model.ErrorCodeInvalidArgument, "agent_id is required")
	}
	ws, err := k.resolveSelection(p.WorkspaceID, p.WorkspaceRoot)
	if err != nil {
		return nil, false, err
	}
	sourceID := k.agents.Standard(p.AgentID)
	release, err := k.reserve(sourceID)
	if err != nil {
		return nil, false, err
	}
	defer release()
	d, _ := k.source(sourceID)
	drv, ok := k.agents.Driver(p.AgentID)
	if !ok {
		return nil, false, model.NewError(model.ErrorCodeAgentUnavailable, "智能体不可用")
	}
	if caps := drv.Capabilities(); !caps.CreateSession || !caps.SendMessage {
		return nil, false, model.NewError(model.ErrorCodeUnsupported, "该智能体不支持创建并发送消息")
	}
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return nil, false, err
	}
	if err := validateInitialConfig(ctx, rt, ws.execRoot, p.InitialConfig); err != nil {
		return nil, false, err
	}
	title := strings.TrimSpace(p.Title)
	if title == "" {
		title = truncateTitle(prompt, 48)
	}
	preEffect = false
	if call != nil {
		if err := k.claimCreate(call); err != nil {
			return nil, false, err
		}
	}
	created, err := rt.CreateSession(ctx, driver.CreateSessionReq{
		Title:         title,
		WorkspaceRoot: ws.execRoot,
		WorkspaceID:   ws.driverID,
		WorkspaceKind: ws.Kind,
		InitialPrompt: prompt,
		InitialConfig: p.InitialConfig,
	})
	if err != nil {
		if call != nil && created.NativeID == "" && created.SessionID == "" && definiteCreateFailure(err) {
			if e := k.st.DeleteCreateClaim(call.key); e != nil {
				return nil, false, e
			}
		}
		return nil, false, err
	}
	if ws.execRoot == "" {
		ws.execRoot = created.WorkspaceRoot
	}
	if ws.WorkspaceID == "" && created.WorkspaceRoot != "" {
		if resolved := k.resolver.Resolve(created.WorkspaceRoot); resolved != nil {
			ws.Workspace = *resolved
		} else {
			ws.CanonicalPath = created.WorkspaceRoot
		}
	}
	if ws.WorkspaceID != "" && p.WorkspaceID == "" {
		if err := k.st.UpsertWorkspace(&ws.Workspace); err != nil {
			return nil, false, err
		}
		k.proj.SetWorkspace(ws.Workspace)
	}
	now := k.clk.NowMs()
	sid := firstNonEmpty(created.SessionID, p.AgentID+":"+created.NativeID)
	if existing, e := k.st.GetSession(sid); e == nil && existing.SourceID != sourceID {
		sid = sources.SessionID(p.AgentID, sourceID, created.NativeID)
	}
	cfg := p.InitialConfig
	if created.Model != nil && created.Model.ModelID != "" {
		resolved := *created.Model
		if resolved.ReasoningEffort == "" && cfg.Model != nil {
			resolved.ReasoningEffort = cfg.Model.ReasoningEffort
		}
		cfg.Model = &resolved
	}
	rec := model.SessionRecord{
		SessionID: sid,
		AgentID:   p.AgentID,
		SourceID:  sourceID, SessionGen: d.SessionGen, SourceLabel: d.Label,
		NativeID:      created.NativeID,
		WorkspaceID:   ws.WorkspaceID,
		WorkspaceRoot: ws.execRoot,
		Title:         firstNonEmpty(created.Title, title),
		Origin:        model.SessionOriginManaged,
		Kind:          model.SessionKindUser,
		ActiveConfig:  cfg,
		Capabilities:  created.Capabilities,
		CreatedAtMs:   now,
		UpdatedAtMs:   now,
	}
	actor, err := k.registerManagedSession(rec, ws.DisplayName)
	if err != nil {
		return nil, false, err
	}
	if call != nil {
		call.sessionID = sid
		if err := k.saveCreate(call, "created"); err != nil {
			call.keep = true
			k.logger.Printf("could not persist created session %s: %v", sid, err)
		}
	}
	return actor, created.InitialPromptDispatched, nil
}

func truncateTitle(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

// Discovery can run synchronously inside CreateSession. Serialize only the
// commit, leaving both the runtime RPC and the first turn outside bindingMu.
func (k *Kernel) registerManagedSession(rec model.SessionRecord, name string) (*SessionActor, error) {
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	sid := rec.SessionID
	conflict := model.NewError(model.ErrorCodeConflict, "created session binding changed")
	actor, ok := k.getActor(sid)
	if ok {
		actor.mu.Lock()
		defer actor.mu.Unlock()
		next := actor.state.Record
		if !k.currentActorLocked(actor) || next.AgentID != rec.AgentID || next.SourceID != rec.SourceID || next.NativeID != rec.NativeID {
			return nil, conflict
		}
		next.Origin, next.Kind = rec.Origin, rec.Kind
		next.WorkspaceID, next.WorkspaceRoot = rec.WorkspaceID, rec.WorkspaceRoot
		next.Title, next.ActiveConfig = rec.Title, rec.ActiveConfig
		next.Capabilities, next.ReadonlyHint, next.UpdatedAtMs = rec.Capabilities, rec.ReadonlyHint, rec.UpdatedAtMs
		if err := k.st.UpsertSession(&next); err != nil {
			return nil, err
		}
		actor.state.Record = next
	} else {
		if _, err := k.st.GetSession(sid); err == nil {
			return nil, conflict
		} else if err != store.ErrNotFound {
			return nil, err
		}
		var stub *SessionActor
		var stubID string
		existing, err := k.st.FindSessionByNative(rec.AgentID, rec.SourceID, rec.NativeID)
		if err != nil && err != store.ErrNotFound {
			return nil, err
		}
		if existing != nil {
			stubID = existing.SessionID
			stub, _ = k.getActor(stubID)
			if stub != nil {
				stub.mu.Lock()
			}
			if !k.isEmptyDiscoveryStub(existing, stub) {
				if stub != nil {
					stub.mu.Unlock()
				}
				return nil, conflict
			}
		}
		if err := k.st.RegisterManagedSession(&rec, stubID); err != nil {
			if stub != nil {
				stub.mu.Unlock()
			}
			return nil, err
		}
		if stub != nil {
			stub.state.Record.DeletedAtMs = rec.UpdatedAtMs
			k.retireStubAndUnlock(stubID, stub)
			k.proj.RemoveSessionRow(stubID)
		}
		actor = k.hydrateSession(rec, nil)
		actor.mu.Lock()
		defer actor.mu.Unlock()
	}
	actor.state.WorkspaceName = name
	actor.state.Hydrated = true
	actor.state.History = model.HistoryWindow{HasOlder: false}
	k.proj.UpsertSessionRow(BuildSessionRow(actor.state), rec.Capabilities.SendMessage, true)
	return actor, nil
}
