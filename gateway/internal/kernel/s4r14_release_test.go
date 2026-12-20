package kernel

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r14Caps() model.Capabilities {
	caps := s4r9Caps()
	caps.Steer = true
	caps.InteractiveInput = model.InputCapabilityNativeRPC
	return caps
}

func s4r14Ask(k *Kernel, meta model.FactMeta, generation uint64) {
	in := model.PendingInput{RequestID: "q", TurnID: "turn", Generation: generation,
		ReplyMode: model.InputReplyModeText, Questions: []model.InputQuestion{{ID: "q", Prompt: "Go?"}}}
	k.IngestFact(model.FactInputRequested{FactMeta: meta, RequestID: in.RequestID, TurnID: in.TurnID, Input: in})
}

func s4r14Draft(t *testing.T, k *Kernel) SubmitInputParams {
	t.Helper()
	d, _, err := k.PutDraft("s", "phone", "reply", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return SubmitInputParams{SessionID: "s", DeviceID: "phone", Text: d.Text, BaseDraftRev: d.Rev,
		Mode: model.SubmitInputModeAuto, ClearDraft: true}
}

func s4r14Finish(k *Kernel, meta model.FactMeta) {
	k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "turn", NativeTurnID: "native", Outcome: "completed"})
}

func TestS4R14DraftReopen(t *testing.T) {
	for _, route := range []string{"steer", "answer", "idle interrupt", "enqueue", "clean"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "draft.db")
			k, rt, _, st := invariantKernelAt(t, s4r14Caps(), path)
			f, queued := s4r6Enqueue(t, k, rt)
			_, d, _, err := k.PullQueueItemToDraft("s", queued.QueueItemID, "phone", 0)
			if err != nil || d.LastPullRev != 1 {
				t.Fatal(d, err)
			}
			p := SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeSteer, Text: d.Text,
				DeviceID: "phone", BaseDraftRev: d.Rev, ClearDraft: true}
			want := model.SubmitDispositionSteered
			switch route {
			case "answer":
				s4r14Ask(k, f.FactMeta, 1)
				p.Mode, want = model.SubmitInputModeAuto, model.SubmitDispositionInputAnswered
			case "idle interrupt":
				s4r14Finish(k, f.FactMeta)
				p.Mode = model.SubmitInputModeInterruptAndSend
			case "enqueue":
				p.Mode = model.SubmitInputModeEnqueue
			}
			a, _ := k.getActor("s")
			sub := a.Subscribe("phone")
			db := s4r6TriggerDB(t, path)
			if route != "clean" {
				if _, err := db.Exec("CREATE TRIGGER reject_clear BEFORE INSERT ON drafts WHEN NEW.text='' BEGIN SELECT RAISE(ABORT,'clear'); END"); err != nil {
					t.Fatal(err)
				}
			}
			out, err := k.SubmitInput(t.Context(), p)
			if _, e := db.Exec("DROP TRIGGER IF EXISTS reject_clear"); e != nil {
				t.Fatal(e)
			}
			if e := db.Close(); e != nil {
				t.Fatal(e)
			}
			patches := 0
			for len(sub.Ch) > 0 {
				if patch := (<-sub.Ch).DetailPatch; patch != nil && patch.Draft != nil {
					patches++
				}
			}
			a.mu.Lock()
			live := a.state.Draft
			idle := SlotFree(a.state)
			a.mu.Unlock()
			if route == "clean" {
				if patches != 1 || live.Text != "" || live.Rev != d.Rev+1 {
					t.Fatal(patches, live)
				}
			} else if patches != 0 || live.Rev != d.Rev || live.Text != d.Text {
				t.Fatal("uncommitted draft published", patches, live)
			}
			if route == "idle interrupt" || route == "enqueue" {
				saved, e := st.GetDraft("s")
				if err == nil || e != nil || saved.Rev != d.Rev || saved.Text != d.Text || rt.sendCalls.Load() != 0 || route == "idle interrupt" && !idle {
					t.Fatal(out, err, saved, e)
				}
				return
			}
			if err != nil || out.Disposition != want || out.Draft.Rev != live.Rev || out.Draft.Text != live.Text || rt.steerCalls.Load()+rt.respondCalls.Load() != 1 {
				t.Fatal(out, err)
			}

			k.Close()
			if err := st.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, _, _, disk := invariantKernelAt(t, s4r14Caps(), path)
			if err := reopened.Bootstrap(t.Context()); err != nil {
				t.Fatal(err)
			}
			peer, merged, err := reopened.PutDraft("s", "tablet", "unsent", nil, live.Rev)
			if err != nil || merged || peer.Text != "unsent" {
				t.Fatal(peer, merged, err)
			}
			p.Mode, p.Text, p.BaseDraftRev = model.SubmitInputModeEnqueue, "other", out.Draft.Rev
			next, err := reopened.SubmitInput(t.Context(), p)
			saved, e := disk.GetDraft("s")
			if err != nil || e != nil || next.Draft.Text != peer.Text || saved.Rev != peer.Rev || saved.Text != peer.Text {
				t.Fatal(next, saved, err, e)
			}
		})
	}
}

func s4r14Toggle(t *testing.T, k *Kernel, source string, enabled bool) error {
	t.Helper()
	state, err := k.ListDataSources(t.Context(), "inv", false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = k.SetDataSources(t.Context(), "inv", state.ConfigRev,
		[]model.SourceSelection{{SourceID: source, SessionsEnabled: enabled, UsageEnabled: true}}, nil, nil)
	return err
}

func TestS4R14SourceInFlight(t *testing.T) {
	for _, route := range []string{"direct", "queued", "answer", "interrupt", "busy", "timeout"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r14Caps()
			k, rt, _, st := newInvariantKernel(t, caps)
			f, queued := s4r6Enqueue(t, k, rt)
			p := s4r14Draft(t, k)
			if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
				t.Fatal(err)
			}
			var toggleErr error
			tryDisable := func() error {
				if route != "busy" {
					s4r14Finish(k, f.FactMeta)
				}
				toggleErr = s4r14Toggle(t, k, rt.accID, false)
				if route == "timeout" {
					return context.DeadlineExceeded
				}
				return nil
			}
			switch route {
			case "answer":
				s4r14Ask(k, f.FactMeta, 1)
				rt.onRespond = tryDisable
			case "interrupt":
				p.Mode = model.SubmitInputModeInterruptAndSend
				sent := make(chan driver.SendTurnReq, 1)
				rt.onSend = func(req driver.SendTurnReq) { sent <- req }
				rt.onCancelHook = func() {
					s4r14Finish(k, f.FactMeta)
					req := waitSignal(t, sent)
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: req.TurnID, NativeTurnID: "nt_" + req.TurnID})
					k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: req.TurnID, NativeTurnID: "nt_" + req.TurnID, Outcome: "completed"})
					toggleErr = s4r14Toggle(t, k, rt.accID, false)
				}
			default:
				p.Mode = model.SubmitInputModeSteer
				k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, tryDisable})
			}
			var err error
			if route == "queued" {
				_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", queued.QueueItemID, p.Mode)
			} else {
				_, err = k.SubmitInput(t.Context(), p)
			}
			if de, ok := toggleErr.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || (err != nil) != (route == "timeout") || !k.StandardEnabled("inv") {
				t.Fatal(toggleErr, err)
			}
			saved, e := st.GetDraft("s")
			q, qe := st.LoadQueueState("s")
			keep := route == "queued" || route == "timeout"
			if e != nil || qe != nil || (saved.Text == p.Text) != keep || route == "queued" && len(q.Items) != 0 {
				t.Fatal(saved, q, e, qe)
			}
			if route == "busy" {
				s4r14Finish(k, f.FactMeta)
			}
			if err := s4r14Toggle(t, k, rt.accID, false); err != nil || k.StandardEnabled("inv") {
				t.Fatal("write leaked after settlement", err)
			}
		})
	}
}

func TestS4R14SourceRoundTrip(t *testing.T) {
	for _, route := range []string{"resend", "discard", "control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, clk, st := newInvariantKernel(t, s4r9Caps())
			f := s4r10Start(t, k, rt)
			head, err := s4r9Interrupt(t, k, "", SubmitInputParams{Text: "head"})
			if err != nil || head.Disposition != model.SubmitDispositionQueued {
				t.Fatal(head, err)
			}
			moved := s4r9MoveTail(t, k)
			s4r14Finish(k, f.FactMeta)
			if route != "control" {
				for _, enabled := range []bool{false, true} {
					if err := s4r14Toggle(t, k, rt.accID, enabled); err != nil {
						t.Fatal(err)
					}
				}
				q, err := st.LoadQueueState("s")
				if err != nil || !q.Paused || !q.NeedsReview || q.PausedReason != "manual" || q.Version <= moved.Version || len(q.Items) != 3 {
					t.Fatal(q, err)
				}
				it := q.Items[0]
				if it.ItemID != head.QueueItemID || it.State != model.QueueItemStateNeedsConfirm || it.CancelRev != nil || it.FlushOnIdle {
					t.Fatal(it)
				}
			}
			clk.Advance(3 * time.Second)
			sent := make(chan driver.SendTurnReq, 1)
			rt.onSend = func(req driver.SendTurnReq) { sent <- req }
			q, _, err := k.SetQueuePaused("s", false, "")
			if err != nil || q.NeedsReview || q.Paused {
				t.Fatal(q, err)
			}
			k.tryDequeue("s")
			want := "head"
			if route != "control" {
				if rt.sendCalls.Load() != 0 || q.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal("review bypassed delivery confirmation", q)
				}
				action := model.DispatchConfirmActionResend
				if route == "discard" {
					want, action = moved.Items[1].Text, model.DispatchConfirmActionDiscard
				}
				if _, _, err := k.ResolveDispatchConfirmation("s", head.QueueItemID, action); err != nil {
					t.Fatal(err)
				}
			}
			if req := waitSignal(t, sent); req.Text != want || rt.sendCalls.Load() != 1 {
				t.Fatal(req)
			}
		})
	}
}

func TestS4R14AnswerDiscovery(t *testing.T) {
	for _, route := range []string{"during", "edit", "new generation", "explicit", "before", "unchanged"} {
		t.Run(route, func(t *testing.T) {
			k, rt, _, st := newInvariantKernel(t, s4r14Caps())
			f, _ := s4r6Enqueue(t, k, rt)
			p := s4r14Draft(t, k)
			s4r14Ask(k, f.FactMeta, 1)
			a, _ := k.getActor("s")
			child := func() {
				f.Kind, f.ParentNativeID = model.SessionKindSubagent, "parent"
				k.IngestFact(f)
			}
			if route == "before" {
				child()
			}
			rt.onRespond = func() error {
				if route == "edit" {
					if _, _, err := k.PutDraft("s", "phone", "new", nil, p.BaseDraftRev); err != nil {
						t.Fatal(err)
					}
				}
				if route == "new generation" {
					s4r14Ask(k, f.FactMeta, 2)
				}
				if route != "unchanged" {
					child()
				}
				return nil
			}
			var err error
			var out *SubmitInputResult
			if route == "explicit" {
				_, _, err = k.RespondInput(t.Context(), "s", "q", p.Text)
			} else {
				out, err = k.SubmitInput(t.Context(), p)
			}
			if current, _ := k.getActor("s"); current != a {
				t.Fatal("owner replaced")
			}
			saved, e := st.GetDraft("s")
			if e != nil {
				t.Fatal(e)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			in, pending := a.state.PendingInputs["q"]
			if route == "before" {
				if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeForbidden || rt.respondCalls.Load() != 0 || !pending || saved.Text != p.Text {
					t.Fatal(err, pending, saved)
				}
				return
			}
			if err != nil || rt.respondCalls.Load() != 1 || pending != (route == "new generation") || pending && in.Generation != 2 {
				t.Fatal(err, in, pending)
			}
			if route == "explicit" {
				if saved.Text != p.Text || saved.Rev != p.BaseDraftRev {
					t.Fatal(saved)
				}
				return
			}
			want := ""
			if route == "edit" {
				want = "new"
			}
			if out.Disposition != model.SubmitDispositionInputAnswered || saved.Text != want || saved.Rev != p.BaseDraftRev+1 || out.Draft.Rev != saved.Rev {
				t.Fatal(out, saved)
			}
		})
	}
}
