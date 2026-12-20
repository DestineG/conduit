package kernel

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestRespondInputLateSuccessPreservesNextPrompt(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, InteractiveInput: model.InputCapabilityNativeRPC, TurnLifecycleEvents: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	meta := model.FactMeta{SID: "s"}
	prompt := func(turn, request string) {
		k.IngestFact(model.FactTurnStarted{FactMeta: meta, TurnID: turn, NativeTurnID: turn})
		in := model.PendingInput{RequestID: request, TurnID: turn, Generation: 1, Source: model.InputSourceLiveRPC, ReplyMode: model.InputReplyModeText}
		k.IngestFact(model.FactInputRequested{FactMeta: meta, RequestID: request, TurnID: turn, Input: in})
	}
	prompt("t", "rpc:1:first:i")
	rt.onRespond = func() error {
		k.IngestFact(model.FactTurnCompleted{FactMeta: meta, TurnID: "t", NativeTurnID: "t", Outcome: "completed"})
		prompt("next", "rpc:1:second:i")
		return nil
	}
	if _, _, err := k.RespondInput(t.Context(), "s", "rpc:1:first:i", "old"); err != nil {
		t.Fatal(err)
	}
	a, _ := k.getActor("s")
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.state.PendingInputs) != 1 || a.state.PendingInputs["rpc:1:second:i"].TurnID != "next" {
		t.Fatal(a.state.PendingInputs)
	}
}

func TestInputSnapshotReconciliation(t *testing.T) {
	s := NewSessionState(model.SessionRecord{SessionID: "demo", Kind: model.SessionKindSubagent, Capabilities: model.Capabilities{SendMessage: true, InteractiveInput: model.InputCapabilityObserveOnly}})
	snapshot := func(ids ...string) ReduceResult {
		f := model.FactInputsObserved{}
		for _, id := range ids {
			f.Inputs = append(f.Inputs, model.PendingInput{RequestID: id, CreatedAtMs: 123, ReplyMode: model.InputReplyModeDesktopOnly, Questions: []model.InputQuestion{{Prompt: "Choose", Options: []model.InputOption{{Label: "yes"}}}}})
		}
		return Reduce(s, f, 1000)
	}
	check := func(res ReduceResult, want string) {
		t.Helper()
		if len(res.Events) != 1 || res.Events[0].DetailPatch == nil || res.Events[0].DetailPatch.Detail == nil {
			t.Fatalf("missing full patch %+v", res)
		}
		d := res.Events[0].DetailPatch.Detail
		var ids []string
		for _, in := range d.PendingInputs {
			ids = append(ids, in.RequestID)
		}
		if strings.Join(ids, ",") != want {
			t.Fatal(ids)
		}
		if want != "" {
			if d.Row.Phase != model.SessionPhaseWaitingInput || d.Row.Section != model.DirectorySectionAttention || !d.Row.VisibleInMain || d.Row.AttentionFlags&model.AttentionFlagInput == 0 || d.Row.ActionMask&uint32(model.ActionSendNow) != 0 || CanAutoDispatch(s) {
				t.Fatalf("invalid row %+v", d.Row)
			}
		} else if d.Row.AttentionFlags&model.AttentionFlagInput != 0 || CanAutoDispatch(s) {
			t.Fatal(d.Row)
		}
	}
	check(snapshot("b", "a"), "a,b")
	if res := snapshot("a", "b"); len(res.Events) != 0 {
		t.Fatal("duplicate patch")
	}
	s.Queue.Items = []model.QueueItem{{ItemID: "deferred", State: model.QueueItemStateQueued, FlushOnIdle: true}}
	if res := Reduce(s, model.FactActivityObserved{State: model.ActivityIdle}, 1100); res.TriggerFlushOnIdle || ShouldScheduleDequeue(s) {
		t.Fatal("idle released blocked queue")
	}
	s.Queue.Items = nil
	if len(s.PendingInputs) != 2 {
		t.Fatal("idle cleared transcript")
	}
	check(snapshot("c", "b"), "b,c")
	d := sessionDetail(s)
	raw, err := json.Marshal(d)
	if err != nil || strings.Contains(string(raw), "Choose") {
		t.Fatal("transient prompt persisted", err)
	}
	d.PendingInputs[0].Questions[0].Options[0].Label = "changed"
	if s.PendingInputs["b"].Questions[0].Options[0].Label != "yes" {
		t.Fatal("shared options")
	}
	check(snapshot(), "")
	Reduce(s, model.FactInputRequested{Input: model.PendingInput{RequestID: "live", Generation: 5, CreatedAtMs: 10}}, 1200)
	check(snapshot("a"), "live,a")
	check(snapshot(), "live")
	Reduce(s, model.FactInputResolved{RequestID: "live", Generation: 4}, 1300)
	if len(s.PendingInputs) != 1 {
		t.Fatal("stale resolution")
	}
	check(Reduce(s, model.FactRuntimeLost{}, 1400), "")
}

func TestDesktopInputQueueAndNotifications(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, InteractiveInput: model.InputCapabilityObserveOnly}
	k, rt, clk, st := newInvariantKernel(t, caps)
	meta := model.FactMeta{AgentID: "inv", SourceID: k.agents.Standard("inv"), NativeID: "demo", SID: "inv:demo", TsMs: clk.NowMs()}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, Title: "Test", Capabilities: &caps})
	a, _ := k.getActor(meta.SID)
	a.mu.Lock()
	a.state.Draft.Text = "keep"
	a.mu.Unlock()
	f := model.FactInputsObserved{FactMeta: meta, Replay: true, Inputs: []model.PendingInput{{RequestID: "old", ReplyMode: model.InputReplyModeDesktopOnly}}}
	k.IngestFact(f)
	if unread, _ := st.ListUnreadNotifications(10); len(unread) != 0 {
		t.Fatal(unread)
	}
	f.Replay = false
	f.Inputs[0].RequestID = "new"
	k.IngestFact(f)
	k.IngestFact(f)
	unread, err := st.ListUnreadNotifications(10)
	if err != nil || len(unread) != 1 || !unread[0].HighPriority || unread[0].NotifID != "input:inv:demo:new" || unread[0].CollapseKey != "input:new" {
		t.Fatal(unread, err)
	}
	ar, err := k.AttachSession("sub", meta.SID, 0, true, 0)
	if err != nil || len(ar.Detail.PendingInputs) != 1 || len(ar.Snapshot.Detail.PendingInputs) != 1 {
		t.Fatal(ar, err)
	}
	if ar.Detail.Row.ActionBlockReason != "桌面端正在等待选择，请在电脑端确认（可先排队后续消息）" {
		t.Fatal(ar.Detail.Row)
	}
	ctx := context.Background()
	if _, _, err := k.RespondInput(ctx, meta.SID, "new", "no"); err == nil {
		t.Fatal("accepted desktop reply")
	}
	res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: meta.SID, Text: "later", Mode: model.SubmitInputModeAuto, ClearDraft: true})
	if err != nil || res.Disposition != model.SubmitDispositionQueued || res.Draft.Text != "keep" || rt.respondCalls.Load() != 0 {
		t.Fatal(res, err)
	}
	k.IngestFact(model.FactInputsObserved{FactMeta: meta})
	if unread, _ := st.ListUnreadNotifications(10); len(unread) != 0 {
		t.Fatal("not withdrawn", unread)
	}
	k.IngestFact(f)
	if unread, _ := st.ListUnreadNotifications(10); len(unread) != 0 {
		t.Fatal("resurrected", unread)
	}
}
