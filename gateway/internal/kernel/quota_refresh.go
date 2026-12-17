package kernel

import (
	"context"
	"sync"
	"time"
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
