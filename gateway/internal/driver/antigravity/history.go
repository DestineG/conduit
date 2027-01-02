package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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
		if _, err := reader.ReadBytes('\n'); err != nil && err != io.EOF {
			return nil, err
		}
	}
	var lines [][]byte
	for {
		b, rErr := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(b)
		if len(trimmed) > 0 && trimmed[0] == '{' {
			lines = append(lines, append([]byte(nil), trimmed...))
		}
		if rErr != nil {
			if rErr != io.EOF {
				return nil, rErr
			}
			break
		}
	}
	return lines, nil
}

// TailTranscriptFromOffset reads newly appended lines starting at byte offset using ReadBytes (unlimited line size).
// Truncated PLANNER_RESPONSE/USER_INPUT lines are hydrated on demand from sibling transcript_full.jsonl
// while preserving compact lineNum for stable ItemIDs.
func TailTranscriptFromOffset(path, sid, sourceID, convID string, offset int64) (parsed []ParsedTranscriptLine, newOffset int64) {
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
			// Advance even for ignored checkpoint and system rows.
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
		p := ParseTranscriptLine(sid, sourceID, convID, entry.lineNum, src)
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
			p := ParseTranscriptLine(sid, "", convID, idx, trimmed)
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
					hp := ParseTranscriptLine(sid, "", convID, meta.lineNum, fl)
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
		parsed := ParseTranscriptLine(sid, "", convID, c.lineNum, src)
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

func peekTranscriptSummary(path string) (title string, isSwarmChild bool, isQuote bool, hasUserInput bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, false, false
	}
	defer f.Close()
	return transcriptSummary(f, true)
}

func transcriptSummary(src io.Reader, local bool) (title string, isSwarmChild, isQuote, hasUserInput bool) {
	reader := bufio.NewReaderSize(src, 32*1024)
	// Keep header detection bounded, but a local transcript can have a long
	// system preamble. Do not infer a worker from just the first six steps.
	for i := 0; i < 6 || (local && !hasUserInput && !isSwarmChild); i++ {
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
					hasUserInput = true
					cleaned := cleanUserRequestText(content)
					if local {
						cleaned, _ = ExtractUserAttachments(cleaned)
					}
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
	return title, isSwarmChild, isQuote, hasUserInput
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
