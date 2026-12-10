package antigravity

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

const localTelemetryNote = "本机统计（官方公开接口未提供剩余配额百分比）"

type usageRecord struct {
	tsMs            int64
	model           string
	inputTokens     int64
	cacheReadTokens int64
	outputTokens    int64
}

type cachedFileUsage struct {
	modTime                   int64
	size                      int64
	records                   []usageRecord
	compactedAfterLastPlanner bool
}

// UsageCache incrementally caches parsed token usage records per transcript file (keyed by mtime+size)
// so 5h/7d quota window computation runs in <5ms on warm cache.
type UsageCache struct {
	mu    sync.Mutex
	files map[string]cachedFileUsage
}

func NewUsageCache() *UsageCache {
	return &UsageCache{
		files: make(map[string]cachedFileUsage),
	}
}

func estimateContextWindow(modelID string) int64 {
	lower := strings.ToLower(strings.TrimSpace(modelID))
	switch {
	case strings.Contains(lower, "gemini-4"):
		return 500000
	case strings.Contains(lower, "claude") && (strings.Contains(lower, "5-5") || strings.Contains(lower, "5.5")):
		return 500000
	case strings.Contains(lower, "claude"):
		return 200000
	default:
		return 500000
	}
}

func classifyModelGroup(modelID string) string {
	lower := strings.ToLower(strings.TrimSpace(modelID))
	switch {
	case strings.Contains(lower, "gemini"):
		return "official"
	case strings.Contains(lower, "claude"):
		return "third_party"
	default:
		return "other"
	}
}

func (c *UsageCache) readFileUsageWithCheckpoint(path string) ([]usageRecord, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, false
	}
	mtime := info.ModTime().UnixNano()
	size := info.Size()

	c.mu.Lock()
	if cached, ok := c.files[path]; ok && cached.modTime == mtime && cached.size == size {
		c.mu.Unlock()
		return cached.records, cached.compactedAfterLastPlanner
	}
	c.mu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	indexed, _, err := readCompleteLines(f, 0)
	if err != nil && len(indexed) == 0 {
		return nil, false
	}

	var recs []usageRecord
	compactedAfterLastPlanner := false
	for _, il := range indexed {
		var r struct {
			Type            string `json:"type"`
			Status          string `json:"status"`
			CreatedAt       string `json:"created_at"`
			Model           string `json:"model"`
			InputTokens     int64  `json:"input_tokens"`
			CacheReadTokens int64  `json:"cache_read_tokens"`
			OutputTokens    int64  `json:"output_tokens"`
		}
		if err := json.Unmarshal(il.raw, &r); err != nil {
			continue
		}
		if strings.EqualFold(r.Type, "CHECKPOINT") || strings.EqualFold(r.Type, "CONTEXT_SUMMARY") {
			compactedAfterLastPlanner = true
			continue
		}
		if !strings.EqualFold(r.Type, "PLANNER_RESPONSE") {
			continue
		}
		if r.Status != "" && !strings.EqualFold(r.Status, "DONE") {
			continue
		}
		if r.InputTokens == 0 && r.CacheReadTokens == 0 && r.OutputTokens == 0 {
			continue
		}
		tsMs := parseRFC3339Ms(r.CreatedAt)
		if tsMs == 0 {
			tsMs = info.ModTime().UnixMilli()
		}
		compactedAfterLastPlanner = false
		recs = append(recs, usageRecord{
			tsMs:            tsMs,
			model:           strings.TrimSpace(r.Model),
			inputTokens:     r.InputTokens,
			cacheReadTokens: r.CacheReadTokens,
			outputTokens:    r.OutputTokens,
		})
	}

	c.mu.Lock()
	c.files[path] = cachedFileUsage{
		modTime:                   mtime,
		size:                      size,
		records:                   recs,
		compactedAfterLastPlanner: compactedAfterLastPlanner,
	}
	c.mu.Unlock()
	return recs, compactedAfterLastPlanner
}

func (c *UsageCache) readFileUsage(path string) []usageRecord {
	recs, _ := c.readFileUsageWithCheckpoint(path)
	return recs
}

// ComputeSessionContextUsage computes the latest turn's context window breakdown + session cumulative totals.
func (c *UsageCache) ComputeSessionContextUsage(transcriptPath string) *conduitv2.ContextUsageSnapshot {
	if transcriptPath == "" {
		return nil
	}
	tp := PreferFullTranscriptPath(transcriptPath)
	recs, compactedAfterLastPlanner := c.readFileUsageWithCheckpoint(tp)
	if len(recs) == 0 {
		return nil
	}

	var totalIn, totalCacheRead, totalOut int64
	for _, r := range recs {
		totalIn += r.inputTokens
		totalCacheRead += r.cacheReadTokens
		totalOut += r.outputTokens
	}
	latest := recs[len(recs)-1]
	window := estimateContextWindow(latest.model)

	// If a CHECKPOINT / CONTEXT_SUMMARY appeared after the last PLANNER_RESPONSE (by line order),
	// avoid showing stale pre-compaction high-water usage until the next turn samples.
	if compactedAfterLastPlanner {
		return &conduitv2.ContextUsageSnapshot{
			ContextWindowTokens:         window,
			UsedTokens:                  0,
			RemainingTokens:             window,
			UsedPercent:                 0,
			RemainingPercent:            100.0,
			InputTokens:                 0,
			CacheReadTokens:             0,
			OutputTokens:                0,
			HasReasoningTokens:          false,
			SessionTotalInputTokens:     totalIn,
			SessionTotalCacheReadTokens: totalCacheRead,
			SessionTotalOutputTokens:    totalOut,
			IsWindowEstimated:           true,
			ModelId:                     latest.model,
		}
	}

	used := latest.inputTokens + latest.cacheReadTokens + latest.outputTokens
	remaining := window - used
	if remaining < 0 {
		remaining = 0
	}
	usedPct := 0.0
	if window > 0 {
		usedPct = float64(used) * 100.0 / float64(window)
		if usedPct > 100.0 {
			usedPct = 100.0
		}
	}
	remPct := 100.0 - usedPct
	if remPct < 0 {
		remPct = 0
	}

	return &conduitv2.ContextUsageSnapshot{
		ContextWindowTokens:         window,
		UsedTokens:                  used,
		RemainingTokens:             remaining,
		UsedPercent:                 usedPct,
		RemainingPercent:            remPct,
		InputTokens:                 latest.inputTokens,
		CacheReadTokens:             latest.cacheReadTokens,
		OutputTokens:                latest.outputTokens,
		HasReasoningTokens:          false,
		SessionTotalInputTokens:     totalIn,
		SessionTotalCacheReadTokens: totalCacheRead,
		SessionTotalOutputTokens:    totalOut,
		IsWindowEstimated:           true,
		ModelId:                     latest.model,
	}
}

// ComputeQuotaWindows scans local brain transcripts updated within 7d and aggregates 5h and 7d telemetry windows.
func (c *UsageCache) ComputeQuotaWindows(brainDir string, now time.Time) []*conduitv2.QuotaWindow {
	if brainDir == "" {
		return nil
	}
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}

	cutoff7d := now.Add(-7 * 24 * time.Hour)
	cutoff5hMs := now.Add(-5 * time.Hour).UnixMilli()
	cutoff7dMs := cutoff7d.UnixMilli()

	var all7d []usageRecord
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		tp := PreferFullTranscriptPath(filepath.Join(brainDir, e.Name(), ".system_generated", "logs", "transcript.jsonl"))
		info, err := os.Stat(tp)
		if err != nil || info.IsDir() || info.ModTime().Before(cutoff7d) {
			continue
		}
		for _, r := range c.readFileUsage(tp) {
			if r.tsMs >= cutoff7dMs {
				all7d = append(all7d, r)
			}
		}
	}

	return []*conduitv2.QuotaWindow{
		buildTelemetryWindow("5h", "5 小时本地统计", all7d, cutoff5hMs),
		buildTelemetryWindow("7d", "7 天本地统计", all7d, cutoff7dMs),
	}
}

func buildTelemetryWindow(windowID, label string, recs []usageRecord, sinceMs int64) *conduitv2.QuotaWindow {
	w := &conduitv2.QuotaWindow{
		WindowId:         windowID,
		Label:            label,
		Source:           conduitv2.QuotaSource_QUOTA_SOURCE_LOCAL_TELEMETRY,
		HasOfficialQuota: false,
		Note:             localTelemetryNote,
	}

	byModel := make(map[string]*conduitv2.ModelUsageBreakdown)
	for _, r := range recs {
		if r.tsMs < sinceMs {
			continue
		}
		w.Calls++
		w.InputTokens += r.inputTokens
		w.CacheReadTokens += r.cacheReadTokens
		w.OutputTokens += r.outputTokens

		mKey := r.model
		if mKey == "" {
			mKey = "unknown"
		}
		b, ok := byModel[mKey]
		if !ok {
			disp := mKey
			if u := UnfoldModelName(mKey); u != nil && u.DisplayLabel != "" {
				disp = u.DisplayLabel
			}
			b = &conduitv2.ModelUsageBreakdown{
				ModelId:      mKey,
				DisplayLabel: disp,
				Group:        classifyModelGroup(mKey),
			}
			byModel[mKey] = b
		}
		b.Calls++
		b.InputTokens += r.inputTokens
		b.CacheReadTokens += r.cacheReadTokens
		b.OutputTokens += r.outputTokens
	}

	if totalPrompt := w.InputTokens + w.CacheReadTokens; totalPrompt > 0 {
		w.CacheHitRate = float64(w.CacheReadTokens) / float64(totalPrompt)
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

// CollectUsageRecords implements adapter.UsageStatsProvider for Antigravity.
func (a *Adapter) CollectUsageRecords(ctx context.Context, sinceMs int64) ([]adapter.UsageRecord, error) {
	brainDir := a.sidecar.BrainDir()
	if brainDir == "" || a.usageCache == nil {
		return nil, nil
	}
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil, nil
	}
	var cutoff time.Time
	if sinceMs > 0 {
		cutoff = time.UnixMilli(sinceMs)
	}

	a.mu.Lock()
	titles := make(map[string]string, len(a.sessions))
	for sid, s := range a.sessions {
		titles[sid] = s.Title
	}
	a.mu.Unlock()

	var out []adapter.UsageRecord
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		tp := PreferFullTranscriptPath(filepath.Join(brainDir, e.Name(), ".system_generated", "logs", "transcript.jsonl"))
		info, sErr := os.Stat(tp)
		if sErr != nil || info.IsDir() {
			continue
		}
		if sinceMs > 0 && info.ModTime().Before(cutoff) {
			continue
		}
		sid := CanonicalSessionID(e.Name())
		title := titles[sid]
		if title == "" {
			title = e.Name()
		}
		for _, r := range a.usageCache.readFileUsage(tp) {
			if sinceMs > 0 && r.tsMs < sinceMs {
				continue
			}
			mKey := r.model
			if mKey == "" {
				mKey = "unknown"
			}
			disp := mKey
			if u := UnfoldModelName(mKey); u != nil && u.DisplayLabel != "" {
				disp = u.DisplayLabel
			}
			out = append(out, adapter.UsageRecord{
				TimestampMs:     r.tsMs,
				AgentID:         AgentID,
				SessionID:       sid,
				SessionTitle:    title,
				ModelID:         mKey,
				ModelLabel:      disp,
				ModelGroup:      classifyModelGroup(mKey),
				InputTokens:     r.inputTokens,
				CacheReadTokens: r.cacheReadTokens,
				OutputTokens:    r.outputTokens,
			})
		}
	}
	return out, nil
}
