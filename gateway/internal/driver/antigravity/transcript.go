package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var (
	apiErrorAttemptRe  = regexp.MustCompile(`(?i)API\s+error\s*\(\s*attempt\s+(\d+)(?:\s*/\s*(\d+))?\s*\)`)
	userReqTagRe       = regexp.MustCompile(`(?s)<USER_REQUEST>\s*(.*?)\s*</USER_REQUEST>`)
	metaBlockRe        = regexp.MustCompile(`(?s)<ADDITIONAL_METADATA>(.*?)</ADDITIONAL_METADATA>`)
	attachedLineRe     = regexp.MustCompile(`^-\s+(.+?)\s+\(([^)]+)\):\s+(.+)$`)
	uploadedPathLineRe = regexp.MustCompile(`^-\s+([A-Za-z]:[\\/].+|/.+)$`)
	transcriptAngleURI = regexp.MustCompile(`(?i)<(file://[^<>]+)>`)
	transcriptBareURI  = regexp.MustCompile("(?i)file://[^\\s<>()\\[\\]\"'`]+")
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

// ParseRetryAttempt checks if a system/error text represents a transient "API error (attempt n)" or "API error (attempt n/m)".
func ParseRetryAttempt(text string) (attempt, maxAttempts int32, ok bool) {
	m := apiErrorAttemptRe.FindStringSubmatch(text)
	if len(m) != 3 {
		return 0, 0, false
	}
	a, err1 := strconv.Atoi(m[1])
	if err1 != nil || a <= 0 {
		return 0, 0, false
	}
	var b int
	if m[2] != "" {
		var err2 error
		b, err2 = strconv.Atoi(m[2])
		if err2 != nil || b <= 0 {
			return 0, 0, false
		}
	}
	return int32(a), int32(b), true
}

func formatTranscriptRetryText(attempt, maxAttempts int32) string {
	if maxAttempts > 0 {
		return fmt.Sprintf("正在自动重试 (%d/%d)...", attempt, maxAttempts)
	}
	return fmt.Sprintf("正在自动重试（第 %d 次）...", attempt)
}

func isTranscriptAgentOutputKind(k model.ItemKind) bool {
	switch k {
	case model.ItemKindMarkdown,
		model.ItemKindThinking,
		model.ItemKindToolCall,
		model.ItemKindFileDiff,
		model.ItemKindTerminalOutput,
		model.ItemKindArtifact,
		model.ItemKindSubagentSpawn:
		return true
	default:
		return false
	}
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

// FullTranscriptPath returns the sibling transcript_full.jsonl path for a compact transcript.jsonl path.
func FullTranscriptPath(compactPath string) string {
	return filepath.Join(filepath.Dir(compactPath), "transcript_full.jsonl")
}

const fullTranscriptTailWindowBytes int64 = 512 * 1024

type compactTruncProbe struct {
	Type            string          `json:"type"`
	StepIndex       *int64          `json:"step_index"`
	TruncatedFields json.RawMessage `json:"truncated_fields"`
}

type stepIndexProbe struct {
	StepIndex *int64 `json:"step_index"`
}

func isHydratableTruncatedField(field string) bool {
	f := strings.ToLower(strings.TrimSpace(field))
	if f == "" {
		return false
	}
	// Handle both top-level names ("content", "thinking") and dotted paths ("plannerResponse.response").
	if dot := strings.LastIndex(f, "."); dot >= 0 {
		f = f[dot+1:]
	}
	switch f {
	case "content", "response", "text", "thinking", "thought", "modifiedresponse":
		return true
	default:
		return false
	}
}

func truncatedFieldsHitText(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return false
	}
	var arr []string
	if json.Unmarshal(raw, &arr) == nil {
		for _, f := range arr {
			if isHydratableTruncatedField(f) {
				return true
			}
		}
		return false
	}
	var obj map[string]any
	if json.Unmarshal(raw, &obj) == nil {
		for k := range obj {
			if isHydratableTruncatedField(k) {
				return true
			}
		}
	}
	return false
}

// needsFullHydration returns (stepIndex, true) iff the compact JSONL line is a PLANNER_RESPONSE or USER_INPUT
// carrying a step_index whose user-visible text/thinking content was truncated in transcript.jsonl.
func needsFullHydration(line string) (int64, bool) {
	if !strings.Contains(line, `"step_index"`) {
		return 0, false
	}
	var probe compactTruncProbe
	if json.Unmarshal([]byte(line), &probe) != nil || probe.StepIndex == nil {
		return 0, false
	}
	typ := strings.ToUpper(strings.TrimSpace(probe.Type))
	if typ != "PLANNER_RESPONSE" && typ != "USER_INPUT" {
		return 0, false
	}
	if truncatedFieldsHitText(probe.TruncatedFields) || strings.Contains(line, "<truncated ") {
		return *probe.StepIndex, true
	}
	return 0, false
}

// lookupFullTranscriptLines resolves only the requested step_index entries from transcript_full.jsonl.
// When preferTail is true, it scans the last 512KB tail window first (reverse order) and falls back
// to a single early-stopping streaming scan only for any steps not found in the tail window.
func lookupFullTranscriptLines(fullPath string, wanted map[int64]bool, preferTail bool) map[int64]string {
	if len(wanted) == 0 {
		return nil
	}
	found := make(map[int64]string, len(wanted))
	if preferTail {
		if tailLines, err := readTranscriptTailLines(fullPath, fullTranscriptTailWindowBytes); err == nil {
			for i := len(tailLines) - 1; i >= 0; i-- {
				var p stepIndexProbe
				if json.Unmarshal(tailLines[i], &p) == nil && p.StepIndex != nil {
					si := *p.StepIndex
					if wanted[si] {
						if _, exists := found[si]; !exists {
							found[si] = string(tailLines[i])
							if len(found) == len(wanted) {
								return found
							}
						}
					}
				}
			}
		}
	}

	f, err := os.Open(fullPath)
	if err != nil {
		return found
	}
	defer f.Close()
	reader := bufio.NewReaderSize(f, 128*1024)
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(b)
		if len(trimmed) > 0 && trimmed[0] == '{' {
			var p stepIndexProbe
			if json.Unmarshal(trimmed, &p) == nil && p.StepIndex != nil {
				si := *p.StepIndex
				if wanted[si] {
					if _, exists := found[si]; !exists {
						found[si] = string(trimmed)
						if len(found) == len(wanted) {
							return found
						}
					}
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	return found
}

// ParsedTranscriptLine holds items and facts extracted from a single Antigravity transcript.jsonl line.
type ParsedTranscriptLine struct {
	Items       []model.Item
	RetryFact   *model.FactAttemptFailed
	UsageFact   *model.FactUsageObserved
	ContextFact *model.FactContextUsageUpdated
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
		// #459: GENERIC steps (async commands, scheduled timers, swarm_wait) are append-only log records
		// and NEVER drive session running state (LS RunState is the sole T1 truth source).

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

// TailTranscriptFromOffset reads newly appended lines starting at byte offset using ReadBytes (unlimited line size).
// Truncated PLANNER_RESPONSE/USER_INPUT lines are hydrated on demand from sibling transcript_full.jsonl
// while preserving compact lineNum for stable ItemIDs.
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
	type rawTailLine struct {
		lineNum   int
		trimmed   string
		stepIdx   int64
		needsFull bool
	}
	var batch []rawTailLine
	var wantedSteps map[int64]bool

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
				si, need := needsFullHydration(trimmed)
				if need {
					if wantedSteps == nil {
						wantedSteps = make(map[int64]bool)
					}
					wantedSteps[si] = true
				}
				batch = append(batch, rawTailLine{
					lineNum:   lineNum,
					trimmed:   trimmed,
					stepIdx:   si,
					needsFull: need,
				})
			}
		}
		if rErr != nil {
			break
		}
	}

	var fullLines map[int64]string
	if len(wantedSteps) > 0 {
		fullLines = lookupFullTranscriptLines(FullTranscriptPath(path), wantedSteps, true)
	}

	for _, entry := range batch {
		src := entry.trimmed
		if entry.needsFull {
			if fl, ok := fullLines[entry.stepIdx]; ok && fl != "" {
				src = fl
			}
		}
		p := ParseTranscriptLine(sid, accountID, convID, entry.lineNum, src)
		if len(p.Items) > 0 || p.RetryFact != nil || p.UsageFact != nil || p.ContextFact != nil {
			parsed = append(parsed, p)
		}
	}
	return parsed, cur
}

// ReadTranscriptPage reads a reverse-paginated slice of Items from transcript.jsonl
// using bufio.Reader.ReadBytes (safe for >4 MiB tool output lines; #400 #3).
// Only truncated PLANNER_RESPONSE/USER_INPUT items falling inside the requested page are
// hydrated on demand from sibling transcript_full.jsonl, preserving compact ItemIDs.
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

	type itemHydrateMeta struct {
		lineNum int
		stepIdx int64
	}
	sid := CanonicalSessionID(convID)
	var all []model.Item
	var pendingRetry *model.Item
	hydrateByItemIdx := make(map[int]itemHydrateMeta)

	flushPendingRetry := func(recovered bool) {
		if pendingRetry == nil {
			return
		}
		ri := *pendingRetry.RetryInfo
		ri.IsRetrying = false
		if recovered {
			ri.RecoveredAttempts = ri.RetryingAttempt
			pendingRetry.Status = model.ItemStatusCompleted
			pendingRetry.Text = fmt.Sprintf("已自动重试恢复（%d 次）", ri.RetryingAttempt)
		} else {
			pendingRetry.Status = model.ItemStatusFailed
			pendingRetry.Text = fmt.Sprintf("自动重试失败（共 %d 次）", ri.RetryingAttempt)
		}
		pendingRetry.RetryInfo = &ri
		all = append(all, *pendingRetry)
		pendingRetry = nil
	}

	reader := bufio.NewReaderSize(f, 128*1024)
	idx := 0
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := strings.TrimSpace(string(b))
		if trimmed != "" {
			idx++
			p := ParseTranscriptLine(sid, "antigravity/default", convID, idx, trimmed)
			if p.RetryFact != nil {
				ri := &model.StepRetryInfo{
					RetryingAttempt: p.RetryFact.Attempt,
					MaxAttempts:     p.RetryFact.MaxAttempts,
					LastError:       p.RetryFact.ErrorMessage,
					IsRetrying:      true,
				}
				txt := formatTranscriptRetryText(p.RetryFact.Attempt, p.RetryFact.MaxAttempts)
				if pendingRetry != nil {
					pendingRetry.RetryInfo = ri
					pendingRetry.Text = txt
					pendingRetry.UpdatedAtMs = p.RetryFact.TsMs
				} else {
					pendingRetry = &model.Item{
						ItemID:      p.RetryFact.ItemID,
						Kind:        model.ItemKindRetryNotice,
						Status:      model.ItemStatusInProgress,
						Text:        txt,
						RetryInfo:   ri,
						StartedAtMs: p.RetryFact.TsMs,
						UpdatedAtMs: p.RetryFact.TsMs,
					}
				}
			}
			if len(p.Items) > 0 {
				si, need := needsFullHydration(trimmed)
				for _, it := range p.Items {
					if pendingRetry != nil {
						if isTranscriptAgentOutputKind(it.Kind) {
							flushPendingRetry(true)
						} else if it.Kind == model.ItemKindUserMessage ||
							(it.Kind == model.ItemKindSystemNotice && it.Status == model.ItemStatusFailed) {
							flushPendingRetry(false)
						}
					}
					itemIdx := len(all)
					all = append(all, it)
					if need {
						hydrateByItemIdx[itemIdx] = itemHydrateMeta{lineNum: idx, stepIdx: si}
					}
				}
			}
		}
		if rErr != nil {
			break
		}
	}
	if pendingRetry != nil {
		all = append(all, *pendingRetry)
		pendingRetry = nil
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

	// Hydrate ONLY truncated entries that landed in the sliced page [start:end].
	var wantedSteps map[int64]bool
	var pageMetas []itemHydrateMeta
	seenLine := make(map[int]bool)
	for i := start; i < end; i++ {
		if meta, ok := hydrateByItemIdx[i]; ok {
			if wantedSteps == nil {
				wantedSteps = make(map[int64]bool)
			}
			wantedSteps[meta.stepIdx] = true
			if !seenLine[meta.lineNum] {
				seenLine[meta.lineNum] = true
				pageMetas = append(pageMetas, meta)
			}
		}
	}
	if len(wantedSteps) > 0 {
		preferTail := beforeCursor == ""
		fullLines := lookupFullTranscriptLines(FullTranscriptPath(path), wantedSteps, preferTail)
		if len(fullLines) > 0 {
			replacements := make(map[string]model.Item, len(pageMetas)*2)
			for _, meta := range pageMetas {
				if fl, ok := fullLines[meta.stepIdx]; ok && fl != "" {
					hp := ParseTranscriptLine(sid, "antigravity/default", convID, meta.lineNum, fl)
					for _, hit := range hp.Items {
						replacements[hit.ItemID] = hit
					}
				}
			}
			for i := range items {
				if rep, ok := replacements[items[i].ItemID]; ok {
					items[i] = rep
				}
			}
		}
	}

	if start > 0 {
		hasMore = true
		nextCursor = strconv.Itoa(start)
	}
	return items, hasMore, nextCursor
}

func extractRawFileURIs(text string) []string {
	if !strings.Contains(strings.ToLower(text), "file://") {
		return nil
	}
	var out []string
	for _, m := range transcriptAngleURI.FindAllStringSubmatch(text, -1) {
		if len(m) == 2 {
			out = append(out, m[1])
		}
	}
	for _, m := range transcriptBareURI.FindAllString(text, -1) {
		out = append(out, strings.TrimRight(m, ".,;"))
	}
	return out
}

// ScanTranscriptReferencedFiles streams transcript.jsonl (hydrating truncated PLANNER_RESPONSE/USER_INPUT
// lines from transcript_full.jsonl when needed) and extracts raw file:// links and user attachment paths (#557).
// Uses file mtime caching so repeated calls when unchanged perform zero transcript reads.
func ScanTranscriptReferencedFiles(brainDir, convID string, lastMtimeNs int64) (paths []string, newMtimeNs int64, scanned bool) {
	path := TranscriptPath(brainDir, convID)
	info, err := os.Stat(path)
	if err != nil {
		return nil, lastMtimeNs, false
	}
	mtimeNs := info.ModTime().UnixNano()
	if lastMtimeNs > 0 && mtimeNs == lastMtimeNs {
		return nil, mtimeNs, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, lastMtimeNs, false
	}
	defer f.Close()

	type candidateLine struct {
		lineNum   int
		trimmed   string
		stepIdx   int64
		needsFull bool
	}
	var candidates []candidateLine
	var wantedSteps map[int64]bool

	reader := bufio.NewReaderSize(f, 128*1024)
	idx := 0
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := strings.TrimSpace(string(b))
		if trimmed != "" {
			idx++
			hasPlanner := strings.Contains(trimmed, `"PLANNER_RESPONSE"`)
			hasUser := strings.Contains(trimmed, `"USER_INPUT"`)
			if hasPlanner || hasUser {
				si, need := needsFullHydration(trimmed)
				low := strings.ToLower(trimmed)
				mightHaveRef := need || strings.Contains(low, "file://") ||
					(hasUser && (strings.Contains(low, `"media"`) || strings.Contains(low, "attached local files") || strings.Contains(low, "uploaded")))
				if mightHaveRef {
					if need {
						if wantedSteps == nil {
							wantedSteps = make(map[int64]bool)
						}
						wantedSteps[si] = true
					}
					candidates = append(candidates, candidateLine{
						lineNum:   idx,
						trimmed:   trimmed,
						stepIdx:   si,
						needsFull: need,
					})
				}
			}
		}
		if rErr != nil {
			break
		}
	}

	var fullLines map[int64]string
	if len(wantedSteps) > 0 {
		fullLines = lookupFullTranscriptLines(FullTranscriptPath(path), wantedSteps, false)
	}

	sid := CanonicalSessionID(convID)
	seen := make(map[string]struct{})
	addPath := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		key := strings.ToLower(p)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		paths = append(paths, p)
	}

	for _, c := range candidates {
		src := c.trimmed
		if c.needsFull {
			if fl, ok := fullLines[c.stepIdx]; ok && fl != "" {
				src = fl
			}
		}
		parsed := ParseTranscriptLine(sid, "antigravity/default", convID, c.lineNum, src)
		for _, it := range parsed.Items {
			switch it.Kind {
			case model.ItemKindMarkdown:
				for _, u := range extractRawFileURIs(it.Text) {
					addPath(u)
				}
			case model.ItemKindUserMessage:
				for _, att := range it.Attachments {
					addPath(att.FilePath)
				}
				for _, u := range extractRawFileURIs(it.Text) {
					addPath(u)
				}
			case model.ItemKindArtifact:
				if it.Artifact != nil {
					addPath(it.Artifact.RelativePath)
				}
			}
		}
	}
	return paths, mtimeNs, true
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
