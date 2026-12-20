package quota

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R2LegacyRecoveryNeedsEveryHealthyFamily(t *testing.T) {
	now := time.Now().UnixMilli()
	healthy := model.QuotaWindow{GroupLabel: "Gemini Models", Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true, RemainingPercent: 50}
	other := healthy
	other.GroupLabel = "Claude and GPT models"
	for _, signal := range []model.QuotaSignal{model.QuotaSignalDesktopCLI, model.QuotaSignalDesktopRPC} {
		q := &model.AgentQuota{Signal: signal, SourceID: "standard", ObservedMs: now, Windows: []model.QuotaWindow{healthy, other}}
		if !Recovery(q, "standard", "", now) {
			t.Fatalf("healthy groups rejected for %v", signal)
		}
		for name, change := range map[string]func(*model.QuotaWindow){
			"missing family": func(w *model.QuotaWindow) { w.GroupLabel = healthy.GroupLabel },
			"stale":          func(w *model.QuotaWindow) { w.Stale = true },
			"disabled":       func(w *model.QuotaWindow) { w.Disabled = true },
			"exhausted":      func(w *model.QuotaWindow) { w.RemainingPercent = 0 },
			"expired":        func(w *model.QuotaWindow) { w.ResetAtMs = now },
			"unofficial":     func(w *model.QuotaWindow) { w.HasOfficialQuota = false },
		} {
			q.Windows[1] = other
			change(&q.Windows[1])
			if Recovery(q, "standard", "", now) || Recovery(q, "standard", "unknown", now) || !Recovery(q, "standard", "gemini-pro", now) {
				t.Errorf("%v %s returned incorrect model coverage", signal, name)
			}
		}
	}
}
