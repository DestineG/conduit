package quota

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type flight struct {
	evidence     *atomic.Uint64 // Shared by snapshots, advanced under Service.mu.
	done         chan struct{}
	last         time.Time
	generation   uint64
	startGen     uint64
	activity     int64
	failed       bool
	authRequired bool
	latest       model.QuotaSample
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
		s.agents[id] = &flight{evidence: new(atomic.Uint64)}
	}
	return s.agents[id]
}

// EvidenceReader binds a lock-free revision read before taking any actor lock.
func (s *Service) EvidenceReader(id string) func() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.get(id).evidence.Load
}

func (s *Service) Current(state model.AgentSources) *model.AgentQuota {
	s.mu.Lock()
	f := *s.get(state.AgentID)
	samples, _ := s.db.ListEligibleQuotaSamples(state.AgentID)
	s.mu.Unlock()
	now := time.Now()
	if len(f.latest.Windows) > 0 && s.db.StandardQuotaEnabled(state.AgentID) {
		samples = append(samples, f.latest)
	}
	q := Elect(state, samples, f.activity, now.UnixMilli(), f.failed)
	if q == nil {
		w, _ := s.db.LocalUsageWindows(state.AgentID, now)
		q = &model.AgentQuota{Windows: w, Signal: model.QuotaSignalLocal, ObservedMs: now.UnixMilli(), SourceNote: "本地统计"}
	}
	if f.authRequired && s.db.StandardQuotaEnabled(state.AgentID) {
		q.StatusCode = "DESKTOP_AUTH_REQUIRED"
	}
	return q
}

func (s *Service) Activity(id string, at int64, reset bool) {
	s.mu.Lock()
	f := s.get(id)
	f.activity = max(f.activity, at)
	if reset {
		f.generation++
		f.evidence.Add(1)
		f.latest = model.QuotaSample{}
		f.authRequired = false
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
	s.PushCaptured(id, w, at, 0)
}

func (s *Service) CurrentSelection(id string, rev uint64) bool {
	// Synchronous observations have no separate driver capture.
	if rev == 0 {
		return true
	}
	gate := s.reg.Env(id).QuotaSelection
	return gate != nil && gate.Load() == rev
}

func (s *Service) PushCaptured(id string, w []model.QuotaWindow, at int64, selection uint64) {
	s.PushDesktop(model.FactQuotaUpdated{FactMeta: model.FactMeta{AgentID: id}, Windows: w, AsOfMs: at, SelectionRev: selection})
}

func (s *Service) PushDesktop(push model.FactQuotaUpdated) {
	id, w, at, selection := push.AgentID, push.Windows, push.AsOfMs, push.SelectionRev
	s.mu.Lock()
	f := s.get(id)
	if push.Desktop.Retired() || !s.CurrentSelection(id, selection) || !s.db.StandardQuotaEnabled(id) || len(w) == 0 || f.latest.ObservedMs > at || at > time.Now().Add(time.Minute).UnixMilli() {
		s.mu.Unlock()
		return
	}
	f.generation++
	s.accept(id, f, w, at, selection, push.Desktop, nil)
	rev := f.evidence.Load()
	s.mu.Unlock()
	s.notify(id, rev, 0, selection, push.Desktop)
}

func (s *Service) accept(id string, f *flight, w []model.QuotaWindow, at int64, selection uint64, desktop, transport model.Retirement) {
	f.evidence.Add(1) // A failed refresh also supersedes earlier recovery.
	f.authRequired = false
	f.failed = len(w) == 0
	if f.failed {
		return
	}
	origin := "rpc"
	if d, ok := s.reg.Driver(id); ok && sources.Layout(d).Transcript {
		origin = "cli"
	}
	sample := model.QuotaSample{SourceID: s.reg.Standard(id), Origin: origin, Windows: w, ObservedMs: at, ActivityMs: f.activity}
	if err := s.db.UpsertDesktopQuota(sample, selection, desktop, transport); err != nil {
		f.failed = true
		return
	}
	f.latest = sample
}

func (s *Service) notify(id string, rev uint64, startedAtMs int64, selection uint64, desktop model.Retirement) {
	s.notifyRead(id, rev, startedAtMs, selection, desktop, nil)
}

func (s *Service) notifyRead(id string, rev uint64, startedAtMs int64, selection uint64, desktop, transport model.Retirement) {
	s.publish(id)
	// Display election may favor an external rollout. Recovery uses only
	// the accepted desktop observation, unless superseded during publication.
	s.mu.Lock()
	f := *s.get(id)
	s.mu.Unlock()
	if desktop.Retired() || transport.Retired() || !s.CurrentSelection(id, selection) || f.evidence.Load() != rev || f.failed || !s.db.StandardQuotaEnabled(id) {
		return
	}
	sample := f.latest
	signal := model.QuotaSignalDesktopRPC
	if sample.Origin == "cli" {
		signal = model.QuotaSignalDesktopCLI
	}
	s.recover(id, &model.AgentQuota{Desktop: desktop, Transport: transport, SelectionRev: selection, EvidenceRev: rev, StartedAtMs: startedAtMs, Signal: signal, SourceID: sample.SourceID, ObservedMs: sample.ObservedMs, Windows: sample.Windows})
}

func (s *Service) Refresh(ctx context.Context, id string, post bool) {
	s.mu.Lock()
	f := s.get(id)
	if !s.db.StandardQuotaEnabled(id) {
		s.mu.Unlock()
		return
	}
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
	var selection uint64
	if gate := s.reg.Env(id).QuotaSelection; gate != nil {
		selection = gate.Load()
	}
	f.startGen = gen
	f.last = time.Now()
	startedAtMs := f.last.UnixMilli()
	f.done = make(chan struct{})
	s.mu.Unlock()
	defer func() { s.mu.Lock(); close(f.done); f.done = nil; s.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var read driver.QuotaRead
	var w []model.QuotaWindow
	rt, err := s.reg.AcquireRuntime(ctx, s.reg.Standard(id))
	if err == nil && s.db.StandardQuotaEnabled(id) {
		w, err = rt.RefreshQuota(driver.CaptureQuotaRead(ctx, &read))
	}
	if err != nil {
		w = nil
	}
	s.mu.Lock()
	desktop, transport := read.Desktop, read.Transport
	valid := gen == f.generation && s.db.StandardQuotaEnabled(id) && !desktop.Retired() && !transport.Retired() && s.CurrentSelection(id, selection)
	if valid {
		s.accept(id, f, w, time.Now().UnixMilli(), selection, desktop, transport)
		var de *model.DomainError
		f.authRequired = errors.As(err, &de) && de.Code == model.ErrorCodeDesktopAuthRequired
	}
	rev := f.evidence.Load()
	s.mu.Unlock()
	if valid {
		s.notifyRead(id, rev, startedAtMs, selection, desktop, transport)
	}
}

// SelectionChanged fences pending desktop calls, even if the standard
// source is enabled again before an earlier refresh returns.
func (s *Service) SelectionChanged(state model.AgentSources) {
	for _, d := range state.Sources {
		if d.Kind != model.SourceKindStandard || d.SessionsEnabled || d.UsageEnabled {
			continue
		}
		s.mu.Lock()
		f := s.get(state.AgentID)
		f.generation++
		f.evidence.Add(1)
		f.latest = model.QuotaSample{}
		f.activity = 0
		f.failed = true
		f.authRequired = false
		f.last = time.Time{}
		s.mu.Unlock()
	}
}
