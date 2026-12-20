package antigravity

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/quota"
)

func TestS4R2BucketCoverage(t *testing.T) {
	now := time.Now().UnixMilli()
	for _, tc := range []struct {
		buckets                string
		gemini, claude, legacy bool
	}{
		{`{"id":"3p-weekly","remaining_fraction":0.8}`, false, true, false},
		{`{"id":"gemini-5h","remaining_fraction":0.2}`, true, false, false},
		{`{"id":"weekly","remaining_fraction":0.8}`, false, false, false},
		{`{"id":"3p-gemini-5h","remaining_fraction":0.8}`, false, false, false},
		{`{"id":"3p-weekly","group":"Gemini","remaining_fraction":0.8}`, false, false, false},
		{`{"id":"3p-weekly","remaining_fraction":0.8},{"id":"gemini-5h","remaining_fraction":0}`, false, true, false},
		{`{"id":"3p-weekly","remaining_fraction":0.8},{"id":"gemini-5h","remaining_fraction":0.5}`, true, true, true},
	} {
		w, err := parseAgyUsage([]byte(`{"command":{"data":{"buckets":[`+tc.buckets+`]}}}`), now)
		if err != nil {
			t.Fatal(err)
		}
		q := &model.AgentQuota{Signal: model.QuotaSignalDesktopCLI, SourceID: "desktop", ObservedMs: now, Windows: w}
		for id, want := range map[string]bool{"gemini-pro": tc.gemini, "claude-opus": tc.claude, "": tc.legacy, "unknown": tc.legacy} {
			if got := quota.Recovery(q, "desktop", id, now); got != want {
				t.Errorf("%s model %q recovered=%t", tc.buckets, id, got)
			}
		}
	}
}
