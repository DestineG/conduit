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
	restart     bool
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
			if scan.token != "" {
				// Retain progress on round budget exhaustion only. A failed
				// continuation with a fresh budget must restart discovery.
				if page == 0 || ctx.Err() == nil {
					*scan = conversationScan{restart: true}
				}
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
			*scan = conversationScan{restart: true}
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
			captured := time.Now()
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
			r.publishActivity(sink, captured, model.FactActivityObserved{FactMeta: model.FactMeta{SID: sid, NativeID: id, AgentID: AgentID, SourceID: r.env.StandardSourceID}, SourceQuality: model.ActivityQualitySnapshot, State: state})
		}()
	}
	wg.Wait()
}

// time.Now includes a monotonic clock reading. Hold the per-session lock
// through publication so a newer hot result cannot overtake a checked fact.
type activityOrder struct {
	mu     sync.Mutex
	latest time.Time
}

func (r *Runtime) activityOrder(sid string) *activityOrder {
	entry, _ := r.observations.LoadOrStore(sid, &activityOrder{})
	return entry.(*activityOrder)
}

func (r *Runtime) markDispatch(id string) {
	order := r.activityOrder(CanonicalSessionID(id))
	order.mu.Lock()
	order.latest = time.Now()
	order.mu.Unlock()
}

func (r *Runtime) publishActivity(sink func(model.Fact), captured time.Time, f model.FactActivityObserved) {
	order := r.activityOrder(f.SID)
	order.mu.Lock()
	defer order.mu.Unlock()
	if !captured.After(order.latest) {
		return
	}
	order.latest = captured
	f.TsMs = captured.UnixMilli()
	sink(f)
}
