package antigravity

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
