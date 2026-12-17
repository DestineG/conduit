package kernel

import (
	"context"
	"os"
	"reflect"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestInvalidAttachmentRejectsBeforeDraftMutation(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, rt, clk, _ := newInvariantKernel(t, caps)
	const sid = "inv:s"
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "s", Capabilities: &caps})
	if _, _, err := k.PutDraft(sid, "device", "keep", nil, 0); err != nil {
		t.Fatal(err)
	}
	put := func(s string) string {
		u, err := k.VFS().UploadBlobChunk("", s, "demo.txt", "text/plain", 2, 0, []byte("ok"), true)
		if err != nil {
			t.Fatal(err)
		}
		return u.BlobID
	}
	own, foreign := put(sid), put("inv:other")
	ctx := context.Background()
	for _, bad := range []string{foreign, "missing"} {
		ids := []string{own, bad}
		if _, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: sid, Text: "send", BlobIDs: ids, ClearDraft: true}); err == nil {
			t.Fatal("partial send")
		}
		if _, _, err := k.PutDraft(sid, "device", "replace", ids, 0); err == nil {
			t.Fatal("invalid draft")
		}
		if _, _, err := k.EditQueueItem(sid, "missing", 0, "edit", ids, 0, nil, ""); err == nil {
			t.Fatal("invalid edit")
		}
	}
	a, _ := k.getActor(sid)
	a.mu.Lock()
	if len(a.state.Queue.Items) != 0 || a.state.Draft.Text != "keep" || rt.sendCalls.Load() != 0 || a.state.Foreground.Kind != FGNone {
		a.mu.Unlock()
		t.Fatal("rejected send mutated state")
	}
	a.state.Queue.Paused = true
	a.mu.Unlock()
	res, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: sid, Text: "queue", Mode: model.SubmitInputModeEnqueue, BlobIDs: []string{own}})
	if err != nil {
		t.Fatal(err)
	}
	item := res.Queue.Items[0]
	if _, _, err := k.EditQueueItem(sid, item.ItemID, 0, "edit", []string{foreign}, 0, nil, ""); err == nil {
		t.Fatal("accepted foreign attachment on queue edit")
	}
	if err := os.Remove(item.Attachments[0].FilePath); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := k.FlushQueueItem(ctx, sid, item.ItemID, model.SubmitInputModeDispatchNow); err == nil {
		t.Fatal("sent missing attachment")
	}
}

func TestChildAndWaitingSlashGates(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, Steer: true, Interrupt: model.InterruptCapabilityGracefulRPC, InteractiveInput: model.InputCapabilityNativeRPC}
	k, _, clk, _ := newInvariantKernel(t, caps)
	ctx := context.Background()
	meta := model.FactMeta{SID: "inv:child", TsMs: clk.NowMs()}
	f := model.FactSessionDiscovered{FactMeta: meta, AgentID: "inv", AccountID: "inv/acc1", NativeID: "child", Kind: model.SessionKindSubagent}
	k.IngestFact(f)
	f.Capabilities = &caps
	k.IngestFact(f)
	k.IngestFact(model.FactCapabilitiesUpdated{FactMeta: meta, Capabilities: caps})
	a, _ := k.getActor(meta.SID)
	a.mu.Lock()
	got := a.state.Record.Capabilities
	a.mu.Unlock()
	if got.SendMessage || got.Steer || got.Interrupt != model.InterruptCapabilityNone || got.InteractiveInput != model.InputCapabilityObserveOnly {
		t.Fatal(got)
	}
	deny := func() {
		t.Helper()
		if _, err := k.ExecuteSlashCommand(ctx, meta.SID, "compact", ""); err == nil {
			t.Fatal("slash bypass")
		}
	}
	deny()
	if _, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: meta.SID, Text: "hello"}); err == nil {
		t.Fatal("writable child")
	}
	meta.SID = "inv:parent"
	f.FactMeta = meta
	f.Kind = model.SessionKindUser
	f.NativeID = "parent"
	k.IngestFact(f)
	if _, err := k.ExecuteSlashCommand(ctx, meta.SID, "compact", ""); err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactInputsObserved{FactMeta: meta, Inputs: []model.PendingInput{{RequestID: "q"}}})
	deny()
	k.IngestFact(model.FactInputsObserved{FactMeta: meta})
	k.IngestFact(model.FactApprovalRequested{FactMeta: meta, Approval: model.Approval{ApprovalID: "ap", SessionID: meta.SID}})
	deny()
}

func TestInputNotificationRecoveryAndDelete(t *testing.T) {
	k, _, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	meta := model.FactMeta{SID: "agy:demo", TsMs: clk.NowMs()}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, AgentID: "antigravity", AccountID: "inv/acc1", NativeID: "demo"})
	for _, id := range []string{"live", "stale"} {
		if err := st.SaveNotification(&model.HostNotification{SessionID: meta.SID, NotifID: "input:agy:demo:" + id, Kind: model.NotificationKindNeedsInput}); err != nil {
			t.Fatal(err)
		}
	}
	sub := k.proj.Subscribe("observer")
	defer k.proj.Unsubscribe("observer")
	if err := k.restoreInputNotifications(); err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactInputsObserved{FactMeta: meta, Replay: true, Inputs: []model.PendingInput{{RequestID: "live"}}})
	if _, err := k.ExecuteSlashCommand(context.Background(), meta.SID, "compact", ""); err == nil {
		t.Fatal("live input gate lost after restart")
	}
	got, err := st.ListUnreadNotifications(20)
	if err != nil || len(got) != 1 || got[0].NotifID != "input:agy:demo:live" {
		t.Fatal(got, err)
	}
	if _, _, err := k.DeleteSession(context.Background(), meta.SID, true); err != nil {
		t.Fatal(err)
	}
	if got, err := st.ListUnreadNotifications(20); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	seen := map[string]int{}
	for len(sub.Ch) > 0 {
		if d := <-sub.Ch; d.NotificationAcked != nil {
			seen[d.NotificationAcked.NotifID]++
		}
	}
	if seen["input:agy:demo:stale"] != 1 || seen["input:agy:demo:live"] != 1 {
		t.Fatal(seen)
	}
}

func TestOverflowAndReplayGap(t *testing.T) {
	k, _, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	const sid = "inv:replay"
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "replay"})
	a, _ := k.getActor(sid)
	sub := a.Subscribe("slow")
	for i := 0; i <= cap(sub.Ch); i++ {
		sub.TrySend(model.SessionEvent{Seq: uint64(i + 1)})
	}
	select {
	case <-sub.Done():
		if !sub.NeedsResync() {
			t.Fatal("missing resync flag")
		}
	default:
		t.Fatal("subscriber did not close")
	}
	a.mu.Lock()
	a.state.Hydrated = true
	a.state.Record.HeadSeq = 4
	a.mu.Unlock()
	appendSeq := func(seq uint64) {
		if err := st.AppendEvents([]model.SessionEvent{{SessionID: sid, Seq: seq, Kind: model.EventDetailPatch}}); err != nil {
			t.Fatal(err)
		}
	}
	attach := func(snap bool) {
		ar, err := k.AttachSession("client", sid, 1, false, 20)
		if err != nil || ar.WillSendSnapshot != snap || ar.HeadSeq != 4 || ar.ReplayToSeq != 4 {
			t.Fatal(ar, err)
		}
		if snap && (ar.Snapshot == nil || ar.Snapshot.SnapshotSeq != 4 || ar.Detail.HeadSeq != 4 || len(ar.ReplayEvents) != 0) {
			t.Fatal(ar)
		}
		if !snap && len(ar.ReplayEvents) != 3 {
			t.Fatal(ar.ReplayEvents)
		}
	}
	appendSeq(2)
	attach(true)
	appendSeq(4)
	attach(true)
	appendSeq(3)
	attach(false)
}

func TestAutomaticAttachmentFailureAndResend(t *testing.T) {
	for _, mode := range []string{"dequeue", "flush"} {
		t.Run(mode, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true}
			k, rt, clk, st := newInvariantKernel(t, caps)
			const sid = "inv:badfile"
			k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "badfile", Capabilities: &caps})
			a, _ := k.getActor(sid)
			a.mu.Lock()
			a.state.Queue = model.QueueState{SessionID: sid, Items: []model.QueueItem{
				{ItemID: "bad", SessionID: sid, State: model.QueueItemStateQueued, FlushOnIdle: mode == "flush", Attachments: []model.AttachmentRef{{BlobID: "missing"}}},
				{ItemID: "next", SessionID: sid, State: model.QueueItemStateQueued, Position: 1},
			}}
			a.mu.Unlock()
			sub := a.Subscribe("queue")
			if mode == "flush" {
				k.tryFlushPendingOnIdle(a)
			} else {
				k.tryDequeue(sid)
			}
			select {
			case ev := <-sub.Ch:
				if ev.DetailPatch == nil || ev.DetailPatch.Queue == nil || !ev.DetailPatch.Queue.Paused || ev.DetailPatch.Queue.Items[0].State != model.QueueItemStateNeedsConfirm {
					t.Fatal(ev)
				}
			default:
				t.Fatal("no queue patch")
			}
			before, err := st.LoadQueueState(sid)
			if err != nil || !before.Paused || before.PausedReason == "" || len(before.Items) != 2 || before.Items[0].State != model.QueueItemStateNeedsConfirm || before.Items[0].FlushOnIdle || before.Items[1].State != model.QueueItemStateQueued {
				t.Fatal(before, err)
			}
			if _, _, err := k.ResolveDispatchConfirmation(sid, "bad", model.DispatchConfirmActionResend); err == nil {
				t.Fatal("invalid resend accepted")
			}
			k.tryDequeue(sid)
			k.tryFlushPendingOnIdle(a)
			after, err := st.LoadQueueState(sid)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("resend changed persisted queue", after, err)
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			s := a.state
			if !s.QueuePausedBySystem || !s.Queue.Paused || s.Queue.Version != before.Version || s.Queue.Items[0].State != model.QueueItemStateNeedsConfirm || s.AttentionFlags&model.AttentionNeedsConfirm == 0 || s.Foreground.Kind != FGNone || rt.sendCalls.Load() != 0 || len(sub.Ch) != 0 {
				t.Fatal("failed resend changed actor", s.Queue)
			}
		})
	}
}

func TestChildWritesForbidden(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, rt, clk, st := newInvariantKernel(t, caps)
	const sid = "inv:child"
	ctx := context.Background()
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: clk.NowMs()}, AgentID: "inv", AccountID: "inv/acc1", NativeID: "child", Kind: model.SessionKindSubagent, Capabilities: &caps})
	a, _ := k.getActor(sid)
	a.mu.Lock()
	a.state.Queue.Items = []model.QueueItem{{ItemID: "item", State: model.QueueItemStateQueued, Text: "keep"}}
	a.state.PendingApprovals["ap"] = model.Approval{ApprovalID: "ap", SessionID: sid, State: model.ApprovalStatePending}
	before := a.SnapshotLocked(clk.NowMs())
	a.mu.Unlock()
	check := func(err error) {
		t.Helper()
		de, ok := err.(*model.DomainError)
		if !ok || de.Code != model.ErrorCodeForbidden {
			t.Fatalf("expected forbidden, got %v", err)
		}
	}
	_, _, err := k.SetSessionConfig(ctx, sid, nil, nil, 0)
	check(err)
	title := "changed"
	_, _, err = k.AnnotateSession(sid, &title, nil, nil, nil)
	check(err)
	_, _, _, err = k.DecideApproval(ctx, model.ApprovalDecision{SessionID: sid, ApprovalID: "ap", Action: model.ApprovalActionApproveOnce}, "device")
	check(err)
	_, _, err = k.PutDraft(sid, "device", "changed", nil, 0)
	check(err)
	_, err = k.SubmitInput(ctx, SubmitInputParams{SessionID: sid, Mode: model.SubmitInputModeEnqueue, Text: "changed"})
	check(err)
	_, _, err = k.EditQueueItem(sid, "item", 0, "changed", nil, 0, nil, "")
	check(err)
	_, _, err = k.MoveQueueItem(sid, "item", 0, 0)
	check(err)
	_, _, err = k.SetQueuePaused(sid, true, "changed")
	check(err)
	_, _, _, _, err = k.FlushQueueItem(ctx, sid, "item", model.SubmitInputModeDispatchNow)
	check(err)
	_, _, _, err = k.PullQueueItemToDraft(sid, "item", "device", 0)
	check(err)
	_, _, err = k.ResolveDispatchConfirmation(sid, "item", model.DispatchConfirmActionDiscard)
	check(err)
	_, _, err = k.RemoveQueueItem(sid, "item", 0)
	check(err)
	_, _, err = k.DeleteSession(ctx, sid, false)
	check(err)
	if got, ok := k.getActor(sid); !ok || got != a {
		t.Fatal("child deleted")
	}
	if ann, _ := st.GetAnnotation(sid); ann != nil {
		t.Fatal("annotation persisted")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !reflect.DeepEqual(before, a.SnapshotLocked(clk.NowMs())) || rt.sendCalls.Load() != 0 {
		t.Fatal("child mutated")
	}
}

func TestRecoveredInputBlocksDispatchUntilScan(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, InteractiveInput: model.InputCapabilityObserveOnly}
	k, rt, clk, st := newInvariantKernel(t, caps)
	ctx := context.Background()
	const sid = "inv:recover"
	meta := model.FactMeta{SID: sid, TsMs: clk.NowMs()}
	k.IngestFact(model.FactSessionDiscovered{FactMeta: meta, AgentID: "inv", AccountID: "inv/acc1", NativeID: "recover", Capabilities: &caps})
	if err := st.SaveNotification(&model.HostNotification{SessionID: sid, NotifID: "input:" + sid + ":pending", Kind: model.NotificationKindNeedsInput}); err != nil {
		t.Fatal(err)
	}
	if err := k.restoreInputNotifications(); err != nil {
		t.Fatal(err)
	}
	a, _ := k.getActor(sid)
	a.mu.Lock()
	a.state.Queue.Items = []model.QueueItem{{ItemID: "item", State: model.QueueItemStateQueued}}
	a.onSettle = nil // Drive dequeue synchronously.
	if ShouldScheduleDequeue(a.state) || CanAcceptForegroundTurn(a.state) || ComputeActionBlockReason(a.state) == "" {
		a.mu.Unlock()
		t.Fatal("restart dispatch gate missing")
	}
	a.mu.Unlock()
	k.tryDequeue(sid)
	if _, err := k.ExecuteSlashCommand(ctx, sid, "compact", ""); err == nil {
		t.Fatal("slash bypass")
	}
	if got, err := st.ListUnreadNotifications(20); err != nil || len(got) != 1 {
		t.Fatal("premature ack", got, err)
	}
	k.IngestFact(model.FactInputsObserved{FactMeta: meta, Replay: true})
	if got, err := st.ListUnreadNotifications(20); err != nil || len(got) != 0 {
		t.Fatal("missing ack", got, err)
	}
	if _, err := k.ExecuteSlashCommand(ctx, sid, "compact", ""); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !ShouldScheduleDequeue(a.state) || rt.sendCalls.Load() != 0 || a.state.Foreground.Kind != FGNone {
		t.Fatal("incorrect gate after empty scan")
	}
}
