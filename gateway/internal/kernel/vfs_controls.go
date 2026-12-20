package kernel

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
)

func (k *Kernel) virtualWorkspace(id string) bool {
	if id == "" {
		return false
	}
	ws, err := k.st.GetWorkspace(id)
	return err == nil && ws.Kind == model.WorkspaceKindVirtual
}

func (k *Kernel) SetSessionConfig(ctx context.Context, sessionID string, mdl *model.ModelSelection, settings []model.SettingValue, expectedRev uint64) (model.SessionConfig, uint64, error) {
	if e := k.CheckAccess(sessionID); e != nil {
		return model.SessionConfig{}, 0, e
	}
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	var sourceID string
	var capturedRev uint64
	checkingModel := mdl != nil
	if checkingModel {
		actor.mu.Lock()
		rec := actor.state.Record
		capturedRev = rec.ActiveConfig.ConfigRev
		actor.mu.Unlock()
		sourceID = rec.SourceID
		release, e := k.reserve(sourceID)
		if e != nil {
			return model.SessionConfig{}, 0, e
		}
		defer release()
		rt, err := k.agents.AcquireRuntime(ctx, sourceID)
		if err != nil {
			return model.SessionConfig{}, 0, err
		}
		root := rec.WorkspaceRoot
		if k.virtualWorkspace(rec.WorkspaceID) {
			root = ""
		}
		cat, err := rt.GetControlCatalog(ctx, rec.NativeID, root)
		if err != nil {
			return model.SessionConfig{}, 0, err
		}
		if cat == nil || cat.AgentID != "" && cat.AgentID != rec.AgentID {
			return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeAgentUnavailable, "model catalog unavailable")
		}
		if cat.ModelReadOnlyReason == "" && len(cat.Models) > 0 {
			if err := model.ValidateModelSelection(cat.Models, mdl.ModelID, mdl.ReasoningEffort); err != nil {
				return model.SessionConfig{}, 0, err
			}
		}
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		return model.SessionConfig{}, 0, err
	}
	if current, ok := k.getActor(sessionID); !ok || current != actor || actor.state.Record.SessionID != sessionID || (checkingModel && actor.state.Record.SourceID != sourceID) {
		actor.mu.Unlock()
		return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeConflict, "session binding changed")
	}
	curRev := actor.state.Record.ActiveConfig.ConfigRev
	if (expectedRev != 0 && curRev != expectedRev) || (checkingModel && curRev != capturedRev) {
		actor.mu.Unlock()
		return model.SessionConfig{}, 0, model.NewError(model.ErrorCodeConflict, "config_rev mismatch")
	}
	if mdl != nil {
		actor.state.Record.ActiveConfig.Model = mdl
	}
	if settings != nil {
		current := append([]model.SettingValue(nil), actor.state.Record.ActiveConfig.Settings...)
		for _, sv := range settings {
			for i, v := range current {
				if v.Key == sv.Key {
					current = append(current[:i], current[i+1:]...)
					break
				}
			}
			if sv.Value != "" {
				current = append(current, sv)
			}
		}
		actor.state.Record.ActiveConfig.Settings = current
	}
	actor.state.Record.ActiveConfig.ConfigRev++
	cfg := actor.state.Record.ActiveConfig
	_ = k.st.UpsertSession(&actor.state.Record)
	actor.appendEventsLocked([]model.SessionEvent{{
		TsMs:        now,
		Kind:        model.EventDetailPatch,
		DetailPatch: &model.SessionDetailPatch{Config: &cfg},
	}})
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	return cfg, rev, nil
}

func (k *Kernel) GetControlCatalog(ctx context.Context, agentID, sessionID, wsID, wsRoot string) (*model.ControlCatalog, error) {
	if sessionID != "" {
		if err := k.CheckAccess(sessionID); err != nil {
			return nil, err
		}
	}
	ws, err := k.resolveSelection(wsID, wsRoot)
	if err != nil {
		return nil, err
	}
	wsRoot = ws.execRoot
	var sourceID string
	var nativeID string
	var cu *model.ContextUsage
	if sessionID != "" {
		if actor, ok := k.getActor(sessionID); ok {
			actor.mu.Lock()
			if agentID != "" && agentID != actor.state.Record.AgentID {
				actor.mu.Unlock()
				return nil, model.NewError(model.ErrorCodeInvalidArgument, "agent mismatch")
			}
			agentID = actor.state.Record.AgentID
			sourceID = actor.state.Record.SourceID
			nativeID = actor.state.Record.NativeID
			if wsID == "" {
				wsRoot = actor.state.Record.WorkspaceRoot
				if k.virtualWorkspace(actor.state.Record.WorkspaceID) {
					wsRoot = ""
				}
			}
			cu = actor.state.ContextUsage
			actor.mu.Unlock()
		} else {
			return nil, model.NewError(model.ErrorCodeNotFound, "session hidden")
		}
	}
	if sourceID == "" && agentID != "" {
		sourceID = k.agents.Standard(agentID)
	}
	unverified := func(id string) *model.ControlCatalog {
		return &model.ControlCatalog{AgentID: agentID, SessionID: sessionID, ModelScope: model.ControlScopeReadOnly, ModelReadOnlyReason: "catalog unavailable"}
	}
	if d, ok := k.source(sourceID); !ok || !d.SessionsEnabled {
		return nil, model.NewError(model.ErrorCodeForbidden, "enable standard sessions")
	}
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		if sourceID != "" && ctx.Err() == nil {
			return unverified(sourceID), nil
		}
		return nil, err
	}
	cat, err := rt.GetControlCatalog(ctx, nativeID, wsRoot)
	if err != nil {
		return nil, err
	}
	if cat == nil || cat.AgentID != "" && cat.AgentID != agentID {
		return unverified(sourceID), nil
	}
	copyCat := *cat
	cat = &copyCat
	cat.SessionID = sessionID
	if cat.ContextUsage == nil {
		cat.ContextUsage = cu
	}

	state, _ := k.st.ListDataSources(agentID)
	cat.QuotaWindows = k.quotas.Current(state).Windows
	return cat, nil
}

func (k *Kernel) ExecuteSlashCommand(ctx context.Context, sessionID, cmdName, args string) (string, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return "", model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	allowed := func() bool {
		return HardGate(actor.state) && len(actor.state.PendingInputs) == 0 && len(actor.state.PendingApprovals) == 0
	}
	if err := k.lockForSubmit(actor); err != nil {
		return "", err
	}
	if !allowed() {
		reason := ComputeActionBlockReason(actor.state)
		actor.mu.Unlock()
		return "", model.NewError(model.ErrorCodeConflict, reason)
	}
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	release, e := k.reserve(sourceID)
	if e != nil {
		return "", e
	}
	defer release()
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return "", err
	}
	actor.mu.Lock()
	valid := k.currentActorLocked(actor) && allowed() && actor.state.Record.SourceID == sourceID && actor.state.Record.NativeID == nativeID
	actor.mu.Unlock()
	if !valid {
		return "", model.NewError(model.ErrorCodeConflict, "会话状态已变化，无法执行命令")
	}
	return rt.ExecuteSlashCommand(ctx, nativeID, cmdName, args)
}

func (k *Kernel) AnnotateSession(sessionID string, title *string, pinned, starred, archived *bool) (model.SessionRow, uint64, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return model.SessionRow{}, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return model.SessionRow{}, 0, err
	}
	now := k.clk.NowMs()
	ann := &model.SessionAnnotation{
		SessionID:   sessionID,
		Title:       title,
		Pinned:      pinned,
		Starred:     starred,
		Archived:    archived,
		UpdatedAtMs: now,
	}
	if err := k.st.UpsertAnnotation(ann); err != nil {
		actor.mu.Unlock()
		return model.SessionRow{}, 0, err
	}
	stored, _ := k.st.GetAnnotation(sessionID)

	actor.state.Annotation = stored
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	row := BuildSessionRow(actor.state)
	canSend := actor.state.Record.Capabilities.SendMessage
	rev := k.proj.UpsertSessionRow(row, canSend, true)
	actor.mu.Unlock()
	// #400 #1: Sync user annotations back to desktop host if runtime implements SessionAnnotator.
	release, e := k.reserve(sourceID)
	if e != nil {
		return row, rev, nil
	}
	go func() {
		defer release()
		if rt, err := k.agents.AcquireRuntime(k.baseCtx, sourceID); err == nil {
			if sa, ok := rt.(driver.SessionAnnotator); ok {
				_ = sa.UpdateSessionAnnotations(k.baseCtx, nativeID, title, pinned, starred, archived)
			}
		}
	}()
	return row, rev, nil
}

func (k *Kernel) DeleteSession(ctx context.Context, sessionID string, localOnly bool) (bool, uint64, error) {
	k.bindingMu.Lock()
	actor, ok := k.getActor(sessionID)
	if !ok {
		k.bindingMu.Unlock()
		return false, 0, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	now := k.clk.NowMs()
	if err := k.lockForSubmit(actor); err != nil {
		k.bindingMu.Unlock()
		return false, 0, err
	}
	sourceID, nativeID := actor.state.Record.SourceID, actor.state.Record.NativeID
	if !localOnly {
		k.writes[sourceID]++
		defer func() { k.bindingMu.Lock(); k.writes[sourceID]--; k.bindingMu.Unlock() }()
	}
	deleted := k.deleteSessionAndUnlock(sessionID, now, actor)
	k.bindingMu.Unlock()
	if !deleted {
		return false, 0, model.NewError(model.ErrorCodeInternal, "failed to persist session deletion")
	}

	remoteDeleted := false
	if !localOnly {
		if rt, err := k.agents.AcquireRuntime(ctx, sourceID); err == nil {
			if rt.DeleteSession(ctx, nativeID) == nil {
				remoteDeleted = true
			}
		}
	}
	return remoteDeleted, k.proj.CurrentRev(), nil
}

func (k *Kernel) GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int) (*model.SubagentGraph, error) {
	if e := k.CheckAccess(sessionID); e != nil {
		return nil, e
	}
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	actor.mu.Lock()
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	actor.mu.Unlock()
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	g, err := rt.GetSubagentGraph(ctx, nativeID, boardLimit)
	if err == nil && g != nil {
		actor.mu.Lock()
		actor.state.SubagentGraph = g
		actor.mu.Unlock()
	}
	return g, err
}

func (k *Kernel) ListAutomations(ctx context.Context, agentFilter string) ([]model.AutomationJob, error) {
	var out []model.AutomationJob
	for _, drv := range k.agents.ListDrivers() {
		if agentFilter != "" && drv.ID() != agentFilter {
			continue
		}
		sourceID := k.agents.Standard(drv.ID())
		if rt, err := k.agents.AcquireRuntime(ctx, sourceID); err == nil {
			if jobs, err := rt.ListAutomations(ctx); err == nil {
				out = append(out, jobs...)
			}
		}
	}
	k.proj.SetAutomations(out)
	return out, nil
}

func (k *Kernel) TriggerAutomation(ctx context.Context, agentID, automationID string) (string, error) {
	sourceID := k.agents.Standard(agentID)
	release, err := k.reserve(sourceID)
	if err != nil {
		return "", err
	}
	defer release()
	rt, err := k.agents.AcquireRuntime(ctx, sourceID)
	if err != nil {
		return "", err
	}
	return rt.TriggerAutomation(ctx, automationID)
}

func (k *Kernel) SessionRoots(sessionID string) (wsRoot string, authRoots []string) {
	wsRoot, authRoots, _ = k.SessionRootsAndFiles(sessionID)
	return wsRoot, authRoots
}

func (k *Kernel) SessionRootsAndFiles(sessionID string) (wsRoot string, authRoots []string, allowedFiles []string) {
	if e := k.CheckAccess(sessionID); e != nil {
		return "", nil, nil
	}
	var agentID, nativeID string
	if actor, ok := k.getActor(sessionID); ok {
		actor.mu.Lock()
		wsRoot = actor.state.Record.WorkspaceRoot
		authRoots = append([]string(nil), actor.state.Record.AuthorizedRoots...)
		agentID = actor.state.Record.AgentID
		nativeID = actor.state.Record.NativeID
		if len(actor.state.ReferencedFiles) > 0 {
			allowedFiles = make([]string, 0, len(actor.state.ReferencedFiles))
			for p := range actor.state.ReferencedFiles {
				allowedFiles = append(allowedFiles, p)
			}
		}
		actor.mu.Unlock()
	}
	if agentID != "" && nativeID != "" {
		if drv, ok := k.agents.Driver(agentID); ok {
			if prov, ok := drv.(driver.AuthorizedRootsProvider); ok {
				authRoots = mergeUniqueRoots(authRoots, prov.DefaultAuthorizedRoots(nativeID))
			}
		}
	}
	return wsRoot, authRoots, allowedFiles
}

// EnsureReferencedFilesScanned lazily scans the session's backing transcript (cached by file mtime)
// via driver.ReferencedFileScanner so cross-root file:// links from deep history or before gateway restart
// are authorized seamlessly without SQLite schema changes (#557).
func (k *Kernel) EnsureReferencedFilesScanned(ctx context.Context, sessionID string) bool {
	if e := k.CheckAccess(sessionID); e != nil {
		return false
	}
	actor, ok := k.getActor(sessionID)
	if !ok {
		return false
	}
	actor.mu.Lock()
	sourceID := actor.state.Record.SourceID
	nativeID := actor.state.Record.NativeID
	lastMtimeNs := actor.state.ReferencedScanMtimeNs
	actor.mu.Unlock()
	if sourceID == "" || nativeID == "" {
		return false
	}
	scanCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rt, err := k.agents.AcquireRuntime(scanCtx, sourceID)
	if err != nil {
		return false
	}
	scanner, ok := rt.(driver.ReferencedFileScanner)
	if !ok {
		return false
	}
	paths, newMtimeNs, scanned := scanner.ScanReferencedFiles(scanCtx, nativeID, lastMtimeNs)
	if !scanned {
		return false
	}
	added := 0
	actor.mu.Lock()
	actor.state.ReferencedScanMtimeNs = newMtimeNs
	for _, p := range paths {
		if recordReferencedFile(actor.state, p) {
			added++
		}
	}
	actor.mu.Unlock()
	return added > 0
}

func shouldLazyRescanVFS(err error) bool {
	de, ok := err.(*model.DomainError)
	if !ok || de.Code != model.ErrorCodeForbidden {
		return false
	}
	msg := strings.ToLower(de.Message)
	if strings.Contains(msg, "sensitive") || strings.Contains(msg, "remote file uri") || strings.Contains(msg, "unc") {
		return false
	}
	return true
}

func (k *Kernel) PrepareFileAccess(ctx context.Context, sessionID, rawPath string) (*vfs.PreparedFile, error) {
	if e := k.CheckAccess(sessionID); e != nil {
		return nil, e
	}
	wsRoot, authRoots, allowedFiles := k.SessionRootsAndFiles(sessionID)
	pf, err := k.VFS().PrepareFileAccess(sessionID, rawPath, wsRoot, authRoots, allowedFiles)
	if err != nil && shouldLazyRescanVFS(err) && k.EnsureReferencedFilesScanned(ctx, sessionID) {
		wsRoot, authRoots, allowedFiles = k.SessionRootsAndFiles(sessionID)
		return k.VFS().PrepareFileAccess(sessionID, rawPath, wsRoot, authRoots, allowedFiles)
	}
	return pf, err
}

func (k *Kernel) ReadFileChunk(ctx context.Context, sessionID, rawPath string, offset uint64, maxBytes uint32) (*vfs.FileChunk, error) {
	if e := k.CheckAccess(sessionID); e != nil {
		return nil, e
	}
	wsRoot, authRoots, allowedFiles := k.SessionRootsAndFiles(sessionID)
	ch, err := k.VFS().ReadFileChunk(sessionID, rawPath, wsRoot, authRoots, allowedFiles, offset, maxBytes)
	if err != nil && shouldLazyRescanVFS(err) && k.EnsureReferencedFilesScanned(ctx, sessionID) {
		wsRoot, authRoots, allowedFiles = k.SessionRootsAndFiles(sessionID)
		return k.VFS().ReadFileChunk(sessionID, rawPath, wsRoot, authRoots, allowedFiles, offset, maxBytes)
	}
	return ch, err
}

func (k *Kernel) GetImageThumbnail(ctx context.Context, sessionID, rawPath string, maxDim int) (string, []byte, int, int, string, error) {
	if e := k.CheckAccess(sessionID); e != nil {
		return "", nil, 0, 0, "", e
	}
	wsRoot, authRoots, allowedFiles := k.SessionRootsAndFiles(sessionID)
	mt, data, w, h, fb, err := k.VFS().GetImageThumbnail(sessionID, rawPath, wsRoot, authRoots, allowedFiles, maxDim)
	if err != nil && shouldLazyRescanVFS(err) && k.EnsureReferencedFilesScanned(ctx, sessionID) {
		wsRoot, authRoots, allowedFiles = k.SessionRootsAndFiles(sessionID)
		return k.VFS().GetImageThumbnail(sessionID, rawPath, wsRoot, authRoots, allowedFiles, maxDim)
	}
	return mt, data, w, h, fb, err
}

func mergeUniqueRoots(base, extra []string) []string {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]string, 0, len(base)+len(extra))
	add := func(r string) {
		r = strings.TrimSpace(r)
		if r == "" {
			return
		}
		key := strings.ToLower(r)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, r)
	}
	for _, r := range base {
		add(r)
	}
	for _, r := range extra {
		add(r)
	}
	return out
}

func (k *Kernel) UploadBlobChunk(uploadID, sessionID, filename, mimeType string, totalSize, offset int64, data []byte, isLast bool) (*vfs.UploadChunkResult, error) {
	return k.UploadForDevice("", uploadID, sessionID, filename, mimeType, totalSize, offset, data, isLast)
}

func (k *Kernel) UploadForDevice(deviceID, uploadID, sessionID, filename, mimeType string, totalSize, offset int64, data []byte, isLast bool) (*vfs.UploadChunkResult, error) {
	actor, ok := k.getActor(sessionID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "session not found")
	}
	if err := k.lockForSubmit(actor); err != nil {
		return nil, err
	}
	rec := actor.state.Record
	actor.mu.Unlock()
	if !rec.Capabilities.SendMessage {
		return nil, model.NewError(model.ErrorCodeForbidden, "session is read-only")
	}
	release, e := k.reserve(rec.SourceID)
	if e != nil {
		return nil, e
	}
	defer release()
	verify := func() error {
		if err := k.lockForSubmit(actor); err != nil {
			return err
		}
		defer actor.mu.Unlock()
		current := actor.state.Record
		if other, ok := k.getActor(sessionID); !ok || other != actor || !current.Capabilities.SendMessage || rec.WorkspaceRoot != current.WorkspaceRoot || rec.NativeID != current.NativeID || rec.SourceID != current.SourceID {
			return model.NewError(model.ErrorCodeConflict, "upload session changed")
		}
		return nil
	}
	generation := fmt.Sprintf("%d:%q:%q:%q", actor.generation, rec.SourceID, rec.NativeID, rec.WorkspaceRoot)
	return k.vfsSvc.UploadForDevice(deviceID, generation, uploadID, sessionID, filename, mimeType, totalSize, offset, data, isLast, verify)
}

func (k *Kernel) resolveAttachmentRefs(sid string, blobIDs []string) ([]model.AttachmentRef, error) {
	var out []model.AttachmentRef
	for _, id := range blobIDs {
		att, err := k.vfsSvc.ResolveUpload(sid, id)
		if err != nil {
			return nil, err
		}
		out = append(out, att)
	}
	return out, nil
}

func (k *Kernel) refreshAttachments(sid string, atts []model.AttachmentRef) ([]model.AttachmentRef, error) {
	ids := make([]string, len(atts))
	for i, att := range atts {
		ids[i] = att.BlobID
	}
	return k.resolveAttachmentRefs(sid, ids)
}
