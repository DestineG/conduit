package account

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestCodexHomeAndIdentity(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	pool := NewRuntimePool(2, time.Minute, nil)
	defer pool.Close()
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
	var updates []model.Account
	s.SetCallbacks(nil, func(rows []model.Account, _ []string) { updates = append(updates, rows...) })
	for i := 0; i < 2; i++ {
		if err := s.UpdateAccountIdentity("a", "hint", "plan"); err != nil {
			t.Fatal(err)
		}
	}
	if len(updates) != 1 || updates[0].IdentityHint != "hint" || updates[0].Plan != "plan" {
		t.Fatal(updates)
	}
	if err := st.UpsertAccount(&a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveAccountEnv("a"); err == nil {
		t.Fatal("legacy duplicate allowed")
	}
}
