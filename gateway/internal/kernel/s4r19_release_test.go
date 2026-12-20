package kernel

import (
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R19BlankEcho(t *testing.T) {
	for _, mode := range []string{"blank-before", "blank-after", "filled-control", "filled-before-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			echo := model.Item{ItemID: "e", TurnID: "nt_" + dr.TurnID, Kind: model.ItemKindUserMessage, Status: model.ItemStatusInProgress}
			blank := func() { k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: echo}) }
			fill := func() { echo.Text = dr.SendReq.Text; echo.Status = model.ItemStatusCompleted; blank() }
			rt.onSend = func(driver.SendTurnReq) {
				if mode == "blank-before" || mode == "filled-before-control" {
					blank()
				}
				if mode == "filled-before-control" {
					fill()
				}
			}
			k.dispatchTurnEffect(a, dr)
			if mode == "blank-after" {
				blank()
			}
			if mode != "filled-before-control" {
				fill()
			}
			k.reapLeases(dr.DeadlineMs + 1)
			a.mu.Lock()
			defer a.mu.Unlock()
			if len(a.state.Items) != 1 || a.state.Items[0].Text != dr.SendReq.Text {
				t.Fatal("wrong displayed echo")
			}
			q := a.state.Queue
			t.Logf("kind=%v queue=%d needs-confirm=%t", a.state.Foreground.Kind, len(q.Items), len(q.Items) > 0 && q.Items[0].State == model.QueueItemStateNeedsConfirm)
			if len(q.Items) > 0 {
				t.Error("exactly echoed queued send offered for retry")
			}
		})
	}
}

func TestS4R19IndependentTimeout(t *testing.T) {
	for _, mode := range []string{"timeout", "ambiguous", "reject-control"} {
		t.Run(mode, func(t *testing.T) {
			k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			rt.sendErr = model.NewError(model.ErrorCodeConflict, "rejected")
			rt.onSend = func(driver.SendTurnReq) {
				k.IngestFact(model.FactTurnStarted{FactMeta: m, TurnID: "desktop", NativeTurnID: "desktop"})
				if mode == "timeout" {
					k.reapLeases(dr.DeadlineMs + 1)
				}
			}
			if mode == "ambiguous" {
				rt.sendErr = &model.DomainError{Code: model.ErrorCodeAgentUnavailable, AmbiguousDelivery: true}
			}
			k.dispatchTurnEffect(a, dr)
			e := s4r14Toggle(t, k, rt.accID, false)
			t.Logf("withdrawal=%v", e)
			if e == nil {
				t.Fatal("live desktop work lost")
			}
			k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: "desktop", NativeTurnID: "desktop", Outcome: "completed"})
			if e = s4r14Toggle(t, k, rt.accID, false); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestS4R19OffQuota(t *testing.T) {
	for _, mode := range []string{"cached", "cold", "session-control", "usage-control"} {
		t.Run(mode, func(t *testing.T) {
			k, rt, _, db := newInvariantKernel(t, s4r14Caps())
			var calls atomic.Int32
			rt.onQuota = func() { calls.Add(1) }
			rt.quota = []model.QuotaWindow{{WindowID: "5h", RemainingPercent: 72, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}
			if mode == "cached" {
				if _, _, e := k.RefreshAgentQuota(t.Context(), "inv"); e != nil || calls.Load() != 1 {
					t.Fatal("initial quota", e)
				}
			}
			before := calls.Load()
			state, e := k.ListDataSources(t.Context(), "inv", false)
			if e != nil {
				t.Fatal(e)
			}
			opt := model.SourceSelection{SourceID: rt.accID, SessionsEnabled: mode == "session-control", UsageEnabled: mode == "usage-control"}
			_, e = k.SetDataSources(t.Context(), "inv", state.ConfigRev, []model.SourceSelection{opt}, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			q := k.info("inv").Quota
			rows, e := db.ListEligibleQuotaSamples("inv")
			if e != nil {
				t.Fatal(e)
			}
			info, _, e := k.RefreshAgentQuota(t.Context(), "inv")
			t.Logf("pre-refresh stored=%d shown=%v new runtime calls=%d final=%v err=%v", len(rows), q.Signal, calls.Load()-before, info.Quota.Signal, e)
			if !opt.SessionsEnabled && !opt.UsageEnabled {
				if q.Signal == model.QuotaSignalDesktopRPC || calls.Load() != before || info.Quota.Signal == model.QuotaSignalDesktopRPC {
					t.Error("deselected standard source still sampled or displayed")
				}
			} else if info.Quota.Signal != model.QuotaSignalDesktopRPC || calls.Load() == before {
				t.Error("expected enabled desktop sampling")
			}
		})
	}
}

func TestS4R19BufferedWithdrawal(t *testing.T) {
	for _, mode := range []string{"buffered", "flushed-control"} {
		t.Run(mode, func(t *testing.T) {
			caps := s4r14Caps()
			caps.HistoryPagination = true
			k, rt, _, db := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			ar, e := k.AttachSession("phone", "s", 0, true, 500)
			if e != nil || len(ar.Snapshot.Items) != 0 {
				t.Fatal("baseline", e)
			}
			if _, _, e = k.PutDraft("s", "phone", "unsent", nil, 0); e != nil {
				t.Fatal(e)
			}
			old := (<-ar.Sub.Ch).Seq
			a, _ := k.getActor("s")
			if mode == "flushed-control" {
				a.FlushEvents()
			}
			prev, e := db.GetSession("s")
			if e != nil {
				t.Fatal(e)
			}
			s4r18Select(t, k, rt, false)
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{{ItemID: "new", Kind: model.ItemKindMarkdown, Text: "while off", Status: model.ItemStatusCompleted}}}}
			s4r18Select(t, k, rt, true)
			incr, e := k.AttachSession("phone", "s", old, false, 500)
			if e != nil {
				t.Fatal(e)
			}
			full := s4r18Snapshot(t, k)
			t.Logf("db=%d live=%d next=%d snapshot=%t replay=%d current=%d", prev.HeadSeq, old, incr.HeadSeq, incr.Snapshot != nil, len(incr.ReplayEvents), len(full.Items))
			if len(full.Items) != 1 {
				t.Fatal("provider history missing")
			}
			if incr.Snapshot == nil || len(incr.Snapshot.Items) != 1 {
				t.Error("draft event used the reserved sequence, missing the new item")
			}
		})
	}
}

func TestS4R19StoppedStream(t *testing.T) {
	for _, mode := range []string{"interrupted", "completed-control"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "restart.db")
			caps := s4r14Caps()
			caps.HistoryPagination = true
			k, rt, clk, db := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			it := model.Item{ItemID: "r", TurnID: "t", Kind: model.ItemKindMarkdown, Text: "prefix", Status: model.ItemStatusInProgress, UpdatedAtMs: clk.NowMs()}
			if mode == "completed-control" {
				it.Status = model.ItemStatusCompleted
			}
			k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: it})
			a, _ := k.getActor("s")
			a.FlushEvents()
			k.Close()
			if e := db.Close(); e != nil {
				t.Fatal(e)
			}
			k, rt, _, _ = invariantKernelAt(t, caps, path)
			it.UpdatedAtMs += 10000
			it.Text = "prefix and completed answer"
			it.Status = model.ItemStatusCompleted
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{it}}}
			if e := k.Bootstrap(t.Context()); e != nil {
				t.Fatal(e)
			}
			snap := s4r18Snapshot(t, k)
			if len(snap.Items) != 1 {
				t.Fatal("wrong row count")
			}
			t.Logf("head=%d phase=%v text=%q status=%v", snap.SnapshotSeq, snap.Detail.Row.Phase, snap.Items[0].Text, snap.Items[0].Status)
			if snap.Items[0].Text != it.Text || snap.Items[0].Status != it.Status {
				t.Error("idle restarted session kept partial output despite completed history")
			}
		})
	}
}

func TestS4R19QuotaInFlight(t *testing.T) {
	k, rt, _, db := newInvariantKernel(t, s4r14Caps())
	set := func(on bool) {
		state, e := db.ListDataSources("inv")
		if e != nil {
			t.Fatal(e)
		}
		_, e = k.SetDataSources(t.Context(), "inv", state.ConfigRev, []model.SourceSelection{{SourceID: rt.accID, SessionsEnabled: on}}, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
	}
	entered, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	rt.onQuota = func() { close(entered); <-release }
	rt.quota = []model.QuotaWindow{{WindowID: "5h", RemainingPercent: 72, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}
	done := make(chan error, 1)
	go func() { _, _, err := k.RefreshAgentQuota(t.Context(), "inv"); done <- err }()
	waitSignal(t, entered)
	set(false)
	rev := k.quotas.EvidenceReader("inv")
	before := rev()
	k.quotas.Push("inv", rt.quota, time.Now().UnixMilli())
	if rev() != before {
		t.Fatal("accepted disabled push")
	}
	set(true)
	close(release)
	if e := waitSignal(t, done); e != nil {
		t.Fatal(e)
	}
	if rev() != before || k.info("inv").Quota.Signal == model.QuotaSignalDesktopRPC {
		t.Fatal("old refresh survived deselection")
	}
	rt.onQuota = nil
	if info, _, err := k.RefreshAgentQuota(t.Context(), "inv"); err != nil || info.Quota.Signal != model.QuotaSignalDesktopRPC {
		t.Fatal("sampling did not resume", err)
	}
}

func TestS4R19IndependentIdle(t *testing.T) {
	s := NewSessionState(model.SessionRecord{})
	s.Queue.Items = []model.QueueItem{{ItemID: "q", FlushOnIdle: true, State: model.QueueItemStateQueued}}
	s.Foreground = ForegroundSlot{TurnID: "local", NativeTurnID: "a", Kind: FGDispatching, SendStarted: true}
	for _, id := range []string{"a", "b", "c"} {
		Reduce(s, model.FactTurnStarted{TurnID: id, NativeTurnID: id, KeyedCompletion: true}, 10)
	}
	for _, id := range []string{"b", "a", "c"} {
		idle := Reduce(s, model.FactActivityObserved{State: model.ActivityIdle}, 11)
		if SlotFree(s) || idle.TriggerFlushOnIdle || DerivePhase(s) != model.SessionPhaseRunning {
			t.Fatal(id, idle, s.Foreground)
		}
		end := Reduce(s, model.FactTurnCompleted{TurnID: id, NativeTurnID: id, Outcome: "completed"}, 12)
		if end.TriggerFlushOnIdle != (id == "c") {
			t.Fatal(id, end)
		}
	}
	if !SlotFree(s) {
		t.Fatal("not retired")
	}
	Reduce(s, model.FactTurnStarted{TurnID: "d", NativeTurnID: "d", KeyedCompletion: true}, 13)
	Reduce(s, model.FactRuntimeLost{}, 14)
	if !SlotFree(s) {
		t.Fatal("runtime loss retained old turn")
	}
}

func TestS4R19TentativeIdentity(t *testing.T) {
	for _, mode := range []string{"stale", "attachments", "foreign", "text", "preexisting", "fresh"} {
		t.Run(mode, func(t *testing.T) {
			s := NewSessionState(model.SessionRecord{})
			q := model.QueueItem{ItemID: "q", Text: "go", Attachments: []model.AttachmentRef{{Filename: "f", SHA256Hex: "digest"}}}
			s.Queue.Items = []model.QueueItem{q}
			s.Foreground = ForegroundSlot{TurnID: "local", NativeTurnID: "mine", Kind: FGDispatching, SendStarted: true, SendStartedAtMs: 20, UserItemID: "usr_q", QueueItemID: "q"}
			s.Items = []model.Item{{ItemID: "usr_q", TurnID: "local", Kind: model.ItemKindUserMessage, Text: "go", Attachments: q.Attachments}}
			it := model.Item{ItemID: "p", TurnID: "mine", Kind: model.ItemKindUserMessage, Status: model.ItemStatusInProgress}
			if mode == "preexisting" {
				s.Items = append(s.Items, it)
			}
			indexWindow(s)
			Reduce(s, model.FactItemUpsert{Item: it}, 21)
			it.Status, it.Text, it.Attachments = model.ItemStatusCompleted, q.Text, q.Attachments
			switch mode {
			case "stale":
				it.StartedAtMs = 10
			case "attachments":
				it.Attachments = nil
			case "foreign":
				it.TurnID = "other"
			case "text":
				it.Text = "go again"
			}
			Reduce(s, model.FactItemUpsert{Item: it}, 22)
			if (len(s.Queue.Items) == 0) != (mode == "fresh") {
				t.Fatal(mode, s.Queue)
			}
		})
	}
}
