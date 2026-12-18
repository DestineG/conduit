package kernel

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *invFakeRuntime) ReconcileMissingSessions(_ context.Context, ids []string) (map[string]driver.ReconcileResult, error) {
	if r.reconcile == nil {
		return nil, nil
	}
	return r.reconcile(ids), nil
}

func TestBatchReconcileRevival(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := k.accounts.Pool().Acquire(t.Context(), driver.AccountEnv{AccountID: rt.accID, AgentID: "inv"})
	check(err)
	now := clk.NowMs()
	fact := func(id string) model.FactSessionDiscovered {
		return model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: id}, AgentID: "inv", NativeID: id, AccountID: rt.accID, Kind: model.SessionKindUser, CreatedAtMs: now - 60000}
	}
	title, off := "retained", false
	for _, id := range []string{"archive", "detach"} {
		check(st.UpsertAnnotation(&model.SessionAnnotation{SessionID: id, Title: &title, Archived: &off, UpdatedAtMs: now - 5001}))
	}
	for _, id := range strings.Fields("archive branch detach delete keep listed old busy queue draft new input approval child attachment") {
		f := fact(id)
		f.Archived = id == "old"
		if id == "new" {
			f.CreatedAtMs = now
		}
		k.IngestFact(f)
		a, ok := k.getActor(id)
		if !ok {
			t.Fatal(id)
		}
		a.mu.Lock()
		switch id {
		case "child":
			a.state.ChildrenBusy = map[string]string{"child": "active"}
		case "input":
			a.state.PendingInputs = map[string]model.PendingInput{"input": {}}
		case "approval":
			a.state.PendingApprovals = map[string]model.Approval{"approval": {}}
		case "attachment":
			a.state.Draft.Attachments = []model.AttachmentRef{{}}
		case "busy":
			a.state.Foreground.Kind = FGActive
		case "queue":
			a.state.Queue.Items = []model.QueueItem{{ItemID: "queued"}}
		case "draft":
			a.state.Draft.Text = "draft"
		}
		a.mu.Unlock()
	}
	other := fact("delete")
	other.AccountID = "inv/acc2"
	k.IngestFact(other)
	check(st.SaveSessionSnapshot(&model.SessionSnapshot{Detail: model.SessionDetail{Row: model.SessionRow{SessionID: "detach"}}, Items: []model.Item{{ItemID: "saved"}}}))
	calls := 0
	rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
		calls++
		sort.Strings(ids)
		if strings.Join(ids, " ") != "archive branch delete detach keep" {
			t.Fatal(ids)
		}
		return map[string]driver.ReconcileResult{
			"archive": {Action: driver.ReconcileArchive},
			"branch":  {Action: driver.ReconcileReclassify, NewKind: model.SessionKindBranch},
			"detach":  {Action: driver.ReconcileDetach},
			"delete":  {Action: driver.ReconcileDelete},
			"keep":    {Action: driver.ReconcileKeep},
		}
	}
	snapshot := model.FactTopLevelSnapshot{AgentID: "inv", AccountID: rt.accID, TopLevelNativeIDs: []string{"listed"}}
	k.reconcileTopLevelSnapshot(snapshot)
	if calls != 1 {
		t.Fatal(calls)
	}
	get := func(id string) *model.SessionRecord { r, err := st.GetSession(id); check(err); return r }
	if !get("archive").RemoteArchived || get("branch").Kind != model.SessionKindBranch || get("delete").DeletedAtMs != now || get("keep").DeletedAtMs != 0 {
		t.Fatal("wrong action")
	}
	ann, err := st.GetAnnotation("archive")
	check(err)
	if ann.Archived != nil || *ann.Title != title {
		t.Fatal(ann)
	}
	if _, err := st.FindSessionByNative("inv", "inv/acc2", "delete"); err != nil {
		t.Fatal(err)
	}
	if _, ok := k.getActor("detach"); ok || get("detach").DetachedAtMs != now || get("detach").DeletedAtMs != 0 {
		t.Fatal("detach")
	}
	check(st.SaveQueueState(model.QueueState{SessionID: "detach", Paused: true, Version: 4}))
	revive := fact("detach")
	revive.SID = "alias"
	revive.Archived = true
	k.IngestFact(revive)
	a, ok := k.getActor("detach")
	if !ok || get("detach").DetachedAtMs != 0 || !get("detach").RemoteArchived {
		t.Fatal("revival")
	}
	a.mu.Lock()
	if !a.state.Queue.Paused || a.state.Queue.Version != 4 || *a.state.Annotation.Title != title || len(a.state.Items) != 1 || a.state.Items[0].ItemID != "saved" {
		t.Error("history or annotation lost")
	}
	a.mu.Unlock()
	snapshot.IncludeArchived = true
	rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
		calls++
		sort.Strings(ids)
		if strings.Join(ids, " ") != "archive detach keep old" {
			t.Fatal(ids)
		}
		return nil
	}
	k.reconcileTopLevelSnapshot(snapshot)
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestBootstrapRemoteArchived(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{})
	if err := st.UpsertSession(&model.SessionRecord{SessionID: "s", AccountID: rt.accID, AgentID: "inv", RemoteArchived: true}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertWorkspace(&model.Workspace{WorkspaceID: "gone", CanonicalPath: t.TempDir() + "/gone"}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertWorkspace(&model.Workspace{WorkspaceID: "virtual", Kind: model.WorkspaceKindVirtual, CanonicalPath: "agy-project:test"}); err != nil {
		t.Fatal(err)
	}
	if err := k.Bootstrap(t.Context()); err != nil {
		t.Fatal(err)
	}
	if list, err := st.ListWorkspaces(true); err != nil || len(list) != 1 || list[0].WorkspaceID != "virtual" {
		t.Fatal(list, err)
	}
	a, ok := k.getActor("s")
	if !ok {
		t.Fatal("missing actor")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.state.RemoteArchived || !BuildSessionRow(a.state).Archived {
		t.Fatal("archive lost")
	}
}
