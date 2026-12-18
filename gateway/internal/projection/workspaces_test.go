package projection

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestWorkspaceRemovalDelta(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e, err := NewEngine(st, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.SetWorkspace(model.Workspace{WorkspaceID: "w"})
	child := model.SessionRow{SessionID: "child", WorkspaceID: "w", Kind: model.SessionKindSubagent, ActiveRuns: 1}
	e.UpsertSessionRow(child, false, true)
	e.UpsertSessionRow(model.SessionRow{SessionID: "partial", WorkspaceID: "w"}, false, true)
	user := model.SessionRow{SessionID: "user", WorkspaceID: "w", Kind: model.SessionKindUser}
	e.UpsertSessionRow(user, true, true)
	if list := e.Snapshot(false).Workspaces; len(list) != 1 || list[0].SessionCount != 1 || list[0].RunningCount != 0 {
		t.Fatal(list)
	}
	sub := e.Subscribe("test")
	check := func(removed bool) {
		t.Helper()
		select {
		case d := <-sub.Ch:
			p := d.Directory
			if p == nil || (removed && (len(p.RemovedWorkspaceIDs) != 1 || p.RemovedWorkspaceIDs[0] != "w")) || (!removed && len(p.RemovedWorkspaceIDs) != 0) {
				t.Fatalf("patch %+v", p)
			}
			if removed && len(p.UpsertedWorkspaces) != 0 {
				t.Fatal(p)
			}
			select {
			case <-sub.Ch:
			default:
				t.Fatal("missing summary")
			}
		default:
			t.Fatal("missing delta")
		}
	}
	e.RemoveSessionRow("user")
	check(true)
	child.UpdatedAtMs++
	e.UpsertSessionRow(child, false, true)
	check(false)
	e.UpsertSessionRow(user, true, true)
	check(false)
	e.RemoveWorkspace("w")
	check(true)
}
