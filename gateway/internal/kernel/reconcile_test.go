package kernel

import (
	"context"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *invFakeRuntime) ReconcileMissingSessions(_ context.Context, req driver.ReconcileRequest) (driver.ReconcileResponse, error) {
	if r.reconcile == nil {
		return driver.ReconcileResponse{}, nil
	}
	return driver.ReconcileResponse{Results: r.reconcile(req.NativeIDs), Token: r.epoch.Load(), OnApplied: r.onApplied}, nil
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
		return model.FactSessionDiscovered{HasRemoteAnnotations: true, FactMeta: model.FactMeta{SID: id}, AgentID: "inv", NativeID: id, AccountID: rt.accID, Kind: model.SessionKindUser, CreatedAtMs: now - 60000}
	}
	title, off := "retained", false
	for _, id := range []string{"archive", "detach"} {
		check(st.UpsertAnnotation(&model.SessionAnnotation{SessionID: id, Title: &title, Archived: &off, UpdatedAtMs: now - 5001}))
	}
	for _, id := range strings.Fields("archive branch detach delete keep listed old busy queue draft new input approval child attachment tasks childTasks") {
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
		case "tasks":
			a.state.LiveTasks = map[string]model.LiveTask{"x": {}}
		case "childTasks":
			a.state.ChildrenTasks = map[string][]model.LiveTask{"x": {{}}}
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
	other := fact("other")
	other.AgentID = "other"
	other.NativeID = "delete"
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
			"branch":  {Action: driver.ReconcileReclassify, ParentNativeID: "parent", NewKind: model.SessionKindBranch},
			"detach":  {Action: driver.ReconcileDetach},
			"delete":  {Action: driver.ReconcileDelete},
			"keep":    {Action: driver.ReconcileKeep},
		}
	}
	snapshot := model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: now + 1}, AgentID: "inv", AccountID: rt.accID, TopLevelNativeIDs: []string{"listed"}}
	k.reconcileTopLevelSnapshot(snapshot, &reconcileSlot{}, 0)
	if calls != 1 {
		t.Fatal(calls)
	}
	get := func(id string) *model.SessionRecord { r, err := st.GetSession(id); check(err); return r }
	if !get("archive").RemoteArchived || get("branch").Kind != model.SessionKindBranch || get("delete").DeletedAtMs != now || get("keep").DeletedAtMs != 0 {
		t.Fatal("wrong action")
	}
	if lin, err := st.GetSessionLineage("branch"); err != nil || lin.ParentSessionID != "parent" {
		t.Fatal(lin, err)
	}
	ann, err := st.GetAnnotation("archive")
	check(err)
	if ann.Archived != nil || *ann.Title != title {
		t.Fatal(ann)
	}
	if _, err := st.FindSessionByNative("other", "inv/acc2", "delete"); err != nil {
		t.Fatal(err)
	}
	if _, ok := k.getActor("detach"); ok || get("detach").DetachedAtMs != now || get("detach").DeletedAtMs != 0 {
		t.Fatal("detach")
	}
	check(st.SaveQueueState(model.QueueState{SessionID: "detach", Paused: true, Version: 4}))
	revive := fact("detach")
	revive.SID = "alias"
	k.IngestFact(revive)
	if _, ok := k.getActor("detach"); ok {
		t.Fatal("offline revived")
	}
	v := false
	revive.PartialUpdate = true
	revive.ArchivedOverride = &v
	k.IngestFact(revive)
	if _, ok := k.getActor("detach"); ok {
		t.Fatal("partial revived")
	}
	revive.PartialUpdate = false
	revive.ArchivedOverride = nil
	revive.AllowRevive = true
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
	k.reconcileTopLevelSnapshot(snapshot, &reconcileSlot{}, 0)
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
func TestDiscoveryPresenceAndConflict(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
	f := model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s"}, AgentID: "inv", AccountID: rt.accID, NativeID: "n", PartialUpdate: true}
	for _, v := range []bool{true, false} {
		f.ArchivedOverride = &v
		k.IngestFact(f)
	}
	if _, ok := k.getActor("s"); ok {
		t.Fatal("sparse ghost")
	}
	off := false
	if err := st.UpsertAnnotation(&model.SessionAnnotation{SessionID: "s", Archived: &off, UpdatedAtMs: clk.NowMs()}); err != nil {
		t.Fatal(err)
	}
	f.PartialUpdate = false
	f.ArchivedOverride = nil
	f.HasRemoteAnnotations = true
	f.Archived = true
	f.Pinned = true
	f.Starred = true
	k.IngestFact(f)
	update := model.FactSessionDiscovered{FactMeta: f.FactMeta, AgentID: f.AgentID, NativeID: f.NativeID, AccountID: f.AccountID, PartialUpdate: true, Title: "rename", TitleAuthoritative: true}
	k.IngestFact(update)
	update.PartialUpdate = false
	update.UpdatedAtMs = clk.NowMs() + 10
	k.IngestFact(update)
	rec, err := st.GetSession("s")
	if err != nil || !rec.RemoteArchived || rec.UpdatedAtMs != update.UpdatedAtMs || rec.Title != "rename" {
		t.Fatal(rec, err)
	}
	a, _ := k.getActor("s")
	a.mu.Lock()
	if !a.state.RemotePinned || !a.state.RemoteStarred || !a.state.RemoteArchived {
		t.Error("lost baseline")
	}
	a.mu.Unlock()
	k.IngestFact(f)
	if ann, err := st.GetAnnotation("s"); err != nil || ann.Archived == nil {
		t.Fatal(ann, err)
	}
	clk.Advance(6 * time.Second)
	k.IngestFact(f)
	if ann, err := st.GetAnnotation("s"); err != nil || ann.Archived != nil {
		t.Fatal(ann, err)
	}
}

func TestSwitchRacingDiscoveryAndOldOwner(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true, AccountSwitchMode: model.AccountSwitchModeRebind})
	f := model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "original"}, AgentID: "inv", AccountID: rt.accID, NativeID: "old", Kind: model.SessionKindUser}
	k.IngestFact(f)
	rt.onCreate = func(driver.CreateSessionReq) driver.CreateSessionResult {
		stub := f
		stub.SID = "stub"
		stub.AccountID = "inv/acc2"
		stub.NativeID = "new"
		k.IngestFact(stub)
		return driver.CreateSessionResult{SessionID: "stub", NativeID: "new"}
	}
	a, _ := k.getActor(f.SID)
	target, err := st.GetAccount("inv/acc2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.performAccountSwitchNow(t.Context(), a, target, false, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := k.getActor("stub"); ok {
		t.Fatal("duplicate actor")
	}
	if rec, err := st.FindSessionByNative("inv", target.AccountID, "new"); err != nil || rec.SessionID != f.SID {
		t.Fatal(rec, err)
	}
	bindings, err := st.ListSessionBindings(f.SID)
	if err != nil || len(bindings) != 2 || bindings[0].Active || !bindings[1].Active {
		t.Fatal(bindings, err)
	}
	meta := model.FactMeta{SID: f.SID, OwnerAgentID: f.AgentID, OwnerAccountID: f.AccountID, OwnerNativeID: f.NativeID}
	item := model.FactItemUpsert{FactMeta: meta, Item: model.Item{ItemID: "late"}}
	k.IngestFact(item)
	k.IngestFact(model.FactSessionDeleted{FactMeta: meta})
	k.IngestFact(f)
	old, ok := k.findActorByNativeAccount("inv", rt.accID, "old")
	if !ok || old == a {
		t.Fatal("old account missing")
	}
	k.IngestFact(item)
	old.mu.Lock()
	_, routed := old.state.ItemIndex["late"]
	old.mu.Unlock()
	if !routed {
		t.Fatal("stale SID failed to route")
	}
	k.IngestFact(model.FactSessionDeleted{FactMeta: meta})
	if _, ok := k.getActor(old.SessionID()); ok {
		t.Fatal("wrong actor retained")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, bad := a.state.ItemIndex["late"]; bad || a.state.Record.AccountID != target.AccountID {
		t.Fatal("cross-account mutation")
	}
	if rec, err := st.GetSession(f.SID); err != nil || rec.DeletedAtMs != 0 {
		t.Fatal(rec, err)
	}
}

func TestSerializedSnapshots(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
	if _, err := k.accounts.Pool().Acquire(t.Context(), driver.AccountEnv{AccountID: rt.accID, AgentID: "inv"}); err != nil {
		t.Fatal(err)
	}
	f := model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "s"}, AgentID: "inv", AccountID: rt.accID, NativeID: "n", Kind: model.SessionKindUser, CreatedAtMs: clk.NowMs() - 60000}
	k.IngestFact(f)
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	rt.reconcile = func(ids []string) map[string]driver.ReconcileResult {
		if calls.Add(1) == 1 {
			close(started)
			<-release
		}
		return map[string]driver.ReconcileResult{"n": {Action: driver.ReconcileDetach}}
	}
	snap := model.FactTopLevelSnapshot{FactMeta: model.FactMeta{TsMs: clk.NowMs()}, AgentID: "inv", AccountID: rt.accID, AuthGen: 1}
	k.IngestFact(snap)
	<-started
	snap.AuthGen = 2
	for range 10 {
		k.IngestFact(snap)
	}
	f.AllowRevive = true
	k.IngestFact(f)
	close(release)
	for deadline := time.Now().Add(3 * time.Second); ; {
		k.reconcileMu.Lock()
		done := len(k.reconcileSlots) == 0
		k.reconcileMu.Unlock()
		if done {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker stuck")
		}
		time.Sleep(time.Millisecond)
	}
	if rec, err := st.GetSession("s"); err != nil || rec.DetachedAtMs != 0 || calls.Load() != 2 {
		t.Fatal(rec, err, calls.Load())
	}
}

type portDriver struct{ *invFakeDriver }

func (d portDriver) PortHistory(_ context.Context, req driver.PortHistoryReq) (driver.PortHistoryResult, error) {
	return driver.PortHistoryResult{Attempted: true, PortedNativeID: req.NativeID}, nil
}

func TestPortIdenticalNativeAcrossAccounts(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{})
	k.accounts.Pool().RegisterDriver(portDriver{&invFakeDriver{id: "codex", rt: rt}})
	for _, id := range []string{"a", "b"} {
		if err := st.UpsertAccount(&model.Account{AgentID: "codex", AccountID: id, HomeDir: t.TempDir(), SwitchMode: model.AccountSwitchModePort}); err != nil {
			t.Fatal(err)
		}
		k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: id}, AgentID: "codex", AccountID: id, NativeID: "n", Kind: model.SessionKindUser})
	}
	a, _ := k.getActor("a")
	target, err := st.GetAccount("b")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.performAccountSwitchNow(t.Context(), a, target, false, true); err != nil {
		t.Fatal(err)
	}
	k.IngestFact(model.FactSessionDeleted{FactMeta: model.FactMeta{SID: "a", OwnerAgentID: "codex", OwnerAccountID: "a", OwnerNativeID: "n"}})
	if current, ok := k.findActorByNativeAccount("codex", "b", "n"); !ok || current == a || current.SessionID() != "b" {
		t.Fatal("live B binding lost")
	}
	bindings, err := st.ListSessionBindings("a")
	if err != nil || len(bindings) != 2 || bindings[1].SwitchMode != model.AccountSwitchModeRebind || bindings[1].NativeID != "new" {
		t.Fatal(bindings, err)
	}
	a.mu.Lock()
	k.detachSessionAndUnlock("a", clk.NowMs(), a)
	f := model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: "a"}, AgentID: "codex", AccountID: "b", NativeID: "new"}
	k.IngestFact(f)
	if _, ok := k.getActor("a"); ok {
		t.Fatal("offline revival")
	}
	f.AllowRevive = true
	k.IngestFact(f)
	if _, ok := k.getActor("a"); !ok {
		t.Fatal("authoritative revival lost rebound session")
	}
}

func (r *invFakeRuntime) IsReconcileFresh(_ driver.ReconcileRequest, token uint64) bool {
	if r.beforeValidation != nil {
		r.beforeValidation()
	}
	return token == r.epoch.Load()
}
