package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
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
	idx, markerLen := -1, 0
	for _, marker := range []string{"Attached local files:\n", "[用户上传的本地附件]\n"} {
		if i := strings.LastIndex(text, marker); i > idx && (i == 0 || text[i-1] == '\n') {
			idx, markerLen = i, len(marker)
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
			if name == "" || mt == "" || fp == "" {
				return text, nil
			}
			atts = append(atts, makeAttachmentRef(name, mt, fp))
		} else if m := uploadedPathLineRe.FindStringSubmatch(l); len(m) == 2 {
			fp := strings.TrimSpace(m[1])
			atts = append(atts, makeAttachmentRef(filepath.Base(fp), "", fp))
		} else {
			return text, nil
		}
	}
	if len(atts) == 0 {
		return text, nil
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

	source := strings.ToUpper(strings.TrimSpace(strField(raw, "source")))
	switch typ {
	case "CHECKPOINT", "COMPACTION", "CONTEXT_SUMMARY", "SYSTEM", "SYSTEM_MESSAGE":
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
		preview, truncated := model.TruncateUTF8(preview, 2048)
		out.Items = append(out.Items, model.Item{
			ItemID: callID, Kind: model.ItemKindToolCall, Status: model.ItemStatusCompleted,
			ToolCall:    &model.ToolCallData{ToolCallID: callID, ToolName: strField(raw, "toolName", "name"), ResultPreview: preview, Truncated: truncated},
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

		return out
	default:
		if source == "SYSTEM" {
			return out
		}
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

func (*Driver) CleanSnapshotItems(items []model.Item) []model.Item {
	clean := items[:0]
	for _, it := range items {
		text := strings.TrimSpace(it.Text)
		if it.Kind == model.ItemKindMarkdown && (strings.HasPrefix(text, "# Resuming from a compaction") || strings.HasPrefix(text, "<CONTEXT_SUMMARY>") || (strings.Contains(text, "[ARTIFACT:") && strings.Contains(text, "Path: file:///") && strings.Contains(text, "NOTE: The output was truncated"))) {
			continue
		}
		clean = append(clean, it)
	}
	clear(items[len(clean):])
	return clean
}
