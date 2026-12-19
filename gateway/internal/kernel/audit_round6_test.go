package kernel

import (
	"bytes"
	"context"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type blockedOpenDriver struct {
	*invFakeDriver
	entered, resume chan struct{}
}

func (d *blockedOpenDriver) OpenRuntime(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	close(d.entered)
	select {
	case <-d.resume:
		return d.rt, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSteerDeletedDuringAcquire(t *testing.T) {
	caps := model.Capabilities{SendMessage: true, Steer: true}
	k, rt, clk, _ := newInvariantKernel(t, caps)
	d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
	k.accounts.Pool().RegisterDriver(d)
	k.IngestFact(auditFact("s", rt.accID))
	a, _ := k.getActor("s")
	a.mu.Lock()
	a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn", NativeTurnID: "native", Provenance: ProvenanceOurs}
	a.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "steer", Mode: model.SubmitInputModeSteer})
		done <- err
	}()
	select {
	case <-d.entered:
	case err := <-done:
		t.Fatalf("steer exited before acquisition: %v", err)
	case <-time.After(3 * time.Second):
		close(d.resume)
		t.Fatal("runtime acquisition never started")
	}
	a.mu.Lock()
	removed := k.deleteSessionAndUnlock("s", clk.NowMs(), a)
	close(d.resume)
	err := <-done
	if de, ok := err.(*model.DomainError); !removed || !ok || de.Code != model.ErrorCodeNotFound || rt.steerCalls.Load() != 0 {
		t.Fatalf("removed=%v err=%v steer calls=%d", removed, err, rt.steerCalls.Load())
	}
}

func TestUnloadWaitsForRowPublication(t *testing.T) {
	for _, op := range []string{"submit", "dispatch"} {
		t.Run(op, func(t *testing.T) {
			k, rt, clk, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
			k.IngestFact(auditFact("s", rt.accID))
			a, _ := k.getActor("s")
			a.mu.Lock()
			a.state.Foreground = ForegroundSlot{Kind: FGActive, TurnID: "turn"}
			if op == "dispatch" {
				rt.onSend = func(req driver.SendTurnReq) {
					k.IngestFact(model.FactTurnStarted{FactMeta: model.FactMeta{SID: "s", TsMs: clk.NowMs()}, TurnID: req.TurnID})
				}
				a.state.Foreground.Kind = FGDispatching
				a.state.Foreground.QueueItemID = "q"
				a.state.Queue.Items = []model.QueueItem{{ItemID: "q", SessionID: "s"}}
			}
			a.mu.Unlock()

			// Pin the projection at UpsertSessionRow without adding a production test hook.
			field := reflect.ValueOf(k.proj).Elem().FieldByName("mu")
			if field.Type() != reflect.TypeOf(sync.Mutex{}) {
				t.Fatal("unexpected projection lock")
			}
			mu := (*sync.Mutex)(field.Addr().UnsafePointer())
			mu.Lock()
			release := sync.OnceFunc(mu.Unlock)
			defer release()
			done := make(chan error, 1)
			go func() {
				if op == "dispatch" {
					k.dispatchTurnEffect(a, dispatchResult{Generation: a.generation, DeadlineMs: clk.NowMs() + 15000, AgentID: "inv", OwnerAccountID: rt.accID, AccountID: rt.accID, SendReq: driver.SendTurnReq{SessionID: "s", NativeID: "s", TurnID: "turn"}})
					done <- nil
					return
				}
				_, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "queue", Mode: model.SubmitInputModeEnqueue})
				done <- err
			}()
			buf := make([]byte, 1<<20)
			deadline := time.Now().Add(3 * time.Second)
			for !bytes.Contains(buf[:runtime.Stack(buf, true)], []byte("(*Engine).UpsertSessionRow(")) {
				select {
				case err := <-done:
					t.Fatalf("publication skipped: %v", err)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("publication never reached projection lock")
				}
				runtime.Gosched()
			}
			if a.mu.TryLock() {
				a.mu.Unlock()
				t.Error("actor released before row publication")
			}
			removed := make(chan bool, 1)
			started := make(chan struct{})
			go func() {
				close(started)
				a.mu.Lock()
				removed <- k.unloadSessionAndUnlock("s", clk.NowMs(), a, true)
			}()
			<-started
			release()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if !<-removed {
				t.Fatal("unload failed")
			}
			for _, row := range k.proj.Snapshot(true).Sessions {
				if row.SessionID == "s" {
					t.Fatal("removed row resurrected")
				}
			}
		})
	}
}

func TestApprovalExpiresDuringRuntimeAcquisition(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, rt, clk, st := newInvariantKernel(t, caps)
	d := &blockedOpenDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, make(chan struct{}), make(chan struct{})}
	k.accounts.Pool().RegisterDriver(d)
	k.IngestFact(auditFact("s", rt.accID))
	meta := model.FactMeta{SID: "s", TsMs: clk.NowMs()}
	ap := model.Approval{SessionID: "s", ApprovalID: "a", State: model.ApprovalStatePending, Version: 1}
	k.IngestFact(model.FactApprovalRequested{FactMeta: meta, Approval: ap})
	done := make(chan bool, 1)
	go func() {
		got, conflict, _, err := k.DecideApproval(t.Context(), model.ApprovalDecision{SessionID: "s", ApprovalID: "a", ExpectedVersion: 1, Action: model.ApprovalActionApproveOnce}, "device")
		done <- err == nil && conflict && got.State == model.ApprovalStateExpired
	}()
	select {
	case <-d.entered:
	case <-time.After(3 * time.Second):
		close(d.resume)
		t.Fatal("runtime not acquired")
	}
	ap.State = model.ApprovalStateExpired
	ap.Version++
	k.IngestFact(model.FactApprovalResolved{FactMeta: meta, Approval: ap})
	close(d.resume)
	if !<-done {
		t.Fatal("decision overwrote expiry")
	}
	if stored, err := st.GetApproval("a"); err != nil || stored.State != model.ApprovalStateExpired {
		t.Fatal(stored, err)
	}
}
