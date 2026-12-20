package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) rolloutPollLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.rolloutPollOnce()
		}
	}
}

func (r *Runtime) rolloutPollOnce() {
	if r.driver != nil && r.driver.cfg.SessionsEnabled != nil && !r.driver.cfg.SessionsEnabled() {
		return
	}
	r.mu.Lock()
	sink := r.sink
	hot := make(map[string]bool, len(r.hotSessions))
	for id := range r.activeRPCTurns {
		hot[id] = true
	}
	for id := range r.hotSessions {
		hot[id] = true
	}
	r.mu.Unlock()
	if sink == nil || r.homeDir == "" {
		return
	}
	cutoffMs := time.Now().Add(-15 * time.Minute).UnixMilli()
	metas := scanRecentRollouts(r.homeDir, 30, false, 0, hot)
	for _, m := range metas {
		if m.ThreadID == "" || m.Path == "" {
			continue
		}
		if !hot[m.ThreadID] && m.UpdatedAtMs < cutoffMs {
			continue
		}
		info, err := os.Stat(m.Path)
		if err != nil || info.IsDir() {
			continue
		}
		r.mu.Lock()
		id := m.ThreadID
		inRPC := r.activeRPCTurns[id]
		owner := r.ownersLocked(id)
		epoch, session := owner.epoch, r.threadToSession[id]
		// Sampling and callbacks run unlocked. Even an entire intervening
		// send invalidates the sample, including any remaining items or idle.
		emit := func(f model.Fact) bool {
			r.mu.Lock()
			valid := r.turnOwners[id] == owner && owner.epoch == epoch && !r.activeRPCTurns[id] && sameRolloutSession(session, r.threadToSession[id])
			if act, ok := f.(model.FactActivityObserved); valid && ok {
				if act.State == model.ActivityBusy {
					if act.NativeTurnID != "" && slices.Contains(owner.recent, act.NativeTurnID) {
						r.mu.Unlock()
						return true
					}
					// A keyed open file owner survives unrelated epoch changes.
					if owner.busyTurn != act.NativeTurnID {
						retireGeneration(&owner.superseded)
					}
					owner.busyTurn = act.NativeTurnID
					if owner.superseded == nil {
						owner.superseded = make(chan struct{})
					}
					act.Superseded = owner.superseded
					f = act
				} else if act.State == model.ActivityIdle && act.NativeTurnID != "" {
					if slices.Contains(owner.recent, act.NativeTurnID) {
						r.mu.Unlock()
						return true
					}
					owner.remember(act.NativeTurnID)
				}
			}
			r.mu.Unlock()
			if valid {
				sink(f)
			}
			return valid
		}
		off, init := r.rolloutOffsets[m.ThreadID]
		if !init {
			if len(owner.sends) > 0 {
				// Even a different known owner cannot identify this send yet.
				r.mu.Unlock()
				continue
			}
			known := owner.replayTurns()
			r.mu.Unlock()
			// Start at the first relevant RPC boundary, or just after the
			// last complete line with its still-open desktop context.
			seed, err := seedRollout(m.Path, info.Size(), known)
			if err != nil {
				continue
			}
			r.mu.Lock()
			_, exists := r.rolloutOffsets[id]
			if exists || owner.epoch != epoch || r.turnOwners[id] != owner || !sameRolloutSession(session, r.threadToSession[id]) {
				r.mu.Unlock()
				continue
			}
			off = seed.offset
			owner.replay = nil
			owner.rolloutTurn = seed.turn
			r.rolloutOffsets[id] = off
			if !seed.replay {
				r.mu.Unlock()
				if !inRPC && seed.busy && time.Since(info.ModTime()) <= 10*time.Minute {
					emit(model.FactActivityObserved{FactMeta: r.sessionMeta(id, time.Now().UnixMilli()), NativeTurnID: seed.turn, SourceQuality: model.ActivityQualityLifecycle, State: model.ActivityBusy, Reason: "桌面端运行中"})
				}
				continue
			}
		}
		if inRPC {
			// Defer the sample until RPC identities are known. Advancing
			// to EOF here would also discard interleaved desktop turns.
			r.mu.Unlock()
			continue
		}
		// The file cursor owns parsed occurrences. Keep unpublished
		// content separately so an epoch change cannot replay lifecycle.
		retry, ends := owner.pendingItems, owner.pendingBoundaries
		if !sameRolloutSession(owner.pendingSession, session) {
			ends = nil
			retry = nil
		}
		owner.pendingItems, owner.pendingBoundaries = nil, nil
		cursor := rolloutCursor{occurrences: maps.Clone(owner.occurrences), turn: owner.rolloutTurn, lifecycle: make(map[string]bool, len(owner.recent)), messages: slices.Clone(owner.messages)}
		for _, turn := range owner.recent {
			cursor.lifecycle[turn] = true
		}
		r.mu.Unlock()

		publish := func(items []model.Item) bool {
			for i, it := range items {
				if !emit(model.FactItemUpsert{Rollout: true, FactMeta: r.sessionMeta(id, time.Now().UnixMilli()), Item: it}) {
					r.mu.Lock()
					if r.turnOwners[id] == owner && sameRolloutSession(session, r.threadToSession[id]) {
						owner.pendingSession = r.threadToSession[id]
						owner.pendingItems = append(owner.pendingItems, items[i:]...)
					}
					r.mu.Unlock()
					return false
				}
			}
			return true
		}
		publishBoundaries := func(events []model.FactActivityObserved) bool {
			for i, act := range events {
				act.FactMeta = r.sessionMeta(id, act.TsMs)
				if !emit(act) {
					r.deferBoundaries(id, session, owner, events[i:])
					return false
				}
			}
			return true
		}
		if !publish(retry) {
			r.deferBoundaries(id, session, owner, ends)
			continue
		}
		if !publishBoundaries(ends) {
			continue
		}
		if info.Size() <= off {
			// #466 P1-2: If hot thread has not written to rollout for >10m, emit Idle so crashed desktop turns clear!
			if hot[m.ThreadID] && time.Since(info.ModTime()) > 10*time.Minute {
				emit(model.FactActivityObserved{
					FactMeta: r.sessionMeta(m.ThreadID, time.Now().UnixMilli()),

					SourceQuality: model.ActivityQualityLifecycle,
					State:         model.ActivityIdle,
				})
			}
			continue
		}
		sid := r.resolveSessionID(m.ThreadID)
		_, items, newOff := cursor.tail(m.Path, sid, m.ThreadID, off)
		if newOff != off {
			r.mu.Lock()
			if owner.epoch != epoch || r.rolloutOffsets[id] != off || r.turnOwners[id] != owner || !sameRolloutSession(session, r.threadToSession[id]) {
				r.mu.Unlock()
				continue
			}
			owner.rolloutTurn = cursor.turn
			owner.messages = cursor.messages
			owner.occurrences = cursor.occurrences
			r.rolloutOffsets[id] = newOff
			r.mu.Unlock()
			emit(model.FactUsageObserved{FactMeta: r.sessionMeta(m.ThreadID, time.Now().UnixMilli())})
		}
		if !publish(items) {
			r.deferBoundaries(id, session, owner, cursor.boundaries)
			continue
		}
		publishBoundaries(cursor.boundaries)
	}
}

func readDefaultModelFromConfigTOML(codexHome string) string {
	if strings.TrimSpace(codexHome) == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(codexHome, "config.toml"))
	if err != nil {
		return ""
	}
	inSection := false
	for _, line := range strings.Split(string(raw), "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.HasPrefix(l, "[") {
			inSection = true
			continue
		}
		if inSection {
			continue
		}
		if strings.HasPrefix(l, "model") {
			parts := strings.SplitN(l, "=", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[0]) == "model" {
				v := strings.TrimSpace(parts[1])
				v = strings.Trim(v, `"'`)
				if v != "" {
					return v
				}
			}
		}
	}
	return ""
}

// ReadLatestRolloutQuota scans recent rollout JSONLs for the newest token_count.rate_limits block
// as a fallback when official account/rateLimits/read is unavailable.
func ReadLatestRolloutQuota(codexHome string) []model.QuotaWindow {
	metas := scanRolloutFiles(codexHome, 5, false)
	for _, m := range metas {
		f, err := os.Open(m.Path)
		if err != nil {
			continue
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			continue
		}
		raw, err := io.ReadAll(io.NewSectionReader(f, max(0, info.Size()-(1<<20)), 1<<20))
		f.Close()
		if err != nil {
			continue
		}
		lines := strings.Split(string(raw), "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			line := strings.TrimSpace(lines[i])
			if !strings.Contains(line, `"rate_limits"`) {
				continue
			}
			var ev struct {
				Timestamp string `json:"timestamp"`
				Payload   struct {
					RateLimits *rateLimitPayload `json:"rate_limits"`
				} `json:"payload"`
			}
			if json.Unmarshal([]byte(line), &ev) == nil && ev.Payload.RateLimits != nil {
				var asOf int64
				if ts, err := time.Parse(time.RFC3339Nano, ev.Timestamp); err == nil {
					asOf = ts.UnixMilli()
				}
				if asOf <= 0 {
					continue
				}
				wins := convertRateLimitPayload(ev.Payload.RateLimits, asOf)
				for i := range wins {
					wins[i].Stale = true
				}
				if len(wins) > 0 {
					return wins
				}
			}
		}
	}
	return nil
}

type rateLimitWindowRaw struct {
	UsedPercent      *float64 `json:"usedPercent"`
	UsedPercentSnake *float64 `json:"used_percent"`
	WindowMinutes    int64    `json:"windowDurationMins"`
	WindowMinutesSnk int64    `json:"window_minutes"`
	ResetsAt         int64    `json:"resetsAt"`
	ResetsAtSnake    int64    `json:"resets_at"`
}

func (w *rateLimitWindowRaw) used() float64 {
	if w.UsedPercent != nil {
		return *w.UsedPercent
	}
	return *w.UsedPercentSnake
}

func (w *rateLimitWindowRaw) mins() int64 {
	if w.WindowMinutes > 0 {
		return w.WindowMinutes
	}
	return w.WindowMinutesSnk
}

func (w *rateLimitWindowRaw) resetsMs() int64 {
	r := w.ResetsAt
	if r == 0 {
		r = w.ResetsAtSnake
	}
	if r > 0 && r < 1e12 {
		return r * 1000
	}
	return r
}

type rateLimitPayload struct {
	Primary   *rateLimitWindowRaw `json:"primary"`
	Secondary *rateLimitWindowRaw `json:"secondary"`
}

func convertRateLimitPayload(p *rateLimitPayload, asOfMs int64) []model.QuotaWindow {
	if p == nil {
		return nil
	}
	if asOfMs == 0 {
		asOfMs = time.Now().UnixMilli()
	}
	var out []model.QuotaWindow
	addWin := func(defaultID, defaultLabel string, w *rateLimitWindowRaw) {
		if w == nil || w.UsedPercent == nil && w.UsedPercentSnake == nil {
			return
		}
		used := w.used()
		if used < 0 || used > 100 {
			return
		}
		rem := 100 - used
		id := defaultID
		label := defaultLabel
		if mins := w.mins(); mins > 0 {
			switch {
			case mins%1440 == 0:
				id = fmt.Sprintf("%dd", mins/1440)
			case mins%60 == 0:
				id = fmt.Sprintf("%dh", mins/60)
			default:
				id = fmt.Sprintf("%dm", mins)
			}
			label = id
		}
		out = append(out, model.QuotaWindow{
			WindowID:         id,
			Label:            label,
			Source:           model.QuotaSourceOfficialQuota,
			HasOfficialQuota: true,
			UsedPercent:      used,
			RemainingPercent: rem,
			ResetAtMs:        w.resetsMs(),
			AsOfMs:           asOfMs,
		})
	}
	addWin("primary", "Primary", p.Primary)
	addWin("secondary", "Secondary", p.Secondary)
	return out
}

// TailRolloutFromOffset reads ONLY complete '\n'-terminated lines appended after offset
// from a Codex rollout-*.jsonl file (#459 M5). Incomplete trailing lines preserve offset
// for the next poll. Parses verified real event_msg (task_started/task_complete/turn_aborted)
// and response_item (message) entries.
func TailRolloutFromOffset(path, sid, threadID string, offset int64) (activity *model.FactActivityObserved, items []model.Item, newOffset int64) {
	return (&rolloutCursor{}).tail(path, sid, threadID, offset)
}

// An unfinished boundary survives a poll ending halfway through a turn.
type rolloutCursor struct {
	boundaries  []model.FactActivityObserved
	occurrences messageOccurrences
	turn        string
	represented map[string]bool // Fully represented turns.
	lifecycle   map[string]bool // RPC lifecycle only.
	messages    []rpcMessage
}

func (cursor *rolloutCursor) tail(path, sid, threadID string, offset int64) (activity *model.FactActivityObserved, items []model.Item, newOffset int64) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, offset
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() <= offset {
		return nil, nil, offset
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, nil, offset
	}
	reader := bufio.NewReaderSize(f, 64*1024)
	curOff := offset
	nowMs := time.Now().UnixMilli()

	for {
		rawLine, rErr := reader.ReadBytes('\n')
		// Only consume complete '\n'-terminated lines; leave partial tail for next poll!
		if len(rawLine) == 0 || rawLine[len(rawLine)-1] != '\n' {
			break
		}
		curOff += int64(len(rawLine))
		trimmed := strings.TrimSpace(string(rawLine))
		if trimmed == "" || trimmed[0] != '{' {
			if rErr != nil {
				break
			}
			continue
		}

		var ev struct {
			Timestamp string          `json:"timestamp"`
			Ordinal   int64           `json:"ordinal"`
			Type      string          `json:"type"`
			Payload   json.RawMessage `json:"payload"`
		}
		if json.Unmarshal([]byte(trimmed), &ev) != nil {
			if rErr != nil {
				break
			}
			continue
		}
		tsMs := nowMs
		if t, err := time.Parse(time.RFC3339Nano, ev.Timestamp); err == nil {
			tsMs = t.UnixMilli()
		}

		switch ev.Type {
		case "event_msg":
			var p struct {
				Turn string `json:"turn_id"`
				Type string `json:"type"`
			}
			if json.Unmarshal(ev.Payload, &p) == nil {
				switch p.Type {
				case "task_started":
					cursor.turn = p.Turn
					if cursor.represented[p.Turn] || cursor.lifecycle[p.Turn] {
						continue
					}
					activity = &model.FactActivityObserved{
						FactMeta: model.FactMeta{SID: sid, TsMs: tsMs,
							AgentID: AgentID},

						NativeTurnID:  p.Turn,
						SourceQuality: model.ActivityQualityLifecycle,
						State:         model.ActivityBusy,
						Reason:        "桌面端运行中",
					}
					cursor.boundaries = append(cursor.boundaries, *activity)
				case "task_complete", "turn_aborted":
					turn := p.Turn
					if turn == "" {
						turn = cursor.turn
					}
					for key := range cursor.occurrences {
						if key.turn == turn {
							delete(cursor.occurrences, key)
						}
					}
					if turn == cursor.turn {
						cursor.turn = ""
					}
					if cursor.represented[turn] || cursor.lifecycle[turn] {
						continue
					}
					activity = &model.FactActivityObserved{
						FactMeta: model.FactMeta{SID: sid, TsMs: tsMs,
							AgentID: AgentID},

						NativeTurnID:  turn,
						SourceQuality: model.ActivityQualityLifecycle,
						State:         model.ActivityIdle,
					}
					cursor.boundaries = append(cursor.boundaries, *activity)
				}
			}
		case "response_item":
			var p struct {
				Turn    string `json:"turn_id"`
				Type    string `json:"type"`
				ID      string `json:"id"`
				Role    string `json:"role"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}
			if json.Unmarshal(ev.Payload, &p) == nil && p.Type == "message" && (p.Role == "user" || p.Role == "assistant") {
				turn := p.Turn
				if turn == "" {
					turn = cursor.turn
				}
				if cursor.represented[turn] {
					continue
				}
				var parts []string
				for _, c := range p.Content {
					if c.Type != "input_text" && c.Type != "output_text" && c.Type != "text" {
						continue
					}
					txt := strings.TrimSpace(c.Text)
					if txt == "" || isCodexSystemInjectedBlock(txt) {
						continue
					}
					parts = append(parts, txt)
				}
				fullText := strings.TrimSpace(strings.Join(parts, "\n"))
				if fullText != "" {
					itemID := strings.TrimSpace(p.ID)
					if itemID == "" {
						if ev.Ordinal > 0 {
							itemID = fmt.Sprintf("rollout:%s:%d", threadID, ev.Ordinal)
						} else {
							itemID = fmt.Sprintf("rollout:%s:%d", threadID, curOff)
						}
					}
					kind := model.ItemKindMarkdown
					if p.Role == "user" {
						kind = model.ItemKindUserMessage
					}
					occurrence := cursor.occurrences.next(turn, kind, fullText)
					if cursor.consume(turn, strings.TrimSpace(p.ID), kind, fullText) {
						continue
					}
					items = append(items, model.Item{
						ItemID:            itemID,
						MessageOccurrence: occurrence,
						FallbackID:        strings.TrimSpace(p.ID) == "",
						TurnID:            turn,
						Kind:              kind,
						Status:            model.ItemStatusCompleted,
						Text:              fullText,
						StartedAtMs:       tsMs,
						UpdatedAtMs:       tsMs,
					})
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	return activity, items, curOff
}

func isCodexSystemInjectedBlock(s string) bool {
	return strings.HasPrefix(s, "<environment_context>") ||
		strings.HasPrefix(s, "<permissions instructions>") ||
		strings.HasPrefix(s, "<tools>") ||
		strings.HasPrefix(s, "<INSTRUCTIONS>") ||
		strings.HasPrefix(s, "# AGENTS.md")
}

// ScanRolloutTailActivity scans up to the last 256 KiB of a Codex rollout file to derive the
// current level-triggered activity state (#466 P1-2). If the last task event is task_started
// and the file was modified within 10 minutes, returns ActivityBusy; otherwise ActivityIdle.
func ScanRolloutTailActivity(path string, now time.Time) model.ActivityState {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return model.ActivityIdle
	}
	if now.Sub(info.ModTime()) > 10*time.Minute {
		return model.ActivityIdle
	}
	seed, err := seedRollout(path, info.Size(), nil)
	if err == nil && seed.busy {
		return model.ActivityBusy
	}
	return model.ActivityIdle
}

type rolloutSeed struct {
	offset       int64
	turn         string
	busy, replay bool
}

func seedRollout(path string, size int64, known map[string]bool) (rolloutSeed, error) {
	var seed rolloutSeed
	f, err := os.Open(path)
	if err != nil {
		return seed, err
	}
	defer f.Close()
	// Cold discovery only needs recent desktop activity. During RPC the
	// start may precede a large response, so find the actual boundary.
	if len(known) == 0 {
		seed.offset = max(0, size-256*1024)
	}
	if _, err = f.Seek(seed.offset, io.SeekStart); err != nil {
		return seed, err
	}
	r := bufio.NewReader(io.LimitReader(f, size-seed.offset))
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF {
			return seed, nil
		}
		if err != nil {
			return seed, err
		}
		var ev struct {
			Type    string
			Payload struct {
				Type string
				Turn string `json:"turn_id"`
			}
		}
		if json.Unmarshal(line, &ev) == nil && ev.Type == "event_msg" {
			switch ev.Payload.Type {
			case "task_started":
				if known[ev.Payload.Turn] {
					seed.replay = true
					return seed, nil
				}
				seed.turn, seed.busy = ev.Payload.Turn, true
			case "task_complete", "turn_aborted":
				if ev.Payload.Turn == "" || ev.Payload.Turn == seed.turn {
					seed.turn, seed.busy = "", false
				}
			}
		}
		seed.offset += int64(len(line))
	}
}

// When a send has no native ID yet, only the complete-line boundary
// before sending can distinguish prior history from its potential reply.
func (r *Runtime) captureSendBoundary(id string, token *sendToken) {
	r.mu.Lock()
	known := r.ownersLocked(id).replayTurns()
	r.mu.Unlock()
	var boundary rolloutSeed
	for _, m := range scanRecentRollouts(r.homeDir, 30, false, 0, map[string]bool{id: true}) {
		if m.ThreadID != id {
			continue
		}
		if info, err := os.Stat(m.Path); err == nil {
			boundary, _ = seedRollout(m.Path, info.Size(), known)
		}
		break
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	// Install before writing. Either the waiting Call or disconnect can
	// retire the token first. Neither may advance this cursor to EOF.
	owner := r.turnOwners[id]
	if owner == nil || !owner.sends[token] {
		return
	}
	if _, exists := r.rolloutOffsets[id]; exists {
		return
	}
	if r.rolloutOffsets == nil {
		r.rolloutOffsets = make(map[string]int64)
	}
	r.rolloutOffsets[id], owner.rolloutTurn = boundary.offset, boundary.turn
}
