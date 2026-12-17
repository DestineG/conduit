package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) clearActiveTasksIfPresent(sink driver.FactSink, convID string, nowMs int64) {
	r.mu.Lock()
	wasActive := r.activeTaskConvs[convID]
	if wasActive {
		delete(r.activeTaskConvs, convID)
	}
	r.mu.Unlock()
	if wasActive {
		sink(model.FactTasksObserved{
			FactMeta:  model.FactMeta{SID: CanonicalSessionID(convID), TsMs: nowMs},
			AgentID:   AgentID,
			AccountID: r.env.AccountID,
			Tasks:     nil,
		})
	}
}

func (r *Runtime) scanAndEmitTasks(sink driver.FactSink, brainDir, convID, ownerTitle string, lsStartMs, nowMs int64, replay bool) {
	tPath := TranscriptPath(brainDir, convID)
	tasks, input := r.scanTranscriptCached(tPath, ownerTitle, lsStartMs, nowMs)
	r.emitQuestion(sink, convID, input, nowMs, replay)
	if len(tasks) > 0 {
		r.mu.Lock()
		r.activeTaskConvs[convID] = true
		r.mu.Unlock()
		sink(model.FactTasksObserved{
			FactMeta:  model.FactMeta{SID: CanonicalSessionID(convID), TsMs: nowMs},
			AgentID:   AgentID,
			AccountID: r.env.AccountID,
			Tasks:     tasks,
		})
		return
	}
	r.clearActiveTasksIfPresent(sink, convID, nowMs)
}

func (r *Runtime) scanLiveTasksCached(tPath, ownerTitle string, lsStartMs, nowMs int64) []model.LiveTask {
	tasks, _ := r.scanTranscriptCached(tPath, ownerTitle, lsStartMs, nowMs)
	return tasks
}

func (r *Runtime) scanTranscriptCached(tPath, ownerTitle string, lsStartMs, nowMs int64) ([]model.LiveTask, *model.PendingInput) {
	info, err := os.Stat(tPath)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return nil, nil
	}
	size := info.Size()
	mtimeNs := info.ModTime().UnixNano()

	r.mu.Lock()
	cached, ok := r.taskCache[tPath]
	r.mu.Unlock()

	var entries []cachedLiveTask
	cacheMiss := !(ok && cached.fileSize == size && cached.mtimeNs == mtimeNs && cached.lsStartMs == lsStartMs)
	if cacheMiss {
		// Parse without nowMs deadline pruning so the cache stays pure until file or LS epoch changes.
		var scan questionScan
		entries = scanLiveBackgroundTasksDetailed(tPath, ownerTitle, lsStartMs, &scan)
		cached.input = scan.input(tPath, info.ModTime().UnixMilli())
	} else {
		entries = append([]cachedLiveTask(nil), cached.tasks...)
	}

	cacheDirty := cacheMiss
	var out []model.LiveTask
	if len(entries) > 0 {
		out = make([]model.LiveTask, 0, len(entries))
		for i := range entries {
			e := &entries[i]
			t := e.task
			if t.Kind == model.TaskKindCommand {
				lastAct := t.CreatedAtMs
				if e.lastHeartbeatMs > lastAct {
					lastAct = e.lastHeartbeatMs
				}
				if e.lastLogMtimeMs > lastAct {
					lastAct = e.lastLogMtimeMs
				}
				curDeadline := computeCommandDeadlineMs(t.CreatedAtMs, lastAct, lsStartMs, nowMs)

				// Zero stat IO for non-command tasks; for active commands, throttle stat to 60s
				// EXCEPT when crossing curDeadline without having checked at/after curDeadline yet.
				needStat := e.lastLogStatMs == 0 ||
					(nowMs > 0 && nowMs-e.lastLogStatMs >= taskCommandLogStatThrottle) ||
					(nowMs > 0 && curDeadline > 0 && nowMs >= curDeadline && e.lastLogStatMs < curDeadline)
				if needStat {
					logMtime := statTaskLogMtimeMs(tPath, t.TaskID)
					if logMtime > e.lastLogMtimeMs {
						e.lastLogMtimeMs = logMtime
					}
					if nowMs > 0 {
						e.lastLogStatMs = nowMs
					} else {
						e.lastLogStatMs = 1
					}
					cacheDirty = true
					if e.lastLogMtimeMs > lastAct {
						lastAct = e.lastLogMtimeMs
					}
					curDeadline = computeCommandDeadlineMs(t.CreatedAtMs, lastAct, lsStartMs, nowMs)
				}
				t.DeadlineAtMs = curDeadline
				e.task.DeadlineAtMs = curDeadline
			}
			if nowMs > 0 && t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
				continue
			}
			if t.OwnerTitle == "" && ownerTitle != "" {
				t.OwnerTitle = ownerTitle
			}
			out = append(out, t)
		}
	}

	if cacheDirty {
		r.mu.Lock()
		r.taskCache[tPath] = taskCacheEntry{
			fileSize:  size,
			mtimeNs:   mtimeNs,
			lsStartMs: lsStartMs,
			tasks:     entries,
			input:     cached.input,
		}
		r.mu.Unlock()
	}
	in := cached.input
	if in != nil {
		ttl := 2 * time.Hour
		if lsStartMs > 0 {
			ttl = 24 * time.Hour
		}
		if lsStartMs > in.CreatedAtMs+2000 || nowMs >= in.CreatedAtMs+ttl.Milliseconds() {
			in = nil
		}
	}
	return out, in
}

func findToolCallsSlice(m map[string]any) []any {
	for _, k := range []string{"tool_calls", "toolCalls"} {
		if arr, ok := m[k].([]any); ok && len(arr) > 0 {
			return arr
		}
	}
	return nil
}

func extractToolArgsMap(call map[string]any) map[string]any {
	for _, k := range []string{"arguments_json", "argumentsJson", "arguments", "args", "input"} {
		v, exists := call[k]
		if !exists || v == nil {
			continue
		}
		switch tv := v.(type) {
		case map[string]any:
			return tv
		case string:
			var parsed map[string]any
			if err := json.Unmarshal([]byte(tv), &parsed); err == nil && parsed != nil {
				return parsed
			}
		}
	}
	return nil
}

func parseBoolLoose(v any) bool {
	switch tv := v.(type) {
	case bool:
		return tv
	case string:
		s := strings.Trim(strings.TrimSpace(tv), `"`)
		return strings.EqualFold(s, "true")
	}
	return false
}

func parseInt64Loose(v any) int64 {
	switch tv := v.(type) {
	case float64:
		return int64(tv)
	case int64:
		return tv
	case int:
		return int64(tv)
	case string:
		s := strings.Trim(strings.TrimSpace(tv), `"`)
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
	}
	return 0
}

func strAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func taskStrField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func parseStepTimestampMs(step map[string]any) int64 {
	for _, k := range []string{"created_at", "createdAt", "timestamp", "ts"} {
		v, ok := step[k]
		if !ok || v == nil {
			continue
		}
		switch tv := v.(type) {
		case string:
			if t, err := time.Parse(time.RFC3339Nano, tv); err == nil {
				return t.UnixMilli()
			}
			if t, err := time.Parse(time.RFC3339, tv); err == nil {
				return t.UnixMilli()
			}
		case float64:
			if tv > 1e12 {
				return int64(tv)
			}
			if tv > 1e9 {
				return int64(tv * 1000)
			}
		}
	}
	if meta, ok := step["metadata"].(map[string]any); ok {
		if ts := parseStepTimestampMs(meta); ts > 0 {
			return ts
		}
	}
	return 0
}

func extractStepAllText(step map[string]any) string {
	var sb strings.Builder
	collectStrings(step, &sb, 0)
	return sb.String()
}

func collectStrings(v any, sb *strings.Builder, depth int) {
	if depth > 8 || v == nil {
		return
	}
	switch tv := v.(type) {
	case string:
		if tv != "" {
			if sb.Len() > 0 {
				sb.WriteByte('\n')
			}
			sb.WriteString(tv)
		}
	case []any:
		for _, elem := range tv {
			collectStrings(elem, sb, depth+1)
		}
	case map[string]any:
		for _, val := range tv {
			collectStrings(val, sb, depth+1)
		}
	}
}

// The newest planner step supersedes every older question. Defer hydration
// until EOF so historical questions never cause extra transcript reads.
type questionScan struct {
	index   int64
	planner []byte
}

func (q *questionScan) observe(line []byte) {
	if bytes.Contains(line, []byte("background tasks have been stopped due to server restart")) {
		q.planner = nil
		return
	}
	if !bytes.Contains(line, []byte("PLANNER_RESPONSE")) && !bytes.Contains(line, []byte("GENERIC")) {
		return
	}
	var h struct {
		Type, Status string
		StepType     string `json:"step_type"`
		Index        *int64 `json:"step_index"`
	}
	if json.Unmarshal(line, &h) != nil || h.Index == nil {
		return
	}
	typ := firstNonEmptyStr(h.Type, h.StepType)
	if strings.HasSuffix(typ, "PLANNER_RESPONSE") && *h.Index >= q.index {
		q.index = *h.Index
		q.planner = nil
		if bytes.Contains(line, []byte("ask_question")) || bytes.Contains(line, []byte("truncated_fields")) {
			q.planner = line
		}
	} else if strings.HasSuffix(typ, "GENERIC") && *h.Index == q.index+1 {
		switch strings.ToUpper(h.Status) {
		case "DONE", "CANCELLED", "CANCELED", "FAILED", "COMPLETED", "CORTEX_STEP_STATUS_DONE", "CORTEX_STEP_STATUS_CANCELLED", "CORTEX_STEP_STATUS_FAILED":
			q.planner = nil
		}
	}
}

func (q questionScan) input(path string, fallback int64) *model.PendingInput {
	if q.planner == nil {
		return nil
	}
	in, truncated := parseQuestionStep(q.planner)
	if truncated || (in != nil && in.Incomplete) {
		lines, _ := readTranscriptTailLines(FullTranscriptPath(path), fullTranscriptTailWindowBytes)
		for i := len(lines) - 1; i >= 0; i-- {
			var p stepIndexProbe
			if json.Unmarshal(lines[i], &p) != nil || p.StepIndex == nil || *p.StepIndex != q.index {
				continue
			}
			full, _ := parseQuestionStep(lines[i])
			if full != nil {
				if full.CreatedAtMs == 0 && in != nil {
					// The compact entry may be the only one carrying a timestamp.
					full.CreatedAtMs = in.CreatedAtMs
				}
				in = full
			}
			break
		}
	}
	if in != nil {
		in.StepIndex = q.index
	}
	if in != nil && in.CreatedAtMs == 0 {
		in.CreatedAtMs = fallback
	}
	return in
}

func parseQuestionStep(line []byte) (*model.PendingInput, bool) {
	var step map[string]any
	if json.Unmarshal(line, &step) != nil {
		return nil, false
	}
	fields := strings.ToLower(fmt.Sprint(step["truncated_fields"]))
	truncated := strings.Contains(fields, "tool_calls") || strings.Contains(fields, "toolcalls")
	calls := findToolCallsSlice(step)
	for _, key := range []string{"planner_response", "plannerResponse", "content", "payload"} {
		if nested, ok := step[key].(map[string]any); ok {
			calls = append(calls, findToolCallsSlice(nested)...)
		}
	}
	for _, raw := range calls {
		call, _ := raw.(map[string]any)
		if call["name"] != "ask_question" {
			continue
		}
		in := &model.PendingInput{Title: "等待选择", Source: model.InputSourceTranscript, ReplyMode: model.InputReplyModeDesktopOnly, DesktopHint: "请在电脑端 Antigravity 完成选择，确认后这里会自动同步", CreatedAtMs: parseStepTimestampMs(step), Incomplete: truncated}
		args := extractToolArgsMap(call)
		questions, _ := args["questions"].([]any)
		if s, ok := args["questions"].(string); ok {
			if json.Unmarshal([]byte(s), &questions) != nil {
				in.Incomplete = true
			}
		}
		if len(questions) == 0 {
			in.Incomplete = true
		}
		for i, v := range questions {
			if i >= 32 {
				in.Incomplete = true
				break
			}
			obj, _ := v.(map[string]any)
			question := model.InputQuestion{ID: firstNonEmptyStr(strAny(obj["id"]), fmt.Sprintf("q%d", i)), Prompt: taskStrField(obj, "question", "prompt", "text"), MultiSelect: parseBoolLoose(obj["is_multi_select"]) || parseBoolLoose(obj["multi_select"]) || parseBoolLoose(obj["multiSelect"]) || parseBoolLoose(obj["isMultiSelect"])}
			if question.Prompt == "" {
				in.Incomplete = true
				continue
			}
			opts, ok := obj["options"].([]any)
			if !ok && obj["options"] != nil {
				in.Incomplete = true
			}
			for j, opt := range opts {
				if j >= 64 {
					in.Incomplete = true
					break
				}
				o, _ := opt.(map[string]any)
				option := model.InputOption{ID: firstNonEmptyStr(strAny(o["id"]), fmt.Sprintf("o%d", j)), Label: firstNonEmptyStr(strAny(opt), strAny(o["label"])), Description: strAny(o["description"])}
				if option.Label == "" {
					in.Incomplete = true
					continue
				}
				question.Options = append(question.Options, option)
			}
			in.Questions = append(in.Questions, question)
		}
		// Keep the display payload bounded even for untruncated tool arguments.
		if raw, err := json.Marshal(in.Questions); err != nil || len(raw) > 64*1024 {
			in.Questions = nil
			in.Incomplete = true
		}
		if len(in.Questions) > 0 {
			in.Summary = in.Questions[0].Prompt
		}
		if in.Incomplete {
			in.Summary = "内容不完整，请在桌面查看"
		}
		return in, truncated
	}
	return nil, truncated
}

func (r *Runtime) emitQuestion(sink driver.FactSink, id string, in *model.PendingInput, now int64, replay bool) {
	r.mu.Lock()
	if r.activeQuestions == nil {
		r.activeQuestions = make(map[string]bool)
	}
	active := r.activeQuestions[id]
	if in == nil {
		delete(r.activeQuestions, id)
	} else {
		r.activeQuestions[id] = true
	}
	r.mu.Unlock()
	if !active && in == nil && !replay {
		return
	}
	f := model.FactInputsObserved{FactMeta: model.FactMeta{SID: CanonicalSessionID(id), TsMs: now}, Replay: replay}
	if in != nil {
		v := *in
		v.RequestID = fmt.Sprintf("askq:%s:%d", id, v.StepIndex)
		f.Inputs = []model.PendingInput{v}
	}
	sink(f)
}
