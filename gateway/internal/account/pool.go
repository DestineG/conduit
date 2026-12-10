package account

import (
	"context"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const (
	DefaultMaxSlots = 3
	DefaultIdleTTL  = 10 * time.Minute
)

type poolSlot struct {
	accountID string
	agentID   string
	rt        driver.Runtime
	lastUsed  time.Time
	activeOps int
	resident  bool
}

// RuntimePool manages lazy-started per-account driver runtimes with an LRU idle cap (default 3)
// and automatic 10-minute idle eviction.
type RuntimePool struct {
	mu          sync.Mutex
	maxSlots    int
	idleTTL     time.Duration
	slots       map[string]*poolSlot
	drivers     map[string]driver.Driver
	sink        driver.FactSink
	busyChecker func(accountID string) bool
	poolCtx     context.Context
	poolCancel  context.CancelFunc
	stopCh      chan struct{}
	stopped     bool
}

func (p *RuntimePool) SetBusyChecker(fn func(accountID string) bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.busyChecker = fn
}

func NewRuntimePool(maxSlots int, idleTTL time.Duration, sink driver.FactSink) *RuntimePool {
	if maxSlots <= 0 {
		maxSlots = DefaultMaxSlots
	}
	if idleTTL <= 0 {
		idleTTL = DefaultIdleTTL
	}
	poolCtx, poolCancel := context.WithCancel(context.Background())
	p := &RuntimePool{
		maxSlots:   maxSlots,
		idleTTL:    idleTTL,
		slots:      make(map[string]*poolSlot),
		drivers:    make(map[string]driver.Driver),
		sink:       sink,
		poolCtx:    poolCtx,
		poolCancel: poolCancel,
		stopCh:     make(chan struct{}),
	}
	go p.reapLoop()
	return p
}

func (p *RuntimePool) RegisterDriver(d driver.Driver) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drivers[d.ID()] = d
}

func (p *RuntimePool) Driver(agentID string) (driver.Driver, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	d, ok := p.drivers[agentID]
	return d, ok
}

func (p *RuntimePool) ListDrivers() []driver.Driver {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]driver.Driver, 0, len(p.drivers))
	for _, d := range p.drivers {
		out = append(out, d)
	}
	return out
}

func (p *RuntimePool) IsActive(accountID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.slots[accountID]
	return ok
}

// ListActiveRuntimes returns a snapshot of currently started account runtimes without lazy-starting new ones.
func (p *RuntimePool) ListActiveRuntimes() map[string]driver.Runtime {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]driver.Runtime, len(p.slots))
	for accID, sl := range p.slots {
		if sl != nil && sl.rt != nil {
			out[accID] = sl.rt
		}
	}
	return out
}

// Pin increments the active operation count on an account slot so it cannot be
// evicted by LRU capacity pressure or idle reaping (#375 P1-1).
func (p *RuntimePool) Pin(accountID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if sl, ok := p.slots[accountID]; ok {
		sl.activeOps++
		sl.lastUsed = time.Now()
	}
}

// Unpin decrements the active operation count on an account slot.
func (p *RuntimePool) Unpin(accountID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if sl, ok := p.slots[accountID]; ok {
		if sl.activeOps > 0 {
			sl.activeOps--
		}
		sl.lastUsed = time.Now()
	}
}

// Acquire returns a started driver.Runtime for env, lazily opening it and evicting
// the least-recently-used idle slot if the pool is at capacity.
func (p *RuntimePool) Acquire(ctx context.Context, env driver.AccountEnv) (driver.Runtime, error) {
	p.mu.Lock()
	if sl, ok := p.slots[env.AccountID]; ok {
		sl.lastUsed = time.Now()
		rt := sl.rt
		p.mu.Unlock()
		return rt, nil
	}
	drv, ok := p.drivers[env.AgentID]
	if !ok {
		p.mu.Unlock()
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "driver not registered: "+env.AgentID)
	}

	// Evict LRU idle slot if non-resident slots are at capacity (#378 P1-B, #432 P0-1:
	// resident slots never count toward LRU cap and are never evicted by LRU).
	var toStop driver.Runtime
	nonResidentCount := 0
	for _, sl := range p.slots {
		if !sl.resident {
			nonResidentCount++
		}
	}
	if !env.Resident && nonResidentCount >= p.maxSlots {
		var victimKey string
		var oldest time.Time
		for k, sl := range p.slots {
			if sl.resident || sl.activeOps > 0 || (p.busyChecker != nil && p.busyChecker(k)) {
				continue
			}
			if victimKey == "" || sl.lastUsed.Before(oldest) {
				victimKey = k
				oldest = sl.lastUsed
			}
		}
		if victimKey != "" {
			toStop = p.slots[victimKey].rt
			delete(p.slots, victimKey)
		}
	}
	sink := p.sink
	poolCtx := p.poolCtx
	p.mu.Unlock()

	if toStop != nil {
		_ = toStop.Stop()
	}

	rt, err := drv.OpenRuntime(ctx, env)
	if err != nil {
		return nil, err
	}
	// #432 P0-1: Always start long-lived singleton runtimes with poolCtx, NEVER short-lived caller/WS ctx!
	if err := rt.Start(poolCtx, sink); err != nil {
		_ = rt.Stop()
		return nil, err
	}

	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		_ = rt.Stop()
		return nil, model.NewError(model.ErrorCodeAgentUnavailable, "runtime pool closed")
	}
	if existing, exists := p.slots[env.AccountID]; exists {
		existing.lastUsed = time.Now()
		if env.Resident {
			existing.resident = true
		}
		p.mu.Unlock()
		_ = rt.Stop()
		return existing.rt, nil
	}
	p.slots[env.AccountID] = &poolSlot{
		accountID: env.AccountID,
		agentID:   env.AgentID,
		rt:        rt,
		lastUsed:  time.Now(),
		resident:  env.Resident,
	}
	p.mu.Unlock()
	return rt, nil
}

// Evict stops and removes a specific account runtime from the pool.
func (p *RuntimePool) Evict(accountID string) {
	p.mu.Lock()
	sl, ok := p.slots[accountID]
	if ok {
		delete(p.slots, accountID)
	}
	p.mu.Unlock()
	if ok && sl.rt != nil {
		_ = sl.rt.Stop()
	}
}

func (p *RuntimePool) Close() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	close(p.stopCh)
	if p.poolCancel != nil {
		p.poolCancel()
	}
	runtimes := make([]driver.Runtime, 0, len(p.slots))
	for k, sl := range p.slots {
		runtimes = append(runtimes, sl.rt)
		delete(p.slots, k)
	}
	p.mu.Unlock()
	for _, rt := range runtimes {
		if rt != nil {
			_ = rt.Stop()
		}
	}
}

func (p *RuntimePool) reapLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.reapIdle()
		}
	}
}

func (p *RuntimePool) reapIdle() {
	cutoff := time.Now().Add(-p.idleTTL)
	var victims []driver.Runtime
	var releasers []driver.IdleReleaser
	p.mu.Lock()
	for k, sl := range p.slots {
		if !sl.resident && sl.activeOps == 0 && (p.busyChecker == nil || !p.busyChecker(k)) && sl.lastUsed.Before(cutoff) {
			if rel, ok := sl.rt.(driver.IdleReleaser); ok {
				// #466 P1-3: Release subprocess only; keep Runtime & rollout poller alive.
				releasers = append(releasers, rel)
				sl.lastUsed = time.Now()
				continue
			}
			victims = append(victims, sl.rt)
			delete(p.slots, k)
		}
	}
	p.mu.Unlock()
	for _, rel := range releasers {
		_ = rel.ReleaseIdle()
	}
	for _, rt := range victims {
		if rt != nil {
			_ = rt.Stop()
		}
	}
}
