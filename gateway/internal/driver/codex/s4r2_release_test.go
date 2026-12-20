package codex

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R2StopResolvesApprovalAfterCancellation(t *testing.T) {
	r, _ := scriptedRuntime(t, chat, syncCall{"thread/list", active, `{"data":[]}`})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ready := make(chan struct{}, 1)
	resolved := make(chan model.Approval, 1)
	var pending model.Approval
	if err := r.Start(ctx, func(f model.Fact) {
		switch v := f.(type) {
		case model.FactTopLevelSnapshot:
			ready <- struct{}{}
		case model.FactApprovalRequested:
			pending = v.Approval
		case model.FactApprovalResolved:
			resolved <- v.Approval
		}
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("initial sync timed out")
	}
	r.handleServerRequest(r.rpcGen, []byte("1"), "item/commandExecution/requestApproval", []byte(`{"threadId":"q","turnId":"t","itemId":"x"}`))
	if pending.State != model.ApprovalStatePending {
		t.Fatal(pending)
	}
	cancel()
	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case ap := <-resolved:
		if ap.ApprovalID != pending.ApprovalID || ap.Version != pending.Version+1 || ap.State != model.ApprovalStateExpired {
			t.Fatal(ap)
		}
	default:
		t.Fatal("Stop returned before terminal approval")
	}
}
