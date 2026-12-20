package kernel

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func s4r18Select(t *testing.T, k *Kernel, rt *invFakeRuntime, on bool) {
	t.Helper()
	if e := s4r14Toggle(t, k, rt.accID, on); e != nil {
		t.Fatal(e)
	}
}
func s4r18Snapshot(t *testing.T, k *Kernel) *model.SessionSnapshot {
	t.Helper()
	ar, e := k.AttachSession("phone", "s", 0, true, 500)
	if e != nil || ar.Snapshot == nil {
		t.Fatal(e)
	}
	k.DetachSession("phone", "s")
	return ar.Snapshot
}

func TestS4R18Incremental(t *testing.T) {
	for _, mode := range []string{"no-queue", "other-phone-first", "queue-control"} {
		t.Run(mode, func(t *testing.T) {
			caps := s4r14Caps()
			caps.HistoryPagination = true
			k, rt, _, _ := newInvariantKernel(t, caps)
			f := auditFact("s", rt.accID)
			f.Capabilities = &caps
			k.IngestFact(f)
			it := model.Item{ItemID: "first", Kind: model.ItemKindMarkdown, Text: "old", Status: model.ItemStatusCompleted}
			k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: it})
			rt.historyPages = []driver.HistoryPageResult{{Items: []model.Item{it}}}
			if mode == "queue-control" {
				if _, _, e := k.SetQueuePaused("s", true, "manual"); e != nil {
					t.Fatal(e)
				}
				if _, e := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Mode: model.SubmitInputModeEnqueue, Text: "wait"}); e != nil {
					t.Fatal(e)
				}
			}
			old := s4r18Snapshot(t, k)
			if old.SnapshotSeq == 0 || len(old.Items) != 1 {
				t.Fatal("baseline")
			}
			s4r18Select(t, k, rt, false)
			rt.historyPages[0].Items = append(rt.historyPages[0].Items, model.Item{ItemID: "second", Kind: model.ItemKindMarkdown, Text: "new", Status: model.ItemStatusCompleted})
			s4r18Select(t, k, rt, true)
			if mode == "other-phone-first" {
				s4r18Snapshot(t, k)
			}
			incr, e := k.AttachSession("resuming", "s", old.SnapshotSeq, false, 500)
			if e != nil {
				t.Fatal(e)
			}
			full := s4r18Snapshot(t, k)
			if len(full.Items) != 2 {
				t.Fatal("full snapshot", full.Items)
			}
			t.Logf("old=%d new=%d incremental snapshot=%v replay=%d full=%d", old.SnapshotSeq, incr.HeadSeq, incr.Snapshot != nil, len(incr.ReplayEvents), len(full.Items))
			if incr.Snapshot == nil {
				for _, ev := range incr.ReplayEvents {
					if ev.ItemID == "second" {
						return
					}
				}
				t.Error("incremental client cannot see second at the advertised head")
			} else if len(incr.Snapshot.Items) != 2 {
				t.Error("incomplete snapshot")
			}
		})
	}
}

func TestS4R18TerminalJournal(t *testing.T) {
	for _, mode := range []string{"group", "flush-control"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "journal.db")
			caps := s4r14Caps()
			k, rt, _, db := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			a, _ := k.getActor("s")
			it := model.Item{ItemID: "cmd", Kind: model.ItemKindTerminalOutput, Status: model.ItemStatusInProgress, Terminal: &model.TerminalOutputData{CommandLine: "echo hello"}}
			k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: it})
			if mode == "flush-control" {
				a.FlushEvents()
			}
			k.IngestFact(model.FactItemDelta{FactMeta: f.FactMeta, ItemID: "cmd", Kind: it.Kind, TerminalChunk: "hello\n"})
			a.FlushEvents()
			before := s4r18Snapshot(t, k).Items[0].Terminal.ChunkText
			if before != "hello\n" {
				t.Fatal(before)
			}
			k.Close()
			if e := db.Close(); e != nil {
				t.Fatal(e)
			}
			k, _, _, _ = invariantKernelAt(t, caps, path)
			if e := k.Bootstrap(t.Context()); e != nil {
				t.Fatal(e)
			}
			after := s4r18Snapshot(t, k).Items[0].Terminal.ChunkText
			t.Logf("before=%q restored=%q", before, after)
			if before != after {
				t.Error("journal replay duplicated a terminal chunk")
			}
		})
	}
}

func TestS4R18Pagination(t *testing.T) {
	caps := s4r14Caps()
	caps.HistoryPagination = true
	k, rt, clk, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	a, _ := k.getActor("s")
	a.mu.Lock()
	dr, err := k.beginDispatchLocked(a, dispatchSpec{Text: "preserve"}, clk.NowMs())
	a.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	k.dispatchTurnEffect(a, dr)
	m := auditFact("s", rt.accID).FactMeta
	clk.Advance(time.Millisecond)
	m.TsMs = clk.NowMs()
	id := "nt_" + dr.TurnID
	k.IngestFact(model.FactTurnStarted{FactMeta: m, TurnID: id, NativeTurnID: id})
	first := model.Item{ItemID: "provider", TurnID: id, Kind: model.ItemKindUserMessage, Text: dr.SendReq.Text, StartedAtMs: m.TsMs, UpdatedAtMs: m.TsMs, Status: model.ItemStatusCompleted}
	k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: first})
	k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: id, NativeTurnID: id, Outcome: "completed"})
	s4r18Select(t, k, rt, false)
	var recent []model.Item
	for i := range 40 {
		recent = append(recent, model.Item{ItemID: string(rune('A' + i)), Kind: model.ItemKindMarkdown, Text: "later", StartedAtMs: m.TsMs + 1})
	}
	repeat := first
	repeat.ItemID = "distinct"
	rt.historyPages = []driver.HistoryPageResult{{Items: recent, HasMore: true, NextCursor: "page2"}, {Items: []model.Item{first, repeat}, HasMore: true, NextCursor: "page3"}}
	s4r18Select(t, k, rt, true)
	ar := s4r18Snapshot(t, k)
	if !ar.Detail.History.HasOlder || !ar.Detail.Capabilities.HistoryPagination {
		t.Fatal("no page")
	}
	p, e := k.FetchHistoryPage(t.Context(), "s", ar.Detail.History.OldestCursor, 40)
	if e != nil {
		t.Fatal(e)
	}
	ids := map[string]bool{}
	for _, it := range append(ar.Items, p.Items...) {
		if it.Kind == model.ItemKindUserMessage && it.TurnID == id {
			ids[it.ItemID] = true
		}
	}
	t.Logf("current=%d older=%d distinct user IDs=%v", len(ar.Items), len(p.Items), ids)
	if len(ids) != 2 || !ids["distinct"] || ids["provider"] || p.NextCursor != "page3" || !p.HasMore {
		t.Error("same provider user message delivered twice under different display IDs")
	}
}

// The live API consumes an upsert on a different goroutine. It is
// entitled to read the immutable payload while the next fact is reduced.
func TestS4R18TerminalPublication(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, s4r14Caps())
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	a, _ := k.getActor("s")
	sub := a.Subscribe("phone")
	it := model.Item{ItemID: "cmd", Kind: model.ItemKindTerminalOutput, Status: model.ItemStatusInProgress, Terminal: &model.TerminalOutputData{CommandLine: "echo hello"}}
	k.IngestFact(model.FactItemUpsert{FactMeta: f.FactMeta, Item: it})
	ev := <-sub.Ch
	if ev.ItemUpsert == nil {
		t.Fatal(ev.Kind)
	}
	seen := make(chan string, 1)
	go func() { seen <- ev.ItemUpsert.Terminal.ChunkText }()
	k.IngestFact(model.FactItemDelta{FactMeta: f.FactMeta, ItemID: it.ItemID, Kind: it.Kind, TerminalChunk: "hello\n"})
	if v := <-seen; v != "" {
		t.Errorf("published upsert now has later chunk %q", v)
	}
}

func TestS4R18IndependentStarts(t *testing.T) {
	k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
	m := auditFact("s", rt.accID).FactMeta
	m.TsMs = clk.NowMs()
	rt.sendErr = model.NewError(model.ErrorCodeConflict, "rejected")
	rt.onSend = func(driver.SendTurnReq) {
		for _, id := range []string{"pre", "other"} {
			k.IngestFact(model.FactTurnStarted{FactMeta: m, TurnID: id, NativeTurnID: id})
		}
	}
	k.dispatchTurnEffect(a, dr)
	check := func(want string) {
		t.Helper()
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.state.Foreground.NativeTurnID != want || SlotFree(a.state) != (want == "") || len(a.state.Queue.Items) != 1 {
			t.Fatal(a.state.Foreground, a.state.Queue)
		}
	}
	check("other")
	for _, id := range []string{"other", "pre"} {
		k.IngestFact(model.FactTurnCompleted{FactMeta: m, TurnID: id, NativeTurnID: id, Outcome: "completed"})
		if id == "other" {
			check("pre")
		}
	}
	check("")
}

func TestS4R18EarlyEcho(t *testing.T) {
	for _, trailer := range []string{"", " (file attached)"} {
		k, a, rt, clk, dr := beginLifecycleDispatch(t, "queued")
		rt.onSend = func(req driver.SendTurnReq) {
			m := auditFact("s", rt.accID).FactMeta
			m.TsMs = clk.NowMs()
			echo := model.Item{ItemID: "provider", TurnID: "nt_" + req.TurnID, Kind: model.ItemKindUserMessage, Text: req.Text + trailer, Status: model.ItemStatusCompleted}
			if trailer != "" {
				echo.Attachments = []model.AttachmentRef{{Filename: "file"}}
			}
			// A start may carry no text until the completed upsert.
			start := echo
			start.Status = model.ItemStatusInProgress
			start.Text = ""
			k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: start})
			k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: echo})
			a.mu.Lock()
			defer a.mu.Unlock()
			if _, ok := a.state.ItemIndex["provider"]; ok {
				t.Fatal("claimed before acceptance")
			}
		}
		k.dispatchTurnEffect(a, dr)
		a.mu.Lock()
		items := a.state.Items
		n := len(a.state.Queue.Items)
		a.mu.Unlock()
		if len(items) != 1 || items[0].ProviderItemID != "provider" || items[0].Text != dr.SendReq.Text || trailer != "" && len(items[0].Attachments) != 1 || trailer == "" && n != 0 {
			t.Fatal(items, n)
		}
	}
}

func TestS4R18InputFallback(t *testing.T) {
	s := NewSessionState(model.SessionRecord{})
	s.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "current"}
	in := model.PendingInput{RequestID: "empty", Generation: 3}
	Reduce(s, model.FactInputRequested{Input: in}, 1)
	Reduce(s, model.FactInputResolved{RequestID: "empty", Generation: 2}, 2)
	Reduce(s, model.FactTurnCompleted{TurnID: "old", Outcome: "completed"}, 3)
	if len(s.PendingInputs) != 1 {
		t.Fatal("unrelated retirement")
	}
	Reduce(s, model.FactTurnCompleted{TurnID: "current", Outcome: "completed"}, 4)
	if len(s.PendingInputs) != 0 {
		t.Fatal(s.PendingInputs)
	}
}

func TestS4R18FrozenItem(t *testing.T) {
	exit := int32(0)
	it := model.Item{Terminal: &model.TerminalOutputData{ExitCode: &exit}, RetryInfo: &model.StepRetryInfo{IsRetrying: true}, ToolCall: &model.ToolCallData{}, FileDiff: &model.FileDiffData{}, Artifact: &model.ArtifactData{}, Subagent: &model.SubagentSpawnData{}, Attachments: []model.AttachmentRef{{Filename: "f"}}}
	cp := it.Clone()
	if cp.Terminal == it.Terminal || cp.Terminal.ExitCode == it.Terminal.ExitCode || cp.RetryInfo == it.RetryInfo || cp.ToolCall == it.ToolCall || cp.Artifact == it.Artifact || cp.FileDiff == it.FileDiff || cp.Subagent == it.Subagent || &cp.Attachments[0] == &it.Attachments[0] {
		t.Fatal("shared cloned payload")
	}
}

func TestS4R18BlankStartAcrossAcceptance(t *testing.T) {
	k, a, rt, clk, dr := beginLifecycleDispatch(t, "direct")
	m := auditFact("s", rt.accID).FactMeta
	m.TsMs = clk.NowMs()
	echo := model.Item{ItemID: "provider", TurnID: "nt_" + dr.TurnID, Kind: model.ItemKindUserMessage, Status: model.ItemStatusInProgress}
	rt.onSend = func(driver.SendTurnReq) { k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: echo}) }
	k.dispatchTurnEffect(a, dr)
	echo.Text, echo.Status = dr.SendReq.Text, model.ItemStatusCompleted
	k.IngestFact(model.FactItemUpsert{FactMeta: m, Item: echo})
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.state.Items) != 1 || a.state.Items[0].ProviderItemID != echo.ItemID || a.state.Items[0].Text != echo.Text {
		t.Fatal(a.state.Items)
	}
}
