package antigravity

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func parseAgyModels(data []byte) ([]model.ModelDescriptor, error) {
	var out []model.ModelDescriptor
	grouped := map[string]bool{}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		id, name, ok := strings.Cut(line, "\t")
		id, name = strings.TrimSpace(id), strings.TrimSpace(name)
		if !ok || id == "" || name == "" || strings.ContainsAny(id, " \r") || seen[id] {
			continue
		}
		seen[id] = true
		base, eff, label := splitEffort(id)
		if base == "" {
			continue
		}
		if eff != "" {
			suffix := " (" + label + ")"
			if len(name) > len(suffix) && strings.EqualFold(name[len(name)-len(suffix):], suffix) {
				name = name[:len(name)-len(suffix)]
			}
		}
		if !grouped[base] {
			grouped[base] = true
			out = append(out, model.ModelDescriptor{ModelID: base, DisplayName: name, Available: true, IsDefault: len(out) == 0})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no agy models")
	}
	for i := range out {
		m := &out[i]
		for _, eff := range standardEfforts(true) {
			if seen[m.ModelID+"-"+eff.ID] {
				m.ReasoningEfforts = append(m.ReasoningEfforts, eff)
				if m.DefaultReasoningEffort == "" || eff.ID == "medium" {
					m.DefaultReasoningEffort = eff.ID
				}
			}
		}
	}
	return out, nil
}

// Transcript readers have no runtime. Publish only immutable display metadata.
var flatModels atomic.Pointer[map[string]model.ModelSelection]

func init() { publishModels(nil) }

func publishModels(models []model.ModelDescriptor) {
	reverse := map[string]model.ModelSelection{}
	for _, m := range append(antigravityModelDescriptors(), models...) {
		id := strings.ToLower(m.ModelID)
		reverse[id] = model.ModelSelection{ModelID: m.ModelID, DisplayLabel: m.DisplayName}
		for _, e := range m.ReasoningEfforts {
			reverse[id+"-"+e.ID] = model.ModelSelection{ModelID: m.ModelID, ReasoningEffort: e.ID, DisplayLabel: m.DisplayName + " · " + e.Label}
		}
	}
	flatModels.Store(&reverse)
}

type agyCatalog struct {
	mu      sync.Mutex
	next    time.Time
	good    []model.ModelDescriptor
	loading chan struct{}
}

func (c *agyCatalog) snapshot() []model.ModelDescriptor {
	if len(c.good) == 0 {
		return antigravityModelDescriptors()
	}
	out := slices.Clone(c.good)
	for i := range out {
		out[i].ReasoningEfforts = slices.Clone(out[i].ReasoningEfforts)
	}
	return out
}

func (r *Runtime) models(ctx context.Context) []model.ModelDescriptor {
	c := &r.catalog
	c.mu.Lock()
	if done := c.loading; done != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-done:
		}
		c.mu.Lock()
	} else if !time.Now().Before(c.next) {
		c.loading = make(chan struct{})
		c.mu.Unlock()
		child, cancel := context.WithTimeout(ctx, 5*time.Second)
		raw, err := r.client.runAgy(child, "models")
		cancel()
		var models []model.ModelDescriptor
		if err == nil {
			models, err = parseAgyModels(raw)
		}
		c.mu.Lock()
		if err == nil {
			c.good = models
			publishModels(models)
			c.next = time.Now().Add(5 * time.Minute)
		} else {
			c.next = time.Now().Add(30 * time.Second)
		}
		close(c.loading)
		c.loading = nil
	}
	defer c.mu.Unlock()
	return c.snapshot()
}

func (r *Runtime) validateSelection(ctx context.Context, sel *model.ModelSelection) error {
	if sel == nil {
		return nil
	}
	base, eff, _ := splitEffort(strings.TrimSpace(sel.ModelID))
	if explicit := strings.ToLower(strings.TrimSpace(sel.ReasoningEffort)); explicit != "" {
		eff = explicit
	}
	if eff == "" {
		return nil
	}
	if base == "" || !slices.ContainsFunc(effortSuffixes, func(e effortSuffix) bool { return e.id == eff }) {
		return model.NewError(model.ErrorCodeInvalidArgument, "invalid model or reasoning effort")
	}
	for _, m := range r.models(ctx) {
		if !strings.EqualFold(m.ModelID, base) {
			continue
		}
		for _, e := range m.ReasoningEfforts {
			if e.ID == eff {
				return nil
			}
		}
		return model.NewError(model.ErrorCodeInvalidArgument, "unsupported reasoning effort for "+base+": "+eff)
	}
	return nil
}
