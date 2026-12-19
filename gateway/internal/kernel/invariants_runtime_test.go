package kernel

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	"github.com/conduit-dev/conduit/gateway/internal/driver/codex"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDriverCapabilitiesTruthfulness(t *testing.T) {
	// 1. Antigravity: Interrupt==None, CancelTurn returns Unsupported, VerifiedConversationServiceMethods has exact 5 official methods (no CancelConversation).
	agyDrv := antigravity.New(antigravity.Config{DataDir: t.TempDir(), ConfigDir: t.TempDir()})
	agyCaps := agyDrv.Capabilities()
	if agyCaps.Interrupt != model.InterruptCapabilityNone {
		t.Fatalf("Antigravity MUST declare Interrupt==None, got %v", agyCaps.Interrupt)
	}
	if antigravity.VerifiedConversationServiceMethods["CancelConversation"] || len(antigravity.VerifiedConversationServiceMethods) != 5 {
		t.Fatalf("VerifiedConversationServiceMethods must contain ONLY the 5 official methods, got %+v", antigravity.VerifiedConversationServiceMethods)
	}
	agyRT, err := agyDrv.OpenRuntime(context.Background(), driver.AccountEnv{AccountID: "antigravity/default"})
	if err != nil {
		t.Fatalf("OpenRuntime agy: %v", err)
	}
	if err := agyRT.CancelTurn(context.Background(), "c1", ""); err == nil {
		t.Fatalf("Antigravity CancelTurn MUST return Unsupported error")
	} else if de, ok := err.(*model.DomainError); !ok || de.Code != model.ErrorCodeUnsupported {
		t.Fatalf("expected ErrorCodeUnsupported from Antigravity CancelTurn, got %v", err)
	}

	// 2. Codex: Interrupt==GracefulRPC & Steer==true MUST be backed by turn/interrupt & turn/steer in VerifiedRPCMethods.
	cdxDrv := codex.New(codex.Config{})
	cdxCaps := cdxDrv.Capabilities()
	if cdxCaps.Interrupt != model.InterruptCapabilityGracefulRPC || !cdxCaps.Steer {
		t.Fatalf("unexpected Codex capabilities: %+v", cdxCaps)
	}
	if !codex.VerifiedRPCMethods["turn/interrupt"] || !codex.VerifiedRPCMethods["turn/steer"] {
		t.Fatalf("Codex VerifiedRPCMethods missing turn/interrupt or turn/steer")
	}
}

func TestV314SyncCancelAntiDoubleSendHydrateRefreshAnd15mDedup(t *testing.T) {
	caps := model.Capabilities{
		InteractiveInput:    model.InputCapabilityNativeRPC,
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityGracefulRPC,
		TurnLifecycleEvents: true,
		AccountSwitchMode:   model.AccountSwitchModeRebind,
	}
	k, rt, clk, st := newInvariantKernel(t, caps)
	ctx := context.Background()

	// 1. hydrateSession refreshes stale SQLite capabilities from registered driver and persists back!
	staleRec := model.SessionRecord{
		SessionID:    "inv:stale_caps",
		AgentID:      "inv",
		AccountID:    "inv/acc1",
		NativeID:     "stale_caps",
		Title:        "Stale",
		Capabilities: model.Capabilities{SendMessage: true, Interrupt: model.InterruptCapabilityNone, Steer: false},
		CreatedAtMs:  clk.NowMs(),
		UpdatedAtMs:  clk.NowMs(),
	}
	_ = st.UpsertSession(&staleRec)
	hydAct := k.hydrateSession(staleRec, nil)
	hydAct.mu.Lock()
	refreshedCaps := hydAct.state.Record.Capabilities
	hydAct.mu.Unlock()
	if refreshedCaps.Interrupt != model.InterruptCapabilityGracefulRPC || !refreshedCaps.Steer {
		t.Fatalf("hydrateSession did not refresh stale capabilities: got %+v", refreshedCaps)
	}
	persisted, err := st.GetSession("inv:stale_caps")
	if err != nil || persisted == nil || !persisted.Capabilities.Steer {
		t.Fatalf("hydrateSession did not persist refreshed capabilities to SQLite: %+v, %v", persisted, err)
	}

	// 2. ChildrenBusy > 0: CanAutoDispatch == true (SEND_NOW=1), but DequeuePredicate == false!
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:     model.FactMeta{SID: "inv:s1", TsMs: clk.NowMs()},
		AgentID:      "inv",
		AccountID:    "inv/acc1",
		NativeID:     "s1",
		Title:        "V314",
		Capabilities: &caps,
	})
	act, _ := k.getActor("inv:s1")
	var r0 ReduceResult
	act.mu.Lock()
	act.state.ChildrenBusy["inv:child"] = "monitor"
	updatePhase(act.state, clk.NowMs(), &r0)
	if !CanAutoDispatch(act.state) || ComputeActionMask(act.state)&uint32(model.ActionSendNow) == 0 {
		act.mu.Unlock()
		t.Fatalf("expected CanAutoDispatch==true when only ChildrenBusy>0 and queue empty")
	}
	act.state.Queue.Items = []model.QueueItem{{ItemID: "q_wait", State: model.QueueItemStateQueued, Text: "wait for child"}}
	if DequeuePredicate(act.state, clk.NowMs()) {
		act.mu.Unlock()
		t.Fatalf("DequeuePredicate MUST still wait for ChildrenBusy==0!")
	}
	act.state.ChildrenBusy = make(map[string]string)
	act.state.Queue.Items = nil
	act.mu.Unlock()

	// 3. SubmitInput(AUTO) while FGActive + CanSteer + empty queue -> direct STEERED!
	//    With non-empty queue -> QUEUED at tail!
	act.mu.Lock()
	act.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t1", NativeTurnID: "nt1", StartedAtMs: clk.NowMs()}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()

	autoSteerRes, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "direct steer", Mode: model.SubmitInputModeAuto})
	if err != nil || autoSteerRes.Disposition != model.SubmitDispositionSteered {
		t.Fatalf("expected AUTO with empty queue + CanSteer to direct steer, got res=%+v err=%v", autoSteerRes, err)
	}

	// 4. steerSync timeout (DeadlineExceeded) MUST NOT auto-enqueue and MUST preserve draft!
	act.mu.Lock()
	act.state.Draft = model.SessionDraft{SessionID: "inv:s1", Text: "keep me", Rev: 1}
	act.mu.Unlock()
	rt.failSteerTimeout.Store(true)
	if _, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "keep me", ClearDraft: true, Mode: model.SubmitInputModeAuto}); err == nil {
		t.Fatalf("expected timeout error from steerSync on DeadlineExceeded")
	}
	rt.failSteerTimeout.Store(false)
	act.mu.Lock()
	if len(act.state.Queue.Items) != 0 || act.state.Draft.Text != "keep me" {
		act.mu.Unlock()
		t.Fatalf("anti-double-send VIOLATION: timeout enqueued=%d or lost draft=%q", len(act.state.Queue.Items), act.state.Draft.Text)
	}
	act.mu.Unlock()

	// 5. cancelTurnSync failure across all 4 entry points (NO fake OK, safe rollback)!
	rt.failCancel.Store(true)
	// (a) CancelTurn returns error and rolls back to FGActive
	if ok, _, err := k.CancelTurn(ctx, "inv:s1", ""); ok || err == nil {
		t.Fatalf("CancelTurn must return error on cancel failure")
	}
	// (b) SubmitInput(INTERRUPT_AND_SEND) returns error, removes newly inserted item, preserves draft!
	if _, err := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "keep me", ClearDraft: true, Mode: model.SubmitInputModeInterruptAndSend}); err == nil {
		t.Fatalf("SubmitInput(INTERRUPT_AND_SEND) must return error on cancel failure")
	}
	act.mu.Lock()
	if len(act.state.Queue.Items) != 0 || act.state.Draft.Text != "keep me" || act.state.Foreground.Kind != FGActive {
		act.mu.Unlock()
		t.Fatalf("SubmitInput(INTERRUPT_AND_SEND) failed rollback: q=%d draft=%q fg=%v", len(act.state.Queue.Items), act.state.Draft.Text, act.state.Foreground.Kind)
	}
	// (c) FlushQueueItem(INTERRUPT_AND_SEND) returns error and clears FlushOnIdle!
	act.state.Queue.Items = []model.QueueItem{{ItemID: "qf1", State: model.QueueItemStateQueued, Text: "queued"}}
	act.mu.Unlock()
	if _, _, _, _, err := k.FlushQueueItem(ctx, "inv:s1", "qf1", model.SubmitInputModeInterruptAndSend); err == nil {
		t.Fatalf("FlushQueueItem(INTERRUPT_AND_SEND) must return error on cancel failure")
	}
	act.mu.Lock()
	if act.state.Queue.Items[0].FlushOnIdle || act.state.Foreground.Kind != FGActive {
		act.mu.Unlock()
		t.Fatalf("FlushQueueItem failed rollback: flush=%v fg=%v", act.state.Queue.Items[0].FlushOnIdle, act.state.Foreground.Kind)
	}
	act.mu.Unlock()
	// (d) SwitchSessionAccount(INTERRUPT) rolls back FGCancelling, keeps PendingAccountSwitch, returns honest notice!
	swRes, err := k.SwitchSessionAccount(ctx, "inv:s1", "inv/acc2", model.SwitchAccountModeInterrupt, true, false)
	if err != nil || !swRes.EffectiveNextTurn || !strings.Contains(swRes.Notice, "停止失败") {
		t.Fatalf("SwitchSessionAccount(INTERRUPT) expected honest fallback notice, got res=%+v err=%v", swRes, err)
	}
	act.mu.Lock()
	if act.state.Foreground.Kind != FGActive || act.state.PendingAccountSwitch == nil {
		act.mu.Unlock()
		t.Fatalf("SwitchSessionAccount(INTERRUPT) rollback must restore FGActive and keep PendingAccountSwitch")
	}
	act.mu.Unlock()
	rt.failCancel.Store(false)

	// 6. 15-minute usr_* absorption window (#534/#535)
	sDedup := NewSessionState(model.SessionRecord{SessionID: "agy:d1", AgentID: "antigravity"})
	Reduce(sDedup, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:d1", TsMs: 1_000_000},
		Item:     model.Item{ItemID: "usr_1", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "long tool steer", StartedAtMs: 1_000_000},
	}, 1_000_000)
	// Arrives 10 minutes later (600_000 ms < 15m) -> MUST absorb without creating duplicate!
	Reduce(sDedup, model.FactItemUpsert{
		FactMeta: model.FactMeta{SID: "agy:d1", TsMs: 1_600_000},
		Item:     model.Item{ItemID: "conv-L9", Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted, Text: "long tool steer", StartedAtMs: 1_600_000},
	}, 1_600_000)
	if len(sDedup.Items) != 1 {
		t.Fatalf("expected 10m-delayed transcript user message to be absorbed into usr_1, got %d items", len(sDedup.Items))
	}

	// 7. #539 P1-GW4-1(a): steerSync passes through non-timeout errors (e.g. QuotaExhausted) untouched!
	act.mu.Lock()
	act.state.PendingAccountSwitch = nil // Isolate steering from the interrupted switch above.
	act.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t2", NativeTurnID: "nt2", StartedAtMs: clk.NowMs()}
	act.state.Queue.Items = nil
	act.state.Draft = model.SessionDraft{SessionID: "inv:s1", Text: "quota test", Rev: 1}
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	rt.failSteerQuota.Store(true)
	_, qErr := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "quota test", ClearDraft: true, Mode: model.SubmitInputModeAuto})
	rt.failSteerQuota.Store(false)
	if de, ok := qErr.(*model.DomainError); !ok || de.Code != model.ErrorCodeQuotaExhausted {
		t.Fatalf("P1-GW4-1 VIOLATION: expected ErrorCodeQuotaExhausted passed through, got %v", qErr)
	}

	// 8. #539 P1-GW4-2: cancelTurnSync race — if old turn finishes naturally while CancelTurn RPC is in flight
	//    and returns an error, MUST NOT delete the newly-queued/dispatched item and MUST return nil!
	act.mu.Lock()
	act.state.Foreground = ForegroundSlot{Kind: FGActive, Provenance: ProvenanceOurs, TurnID: "t_race", NativeTurnID: "nt_race", StartedAtMs: clk.NowMs()}
	act.state.Queue.Items = nil
	updatePhase(act.state, clk.NowMs(), &r0)
	act.mu.Unlock()
	rt.failCancel.Store(true)
	rt.onCancelHook = func() {
		// Simulate old turn completing naturally while CancelTurn RPC is in flight!
		act.mu.Lock()
		act.state.Foreground = ForegroundSlot{Kind: FGNone}
		updatePhase(act.state, clk.NowMs(), &r0)
		act.mu.Unlock()
	}
	raceRes, raceErr := k.SubmitInput(ctx, SubmitInputParams{SessionID: "inv:s1", Text: "survive race", Mode: model.SubmitInputModeInterruptAndSend})
	rt.onCancelHook = nil
	rt.failCancel.Store(false)
	if raceErr != nil || raceRes == nil || len(raceRes.Queue.Items) != 1 {
		t.Fatalf("P1-GW4-2 VIOLATION: cancelTurnSync must succeed and preserve item when old turn already ended, got res=%+v err=%v", raceRes, raceErr)
	}
}

func TestV315SessionRowAuthoritativeOnAllRPCsAndNoWriteAmplification(t *testing.T) {
	caps := model.Capabilities{
		InteractiveInput:    model.InputCapabilityNativeRPC,
		SendMessage:         true,
		Steer:               true,
		Interrupt:           model.InterruptCapabilityGracefulRPC,
		TurnLifecycleEvents: true,
		AccountSwitchMode:   model.AccountSwitchModeRebind,
	}
	k, _, clk, _ := newInvariantKernel(t, caps)
	ctx := context.Background()

	// 1. Discover session with zero CreatedAtMs/UpdatedAtMs (kernel fills now for !exists)
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:     model.FactMeta{SID: "inv:s_row", TsMs: clk.NowMs()},
		AgentID:      "inv",
		AccountID:    "inv/acc1",
		NativeID:     "s_row",
		Title:        "Row Test",
		Kind:         model.SessionKindUser,
		Capabilities: &caps,
	})
	// Wait for initial coalesced flush
	time.Sleep(30 * time.Millisecond)
	revAfterInit := k.proj.CurrentRev()

	// 2. Repeated identical discovery (with 0 timestamps) MUST NOT bump projection_log rev!
	for i := 0; i < 3; i++ {
		clk.Advance(2 * time.Second)
		k.IngestFact(model.FactSessionDiscovered{
			FactMeta:     model.FactMeta{SID: "inv:s_row", TsMs: clk.NowMs()},
			AgentID:      "inv",
			AccountID:    "inv/acc1",
			NativeID:     "s_row",
			Title:        "Row Test",
			Kind:         model.SessionKindUser,
			Capabilities: &caps,
		})
	}
	time.Sleep(30 * time.Millisecond)
	if got := k.proj.CurrentRev(); got != revAfterInit {
		t.Fatalf("repeated identical FactSessionDiscovered bumped projection rev from %d to %d", revAfterInit, got)
	}

	// 3. AttachSession -> Detail.Row & Snapshot.Detail.Row must have authoritative Section & SortKey
	attachRes, err := k.AttachSession("sub_v315", "inv:s_row", 0, true, 20)
	if err != nil {
		t.Fatalf("AttachSession: %v", err)
	}
	if attachRes.Detail.Row.Section == model.DirectorySectionUnspecified || attachRes.Detail.Row.SortKey == "" {
		t.Fatalf("AttachSession Detail.Row missing Section/SortKey: %+v", attachRes.Detail.Row)
	}
	if attachRes.Snapshot == nil || attachRes.Snapshot.Detail.Row.Section == model.DirectorySectionUnspecified || attachRes.Snapshot.Detail.Row.SortKey == "" {
		t.Fatalf("AttachSession Snapshot.Detail.Row missing Section/SortKey: %+v", attachRes.Snapshot)
	}

	// 4. AnnotateSession -> returned SessionRow must have authoritative Section (Pinned!) & SortKey
	pinned := true
	annRow, _, err := k.AnnotateSession("inv:s_row", nil, &pinned, nil, nil)
	if err != nil {
		t.Fatalf("AnnotateSession: %v", err)
	}
	if annRow.Section != model.DirectorySectionPinned || annRow.SortKey == "" {
		t.Fatalf("AnnotateSession row expected Section=Pinned & non-empty SortKey, got %+v", annRow)
	}

	// 5. SwitchSessionAccount -> Detail.Row must have authoritative Section & SortKey
	swRes, err := k.SwitchSessionAccount(ctx, "inv:s_row", "inv/acc2", model.SwitchAccountModeAfterCurrent, false, false)
	if err != nil {
		t.Fatalf("SwitchSessionAccount: %v", err)
	}
	if swRes.Detail.Row.Section == model.DirectorySectionUnspecified || swRes.Detail.Row.SortKey == "" {
		t.Fatalf("SwitchSessionAccount Detail.Row missing Section/SortKey: %+v", swRes.Detail.Row)
	}
}

func TestV316SessionReferencedFileWhitelistAttachPageAndLazyRescan(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, rt, clk, _ := newInvariantKernel(t, caps)
	ctx := context.Background()

	tmp := t.TempDir()
	wsDir := filepath.Join(tmp, "ws")
	desktopDir := filepath.Join(tmp, "Desktop")
	_ = os.MkdirAll(wsDir, 0o700)
	_ = os.MkdirAll(desktopDir, 0o700)

	fAttach := filepath.Join(desktopDir, "from-attach.yaml")
	fPage := filepath.Join(desktopDir, "from-page.yaml")
	fLazy := filepath.Join(desktopDir, "sample-config.yaml")
	fToolNoise := filepath.Join(desktopDir, "tool-noise.yaml")
	fSibling := filepath.Join(desktopDir, "sibling-secret.yaml")
	_ = os.WriteFile(fAttach, []byte("attach: ok\n"), 0o600)
	_ = os.WriteFile(fPage, []byte("page: ok\n"), 0o600)
	_ = os.WriteFile(fLazy, []byte("clash: ok\n"), 0o600)
	_ = os.WriteFile(fToolNoise, []byte("noise\n"), 0o600)
	_ = os.WriteFile(fSibling, []byte("nope\n"), 0o600)

	fileURI := func(abs string) string {
		path := filepath.ToSlash(abs)
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		return (&url.URL{Scheme: "file", Path: path}).String()
	}
	attachURI := fileURI(fAttach)
	pageURI := fileURI(fPage)
	lazyURI := fileURI(fLazy)
	noiseURI := fileURI(fToolNoise)

	rt.historyPages = []driver.HistoryPageResult{
		{
			Items: []model.Item{
				{ItemID: "m1", Kind: model.ItemKindMarkdown, Text: "See [cfg](" + attachURI + ")"},
				{ItemID: "t1", Kind: model.ItemKindToolCall, Text: noiseURI},
			},
			HasMore:    true,
			NextCursor: "page2",
		},
		{
			Items: []model.Item{
				{ItemID: "m0", Kind: model.ItemKindMarkdown, Text: "Older [page](" + pageURI + ")"},
			},
		},
	}
	rt.scannedRefPaths = []string{lazyURI}

	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:      model.FactMeta{SID: "inv:vfs1", TsMs: clk.NowMs()},
		AgentID:       "inv",
		AccountID:     "inv/acc1",
		NativeID:      "vfs1",
		WorkspaceRoot: wsDir,
		Capabilities:  &caps,
	})

	// 1. AttachSession hydrates page 1 and authorizes fAttach (but NOT tool-noise!)
	if _, err := k.AttachSession("sub1", "inv:vfs1", 0, true, 20); err != nil {
		t.Fatalf("AttachSession: %v", err)
	}
	if pf, err := k.PrepareFileAccess(ctx, "inv:vfs1", attachURI); err != nil || pf.PreviewText != "attach: ok\n" {
		t.Fatalf("AttachSession referenced file failed: %+v, %v", pf, err)
	}

	// 2. FetchHistoryPage (page2) authorizes fPage!
	if _, err := k.FetchHistoryPage(ctx, "inv:vfs1", "page2", 20); err != nil {
		t.Fatalf("FetchHistoryPage: %v", err)
	}
	if pf, err := k.PrepareFileAccess(ctx, "inv:vfs1", pageURI); err != nil || pf.PreviewText != "page: ok\n" {
		t.Fatalf("FetchHistoryPage referenced file failed: %+v, %v", pf, err)
	}

	// 3. Deep/post-restart file (fLazy) triggers lazy ScanReferencedFiles ONCE and authorizes PrepareFileAccess + ReadFileChunk!
	if pf, err := k.PrepareFileAccess(ctx, "inv:vfs1", lazyURI+"#L1-L1"); err != nil || pf.PreviewText != "clash: ok\n" {
		t.Fatalf("Lazy rescan PrepareFileAccess failed: %+v, %v", pf, err)
	}
	if ch, err := k.ReadFileChunk(ctx, "inv:vfs1", lazyURI, 0, 64); err != nil || string(ch.Data) != "clash: ok\n" {
		t.Fatalf("Lazy rescan ReadFileChunk failed: %+v, %v", ch, err)
	}
	if got := rt.scanCalls.Load(); got != 1 {
		t.Fatalf("expected exactly 1 lazy scan call, got %d", got)
	}

	// 4. Unreferenced sibling & ToolCall noise MUST remain FORBIDDEN (and mtime cache prevents redundant rescan!)
	if _, err := k.PrepareFileAccess(ctx, "inv:vfs1", fSibling); err == nil {
		t.Fatalf("unreferenced sibling file must be FORBIDDEN")
	}
	if _, err := k.PrepareFileAccess(ctx, "inv:vfs1", noiseURI); err == nil {
		t.Fatalf("ToolCall noise URI must be FORBIDDEN")
	}
	if got := rt.scanCalls.Load(); got != 1 {
		t.Fatalf("mtime cache should prevent redundant rescans, got %d", got)
	}
}

func TestV316GetControlCatalogIsolatesDeletedAccount(t *testing.T) {
	caps := model.Capabilities{SendMessage: true}
	k, _, clk, _ := newInvariantKernel(t, caps)
	ctx := context.Background()

	// Discover a session whose bound accountID ("inv/deleted_acc") does not exist in store/pool,
	// while agent "inv" has default account "inv/acc1".
	k.IngestFact(model.FactSessionDiscovered{
		FactMeta:     model.FactMeta{SID: "inv:stale_acc", TsMs: clk.NowMs()},
		AgentID:      "inv",
		AccountID:    "inv/deleted_acc",
		NativeID:     "stale_acc",
		Capabilities: &caps,
	})

	cat, err := k.GetControlCatalog(ctx, "inv", "inv:stale_acc", "inv/deleted_acc", "", "")
	if err != nil || cat == nil || cat.SessionID != "inv:stale_acc" || cat.AccountID != "inv/deleted_acc" || cat.ModelReadOnlyReason == "" || len(cat.Models) != 0 {
		t.Fatalf("expected unverified catalog, got cat=%+v err=%v", cat, err)
	}
}
