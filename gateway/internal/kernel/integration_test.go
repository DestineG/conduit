package kernel

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/clock"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
	"github.com/conduit-dev/conduit/gateway/internal/workspace"
)

type stubDriver struct {
	mu sync.Mutex

	failSendErr  error
	steeredCount int
	sentTurns    int
	firstSend    chan struct{}
}

func (d *stubDriver) ID() string { return "codex" }
func (d *stubDriver) Capabilities() model.Capabilities {
	return model.Capabilities{
		SendMessage:   true,
		CreateSession: true,
		Steer:         true,
		MessageQueue:  true,
	}
}

func (d *stubDriver) Info() model.AgentInfo {
	return model.AgentInfo{AgentID: "codex", DisplayName: "Codex", Available: true, DefaultCapabilities: d.Capabilities()}
}

func (d *stubDriver) OpenRuntime(ctx context.Context, env driver.RuntimeEnv) (driver.Runtime, error) {
	return &stubRuntime{drv: d, env: env}, nil
}

func (d *stubDriver) ColdDiscover(ctx context.Context, env driver.RuntimeEnv) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}

func (d *stubDriver) RegisterHooks(mux driver.HTTPRegistrar, sink driver.FactSink) {}

type stubRuntime struct {
	drv  *stubDriver
	env  driver.RuntimeEnv
	sink driver.FactSink
}

func (r *stubRuntime) Start(ctx context.Context, sink driver.FactSink) error {
	r.sink = sink
	return nil
}

func (r *stubRuntime) Stop() error { return nil }

func (r *stubRuntime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	return nil, nil
}

func (r *stubRuntime) CreateSession(ctx context.Context, req driver.CreateSessionReq) (driver.CreateSessionResult, error) {
	return driver.CreateSessionResult{
		NativeID:     "thr_" + r.env.StandardSourceID,
		Title:        req.Title,
		Capabilities: r.drv.Capabilities(),
	}, nil
}

func (r *stubRuntime) SendTurn(ctx context.Context, req driver.SendTurnReq) (string, error) {
	r.drv.mu.Lock()
	r.drv.sentTurns++
	if r.drv.sentTurns == 1 && r.drv.firstSend != nil {
		close(r.drv.firstSend)
	}
	err := r.drv.failSendErr
	r.drv.mu.Unlock()
	if err != nil {
		return "", err
	}
	return "nt_" + req.TurnID, nil
}

func (r *stubRuntime) SteerTurn(ctx context.Context, req driver.SteerTurnReq) error {
	r.drv.mu.Lock()
	r.drv.steeredCount++
	r.drv.mu.Unlock()
	return nil
}

func (r *stubRuntime) CancelTurn(ctx context.Context, nativeID, nativeTurnID string) error {
	return nil
}

func (r *stubRuntime) DecideApproval(ctx context.Context, approvalID string, decision model.ApprovalDecision) error {
	return nil
}

func (r *stubRuntime) FetchHistoryPage(ctx context.Context, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	return driver.HistoryPageResult{}, nil
}

func (r *stubRuntime) GetControlCatalog(ctx context.Context, nativeID, workspaceRoot string) (*model.ControlCatalog, error) {
	return &model.ControlCatalog{AgentID: "codex"}, nil
}

func (r *stubRuntime) SetSessionConfig(ctx context.Context, nativeID string, cfg model.SessionConfig) error {
	return nil
}

func (r *stubRuntime) ExecuteSlashCommand(ctx context.Context, nativeID, cmdName, args string) (string, error) {
	return "ok", nil
}

func (r *stubRuntime) GetSubagentGraph(ctx context.Context, nativeID string, boardLimit int) (*model.SubagentGraph, error) {
	return nil, nil
}

func (r *stubRuntime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) { return nil, nil }
func (r *stubRuntime) DeleteSession(ctx context.Context, nativeID string) error      { return nil }
func (r *stubRuntime) ListAutomations(ctx context.Context) ([]model.AutomationJob, error) {
	return nil, nil
}

func (r *stubRuntime) TriggerAutomation(ctx context.Context, automationID string) (string, error) {
	return "", nil
}

func TestKernelSubmitQueuePull(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	clk := clock.NewFake(time.Unix(1700000000, 0))

	proj, err := projection.NewEngine(st, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	var k *Kernel
	pool := agent.New(t.TempDir(), func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})
	drv := &stubDriver{firstSend: make(chan struct{})}
	pool.RegisterDriver(drv)

	vfsSvc := vfs.NewService(st, t.TempDir())
	k = New(st, clk, workspace.NewResolver(), pool, proj, vfsSvc, nil)
	defer k.Close()

	ctx := context.Background()
	if err := k.Bootstrap(ctx); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	// 1. SubmitInput creates session and dispatches immediately (<20ms)
	sub1, err := k.SubmitInput(ctx, SubmitInputParams{
		NewSession: &NewSessionParams{AgentID: "codex", Title: "Refactor Auth"},
		Text:       "Start task 1",
		Mode:       model.SubmitInputModeAuto,
		DeviceID:   "dev1",
	})
	if err != nil || sub1.Disposition != model.SubmitDispositionDispatching {
		t.Fatalf("sub1 = %+v, %v", sub1, err)
	}
	// #388 #4: Newly created managed session MUST have History.HasOlder == false!
	if actor0, ok := k.getActor(sub1.SessionID); !ok || actor0.state.History.HasOlder {
		t.Fatalf("expected new managed session to have History.HasOlder=false")
	}

	// 2. While busy, SubmitInput(AUTO) atomically enqueues!
	sub2, err := k.SubmitInput(ctx, SubmitInputParams{
		SessionID: sub1.SessionID,
		Text:      "Queued task 2",
		Mode:      model.SubmitInputModeAuto,
		DeviceID:  "dev1",
	})
	if err != nil || sub2.Disposition != model.SubmitDispositionQueued {
		t.Fatalf("expected QUEUED while busy, got %+v, %v", sub2, err)
	}

	// 3. FlushQueueItem(DISPATCH_NOW) while busy MUST return ERROR_CODE_CONFLICT!
	if _, _, _, _, err := k.FlushQueueItem(ctx, sub1.SessionID, sub2.QueueItemID, model.SubmitInputModeDispatchNow); err == nil {
		t.Fatalf("expected CONFLICT on FlushQueueItem while busy")
	}

	// 4. PullQueueItemToDraft deletes item and moves text to draft!
	qs, dr, _, err := k.PullQueueItemToDraft(sub1.SessionID, sub2.QueueItemID, "dev1", 0)
	if err != nil || len(qs.Items) != 0 || dr.Text != "Queued task 2" {
		t.Fatalf("PullQueueItemToDraft failed: qs=%+v dr=%+v err=%v", qs, dr, err)
	}

	waitSignal(t, drv.firstSend)
	k.IngestFact(model.FactTurnCompleted{
		FactMeta: model.FactMeta{SID: sub1.SessionID, TsMs: clk.NowMs()},
		TurnID:   sub1.TurnID,
		Outcome:  "completed",
	})
	time.Sleep(80 * time.Millisecond)

	actor, _ := k.getActor(sub1.SessionID)

	// 7. #400 #5: Send failure marks userItem FAILED and appends visible SystemNotice error!
	drv.mu.Lock()
	drv.failSendErr = model.NewError(model.ErrorCodeInternal, "agentapi failed")
	drv.mu.Unlock()
	_, err = k.SubmitInput(ctx, SubmitInputParams{
		SessionID: sub1.SessionID,
		Text:      "Will fail",
		Mode:      model.SubmitInputModeAuto,
		DeviceID:  "dev1",
	})
	if err != nil {
		t.Fatalf("SubmitInput: %v", err)
	}
	time.Sleep(80 * time.Millisecond)
	actor.mu.Lock()
	var failedUser, errNotice bool
	for _, it := range actor.state.Items {
		if it.Kind == model.ItemKindUserMessage && it.Text == "Will fail" && it.Status == model.ItemStatusFailed {
			failedUser = true
		}
		if it.Kind == model.ItemKindSystemNotice && it.Status == model.ItemStatusFailed {
			errNotice = true
		}
	}
	actor.mu.Unlock()
	if !failedUser || !errNotice {
		t.Fatalf("expected failed user item (%v) and failed SystemNotice (%v)", failedUser, errNotice)
	}

	// 8. #405 P0-3: FactSessionDiscovered preserves remote Archived/Pinned/Starred baseline (overridable by user)
	// and always refreshes Capabilities on existing sessions (e.g. READ_ONLY -> NEXT_TURN)!
	roCaps := model.Capabilities{SendMessage: true, ModelScope: model.ControlScopeReadOnly}
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "fake:remote1", TsMs: clk.NowMs(),
			AgentID: "codex",

			NativeID: "remote1",

			SourceID: k.agents.Standard("codex")},

		Title:                "Remote Archived",
		Capabilities:         &roCaps,
		HasRemoteAnnotations: true, Archived: true,
		Pinned:      true,
		CreatedAtMs: clk.NowMs(),
		UpdatedAtMs: clk.NowMs(),
	})
	remActor, ok := k.getActor("fake:remote1")
	if !ok {
		t.Fatalf("expected fake:remote1 actor")
	}
	remActor.mu.Lock()
	row1 := BuildSessionRow(remActor.state)
	remActor.mu.Unlock()
	if !row1.Archived || !row1.Pinned {
		t.Fatalf("expected remote Archived=true, Pinned=true, got %+v", row1)
	}

	// Re-discover with ModelScope=NEXT_TURN -> must refresh Capabilities on existing session!
	ntCaps := model.Capabilities{SendMessage: true, ModelScope: model.ControlScopeNextTurn}
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: "fake:remote1", TsMs: clk.NowMs(),
			AgentID: "codex",

			NativeID: "remote1",

			SourceID: k.agents.Standard("codex")},

		Capabilities:         &ntCaps,
		HasRemoteAnnotations: true, Archived: true,
		Pinned:      true,
		UpdatedAtMs: clk.NowMs(),
	})
	remActor.mu.Lock()
	refreshedScope := remActor.state.Record.Capabilities.ModelScope
	remActor.mu.Unlock()
	if refreshedScope != model.ControlScopeNextTurn {
		t.Fatalf("expected Capabilities.ModelScope refreshed to NEXT_TURN, got %v", refreshedScope)
	}

	// User AnnotateSession(Archived=false) overrides remote Archived=true!
	archFalse := false
	if _, _, err := k.AnnotateSession("fake:remote1", nil, nil, nil, &archFalse); err != nil {
		t.Fatalf("AnnotateSession: %v", err)
	}
	remActor.mu.Lock()
	row2 := BuildSessionRow(remActor.state)
	remActor.mu.Unlock()
	if row2.Archived {
		t.Fatalf("expected user annotation Archived=false to override remote Archived=true")
	}
}

func TestMigratedAntigravitySessionDesktopMediaThumbnailE2E(t *testing.T) {
	// #415: End-to-end verification:
	// ParseTranscriptLine (USER_INPUT.media) -> migrated v2 session (AuthorizedRoots==nil, virtual wsRoot) ->
	// AttachSession cold hydration -> SessionRoots -> GetImageThumbnail & PrepareFileAccess return real JPEG!
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tmpData := t.TempDir()
	convID := "f7c59567-7310-437a-82d7-c42df7297c8c"
	sid := antigravity.CanonicalSessionID(convID)
	convDir := filepath.Join(tmpData, "brain", convID)
	upDir := filepath.Join(convDir, ".user_uploaded")
	logDir := filepath.Join(convDir, ".system_generated", "logs")
	if err := os.MkdirAll(upDir, 0o700); err != nil {
		t.Fatalf("MkdirAll upDir: %v", err)
	}
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		t.Fatalf("MkdirAll logDir: %v", err)
	}

	// Write real JPEG file
	imgPath := filepath.Join(upDir, "media_1796906930180_773935ef.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 80, 60))
	img.Set(5, 5, color.RGBA{R: 120, G: 180, B: 240, A: 255})
	var jbuf bytes.Buffer
	if err := jpeg.Encode(&jbuf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}
	if err := os.WriteFile(imgPath, jbuf.Bytes(), 0o600); err != nil {
		t.Fatalf("WriteFile img: %v", err)
	}

	// Write real transcript.jsonl with desktop USER_INPUT.media (forward slashes)
	slashURI := filepath.ToSlash(imgPath)
	line := `{"step_index":2066,"type":"USER_INPUT","status":"DONE","content":"<USER_REQUEST>\n图里是我的问题\n</USER_REQUEST>","media":[{"mime_type":"image/jpeg","uri":"` + slashURI + `"}]}` + "\n"
	if err := os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatalf("WriteFile transcript: %v", err)
	}

	st, err := store.Open(":memory:", store.WithStandardRoots(map[string]string{"antigravity": tmpData}))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	// Seed a migrated v2 session with EMPTY AuthorizedRoots and virtual WorkspaceRoot!
	std, _ := st.ListDataSources("antigravity")
	now := time.Now().UnixMilli()
	_ = st.UpsertSession(&model.SessionRecord{
		SessionID:       sid,
		AgentID:         antigravity.AgentID,
		SourceID:        std.Sources[0].SourceID,
		NativeID:        convID,
		WorkspaceRoot:   "agy-project:long-term",
		AuthorizedRoots: nil,
		Title:           "Conduit",
		Origin:          model.SessionOriginAttached,
		Kind:            model.SessionKindUser,
		CreatedAtMs:     now,
		UpdatedAtMs:     now,
	})

	var k *Kernel
	pool := agent.New(t.TempDir(), func(f model.Fact) {
		if k != nil {
			k.IngestFact(f)
		}
	})
	agyDrv := antigravity.New(antigravity.Config{DataDir: tmpData, ConfigDir: t.TempDir()})
	pool.RegisterDriver(agyDrv)

	proj, err := projection.NewEngine(st, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	vfsSvc := vfs.NewService(st, t.TempDir())
	k = New(st, clock.NewFake(time.Now()), workspace.NewResolver(), pool, proj, vfsSvc, nil)
	if err := k.Bootstrap(ctx); err != nil {
		t.Fatalf("k.Bootstrap: %v", err)
	}
	defer k.Close()

	// Cold attach hydrates history from transcript.jsonl
	attRes, err := k.AttachSession("sub1", sid, 0, true, 100)
	if err != nil {
		t.Fatalf("AttachSession: %v", err)
	}
	if attRes.Snapshot == nil || len(attRes.Snapshot.Items) != 1 {
		t.Fatalf("expected 1 hydrated UserMessage item, got snap=%+v", attRes.Snapshot)
	}
	userItem := attRes.Snapshot.Items[0]
	if userItem.Kind != model.ItemKindUserMessage || len(userItem.Attachments) != 1 || !userItem.Attachments[0].IsImage {
		t.Fatalf("expected UserMessage with 1 image attachment, got %+v", userItem)
	}
	att := userItem.Attachments[0]

	// Verify SessionRoots automatically includes brain/<convID> and VFS returns real JPEG thumbnail + PrepareFileAccess!
	wsRoot, authRoots, allowedFiles := k.SessionRootsAndFiles(sid)
	mt, thumb, w, h, _, err := k.VFS().GetImageThumbnail(sid, att.FilePath, wsRoot, authRoots, allowedFiles, 512)
	if err != nil {
		t.Fatalf("GetImageThumbnail failed (wsRoot=%q authRoots=%v path=%q): %v", wsRoot, authRoots, att.FilePath, err)
	}
	if mt != "image/jpeg" || len(thumb) < 100 || w != 80 || h != 60 {
		t.Fatalf("unexpected thumbnail: mt=%q len=%d w=%d h=%d", mt, len(thumb), w, h)
	}
	pf, err := k.VFS().PrepareFileAccess(sid, att.FilePath, wsRoot, authRoots, allowedFiles)
	if err != nil {
		t.Fatalf("PrepareFileAccess failed: %v", err)
	}
	if !pf.IsImage || !pf.CanPreview || pf.BlobID == "" {
		t.Fatalf("unexpected PreparedFile: %+v", pf)
	}

	// #419 Root Cause C: Authoritative LS title overwrites stale offline title!
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta: model.FactMeta{SID: sid, TsMs: time.Now().UnixMilli(),
			AgentID: antigravity.AgentID,

			NativeID: convID,

			SourceID: k.agents.Standard("antigravity")},

		Title:              "Conduit Real LS Title",
		TitleAuthoritative: true,
		UpdatedAtMs:        time.Now().UnixMilli(),
	})
	act, _ := k.getActor(sid)
	act.mu.Lock()
	gotTitle := act.state.Record.Title
	act.mu.Unlock()
	if gotTitle != "Conduit Real LS Title" {
		t.Fatalf("expected authoritative LS title to overwrite old title, got %q", gotTitle)
	}

	// #422 P0: CreateSession for Antigravity MUST use canonical "agy:<id>" from driver.CreateSessionResult.SessionID
	// so live FactItemUpsert{SID: "agy:<id>"} routes to the newly created actor without dropping!
	agySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"conversationId":"created-999"}`))
	}))
	defer agySrv.Close()
	agyDrv2 := antigravity.New(antigravity.Config{
		AgentAPIBinary: fakeAgentAPI(t),
		DataDir:        tmpData,
		ConfigDir:      t.TempDir(),
		LSAddress:      strings.TrimPrefix(agySrv.URL, "http://"),
		CSRFToken:      "tok",
	})
	k.Close()
	pool = agent.New(t.TempDir(), nil)
	pool.RegisterDriver(agyDrv2)
	proj, _ = projection.NewEngine(st, time.Millisecond)
	k2 := New(st, clock.Real(), workspace.NewResolver(), pool, proj, vfsSvc, nil)
	defer k2.Close()
	if err := k2.LoadSources(ctx); err != nil {
		t.Fatal(err)
	}
	createdActor, _, err := k2.createManagedSession(ctx, NewSessionParams{
		AgentID: antigravity.AgentID,

		Title: "New Mobile AGY",
	}, "hi", nil)
	if err != nil {
		t.Fatalf("createManagedSession: %v", err)
	}
	if createdActor.state.Record.SessionID != "agy:created-999" {
		t.Fatalf("expected canonical session ID agy:created-999, got %q", createdActor.state.Record.SessionID)
	}
	k2.IngestFact(model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:created-999", TsMs: time.Now().UnixMilli()},
		Item:     model.Item{ItemID: "reply1", Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted, Text: "OK"},
	})
	createdActor.mu.Lock()
	gotItems := len(createdActor.state.Items)
	createdActor.mu.Unlock()
	if gotItems != 1 {
		t.Fatalf("expected FactItemUpsert on agy:created-999 to reach created actor, got %d items", gotItems)
	}
}

func fakeAgentAPI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agentapi")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}
	return path
}
