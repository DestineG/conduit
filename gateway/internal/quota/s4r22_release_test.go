package quota

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R22DesktopSampleLifetime(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	root := t.TempDir()
	key := filepath.ToSlash(root)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	d := model.DataSource{AgentID: "agent", SourceID: store.SourceID("agent", key), PathKey: key, RootPath: root, Label: "standard", Available: true}
	if err := db.EnsureStandardSource(d); err != nil {
		t.Fatal(err)
	}
	state, err := db.AgentDataState(d.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	sample := model.QuotaSample{SourceID: d.SourceID, Origin: "rpc", ObservedMs: time.Now().UnixMilli(), Windows: []model.QuotaWindow{{RemainingPercent: 80}}}
	old := make(chan struct{})
	close(old)
	if db.UpsertDesktopQuota(sample, state.ConfigRev, old) == nil || db.UpsertDesktopQuota(sample, state.ConfigRev+1, nil) == nil {
		t.Fatal("accepted a retired sample")
	}
	if rows, err := db.ListEligibleQuotaSamples(d.AgentID); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	for _, retire := range []bool{true, false} {
		desktop := make(chan struct{})
		if err := db.UpsertDesktopQuota(sample, state.ConfigRev, desktop); err != nil {
			t.Fatal(err)
		}
		recovered := false
		s := New(db, nil, func(string) {
			if retire {
				close(desktop)
			}
		}, func(_ string, q *model.AgentQuota) {
			if q.Desktop != desktop {
				t.Fatal("lost desktop lifetime")
			}
			recovered = true
		})
		f := s.get(d.AgentID)
		f.latest = sample
		s.notify(d.AgentID, f.evidence.Load(), sample.ObservedMs-1, 0, desktop)
		if recovered == retire {
			t.Fatalf("retire=%t recovered=%t", retire, recovered)
		}
	}
}
