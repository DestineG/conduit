package codex

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestCatalogIsolation(t *testing.T) {
	r := Runtime{env: driver.AccountEnv{AccountID: "one", CacheDir: t.TempDir()}}
	r.cachedModels([]model.ModelDescriptor{{ModelID: "live", Available: true}})
	if m := r.cachedModels(nil); len(m) != 1 || m[0].ModelID != "live" {
		t.Fatal(m)
	}
	r.env.AccountID = "two"
	if m := r.cachedModels(nil); len(m) != 0 {
		t.Fatal(m)
	}
}

func TestFailedModelListLeavesDiskCatalogUnverified(t *testing.T) {
	r, _ := scriptedRuntime(t, syncCall{"model/list", "{}", "!unavailable"}, syncCall{"account/rateLimits/read", "{}", "{}"})
	r.env.CacheDir = t.TempDir()
	r.homeDir = t.TempDir()
	r.cachedModels([]model.ModelDescriptor{{ModelID: "old", Available: true}})
	cat, err := r.GetControlCatalog(t.Context(), "", "")
	if err != nil || len(cat.Models) != 1 || cat.Models[0].ModelID != "old" || cat.ModelReadOnlyReason == "" || cat.ModelScope != model.ControlScopeNextTurn {
		t.Fatal(cat, err)
	}
}
