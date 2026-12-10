package projection

import (
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestWorkspaceSortKeyRecencyAndActivityFirst(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	eng, err := NewEngine(st, 10*time.Millisecond, nil)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer eng.Close()

	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_aaa", DisplayName: "1-old-alpha"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_zzz", DisplayName: "z-recent"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_run", DisplayName: "m-running"})
	eng.SetWorkspace(model.Workspace{WorkspaceID: "ws_ghost", DisplayName: "ghost-empty"})

	eng.UpsertSessionRow(model.SessionRow{SessionID: "s1", WorkspaceID: "ws_aaa", Phase: model.SessionPhaseIdle, UpdatedAtMs: 1000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s2", WorkspaceID: "ws_zzz", Phase: model.SessionPhaseIdle, UpdatedAtMs: 9000}, true, true)
	eng.UpsertSessionRow(model.SessionRow{SessionID: "s3", WorkspaceID: "ws_run", Phase: model.SessionPhaseRunning, UpdatedAtMs: 5000}, true, true)

	ws := eng.ListWorkspaces(false)
	if len(ws) != 3 {
		t.Fatalf("expected 3 non-empty workspaces (ghost omitted), got %d: %+v", len(ws), ws)
	}
	if ws[0].WorkspaceID != "ws_run" || ws[1].WorkspaceID != "ws_zzz" || ws[2].WorkspaceID != "ws_aaa" {
		t.Fatalf("expected order [ws_run, ws_zzz, ws_aaa], got [%s, %s, %s]", ws[0].WorkspaceID, ws[1].WorkspaceID, ws[2].WorkspaceID)
	}
}
