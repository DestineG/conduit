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
			FactMeta: model.FactMeta{SID: CanonicalSessionID(convID), NativeID: convID, TsMs: nowMs,
				AgentID:  AgentID,
				SourceID: r.env.StandardSourceID},

			Tasks: nil,
		})
	}
}

func (r *Runtime) scanAndEmitTasks(sink driver.FactSink, brainDir, convID, ownerTitle string, lsStartMs, nowMs int64, replay bool) {
	tPath := TranscriptPath(brainDir, convID)
	tasks, input, err := r.scanTranscriptCached(tPath, ownerTitle, lsStartMs, nowMs)
	// Failed reads leave the prior publication and cache untouched.
	if err != nil {
		return
	}
	r.emitQuestion(sink, convID, input, nowMs, replay)
	if len(tasks) > 0 {
		r.mu.Lock()
		r.activeTaskConvs[convID] = true
		r.mu.Unlock()
		sink(model.FactTasksObserved{
			FactMeta: model.FactMeta{SID: CanonicalSessionID(convID), NativeID: convID, TsMs: nowMs,
				AgentID:  AgentID,
				SourceID: r.env.StandardSourceID},

			Tasks: tasks,
		})
		return
	}
	r.clearActiveTasksIfPresent(sink, convID, nowMs)
}

func (r *Runtime) scanLiveTasksCached(tPath, ownerTitle string, lsStartMs, nowMs int64) []model.LiveTask {
	tasks, _, _ := r.scanTranscriptCached(tPath, ownerTitle, lsStartMs, nowMs)
	return tasks
}

func (r *Runtime) scanTranscriptCached(tPath, ownerTitle string, lsStartMs, nowMs int64) ([]model.LiveTask, []model.PendingInput, error) {
	info, err := os.Stat(tPath)
	if err != nil {
		return nil, nil, err
	}
	if info.IsDir() {
		return nil, nil, os.ErrInvalid
	}
	size := info.Size()
	mtimeNs := info.ModTime().UnixNano()

	r.mu.Lock()
	cached, ok := r.taskCache[tPath]
	r.mu.Unlock()

	var entries []cachedLiveTask
	cacheMiss := !(ok && cached.fileSize == size && cached.mtimeNs == mtimeNs && cached.lsStartMs == lsStartMs)
	if !cacheMiss && cached.checkFull {
		stamp, err := fullStamp(tPath)
		if err != nil {
			return nil, nil, err
		}
		cacheMiss = stamp != cached.fullStamp
	}
	if cacheMiss {
		// Parse without nowMs deadline pruning so the cache stays pure until file or LS epoch changes.
		var scan questionScan
		entries, err = scanLiveBackgroundTasksDetailed(tPath, ownerTitle, lsStartMs, &scan)
		if err != nil {
			return nil, nil, err
		}
		cached.inputs, cached.checkFull, cached.fullStamp, err = scan.inputs(tPath, info.ModTime().UnixMilli())
		if err != nil {
			return nil, nil, err
		}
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
			inputs:    cached.inputs, checkFull: cached.checkFull, fullStamp: cached.fullStamp,
		}
		r.mu.Unlock()
	}
	ttl := 2 * time.Hour
	if lsStartMs > 0 {
		ttl = 24 * time.Hour
	}
	var inputs []model.PendingInput
	for _, in := range cached.inputs {
		if lsStartMs <= in.CreatedAtMs+2000 && nowMs < in.CreatedAtMs+ttl.Milliseconds() {
			inputs = append(inputs, in)
		}
	}
	return out, inputs, nil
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
	index       int64
	planner     []byte
	closedSteps map[int64]bool
	closedIDs   map[string]bool
	observedIDs map[string]int64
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
		if *h.Index != q.index || q.planner == nil {
			q.closedSteps = make(map[int64]bool)
			q.closedIDs = make(map[string]bool)
			q.observedIDs = make(map[string]int64)
		}
		q.index = *h.Index
		q.planner = nil
		if bytes.Contains(line, []byte("ask_question")) || bytes.Contains(line, []byte("truncated_fields")) {
			q.planner = line
		}
	} else if strings.HasSuffix(typ, "GENERIC") && q.planner != nil && *h.Index > q.index {
		var step map[string]any
		if json.Unmarshal(line, &step) != nil {
			return
		}
		id := taskStrField(step, "tool_call_id", "toolCallId", "call_id", "callId")
		if generic, ok := step["generic"].(map[string]any); ok && id == "" {
			id = taskStrField(generic, "tool_call_id", "toolCallId")
		}
		if id != "" {
			q.observedIDs[id] = *h.Index
		}
		switch strings.ToUpper(h.Status) {
		case "DONE", "CANCELLED", "CANCELED", "FAILED", "COMPLETED", "CORTEX_STEP_STATUS_DONE", "CORTEX_STEP_STATUS_CANCELLED", "CORTEX_STEP_STATUS_FAILED":
			if id != "" {
				q.closedIDs[id] = true
			} else {
				q.closedSteps[*h.Index] = true
			}
		}
	}
}

type transcriptStamp struct{ size, mtime int64 }

func fullStamp(path string) (transcriptStamp, error) {
	info, err := os.Stat(FullTranscriptPath(path))
	if os.IsNotExist(err) {
		return transcriptStamp{}, nil
	}
	if err != nil {
		return transcriptStamp{}, err
	}
	return transcriptStamp{info.Size(), info.ModTime().UnixNano()}, nil
}

type questionCall struct {
	input model.PendingInput
	pos   int
	id    string
}

func (q questionScan) inputs(path string, fallback int64) ([]model.PendingInput, bool, transcriptStamp, error) {
	var stamp transcriptStamp
	if q.planner == nil {
		return nil, false, stamp, nil
	}
	calls, truncated := parseQuestionStep(q.planner)
	refresh := truncated
	for _, call := range calls {
		refresh = refresh || call.input.Incomplete
	}
	if refresh {
		var err error
		stamp, err = fullStamp(path)
		if err != nil {
			return nil, false, stamp, err
		}
		lines, err := readTranscriptTailLines(FullTranscriptPath(path), fullTranscriptTailWindowBytes)
		if err != nil && !os.IsNotExist(err) {
			return nil, false, stamp, err
		}
		for i := len(lines) - 1; i >= 0; i-- {
			var p stepIndexProbe
			if json.Unmarshal(lines[i], &p) != nil || p.StepIndex == nil || *p.StepIndex != q.index {
				continue
			}
			full, partial := parseQuestionStep(lines[i])
			if len(full) > 0 {
				if len(calls) > 0 && calls[0].input.CreatedAtMs != 0 {
					fallback = calls[0].input.CreatedAtMs
				}
				calls, truncated = full, partial
				refresh = partial
				for _, call := range calls {
					refresh = refresh || call.input.Incomplete
				}
			}
			break
		}
	}
	var result []model.PendingInput
	for i, call := range calls {
		// A terminal result with an explicit ID never closes a different call
		// by position. Truncated lists cannot establish positional identity.
		expected := q.index + 1 + int64(call.pos)
		observed, hasID := q.observedIDs[call.id]
		positional := !truncated && (!hasID || observed == expected)
		if (call.id != "" && q.closedIDs[call.id]) || (positional && q.closedSteps[expected]) {
			continue
		}
		in := call.input
		in.StepIndex = q.index
		if in.CreatedAtMs == 0 {
			in.CreatedAtMs = fallback
		}
		// Keep the original ID for the first question, even after siblings close.
		if i > 0 {
			in.RequestID = fmt.Sprintf(":%d", call.pos)
		}
		result = append(result, in)
	}
	return result, refresh, stamp, nil
}

func parseQuestionStep(line []byte) ([]questionCall, bool) {
	var step map[string]any
	if json.Unmarshal(line, &step) != nil {
		return nil, false
	}
	fields := strings.ToLower(fmt.Sprint(step["truncated_fields"]))
	truncated := strings.Contains(fields, "tool_calls") || strings.Contains(fields, "toolcalls")
	calls := findToolCallsSlice(step)
	for _, key := range []string{"planner_response", "plannerResponse", "content", "payload"} {
		if nested, ok := step[key].(map[string]any); ok {
			if len(calls) == 0 {
				calls = findToolCallsSlice(nested)
			}
		}
	}
	var result []questionCall
	for pos, raw := range calls {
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
		result = append(result, questionCall{*in, pos, taskStrField(call, "id", "tool_call_id", "toolCallId", "callId")})
	}
	return result, truncated
}

func (r *Runtime) emitQuestion(sink driver.FactSink, id string, inputs []model.PendingInput, now int64, replay bool) {
	r.mu.Lock()
	if r.activeQuestions == nil {
		r.activeQuestions = make(map[string]bool)
	}
	if r.questionObserved == nil {
		r.questionObserved = make(map[string]bool)
	}
	observed := r.questionObserved[id]
	r.questionObserved[id] = true
	active := r.activeQuestions[id]
	if len(inputs) == 0 {
		delete(r.activeQuestions, id)
	} else {
		r.activeQuestions[id] = true
	}
	r.mu.Unlock()
	if observed && !active && len(inputs) == 0 && !replay {
		return
	}
	f := model.FactInputsObserved{FactMeta: model.FactMeta{SID: CanonicalSessionID(id), AgentID: AgentID, SourceID: r.env.StandardSourceID, NativeID: id, TsMs: now}, Replay: replay}
	for _, v := range inputs {
		v.RequestID = fmt.Sprintf("askq:%s:%d%s", id, v.StepIndex, v.RequestID)
		f.Inputs = append(f.Inputs, v)
	}
	sink(f)
}
