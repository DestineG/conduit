package antigravity

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var (
	apiErrorAttemptRe = regexp.MustCompile(`(?i)API\s+error\s*\(\s*attempt\s+(\d+)\s*/\s*(\d+)\s*\)`)
	userReqTagRe      = regexp.MustCompile(`(?s)<USER_REQUEST>\s*(.*?)\s*</USER_REQUEST>`)
	metaBlockRe       = regexp.MustCompile(`(?s)<ADDITIONAL_METADATA>.*?</ADDITIONAL_METADATA>`)
)

// IsInternalArtifactSidecar returns true for vendor-internal metadata/resolved sidecars
// that must NOT be surfaced as user-visible artifacts.
func IsInternalArtifactSidecar(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" {
		return true
	}
	if strings.HasSuffix(low, ".metadata.json") {
		return true
	}
	if strings.Contains(low, ".resolved") {
		return true
	}
	if strings.HasPrefix(low, ".") {
		return true
	}
	return false
}

// ParseRetryAttempt checks if a system/error text represents a transient "API error (attempt n/m)".
func ParseRetryAttempt(text string) (attempt, maxAttempts int32, ok bool) {
	m := apiErrorAttemptRe.FindStringSubmatch(text)
	if len(m) != 3 {
		return 0, 0, false
	}
	a, err1 := strconv.Atoi(m[1])
	b, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil || a <= 0 || b <= 0 {
		return 0, 0, false
	}
	return int32(a), int32(b), true
}

func isInternalSystemWakeup(raw string) bool {
	if strings.Contains(raw, "<USER_REQUEST>") {
		return false
	}
	return strings.Contains(raw, "<SYSTEM_MESSAGE>") ||
		strings.Contains(raw, "The following is a <SYSTEM_MESSAGE> not actually sent by the user") ||
		strings.Contains(raw, "<CONTEXT_SUMMARY>")
}

func cleanUserRequestText(raw string) string {
	if isInternalSystemWakeup(raw) {
		return ""
	}
	s := metaBlockRe.ReplaceAllString(raw, "")
	if m := userReqTagRe.FindStringSubmatch(s); len(m) == 2 {
		s = m[1]
	}
	return strings.TrimSpace(s)
}

// TranscriptPath returns the compact transcript.jsonl path for an Antigravity conversation.
func TranscriptPath(brainDir, convID string) string {
	return filepath.Join(brainDir, convID, ".system_generated", "logs", "transcript.jsonl")
}

// ParsedTranscriptLine holds items and facts extracted from a single Antigravity transcript.jsonl line.
type ParsedTranscriptLine struct {
	Items        []model.Item
	RetryFact    *model.FactAttemptFailed
	UsageFact    *model.FactUsageObserved
	ContextFact  *model.FactContextUsageUpdated
	GenericRunHB *model.FactRunHeartbeat
}

// ParseTranscriptLine parses both real Antigravity transcript.jsonl entries
// (USER_INPUT, PLANNER_RESPONSE, TOOL_CALL, TOOL_RESULT, ERROR_MESSAGE, GENERIC)
// and simple role/text fallback lines (#375 P0-D).
func ParseTranscriptLine(sid, accountID, convID string, lineNum int, line string) ParsedTranscriptLine {
	var out ParsedTranscriptLine
	var raw map[string]any
	if json.Unmarshal([]byte(line), &raw) != nil {
		return out
	}

	tsMs := time.Now().UnixMilli()
	if tsStr := strField(raw, "created_at", "timestamp"); tsStr != "" {
		if parsed := parseRFC3339Ms(tsStr); parsed > 0 {
			tsMs = parsed
		}
	}
	baseID := convID + "-L" + strconv.Itoa(lineNum)
	typ := strings.ToUpper(strings.TrimSpace(strField(raw, "type")))

	switch typ {
	case "SYSTEM_MESSAGE":
		// #388 #2: Internal Antigravity system wakeups are NEVER rendered as chat bubbles.
		return out

	case "USER_INPUT":
		text := extractTextFromEntry(raw, "content", "text", "message")
		if ui, ok := raw["userInput"].(map[string]any); ok && text == "" {
			text = extractTextFromEntry(ui, "text", "content")
			if items, ok := ui["items"].([]any); ok && text == "" {
				var parts []string
				for _, it := range items {
					if m, ok := it.(map[string]any); ok {
						if t := strField(m, "text"); t != "" {
							parts = append(parts, t)
						}
					}
				}
				text = strings.Join(parts, "\n")
			}
		}
		text = cleanUserRequestText(text)
		if text != "" {
			out.Items = append(out.Items, model.Item{
				ItemID: baseID, Kind: model.ItemKindUserMessage, Status: model.ItemStatusCompleted,
				Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			})
		}

	case "PLANNER_RESPONSE":
		thought := extractTextFromEntry(raw, "thinking", "thought")
		respText := extractTextFromEntry(raw, "response", "content", "text")
		// Support top-level snake_case tool_calls (real transcript.jsonl) AND nested plannerResponse.toolCalls.
		extractToolCalls := func(tcs []any) {
			for idx, tcRaw := range tcs {
				if tc, ok := tcRaw.(map[string]any); ok {
					name := strField(tc, "name")
					callID := strField(tc, "id")
					if callID == "" {
						callID = baseID + "-tc" + strconv.Itoa(idx)
					}
					argsJSON := strField(tc, "argumentsJson")
					if argsJSON == "" {
						if a := tc["args"]; a != nil {
							if b, err := json.Marshal(a); err == nil {
								argsJSON = string(b)
							}
						} else if a := tc["arguments"]; a != nil {
							if b, err := json.Marshal(a); err == nil {
								argsJSON = string(b)
							}
						}
					}
					out.Items = append(out.Items, model.Item{
						ItemID: callID, Kind: model.ItemKindToolCall, Status: model.ItemStatusCompleted,
						ToolCall:    &model.ToolCallData{ToolCallID: callID, ToolName: name, ArgsJSON: argsJSON},
						StartedAtMs: tsMs, UpdatedAtMs: tsMs,
					})
				}
			}
		}
		if tcs, ok := raw["tool_calls"].([]any); ok {
			extractToolCalls(tcs)
		}
		if pr, ok := raw["plannerResponse"].(map[string]any); ok {
			if thought == "" {
				thought = extractTextFromEntry(pr, "thought", "thinking")
			}
			if respText == "" {
				respText = extractTextFromEntry(pr, "response", "text", "modifiedResponse")
			}
			if tcs, ok := pr["toolCalls"].([]any); ok {
				extractToolCalls(tcs)
			}
		}
		if thought != "" {
			out.Items = append(out.Items, model.Item{
				ItemID: baseID + "-think", Kind: model.ItemKindThinking, Status: model.ItemStatusCompleted,
				Text: thought, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			})
		}
		if respText != "" {
			out.Items = append(out.Items, model.Item{
				ItemID: baseID, Kind: model.ItemKindMarkdown, Status: model.ItemStatusCompleted,
				Text: respText, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			})
		}
		// Extract usage from top-level snake_case (real transcript.jsonl) OR nested usageMetadata.
		inTok := int64Field(raw, "input_tokens")
		cacheTok := int64Field(raw, "cache_read_tokens")
		outTok := int64Field(raw, "output_tokens")
		thinkTok := int64Field(raw, "reasoning_tokens")
		um, _ := raw["usageMetadata"].(map[string]any)
		if um == nil {
			if pr, ok := raw["plannerResponse"].(map[string]any); ok {
				um, _ = pr["usageMetadata"].(map[string]any)
			}
		}
		if um != nil {
			if inTok == 0 {
				inTok = int64Field(um, "promptTokenCount", "inputTokens")
			}
			if cacheTok == 0 {
				cacheTok = int64Field(um, "cachedContentTokenCount", "cacheReadTokens")
			}
			if outTok == 0 {
				outTok = int64Field(um, "candidatesTokenCount", "outputTokens")
			}
			if thinkTok == 0 {
				thinkTok = int64Field(um, "thoughtsTokenCount", "reasoningTokens")
			}
		}
		if inTok > 0 || outTok > 0 || cacheTok > 0 {
			mdl := strField(raw, "model")
			out.UsageFact = &model.FactUsageObserved{
				FactMeta:        model.FactMeta{SID: sid, TsMs: tsMs},
				AgentID:         AgentID,
				AccountID:       accountID,
				ModelID:         mdl,
				ModelLabel:      mdl,
				InputTokens:     inTok,
				CacheReadTokens: cacheTok,
				OutputTokens:    outTok,
				ReasoningTokens: thinkTok,
				Calls:           1,
			}
			used := inTok + cacheTok + outTok
			win := int64(1_000_000)
			pct := float64(used) * 100 / float64(win)
			if pct > 100 {
				pct = 100
			}
			out.ContextFact = &model.FactContextUsageUpdated{
				FactMeta: model.FactMeta{SID: sid, TsMs: tsMs},
				Usage: model.ContextUsage{
					ContextWindowTokens:      win,
					UsedTokens:               used,
					RemainingTokens:          max(int64(0), win-used),
					UsedPercent:              pct,
					RemainingPercent:         100 - pct,
					InputTokens:              inTok,
					CacheReadTokens:          cacheTok,
					OutputTokens:             outTok,
					ReasoningTokens:          thinkTok,
					ReasoningTokensAvailable: thinkTok > 0,
					IsWindowEstimated:        true,
					ModelID:                  mdl,
				},
			}
		}

	case "TOOL_CALL":
		name := strField(raw, "toolName", "name")
		callID := strField(raw, "toolCallId", "id")
		if callID == "" {
			callID = baseID
		}
		argsJSON := strField(raw, "argsJson", "arguments")
		out.Items = append(out.Items, model.Item{
			ItemID: callID, Kind: model.ItemKindToolCall, Status: model.ItemStatusInProgress,
			ToolCall:    &model.ToolCallData{ToolCallID: callID, ToolName: name, ArgsJSON: argsJSON},
			StartedAtMs: tsMs, UpdatedAtMs: tsMs,
		})

	case "TOOL_RESULT":
		callID := strField(raw, "toolCallId", "id")
		if callID == "" {
			callID = baseID
		}
		preview := extractTextFromEntry(raw, "result", "output", "text")
		if len(preview) > 2048 {
			preview = preview[:2048]
		}
		out.Items = append(out.Items, model.Item{
			ItemID: callID, Kind: model.ItemKindToolCall, Status: model.ItemStatusCompleted,
			ToolCall:    &model.ToolCallData{ToolCallID: callID, ToolName: strField(raw, "toolName", "name"), ResultPreview: preview},
			StartedAtMs: tsMs, UpdatedAtMs: tsMs,
		})

	case "ERROR_MESSAGE":
		msg := extractTextFromEntry(raw, "message", "error", "text")
		if att, maxAtt, ok := ParseRetryAttempt(msg); ok {
			out.RetryFact = &model.FactAttemptFailed{
				FactMeta:     model.FactMeta{SID: sid, TsMs: tsMs},
				ItemID:       baseID,
				Attempt:      att,
				MaxAttempts:  maxAtt,
				ErrorMessage: msg,
			}
		} else if msg != "" {
			out.Items = append(out.Items, model.Item{
				ItemID: baseID, Kind: model.ItemKindSystemNotice, Status: model.ItemStatusFailed,
				Text: msg, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			})
		}

	case "GENERIC":
		if strings.EqualFold(strField(raw, "status"), "RUNNING") {
			out.GenericRunHB = &model.FactRunHeartbeat{
				FactMeta: model.FactMeta{SID: sid, TsMs: tsMs},
				RunID:    sid + ":gen-step:" + strconv.Itoa(lineNum),
				Kind:     model.RunKindBackgroundTask,
				Source:   model.RunSourceSnapshot,
				Label:    strField(raw, "label", "name"),
				LeaseMs:  BackgroundRunLeaseMs,
			}
		}

	default:
		// Fallback for simple {role, text/content} format.
		role := strings.ToLower(strField(raw, "role"))
		text := cleanUserRequestText(extractTextFromEntry(raw, "text", "content"))
		if text != "" {
			kind := model.ItemKindMarkdown
			switch role {
			case "user":
				kind = model.ItemKindUserMessage
			case "thinking", "thought":
				kind = model.ItemKindThinking
			case "system", "notice":
				kind = model.ItemKindSystemNotice
			}
			out.Items = append(out.Items, model.Item{
				ItemID: baseID, Kind: kind, Status: model.ItemStatusCompleted,
				Text: text, StartedAtMs: tsMs, UpdatedAtMs: tsMs,
			})
		}
	}
	return out
}

// TailTranscriptFromOffset reads newly appended lines starting at byte offset and returns the new offset.
func TailTranscriptFromOffset(path, sid, accountID, convID string, offset int64) (parsed []ParsedTranscriptLine, newOffset int64) {
	f, err := os.Open(path)
	if err != nil {
		return nil, offset
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() <= offset {
		return nil, offset
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, offset
	}
	reader := bufio.NewReaderSize(f, 128*1024)
	cur := offset
	lineNum := int(offset / 64) // deterministic monotonic synthetic index for tailed lines
	for {
		line, rErr := reader.ReadString('\n')
		if len(line) > 0 {
			cur += int64(len(line))
			lineNum++
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				p := ParseTranscriptLine(sid, accountID, convID, lineNum, trimmed)
				if len(p.Items) > 0 || p.RetryFact != nil || p.UsageFact != nil || p.ContextFact != nil || p.GenericRunHB != nil {
					parsed = append(parsed, p)
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	return parsed, cur
}

// ReadTranscriptPage reads a reverse-paginated slice of Items from transcript.jsonl.
func ReadTranscriptPage(brainDir, convID, beforeCursor string, limit int) (items []model.Item, hasMore bool, nextCursor string) {
	if limit <= 0 {
		limit = 40
	}
	path := TranscriptPath(brainDir, convID)
	f, err := os.Open(path)
	if err != nil {
		return nil, false, ""
	}
	defer f.Close()

	sid := CanonicalSessionID(convID)
	var all []model.Item
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	idx := 0
	for sc.Scan() {
		idx++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		p := ParseTranscriptLine(sid, "antigravity/default", convID, idx, line)
		all = append(all, p.Items...)
	}

	end := len(all)
	if beforeCursor != "" {
		if c, err := strconv.Atoi(beforeCursor); err == nil && c >= 0 && c < end {
			end = c
		}
	}
	start := end - limit
	if start < 0 {
		start = 0
	}
	items = append(items, all[start:end]...)
	if start > 0 {
		hasMore = true
		nextCursor = strconv.Itoa(start)
	}
	return items, hasMore, nextCursor
}

// DiscoverUserArtifacts lists user-visible artifact files in brain/<convID>,
// filtering out internal *.metadata.json and .resolved* sidecars.
func DiscoverUserArtifacts(brainDir, convID string) []model.ArtifactData {
	dir := filepath.Join(brainDir, convID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []model.ArtifactData
	for _, e := range entries {
		if e.IsDir() || IsInternalArtifactSidecar(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		fullPath := filepath.Join(dir, e.Name())
		mime := "text/plain"
		low := strings.ToLower(e.Name())
		if strings.HasSuffix(low, ".md") {
			mime = "text/markdown"
		} else if strings.HasSuffix(low, ".png") {
			mime = "image/png"
		} else if strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".jpeg") {
			mime = "image/jpeg"
		}
		out = append(out, model.ArtifactData{
			ArtifactID:   convID + ":" + e.Name(),
			Title:        e.Name(),
			MimeType:     mime,
			RelativePath: fullPath,
			SizeBytes:    uint64(info.Size()),
		})
	}
	return out
}

// peekTranscriptSummary reads the first few lines of transcript.jsonl to extract a human-readable
// title fallback and detect swarm worker child sessions when LS is offline (#383 P0-1).
func peekTranscriptSummary(path string) (title string, isSwarmChild bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 32*1024), 1024*1024)
	for i := 0; i < 6 && sc.Scan(); i++ {
		var raw map[string]any
		if json.Unmarshal(sc.Bytes(), &raw) != nil {
			continue
		}
		typ := strings.ToUpper(strings.TrimSpace(strField(raw, "type")))
		content := strField(raw, "content", "text")
		if typ == "SYSTEM_MESSAGE" && strings.Contains(content, "You have just started. Your assignment (recorded on the board") {
			isSwarmChild = true
		}
		if typ == "USER_INPUT" && title == "" {
			cleaned := cleanUserRequestText(content)
			cleaned = strings.TrimSpace(strings.ReplaceAll(cleaned, "\n", " "))
			r := []rune(cleaned)
			if len(r) > 48 {
				cleaned = string(r[:48]) + "…"
			}
			title = cleaned
		}
	}
	return title, isSwarmChild
}

func strField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func extractTextFromEntry(m map[string]any, keys ...string) string {
	return strings.TrimSpace(strField(m, keys...))
}

func int64Field(m map[string]any, keys ...string) int64 {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			if v > 0 {
				return int64(v)
			}
		case int64:
			if v > 0 {
				return v
			}
		case json.Number:
			if n, err := v.Int64(); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}
