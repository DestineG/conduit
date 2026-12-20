package kernel

import (
	"context"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func switchFixture(t *testing.T) (*Kernel, *SessionActor, *invFakeRuntime) {
	t.Helper()
	caps := model.Capabilities{SendMessage: true, Steer: true, AccountSwitchMode: model.AccountSwitchModeRebind}
	k, rt, _, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	a, _ := k.getActor("s")
	return k, a, rt
}

func waitSwitchSignal[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(4 * time.Second):
		t.Fatal("interleaving timed out")
	}
	panic("unreachable")
}

type delayedSendDriver struct {
	*invFakeDriver
	entered, resume chan struct{}
}
type delayedSendRuntime struct {
	*invFakeRuntime
	d *delayedSendDriver
}

func (d *delayedSendDriver) OpenRuntime(context.Context, driver.AccountEnv) (driver.Runtime, error) {
	return &delayedSendRuntime{d.rt, d}, nil
}
func (r *delayedSendRuntime) DecideApproval(ctx context.Context, _ string, _ model.ApprovalDecision) error {
	close(r.d.entered)
	select {
	case <-r.d.resume:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (r *delayedSendRuntime) SendTurn(context.Context, driver.SendTurnReq) (string, error) {
	r.sendCalls.Add(1)
	close(r.d.entered)
	<-r.d.resume
	return "", model.NewError(model.ErrorCodeQuotaExhausted, "late quota")
}
