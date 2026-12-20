package kernel

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestUploadCommitDoesNotHoldActor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	caps := model.Capabilities{SendMessage: true}
	k, _, clk, _ := invariantKernelAt(t, caps, path)
	sid := "inv:s1"
	sub := k.proj.Subscribe(t.Name())
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: clk.NowMs(), AgentID: "inv", NativeID: "s1", SourceID: k.agents.Standard("inv")}, Capabilities: &caps})
	// Drain discovery before taking SQLite's write lock. Unsubscribe takes
	// the projection mutex, so the flush also finishes its summary write
	// before DecideApproval needs that mutex for CurrentRev.
	timeout := time.After(2 * time.Second)
discovery:
	for {
		select {
		case d := <-sub.Ch:
			if d.Directory != nil {
				for _, row := range d.Directory.UpsertedSessions {
					if row.SessionID == sid {
						break discovery
					}
				}
			}
		case <-timeout:
			t.Fatal("session discovery did not flush")
		}
	}
	k.proj.Unsubscribe(sub.ID)
	a, _ := k.getActor(sid)
	a.mu.Lock()
	a.state.PendingApprovals["ap"] = model.Approval{ApprovalID: "ap", SessionID: sid, Version: 2}
	a.mu.Unlock()
	// Stall the write after the final rename. The version-conflict approval
	// path must still acquire the same actor lock and return immediately.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("ROLLBACK")
	done := make(chan error, 1)
	go func() {
		_, err := k.UploadBlobChunk("id", sid, "a.txt", "text/plain", 1, 0, []byte("x"), true)
		done <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		files, _ := filepath.Glob(filepath.Join(k.VFS().InboxDir(), "*", "att_*"))
		if len(files) > 0 {
			break
		}
		select {
		case err := <-done:
			t.Fatal("upload ended prematurely", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("upload never reached DB")
		}
		time.Sleep(time.Millisecond)
	}
	approval := make(chan bool, 1)
	go func() {
		ap, conflict, _, err := k.DecideApproval(t.Context(), model.ApprovalDecision{SessionID: sid, ApprovalID: "ap", ExpectedVersion: 1}, "dev")
		approval <- err == nil && ap.Version == 2 && conflict
	}()
	select {
	case ok := <-approval:
		if !ok {
			t.Fatal("approval unavailable")
		}
	case <-time.After(time.Second):
		t.Fatal("approval blocked behind upload")
	}
	if _, err := db.Exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
