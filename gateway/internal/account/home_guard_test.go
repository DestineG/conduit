package account

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver/codex"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestCodexHome(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := NewRuntimePool(2, time.Minute, nil)
	defer pool.Close()
	pool.RegisterDriver(codex.New(codex.Config{}))
	box, err := secrets.NewEphemeralBox()
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(st, pool, NewQuotaLedger(st), box, t.TempDir())
	home := t.TempDir()
	a := model.Account{AgentID: "codex", AccountID: "a", HomeDir: home}
	if err := s.saveAccount(&a); err != nil {
		t.Fatal(err)
	}
	a.AccountID = "b"
	a.HomeDir = home + string(filepath.Separator) + "."
	if s.saveAccount(&a) == nil {
		t.Fatal("shared home accepted")
	}
	t.Setenv("CODEX_HOME", "")
	root, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.saveAccount(&model.Account{AgentID: "codex", AccountID: "default"}); err != nil {
		t.Fatal(err)
	}
	if s.checkHome("codex", "explicit", filepath.Join(root, ".codex")) == nil {
		t.Fatal("implicit default collision")
	}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveAccountEnv("a"); err == nil {
		t.Fatal("legacy duplicate allowed")
	}
}
