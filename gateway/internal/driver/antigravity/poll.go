package antigravity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Serialize admission with Stop for ticker, hook, send and steer polls alike.
func (r *Runtime) requestPoll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	ctx := r.rtCtx
	if ctx == nil {
		ctx = context.Background()
	} // Hooks can precede Start.
	if r.stopped || ctx.Err() != nil {
		return
	}
	r.wg.Go(func() { r.pollOnce(ctx) })
}

// pollOnce implements stateless T1 LS RunState polling + T3 Swarm topology discovery (#459):
// 1. Sole T1 running truth: Language Server Conversation.State.RunState (main + children + swarm workers).
// 2. members.json is T3 topology ONLY (skipping coordinator & killed); never used as running truth.
// 3. GENERIC(RUNNING) transcript scraping is completely removed.
// 4. Consecutive LS failures >= 2 emit runtime-level ActivityUnknown (freezes dequeue, no false completed).
func (r *Runtime) pollOnce(ctx context.Context) {
	if r.driver != nil && r.driver.cfg.SessionPolicy != nil {
		if _, enabled := r.driver.cfg.SessionPolicy(); !enabled {
			return
		}
	}
	if !r.listMu.TryLock() {
		r.pollHot(ctx)
		return
	}
	defer r.listMu.Unlock()

	r.mu.Lock()
	sink := r.sink
	replay := r.lastFullList.IsZero()
	needFull := r.scan.restart || r.scan.token != "" || replay || time.Since(r.lastFullList) >= FullListInterval
	r.mu.Unlock()
	if sink == nil || ctx.Err() != nil {
		return
	}

	nowTime := time.Now()
	now := nowTime.UnixMilli()
	brainDir := r.client.BrainDir()
	childCaps := r.driver.Capabilities().ForSessionKind(model.SessionKindSubagent)

	offlineScan := func() {
		cold := replay && r.lastOfflineScan.IsZero()
		targets := make(map[string]bool)
		r.mu.Lock()
		for id := range r.activeQuestions {
			targets[id] = true
		}
		for id := range r.hotSessions {
			targets[id] = true
		}
		r.mu.Unlock()
		if needFull && (r.lastOfflineScan.IsZero() || nowTime.Sub(r.lastOfflineScan) >= FullListInterval) {
			r.lastOfflineScan = nowTime
			convs := r.client.scanBrainDirFallback()
			for _, f := range r.driver.convsToFacts(r.env.StandardSourceID, convs, false) {
				sink(f)
			}
			for _, conv := range convs {
				if isConvWithinWindow(conv, brainDir, nowTime, 72*time.Hour) {
					targets[conv.ID] = true
				}
			}
		}
		for id := range targets {
			r.scanAndEmitTasks(sink, brainDir, id, "", 0, now, cold)
		}
	}
	if !r.client.HasLS() {
		r.mu.Lock()
		r.emptyFullStreak = 0
		r.mu.Unlock()
		offlineScan()
		// Offline fallback: ONLY cold-discover sessions on initial/full poll; NEVER emit Busy/Idle!
		if needFull {
			r.mu.Lock()
			r.lastFullList = nowTime
			r.mu.Unlock()
		}
		return
	}

	listCtx, listCancel := context.WithTimeout(ctx, 4*time.Second)

	var convs []Conversation
	var complete, fromLS bool
	var err error
	if needFull {
		convs, complete, fromLS, err = r.client.listRound(listCtx, &r.scan, 16)
	} else {
		convs, _, err = r.client.ListConversationsPage(listCtx, 100, "", false)
		fromLS = err == nil
	}

	listCancel()
	if err != nil || !fromLS {
		r.pollHot(ctx)
		offlineScan()
		r.mu.Lock()
		r.emptyFullStreak = 0
		r.lsFailStreak++
		streak := r.lsFailStreak
		r.mu.Unlock()
		if streak >= 2 {
			sink(model.FactActivityObserved{
				FactMeta: model.FactMeta{TsMs: now,
					AgentID:  AgentID,
					SourceID: r.env.StandardSourceID},

				SourceQuality: model.ActivityQualitySnapshot,
				State:         model.ActivityUnknown,
				Reason:        "桌面端未连接",
			})
		}
		return
	}

	r.mu.Lock()
	count := len(convs)
	if needFull {
		count = len(r.scan.ids)
	}
	emitSnapshot := r.observeListLocked(needFull, complete, count)
	prevFailStreak := r.lsFailStreak
	wasDown := prevFailStreak >= 2
	r.lsFailStreak = 0
	if needFull {
		r.lastFullList = nowTime
	}
	hotHintCopy := make([]string, 0, len(r.hotSessions))
	for id := range r.hotSessions {
		hotHintCopy = append(hotHintCopy, id)
	}
	activeTaskCopy := make([]string, 0, len(r.activeTaskConvs))
	for id := range r.activeQuestions {
		activeTaskCopy = append(activeTaskCopy, id)
	}
	for id := range r.activeTaskConvs {
		activeTaskCopy = append(activeTaskCopy, id)
	}
	r.mu.Unlock()

	lsStartMs := r.getLSStartTimeMs(wasDown || prevFailStreak > 0 || needFull)

	// #466 P0(c): On first successful poll after LS outage, emit runtime-level ActivityHealthy
	// to clear DriverUnhealthy for idle off-page sessions without touching FGUnknown slots.
	if wasDown {
		sink(model.FactActivityObserved{
			FactMeta: model.FactMeta{TsMs: now,
				AgentID:  AgentID,
				SourceID: r.env.StandardSourceID},

			SourceQuality: model.ActivityQualitySnapshot,
			State:         model.ActivityHealthy,
		})
	}

	// Emit FactSessionDiscovered + FactTopLevelSnapshot on full poll (initial + 60s).
	if needFull {
		for _, f := range r.driver.convsToFacts(r.env.StandardSourceID, convs, true) {
			sink(f)
		}
		if emitSnapshot {
			sink(model.FactTopLevelSnapshot{
				IncludeArchived: true,
				FactMeta: model.FactMeta{TsMs: r.scan.started,
					AgentID:  AgentID,
					SourceID: r.env.StandardSourceID},

				TopLevelNativeIDs: r.scan.top,
			})
		}
	}

	// Build convID -> RunState map from LS response so workers already in page 1 need ZERO extra RPCs!
	convStateMap := make(map[string]string, len(convs))
	for _, c := range convs {
		if c.ID != "" {
			convStateMap[c.ID] = strings.ToUpper(strings.TrimSpace(c.State.RunState))
		}
	}

	var observedMu sync.Mutex
	type deferredIdle struct {
		captured time.Time
		fact     model.FactActivityObserved
	}
	var idleAfterScan []deferredIdle
	observedIDs := make(map[string]bool, len(convs))
	emitLSActivity := func(convID, rs string, captured time.Time) {
		observedMu.Lock()
		observedIDs[convID] = true
		observedMu.Unlock()
		st := model.ActivityIdle
		reason := ""
		switch strings.TrimPrefix(rs, "RUN_STATE_") {
		case "RUNNING":
			st = model.ActivityBusy
			reason = "桌面端运行中"
		case "IDLE", "COMPLETED", "CANCELLED", "FAILED":
		default:
			return
		}
		activity := model.FactActivityObserved{
			FactMeta: model.FactMeta{SID: CanonicalSessionID(convID), NativeID: convID,
				AgentID:  AgentID,
				SourceID: r.env.StandardSourceID},

			SourceQuality: model.ActivityQualitySnapshot,
			State:         st,
			Reason:        reason,
		}
		// Idle can release a persisted FlushOnIdle immediately. Publish questions
		// first so an idle LS snapshot cannot bypass a pending desktop choice.
		if st == model.ActivityIdle {
			observedMu.Lock()
			idleAfterScan = append(idleAfterScan, deferredIdle{captured, activity})
			observedMu.Unlock()
			return
		}
		r.publishActivity(sink, captured, activity)
	}

	hotChildQuerySet := make(map[string]bool)
	var hotChildQueryIDs []string
	coldFullChildCount := 0
	missingWorkerIDs := make(map[string]bool)
	var taskScanMu sync.Mutex
	taskScanTargets := make(map[string]string, len(hotHintCopy)+len(activeTaskCopy)+16)
	killedWorkerIDs := make(map[string]bool)
	addTaskTarget := func(convID, ownerTitle string) {
		if convID == "" {
			return
		}
		taskScanMu.Lock()
		if prev, ok := taskScanTargets[convID]; !ok || (prev == "" && ownerTitle != "") {
			taskScanTargets[convID] = ownerTitle
		}
		taskScanMu.Unlock()
	}
	for _, id := range hotHintCopy {
		addTaskTarget(id, "")
	}
	for _, id := range activeTaskCopy {
		addTaskTarget(id, "")
	}

	for _, c := range convs {
		if c.ID == "" {
			continue
		}
		sid := CanonicalSessionID(c.ID)
		rs := convStateMap[c.ID]
		isRunning := rs == "RUNNING" || rs == "RUN_STATE_RUNNING"

		// Each row carries the capture time of its own page.
		emitLSActivity(c.ID, rs, c.captured)

		pNat := strings.TrimSpace(c.Metadata.ParentConversationID)
		isTopLevel := pNat == "" || strings.EqualFold(pNat, "swarm")
		cTitle := firstNonEmptyStr(c.Annotations.Title, c.State.Summary, c.ID)

		if !strings.Contains(rs, "WAITING") && !r.isHotConv(brainDir, c.ID, isRunning, nowTime) {
			// #466 P1-4 + #476 (c) + #563: On initial/60s full poll, cover non-archived sessions
			// updated within 72h (aligned with hardCap) plus their non-killed swarm workers & children
			// for deterministic task scanning so silent 12h+ commands survive gateway restarts!
			if needFull && !c.Annotations.Archived && isConvWithinWindow(c, brainDir, nowTime, 72*time.Hour) {
				addTaskTarget(c.ID, cTitle)
				if isTopLevel {
					if HasSwarmDir(brainDir, c.ID) {
						if g, err := ParseSwarmFromDir(sid, swarmDirForConv(brainDir, c.ID), 0); err == nil {
							for _, node := range g.Nodes {
								if node.IsCoordinator {
									continue
								}
								workerConvID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
								if workerConvID == "" || workerConvID == c.ID {
									continue
								}
								if node.Status == model.SubagentStatusKilled {
									killedWorkerIDs[workerConvID] = true
									continue
								}
								wTitle := firstNonEmptyStr(node.Name, workerConvID)
								sink(model.FactSessionDiscovered{
									FactMeta: model.FactMeta{SID: CanonicalSessionID(workerConvID), TsMs: now,
										AgentID:  AgentID,
										SourceID: r.env.StandardSourceID,
										NativeID: workerConvID},

									Title:          wTitle,
									Origin:         model.SessionOriginAttached,
									Kind:           model.SessionKindSubagent,
									Capabilities:   &childCaps,
									ParentNativeID: c.ID,
									ParentTitle:    c.Annotations.Title,
									CreatedAtMs:    0,
									UpdatedAtMs:    0,
								})
								addTaskTarget(workerConvID, wTitle)
							}
						}
					}
					if coldFullChildCount < 20 && !hotChildQuerySet[c.ID] {
						hotChildQuerySet[c.ID] = true
						hotChildQueryIDs = append(hotChildQueryIDs, c.ID)
						coldFullChildCount++
					}
				}
			}
			continue
		}

		addTaskTarget(c.ID, cTitle)
		if isTopLevel && !c.Annotations.Archived && !hotChildQuerySet[c.ID] {
			hotChildQuerySet[c.ID] = true
			hotChildQueryIDs = append(hotChildQueryIDs, c.ID)
		}

		// T3 topology ONLY from members.json: skip coordinator & killed; bind worker -> parent idempotently;
		// query LS GetConversation ONLY for workers missing from page 1 convStateMap!
		if HasSwarmDir(brainDir, c.ID) {
			if g, err := ParseSwarmFromDir(sid, swarmDirForConv(brainDir, c.ID), 0); err == nil {
				for _, node := range g.Nodes {
					if node.IsCoordinator {
						continue
					}
					workerConvID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
					if workerConvID == "" || workerConvID == c.ID {
						continue
					}
					if node.Status == model.SubagentStatusKilled {
						killedWorkerIDs[workerConvID] = true
						continue
					}
					wTitle := firstNonEmptyStr(node.Name, workerConvID)
					sink(model.FactSessionDiscovered{
						FactMeta: model.FactMeta{SID: CanonicalSessionID(workerConvID), TsMs: now,
							AgentID:  AgentID,
							SourceID: r.env.StandardSourceID,
							NativeID: workerConvID},

						Title:          wTitle,
						Origin:         model.SessionOriginAttached,
						Kind:           model.SessionKindSubagent,
						Capabilities:   &childCaps,
						ParentNativeID: c.ID,
						ParentTitle:    c.Annotations.Title,
						CreatedAtMs:    0,
						UpdatedAtMs:    0,
					})
					addTaskTarget(workerConvID, wTitle)
					if _, inMap := convStateMap[workerConvID]; !inMap {
						missingWorkerIDs[workerConvID] = true
					}
				}
			}
		}

		r.tailConvTranscriptAndArtifacts(sink, c.ID, sid, now)
	}

	// Bounded concurrent LS queries (cap 4, 1500ms timeout) for hot top-level children + missing swarm workers.
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for _, parentID := range hotChildQueryIDs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(pid string) {
			defer wg.Done()
			defer func() { <-sem }()
			childCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			children, complete, cErr := r.client.ListChildConversations(childCtx, pid)
			// Partial pages provide positive evidence only. Unseen hot children
			// still get direct coverage below.
			if !complete && cErr != nil && len(children) == 0 {
				return
			}
			for _, child := range children {
				if child.ID == "" || child.ID == pid {
					continue
				}
				childTitle := firstNonEmptyStr(child.Annotations.Title, child.State.Summary, child.ID)
				childCreated := parseRFC3339Ms(child.Metadata.CreateTime)
				childUpdated := parseRFC3339Ms(child.State.UpdateTime)
				sink(model.FactSessionDiscovered{
					FactMeta: model.FactMeta{SID: CanonicalSessionID(child.ID), TsMs: now,
						AgentID:  AgentID,
						SourceID: r.env.StandardSourceID,
						NativeID: child.ID},

					Title:          childTitle,
					Origin:         model.SessionOriginAttached,
					Kind:           model.SessionKindSubagent,
					Capabilities:   &childCaps,
					ParentNativeID: pid,
					Pinned:         child.Annotations.Pinned,
					Starred:        child.Annotations.Starred,
					Archived:       child.Annotations.Archived,
					CreatedAtMs:    childCreated,
					UpdatedAtMs:    childUpdated,
				})
				addTaskTarget(child.ID, childTitle)
				emitLSActivity(child.ID, strings.ToUpper(strings.TrimSpace(child.State.RunState)), child.captured)
			}
		}(parentID)
	}
	for wID := range missingWorkerIDs {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(wid string) {
			defer wg.Done()
			defer func() { <-sem }()
			wCtx, wCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			captured := time.Now()
			conv, wErr := r.client.GetConversation(wCtx, wid)
			wCancel()
			if wErr != nil || conv == nil {
				if errors.Is(wErr, ErrConversationNotFound) {
					emitLSActivity(wid, "RUN_STATE_IDLE", captured)
				}
				return
			}
			emitLSActivity(wid, strings.ToUpper(strings.TrimSpace(conv.State.RunState)), captured)
		}(wID)
	}
	wg.Wait()

	// #466 P0(b) Coverage Invariant: Every nativeID in kernel's hotSessions that did NOT receive
	// an observation via list/children/workers in this poll MUST be queried directly via GetConversation
	// (cap 4, 1.5s timeout) so no subagent or off-page session can ever stall in FGUnknown or Busy!
	var uncovered []string
	observedMu.Lock()
	for _, id := range hotHintCopy {
		if !observedIDs[id] {
			uncovered = append(uncovered, id)
		}
	}
	observedMu.Unlock()
	if len(uncovered) > 0 {
		var wg2 sync.WaitGroup
		for _, uid := range uncovered {
			if ctx.Err() != nil {
				break
			}
			wg2.Add(1)
			sem <- struct{}{}
			go func(id string) {
				defer wg2.Done()
				defer func() { <-sem }()
				qCtx, qCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
				captured := time.Now()
				conv, qErr := r.client.GetConversation(qCtx, id)
				qCancel()
				if qErr != nil || conv == nil {
					if errors.Is(qErr, ErrConversationNotFound) {
						emitLSActivity(id, "RUN_STATE_IDLE", captured)
						r.mu.Lock()
						r.lastFullList = time.Time{}
						r.mu.Unlock()
					}
					return
				}
				emitLSActivity(id, strings.ToUpper(strings.TrimSpace(conv.State.RunState)), captured)
			}(uid)
		}
		wg2.Wait()
	}

	// #476/#478: Deterministic non-daemon background task scan (stat-cached, 0 disk IO when unchanged).
	// Rule 5: Killed workers immediately clear any previously reported tasks.
	for kwID := range killedWorkerIDs {
		r.clearActiveTasksIfPresent(sink, kwID, now)
		r.emitQuestion(sink, kwID, nil, now, false)
	}
	taskScanMu.Lock()
	scanSnapshot := make(map[string]string, len(taskScanTargets))
	for cid, title := range taskScanTargets {
		if !killedWorkerIDs[cid] {
			scanSnapshot[cid] = title
		}
	}
	taskScanMu.Unlock()
	for cid, ownerTitle := range scanSnapshot {
		r.scanAndEmitTasks(sink, brainDir, cid, ownerTitle, lsStartMs, now, replay)
	}
	for _, idle := range idleAfterScan {
		r.publishActivity(sink, idle.captured, idle.fact)
	}
}

func (r *Runtime) getLSStartTimeMs(forceRefresh bool) int64 {
	addr := r.client.lsAddr
	r.mu.Lock()
	if !forceRefresh && r.lsStartQueried && r.lsStartAddr == addr {
		val := r.lsStartTimeMs
		r.mu.Unlock()
		return val
	}
	fn := r.lsStartTimeFn
	r.mu.Unlock()

	var ts int64
	if fn != nil {
		ts = fn(addr)
	}
	r.mu.Lock()
	// #563: If LS HTTP RPC succeeded and addr is unchanged, preserve existing valid lsStartTimeMs
	// on transient Win32 0 return so silent long commands are never downgraded to 2h TTL.
	if ts == 0 && r.lsStartQueried && r.lsStartAddr == addr && r.lsStartTimeMs > 0 {
		ts = r.lsStartTimeMs
	} else {
		r.lsStartTimeMs = ts
	}
	r.lsStartQueried = true
	r.lsStartAddr = addr
	r.mu.Unlock()
	return ts
}

func isConvWithinWindow(c Conversation, brainDir string, now time.Time, window time.Duration) bool {
	if t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(c.State.UpdateTime)); err == nil {
		if now.Sub(t) <= window {
			return true
		}
	}
	if tInfo, err := os.Stat(TranscriptPath(brainDir, c.ID)); err == nil && now.Sub(tInfo.ModTime()) <= window {
		return true
	}
	swarmDir := swarmDirForConv(brainDir, c.ID)
	if sInfo, err := os.Stat(filepath.Join(swarmDir, "members.json")); err == nil && now.Sub(sInfo.ModTime()) <= window {
		return true
	}
	if bInfo, err := os.Stat(filepath.Join(swarmDir, "board.jsonl")); err == nil && now.Sub(bInfo.ModTime()) <= window {
		return true
	}
	return false
}

func (r *Runtime) isHotConv(brainDir, convID string, isRunning bool, now time.Time) bool {
	if isRunning {
		return true
	}
	r.mu.Lock()
	hot := r.hotSessions[convID]
	r.mu.Unlock()
	if hot {
		return true
	}
	if sInfo, err := os.Stat(filepath.Join(swarmDirForConv(brainDir, convID), "members.json")); err == nil && !sInfo.IsDir() {
		if now.Sub(sInfo.ModTime()) <= SwarmHotMtimeWindow {
			return true
		}
	}
	info, err := os.Stat(TranscriptPath(brainDir, convID))
	if err != nil {
		return false
	}
	return now.Sub(info.ModTime()) <= HotMtimeWindow
}

func (r *Runtime) tailConvTranscriptAndArtifacts(sink driver.FactSink, convID, sid string, now int64) {
	r.tailMu.Lock()
	defer r.tailMu.Unlock()
	tPath := TranscriptPath(r.client.BrainDir(), convID)
	r.mu.Lock()
	off, initialized := r.transcriptOffsets[convID]
	r.mu.Unlock()
	if !initialized {
		var initOff int64
		if info, err := os.Stat(tPath); err == nil {
			initOff = info.Size()
		}
		r.mu.Lock()
		r.transcriptOffsets[convID] = initOff
		r.mu.Unlock()
	} else {
		parsed, newOff := TailTranscriptFromOffset(tPath, sid, r.env.StandardSourceID, convID, off)
		if newOff != off {
			r.mu.Lock()
			r.transcriptOffsets[convID] = newOff
			r.mu.Unlock()
			for _, p := range parsed {
				for _, it := range p.Items {
					sink(model.FactItemUpsert{FactMeta: model.FactMeta{SID: sid, AgentID: AgentID, SourceID: r.env.StandardSourceID, NativeID: convID, TsMs: now}, Item: it})
				}
				if p.RetryFact != nil {
					sink(*p.RetryFact)
				}
				if p.UsageFact != nil {
					sink(*p.UsageFact)
				}
				if p.ContextFact != nil {
					sink(*p.ContextFact)
				}
			}
		}
	}

	for _, art := range DiscoverUserArtifacts(r.client.BrainDir(), convID) {
		r.mu.Lock()
		seen := r.seenArtifacts[art.ArtifactID]
		if !seen {
			r.seenArtifacts[art.ArtifactID] = true
		}
		r.mu.Unlock()
		if !seen {
			// #476 #4 + #477 #3: On initial tail seed (!initialized), only record existing disk artifacts
			// in seenArtifacts without emitting synthetic FactItemUpsert (prevents old artifacts from
			// clobbering session UpdatedAtMs on gateway restart). For newly created artifacts after init,
			// preserve the artifact's real file mtime (art.CreatedAtMs).
			if !initialized {
				continue
			}
			var artTs int64
			if art.RelativePath != "" {
				statPath := art.RelativePath
				if !filepath.IsAbs(statPath) {
					statPath = filepath.Join(r.client.BrainDir(), convID, filepath.FromSlash(statPath))
				}
				if info, err := os.Stat(statPath); err == nil {
					artTs = info.ModTime().UnixMilli()
				}
			}
			if artTs <= 0 {
				artTs = now
			}
			artCopy := art
			sink(model.FactItemUpsert{
				FactMeta: model.FactMeta{SID: sid, AgentID: AgentID, SourceID: r.env.StandardSourceID, NativeID: convID, TsMs: artTs},
				Item: model.Item{
					ItemID:      "art:" + art.ArtifactID,
					Kind:        model.ItemKindArtifact,
					Status:      model.ItemStatusCompleted,
					Text:        art.Title,
					Artifact:    &artCopy,
					StartedAtMs: artTs,
					UpdatedAtMs: artTs,
				},
			})
		}
	}
}

// Empty page-one probes between full polls carry no completeness signal.
func (r *Runtime) observeListLocked(full, complete bool, count int) bool {
	if count > 0 || (full && !complete) {
		r.emptyFullStreak = 0
	}
	if !full || !complete {
		return false
	}
	if count > 0 {
		return true
	}
	r.emptyFullStreak++
	return r.emptyFullStreak >= 2
}
