package quota

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestActivityBeatsPassiveRefresh(t *testing.T) {
	const now = 200000000
	state := model.AgentSources{Sources: []model.DataSource{{SourceID: "std", Kind: model.SourceKindStandard, SessionsEnabled: true}, {SourceID: "roll", UsageEnabled: true, ReadOnly: true, Label: "Local"}}}
	w := model.QuotaWindow{GroupLabel: "Gemini", RemainingPercent: 30, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}
	rows := []model.QuotaSample{{SourceID: "std", Origin: "rpc", ObservedMs: now, ActivityMs: now - 6000, Windows: []model.QuotaWindow{w}}, {SourceID: "roll", Origin: "rollout", ObservedMs: now - 3000, ActivityMs: now - 3000, Windows: []model.QuotaWindow{w}}}
	q := Elect(state, rows, 0, now, false)
	if q.SourceID != "roll" || q.SourceNote == "" || Recovery(q, "std", "Gemini", now) {
		t.Fatal(q)
	}
	q = Elect(state, rows, now, now, false)
	if q.SourceID != "std" || !Recovery(q, "std", "gemini-pro", now) || Recovery(q, "std", "claude", now) {
		t.Fatal(q)
	}
	rows[1].Windows[0].ResetAtMs = now
	if q = Elect(state, rows, 0, now, false); q.SourceID != "std" {
		t.Fatal(q)
	}
	rows[1].Windows[0].ResetAtMs = 0
	state.Sources[1].UsageEnabled = false
	if q = Elect(state, rows, 0, now, true); q.SourceID != "std" || !q.Stale || Recovery(q, "std", "Gemini", now) {
		t.Fatal(q)
	}
	if q = Elect(state, rows, 0, now+700000, false); !q.Stale {
		t.Fatal(q)
	}
}
