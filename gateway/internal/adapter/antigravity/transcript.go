package antigravity

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

const (
	maxInlineBytes         = 64 * 1024
	maxSingleLineBytes     = 32 * 1024 * 1024 // 32 MiB hard safety cap per JSONL line
	hydrateTailWindowBytes = 256 * 1024       // ~256 KiB initial hot window
	hydrateTargetRecords   = 40               // ~40 records initial hot window
	olderPageInitialBytes  = 192 * 1024       // initial reverse read window
	olderPageMaxBytes      = 8 * 1024 * 1024  // 8 MiB window-doubling cap
	titleScanPrefixBytes   = 16 * 1024
	userInputProbeBytes    = 32 * 1024 // 32 KiB prefix scan for standalone subagent filter
	maxDiscoverySessions   = 100
)

var (
	pbtxtTitleRe         = regexp.MustCompile(`title\s*:\s*"((?:\\.|[^"\\])*)"`)
	userRequestTagRe     = regexp.MustCompile(`(?s)<USER_REQUEST>\s*(.*?)\s*</USER_REQUEST>`)
	additionalMetaTagRe  = regexp.MustCompile(`(?s)<ADDITIONAL_METADATA>.*?</ADDITIONAL_METADATA>`)
	userSettingsTagRe    = regexp.MustCompile(`(?s)<USER_SETTINGS_CHANGE>.*?</USER_SETTINGS_CHANGE>`)
)

// ExtractUserRequestText prefers the inner body of <USER_REQUEST>...</USER_REQUEST>,
// and otherwise strips Antigravity wrapper tags (<ADDITIONAL_METADATA>, <USER_SETTINGS_CHANGE>).
func ExtractUserRequestText(raw string) string {
	if m := userRequestTagRe.FindStringSubmatch(raw); len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	cleaned := additionalMetaTagRe.ReplaceAllString(raw, "")
	cleaned = userSettingsTagRe.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

// InferActiveRunStartedAtMs scans at most the last 256 KiB of transcriptPath to infer
// when the currently active run began so mobile elapsed timers match desktop wall-clock time.
func InferActiveRunStartedAtMs(transcriptPath string, isChild bool) int64 {
	if strings.TrimSpace(transcriptPath) == "" {
		return 0
	}
	tp := PreferFullTranscriptPath(transcriptPath)
	f, err := os.Open(tp)
	if err != nil {
		return 0
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() || info.Size() == 0 {
		return 0
	}
	var startOff int64
	if info.Size() > hydrateTailWindowBytes {
		startOff = info.Size() - hydrateTailWindowBytes
	}
	if startOff > 0 {
		if _, err := f.Seek(startOff, io.SeekStart); err != nil {
			return 0
		}
	}
	br := bufio.NewReaderSize(f, 64*1024)
	if startOff > 0 {
		// Discard partial leading line after mid-file seek.
		_, _ = br.ReadBytes('\n')
	}

	var lastUserInputMs int64
	var lastSystemWakeMs int64
	var lastFinalReplyMs int64
	var firstStepAfterFinalMs int64

	for {
		line, rErr := br.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var rec struct {
				Type      string            `json:"type"`
				CreatedAt string            `json:"created_at"`
				Timestamp string            `json:"timestamp"`
				Content   json.RawMessage   `json:"content"`
				Response  string            `json:"response"`
				ToolCalls []json.RawMessage `json:"tool_calls"`
			}
			if json.Unmarshal(trimmed, &rec) == nil {
				tsMs := parseRFC3339Ms(rec.CreatedAt)
				if tsMs == 0 {
					tsMs = parseRFC3339Ms(rec.Timestamp)
				}
				if tsMs > 0 {
					typ := strings.ToUpper(strings.TrimSpace(rec.Type))
					switch typ {
					case "USER_INPUT":
						lastUserInputMs = tsMs
						if lastFinalReplyMs > 0 && firstStepAfterFinalMs == 0 {
							firstStepAfterFinalMs = tsMs
						}
					case "SYSTEM_MESSAGE", "EPHEMERAL_MESSAGE", "SWARM_MESSAGE":
						lastSystemWakeMs = tsMs
						if lastFinalReplyMs > 0 && firstStepAfterFinalMs == 0 {
							firstStepAfterFinalMs = tsMs
						}
					case "PLANNER_RESPONSE":
						hasText := strings.TrimSpace(rec.Response) != "" ||
							strings.TrimSpace(decodeContentString(rec.Content)) != ""
						if len(rec.ToolCalls) == 0 && hasText {
							lastFinalReplyMs = tsMs
							firstStepAfterFinalMs = 0
						} else if lastFinalReplyMs > 0 && firstStepAfterFinalMs == 0 {
							firstStepAfterFinalMs = tsMs
						}
					default:
						if lastFinalReplyMs > 0 && firstStepAfterFinalMs == 0 {
							firstStepAfterFinalMs = tsMs
						}
					}
				}
			}
		}
		if rErr != nil {
			break
		}
	}

	var res int64
	if isChild {
		res = lastUserInputMs
		if lastSystemWakeMs > res {
			res = lastSystemWakeMs
		}
	} else {
		if lastUserInputMs >= lastFinalReplyMs && lastUserInputMs > 0 {
			res = lastUserInputMs
		} else if firstStepAfterFinalMs > 0 {
			res = firstStepAfterFinalMs
		} else if lastFinalReplyMs == 0 && lastSystemWakeMs > 0 {
			res = lastSystemWakeMs
		}
	}

	nowMs := time.Now().UnixMilli()
	if res > nowMs {
		res = nowMs
	}
	return res
}

// truncateUTF8Bytes truncates s to at most maxBytes without splitting a multi-byte UTF-8 rune.
func truncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// readCompleteLinesFromReader reads complete newline-terminated lines from r starting at baseOffset,
// capping individual lines at maxSingleLineBytes to prevent OOM.
type indexedLine struct {
	startOffset int64
	endOffset   int64
	raw         []byte
}

func readCompleteLines(r io.Reader, baseOffset int64) (lines []indexedLine, consumedBytes int64, err error) {
	br := bufio.NewReaderSize(r, 64*1024)
	pos := baseOffset
	for {
		chunk, readErr := br.ReadBytes('\n')
		if len(chunk) > 0 {
			if chunk[len(chunk)-1] != '\n' {
				// Partial trailing line without newline: do not consume.
				break
			}
			lineStart := pos
			pos += int64(len(chunk))
			consumedBytes += int64(len(chunk))
			if len(chunk) <= maxSingleLineBytes {
				trimmed := bytes.TrimSpace(chunk)
				if len(trimmed) > 0 {
					cp := make([]byte, len(trimmed))
					copy(cp, trimmed)
					lines = append(lines, indexedLine{
						startOffset: lineStart,
						endOffset:   pos,
						raw:         cp,
					})
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return lines, consumedBytes, readErr
		}
	}
	return lines, consumedBytes, nil
}

func isGenericJSONLLine(raw []byte) bool {
	var probe struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(probe.Type), "GENERIC")
}

// TailWindowResult describes the hot window loaded during initial lazy hydration.
type TailWindowResult struct {
	Lines         [][]byte
	ForwardOffset int64
	OldestOffset  int64
	HasMore       bool
}

// OlderPageResult holds one reverse-paginated page of cold historical Items.
type OlderPageResult struct {
	Items      []*conduitv2.Item
	HasMore    bool
	NextOffset int64
}

// TranscriptTailer incrementally reads complete JSONL lines from a transcript.jsonl file,
// and maintains a FIFO queue of pending tool calls so GENERIC outputs backfill in order.
type TranscriptTailer struct {
	mu           sync.Mutex
	path         string
	offset       int64
	pendingTools []*conduitv2.Item
	totalUsage   *conduitv2.UsageMetrics
	lastModel    string
}

func NewTranscriptTailer(path string) *TranscriptTailer {
	return &TranscriptTailer{
		path:       path,
		totalUsage: &conduitv2.UsageMetrics{},
	}
}

func (t *TranscriptTailer) Path() string { return t.path }

func (t *TranscriptTailer) CurrentOffset() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.offset
}

func (t *TranscriptTailer) SetOffset(off int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.offset = off
}

func (t *TranscriptTailer) UsageAndModel() (*conduitv2.UsageMetrics, string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.totalUsage == nil {
		return nil, t.lastModel
	}
	cp := proto.Clone(t.totalUsage).(*conduitv2.UsageMetrics)
	return cp, t.lastModel
}

// ReadTailWindow reads the trailing hot window (up to targetRecords, starting from maxBytes and
// expanding if needed to satisfy the non-GENERIC line-start boundary invariant).
func (t *TranscriptTailer) ReadTailWindow(maxBytes int64, targetRecords int) (*TailWindowResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	f, err := os.Open(t.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	fileSize := info.Size()
	if fileSize == 0 {
		t.offset = 0
		return &TailWindowResult{}, nil
	}

	if maxBytes <= 0 {
		maxBytes = hydrateTailWindowBytes
	}
	if targetRecords <= 0 {
		targetRecords = hydrateTargetRecords
	}

	window := maxBytes
	for {
		startPos := int64(0)
		if fileSize > window {
			startPos = fileSize - window
		}
		sr := io.NewSectionReader(f, startPos, fileSize-startPos)
		readStart := startPos
		if startPos > 0 {
			// Skip leading partial line after seeking into the middle of the file.
			br := bufio.NewReaderSize(sr, 64*1024)
			discarded, err := br.ReadBytes('\n')
			if err != nil && err != io.EOF {
				return nil, err
			}
			readStart += int64(len(discarded))
			if len(discarded) == 0 || discarded[len(discarded)-1] != '\n' {
				// Entire window was a single line without newline; double window.
				if startPos == 0 || window >= olderPageMaxBytes {
					t.offset = fileSize
					return &TailWindowResult{ForwardOffset: fileSize, OldestOffset: 0, HasMore: false}, nil
				}
				window *= 2
				continue
			}
			sr = io.NewSectionReader(f, readStart, fileSize-readStart)
		}

		allLines, consumed, err := readCompleteLines(sr, readStart)
		if err != nil {
			return nil, err
		}
		forwardOff := readStart + consumed

		if len(allLines) == 0 {
			if startPos > 0 && window < olderPageMaxBytes {
				window *= 2
				continue
			}
			t.offset = forwardOff
			return &TailWindowResult{ForwardOffset: forwardOff, OldestOffset: startPos, HasMore: startPos > 0}, nil
		}

		// Select the last targetRecords lines.
		cutIdx := 0
		if len(allLines) > targetRecords {
			cutIdx = len(allLines) - targetRecords
		}
		// Enforce non-GENERIC boundary invariant: walk backwards until allLines[cutIdx] is not GENERIC.
		for cutIdx > 0 && isGenericJSONLLine(allLines[cutIdx].raw) {
			cutIdx--
		}
		if cutIdx == 0 && isGenericJSONLLine(allLines[0].raw) && startPos > 0 && window < olderPageMaxBytes {
			window *= 2
			continue
		}

		selected := allLines[cutIdx:]
		rawLines := make([][]byte, len(selected))
		for i, il := range selected {
			rawLines[i] = il.raw
		}
		oldestOff := selected[0].startOffset
		t.offset = forwardOff
		return &TailWindowResult{
			Lines:         rawLines,
			ForwardOffset: forwardOff,
			OldestOffset:  oldestOff,
			HasMore:       oldestOff > 0,
		}, nil
	}
}

// ReadOlderPage reads one reverse-paginated page strictly before beforeOffset, using
// window doubling up to olderPageMaxBytes and aligning the page start to a non-GENERIC line.
// Returned Items are folded and ordered chronologically (oldest first).
func ReadOlderPage(path, sessionID string, beforeOffset int64, limit int, putBlob blobPutFunc) (*OlderPageResult, error) {
	if beforeOffset <= 0 {
		return &OlderPageResult{HasMore: false, NextOffset: 0}, nil
	}
	if limit <= 0 {
		limit = 40
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if beforeOffset > info.Size() {
		beforeOffset = info.Size()
	}
	if beforeOffset <= 0 {
		return &OlderPageResult{HasMore: false, NextOffset: 0}, nil
	}

	window := int64(olderPageInitialBytes)
	var selected []indexedLine
	var nextOffset int64

	for {
		startPos := int64(0)
		if beforeOffset > window {
			startPos = beforeOffset - window
		}
		readStart := startPos
		sr := io.NewSectionReader(f, startPos, beforeOffset-startPos)
		if startPos > 0 {
			br := bufio.NewReaderSize(sr, 64*1024)
			discarded, err := br.ReadBytes('\n')
			if err != nil && err != io.EOF {
				return nil, err
			}
			readStart += int64(len(discarded))
			if len(discarded) == 0 || discarded[len(discarded)-1] != '\n' {
				if window >= olderPageMaxBytes {
					// Single oversized line > 8 MiB: force strict progress to startPos to prevent infinite loop.
					nextOffset = startPos
					break
				}
				window *= 2
				continue
			}
			sr = io.NewSectionReader(f, readStart, beforeOffset-readStart)
		}

		allLines, _, err := readCompleteLines(sr, readStart)
		if err != nil {
			return nil, err
		}
		if len(allLines) == 0 {
			if startPos > 0 && window < olderPageMaxBytes {
				window *= 2
				continue
			}
			nextOffset = startPos
			break
		}

		// Need enough lines or we reached start of file.
		if len(allLines) < limit && startPos > 0 && window < olderPageMaxBytes {
			window *= 2
			continue
		}

		cutIdx := 0
		if len(allLines) > limit {
			cutIdx = len(allLines) - limit
		}
		for cutIdx > 0 && isGenericJSONLLine(allLines[cutIdx].raw) {
			cutIdx--
		}
		if cutIdx == 0 && isGenericJSONLLine(allLines[0].raw) && startPos > 0 && window < olderPageMaxBytes {
			window *= 2
			continue
		}

		selected = allLines[cutIdx:]
		nextOffset = selected[0].startOffset
		break
	}

	// Enforce strict progress invariant: nextOffset must strictly decrease.
	if nextOffset >= beforeOffset {
		nextOffset = 0
	}

	// Parse with an isolated temporary tailer and fold backfilled GENERIC tool outputs cleanly.
	tmpTailer := NewTranscriptTailer(path)
	var items []*conduitv2.Item
	idxByID := make(map[string]int)

	for _, il := range selected {
		evs, err := ParseTranscriptLineWithState(sessionID, il.raw, tmpTailer, putBlob)
		if err != nil {
			continue
		}
		for _, ev := range evs {
			var item *conduitv2.Item
			switch p := ev.Payload.(type) {
			case *conduitv2.SessionEvent_ItemCompleted:
				if p.ItemCompleted != nil {
					item = p.ItemCompleted.Item
				}
			case *conduitv2.SessionEvent_ItemStarted:
				if p.ItemStarted != nil {
					item = p.ItemStarted.Item
				}
			case *conduitv2.SessionEvent_Extension:
				if p.Extension != nil && p.Extension.FallbackMarkdown != "" {
					item = &conduitv2.Item{
						ItemId:      ev.ItemId,
						Kind:        conduitv2.ItemKind_ITEM_KIND_SYSTEM_NOTICE,
						Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
						Text:        p.Extension.FallbackMarkdown,
						StartedAtMs: ev.TsMs,
						UpdatedAtMs: ev.TsMs,
					}
				}
			}
			if item == nil {
				continue
			}
			// Cold historical items carry last_seq = 0 so they never collide with live seq tracking.
			item.LastSeq = 0
			if idx, ok := idxByID[item.ItemId]; ok {
				items[idx] = item
			} else {
				idxByID[item.ItemId] = len(items)
				items = append(items, item)
			}
		}
	}

	return &OlderPageResult{
		Items:      items,
		HasMore:    nextOffset > 0,
		NextOffset: nextOffset,
	}, nil
}

// ReadNewLines reads only complete newline-terminated lines appended since the previous call.
func (t *TranscriptTailer) ReadNewLines() ([][]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	f, err := os.Open(t.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() < t.offset {
		t.offset = 0
	}
	if info.Size() == t.offset {
		return nil, nil
	}

	sr := io.NewSectionReader(f, t.offset, info.Size()-t.offset)
	indexed, consumed, err := readCompleteLines(sr, t.offset)
	if err != nil {
		return nil, err
	}
	t.offset += consumed

	out := make([][]byte, len(indexed))
	for i, il := range indexed {
		out[i] = il.raw
	}
	return out, nil
}

// realTranscriptRecord represents the actual Antigravity 2.0 transcript.jsonl schema.
type realTranscriptRecord struct {
	StepIndex       *int            `json:"step_index"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Status          string          `json:"status"`
	CreatedAt       string          `json:"created_at"`
	Model           string          `json:"model"`
	InputTokens     int64           `json:"input_tokens"`
	CacheReadTokens int64           `json:"cache_read_tokens"`
	OutputTokens    int64           `json:"output_tokens"`
	Thinking        string          `json:"thinking"`
	Content         json.RawMessage `json:"content"`
	Error           string          `json:"error"`
	ToolCalls       []struct {
		ID   string          `json:"id"`
		Name string          `json:"name"`
		Args json.RawMessage `json:"args"`
	} `json:"tool_calls"`
}

func decodeContentString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return s
	}
	var parts []map[string]any
	if err := json.Unmarshal(trimmed, &parts); err == nil {
		var sb strings.Builder
		for _, p := range parts {
			if t, ok := p["text"].(string); ok {
				sb.WriteString(t)
			}
		}
		return sb.String()
	}
	return string(trimmed)
}

// ParseTranscriptLine converts one Antigravity transcript.jsonl record into normalized L1 SessionEvents.
func ParseTranscriptLine(sessionID string, line []byte) ([]*conduitv2.SessionEvent, error) {
	return ParseTranscriptLineWithState(sessionID, line, nil, nil)
}

type blobPutFunc func(sessionID, mimeType string, data []byte) (string, error)

// ParseTranscriptLineWithState parses a transcript line while updating optional tailer state
// (token usage, model name, and FIFO backfilling of recent tool_call results from GENERIC records).
func ParseTranscriptLineWithState(sessionID string, line []byte, tailer *TranscriptTailer, putBlob blobPutFunc) ([]*conduitv2.SessionEvent, error) {
	var realRec realTranscriptRecord
	if err := json.Unmarshal(line, &realRec); err != nil {
		return nil, err
	}

	upperType := strings.ToUpper(strings.TrimSpace(realRec.Type))
	if realRec.StepIndex != nil || upperType == "USER_INPUT" || upperType == "PLANNER_RESPONSE" ||
		upperType == "GENERIC" || upperType == "SYSTEM_MESSAGE" || upperType == "ERROR_MESSAGE" || upperType == "CHECKPOINT" {
		return parseRealAntigravityRecord(sessionID, &realRec, tailer, putBlob), nil
	}

	return parseLegacyTranscriptLine(sessionID, line)
}

func parseRealAntigravityRecord(sessionID string, rec *realTranscriptRecord, tailer *TranscriptTailer, putBlob blobPutFunc) []*conduitv2.SessionEvent {
	upperType := strings.ToUpper(strings.TrimSpace(rec.Type))
	if upperType == "SYSTEM_MESSAGE" || upperType == "CHECKPOINT" {
		return nil
	}

	stepIdx := 0
	if rec.StepIndex != nil {
		stepIdx = *rec.StepIndex
	}
	tsMs := parseRFC3339Ms(rec.CreatedAt)
	if tsMs == 0 {
		tsMs = time.Now().UnixMilli()
	}
	contentStr := decodeContentString(rec.Content)

	switch upperType {
	case "USER_INPUT":
		if tailer != nil {
			tailer.mu.Lock()
			tailer.pendingTools = nil
			tailer.mu.Unlock()
		}
		rawText := ExtractUserRequestText(contentStr)
		text, attachments := ExtractUserAttachments(rawText)
		if text == "" && len(attachments) == 0 {
			return nil
		}
		itemID := fmt.Sprintf("step-%d-user", stepIdx)
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, "", itemID, tsMs, &conduitv2.Item{
			ItemId:      itemID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			Text:        text,
			Attachments: attachments,
			StartedAtMs: tsMs,
			UpdatedAtMs: tsMs,
		})}

	case "PLANNER_RESPONSE":
		if tailer != nil {
			tailer.mu.Lock()
			if rec.Model != "" {
				tailer.lastModel = rec.Model
			}
			if tailer.totalUsage == nil {
				tailer.totalUsage = &conduitv2.UsageMetrics{}
			}
			tailer.totalUsage.InputTokens += rec.InputTokens
			tailer.totalUsage.CachedInputTokens += rec.CacheReadTokens
			tailer.totalUsage.OutputTokens += rec.OutputTokens
			tailer.mu.Unlock()
		}

		var out []*conduitv2.SessionEvent
		if strings.TrimSpace(rec.Thinking) != "" {
			itemID := fmt.Sprintf("step-%d-thinking", stepIdx)
			out = append(out, completedItemEvent(sessionID, "", itemID, tsMs, &conduitv2.Item{
				ItemId:      itemID,
				Kind:        conduitv2.ItemKind_ITEM_KIND_THINKING,
				Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
				Text:        rec.Thinking,
				StartedAtMs: tsMs,
				UpdatedAtMs: tsMs,
			}))
		}

		for i, tc := range rec.ToolCalls {
			itemID := fmt.Sprintf("step-%d-tool-%d", stepIdx, i)
			tcID := tc.ID
			if tcID == "" {
				tcID = itemID
			}
			argsStr := strings.TrimSpace(string(tc.Args))
			if argsStr == "" || argsStr == "null" {
				argsStr = "{}"
			}
			toolItem := &conduitv2.Item{
				ItemId:      itemID,
				Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
				Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
				StartedAtMs: tsMs,
				UpdatedAtMs: tsMs,
				ToolCall: &conduitv2.ToolCallData{
					ToolCallId: tcID,
					ToolName:   tc.Name,
					ArgsJson:   truncateString(argsStr, maxInlineBytes),
				},
			}
			if tailer != nil {
				tailer.mu.Lock()
				tailer.pendingTools = append(tailer.pendingTools, toolItem)
				tailer.mu.Unlock()
			}
			out = append(out, completedItemEvent(sessionID, "", itemID, tsMs, toolItem))
		}

		if strings.TrimSpace(contentStr) != "" {
			itemID := fmt.Sprintf("step-%d-markdown", stepIdx)
			out = append(out, completedItemEvent(sessionID, "", itemID, tsMs, &conduitv2.Item{
				ItemId:      itemID,
				Kind:        conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
				Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
				Text:        contentStr,
				StartedAtMs: tsMs,
				UpdatedAtMs: tsMs,
			}))
		}
		return out

	case "GENERIC":
		errMsg := strings.TrimSpace(rec.Error)
		if strings.TrimSpace(contentStr) == "" && errMsg == "" {
			return nil
		}
		preview := contentStr
		truncated := false
		blobID := ""
		if len(contentStr) > maxInlineBytes {
			if putBlob != nil {
				blobID, _ = putBlob(sessionID, "text/plain", []byte(contentStr))
			}
			preview = truncateUTF8Bytes(contentStr, maxInlineBytes)
			truncated = true
		}

		status := conduitv2.ItemStatus_ITEM_STATUS_COMPLETED
		if errMsg != "" {
			status = conduitv2.ItemStatus_ITEM_STATUS_FAILED
		}

		// FIFO backfill into the oldest pending TOOL_CALL from the current turn.
		var targetItem *conduitv2.Item
		if tailer != nil {
			tailer.mu.Lock()
			if len(tailer.pendingTools) > 0 {
				targetItem = tailer.pendingTools[0]
				tailer.pendingTools = tailer.pendingTools[1:]
			}
			tailer.mu.Unlock()
		}
		if targetItem != nil && targetItem.ToolCall != nil {
			updated := &conduitv2.Item{
				ItemId:      targetItem.ItemId,
				Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
				Status:      status,
				StartedAtMs: targetItem.StartedAtMs,
				UpdatedAtMs: tsMs,
				ToolCall: &conduitv2.ToolCallData{
					ToolCallId:    targetItem.ToolCall.ToolCallId,
					ToolName:      targetItem.ToolCall.ToolName,
					ArgsJson:      targetItem.ToolCall.ArgsJson,
					ResultPreview: preview,
					ResultBlobId:  blobID,
					Truncated:     truncated,
					ErrorMessage:  errMsg,
				},
			}
			return []*conduitv2.SessionEvent{completedItemEvent(sessionID, "", updated.ItemId, tsMs, updated)}
		}

		itemID := fmt.Sprintf("step-%d-tool-output", stepIdx)
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, "", itemID, tsMs, &conduitv2.Item{
			ItemId:      itemID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
			Status:      status,
			StartedAtMs: tsMs,
			UpdatedAtMs: tsMs,
			ToolCall: &conduitv2.ToolCallData{
				ToolCallId:    itemID,
				ToolName:      "tool_output",
				ResultPreview: preview,
				ResultBlobId:  blobID,
				Truncated:     truncated,
				ErrorMessage:  errMsg,
			},
		})}

	case "ERROR_MESSAGE":
		errText := strings.TrimSpace(contentStr)
		if errText == "" {
			errText = strings.TrimSpace(rec.Error)
		}
		if errText == "" {
			errText = "Unknown error"
		}
		itemID := fmt.Sprintf("step-%d-error", stepIdx)
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, "", itemID, tsMs, &conduitv2.Item{
			ItemId:      itemID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_SYSTEM_NOTICE,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_FAILED,
			Text:        errText,
			StartedAtMs: tsMs,
			UpdatedAtMs: tsMs,
		})}

	default:
		return nil
	}
}

func parseLegacyTranscriptLine(sessionID string, line []byte) ([]*conduitv2.SessionEvent, error) {
	var rec map[string]any
	if err := json.Unmarshal(line, &rec); err != nil {
		return nil, err
	}

	now := time.Now().UnixMilli()
	if ts, ok := rec["ts_ms"].(float64); ok && ts > 0 {
		now = int64(ts)
	}
	recType := strings.ToLower(stringField(rec, "type", "kind", "event"))
	role := strings.ToLower(stringField(rec, "role", "author"))
	turnID := stringField(rec, "turn_id", "turnId")
	itemID := stringField(rec, "item_id", "itemId", "id")
	if itemID == "" {
		itemID = "tr-" + uuid.NewString()[:8]
	}

	if role == "user" || recType == "user" || recType == "user_message" {
		text := ExtractUserRequestText(extractText(rec))
		if text == "" {
			return nil, nil
		}
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, turnID, itemID, now, &conduitv2.Item{
			ItemId:      itemID,
			TurnId:      turnID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			Text:        text,
			StartedAtMs: now,
			UpdatedAtMs: now,
		})}, nil
	}

	if recType == "thinking" || recType == "thought" {
		text := extractText(rec)
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, turnID, itemID, now, &conduitv2.Item{
			ItemId:      itemID,
			TurnId:      turnID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_THINKING,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			Text:        text,
			StartedAtMs: now,
			UpdatedAtMs: now,
		})}, nil
	}

	if recType == "tool_call" || recType == "tool_use" || recType == "toolcall" {
		toolName := stringField(rec, "tool_name", "toolName", "name")
		toolCallID := stringField(rec, "tool_call_id", "toolCallId", "call_id")
		if toolCallID == "" {
			toolCallID = itemID
		}
		argsJSON := marshalField(rec, "args", "arguments", "input")
		return []*conduitv2.SessionEvent{{
			SchemaVersion: 1,
			SessionId:     sessionID,
			TsMs:          now,
			TurnId:        turnID,
			ItemId:        itemID,
			Payload: &conduitv2.SessionEvent_ItemStarted{
				ItemStarted: &conduitv2.ItemStartedEvent{
					Item: &conduitv2.Item{
						ItemId:      itemID,
						TurnId:      turnID,
						Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
						Status:      conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
						StartedAtMs: now,
						ToolCall: &conduitv2.ToolCallData{
							ToolCallId: toolCallID,
							ToolName:   toolName,
							ArgsJson:   argsJSON,
						},
					},
				},
			},
		}}, nil
	}

	if recType == "tool_result" || recType == "toolresult" {
		toolName := stringField(rec, "tool_name", "toolName", "name")
		toolCallID := stringField(rec, "tool_call_id", "toolCallId", "call_id")
		if toolCallID == "" {
			toolCallID = itemID
		}
		preview := extractText(rec)
		if preview == "" {
			preview = marshalField(rec, "result", "output")
		}
		truncated := false
		if len(preview) > maxInlineBytes {
			preview = truncateUTF8Bytes(preview, maxInlineBytes)
			truncated = true
		}
		errMsg := stringField(rec, "error", "error_message")
		status := conduitv2.ItemStatus_ITEM_STATUS_COMPLETED
		if errMsg != "" {
			status = conduitv2.ItemStatus_ITEM_STATUS_FAILED
		}
		return []*conduitv2.SessionEvent{completedItemEvent(sessionID, turnID, itemID, now, &conduitv2.Item{
			ItemId:      itemID,
			TurnId:      turnID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
			Status:      status,
			StartedAtMs: now,
			UpdatedAtMs: now,
			ToolCall: &conduitv2.ToolCallData{
				ToolCallId:    toolCallID,
				ToolName:      toolName,
				ResultPreview: preview,
				Truncated:     truncated,
				ErrorMessage:  errMsg,
			},
		})}, nil
	}

	if role == "assistant" || role == "model" || recType == "assistant" || recType == "markdown" || recType == "message" {
		text := extractText(rec)
		if text != "" {
			return []*conduitv2.SessionEvent{completedItemEvent(sessionID, turnID, itemID, now, &conduitv2.Item{
				ItemId:      itemID,
				TurnId:      turnID,
				Kind:        conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
				Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
				Text:        text,
				StartedAtMs: now,
				UpdatedAtMs: now,
			})}, nil
		}
	}

	fallback := fmt.Sprintf("`[antigravity:%s]` %s", recType, truncateString(string(line), 240))
	return []*conduitv2.SessionEvent{{
		SchemaVersion: 1,
		SessionId:     sessionID,
		TsMs:          now,
		TurnId:        turnID,
		ItemId:        itemID,
		Payload: &conduitv2.SessionEvent_Extension{
			Extension: &conduitv2.ExtensionEvent{
				Namespace:        "ext.antigravity.transcript",
				EventName:        recType,
				PayloadJson:      truncateString(string(line), maxInlineBytes),
				FallbackMarkdown: fallback,
			},
		},
	}}, nil
}

// ReadAnnotationTitle extracts the user-facing title from ~/.gemini/antigravity/annotations/<uuid>.pbtxt.
func ReadAnnotationTitle(annotationsDir, convID string) string {
	if annotationsDir == "" || convID == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(annotationsDir, convID+".pbtxt"))
	if err != nil {
		return ""
	}
	m := pbtxtTitleRe.FindSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	unquoted, err := strconv.Unquote(`"` + string(m[1]) + `"`)
	if err != nil {
		return string(m[1])
	}
	return strings.TrimSpace(unquoted)
}

// ExtractTitleFromTranscriptPrefix reads at most the first 16 KiB of transcript.jsonl to
// grab the first USER_INPUT line (with <USER_REQUEST> extraction) as a lightweight title.
func ExtractTitleFromTranscriptPrefix(transcriptPath string) string {
	f, err := os.Open(transcriptPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	buf := make([]byte, titleScanPrefixBytes)
	n, _ := f.Read(buf)
	if n <= 0 {
		return ""
	}
	lines, _, _ := readCompleteLines(bytes.NewReader(buf[:n]), 0)
	for _, il := range lines {
		var rec realTranscriptRecord
		if err := json.Unmarshal(il.raw, &rec); err != nil {
			continue
		}
		if strings.EqualFold(rec.Type, "USER_INPUT") {
			text := ExtractUserRequestText(decodeContentString(rec.Content))
			if text != "" {
				firstLine := strings.SplitN(text, "\n", 2)[0]
				return truncateRunes(firstLine, 60)
			}
		}
	}
	return ""
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

type discoveredBrainSession struct {
	ConvID         string
	TranscriptPath string
	ArtifactDir    string
	Title          string
	UpdatedAtMs    int64
}

// PreferFullTranscriptPath returns sibling transcript_full.jsonl when present,
// avoiding Antigravity's compact transcript.jsonl (<truncated N bytes>) placeholders.
func PreferFullTranscriptPath(path string) string {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return ""
	}
	clean := filepath.Clean(trimmed)
	if strings.EqualFold(filepath.Base(clean), "transcript_full.jsonl") {
		return clean
	}
	fullCandidate := filepath.Join(filepath.Dir(clean), "transcript_full.jsonl")
	if info, err := os.Stat(fullCandidate); err == nil && !info.IsDir() {
		return fullCandidate
	}
	return clean
}

// HasUserInputInPrefix checks whether transcript.jsonl contains at least one USER_INPUT
// record within its first maxBytes bytes (default 32 KiB). Used to distinguish real
// top-level user conversations from swarm/subagent transcripts in standalone mode.
func HasUserInputInPrefix(transcriptPath string, maxBytes int) bool {
	if transcriptPath == "" {
		return false
	}
	if maxBytes <= 0 {
		maxBytes = userInputProbeBytes
	}
	f, err := os.Open(transcriptPath)
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, maxBytes)
	n, _ := f.Read(buf)
	if n <= 0 {
		return false
	}
	lines, _, _ := readCompleteLines(bytes.NewReader(buf[:n]), 0)
	for _, il := range lines {
		var rec realTranscriptRecord
		if err := json.Unmarshal(il.raw, &rec); err != nil {
			continue
		}
		if strings.EqualFold(rec.Type, "USER_INPUT") {
			return true
		}
	}
	return false
}

// ScanLocalBrainSessions performs a fast (<50ms) metadata-only scan of brain/<uuid>/.system_generated/logs/transcript[_full].jsonl,
// skipping likely subagent directories that lack both annotations/<uuid>.pbtxt and a USER_INPUT record in the first 32 KiB.
func ScanLocalBrainSessions(brainDir, annotationsDir string, maxCount int) []discoveredBrainSession {
	if brainDir == "" {
		return nil
	}
	if maxCount <= 0 {
		maxCount = maxDiscoverySessions
	}
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}

	var found []discoveredBrainSession
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		convID := e.Name()
		tp := PreferFullTranscriptPath(filepath.Join(brainDir, convID, ".system_generated", "logs", "transcript.jsonl"))
		info, err := os.Stat(tp)
		if err != nil || info.IsDir() {
			continue
		}
		annTitle := ReadAnnotationTitle(annotationsDir, convID)
		if annTitle == "" && !HasUserInputInPrefix(tp, userInputProbeBytes) {
			// Skip subagent/system transcripts that have neither user annotation nor USER_INPUT.
			continue
		}
		found = append(found, discoveredBrainSession{
			ConvID:         convID,
			TranscriptPath: tp,
			ArtifactDir:    filepath.Join(brainDir, convID),
			Title:          annTitle,
			UpdatedAtMs:    info.ModTime().UnixMilli(),
		})
	}

	sort.Slice(found, func(i, j int) bool {
		return found[i].UpdatedAtMs > found[j].UpdatedAtMs
	})
	if len(found) > maxCount {
		found = found[:maxCount]
	}

	for i := range found {
		if found[i].Title == "" {
			found[i].Title = ExtractTitleFromTranscriptPrefix(found[i].TranscriptPath)
		}
		if found[i].Title == "" {
			found[i].Title = "Antigravity " + truncateRunes(found[i].ConvID, 8)
		}
	}
	return found
}

// syncTranscript reads newly appended lines under the per-session mutex, persists the updated
// forward cursor, and returns true if a completed final PLANNER_RESPONSE (no tool_calls) was seen.
func (a *Adapter) syncTranscript(sessionID, transcriptPath string) bool {
	if a.sink == nil || transcriptPath == "" {
		return false
	}
	sessMu := a.sessionLock(sessionID)
	sessMu.Lock()
	defer sessMu.Unlock()
	return a.syncTranscriptLocked(sessionID, transcriptPath)
}

// syncTranscriptLocked assumes the caller already holds a.sessionLock(sessionID).
func (a *Adapter) syncTranscriptLocked(sessionID, transcriptPath string) bool {
	if a.sink == nil || transcriptPath == "" {
		return false
	}
	transcriptPath = PreferFullTranscriptPath(transcriptPath)

	a.mu.Lock()
	tailer, ok := a.tailers[sessionID]
	if !ok || !strings.EqualFold(filepath.Clean(tailer.Path()), filepath.Clean(transcriptPath)) {
		tailer = NewTranscriptTailer(transcriptPath)
		a.tailers[sessionID] = tailer
	}
	oldestOff := a.oldestOffsets[sessionID]
	a.mu.Unlock()

	lines, err := tailer.ReadNewLines()
	if err != nil || len(lines) == 0 {
		return false
	}
	sawDoneFinal := a.publishTranscriptLines(sessionID, tailer, lines)
	_ = a.sink.SaveTranscriptCursor(sessionID, transcriptPath, tailer.CurrentOffset(), oldestOff)
	return sawDoneFinal
}

func extractActivityFromPlanner(rec *realTranscriptRecord) (label string, hasUpdate bool, clear bool) {
	if rec == nil || !strings.EqualFold(rec.Type, "PLANNER_RESPONSE") {
		return "", false, false
	}
	if len(rec.ToolCalls) > 0 {
		// Prefer explicit update_focus.focus if present.
		for _, tc := range rec.ToolCalls {
			if strings.EqualFold(tc.Name, "update_focus") {
				var args struct {
					Focus string `json:"focus"`
				}
				if err := json.Unmarshal(tc.Args, &args); err == nil && strings.TrimSpace(args.Focus) != "" {
					return strings.TrimSpace(args.Focus), true, false
				}
			}
		}
		lastTool := strings.TrimSpace(rec.ToolCalls[len(rec.ToolCalls)-1].Name)
		if lastTool != "" {
			return fmt.Sprintf("正在执行 %s...", lastTool), true, false
		}
	}
	if strings.EqualFold(rec.Status, "DONE") && len(rec.ToolCalls) == 0 {
		return "", true, true
	}
	return "", false, false
}

func (a *Adapter) publishTranscriptLines(sessionID string, tailer *TranscriptTailer, lines [][]byte) bool {
	var maxEventTsMs int64
	sawDoneFinal := false
	var latestActivity string
	hasActivityUpdate := false
	clearActivity := false

	var latestUserInputMs int64
	for _, line := range lines {
		var probe realTranscriptRecord
		if err := json.Unmarshal(line, &probe); err == nil {
			if strings.EqualFold(probe.Type, "USER_INPUT") {
				if ts := parseRFC3339Ms(probe.CreatedAt); ts > latestUserInputMs {
					latestUserInputMs = ts
				}
			}
			if strings.EqualFold(probe.Type, "PLANNER_RESPONSE") &&
				strings.EqualFold(probe.Status, "DONE") &&
				len(probe.ToolCalls) == 0 {
				sawDoneFinal = true
			}
			if lbl, upd, clr := extractActivityFromPlanner(&probe); upd {
				latestActivity = lbl
				hasActivityUpdate = true
				clearActivity = clr
			}
		}

		evs, err := ParseTranscriptLineWithState(sessionID, line, tailer, a.sink.PutBlob)
		if err != nil {
			continue
		}
		for _, ev := range evs {
			if ev.TsMs > maxEventTsMs {
				maxEventTsMs = ev.TsMs
			}
			_, _ = a.sink.PublishEvent(ev)
		}
	}

	var curStatus conduitv2.SessionStatus
	if usage, model := tailer.UsageAndModel(); usage != nil || model != "" || maxEventTsMs > 0 {
		a.mu.Lock()
		sess, ok := a.sessions[sessionID]
		if ok {
			curStatus = sess.GetActivity().GetStatus()
			if model != "" {
				sess.ActiveModel = UnfoldModelName(model)
			}
			if usage != nil && (usage.InputTokens > 0 || usage.OutputTokens > 0) {
				sess.Usage = usage
			}
			if maxEventTsMs > sess.UpdatedAtMs {
				sess.UpdatedAtMs = maxEventTsMs
			}
			if curStatus == conduitv2.SessionStatus_SESSION_STATUS_RUNNING &&
				latestUserInputMs > 0 && !sawDoneFinal && sess.Kind != conduitv2.SessionKind_SESSION_KIND_SUBAGENT {
				nowMs := time.Now().UnixMilli()
				clamped := latestUserInputMs
				if clamped > nowMs {
					clamped = nowMs
				}
				if sess.Activity == nil {
					sess.Activity = &conduitv2.ActivityState{Status: curStatus}
				}
				if clamped > sess.Activity.StartedAtMs {
					sess.Activity.StartedAtMs = clamped
				}
			}
		}
		a.mu.Unlock()
		if ok {
			_ = a.sink.UpsertSession(sess)
		}
	} else {
		a.mu.Lock()
		if sess, ok := a.sessions[sessionID]; ok {
			curStatus = sess.GetActivity().GetStatus()
		}
		a.mu.Unlock()
	}

	if hasActivityUpdate && curStatus == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
		if clearActivity {
			a.publishActivityState(sessionID, curStatus, "", 0)
		} else {
			a.publishActivityState(sessionID, curStatus, latestActivity, -1)
		}
	}
	return sawDoneFinal
}

// isInternalArtifactSidecar returns true for Antigravity internal metadata/revision
// sidecar files (e.g. *.metadata.json, *.resolved, *.resolved.0) that must never be
// surfaced as user-facing Artifact cards.
func isInternalArtifactSidecar(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if strings.HasSuffix(lower, ".metadata.json") || strings.HasSuffix(lower, ".resolved") {
		return true
	}
	if strings.Contains(lower, ".resolved.") {
		return true
	}
	return false
}

func (a *Adapter) syncArtifacts(sessionID, artifactDir string) {
	if a.sink == nil || artifactDir == "" {
		return
	}
	entries, err := os.ReadDir(artifactDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || isInternalArtifactSidecar(entry.Name()) {
			continue
		}
		fullPath := filepath.Join(artifactDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		mtime := info.ModTime().UnixMilli()

		a.mu.Lock()
		prevMtime := a.artifactMtimes[fullPath]
		if prevMtime >= mtime {
			a.mu.Unlock()
			continue
		}
		a.artifactMtimes[fullPath] = mtime
		a.mu.Unlock()

		data, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}
		mimeType := mime.TypeByExtension(filepath.Ext(entry.Name()))
		if mimeType == "" {
			if strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
				mimeType = "text/markdown"
			} else {
				mimeType = "application/octet-stream"
			}
		}
		blobID, _ := a.sink.PutBlob(sessionID, mimeType, data)
		preview := ""
		if strings.HasPrefix(mimeType, "text/") || mimeType == "application/json" {
			preview = truncateString(string(data), 4096)
		}
		itemID := "art-" + entry.Name()
		now := time.Now().UnixMilli()
		_, _ = a.sink.PublishEvent(completedItemEvent(sessionID, "", itemID, now, &conduitv2.Item{
			ItemId:      itemID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_ARTIFACT,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			StartedAtMs: now,
			UpdatedAtMs: now,
			Artifact: &conduitv2.ArtifactData{
				ArtifactId:   itemID,
				Title:        entry.Name(),
				MimeType:     mimeType,
				RelativePath: fullPath,
				PreviewText:  preview,
				BlobId:       blobID,
				SizeBytes:    uint64(len(data)),
			},
		}))
	}
}

func (a *Adapter) publishGitDiff(ctx context.Context, sessionID, workspaceRoot string) {
	if a.sink == nil || workspaceRoot == "" {
		return
	}
	diffCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(diffCtx, "git", "-C", workspaceRoot, "diff", "--unified=3")
	out, err := cmd.Output()
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		return
	}

	diffText := string(out)
	truncated := false
	fullBlobID := ""
	if len(out) > maxInlineBytes {
		fullBlobID, _ = a.sink.PutBlob(sessionID, "text/x-diff", out)
		diffText = truncateUTF8Bytes(diffText, maxInlineBytes)
		truncated = true
	}

	additions, deletions := countDiffLines(diffText)
	now := time.Now().UnixMilli()
	itemID := "diff-" + uuid.NewString()[:8]
	_, _ = a.sink.PublishEvent(completedItemEvent(sessionID, "", itemID, now, &conduitv2.Item{
		ItemId:      itemID,
		Kind:        conduitv2.ItemKind_ITEM_KIND_FILE_DIFF,
		Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
		StartedAtMs: now,
		UpdatedAtMs: now,
		FileDiff: &conduitv2.FileDiffData{
			FilePath:    workspaceRoot,
			ChangeType:  conduitv2.FileChangeType_FILE_CHANGE_TYPE_MODIFY,
			UnifiedDiff: diffText,
			Additions:   int32(additions),
			Deletions:   int32(deletions),
			Truncated:   truncated,
			FullBlobId:  fullBlobID,
		},
	}))
}

func countDiffLines(diff string) (additions, deletions int) {
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			additions++
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			deletions++
		}
	}
	return additions, deletions
}

func completedItemEvent(sessionID, turnID, itemID string, tsMs int64, item *conduitv2.Item) *conduitv2.SessionEvent {
	return &conduitv2.SessionEvent{
		SchemaVersion: 2,
		SessionId:     sessionID,
		TsMs:          tsMs,
		TurnId:        turnID,
		ItemId:        itemID,
		Payload: &conduitv2.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv2.ItemCompletedEvent{
				Item: item,
			},
		},
	}
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func marshalField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok {
				return s
			}
			b, err := json.Marshal(v)
			if err == nil {
				return string(b)
			}
		}
	}
	return ""
}

func extractText(m map[string]any) string {
	if s := stringField(m, "text", "content", "message", "delta"); s != "" {
		return s
	}
	if parts, ok := m["content"].([]any); ok {
		var sb strings.Builder
		for _, p := range parts {
			if pm, ok := p.(map[string]any); ok {
				if t, ok := pm["text"].(string); ok {
					sb.WriteString(t)
				}
			}
		}
		return sb.String()
	}
	return ""
}

func truncateString(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return truncateUTF8Bytes(s, maxBytes) + "..."
}

// ExtractUserAttachments strips the local-attachment footer injected by SendTurn
// ("Attached local files:\n- filename (mime): path") from a USER_INPUT transcript
// record and reconstructs structured AttachmentRef entries for Item.Attachments.
func ExtractUserAttachments(raw string) (string, []*conduitv2.AttachmentRef) {
	if raw == "" {
		return "", nil
	}
	markers := []string{
		"\n\nAttached local files:\n",
		"Attached local files:\n",
		"\n\n[用户上传的本地" + "附件]\n",
	}
	idx := -1
	markerLen := 0
	for _, m := range markers {
		if i := strings.Index(raw, m); i >= 0 {
			idx = i
			markerLen = len(m)
			break
		}
	}
	if idx < 0 {
		return raw, nil
	}

	cleanText := strings.TrimSpace(raw[:idx])
	block := raw[idx+markerLen:]
	var atts []*conduitv2.AttachmentRef
	for _, line := range strings.Split(block, "\n") {
		l := strings.TrimSpace(line)
		if !strings.HasPrefix(l, "- ") {
			continue
		}
		entry := strings.TrimPrefix(l, "- ")
		// Expected format: "<filename> (<mime>): <path>"
		// Locate "): " first, then find " (" strictly to its left so directory paths containing parens work cleanly.
		closeColon := strings.Index(entry, "): ")
		if closeColon <= 0 {
			continue
		}
		openParen := strings.LastIndex(entry[:closeColon], " (")
		if openParen <= 0 {
			continue
		}
		filename := strings.TrimSpace(entry[:openParen])
		mimeType := strings.TrimSpace(entry[openParen+2 : closeColon])
		filePath := strings.TrimSpace(entry[closeColon+3:])
		if filename == "" || filePath == "" {
			continue
		}
		var sizeBytes int64
		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			sizeBytes = info.Size()
		}
		atts = append(atts, &conduitv2.AttachmentRef{
			Filename:  filename,
			MimeType:  mimeType,
			SizeBytes: sizeBytes,
			FilePath:  filePath,
			IsImage:   strings.HasPrefix(strings.ToLower(mimeType), "image/"),
		})
	}
	if len(atts) == 0 {
		return raw, nil
	}
	if cleanText == "Please inspect the attached files." || cleanText == "请查看我上传的附件" {
		cleanText = ""
	}
	return cleanText, atts
}
