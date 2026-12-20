package quota

import (
	"context"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type flight struct {
	done       chan struct{}
	last       time.Time
	generation uint64
	startGen   uint64
	activity   int64
	failed     bool
	latest     model.QuotaSample
}

type Service struct {
	db      *store.Store
	reg     *agent.Registry
	mu      sync.Mutex
	agents  map[string]*flight
	publish func(string)
	recover func(string, *model.AgentQuota)
}

func New(db *store.Store, r *agent.Registry, publish func(string), recover func(string, *model.AgentQuota)) *Service {
	return &Service{db: db, reg: r, agents: map[string]*flight{}, publish: publish, recover: recover}
}

func (s *Service) get(id string) *flight {
	if s.agents[id] == nil {
		s.agents[id] = &flight{}
	}
	return s.agents[id]
}

func (s *Service) Current(state model.AgentSources) *model.AgentQuota {
	s.mu.Lock()
	f := *s.get(state.AgentID)
	samples, _ := s.db.ListEligibleQuotaSamples(state.AgentID)
	s.mu.Unlock()
	now := time.Now()
	if len(f.latest.Windows) > 0 {
		samples = append(samples, f.latest)
	}
	if q := Elect(state, samples, f.activity, now.UnixMilli(), f.failed); q != nil {
		return q
	}
	w, _ := s.db.LocalUsageWindows(state.AgentID, now)
	return &model.AgentQuota{Windows: w, Signal: model.QuotaSignalLocal, ObservedMs: now.UnixMilli(), SourceNote: "本地统计"}
}

func (s *Service) Activity(id string, at int64, reset bool) {
	s.mu.Lock()
	f := s.get(id)
	f.activity = max(f.activity, at)
	if reset {
		f.generation++
		f.latest = model.QuotaSample{}
		f.failed = true
		_ = s.db.ClearStandardQuotaSamples(id)
	} else {
		if len(f.latest.Windows) == 0 {
			qs, _ := s.db.ListEligibleQuotaSamples(id)
			for _, q := range qs {
				if q.Origin != "rollout" {
					f.latest = q
					break
				}
			}
		}
		if len(f.latest.Windows) > 0 {
			f.latest.ActivityMs = f.activity
			_ = s.db.UpsertQuotaSample(f.latest)
		}
	}
	s.mu.Unlock()
	s.publish(id)
}

func (s *Service) Push(id string, w []model.QuotaWindow, at int64) {
	s.mu.Lock()
	f := s.get(id)
	if len(w) == 0 || f.latest.ObservedMs > at || at > time.Now().Add(time.Minute).UnixMilli() {
		s.mu.Unlock()
		return
	}
	f.generation++
	s.accept(id, f, w, at)
	s.mu.Unlock()
	s.notify(id)
}

func (s *Service) accept(id string, f *flight, w []model.QuotaWindow, at int64) {
	f.failed = len(w) == 0
	if f.failed {
		return
	}
	origin := "rpc"
	if d, ok := s.reg.Driver(id); ok && sources.Layout(d).Transcript {
		origin = "cli"
	}
	f.latest = model.QuotaSample{SourceID: s.reg.Standard(id), Origin: origin, Windows: w, ObservedMs: at, ActivityMs: f.activity}
	_ = s.db.UpsertQuotaSample(f.latest)
}

func (s *Service) notify(id string) {
	s.publish(id)
	state, _ := s.db.ListDataSources(id)
	s.recover(id, s.Current(state))
}

func (s *Service) Refresh(ctx context.Context, id string, post bool) {
	s.mu.Lock()
	f := s.get(id)
	if ch := f.done; ch != nil {
		gen := f.generation
		s.mu.Unlock()
		select {
		case <-ch:
			s.mu.Lock()
			retry := f.failed && gen == f.generation && len(f.latest.Windows) == 0 && f.startGen != gen
			s.mu.Unlock()
			if retry {
				s.Refresh(ctx, id, false)
			}
		case <-ctx.Done():
		}
		return
	}
	if post && time.Since(f.last) < time.Minute {
		s.mu.Unlock()
		return
	}
	gen := f.generation
	f.startGen = gen
	f.last = time.Now()
	f.done = make(chan struct{})
	s.mu.Unlock()
	defer func() { s.mu.Lock(); close(f.done); f.done = nil; s.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var w []model.QuotaWindow
	if rt, e := s.reg.AcquireRuntime(ctx, s.reg.Standard(id)); e == nil {
		if v, e := rt.RefreshQuota(ctx); e == nil {
			w = v
		}
	}
	s.mu.Lock()
	valid := gen == f.generation
	if valid {
		s.accept(id, f, w, time.Now().UnixMilli())
	}
	s.mu.Unlock()
	if valid {
		s.notify(id)
	}
}
