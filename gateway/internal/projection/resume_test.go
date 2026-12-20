package projection

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestExactResumeAndOverflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e, err := NewEngine(st, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	ep := e.HostEpoch()
	old := e.Subscribe("one")
	slow, ds := e.SubscribeResume("one", ep, 0, false)
	if slow.Rev != 0 || len(ds) != 0 {
		t.Fatal(slow.Rev, ds)
	}
	select {
	case <-old.Done():
	default:
		t.Fatal("duplicate subscriber not replaced")
	}
	for i := range 501 {
		if rev := e.SetAgent(model.AgentInfo{AgentID: "a", UsageRev: uint64(i)}); rev != uint64(i+1) {
			t.Fatal(rev)
		}
	}
	select {
	case <-slow.Done():
		if !slow.NeedsResync() {
			t.Fatal("silent overflow")
		}
	default:
		t.Fatal("slow subscriber left open")
	}
	sub, ds := e.SubscribeResume("two", ep, 1, false)
	if sub.Rev != 501 || len(ds) != 500 || ds[0].Rev != 2 || ds[499].Rev != 501 {
		t.Fatal(sub.Rev, len(ds))
	}
	check := func(epoch string, after uint64) {
		t.Helper()
		ds := e.Resume(epoch, after, false)
		if len(ds) != 2 || ds[0].Kind != model.HostDeltaResync || ds[0].Resync.CurrentRev != 501 || ds[1].DirectorySnapshot.Rev != 501 {
			t.Fatalf("invalid replay for %q/%d (%d)", epoch, after, len(ds))
		}
	}
	check("", 0)
	check(ep, 0)
	check(ep, 502)
	check("other", 500)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("DELETE FROM projection_log WHERE rev=250"); err != nil {
		t.Fatal(err)
	}
	check(ep, 1)
	if _, err = db.Exec("DROP TABLE projection_log"); err != nil {
		t.Fatal(err)
	}
	if e.SetAgent(model.AgentInfo{AgentID: "b"}) != 501 || len(sub.Ch) != 0 || !sub.NeedsResync() {
		t.Fatal("uncommitted revision escaped")
	}
}
