package agent

import (
	"context"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type startup struct {
	observers []func(driver.Runtime)
	done      chan struct{}
	rt        driver.Runtime
	err       error
}

type slot struct {
	d     driver.Driver
	env   driver.RuntimeEnv
	rt    driver.Runtime
	ready *startup
	last  time.Time
}

type Registry struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	slots   map[string]*slot
	sink    driver.FactSink
	busy    func(string) bool
	DataDir string
	once    sync.Once
}

func New(dir string, sink driver.FactSink) *Registry {
	ctx, cancel := context.WithCancel(context.Background())
	r := &Registry{ctx: ctx, cancel: cancel, DataDir: dir, sink: sink, slots: make(map[string]*slot)}
	r.wg.Go(r.reap)
	return r
}

func (r *Registry) RegisterDriver(d driver.Driver) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if prev := r.slots[d.ID()]; prev != nil && prev.rt == nil && prev.ready == nil {
		prev.d = d
	} else if prev == nil {
		r.slots[d.ID()] = &slot{d: d, env: driver.RuntimeEnv{QuotaSelection: new(atomic.Uint64), AgentID: d.ID(), CacheDir: filepath.Join(r.DataDir, "cache")}}
	}
}

func (r *Registry) Bind(id, source string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.slots[id].env.StandardSourceID = source
}

func (r *Registry) SetBusyChecker(f func(string) bool) { r.mu.Lock(); defer r.mu.Unlock(); r.busy = f }
func (r *Registry) Driver(id string) (driver.Driver, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.slots[id]
	if s == nil {
		return nil, false
	}
	return s.d, true
}

func (r *Registry) ListDrivers() (out []driver.Driver) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.slots {
		out = append(out, s.d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return
}

func (r *Registry) Env(id string) driver.RuntimeEnv {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s := r.slots[id]; s != nil {
		return s.env
	}
	return driver.RuntimeEnv{}
}

func (r *Registry) Standard(id string) string { return r.Env(id).StandardSourceID }
func (r *Registry) ListActiveRuntimes() map[string]driver.Runtime {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := map[string]driver.Runtime{}
	for _, s := range r.slots {
		if s.rt != nil {
			m[s.env.StandardSourceID] = s.rt
		}
	}
	return m
}

func (r *Registry) AcquireRuntime(ctx context.Context, source string) (driver.Runtime, error) {
	r.mu.Lock()
	if ctx.Err() != nil {
		r.mu.Unlock()
		return nil, ctx.Err()
	}
	if r.ctx.Err() != nil {
		r.mu.Unlock()
		return nil, context.Canceled
	}
	var s *slot
	for _, v := range r.slots {
		if source != "" && v.env.StandardSourceID == source {
			s = v
			break
		}
	}
	if s == nil {
		r.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "standard runtime unavailable")
	}
	s.last = time.Now()
	if rt := s.rt; rt != nil {
		r.mu.Unlock()
		return rt, nil
	}
	job := s.ready
	if job == nil {
		job = &startup{done: make(chan struct{})}
		s.ready = job
		env := s.env
		r.wg.Go(func() { r.start(s, env, job) })
	}
	r.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.ctx.Done():
		return nil, context.Canceled
	case <-job.done:
		return job.rt, job.err
	}
}

func (r *Registry) start(s *slot, env driver.RuntimeEnv, job *startup) {
	lifetime, stop := context.WithCancel(r.ctx)
	rt, err := s.d.OpenRuntime(lifetime, env)
	if err == nil {
		err = rt.Start(lifetime, r.sink)
	}
	r.mu.Lock()
	if r.ctx.Err() != nil {
		err = context.Canceled
	}
	if err != nil {
		r.mu.Unlock()
		stop()
		if rt != nil {
			_ = rt.Stop()
		}
		rt = nil
		r.mu.Lock()
	} else {
		s.rt = rt
		// Complete restoration before releasing existing waiters. Observers
		// may enter the kernel and must never run under the registry mutex.
		r.mu.Unlock()
		for _, observe := range job.observers {
			observe(rt)
		}
		r.mu.Lock()
		// The registry context owns successful starts.
		context.AfterFunc(r.ctx, stop)
	}
	job.rt, job.err = rt, err
	s.ready = nil
	close(job.done)
	r.mu.Unlock()
}

func (r *Registry) reap() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-t.C:
			for id, rt := range r.ListActiveRuntimes() {
				rel, ok := rt.(driver.IdleReleaser)
				if !ok {
					continue
				}
				r.mu.Lock()
				busy := r.busy
				idle := false
				for _, s := range r.slots {
					if s.env.StandardSourceID == id {
						idle = time.Since(s.last) > 15*time.Minute
					}
				}
				r.mu.Unlock()
				if idle && (busy == nil || !busy(id)) {
					_ = rel.ReleaseIdle()
				}
			}
		}
	}
}

func (r *Registry) Close() {
	r.once.Do(func() {
		r.mu.Lock()
		r.cancel()
		r.mu.Unlock()
		r.wg.Wait()
		for _, rt := range r.ListActiveRuntimes() {
			_ = rt.Stop()
		}
	})
}

// ObserveStartup atomically returns a published runtime or subscribes
// to the startup overlapping this actor's restoration.
func (r *Registry) ObserveStartup(source string, ready func(driver.Runtime)) driver.Runtime {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.slots {
		if source != "" && s.env.StandardSourceID == source {
			if s.rt == nil && s.ready != nil {
				s.ready.observers = append(s.ready.observers, ready)
			}
			return s.rt
		}
	}
	return nil
}
