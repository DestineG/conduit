package kernel

import (
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
)

// Let completion overtake an accepted write reply. A fresh reconciliation
// sees the old, draft-free top-level session missing from the current view.
func TestS4R15ReconcileDuringReply(t *testing.T) {
	for _, route := range []string{"steer", "answer", "control"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r14Caps()
			k, rt, clk, st := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			f.AllowRevive = true
			f.NativeID = "01946a62-1978-7085-8f52-973a036ba577"
			k.IngestFact(f)
			clk.Advance(time.Minute)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			a, _ := k.getActor("s")
			rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
				return map[string]driver.ReconcileResult{f.NativeID: {Action: driver.ReconcileDetach}}
			}
			var disable error
			var active int
			var detached int64
			callback := func() error {
				s4r14Finish(k, f.FactMeta)
				a.mu.Lock()
				active = a.inFlightWrites
				a.mu.Unlock()
				if route != "control" {
					k.reconcileTopLevelSnapshot(model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs(), AgentID: "inv", SourceID: rt.accID}}, &reconcileSlot{}, 0)
				}
				rec, e := st.GetSession("s")
				if e != nil {
					t.Fatal(e)
				}
				detached = rec.DetachedAtMs
				disable = s4r14Toggle(t, k, rt.accID, false)
				return nil
			}
			want := model.SubmitDispositionSteered
			if route == "answer" {
				s4r14Ask(k, f.FactMeta, 1)
				rt.onRespond = callback
				want = model.SubmitDispositionInputAnswered
			} else {
				k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, callback})
			}
			out, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: "once", DeviceID: "phone", ClearDraft: true})
			de, ok := disable.(*model.DomainError)
			if active != 1 || detached != 0 || !ok || de.Code != model.ErrorCodeConflict || !k.StandardEnabled("inv") || err != nil || out == nil || out.Disposition != want {
				t.Fatalf("driver success calls=%d, inFlight=%d, detached=%d, disable=%v, S enabled=%v, SubmitInput=%v, err=%v", rt.steerCalls.Load()+rt.respondCalls.Load(), active, detached, disable, k.StandardEnabled("inv"), out, err)
			}
			if e := s4r14Toggle(t, k, rt.accID, false); e != nil {
				t.Fatal("still busy after settlement", e)
			}
		})
	}
}

// A partial batch must stay retryable when admission wins before selection
// or during the reconciliation RPC. The next idle attempt may detach.
func TestS4R15ReconcileRetry(t *testing.T) {
	for _, route := range []string{"selection", "write-during-rpc", "approval-during-rpc"} {
		t.Run(route, func(t *testing.T) {
			k, rt, clk, _ := newInvariantKernel(t, s4r14Caps())
			if _, err := k.agents.AcquireRuntime(t.Context(), rt.accID); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"s", "other"} {
				k.IngestFact(auditFact(id, rt.accID))
			}
			a, _ := k.getActor("s")
			busy := func(n int) {
				a.mu.Lock()
				defer a.mu.Unlock()
				if route == "approval-during-rpc" {
					a.inFlightApprovals = n
				} else {
					a.inFlightWrites = n
				}
			}
			if route == "selection" {
				busy(1)
			}
			applied, calls := 0, 0
			rt.onApplied = func() { applied++ }
			rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
				calls++
				if calls == 1 {
					if route == "selection" {
						if len(ids) != 1 || ids[0] != "other" {
							t.Fatal(ids)
						}
					} else {
						busy(1)
					}
				}
				return map[string]driver.ReconcileResult{"s": {Action: driver.ReconcileDetach}, "other": {Action: driver.ReconcileKeep}}
			}
			f := model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs() + 1, AgentID: "inv", SourceID: rt.accID}}
			k.reconcileTopLevelSnapshot(f, &reconcileSlot{}, 0)
			if cur, _ := k.getActor("s"); cur != a || applied != 0 || calls != 1 {
				t.Fatal("busy reconciliation", cur == a, applied, calls)
			}
			busy(0)
			k.reconcileTopLevelSnapshot(f, &reconcileSlot{}, 0)
			if _, ok := k.getActor("s"); ok || applied != 1 || calls != 2 {
				t.Fatal("idle retry", ok, applied, calls)
			}
		})
	}
}

func TestS4R15TombstoneKeepsSourceBusy(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, s4r14Caps())
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	a, _ := k.getActor("s")
	a.mu.Lock()
	finish := a.beginWriteLocked()
	a.inFlightApprovals++
	a.approvalsDone = make(chan struct{})
	a.mu.Unlock()
	k.IngestFact(model.FactSessionDeleted{FactMeta: f.FactMeta})
	if _, ok := k.getActor("s"); ok {
		t.Fatal("tombstone did not retire actor")
	}
	for _, settle := range []func(){finish, a.finishApproval} {
		if de, ok := s4r14Toggle(t, k, rt.accID, false).(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
			t.Fatal("retired source available", de)
		}
		settle()
	}
	if err := s4r14Toggle(t, k, rt.accID, false); err != nil {
		t.Fatal(err)
	}
}

// Only pause on the first clock read of submitToActor, i.e. once native
// creation, registration and the durable "created" receipt have succeeded.
type s4r15CreateClock struct {
	clock.Clock
	entered, resume chan struct{}
	once            sync.Once
}

func (c *s4r15CreateClock) NowMs() int64 {
	pc, _, _, _ := runtime.Caller(1)
	if strings.HasSuffix(runtime.FuncForPC(pc).Name(), ".submitToActor") {
		c.once.Do(func() { close(c.entered); <-c.resume })
	}
	return c.Clock.NowMs()
}

func TestS4R15CreateHandoff(t *testing.T) {
	for _, route := range []string{"handoff", "unkeyed", "rpc-control", "no-disable-control"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r14Caps()
			caps.CreateSession = true
			k, rt, _, st := newInvariantKernel(t, caps)
			c := &s4r15CreateClock{Clock: clock.Real(), entered: make(chan struct{}), resume: make(chan struct{})}
			unblock := sync.OnceFunc(func() { close(c.resume) })
			defer unblock()
			if route != "rpc-control" {
				k.clk = c
			}
			creates := 0
			rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
				creates++
				if route == "rpc-control" {
					close(c.entered)
					<-c.resume
				}
				return driver.CreateSessionResult{SessionID: "inv:1", NativeID: "1", Capabilities: caps}
			}
			p := SubmitInputParams{CmdID: "create", DeviceID: "phone", NewSession: &NewSessionParams{AgentID: "inv"}, Text: "first instruction"}
			if route == "unkeyed" {
				p.CmdID = ""
			}
			done := make(chan error, 1)
			go func() { _, err := k.SubmitInput(t.Context(), p); done <- err }()
			waitSignal(t, c.entered)
			var toggle error
			if route != "no-disable-control" {
				toggle = s4r14Toggle(t, k, rt.accID, false)
			}
			unblock()
			err := waitSignal(t, done)
			_, saved := st.GetSession("inv:1")
			var replay error
			if p.CmdID != "" {
				_, replay = k.SubmitInput(t.Context(), p)
			}
			k.bindingMu.Lock()
			held := k.writes[rt.accID]
			k.bindingMu.Unlock()
			if held != 0 {
				t.Fatal("source reservation leaked", held)
			}
			if de, ok := toggle.(*model.DomainError); route != "no-disable-control" && (!ok || de.Code != model.ErrorCodeConflict) || !k.StandardEnabled("inv") || saved != nil || err != nil || replay != nil || creates != 1 {
				t.Fatalf("create calls=%d, session lookup=%v, S disable=%v, S enabled=%v, submit=%v, retry=%v, sends=%d", creates, saved, toggle, k.StandardEnabled("inv"), err, replay, rt.sendCalls.Load())
			}
			waitForSingleSend(t, rt)
		})
	}
}

// A real quota rejection reaches the gateway after discovery has refined
// the same binding's kind. No new write should be authorized by settlement.
func TestS4R15DispatchRediscovery(t *testing.T) {
	for _, route := range []string{"rejected", "accepted", "rejected-control", "accepted-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, s4r14Caps())
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			a, _ := k.getActor("s")
			rejected := route == "rejected" || route == "rejected-control"
			if rejected {
				rt.sendErr = model.NewError(model.ErrorCodeQuotaExhausted, "quota exhausted")
			}
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) {
				if route == "rejected" || route == "accepted" {
					child := f
					child.Kind, child.ParentNativeID = model.SessionKindSubagent, "parent"
					k.IngestFact(child)
				}
				sent <- req
			}
			p := s4r14Draft(t, k)
			p.Mode = model.SubmitInputModeInterruptAndSend
			out, err := k.SubmitInput(t.Context(), p)
			if err != nil || out.Disposition != model.SubmitDispositionDispatching {
				t.Fatal(out, err)
			}
			req := waitSignal(t, sent)
			until := time.Now().Add(4 * time.Second)
			for {
				a.mu.Lock()
				if a.inFlightWrites == 0 {
					break
				}
				a.mu.Unlock()
				if time.Now().After(until) {
					t.Fatal("send did not settle")
				}
				runtime.Gosched()
			}
			fg := a.state.Foreground
			id := a.state.Record.NativeID
			source := a.state.Record.SourceID
			kind := a.state.Record.Kind
			blocked := a.state.RuntimeBlocked
			failed := false
			for _, it := range a.state.Items {
				if it.Kind == model.ItemKindUserMessage && it.Status == model.ItemStatusFailed {
					failed = true
				}
			}
			a.mu.Unlock()
			cur, _ := k.getActor("s")
			if a != cur || source != rt.accID || id != req.NativeID || rt.sendCalls.Load() != 1 {
				t.Fatal("changed owner or unexpected call count")
			}
			if !strings.HasSuffix(route, "-control") {
				if kind != model.SessionKindSubagent {
					t.Fatal("not rediscovered")
				}
				if _, e := k.SubmitInput(t.Context(), p); e == nil || rt.sendCalls.Load() != 1 {
					t.Fatal("new child write admitted", e)
				}
			}
			if !rejected {
				meta := f.FactMeta
				meta.TsMs = clk.NowMs() + 1
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "unrelated", NativeTurnID: "unrelated", Outcome: "completed"})
				a.mu.Lock()
				idle := SlotFree(a.state)
				a.mu.Unlock()
				toggle := s4r14Toggle(t, k, rt.accID, false)
				if de, ok := toggle.(*model.DomainError); !fg.Dispatched || fg.NativeTurnID != "nt_"+req.TurnID || idle || !ok || de.Code != model.ErrorCodeConflict {
					t.Fatalf("success: child=%t dispatched=%t native=%q, want %q, idle after unrelated completion=%t, disable=%v", kind == model.SessionKindSubagent, fg.Dispatched, fg.NativeTurnID, "nt_"+req.TurnID, idle, toggle)
				}
				return
			}
			q, e := st.LoadQueueState("s")
			if e != nil {
				t.Fatal(e)
			}
			if fg.Kind != FGNone || !blocked || !q.QuotaBlocked || !failed {
				t.Errorf("definite quota rejection: child=%t, still dispatching=%t, runtime block=%t, durable quota block=%t, failed message=%t", kind == model.SessionKindSubagent, fg.Kind == FGDispatching, blocked, q.QuotaBlocked, failed)
			}
		})
	}
}

// The phone misses S off + on, then resumes the same host epoch with
// a complete pre-withdrawal baseline and an up-to-date session cursor.
func TestS4R15WithdrawalReplay(t *testing.T) {
	for _, route := range []string{"incremental", "buffered", "snapshot-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r9Caps())
			f := s4r10Start(t, k, rt)
			head, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "head"})
			if err != nil {
				t.Fatal(err)
			}
			s4r9MoveTail(t, k)
			s4r14Finish(k, f.FactMeta)
			base, e := k.AttachSession("phone", "s", 0, true, 0)
			if e != nil || base.Snapshot == nil {
				t.Fatal(e)
			}
			if route == "buffered" {
				// Hold the group commit until retirement. A subscriber has
				// already seen this event even though SQLite has not.
				a, _ := k.getActor("s")
				a.mu.Lock()
				a.commitMu.Lock()
				a.commitTimer = time.AfterFunc(time.Hour, a.FlushEvents)
				a.commitMu.Unlock()
				a.appendEventsLocked([]model.SessionEvent{{Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{}}})
				a.mu.Unlock()
				base.HeadSeq = waitSignal(t, base.Sub.Ch).Seq
			}
			k.DetachSession("phone", "s")
			q := base.Snapshot.Queue
			if q.Items[0].ItemID != head.QueueItemID || q.Items[0].State != model.QueueItemStateQueued {
				t.Fatal(q)
			}
			epoch, rev := k.proj.HostEpoch(), k.proj.CurrentRev()
			for _, enabled := range []bool{false, true} {
				if e := s4r14Toggle(t, k, rt.accID, enabled); e != nil {
					t.Fatal(e)
				}
			}
			disk, e := st.LoadQueueState("s")
			if e != nil || disk.Items[0].State != model.QueueItemStateNeedsConfirm || !disk.NeedsReview {
				t.Fatal(e, disk)
			}
			ds := k.proj.Resume(epoch, rev, false)
			if len(ds) < 2 || ds[0].Kind != model.HostDeltaResync || ds[1].DirectorySnapshot == nil {
				t.Fatalf("missing host resync: %+v", ds)
			}
			snap := ds[1].DirectorySnapshot
			visible := false
			for _, row := range snap.Sessions {
				if row.SessionID == "s" {
					visible = true
				}
			}
			if !visible || epoch != snap.HostEpoch {
				t.Fatal("fixture requires same-epoch session visibility")
			}
			ar, e := k.AttachSession("phone", "s", base.HeadSeq, route == "snapshot-control", 500)
			if e != nil {
				t.Fatal(e)
			}
			if ar.Snapshot == nil || ar.HeadSeq <= base.HeadSeq || ar.Detail.Row.AttentionFlags&model.AttentionNeedsConfirm == 0 {
				t.Fatal("missing withdrawal snapshot or attention", base.HeadSeq, ar.HeadSeq, ar.Detail.Row.AttentionFlags)
			}
			q = ar.Snapshot.Queue
			if q.Version != disk.Version || !q.NeedsReview || q.Items[0].State != model.QueueItemStateNeedsConfirm {
				t.Fatal(q)
			}
			id := head.QueueItemID
			_, _, _, pull := k.PullQueueItemToDraft("s", id, "phone", base.Snapshot.Draft.Rev)
			_, _, edit := k.EditQueueItem("s", id, 0, "changed", nil, model.QueueConfigModeUnspecified, nil)
			_, _, move := k.MoveQueueItem("s", id, 1, 0)
			_, _, remove := k.RemoveQueueItem("s", id, 0)
			for op, err := range map[string]error{"pull": pull, "edit": edit, "move": move, "remove": remove} {
				if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
					t.Fatal(op, err)
				}
			}
			after, _, err := k.ResolveDispatchConfirmation("s", id, model.DispatchConfirmActionDiscard)
			if err != nil || after.Version != q.Version+1 || len(after.Items) != len(q.Items)-1 || rt.sendCalls.Load() != 0 {
				t.Fatal(after, err)
			}
		})
	}
}
