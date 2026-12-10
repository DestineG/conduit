package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var (
	apiErrorAttemptRe   = regexp.MustCompile(`(?i)API\s+error\s*\(\s*attempt\s+(\d+)\s*/\s*(\d+)\s*\)`)
	userReqTagRe        = regexp.MustCompile(`(?s)<USER_REQUEST>\s*(.*?)\s*</USER_REQUEST>`)
	metaBlockRe         = regexp.MustCompile(`(?s)<ADDITIONAL_METADATA>(.*?)</ADDITIONAL_METADATA>`)
	attachedLineRe      = regexp.MustCompile(`^-\s+(.+?)\s+\(([^)]+)\):\s+(.+)$`)
	uploadedPathLineRe  = regexp.MustCompile(`^-\s+([A-Za-z]:[\\/].+|/.+)$`)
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

// FormatPromptWithAttachments appends structured local file references for `agentapi send-message` (#400 #1).
func FormatPromptWithAttachments(text string, atts []model.AttachmentRef) string {
	if len(atts) == 0 {
		return text
	}
	var sb strings.Builder
	sb.WriteString(strings.TrimRight(text, "\r\n"))
	sb.WriteString("\n\nAttached local files:\n")
	for _, a := range atts {
		name := a.Filename
		if name == "" && a.FilePath != "" {
			name = filepath.Base(a.FilePath)
		}
		mt := a.MimeType
		if mt == "" {
			mt = "application/octet-stream"
		}
		sb.WriteString("- ")
		sb.WriteString(name)
		sb.WriteString(" (")
		sb.WriteString(mt)
		sb.WriteString("): ")
		sb.WriteString(a.FilePath)
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

// ExtractUserAttachments strips "Attached local files:" (and "[用户上传的本地附件]") blocks
// from user prompt text and restores structured model.AttachmentRef entries (#400 #3).
func ExtractUserAttachments(text string) (cleanText string, atts []model.AttachmentRef) {
	markers := []string{"\n\nAttached local files:\n", "\nAttached local files:\n", "Attached local files:\n", "\n\n[用户上传的本地附件]\n", "\n[用户上传的本地附件]\n"}
	idx := -1
	markerLen := 0
	for _, m := range markers {
		if i := strings.Index(text, m); i >= 0 {
			idx = i
			markerLen = len(m)
			break
		}
	}
	if idx < 0 {
		return text, nil
	}
	before := strings.TrimSpace(text[:idx])
	tail := text[idx+markerLen:]
	for _, line := range strings.Split(tail, "\n") {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		if m := attachedLineRe.FindStringSubmatch(l); len(m) == 4 {
			name := strings.TrimSpace(m[1])
			mt := strings.TrimSpace(m[2])
			fp := strings.TrimSpace(m[3])
			atts = append(atts, makeAttachmentRef(name, mt, fp))
		} else if m := uploadedPathLineRe.FindStringSubmatch(l); len(m) == 2 {
			fp := strings.TrimSpace(m[1])
			atts = append(atts, makeAttachmentRef(filepath.Base(fp), "", fp))
		}
	}
	return before, atts
}

func makeAttachmentRef(name, mimeType, filePath string) model.AttachmentRef {
	fp := DecodeFileURI(filePath)
	if name == "" && fp != "" {
		name = filepath.Base(fp)
	}
	mt := strings.TrimSpace(mimeType)
	if mt == "" && fp != "" {
		mt = mime.TypeByExtension(strings.ToLower(filepath.Ext(fp)))
	}
	if mt == "" {
		mt = "application/octet-stream"
	}
	var size int64
	if fp != "" {
		if info, err := os.Stat(fp); err == nil && !info.IsDir() {
			size = info.Size()
		}
	}
	return model.AttachmentRef{
		// #447 P0: Do NOT forge an unregistered file_* BlobID; leave BlobID empty so clients
		// resolve real files through PrepareFileAccess(sessionID, filePath) -> FetchBlob.
		BlobID:    "",
		Filename:  name,
		MimeType:  mt,
		SizeBytes: size,
		FilePath:  fp,
		IsImage:   strings.HasPrefix(strings.ToLower(mt), "image/"),
	}
}

func extractDesktopMediaAttachments(raw map[string]any, rawContent string) []model.AttachmentRef {
	var out []model.AttachmentRef
	seen := make(map[string]bool)
	add := func(att model.AttachmentRef) {
		k := strings.ToLower(att.FilePath)
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, att)
	}

	// 1. Top-level raw["media"] array: [{"mime_type": "image/jpeg", "uri": "C:/.../media.jpg"}]
	if mediaArr, ok := raw["media"].([]any); ok {
		for _, mRaw := range mediaArr {
			if m, ok := mRaw.(map[string]any); ok {
				uri := strField(m, "uri", "path", "file_path")
				mt := strField(m, "mime_type", "mimeType")
				if uri != "" {
					add(makeAttachmentRef("", mt, uri))
				}
			}
		}
	}

	// 2. Fallback: <ADDITIONAL_METADATA> "The user has uploaded ...:\n- <path>"
	if mm := metaBlockRe.FindStringSubmatch(rawContent); len(mm) == 2 && strings.Contains(strings.ToLower(mm[1]), "uploaded") {
		for _, line := range strings.Split(mm[1], "\n") {
			l := strings.TrimSpace(line)
			if m := uploadedPathLineRe.FindStringSubmatch(l); len(m) == 2 {
				add(makeAttachmentRef("", "", strings.TrimSpace(m[1])))
			}
		}
	}
	return out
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

// ParseTranscriptLine parses real Antigravity transcript.jsonl entries (#400 #3).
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
		return out

	case "USER_INPUT":
		rawContent := extractTextFromEntry(raw, "content", "text", "message")
		if ui, ok := raw["userInput"].(map[string]any); ok && rawContent == "" {
			rawContent = extractTextFromEntry(ui, "text", "content")
			if items, ok := ui["items"].([]any); ok && rawContent == "" {
				var parts []string
				for _, it := range items {
					if m, ok := it.(map[string]any); ok {
						if t := strField(m, "text"); t != "" {
							parts = append(parts, t)
						}
					}
				}
				rawContent = strings.Join(parts, "\n")
			}
		}
		if isInternalSystemWakeup(rawContent) && raw["media"] == nil {
			return out
		}
		// Extract desktop media[] + ADDITIONAL_METADATA uploaded paths + mobile Attached local files!
		desktopAtts := extractDesktopMediaAttachments(raw, rawContent)
		cleaned := cleanUserRequestText(rawContent)
		finalText, mobileAtts := ExtractUserAttachments(cleaned)
		allAtts := append(desktopAtts, mobileAtts...)

		// #400 #3: Emit UserMessage whenever text != "" OR len(attachments) > 0 (never drop pure-image messages!).
		if finalText != "" || len(allAtts) > 0 {
			out.Items = append(out.Items, model.Item{
				ItemID:      baseID,
				Kind:        model.ItemKindUserMessage,
				Status:      model.ItemStatusCompleted,
				Text:        finalText,
				Attachments: allAtts,
				StartedAtMs: tsMs,
				UpdatedAtMs: tsMs,
			})
		}

	case "PLANNER_RESPONSE":
		thought := extractTextFromEntry(raw, "thinking", "thought")
		respText := extractTextFromEntry(raw, "response", "content", "text")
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
			mdlLabel := mdl
			if ms := UnfoldModelName(mdl); ms != nil && ms.DisplayLabel != "" {
				mdlLabel = ms.DisplayLabel
			}
			out.UsageFact = &model.FactUsageObserved{
				FactMeta:        model.FactMeta{SID: sid, TsMs: tsMs},
				AgentID:         AgentID,
				AccountID:       accountID,
				ModelID:         mdl,
				ModelLabel:      mdlLabel,
				ModelGroup:      classifyModelGroup(mdl),
				InputTokens:     inTok,
				CacheReadTokens: cacheTok,
				OutputTokens:    outTok,
				ReasoningTokens: thinkTok,
				Calls:           1,
			}
			used := inTok + cacheTok + outTok
			win := estimateContextWindow(mdl)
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
			stepIdx := int(int64Field(raw, "step_index"))
			out.GenericRunHB = &model.FactRunHeartbeat{
				FactMeta: model.FactMeta{SID: sid, TsMs: tsMs},
				RunID:    sid + ":gen:" + convID + ":" + strconv.Itoa(stepIdx),
				Kind:     model.RunKindBackgroundTask,
				Source:   model.RunSourceSnapshot,
				Label:    firstNonEmptyStr(strField(raw, "label", "name"), "后台命令执行中"),
				LeaseMs:  BackgroundRunLeaseMs,
			}
		}

	default:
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

// readTranscriptTailLines reads up to maxTailBytes from the end of path using bufio.Reader.ReadBytes
// (no 4MiB Scanner line limit; #400 #3).
func readTranscriptTailLines(path string, maxTailBytes int64) ([][]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	start := int64(0)
	if maxTailBytes > 0 && info.Size() > maxTailBytes {
		start = info.Size() - maxTailBytes
		if _, err := f.Seek(start, io.SeekStart); err != nil {
			return nil, err
		}
	}
	reader := bufio.NewReaderSize(f, 128*1024)
	if start > 0 {
		// Discard partial first line when seeking into middle of file.
		_, _ = reader.ReadBytes('\n')
	}
	var lines [][]byte
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(b)
		if len(trimmed) > 0 && trimmed[0] == '{' {
			lines = append(lines, append([]byte(nil), trimmed...))
		}
		if rErr != nil {
			break
		}
	}
	return lines, nil
}

// ScanRunningGenericSteps scans the last 128 KiB of a conversation's transcript.jsonl,
// aggregating the latest status per step_index (#400 #4, #404 P0-2).
func ScanRunningGenericSteps(path string) (runningSteps []int, closedSteps []int) {
	return ScanRunningGenericStepsAt(path, time.Now(), 30*time.Minute)
}

// ScanRunningGenericStepsAt is the clock-injectable version enforcing maxAge staleness (#404 P0-2):
// if both transcript mtime and a RUNNING step's created_at are older than maxAge (30m),
// it stops emitting heartbeats so the run's lease expires cleanly to STALE.
func ScanRunningGenericStepsAt(path string, now time.Time, maxAge time.Duration) (runningSteps []int, closedSteps []int) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, nil
	}
	fileStale := maxAge > 0 && now.Sub(info.ModTime()) > maxAge

	lines, err := readTranscriptTailLines(path, 128*1024)
	if err != nil || len(lines) == 0 {
		return nil, nil
	}
	type stepState struct {
		isGeneric bool
		status    string
		tsMs      int64
	}
	byStep := make(map[int]stepState)
	closeEarlierRunning := func() {
		for idx, ss := range byStep {
			if ss.isGeneric && ss.status == "RUNNING" {
				ss.status = "CLOSED"
				byStep[idx] = ss
			}
		}
	}
	for _, raw := range lines {
		var r struct {
			StepIndex       int    `json:"step_index"`
			Type            string `json:"type"`
			Status          string `json:"status"`
			CreatedAt       string `json:"created_at"`
			Timestamp       string `json:"timestamp"`
			Content         string `json:"content"`
			Text            string `json:"text"`
			ToolCalls       []any  `json:"tool_calls"`
			PlannerResponse *struct {
				ToolCalls []any `json:"toolCalls"`
			} `json:"plannerResponse"`
		}
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		typ := strings.ToUpper(strings.TrimSpace(r.Type))
		st := strings.ToUpper(strings.TrimSpace(r.Status))
		ts := parseRFC3339Ms(firstNonEmptyStr(r.CreatedAt, r.Timestamp))
		if typ == "GENERIC" {
			byStep[r.StepIndex] = stepState{isGeneric: true, status: st, tsMs: ts}
		} else {
			if prev, ok := byStep[r.StepIndex]; ok && prev.isGeneric {
				byStep[r.StepIndex] = stepState{isGeneric: true, status: st, tsMs: ts}
			}
			// #405 P0-5: A subsequent USER_INPUT or terminal PLANNER_RESPONSE (no tool_calls)
			// closes any earlier orphaned GENERIC(RUNNING) step immediately instead of waiting 30m!
			if typ == "USER_INPUT" && !isInternalSystemWakeup(firstNonEmptyStr(r.Content, r.Text)) {
				closeEarlierRunning()
			} else if typ == "PLANNER_RESPONSE" {
				hasTC := len(r.ToolCalls) > 0 || (r.PlannerResponse != nil && len(r.PlannerResponse.ToolCalls) > 0)
				if !hasTC {
					closeEarlierRunning()
				}
			}
		}
	}
	nowMs := now.UnixMilli()
	maxAgeMs := maxAge.Milliseconds()
	for idx, ss := range byStep {
		if !ss.isGeneric {
			continue
		}
		if ss.status == "RUNNING" {
			stepStale := maxAgeMs > 0 && (ss.tsMs == 0 || nowMs-ss.tsMs > maxAgeMs)
			if fileStale && stepStale {
				continue
			}
			runningSteps = append(runningSteps, idx)
		} else {
			closedSteps = append(closedSteps, idx)
		}
	}
	sort.Ints(runningSteps)
	sort.Ints(closedSteps)
	return runningSteps, closedSteps
}

// TailTranscriptFromOffset reads newly appended lines starting at byte offset using ReadBytes (unlimited line size).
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
	lineNum := int(offset / 64)
	for {
		line, rErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			cur += int64(len(line))
			lineNum++
			trimmed := strings.TrimSpace(string(line))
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

// ReadTranscriptPage reads a reverse-paginated slice of Items from transcript.jsonl
// using bufio.Reader.ReadBytes (safe for >4 MiB tool output lines; #400 #3).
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
	reader := bufio.NewReaderSize(f, 128*1024)
	idx := 0
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := strings.TrimSpace(string(b))
		if trimmed != "" {
			idx++
			p := ParseTranscriptLine(sid, "antigravity/default", convID, idx, trimmed)
			all = append(all, p.Items...)
		}
		if rErr != nil {
			break
		}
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
		mt := "text/plain"
		low := strings.ToLower(e.Name())
		if strings.HasSuffix(low, ".md") {
			mt = "text/markdown"
		} else if strings.HasSuffix(low, ".png") {
			mt = "image/png"
		} else if strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".jpeg") {
			mt = "image/jpeg"
		}
		out = append(out, model.ArtifactData{
			ArtifactID:   convID + ":" + e.Name(),
			Title:        e.Name(),
			MimeType:     mt,
			RelativePath: fullPath,
			SizeBytes:    uint64(info.Size()),
		})
	}
	return out
}

func peekTranscriptSummary(path string) (title string, isSwarmChild bool, isQuote bool, hasExplicitUserReq bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, false, false
	}
	defer f.Close()
	reader := bufio.NewReaderSize(f, 32*1024)
	for i := 0; i < 6; i++ {
		b, rErr := reader.ReadBytes('\n')
		if len(b) > 0 {
			var raw map[string]any
			if json.Unmarshal(bytes.TrimSpace(b), &raw) == nil {
				typ := strings.ToUpper(strings.TrimSpace(strField(raw, "type")))
				content := strField(raw, "content", "text")
				if typ == "SYSTEM_MESSAGE" && strings.Contains(content, "You have just started. Your assignment (recorded on the board") {
					isSwarmChild = true
				}
				if typ == "USER_INPUT" && !isInternalSystemWakeup(content) {
					if strings.Contains(content, "<USER_REQUEST>") {
						hasExplicitUserReq = true
					}
					cleaned := cleanUserRequestText(content)
					cleaned, _ = ExtractUserAttachments(cleaned)
					cleaned = strings.TrimSpace(strings.ReplaceAll(cleaned, "\n", " "))
					if strings.HasPrefix(cleaned, "@[Quote]") {
						isQuote = true
					}
					if title == "" {
						r := []rune(cleaned)
						if len(r) > 48 {
							cleaned = string(r[:48]) + "…"
						}
						title = cleaned
					}
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	return title, isSwarmChild, isQuote, hasExplicitUserReq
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
