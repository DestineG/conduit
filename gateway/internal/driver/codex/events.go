package codex

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) emitFact(f model.Fact) {
	r.mu.Lock()
	sink := r.sink
	r.mu.Unlock()
	if sink != nil {
		sink(f)
	}
}

func (r *Runtime) resolveSessionID(threadID string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sid, ok := r.threadToSession[threadID]; ok && sid != "" {
		return sid
	}
	return CanonicalSessionIDForAccount(r.env.AccountID, threadID)
}

func (r *Runtime) sessionMeta(id string, ts int64) model.FactMeta {
	return model.FactMeta{SID: r.resolveSessionID(id), TsMs: ts, OwnerAgentID: AgentID, OwnerAccountID: r.env.AccountID, OwnerNativeID: id}
}

func (r *Runtime) seenActive(id string) {
	r.mu.Lock()
	delete(r.notFoundStreaks, id)
	r.evidenceEpoch++
	r.mu.Unlock()
}

func (r *Runtime) handleNotification(method string, params json.RawMessage) {
	now := time.Now().UnixMilli()
	switch method {
	case "thread/started":
		var p struct{ Thread codexWireThread }
		if json.Unmarshal(params, &p) == nil && p.Thread.ID != "" && !p.Thread.Ephemeral {
			r.seenActive(p.Thread.ID)
			f := r.threadToFact(p.Thread, now)
			f.AllowRevive = false
			r.emitFact(f)
		}
	case "thread/name/updated", "thread/archived", "thread/unarchived", "thread/deleted":
		var p struct{ ThreadID, ThreadName, Name string }
		if json.Unmarshal(params, &p) != nil || p.ThreadID == "" {
			return
		}
		meta := r.sessionMeta(p.ThreadID, now)
		if method == "thread/deleted" {
			r.emitFact(model.FactSessionDeleted{FactMeta: meta})
			return
		}
		f := model.FactSessionDiscovered{FactMeta: meta, AgentID: AgentID, AccountID: r.env.AccountID, NativeID: p.ThreadID, PartialUpdate: true}
		if method == "thread/name/updated" {
			f.Title = firstNonEmpty(p.ThreadName, p.Name)
			if f.Title == "" {
				return
			}
			f.TitleAuthoritative = true
		} else {
			archived := method == "thread/archived"
			f.ArchivedOverride = &archived
			r.seenActive(p.ThreadID)
		}
		r.emitFact(f)
		if method == "thread/unarchived" {
			r.triggerSync(false)
		}
	case "account/updated":
		r.accountChanged()
	case "turn/started":
		var p struct {
			ThreadID string `json:"threadId"`
			Turn     struct {
				ID string `json:"id"`
			} `json:"turn"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.mu.Lock()
			r.activeRPCTurns[p.ThreadID] = true
			r.mu.Unlock()
			r.emitFact(model.FactTurnStarted{
				FactMeta:     r.sessionMeta(p.ThreadID, now),
				TurnID:       p.Turn.ID,
				NativeTurnID: p.Turn.ID,
				AccountID:    r.env.AccountID,
			})
		}
	case "turn/completed":
		var p struct {
			ThreadID string `json:"threadId"`
			Turn     struct {
				ID     string `json:"id"`
				Status string `json:"status"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"turn"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.mu.Lock()
			delete(r.activeRPCTurns, p.ThreadID)
			var expired []*pendingApproval
			for id, ap := range r.pendingApprovals {
				if ap.fact.OwnerNativeID == p.ThreadID && (ap.fact.Approval.TurnID == "" || ap.fact.Approval.TurnID == p.Turn.ID) && !ap.inFlight {
					delete(r.pendingApprovals, id)
					expired = append(expired, ap)
				}
			}
			for key, in := range r.pendingInputs {
				if key.thread == p.ThreadID && (in.input.TurnID == "" || in.input.TurnID == p.Turn.ID) && !in.inFlight {
					delete(r.pendingInputs, key)
				}
			}
			r.mu.Unlock()
			for _, ap := range expired {
				r.emitExpiredApproval(ap)
			}
			outcome := "completed"
			errMsg := ""
			errClass := ""
			if strings.EqualFold(p.Turn.Status, "interrupted") || strings.EqualFold(p.Turn.Status, "cancelled") {
				outcome = "cancelled"
			} else if strings.EqualFold(p.Turn.Status, "failed") || p.Turn.Error != nil {
				outcome = "failed"
				if p.Turn.Error != nil {
					errMsg = p.Turn.Error.Message
				}
				errClass = classifyErrorMessage(errMsg)
				if errClass == "quota" {
					outcome = "quota_exhausted"
				} else if errClass == "auth" {
					outcome = "auth_required"
				}
			}
			r.emitFact(model.FactTurnCompleted{
				FactMeta:     r.sessionMeta(p.ThreadID, now),
				TurnID:       p.Turn.ID,
				NativeTurnID: p.Turn.ID,
				Outcome:      outcome,
				ErrorClass:   errClass,
				ErrorMessage: errMsg,
			})
		}
	case "item/agentMessage/delta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:  r.sessionMeta(p.ThreadID, now),
				TurnID:    p.TurnID,
				ItemID:    p.ItemID,
				Kind:      model.ItemKindMarkdown,
				TextDelta: p.Delta,
			})
		}
	case "item/reasoning/summaryTextDelta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:  r.sessionMeta(p.ThreadID, now),
				TurnID:    p.TurnID,
				ItemID:    p.ItemID,
				Kind:      model.ItemKindThinking,
				TextDelta: p.Delta,
			})
		}
	case "item/commandExecution/outputDelta":
		var p struct {
			ThreadID string `json:"threadId"`
			TurnID   string `json:"turnId"`
			ItemID   string `json:"itemId"`
			Delta    string `json:"delta"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {
			r.emitFact(model.FactItemDelta{
				FactMeta:      r.sessionMeta(p.ThreadID, now),
				TurnID:        p.TurnID,
				ItemID:        p.ItemID,
				Kind:          model.ItemKindTerminalOutput,
				TerminalChunk: p.Delta,
			})
		}
	case "item/started":
		var p struct {
			ThreadID string        `json:"threadId"`
			TurnID   string        `json:"turnId"`
			Item     codexWireItem `json:"item"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" && p.Item.ID != "" {
			for _, it := range convertCodexWireItem(p.TurnID, p.Item, model.ItemStatusInProgress, now) {
				r.emitFact(model.FactItemUpsert{FactMeta: r.sessionMeta(p.ThreadID, now), Item: it})
			}
		}
	case "item/completed":
		var p struct {
			ThreadID string        `json:"threadId"`
			TurnID   string        `json:"turnId"`
			Item     codexWireItem `json:"item"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" && p.Item.ID != "" {
			for _, it := range convertCodexWireItem(p.TurnID, p.Item, model.ItemStatusCompleted, now) {
				r.emitFact(model.FactItemUpsert{FactMeta: r.sessionMeta(p.ThreadID, now), Item: it})
			}
		}
	case "thread/tokenUsage/updated":
		var p struct {
			ThreadID   string `json:"threadId"`
			TurnID     string `json:"turnId"`
			TokenUsage struct {
				ModelContextWindow int64 `json:"modelContextWindow"`
				Total              struct {
					TotalTokens           int64 `json:"totalTokens"`
					InputTokens           int64 `json:"inputTokens"`
					CachedInputTokens     int64 `json:"cachedInputTokens"`
					OutputTokens          int64 `json:"outputTokens"`
					ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
				} `json:"total"`
				Last struct {
					TotalTokens           int64 `json:"totalTokens"`
					InputTokens           int64 `json:"inputTokens"`
					CachedInputTokens     int64 `json:"cachedInputTokens"`
					OutputTokens          int64 `json:"outputTokens"`
					ReasoningOutputTokens int64 `json:"reasoningOutputTokens"`
				} `json:"last"`
			} `json:"tokenUsage"`
		}
		if json.Unmarshal(params, &p) == nil && p.ThreadID != "" {

			win := p.TokenUsage.ModelContextWindow
			if win <= 0 {
				win = 200_000
			}
			last := p.TokenUsage.Last
			used := last.TotalTokens
			if used <= 0 {
				used = last.InputTokens + last.CachedInputTokens + last.OutputTokens
			}
			pct := float64(used) * 100 / float64(win)
			if pct > 100 {
				pct = 100
			}
			r.emitFact(model.FactContextUsageUpdated{
				FactMeta: r.sessionMeta(p.ThreadID, now),
				Usage: model.ContextUsage{
					ContextWindowTokens:         win,
					IsWindowEstimated:           p.TokenUsage.ModelContextWindow <= 0,
					UsedTokens:                  used,
					RemainingTokens:             max(int64(0), win-used),
					UsedPercent:                 pct,
					RemainingPercent:            100 - pct,
					InputTokens:                 last.InputTokens,
					CacheReadTokens:             last.CachedInputTokens,
					OutputTokens:                last.OutputTokens,
					ReasoningTokens:             last.ReasoningOutputTokens,
					ReasoningTokensAvailable:    last.ReasoningOutputTokens > 0,
					SessionTotalInputTokens:     p.TokenUsage.Total.InputTokens,
					SessionTotalCacheReadTokens: p.TokenUsage.Total.CachedInputTokens,
					SessionTotalOutputTokens:    p.TokenUsage.Total.OutputTokens,
				},
			})
			if last.InputTokens > 0 || last.OutputTokens > 0 || last.CachedInputTokens > 0 {
				r.mu.Lock()
				mdl := r.threadModels[p.ThreadID]
				r.mu.Unlock()
				if mdl == "" {
					mdl = readDefaultModelFromConfigTOML(r.homeDir)
				}
				r.emitFact(model.FactUsageObserved{
					FactMeta:        r.sessionMeta(p.ThreadID, now),
					AgentID:         AgentID,
					AccountID:       r.env.AccountID,
					TurnID:          p.TurnID,
					ModelID:         mdl,
					ModelLabel:      mdl,
					ModelGroup:      "codex",
					InputTokens:     last.InputTokens,
					CacheReadTokens: last.CachedInputTokens,
					OutputTokens:    last.OutputTokens,
					ReasoningTokens: last.ReasoningOutputTokens,
					Calls:           1,
				})
			}
		}
	case "account/login/completed":
		var p struct {
			LoginID string `json:"loginId"`
			Success bool   `json:"success"`
			Error   string `json:"error"`
		}
		if json.Unmarshal(params, &p) == nil {
			r.mu.Lock()
			r.evidenceEpoch++
			sess := r.loginSessions[p.LoginID]
			delete(r.loginSessions, p.LoginID)
			r.mu.Unlock()
			if sess != nil {
				ch := sess.Challenge()
				if p.Success {
					ch.Status = model.AccountLoginStatusCompleted
					ch.Message = "登录成功"
				} else {
					ch.Status = model.AccountLoginStatusFailed
					ch.Message = p.Error
				}
				sess.emit(ch)
			}
			if p.Success {
				r.accountChanged()
				r.emitFact(model.FactAccountStatusChanged{
					FactMeta:  model.FactMeta{TsMs: now},
					AgentID:   AgentID,
					AccountID: r.env.AccountID,
					State:     model.AccountStateReady,
				})
			}
		}
	case "account/rateLimits/updated":
		var p struct {
			RateLimits *rateLimitPayload `json:"rateLimits"`
		}
		if json.Unmarshal(params, &p) == nil && p.RateLimits != nil {
			wins := convertRateLimitPayload(p.RateLimits, now)
			if len(wins) > 0 {
				r.emitFact(model.FactQuotaUpdated{
					FactMeta:  model.FactMeta{TsMs: now},
					AgentID:   AgentID,
					AccountID: r.env.AccountID,
					Windows:   wins,
					AsOfMs:    now,
				})
			}
		}
	}
}
