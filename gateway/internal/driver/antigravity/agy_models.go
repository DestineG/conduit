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
	mu                  sync.Mutex
	next, verifiedUntil time.Time
	good                []model.ModelDescriptor
	loading             chan struct{}
	cancel              context.CancelFunc
	stopped             bool
}

func (c *agyCatalog) snapshot() []model.ModelDescriptor {

	out := slices.Clone(c.good)
	for i := range out {
		out[i].ReasoningEfforts = slices.Clone(out[i].ReasoningEfforts)
	}
	return out
}

func (r *Runtime) models(ctx context.Context) []model.ModelDescriptor {
	models, _ := r.catalogSnapshot(ctx, "")
	return models
}

func (r *Runtime) catalogSnapshot(ctx context.Context, selected string) ([]model.ModelDescriptor, bool) {
	c := &r.catalog
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.good == nil && c.loading == nil {
		c.good = r.cachedModels(nil)
		if len(c.good) > 0 {
			publishModels(c.good)
		}
	}
	miss := selected != "" && !slices.ContainsFunc(c.good, func(m model.ModelDescriptor) bool { return m.ModelID == selected })
	now := time.Now()
	verified := now.Before(c.verifiedUntil)
	// A miss in an unverified cache may bypass the retry delay.
	retry := miss && !verified
	if c.stopped || ctx.Err() != nil || (!retry && now.Before(c.next)) {
		return c.snapshot(), verified
	}
	warm := len(c.good) > 0
	if c.loading == nil {
		c.loading = make(chan struct{})
		parent := ctx
		if warm {
			r.mu.Lock()
			if r.rtCtx != nil {
				parent = r.rtCtx
			}
			r.mu.Unlock()
		}
		child, cancel := context.WithTimeout(parent, 15*time.Second)
		c.cancel = cancel
		go r.refreshModels(child, cancel)
	}
	if !warm {
		done := c.loading
		c.mu.Unlock()
		select {
		case <-done:
		case <-ctx.Done():
		}
		c.mu.Lock()
	}
	return c.snapshot(), time.Now().Before(c.verifiedUntil)
}

func (r *Runtime) refreshModels(ctx context.Context, cancel context.CancelFunc) {
	defer cancel()
	raw, err := r.client.runAgy(ctx, "models")
	var models []model.ModelDescriptor
	if err == nil {
		models, err = parseAgyModels(raw)
	}
	c := &r.catalog
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		c.good = r.cachedModels(models)
		publishModels(models)
		c.next = time.Now().Add(15 * time.Minute)
		c.verifiedUntil = c.next
	} else if !errors.Is(ctx.Err(), context.Canceled) {
		c.next = time.Now().Add(30 * time.Second)
	}
	close(c.loading)
	c.loading = nil
	c.cancel = nil
}

func (c *agyCatalog) stop() {
	c.mu.Lock()
	c.stopped = true
	done := c.loading
	if done != nil {
		c.cancel()
	}
	c.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (r *Runtime) validateSelection(ctx context.Context, sel *model.ModelSelection) error {
	if sel == nil {
		return nil
	}
	base, eff, _ := splitEffort(strings.TrimSpace(sel.ModelID))
	if explicit := strings.ToLower(strings.TrimSpace(sel.ReasoningEffort)); explicit != "" {
		eff = explicit
	}
	models, verified := r.catalogSnapshot(ctx, base)
	if !verified {
		return nil
	}
	return model.ValidateModelSelection(models, base, eff)
}
