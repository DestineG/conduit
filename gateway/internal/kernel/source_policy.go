package kernel

import (
	"context"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func (k *Kernel) source(id string) (model.DataSource, bool) {
	k.policyMu.RLock()
	defer k.policyMu.RUnlock()
	d, ok := k.policies[id]
	return d, ok
}

func (k *Kernel) install(state model.AgentSources) {
	k.policyMu.Lock()
	defer k.policyMu.Unlock()
	for id, d := range k.policies {
		if d.AgentID == state.AgentID {
			delete(k.policies, id)
		}
	}
	for _, d := range state.Sources {
		k.policies[d.SourceID] = d
		if d.Kind == model.SourceKindStandard {
			if gate := k.agents.Env(state.AgentID).QuotaSelection; gate != nil {
				rev := state.ConfigRev
				if !d.SessionsEnabled && !d.UsageEnabled {
					rev = 0
				}
				gate.Store(rev)
			}
		}
	}
}

func (k *Kernel) reserve(id string) (func(), error) {
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	if d, ok := k.source(id); !ok || d.ReadOnly || !d.SessionsEnabled {
		return nil, model.NewError(model.ErrorCodeForbidden, "enable standard sessions")
	}
	return k.reserveLocked(id), nil
}

// Caller holds bindingMu. Release outside any actor lock.
func (k *Kernel) reserveLocked(id string) func() {
	k.writes[id]++
	return func() { k.bindingMu.Lock(); k.writes[id]--; k.bindingMu.Unlock() }
}

func (k *Kernel) CheckAccess(id string) error {
	a, ok := k.getActor(id)
	if ok {
		a.mu.Lock()
		defer a.mu.Unlock()
		if k.currentActorLocked(a) {
			if a.state.Record.SourceReadOnly {
				return model.NewError(model.ErrorCodeForbidden, "read-only history")
			}
			return nil
		}
	}
	return model.NewError(model.ErrorCodeNotFound, "session unavailable")
}

func (k *Kernel) StandardEnabled(agent string) bool {
	d, ok := k.source(k.agents.Standard(agent))
	return ok && d.SessionsEnabled
}

func (k *Kernel) LoadSources(ctx context.Context) error {
	for _, drv := range k.agents.ListDrivers() {
		id := drv.ID()
		l := sources.Layout(drv)
		d, e := sources.Resolve(id, l, sources.Standard{}.Candidates(ctx, l)[0], model.SourceKindStandard, k.agents.DataDir)
		if e != nil {
			return e
		}
		if e = k.st.EnsureStandardSource(d); e != nil {
			return e
		}
		k.agents.Bind(id, d.SourceID)
		if _, e = k.ListDataSources(ctx, id, true); e != nil {
			return e
		}
	}
	return nil
}

func (k *Kernel) ListDataSources(ctx context.Context, id string, rediscover bool) (model.AgentSources, error) {
	drv, ok := k.agents.Driver(id)
	if !ok {
		return model.AgentSources{}, model.NewError(model.ErrorCodeNotFound, "agent unavailable")
	}
	if !rediscover {
		return k.st.ListDataSources(id)
	}
	k.applying.Lock()
	defer k.applying.Unlock()
	l := sources.Layout(drv)
	var found []model.DataSource
	if l.Tree != "" {
		for _, v := range (sources.ProfileTree{}).Candidates(ctx, l) {
			if d, e := sources.Resolve(id, l, v, model.SourceKindDiscovered, k.agents.DataDir); e == nil {
				found = append(found, d)
			}
		}
	}
	// Recheck previously selected paths even after the launcher disappears.
	// An unavailable row keeps its selection and its last verified history.
	previous, e := k.st.ListDataSources(id)
	if e != nil {
		return model.AgentSources{}, e
	}
	seen := map[string]bool{}
	for _, d := range found {
		seen[d.SourceID] = true
	}
	for _, d := range previous.Sources {
		if d.Kind != model.SourceKindDiscovered || seen[d.SourceID] {
			continue
		}
		d.SessionsEnabled = true
		x, err := sources.Open(d, l, k.agents.DataDir)
		d.Available = err == nil
		if x != nil {
			x.Close()
		}
		found = append(found, d)
	}
	if err := ctx.Err(); err != nil {
		return model.AgentSources{}, err
	}
	if e := k.st.UpsertDiscoveredSources(id, found); e != nil {
		return model.AgentSources{}, e
	}
	state, e := k.st.ListDataSources(id)
	if e == nil {
		k.install(state)
		k.publishAgent(id)
	}
	return state, e
}

func (k *Kernel) info(id string) model.AgentInfo {
	drv, ok := k.agents.Driver(id)
	if !ok {
		return model.AgentInfo{}
	}
	info := drv.Info()
	state, _ := k.st.ListDataSources(id)
	rev, _ := k.st.AgentDataState(id)
	info.SourcesRev = state.ConfigRev
	info.UsageRev = state.UsageRev
	info.CatalogRev = rev.CatalogRev
	for _, d := range state.Sources {
		if d.SessionsEnabled {
			info.SessionSourceCount++
			if !d.ReadOnly {
				info.CanCreate = info.DefaultCapabilities.CreateSession && info.Available
			}
		}
		if d.UsageEnabled {
			info.UsageSourceCount++
			info.Indexing = info.Indexing || d.ScanState == model.ScanStatePending || d.ScanState == model.ScanStateScanning
		}
	}
	info.Quota = k.quotas.Current(state)
	return info
}

func (k *Kernel) publishAgent(id string) {
	k.publishing.Lock()
	defer k.publishing.Unlock()
	if k.baseCtx.Err() == nil {
		if info := k.info(id); info.AgentID != "" {
			k.proj.SetAgent(info)
		}
	}
}

func (k *Kernel) RefreshAgentQuota(ctx context.Context, id string) (model.AgentInfo, uint64, error) {
	if _, ok := k.agents.Driver(id); !ok {
		return model.AgentInfo{}, 0, model.NewError(model.ErrorCodeNotFound, "agent unavailable")
	}
	k.collector.Resweep()
	k.quotas.Refresh(ctx, id, false)
	return k.info(id), k.proj.CurrentRev(), nil
}

func (k *Kernel) discoverLoop() {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	scanned := map[string]uint64{}
	for {
		for _, drv := range k.agents.ListDrivers() {
			id := drv.ID()
			state, _ := k.st.ListDataSources(id)
			for _, d := range state.Sources {
				if !d.SessionsEnabled {
					continue
				}
				if d.ReadOnly {
					k.history.Scan(k.baseCtx, d, k.external)
					continue
				}
				if scanned[id] != d.SessionGen {
					scanned[id] = d.SessionGen
					facts, _ := drv.ColdDiscover(k.baseCtx, k.agents.Env(id))
					for _, f := range facts {
						if current, ok := k.source(d.SourceID); ok && current.SessionGen == d.SessionGen {
							k.IngestFact(f)
						}
					}
				}
			}
		}
		select {
		case <-k.baseCtx.Done():
			return
		case <-tick.C:
		}
	}
}

func restrict(r *model.SessionRecord) {
	r.SourceReadOnly = true
	r.AuthorizedRoots = nil
	r.WorkspaceRoot = ""
	r.WorkspaceID = ""
	r.ReadonlyHint = "本地只读历史"
	r.Capabilities = model.Capabilities{HistoryPagination: true, Interrupt: model.InterruptCapabilityNone}
}

func (k *Kernel) page(ctx context.Context, r model.SessionRecord, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	if r.SourceReadOnly {
		return k.history.Page(ctx, r, req)
	}
	rt, e := k.agents.AcquireRuntime(ctx, r.SourceID)
	if e != nil {
		return driver.HistoryPageResult{}, e
	}
	return rt.FetchHistoryPage(ctx, req)
}

func (k *Kernel) external(rec model.SessionRecord) {
	k.bindingMu.Lock()
	d, ok := k.source(rec.SourceID)
	if !ok || !d.SessionsEnabled || d.SessionGen != rec.SessionGen || k.baseCtx.Err() != nil {
		k.bindingMu.Unlock()
		return
	}
	prior, e := k.st.FindSessionByNative(rec.AgentID, rec.SourceID, rec.NativeID)
	if e == nil {
		if prior.DetachedAtMs != 0 || prior.DeletedAtMs != 0 {
			k.bindingMu.Unlock()
			return
		}
		rec.SessionID = prior.SessionID
		rec.CreatedAtMs = prior.CreatedAtMs
		rec.HeadSeq = prior.HeadSeq
	} else if e != store.ErrNotFound {
		k.bindingMu.Unlock()
		return
	}
	if deleted, e := k.st.IsNativeSessionDeleted(rec.AgentID, rec.SourceID, rec.NativeID); deleted || e != nil {
		k.bindingMu.Unlock()
		return
	}
	restrict(&rec)
	a, exists := k.getActor(rec.SessionID)
	if !exists {
		if k.st.UpsertSession(&rec) != nil {
			k.bindingMu.Unlock()
			return
		}
		a = k.hydrateSession(rec, nil)
	}
	a.mu.Lock()
	hot := len(a.subs) > 0
	a.state.Record.UpdatedAtMs = rec.UpdatedAtMs
	if !hot {
		a.state.Hydrated = false
		a.state.Items = nil
		a.state.ItemIndex = map[string]int{}
	}
	k.proj.UpsertSessionRow(BuildSessionRow(a.state), false, false)
	a.mu.Unlock()
	k.bindingMu.Unlock()
	if !hot {
		return
	}
	page, e := k.history.Page(k.baseCtx, rec, driver.HistoryPageReq{Limit: 40})
	if e != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !k.currentActorLocked(a) {
		return
	}
	for _, it := range page.Items {
		if _, ok := a.state.ItemIndex[it.ItemID]; !ok {
			a.state.ItemIndex[it.ItemID] = len(a.state.Items)
			a.state.Items = append(a.state.Items, it)
			a.appendEventsLocked([]model.SessionEvent{{TsMs: it.UpdatedAtMs, Kind: model.EventItemUpsert, ItemUpsert: &it}})
		}
	}
}
