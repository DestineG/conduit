package kernel

import (
	"context"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/quota"
)

type quotaRefresh struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func (k *Kernel) quotaLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		for _, d := range k.agents.ListDrivers() {
			k.scheduleQuota(d.ID(), false)
		}
		select {
		case <-k.stopCh:
			return
		case <-ticker.C:
		}
	}
}

func (k *Kernel) scheduleQuota(id string, post bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.closed {
		k.quota.wg.Go(func() { k.quotas.Refresh(k.baseCtx, id, post) })
	}
}

func (k *Kernel) recoverQuota(agentID string, q *model.AgentQuota) {
	sourceID := k.agents.Standard(agentID)
	currentEvidence := k.quotas.EvidenceReader(agentID)
	k.mu.RLock()
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.RUnlock()
	now := k.clk.NowMs()
	for _, a := range actors {
		a.mu.Lock()
		s := a.state
		quotaBlocked := s.Queue.QuotaBlocked || s.RuntimeBlockKind == "quota" || (s.RuntimeBlockKind == "" && s.AttentionFlags&model.AttentionAuthRequired == 0)
		if !k.currentActorLocked(a) || s.Record.AgentID != agentID || s.Record.SourceID != sourceID || !s.RuntimeBlocked || (!quotaBlocked && s.RuntimeBlockKind != "auth") {
			a.mu.Unlock()
			continue
		}
		id := s.BlockedModel
		if !quotaBlocked && id == "" && s.Record.ActiveConfig.Model != nil {
			id = s.Record.ActiveConfig.Model.ModelID
		}
		// Evidence revisions order delivery, not capture. A millisecond tie
		// cannot prove freshness. Pushes have no separate refresh start.
		block := s.Queue.BlockedAtMs
		if q == nil || q.Desktop.Retired() || q.Transport.Retired() || !quota.Recovery(q, sourceID, id, time.Now().UnixMilli()) || !k.quotas.CurrentSelection(agentID, q.SelectionRev) ||
			block > 0 && (q.ObservedMs <= block || q.StartedAtMs != 0 && q.StartedAtMs <= block) ||
			q.EvidenceRev <= s.BlockedAtEvidenceRev || q.EvidenceRev != currentEvidence() {
			a.mu.Unlock()
			continue
		}
		s.AttentionFlags &^= model.AttentionAuthRequired
		s.RuntimeBlocked = false
		s.RuntimeBlockKind = ""
		s.BlockedModel = ""
		s.BlockedAtEvidenceRev = 0
		if s.AttentionSummary == s.RuntimeBlockReason {
			s.AttentionSummary = ""
		}
		s.RuntimeBlockReason = ""
		s.AttentionFlags &^= model.AttentionQuota
		dirty := s.Queue.QuotaBlocked || s.Queue.BlockedModel != "" || s.Queue.PausedForQuota
		s.Queue.QuotaBlocked = false
		s.Queue.BlockedAtMs = 0
		s.Queue.BlockedModel = ""
		if quotaBlocked && !s.Queue.NeedsReview && s.Queue.Paused && s.QueuePausedBySystem && s.Queue.PausedForQuota && s.AttentionFlags&model.AttentionNeedsConfirm == 0 {
			s.Queue.Paused = false
			s.setQueuePauseSource(false, false)
			s.Queue.PausedReason = ""
			dirty = true
		}
		s.Queue.PausedForQuota = false
		if dirty {
			s.Queue.Version++
			_ = k.st.SaveQueueState(s.Queue)
		}
		updatePhase(s, now, &ReduceResult{})
		detail := a.DetailLocked()
		detail.HeadSeq++
		q := s.Queue
		q.Items = append([]model.QueueItem(nil), q.Items...)
		a.appendEventsLocked([]model.SessionEvent{{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Detail: &detail, Queue: &q}}})
		a.ensureDequeueScheduledLocked(now)
		row, canSend := BuildSessionRow(s), s.Record.Capabilities.SendMessage
		k.proj.UpsertSessionRow(row, canSend, true)
		a.mu.Unlock()
	}
}

// A desktop generation change invalidates the identity under which queued
// work was admitted. A later healthy quota sample cannot waive this review.
func (k *Kernel) reviewDesktopQueues(agent string, now int64) {
	source := k.agents.Standard(agent)
	if source == "" {
		return
	}
	k.mu.RLock()
	actors := make([]*SessionActor, 0, len(k.actors))
	for _, a := range k.actors {
		actors = append(actors, a)
	}
	k.mu.RUnlock()
	for _, a := range actors {
		a.mu.Lock()
		s := a.state
		unsent := s.Foreground.Kind == FGDispatching && !s.Foreground.SendStarted
		if k.currentActorLocked(a) && s.Record.SourceID == source && (len(s.Queue.Items) > 0 || unsent) {
			a.desktopGeneration++
			if !s.Queue.Paused || s.QueuePausedBySystem {
				s.Queue.PausedReason = "桌面登录状态已变化，请确认后继续"
			}
			s.Queue.Paused = true
			s.Queue.NeedsReview = true
			s.setQueuePauseSource(false, false)
			// Revoke immediately so a crash or starting deadline during
			// acquisition cannot turn an unsent item into NEEDS_CONFIRM.
			if unsent {
				sid := s.Record.SessionID
				changed := k.releaseUnsentDispatchLocked(a, true)
				a.mu.Unlock()
				if changed {
					k.propagateChildBusy(sid)
				}
				continue
			}
			if !clearFlushOnIdle(&s.Queue, now) {
				s.Queue.Version++
			}
			_ = k.st.SaveQueueState(s.Queue)
			q := s.Queue
			q.Items = append([]model.QueueItem(nil), q.Items...)
			a.appendEventsLocked([]model.SessionEvent{{TsMs: now, Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Queue: &q}}})
			k.proj.UpsertSessionRow(BuildSessionRow(s), s.Record.Capabilities.SendMessage, true)
		}
		a.mu.Unlock()
	}
}
