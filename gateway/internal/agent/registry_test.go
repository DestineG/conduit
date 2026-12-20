package agent

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
)

type stubDriver struct {
	driver.Driver
	starts, stops atomic.Int32
}

type stubRuntime struct {
	driver.Runtime
	owner *stubDriver
	ctx   context.Context
}

func (*stubDriver) ID() string { return "example" }
func (d *stubDriver) OpenRuntime(ctx context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	return &stubRuntime{owner: d, ctx: ctx}, nil
}

func (r *stubRuntime) Start(ctx context.Context, _ driver.FactSink) error {
	if r.owner.starts.Add(1) == 1 {
		return errors.New("transient")
	}
	return nil
}

func (r *stubRuntime) Stop() error { r.owner.stops.Add(1); return nil }
func TestStartRetryAndShutdown(t *testing.T) {
	d := new(stubDriver)
	r := New(t.TempDir(), nil)
	defer r.Close()
	r.RegisterDriver(d)
	r.Bind(d.ID(), "standard")
	if _, e := r.AcquireRuntime(t.Context(), "external"); e == nil {
		t.Fatal("external started")
	}
	if _, e := r.AcquireRuntime(t.Context(), "standard"); e == nil {
		t.Fatal("expected failed start")
	}
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			ctx, cancel := context.WithCancel(t.Context())
			rt, e := r.AcquireRuntime(ctx, "standard")
			cancel()
			if e != nil || rt.(*stubRuntime).ctx.Err() != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	r.Close()
	if d.starts.Load() != 2 || d.stops.Load() != 2 {
		t.Fatal(d.starts.Load(), d.stops.Load())
	}
	if _, e := r.AcquireRuntime(t.Context(), "standard"); e == nil {
		t.Fatal("started after shutdown")
	}
}
