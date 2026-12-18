package kernel

import (
	"context"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

type quotaRefresh struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	last   map[string]time.Time
}

func (k *Kernel) quotaLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		accounts, _ := k.st.ListAccounts("")
		for _, a := range accounts {
			if !a.Disabled {
				k.scheduleQuota(a.AccountID, false)
			}
		}
		select {
		case <-k.stopCh:
			return
		case <-ticker.C:
		}
	}
}

func (k *Kernel) scheduleQuota(id string, postTurn bool) {
	if id == "" {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return
	}
	if postTurn {
		now := k.clk.NowMs()
		if last, ok := k.quota.last[id]; ok && now-last.UnixMilli() < time.Minute.Milliseconds() {
			return
		}
		k.quota.last[id] = time.UnixMilli(now)
	}
	k.quota.wg.Add(1)
	go func() {
		defer k.quota.wg.Done()
		ctx, cancel := context.WithTimeout(k.quota.ctx, 30*time.Second)
		defer cancel()
		_, _ = k.accounts.RefreshQuota(ctx, id)
	}()
}

// OnAccountQuotaRecovered releases only quota blocks confirmed by a live read.
func (k *Kernel) OnAccountQuotaRecovered(agentID, accountID string) {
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
		quotaBlocked := s.AccountBlockKind == "quota" || (s.AccountBlockKind == "" && s.AttentionFlags&model.AttentionAuthRequired == 0)
		if !k.currentActorLocked(a) || s.Record.AgentID != agentID || s.Record.AccountID != accountID || !s.AccountBlocked || !quotaBlocked {
			a.mu.Unlock()
			continue
		}
		s.AccountBlocked = false
		s.AccountBlockKind = ""
		if s.AttentionSummary == s.AccountBlockReason {
			s.AttentionSummary = ""
		}
		s.AccountBlockReason = ""
		s.AttentionFlags &^= model.AttentionQuota
		s.AccountSwitchSugg = nil
		if s.Queue.Paused && s.QueuePausedBySystem && s.AttentionFlags&model.AttentionNeedsConfirm == 0 {
			s.Queue.Paused = false
			s.setQueuePauseSource(false, false)
			s.Queue.PausedReason = ""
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
