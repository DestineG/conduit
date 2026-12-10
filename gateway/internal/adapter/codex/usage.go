package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

const codexLocalTelemetryNote = "本机统计（当前 Provider 未提供官方配额接口）"

type codexTokenRecord struct {
	tsMs               int64
	model              string
	inputTokens        int64
	cachedInputTokens  int64
	outputTokens       int64
	reasoningTokens    int64
	contextWindow      int64
	totalInputTokens   int64
	totalCachedTokens  int64
	totalOutputTokens  int64
}

type cachedRolloutUsage struct {
	modTime          int64
	size             int64
	records          []codexTokenRecord
	latestRateLimits *OfficialRateLimits
}

type RolloutUsageCache struct {
	mu    sync.Mutex
	files map[string]cachedRolloutUsage
}

func NewRolloutUsageCache() *RolloutUsageCache {
	return &RolloutUsageCache{
		files: make(map[string]cachedRolloutUsage),
	}
}

func (c *RolloutUsageCache) readRolloutFile(path string) []codexTokenRecord {
	recs, _ := c.readRolloutFileFull(path)
	return recs
}

func (c *RolloutUsageCache) readRolloutFileFull(path string) ([]codexTokenRecord, *OfficialRateLimits) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, nil
	}
	mtime := info.ModTime().UnixNano()
	size := info.Size()

	c.mu.Lock()
	if cached, ok := c.files[path]; ok && cached.modTime == mtime && cached.size == size {
		c.mu.Unlock()
		return cached.records, cached.latestRateLimits
	}
	c.mu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	var recs []codexTokenRecord
	var latestRL *OfficialRateLimits
	curModel := ""
	br := bufio.NewReaderSize(f, 64*1024)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 {
				var env struct {
					Timestamp string          `json:"timestamp"`
					Type      string          `json:"type"`
					Payload   json.RawMessage `json:"payload"`
				}
				if json.Unmarshal(trimmed, &env) == nil {
					if env.Type == "turn_context" || env.Type == "session_meta" {
						var meta struct {
							Model string `json:"model"`
						}
						if json.Unmarshal(env.Payload, &meta) == nil && meta.Model != "" {
							curModel = meta.Model
						}
					} else if env.Type == "event_msg" {
						var ev struct {
							Type       string              `json:"type"`
							RateLimits *OfficialRateLimits `json:"rate_limits"`
							Info       *struct {
								ModelContextWindow int64 `json:"model_context_window"`
								LastTokenUsage     *struct {
									InputTokens           int64 `json:"input_tokens"`
									CachedInputTokens     int64 `json:"cached_input_tokens"`
									OutputTokens          int64 `json:"output_tokens"`
									ReasoningOutputTokens int64 `json:"reasoning_output_tokens"`
								} `json:"last_token_usage"`
								TotalTokenUsage *struct {
									InputTokens       int64 `json:"input_tokens"`
									CachedInputTokens int64 `json:"cached_input_tokens"`
									OutputTokens      int64 `json:"output_tokens"`
								} `json:"total_token_usage"`
							} `json:"info"`
						}
						if json.Unmarshal(env.Payload, &ev) == nil && ev.Type == "token_count" {
							if ev.RateLimits != nil && (ev.RateLimits.Primary != nil || ev.RateLimits.Secondary != nil) {
								latestRL = ev.RateLimits
							}
							if ev.Info != nil {
								rec := codexTokenRecord{
									tsMs:          parseTimeMs(env.Timestamp, info.ModTime().UnixMilli()),
									model:         curModel,
									contextWindow: ev.Info.ModelContextWindow,
								}
								if ev.Info.LastTokenUsage != nil {
									rec.inputTokens = ev.Info.LastTokenUsage.InputTokens
									rec.cachedInputTokens = ev.Info.LastTokenUsage.CachedInputTokens
									rec.outputTokens = ev.Info.LastTokenUsage.OutputTokens
									rec.reasoningTokens = ev.Info.LastTokenUsage.ReasoningOutputTokens
								}
								if ev.Info.TotalTokenUsage != nil {
									rec.totalInputTokens = ev.Info.TotalTokenUsage.InputTokens
									rec.totalCachedTokens = ev.Info.TotalTokenUsage.CachedInputTokens
									rec.totalOutputTokens = ev.Info.TotalTokenUsage.OutputTokens
								}
								if rec.inputTokens > 0 || rec.cachedInputTokens > 0 || rec.outputTokens > 0 {
									recs = append(recs, rec)
								}
							}
						}
					}
				}
			}
		}
		if err != nil {
			break
		}
	}

	c.mu.Lock()
	c.files[path] = cachedRolloutUsage{
		modTime:          mtime,
		size:             size,
		records:          recs,
		latestRateLimits: latestRL,
	}
	c.mu.Unlock()
	return recs, latestRL
}

// splitOpenAIInputTokens converts OpenAI's inclusive input_tokens (which already includes
// cached_input_tokens) into Conduit L1's mutually exclusive (totalUsed, uncachedInput) pair.
func splitOpenAIInputTokens(inputTokens, cachedTokens int64) (used, uncached int64) {
	used = inputTokens
	if cachedTokens > used {
		used = cachedTokens
	}
	uncached = used - cachedTokens
	if uncached < 0 {
		uncached = 0
	}
	return used, uncached
}

func (c *RolloutUsageCache) ComputeContextUsage(rolloutPath string) *conduitv2.ContextUsageSnapshot {
	if rolloutPath == "" {
		return nil
	}
	recs := c.readRolloutFile(rolloutPath)
	if len(recs) == 0 {
		return nil
	}
	latest := recs[len(recs)-1]
	window := latest.contextWindow
	estimated := false
	if window <= 0 {
		window = 272000
		estimated = true
	}
	used, uncached := splitOpenAIInputTokens(latest.inputTokens, latest.cachedInputTokens)
	remaining := window - used
	if remaining < 0 {
		remaining = 0
	}
	usedPct := 0.0
	if window > 0 {
		usedPct = float64(used) * 100.0 / float64(window)
		if usedPct > 100 {
			usedPct = 100
		}
	}
	var totalUncached, totalCached, totalOut int64
	if latest.totalInputTokens > 0 || latest.totalOutputTokens > 0 {
		_, totalUncached = splitOpenAIInputTokens(latest.totalInputTokens, latest.totalCachedTokens)
		totalCached = latest.totalCachedTokens
		totalOut = latest.totalOutputTokens
	} else {
		for _, r := range recs {
			_, u := splitOpenAIInputTokens(r.inputTokens, r.cachedInputTokens)
			totalUncached += u
			totalCached += r.cachedInputTokens
			totalOut += r.outputTokens
		}
	}
	return &conduitv2.ContextUsageSnapshot{
		ContextWindowTokens:         window,
		UsedTokens:                  used,
		RemainingTokens:             remaining,
		UsedPercent:                 usedPct,
		RemainingPercent:            100.0 - usedPct,
		InputTokens:                 uncached,
		CacheReadTokens:             latest.cachedInputTokens,
		OutputTokens:                latest.outputTokens,
		ReasoningTokens:             latest.reasoningTokens,
		HasReasoningTokens:          true,
		SessionTotalInputTokens:     totalUncached,
		SessionTotalCacheReadTokens: totalCached,
		SessionTotalOutputTokens:    totalOut,
		IsWindowEstimated:           estimated,
		ModelId:                     latest.model,
	}
}

type OfficialRateLimits struct {
	Primary   *OfficialRateWindow `json:"primary"`
	Secondary *OfficialRateWindow `json:"secondary"`
}

type OfficialRateWindow struct {
	UsedPercent   float64 `json:"usedPercent"`
	WindowMinutes int     `json:"windowDurationMins"`
	ResetsAt      int64   `json:"resetsAt"` // unix seconds or ms
}

// UnmarshalJSON supports both camelCase (RPC) and snake_case (rollout JSONL) rate limit fields.
func (w *OfficialRateWindow) UnmarshalJSON(data []byte) error {
	var raw struct {
		UsedPercentCamel *float64 `json:"usedPercent"`
		UsedPercentSnake *float64 `json:"used_percent"`
		WindowMinsCamel  *int     `json:"windowDurationMins"`
		WindowMinsSnake  *int     `json:"window_minutes"`
		ResetsAtCamel    *int64   `json:"resetsAt"`
		ResetsAtSnake    *int64   `json:"resets_at"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.UsedPercentCamel != nil {
		w.UsedPercent = *raw.UsedPercentCamel
	} else if raw.UsedPercentSnake != nil {
		w.UsedPercent = *raw.UsedPercentSnake
	}
	if raw.WindowMinsCamel != nil {
		w.WindowMinutes = *raw.WindowMinsCamel
	} else if raw.WindowMinsSnake != nil {
		w.WindowMinutes = *raw.WindowMinsSnake
	}
	if raw.ResetsAtCamel != nil {
		w.ResetsAt = *raw.ResetsAtCamel
	} else if raw.ResetsAtSnake != nil {
		w.ResetsAt = *raw.ResetsAtSnake
	}
	return nil
}

// LatestRateLimitsFromRollouts scans recently modified rollout JSONL files (newest first)
// to recover the latest official rate_limits block when RPC account/rateLimits/read is empty.
func (c *RolloutUsageCache) LatestRateLimitsFromRollouts(codexHome string) *OfficialRateLimits {
	if codexHome == "" {
		return nil
	}
	type fileEntry struct {
		path    string
		modTime int64
	}
	var files []fileEntry
	cutoff := time.Now().Add(-7 * 24 * time.Hour)
	_ = filepath.WalkDir(filepath.Join(codexHome, "sessions"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
			return nil
		}
		if info, sErr := d.Info(); sErr == nil && !info.ModTime().Before(cutoff) {
			files = append(files, fileEntry{path: path, modTime: info.ModTime().UnixNano()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].modTime > files[j].modTime })
	for i, fe := range files {
		if i >= 20 {
			break
		}
		if _, rl := c.readRolloutFileFull(fe.path); rl != nil && (rl.Primary != nil || rl.Secondary != nil) {
			return rl
		}
	}
	return nil
}

// ComputeQuotaWindows merges official rate limits (when non-empty) with local 5h/7d rollout telemetry.
func (c *RolloutUsageCache) ComputeQuotaWindows(codexHome string, official *OfficialRateLimits, now time.Time) []*conduitv2.QuotaWindow {
	cutoff7d := now.Add(-7 * 24 * time.Hour)
	cutoff5hMs := now.Add(-5 * time.Hour).UnixMilli()
	cutoff7dMs := cutoff7d.UnixMilli()

	var all7d []codexTokenRecord
	if codexHome != "" {
		sessDir := filepath.Join(codexHome, "sessions")
		_ = filepath.WalkDir(sessDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
				return nil
			}
			info, sErr := d.Info()
			if sErr != nil || info.ModTime().Before(cutoff7d) {
				return nil
			}
			for _, r := range c.readRolloutFile(path) {
				if r.tsMs >= cutoff7dMs {
					all7d = append(all7d, r)
				}
			}
			return nil
		})
	}

	w5h := buildCodexWindow("5h", "5 小时窗口", all7d, cutoff5hMs, nil)
	w7d := buildCodexWindow("7d", "7 天窗口", all7d, cutoff7dMs, nil)
	if official != nil {
		if official.Primary != nil {
			w5h = buildCodexWindow("5h", "5 小时配额", all7d, cutoff5hMs, official.Primary)
		}
		if official.Secondary != nil {
			w7d = buildCodexWindow("7d", "7 天配额", all7d, cutoff7dMs, official.Secondary)
		}
	}
	return []*conduitv2.QuotaWindow{w5h, w7d}
}

func buildCodexWindow(id, label string, recs []codexTokenRecord, sinceMs int64, official *OfficialRateWindow) *conduitv2.QuotaWindow {
	w := &conduitv2.QuotaWindow{
		WindowId:         id,
		Label:            label,
		Source:           conduitv2.QuotaSource_QUOTA_SOURCE_LOCAL_TELEMETRY,
		HasOfficialQuota: false,
		Note:             codexLocalTelemetryNote,
	}
	if official != nil {
		w.Source = conduitv2.QuotaSource_QUOTA_SOURCE_OFFICIAL_QUOTA
		w.HasOfficialQuota = true
		w.UsedPercent = official.UsedPercent
		w.RemainingPercent = 100.0 - official.UsedPercent
		if w.RemainingPercent < 0 {
			w.RemainingPercent = 0
		}
		resetMs := official.ResetsAt
		if resetMs > 0 && resetMs < 1e12 {
			resetMs *= 1000
		}
		w.ResetAtMs = resetMs
		w.Note = ""
	}

	byModel := make(map[string]*conduitv2.ModelUsageBreakdown)
	for _, r := range recs {
		if r.tsMs < sinceMs {
			continue
		}
		_, uncached := splitOpenAIInputTokens(r.inputTokens, r.cachedInputTokens)
		w.Calls++
		w.InputTokens += uncached
		w.CacheReadTokens += r.cachedInputTokens
		w.OutputTokens += r.outputTokens

		mKey := r.model
		if mKey == "" {
			mKey = "codex"
		}
		b, ok := byModel[mKey]
		if !ok {
			b = &conduitv2.ModelUsageBreakdown{
				ModelId:      mKey,
				DisplayLabel: mKey,
				Group:        "codex",
			}
			byModel[mKey] = b
		}
		b.Calls++
		b.InputTokens += uncached
		b.CacheReadTokens += r.cachedInputTokens
		b.OutputTokens += r.outputTokens
	}
	if tp := w.InputTokens + w.CacheReadTokens; tp > 0 {
		w.CacheHitRate = float64(w.CacheReadTokens) / float64(tp)
	}
	for _, b := range byModel {
		if tp := b.InputTokens + b.CacheReadTokens; tp > 0 {
			b.CacheHitRate = float64(b.CacheReadTokens) / float64(tp)
		}
		w.ByModel = append(w.ByModel, b)
	}
	sort.Slice(w.ByModel, func(i, j int) bool {
		ti := w.ByModel[i].InputTokens + w.ByModel[i].CacheReadTokens + w.ByModel[i].OutputTokens
		tj := w.ByModel[j].InputTokens + w.ByModel[j].CacheReadTokens + w.ByModel[j].OutputTokens
		return ti > tj
	})
	return w
}

// CollectUsageRecords scans ~/.codex/sessions/**/*.jsonl (with mtime+size cache) and
// returns normalized adapter.UsageRecord entries since sinceMs (0 = all time).
func (c *RolloutUsageCache) CollectUsageRecords(codexHome string, sinceMs int64, sessionLookup func(rolloutPath string) (sessionID, title string)) []adapter.UsageRecord {
	if codexHome == "" {
		return nil
	}
	var cutoff time.Time
	if sinceMs > 0 {
		cutoff = time.UnixMilli(sinceMs)
	}
	var out []adapter.UsageRecord
	sessDir := filepath.Join(codexHome, "sessions")
	_ = filepath.WalkDir(sessDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".jsonl") {
			return nil
		}
		if sinceMs > 0 {
			if info, sErr := d.Info(); sErr != nil || info.ModTime().Before(cutoff) {
				return nil
			}
		}
		sid, title := "", ""
		if sessionLookup != nil {
			sid, title = sessionLookup(path)
		}
		for _, r := range c.readRolloutFile(path) {
			if sinceMs > 0 && r.tsMs < sinceMs {
				continue
			}
			_, uncached := splitOpenAIInputTokens(r.inputTokens, r.cachedInputTokens)
			mKey := r.model
			if mKey == "" {
				mKey = "codex"
			}
			out = append(out, adapter.UsageRecord{
				TimestampMs:     r.tsMs,
				AgentID:         AgentID,
				SessionID:       sid,
				SessionTitle:    title,
				ModelID:         mKey,
				ModelLabel:      mKey,
				ModelGroup:      "codex",
				InputTokens:     uncached,
				CacheReadTokens: r.cachedInputTokens,
				OutputTokens:    r.outputTokens,
			})
		}
		return nil
	})
	return out
}

func parseTimeMs(raw string, fallback int64) int64 {
	if raw != "" {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			return t.UnixMilli()
		}
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t.UnixMilli()
		}
	}
	return fallback
}

// LoadModelsCache reads ~/.codex/models_cache.json as a fallback/supplement to model/list.
func LoadModelsCache(codexHome string) []*conduitv2.ModelDescriptor {
	if codexHome == "" {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(codexHome, "models_cache.json"))
	if err != nil {
		return nil
	}
	var doc struct {
		Models []struct {
			Slug                  string `json:"slug"`
			DisplayName           string `json:"display_name"`
			Description           string `json:"description"`
			DefaultReasoningLevel string `json:"default_reasoning_level"`
			SupportedLevels       []struct {
				Effort      string `json:"effort"`
				Description string `json:"description"`
			} `json:"supported_reasoning_levels"`
		} `json:"models"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	var out []*conduitv2.ModelDescriptor
	for i, m := range doc.Models {
		if m.Slug == "" {
			continue
		}
		name := m.DisplayName
		if name == "" {
			name = m.Slug
		}
		var efforts []*conduitv2.ReasoningEffortOption
		for _, e := range m.SupportedLevels {
			if e.Effort == "" {
				continue
			}
			efforts = append(efforts, &conduitv2.ReasoningEffortOption{
				Id:          e.Effort,
				Label:       strings.ToUpper(e.Effort[:1]) + e.Effort[1:],
				Description: e.Description,
			})
		}
		out = append(out, &conduitv2.ModelDescriptor{
			ModelId:                m.Slug,
			DisplayName:            name,
			Description:            m.Description,
			ReasoningEfforts:       efforts,
			IsDefault:              i == 0,
			Available:              true,
			DefaultReasoningEffort: m.DefaultReasoningLevel,
		})
	}
	return out
}
