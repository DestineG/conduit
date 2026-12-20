package kernel

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R16ArchiveRetry(t *testing.T) {
	for _, route := range []string{"draft", "foreground", "clean-control", "no-peer-control"} {
		t.Run(route, func(t *testing.T) {
			caps := s4r14Caps()
			k, rt, clk, db := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			f.NativeID = "01946a62-1978-7085-8f52-973a036ba577"
			f.HasRemoteAnnotations, f.Archived = true, true
			k.IngestFact(f)
			other := auditFact("peer", rt.accID)
			other.NativeID = "01946a62-1978-7085-8f52-973a036ba578"
			if route != "no-peer-control" {
				k.IngestFact(other)
			}
			clk.Advance(time.Minute)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			p := SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeAuto, Text: "reply", DeviceID: "phone"}
			if route == "draft" || route == "no-peer-control" {
				p = s4r14Draft(t, k)
			}
			applied := false
			rt.onApplied = func() { applied = true }
			rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
				result := make(map[string]driver.ReconcileResult)
				for _, id := range ids {
					action := driver.ReconcileKeep
					if id == f.NativeID {
						action = driver.ReconcileDetach
					}
					result[id] = driver.ReconcileResult{Action: action}
				}
				return result
			}
			syncRound := func() {
				clk.Advance(time.Second)
				// sync.go forces coverage of archives until OnApplied succeeds.
				k.reconcileTopLevelSnapshot(model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs(), AgentID: "inv", SourceID: rt.accID}, IncludeArchived: !applied}, &reconcileSlot{}, 0)
			}
			firstAck := false
			edit := func() error {
				if route != "foreground" {
					s4r14Finish(k, f.FactMeta)
				}
				a, _ := k.getActor("s")
				a.mu.Lock()
				pending := a.inFlightWrites
				a.mu.Unlock()
				if pending != 1 {
					t.Fatal("not in flight", pending)
				}
				syncRound()
				firstAck = applied
				if route == "foreground" {
					s4r14Finish(k, f.FactMeta)
				}
				return nil
			}
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, edit})
			out, err := k.SubmitInput(t.Context(), p)
			if err != nil || out.Disposition != model.SubmitDispositionSteered || out.Draft.Text != "" {
				t.Fatal(err, out)
			}
			if firstAck {
				t.Fatal("partial round acknowledged while write pending")
			}
			syncRound()
			if rec, err := db.GetSession("s"); err != nil || rec.DetachedAtMs == 0 || !applied {
				t.Fatal("retry did not detach and acknowledge", rec, err, applied)
			}
		})
	}
}

func TestS4R16RetiredQueue(t *testing.T) {
	for _, route := range []string{"driver", "local", "reopen", "direct-control", "live-control", "approval"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "case.db")
			k, rt, _, db := invariantKernelAt(t, s4r14Caps(), path)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			a, _ := k.getActor("s")
			if route == "approval" {
				k.IngestFact(model.FactApprovalRequested{FactMeta: f.FactMeta, Approval: model.Approval{SessionID: "s", ApprovalID: "p", Version: 1, State: model.ApprovalStatePending}})
				k.IngestFact(model.FactSessionDeleted{FactMeta: f.FactMeta})
			} else {
				entered, finish := make(chan struct{}), make(chan struct{})
				rt.sendErr = model.NewError(model.ErrorCodeInvalidArgument, "definite rejection")
				rt.onSend = func(driver.SendTurnReq) { close(entered); <-finish }
				if _, _, err := k.SetQueuePaused("s", true, "manual"); err != nil {
					t.Fatal(err)
				}
				mode := model.SubmitInputModeEnqueue
				if route == "direct-control" {
					mode = model.SubmitInputModeDispatchNow
				}
				out, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "one", Mode: mode})
				if err != nil {
					t.Fatal(err)
				}
				if mode == model.SubmitInputModeEnqueue {
					if _, _, _, _, err = k.FlushQueueItem(t.Context(), "s", out.QueueItemID, model.SubmitInputModeDispatchNow); err != nil {
						t.Fatal(err)
					}
				}
				waitSignal(t, entered)
				switch route {
				case "local":
					if _, _, err = k.DeleteSession(t.Context(), "s", true); err != nil {
						t.Fatal(err)
					}
				case "live-control":
				default:
					k.IngestFact(model.FactSessionDeleted{FactMeta: f.FactMeta})
				}
				busy := s4r14Toggle(t, k, rt.accID, false)
				close(finish)
				if de, ok := busy.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict {
					t.Fatal("withdrawal while sending", busy)
				}
				deadline := time.Now().Add(3 * time.Second)
				for {
					a.mu.Lock()
					pending := a.hasPendingWritesLocked()
					a.mu.Unlock()
					k.bindingMu.Lock()
					held := k.writes[rt.accID]
					k.bindingMu.Unlock()
					if !pending && held == 0 {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("send failed to settle", pending, held)
					}
					runtime.Gosched()
				}
				if rt.sendCalls.Load() != 1 {
					t.Fatal("send count", rt.sendCalls.Load())
				}
			}
			if route == "reopen" {
				k.Close()
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				k, rt, _, db = invariantKernelAt(t, s4r14Caps(), path)
				if err := k.Bootstrap(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			_, registered := k.getActor("s")
			rec, err := db.GetSession("s")
			if err != nil || registered != (route == "live-control") || registered != (rec.DeletedAtMs == 0) {
				t.Fatal("fixture", err, registered)
			}
			q, err := db.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			aps, err := db.ListPendingApprovals("s")
			if err != nil {
				t.Fatal(err)
			}
			state := model.QueueItemState(0)
			if len(q.Items) > 0 {
				state = q.Items[0].State
			}
			if e := s4r14Toggle(t, k, rt.accID, false); e != nil {
				t.Errorf("no live work, deleted=%t, queue state=%d, pending approvals=%d, cannot disable S: %v", !registered, state, len(aps), e)
			}
		})
	}
}

func TestS4R16EarlyNativeCompletion(t *testing.T) {
	for _, route := range []string{"accepted", "rejected", "multiple", "wrong-start", "after-control", "matching-control", "rejected-control"} {
		t.Run(route, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			f := auditFact("s", rt.accID)
			f.Kind, f.ParentNativeID = model.SessionKindSubagent, "parent"
			native := "nt_" + dr.TurnID
			rejected := route == "rejected" || route == "rejected-control"
			if rejected {
				rt.sendErr = model.NewError(model.ErrorCodeQuotaExhausted, "definite quota rejection")
			}
			complete := func(id string) {
				clk.Advance(time.Millisecond)
				meta := f.FactMeta
				meta.TsMs = clk.NowMs()
				// Codex turn/completed has native id in both fields and a receive timestamp.
				k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: id, NativeTurnID: id, Outcome: "completed"})
			}
			rt.onSend = func(driver.SendTurnReq) {
				k.IngestFact(f)
				switch route {
				case "accepted", "rejected":
					complete("other-native-turn")
				case "wrong-start":
					k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "other", NativeTurnID: "other"})
					complete("other")
				case "multiple":
					complete("other")
					complete(native)
					complete("late")
				case "matching-control":
					complete(native)
				}
				a.mu.Lock()
				defer a.mu.Unlock()
				if a.state.Foreground.Kind != FGDispatching || len(a.state.Queue.Items) != 1 {
					t.Fatal("unconfirmed send settled before reply", a.state.Foreground, a.state.Queue)
				}
			}
			k.dispatchTurnEffect(a, dr)
			if route == "after-control" {
				complete("other-native-turn")
			}
			q, e := k.st.LoadQueueState("s")
			if e != nil {
				t.Fatal(e)
			}
			if cur, _ := k.getActor("s"); cur != a || rt.sendCalls.Load() != 1 {
				t.Fatal("owner or send count")
			}
			a.mu.Lock()
			fg, kind, blocked := a.state.Foreground, a.state.Record.Kind, a.state.RuntimeBlocked
			failed := false
			for _, it := range a.state.Items {
				if it.Kind == model.ItemKindUserMessage && it.Status == model.ItemStatusFailed {
					failed = true
				}
			}
			a.mu.Unlock()
			if kind != model.SessionKindSubagent {
				t.Fatal("missing child transition")
			}
			if route == "matching-control" || route == "multiple" {
				if fg.Kind != FGNone || len(q.Items) != 0 {
					t.Fatal("genuine completion lost")
				}
				return
			}
			if rejected {
				if !failed || !q.QuotaBlocked || !blocked || len(q.Items) != 1 || q.Items[0].State != model.QueueItemStateQueued {
					t.Errorf("quota rejection: failed=%t, blocked=%t, durable block=%t, queue length=%d", failed, blocked, q.QuotaBlocked, len(q.Items))
				}
				return
			}
			toggle := s4r14Toggle(t, k, rt.accID, false)
			if de, ok := toggle.(*model.DomainError); !ok || de.Code != model.ErrorCodeConflict || !fg.Dispatched || fg.NativeTurnID != native || len(q.Items) != 1 {
				t.Errorf("accepted send: native=%q want %q, dispatched=%t, queue length=%d, source withdrawal=%v", fg.NativeTurnID, native, fg.Dispatched, len(q.Items), toggle)
			}
		})
	}
}

func TestS4R16WithdrawalTimeline(t *testing.T) {
	for _, route := range []string{"empty-provider", "older-provider", "buffered", "no-queue-control", "no-toggle-control"} {
		t.Run(route, func(t *testing.T) {
			k, rt, _, db := newInvariantKernel(t, s4r14Caps())
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			a, _ := k.getActor("s")
			p := s4r14Draft(t, k)
			p.Mode = model.SubmitInputModeDispatchNow
			rt.sendErr = model.NewError(model.ErrorCodeInvalidArgument, "definite rejection")
			out, e := k.SubmitInput(t.Context(), p)
			if e != nil || out.Draft.Text != "" {
				t.Fatal(e, out)
			}
			until := time.Now().Add(3 * time.Second)
			for {
				a.mu.Lock()
				done := a.inFlightWrites == 0 && a.inFlightApprovals == 0 && a.state.Foreground.Kind == FGNone && rt.sendCalls.Load() == 1
				a.mu.Unlock()
				if done {
					break
				}
				if time.Now().After(until) {
					t.Fatal("failed send did not settle")
				}
				runtime.Gosched()
			}
			if route != "no-queue-control" {
				if _, _, e = k.SetQueuePaused("s", true, "manual"); e != nil {
					t.Fatal(e)
				}
				if _, e = k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "unrelated"}); e != nil {
					t.Fatal(e)
				}
			}
			before, e := k.AttachSession("phone", "s", 0, true, 0)
			if e != nil || before.Snapshot == nil || before.Snapshot.Draft.Text != "" {
				t.Fatal(e, before)
			}
			if route == "buffered" {
				a.commitMu.Lock()
				a.commitTimer = time.AfterFunc(time.Hour, a.FlushEvents)
				a.commitMu.Unlock()
				k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: model.Item{ItemID: "late", Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed, Text: "buffered notice"}})
				before.HeadSeq = waitSignal(t, before.Sub.Ch).Seq
			}
			k.DetachSession("phone", "s")
			wasLost := func(rows []model.Item) bool {
				failed, notice := false, false
				for _, item := range rows {
					if item.Status != model.ItemStatusFailed {
						continue
					}
					if item.Kind == model.ItemKindUserMessage && item.Text == p.Text {
						failed = true
					}
					if item.Kind == model.ItemKindSystemNotice && item.TurnID == out.TurnID {
						notice = true
					}
				}
				return !failed || !notice
			}
			if wasLost(before.Snapshot.Items) {
				t.Fatal("incomplete baseline", before.Snapshot.Items)
			}
			if route == "older-provider" {
				rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{{ItemID: "provider", Text: "previous", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted}}}}
			}
			if route != "no-toggle-control" {
				for _, enabled := range []bool{false, true} {
					if e := s4r14Toggle(t, k, rt.accID, enabled); e != nil {
						t.Fatal(e)
					}
				}
			}
			next, e := k.AttachSession("phone", "s", before.HeadSeq, false, 500)
			if e != nil {
				t.Fatal(e)
			}
			events, e := db.ListEventsAfter("s", 0, 500)
			if e != nil {
				t.Fatal(e)
			}
			var persisted []model.Item
			for _, ev := range events {
				if ev.ItemUpsert != nil {
					persisted = append(persisted, *ev.ItemUpsert)
				}
			}
			if wasLost(persisted) {
				t.Fatal("missing journal items", len(events))
			}
			if route != "no-queue-control" && route != "no-toggle-control" {
				if next.Snapshot == nil || next.HeadSeq != before.HeadSeq+1 || !next.Snapshot.Queue.NeedsReview || next.Snapshot.Draft.Text != "" {
					t.Fatal("missing withdrawal snapshot", next)
				}
				items := next.Snapshot.Items
				if route == "buffered" && (len(items) == 0 || items[len(items)-1].ItemID != "late") {
					t.Fatal("missing buffered item", items)
				}
			}
			if next.Snapshot == nil {
				if next.HeadSeq != before.HeadSeq+uint64(len(next.ReplayEvents)) {
					t.Fatal("unexpected replay", next)
				}
				return
			}
			if wasLost(next.Snapshot.Items) {
				t.Errorf("cursor %d -> %d replaces %d items with %d; failed text or notice absent despite both in journal; draft=%q queue=%v", before.HeadSeq, next.HeadSeq, len(before.Snapshot.Items), len(next.Snapshot.Items), next.Snapshot.Draft.Text, next.Snapshot.Queue.Items)
			}
		})
	}
}
