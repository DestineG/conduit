package kernel

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type SourceResult struct {
	store.DataSourceResult
	AppliedRev       uint64
	ScannedUsageRows int64
}

func (k *Kernel) SetDataSources(ctx context.Context, id string, rev uint64, selections []model.SourceSelection, custom []model.CustomSource, forget []string) (SourceResult, error) {
	var out SourceResult
	drv, ok := k.agents.Driver(id)
	if !ok {
		return out, model.NewError(model.ErrorCodeNotFound, "agent unavailable")
	}
	u := store.DataSourceUpdate{AgentID: id, ExpectedConfigRev: rev, Selections: selections, ForgetCustomIDs: forget}
	for _, v := range custom {
		l := sources.Layout(drv)
		p := sources.Custom{Path: v.Root, Label: v.Label}
		d, err := sources.Resolve(id, l, p.Candidates(ctx, l)[0], model.SourceKindCustom, k.agents.DataDir)
		if err != nil {
			return out, model.NewError(model.ErrorCodeInvalidArgument, "invalid source directory")
		}
		d.SessionsEnabled = v.SessionsEnabled
		d.UsageEnabled = v.UsageEnabled
		u.Add = append(u.Add, d)
	}
	k.applying.Lock()
	defer k.applying.Unlock()
	before, _ := k.st.ListDataSources(id)
	result, e := k.apply(u)
	if e != nil {
		if errors.Is(e, store.ErrConflict) {
			return out, model.NewError(model.ErrorCodeConflict, "sources changed or standard runtime busy")
		}
		return out, model.NewError(model.ErrorCodeInvalidArgument, "invalid source selection")
	}
	out.DataSourceResult = result
	if result.State.ConfigRev != rev {
		// Give small selections an immediate result without delaying large imports.
		enabled := map[string]model.DataSource{}
		for _, d := range before.Sources {
			enabled[d.SourceID] = d
		}
		quick, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
		defer cancel()
		for _, d := range result.State.Sources {
			old := enabled[d.SourceID]
			if !old.UsageEnabled && d.UsageEnabled {
				out.ScannedUsageRows += k.collector.Scan(quick, d, sources.Layout(drv), true)
			}
			if d.ReadOnly && d.SessionsEnabled && !old.SessionsEnabled {
				k.history.Scan(quick, d, k.external)
			}
		}
		if fresh, err := k.st.ListDataSources(id); err == nil {
			out.State = fresh
		}
		k.collector.Resweep()
		k.publishAgent(id)
	}
	out.AppliedRev = k.proj.CurrentRev()
	return out, nil
}

func (k *Kernel) apply(u store.DataSourceUpdate) (store.DataSourceResult, error) {
	k.bindingMu.Lock()
	defer k.bindingMu.Unlock()
	var zero store.DataSourceResult
	disabled := map[string]bool{}
	for _, v := range u.Selections {
		if d, ok := k.source(v.SourceID); ok && d.SessionsEnabled && !v.SessionsEnabled {
			disabled[v.SourceID] = true
		}
	}
	for _, id := range u.ForgetCustomIDs {
		disabled[id] = true
	}
	for id := range disabled {
		if k.writes[id] > 0 {
			return zero, store.ErrConflict
		}
	}
	k.mu.RLock()
	var ids []string
	for id := range k.actors {
		ids = append(ids, id)
	}
	k.mu.RUnlock()
	sort.Strings(ids)
	var locked []*SessionActor
	defer func() {
		for _, a := range locked {
			a.mu.Unlock()
		}
	}()
	if len(disabled) > 0 {
		u.WithdrawalHeads = make(map[string]uint64)
		u.WithdrawalSnapshots = make(map[string][]model.SessionSnapshot)
		for _, id := range ids {
			a, ok := k.getActor(id)
			if !ok {
				continue
			}
			a.mu.Lock()
			s := a.state
			if !disabled[s.Record.SourceID] || s.Record.AgentID != u.AgentID {
				a.mu.Unlock()
				continue
			}
			locked = append(locked, a)
			u.WithdrawalHeads[id] = s.Record.HeadSeq
			if a.hasPendingWritesLocked() || (!s.Record.SourceReadOnly &&
				(!SlotFree(s) || len(s.PendingInputs) > 0 || len(s.PendingApprovals) > 0)) {
				return zero, store.ErrConflict
			}
			// The provider cannot reconstruct local rejections. Capture the live
			// window under the same lock as the head, before retiring the actor.
			if !s.Record.SourceReadOnly && (len(s.Queue.Items) > 0 || len(s.Items) > 0) {
				source := s.Record.SourceID
				u.WithdrawalSnapshots[source] = append(u.WithdrawalSnapshots[source], a.SnapshotLocked(k.clk.NowMs()))
			}
		}
	}
	result, e := k.proj.ApplySources(u)
	if e != nil {
		return zero, e
	}
	k.quotas.SelectionChanged(result.State)
	k.install(result.State)
	for _, a := range locked {
		sid := a.state.Record.SessionID
		k.retireLocked(a)
		a.mu.Unlock()
		k.unregisterRetired(sid, a)
		a.Close()
	}
	locked = nil
	if u.ExpectedConfigRev != result.State.ConfigRev {
		for _, v := range u.Selections {
			k.collector.Invalidate(v.SourceID)
		}
		for _, id := range u.ForgetCustomIDs {
			k.collector.Invalidate(id)
		}
		records, _ := k.st.ListSessions(false)
		anns, _ := k.st.ListAnnotations()
		for _, r := range records {
			if r.AgentID != u.AgentID {
				continue
			}
			if _, ok := k.getActor(r.SessionID); ok {
				continue
			}
			a := k.hydrateSession(r, anns)
			a.mu.Lock()
			k.proj.UpsertSessionRow(BuildSessionRow(a.state), r.Capabilities.SendMessage, true)
			a.mu.Unlock()
		}
	}
	return result, nil
}
