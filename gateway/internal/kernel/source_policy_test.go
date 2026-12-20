package kernel

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
)

type diskDriver struct{ *invFakeDriver }

func (d diskDriver) SourceLayout() driver.SourceLayout {
	return driver.SourceLayout{Tree: "sessions", Header: func(raw []byte) (string, bool) { return "native", string(raw) == "header" }, Decode: func(sid, id string, off int, raw []byte) []model.Item {
		if string(raw) == "first" || string(raw) == "second" {
			return []model.Item{{ItemID: string(raw), Text: string(raw), Kind: model.ItemKindUserMessage}}
		}
		return nil
	}}
}

func TestReadOnlySourceLifecycle(t *testing.T) {
	k, rt, _, st := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	k.agents.RegisterDriver(diskDriver{&invFakeDriver{id: "inv", rt: rt}})
	ctx := t.Context()
	check := func(e error, code model.ErrorCode) {
		t.Helper()
		var d *model.DomainError
		if !errors.As(e, &d) || d.Code != code {
			t.Fatalf("want code %v got %v", code, e)
		}
	}
	old, _ := k.ListDataSources(ctx, "inv", false)
	release, e := k.reserve(rt.accID)
	if e != nil {
		t.Fatal(e)
	}
	_, e = k.SetDataSources(ctx, "inv", old.ConfigRev, []model.SourceSelection{{SourceID: rt.accID}}, nil, nil)
	release()
	check(e, model.ErrorCodeConflict)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	const row = `{"type":"event_msg","timestamp":"2025-11-30T00:00:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":60}}}}`
	const meta = `{"type":"session_meta","payload":{"id":"native"}}`
	if err := os.WriteFile(filepath.Join(root, "sessions", "file.jsonl"), []byte("header\nfirst\nsecond\n"+meta+"\n"+row+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result, e := k.SetDataSources(ctx, "inv", old.ConfigRev, nil, []model.CustomSource{{Root: root, SessionsEnabled: true, UsageEnabled: true}}, nil)
	if e != nil || result.ScannedUsageRows != 1 || len(result.State.Sources) != 2 {
		t.Fatal(result, e)
	}
	_, e = k.SetDataSources(ctx, "inv", old.ConfigRev, nil, nil, nil)
	check(e, model.ErrorCodeConflict)
	d := result.State.Sources[1]
	sid := sources.SessionID("inv", d.SourceID, "native")
	att, e := k.AttachSession("observer", sid, 0, true, 0)
	if e != nil || att.Snapshot == nil || len(att.Snapshot.Items) != 2 {
		t.Fatal(att, e)
	}
	pg, e := k.FetchHistoryPage(ctx, sid, "", 1)
	if e != nil || len(pg.Items) != 1 || pg.Items[0].Text != "second" || !pg.HasMore {
		t.Fatal(pg, e)
	}
	pg, e = k.FetchHistoryPage(ctx, sid, pg.NextCursor, 1)
	if e != nil || len(pg.Items) != 1 || pg.Items[0].Text != "first" {
		t.Fatal(pg, e)
	}
	check(k.CheckAccess(sid), model.ErrorCodeForbidden)
	_, _, e = k.SetQueuePaused(sid, false, "")
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.PutDraft(sid, "phone", "msg", nil, 0)
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.DeleteSession(ctx, sid, true)
	check(e, model.ErrorCodeForbidden)
	_, e = k.ExecuteSlashCommand(ctx, sid, "test", "")
	check(e, model.ErrorCodeForbidden)
	_, e = k.GetControlCatalog(ctx, "inv", sid, "", "")
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.AnnotateSession(sid, nil, nil, nil, nil)
	check(e, model.ErrorCodeForbidden)
	_, e = k.PrepareFileAccess(ctx, sid, "file")
	check(e, model.ErrorCodeForbidden)
	_, e = k.UploadBlobChunk("", sid, "file", "", 1, 0, []byte("x"), true)
	check(e, model.ErrorCodeForbidden)
	_, e = k.GetSubagentGraph(ctx, sid, 1)
	check(e, model.ErrorCodeForbidden)
	_, _, _, e = k.DecideApproval(ctx, model.ApprovalDecision{SessionID: sid}, "phone")
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.RespondInput(ctx, sid, "req", "text")
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.CancelTurn(ctx, sid, "turn")
	check(e, model.ErrorCodeForbidden)
	_, _, e = k.SetSessionConfig(ctx, sid, nil, nil, 0)
	check(e, model.ErrorCodeForbidden)
	if len(k.agents.ListActiveRuntimes()) != 0 {
		t.Fatal("external history started a process")
	}
	rev := k.proj.CurrentRev()
	result, e = k.SetDataSources(ctx, "inv", result.State.ConfigRev, []model.SourceSelection{{SourceID: d.SourceID}}, nil, nil)
	if e != nil || result.RetractedUsageRows != 1 {
		t.Fatal(result, e)
	}
	check(k.CheckAccess(sid), model.ErrorCodeNotFound)
	if rec, e := st.GetSession(sid); e != nil || rec.DetachedAtMs != 0 || rec.DeletedAtMs != 0 {
		t.Fatal(rec, e)
	}
	if deltas := k.proj.Resume(k.proj.HostEpoch(), rev, false); len(deltas) < 2 || deltas[0].Kind != model.HostDeltaResync {
		t.Fatal(deltas)
	}
	_, e = k.SetDataSources(ctx, "inv", result.State.ConfigRev, []model.SourceSelection{{SourceID: d.SourceID, SessionsEnabled: true}}, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	check(k.CheckAccess(sid), model.ErrorCodeForbidden)
}

func TestDesktopGenerationRequiresQueueReview(t *testing.T) {
	k, rt, _, _ := newInvariantKernel(t, model.Capabilities{SendMessage: true})
	a := k.hydrateSession(model.SessionRecord{SessionID: "session", AgentID: "inv", SourceID: rt.accID}, nil)
	a.state.Queue.Items = []model.QueueItem{{ItemID: "queued"}}
	a.state.Queue.Paused = true
	a.state.setQueuePauseSource(true, true)
	a.state.RuntimeBlocked = true
	a.state.RuntimeBlockKind = "quota"
	now := time.Now().UnixMilli()
	k.reviewDesktopQueues("inv", now)
	k.recoverQuota("inv", &model.AgentQuota{Signal: model.QuotaSignalDesktopRPC, SourceID: rt.accID, ObservedMs: now, Windows: []model.QuotaWindow{{HasOfficialQuota: true, RemainingPercent: 50, Source: model.QuotaSourceOfficialQuota}}})
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.state.Queue.Paused || a.state.QueuePausedBySystem || a.state.Queue.PausedForQuota || a.state.RuntimeBlocked {
		t.Fatal(a.state.Queue)
	}
}
