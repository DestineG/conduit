package antigravity

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// Keep only IDs across rounds. Replaying older run states could undo a
// newer hot observation. Reconcile absence only after reaching the end.
type conversationScan struct {
	token       string
	tokens, ids map[string]bool
	top         []string
	started     int64
}

func (c *SidecarClient) listRound(ctx context.Context, scan *conversationScan, pages int) ([]Conversation, bool, bool, error) {
	if scan.token == "" {
		*scan = conversationScan{tokens: map[string]bool{}, ids: map[string]bool{}, started: time.Now().UnixMilli()}
	}
	var rows []Conversation
	for page := 0; page < pages; page++ {
		pageCtx, stop := context.WithTimeout(ctx, 2*time.Second)
		convs, next, err := c.ListConversationsPage(pageCtx, 100, scan.token, true)
		stop()
		if err != nil {
			if page > 0 {
				return rows, false, true, nil
			}
			return nil, false, false, err
		}
		for _, cv := range convs {
			if cv.ID == "" || scan.ids[cv.ID] {
				continue
			}
			scan.ids[cv.ID] = true
			rows = append(rows, cv)
			if parent := strings.TrimSpace(cv.Metadata.ParentConversationID); parent == "" || strings.EqualFold(parent, "swarm") {
				scan.top = append(scan.top, cv.ID)
			}
		}
		scan.token = next
		if next == "" {
			return rows, true, true, nil
		}
		if scan.tokens[next] {
			scan.token = ""
			return rows, false, true, nil
		}
		scan.tokens[next] = true
	}
	return rows, false, true, nil
}

// A ticker or hook arriving during discovery can still observe foreground
// sessions. This path never waits for the listing lock or paginates.
func (r *Runtime) pollHot(ctx context.Context) {
	if !r.client.HasLS() || !r.hotMu.TryLock() {
		return
	}
	defer r.hotMu.Unlock()
	r.mu.Lock()
	sink, epoch := r.sink, r.lsStartTimeMs
	var ids []string
	for id := range r.hotSessions {
		ids = append(ids, id)
	}
	r.mu.Unlock()
	if sink == nil {
		return
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			child, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			defer cancel()
			conv, err := r.client.GetConversation(child, id)
			now := time.Now().UnixMilli()
			sid := CanonicalSessionID(id)
			r.tailConvTranscriptAndArtifacts(sink, id, sid, now)
			if err != nil || conv == nil {
				return
			}
			state := model.ActivityIdle
			switch strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(conv.State.RunState)), "RUN_STATE_") {
			case "RUNNING":
				state = model.ActivityBusy
			case "IDLE", "COMPLETED", "CANCELLED", "FAILED":
				r.scanAndEmitTasks(sink, r.client.BrainDir(), id, conv.Annotations.Title, epoch, now, false)
			default:
				return
			}
			sink(model.FactActivityObserved{FactMeta: model.FactMeta{SID: sid, TsMs: now}, AgentID: AgentID, AccountID: r.env.AccountID, SourceQuality: model.ActivityQualitySnapshot, State: state})
		}()
	}
	wg.Wait()
}
