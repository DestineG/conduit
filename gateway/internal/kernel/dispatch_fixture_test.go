package kernel

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func dispatchFixture(t *testing.T) (*Kernel, *SessionActor, *invFakeRuntime) {
	t.Helper()
	caps := model.Capabilities{SendMessage: true, Steer: true}
	k, rt, _, _ := newInvariantKernel(t, caps)
	f := auditFact("s", rt.accID)
	f.Capabilities = &caps
	k.IngestFact(f)
	a, _ := k.getActor("s")
	return k, a, rt
}

func waitSignal[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(4 * time.Second):
		t.Fatal("interleaving timed out")
	}
	panic("unreachable")
}
