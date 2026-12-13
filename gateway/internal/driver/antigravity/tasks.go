package antigravity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const (
	taskTimerGraceMs           int64 = 30_000
	taskCommandIdleTTLWithLS   int64 = 12 * 3600 * 1000
	taskCommandHardCapWithLS   int64 = 72 * 3600 * 1000
	taskCommandIdleTTLNoLS     int64 = 2 * 3600 * 1000
	taskCommandHardCapNoLS     int64 = 24 * 3600 * 1000
	taskCommandQuantBucketMs   int64 = 15 * 60 * 1000
	taskCommandLogStatThrottle int64 = 60 * 1000
	taskCommandFutureClockSkew int64 = 60 * 1000
	taskLSEpochSkewGuardMs     int64 = 2_000
)

var (
	reBgTaskID            = regexp.MustCompile(`(?i)background task with task id:\s*([^\s"'<>]+)`)
	reTaskDesc            = regexp.MustCompile(`(?i)Task Description:\s*([^\r\n]+)`)
	reSenderTaskID        = regexp.MustCompile(`sender=([^\s"'<>]+)`)
	reHumanDurPart        = regexp.MustCompile(`(?i)(\d+)\s*(h|hr|hrs|hour|hours|m|min|mins|minute|minutes|s|sec|secs|second|seconds)`)
	reTaskLeafSafe        = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	reGenericTaskCanceled = regexp.MustCompile(`(?i)^Task\s+"?([^\s"]+)"?\s+(?:has\s+been\s+)?(cancelled|canceled|killed|stopped)\b`)
	reStatusTaskLine      = regexp.MustCompile(`(?i)^Task:\s*"?([^\s"]+)"?\s*$`)
	reStatusStateLine     = regexp.MustCompile(`(?i)^Status:\s*([A-Z_]+)\b`)
)

type cachedLiveTask struct {
	task            model.LiveTask
	lastHeartbeatMs int64
	lastLogStatMs   int64
	lastLogMtimeMs  int64
}

type taskCacheEntry struct {
	fileSize  int64
	mtimeNs   int64
	lsStartMs int64
	tasks     []cachedLiveTask
}

type pendingToolMeta struct {
	name            string
	isDaemon        bool
	durationSeconds int64
	cronExpression  string
	maxIterations   int
	label           string
}

type trackedLiveTask struct {
	task            model.LiveTask
	maxIterations   int
	fireCount       int
	lastHeartbeatMs int64
}

// computeCommandDeadlineMs computes the sliding-activity, 15m-quantized, hard-capped deadline
// for a background TaskKindCommand (#563/#564).
func computeCommandDeadlineMs(createdAtMs, lastActivityMs, lsStartTimeMs, nowMs int64) int64 {
	if createdAtMs <= 0 {
		return 0
	}
	idleTTL := taskCommandIdleTTLNoLS
	hardCap := taskCommandHardCapNoLS
	if lsStartTimeMs > 0 {
		idleTTL = taskCommandIdleTTLWithLS
		hardCap = taskCommandHardCapWithLS
	}
	if nowMs > 0 && lastActivityMs > nowMs+taskCommandFutureClockSkew {
		lastActivityMs = nowMs
	}
	if lastActivityMs < createdAtMs {
		lastActivityMs = createdAtMs
	}
	var deadline int64
	if lastActivityMs <= createdAtMs {
		deadline = createdAtMs + idleTTL
	} else {
		ext := ((lastActivityMs / taskCommandQuantBucketMs) + 1) * taskCommandQuantBucketMs
		deadline = ext + idleTTL
	}
	hardDeadline := createdAtMs + hardCap
	if deadline > hardDeadline {
		deadline = hardDeadline
	}
	return deadline
}

// taskLogPathFromTranscript maps <brain>/<conv>/.system_generated/logs/transcript.jsonl + <conv>/<taskLeaf>
// to <brain>/<conv>/.system_generated/tasks/<taskLeaf>.log with strict directory & leaf validation (#563).
func taskLogPathFromTranscript(tPath, taskID string) (string, bool) {
	dir := filepath.Clean(filepath.Dir(tPath))
	dirSlash := strings.ToLower(filepath.ToSlash(dir))
	if !strings.HasSuffix(dirSlash, "/.system_generated/logs") && dirSlash != ".system_generated/logs" {
		return "", false
	}
	leaf := strings.TrimSpace(taskID)
	if idx := strings.LastIndexByte(leaf, '/'); idx >= 0 {
		leaf = leaf[idx+1:]
	}
	if leaf == "" || leaf == "." || leaf == ".." || !reTaskLeafSafe.MatchString(leaf) {
		return "", false
	}
	return filepath.Join(filepath.Dir(dir), "tasks", leaf+".log"), true
}

func statTaskLogMtimeMs(tPath, taskID string) int64 {
	logPath, ok := taskLogPathFromTranscript(tPath, taskID)
	if !ok {
		return 0
	}
	info, err := os.Stat(logPath)
	if err != nil || info.IsDir() {
		return 0
	}
	return info.ModTime().UnixMilli()
}

// ParseHumanDurationMs parses Antigravity Timer descriptions such as "1h 15m", "2h 30m", "45s", "90m".
func ParseHumanDurationMs(desc string) int64 {
	matches := reHumanDurPart.FindAllStringSubmatch(desc, -1)
	if len(matches) == 0 {
		return 0
	}
	var totalMs int64
	for _, m := range matches {
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || n <= 0 {
			continue
		}
		unit := strings.ToLower(m[2])
		switch {
		case strings.HasPrefix(unit, "h"):
			totalMs += n * 3600 * 1000
		case strings.HasPrefix(unit, "m"):
			totalMs += n * 60 * 1000
		case strings.HasPrefix(unit, "s"):
			totalMs += n * 1000
		}
	}
	return totalMs
}

// ScanLiveBackgroundTasks streams the full Antigravity transcript.jsonl line-by-line (pre-filtering
// with bytes.Contains before JSON unmarshal) and applies all 4 deterministic termination rules (#476/#478):
//  1. IsDaemon=true tasks (e.g. swarm_monitor cron) are excluded.
//  2. Server restart notice or task.CreatedAtMs < lsStartTimeMs-2s clears tasks.
//  3. SYSTEM_MESSAGE with sender=<taskID>: Timer terminates on first fire; Cron with MaxIterations
//     terminates after N fires; Command terminates on finished/failed/terminated/exited.
//  4. GENERIC(DONE) mentioning <taskID> + cancelled/killed/stopped removes the task.
//
// Returns tasks still alive at nowMs (with DeadlineAtMs checked if nowMs > 0).
func ScanLiveBackgroundTasks(transcriptPath, ownerTitle string, lsStartTimeMs, nowMs int64) []model.LiveTask {
	entries := scanLiveBackgroundTasksDetailed(transcriptPath, ownerTitle, lsStartTimeMs)
	if len(entries) == 0 {
		return nil
	}
	out := make([]model.LiveTask, 0, len(entries))
	for _, entry := range entries {
		t := entry.task
		if lsStartTimeMs > 0 && t.CreatedAtMs > 0 && t.CreatedAtMs < lsStartTimeMs-taskLSEpochSkewGuardMs {
			continue
		}
		if t.Kind == model.TaskKindCommand {
			lastAct := t.CreatedAtMs
			if entry.lastHeartbeatMs > lastAct {
				lastAct = entry.lastHeartbeatMs
			}
			if logMtime := statTaskLogMtimeMs(transcriptPath, t.TaskID); logMtime > lastAct {
				lastAct = logMtime
			}
			t.DeadlineAtMs = computeCommandDeadlineMs(t.CreatedAtMs, lastAct, lsStartTimeMs, nowMs)
		}
		if nowMs > 0 && t.DeadlineAtMs > 0 && nowMs >= t.DeadlineAtMs {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAtMs != out[j].CreatedAtMs {
			return out[i].CreatedAtMs < out[j].CreatedAtMs
		}
		return out[i].TaskID < out[j].TaskID
	})
	return out
}

func scanLiveBackgroundTasksDetailed(transcriptPath, ownerTitle string, lsStartTimeMs int64) []cachedLiveTask {
	f, err := os.Open(transcriptPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	live := make(map[string]*trackedLiveTask)
	var pendingCalls []pendingToolMeta

	reader := bufio.NewReaderSize(f, 64*1024)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimSpace(line)
			if len(line) > 0 && isTaskRelevantLine(line) {
				processTaskLine(line, ownerTitle, lsStartTimeMs, live, &pendingCalls)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			break
		}
	}

	if len(live) == 0 {
		return nil
	}
	out := make([]cachedLiveTask, 0, len(live))
	for _, entry := range live {
		t := entry.task
		if lsStartTimeMs > 0 && t.CreatedAtMs > 0 && t.CreatedAtMs < lsStartTimeMs-taskLSEpochSkewGuardMs {
			continue
		}
		out = append(out, cachedLiveTask{
			task:            t,
			lastHeartbeatMs: entry.lastHeartbeatMs,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].task.CreatedAtMs != out[j].task.CreatedAtMs {
			return out[i].task.CreatedAtMs < out[j].task.CreatedAtMs
		}
		return out[i].task.TaskID < out[j].task.TaskID
	})
	return out
}

func isTaskRelevantLine(line []byte) bool {
	return bytes.Contains(line, []byte("PLANNER_RESPONSE")) ||
		bytes.Contains(line, []byte("background task")) ||
		bytes.Contains(line, []byte("sender=")) ||
		bytes.Contains(line, []byte("server restart")) ||
		bytes.Contains(line, []byte("cancelled")) ||
		bytes.Contains(line, []byte("Cancelled")) ||
		bytes.Contains(line, []byte("canceled")) ||
		bytes.Contains(line, []byte("Canceled")) ||
		bytes.Contains(line, []byte("killed")) ||
		bytes.Contains(line, []byte("Killed")) ||
		bytes.Contains(line, []byte("stopped")) ||
		bytes.Contains(line, []byte("Stopped")) ||
		bytes.Contains(line, []byte("Status:"))
}

func extractMessageContentHeaderLine(block string) string {
	low := strings.ToLower(block)
	idx := strings.Index(low, "content=")
	var rest string
	if idx >= 0 {
		rest = block[idx+len("content="):]
	} else {
		rest = block
	}
	if nl := strings.IndexAny(rest, "\r\n"); nl >= 0 {
		rest = rest[:nl]
	}
	return strings.TrimSpace(rest)
}

func isTerminalTaskStatus(st string) bool {
	switch strings.ToUpper(strings.TrimSpace(st)) {
	case "DONE", "COMPLETED", "CANCELLED", "CANCELED", "FAILED", "KILLED", "STOPPED", "EXITED", "ERROR":
		return true
	default:
		return false
	}
}

func processTaskLine(line []byte, ownerTitle string, lsStartTimeMs int64, live map[string]*trackedLiveTask, pendingCalls *[]pendingToolMeta) {
	// Rule 2: Server restart notice clears all previously open in-memory background tasks.
	if bytes.Contains(line, []byte("background tasks have been stopped due to server restart")) {
		for k := range live {
			delete(live, k)
		}
		return
	}

	var step map[string]any
	if err := json.Unmarshal(line, &step); err != nil {
		return
	}
	stepType := strings.ToUpper(strings.TrimSpace(taskStrField(step, "type", "step_type")))
	status := strings.ToUpper(strings.TrimSpace(taskStrField(step, "status")))
	tsMs := parseStepTimestampMs(step)

	// Collect tool_calls metadata from PLANNER_RESPONSE (IsDaemon, DurationSeconds, CronExpression, MaxIterations).
	// Unconditionally reset *pendingCalls so stale IsDaemon=true flags never leak across turns (#563).
	if strings.Contains(stepType, "PLANNER_RESPONSE") {
		*pendingCalls = extractPendingToolCalls(step)
		return
	}

	// Flatten text content from the step for matching task IDs, sender=<taskID>, or cancellation notices.
	text := extractStepAllText(step)
	if text == "" {
		return
	}
	lowerText := strings.ToLower(text)

	// Rule 2 (in case restart notice was JSON-escaped or nested inside content).
	if strings.Contains(lowerText, "background tasks have been stopped due to server restart") {
		for k := range live {
			delete(live, k)
		}
		return
	}

	// Rule 3: SYSTEM_MESSAGE (or USER_INPUT wrapper) isolated per [Message] block (#563, #566 P1-1).
	// Strictly gated to SYSTEM_MESSAGE / USER_INPUT so GENERIC tool output (e.g. Select-String/read_file)
	// mentioning sender=<tid> + exited/failed can NEVER false-kill a live task.
	if (strings.Contains(stepType, "SYSTEM_MESSAGE") || strings.Contains(stepType, "USER_INPUT")) &&
		strings.Contains(text, "sender=") && len(live) > 0 {
		var blocks []string
		if strings.Contains(text, "[Message]") {
			parts := strings.Split(text, "[Message]")
			for _, p := range parts[1:] {
				if strings.TrimSpace(p) != "" {
					blocks = append(blocks, p)
				}
			}
		} else {
			blocks = []string{text}
		}
		for _, block := range blocks {
			m := reSenderTaskID.FindStringSubmatch(block)
			if len(m) < 2 {
				continue
			}
			senderID := strings.TrimSpace(m[1])
			entry, ok := live[senderID]
			if !ok {
				continue
			}
			switch entry.task.Kind {
			case model.TaskKindTimer:
				delete(live, senderID)
			case model.TaskKindCron:
				entry.fireCount++
				if entry.maxIterations > 0 && entry.fireCount >= entry.maxIterations {
					delete(live, senderID)
				}
			case model.TaskKindCommand:
				headerLower := strings.ToLower(extractMessageContentHeaderLine(block))
				// Priority 1: Heartbeat ("Background command is still running...") NEVER terminates; advances heartbeat!
				if strings.HasPrefix(headerLower, "background command is still running") {
					if tsMs > entry.lastHeartbeatMs {
						entry.lastHeartbeatMs = tsMs
					}
					continue
				}
				// Priority 2: Terminal status on content= headerLine only (never scans command args/stdout).
				if strings.Contains(headerLower, "finished with result:") ||
					strings.Contains(headerLower, "was canceled with result:") ||
					strings.Contains(headerLower, "was cancelled with result:") ||
					strings.Contains(headerLower, "failed") ||
					strings.Contains(headerLower, "terminated") ||
					strings.Contains(headerLower, "exited") ||
					strings.Contains(headerLower, "completed") ||
					strings.Contains(headerLower, "killed") ||
					strings.Contains(headerLower, "timed out") {
					delete(live, senderID)
				}
			}
		}
	}

	// Rule 4: GENERIC(DONE) structured line-start matching for cancellation & manage_task(status) blocks (#563).
	if strings.Contains(stepType, "GENERIC") && (strings.Contains(status, "DONE") || strings.Contains(status, "COMPLETED")) && len(live) > 0 {
		var curStatusTaskID string
		for _, rawLine := range strings.Split(text, "\n") {
			ln := strings.TrimSpace(rawLine)
			if ln == "" {
				continue
			}
			if m := reGenericTaskCanceled.FindStringSubmatch(ln); len(m) >= 2 {
				tid := strings.TrimSpace(m[1])
				if _, ok := live[tid]; ok {
					delete(live, tid)
				}
				curStatusTaskID = ""
				continue
			}
			if m := reStatusTaskLine.FindStringSubmatch(ln); len(m) >= 2 {
				curStatusTaskID = strings.TrimSpace(m[1])
				continue
			}
			if curStatusTaskID != "" {
				if m := reStatusStateLine.FindStringSubmatch(ln); len(m) >= 2 {
					st := strings.ToUpper(strings.TrimSpace(m[1]))
					if entry, ok := live[curStatusTaskID]; ok {
						if st == "RUNNING" {
							if tsMs > entry.lastHeartbeatMs {
								entry.lastHeartbeatMs = tsMs
							}
						} else if isTerminalTaskStatus(st) {
							delete(live, curStatusTaskID)
						}
					}
					curStatusTaskID = ""
				} else {
					// Require Task: and Status: to be adjacent non-empty lines (#566 P2).
					curStatusTaskID = ""
				}
			}
		}
	}

	// Task creation: GENERIC(RUNNING) containing "Tool is running as a background task with task id: <taskID>".
	if strings.Contains(stepType, "GENERIC") && strings.Contains(status, "RUNNING") {
		m := reBgTaskID.FindStringSubmatch(text)
		if len(m) < 2 {
			return
		}
		taskID := strings.TrimSpace(m[1])
		if taskID == "" {
			return
		}
		desc := ""
		if dm := reTaskDesc.FindStringSubmatch(text); len(dm) >= 2 {
			desc = strings.TrimSpace(dm[1])
		}
		lowerDesc := strings.ToLower(desc)

		// Match corresponding tool call from most recent PLANNER_RESPONSE (FIFO).
		wantSchedule := strings.HasPrefix(lowerDesc, "timer:") || strings.HasPrefix(lowerDesc, "cron:")
		meta, hasMeta := consumePendingCall(pendingCalls, wantSchedule)
		if hasMeta && meta.isDaemon {
			// Rule 1: IsDaemon=true tasks (e.g. swarm_monitor) are excluded!
			return
		}

		// Rule 2: Pre-LS-restart tasks are dead.
		if lsStartTimeMs > 0 && tsMs > 0 && tsMs < lsStartTimeMs-taskLSEpochSkewGuardMs {
			return
		}

		var kind model.TaskKind
		var triggerAtMs, deadlineAtMs int64
		var maxIter int
		label := desc

		switch {
		case strings.HasPrefix(lowerDesc, "timer:") || (hasMeta && meta.durationSeconds > 0):
			kind = model.TaskKindTimer
			var durMs int64
			if hasMeta && meta.durationSeconds > 0 {
				durMs = meta.durationSeconds * 1000
			} else {
				durMs = ParseHumanDurationMs(desc)
			}
			if tsMs > 0 && durMs > 0 {
				triggerAtMs = tsMs + durMs
				deadlineAtMs = triggerAtMs + taskTimerGraceMs
			} else if tsMs > 0 {
				deadlineAtMs = tsMs + taskCommandIdleTTLNoLS
			}
			if label == "" {
				label = "Timer"
			}
		case strings.HasPrefix(lowerDesc, "cron:") || (hasMeta && meta.cronExpression != ""):
			kind = model.TaskKindCron
			if hasMeta {
				maxIter = meta.maxIterations
			}
			deadlineAtMs = 0 // Non-daemon cron terminates via cancel, MaxIterations, or LS restart.
			if label == "" {
				label = "Cron"
			}
		default:
			kind = model.TaskKindCommand
			if tsMs > 0 {
				deadlineAtMs = computeCommandDeadlineMs(tsMs, tsMs, lsStartTimeMs, 0)
			}
			if label == "" && hasMeta && meta.label != "" {
				label = meta.label
			}
			if label == "" {
				label = "后台命令"
			}
		}

		live[taskID] = &trackedLiveTask{
			task: model.LiveTask{
				TaskID:       taskID,
				Kind:         kind,
				Label:        label,
				OwnerTitle:   ownerTitle,
				CreatedAtMs:  tsMs,
				TriggerAtMs:  triggerAtMs,
				DeadlineAtMs: deadlineAtMs,
			},
			maxIterations:   maxIter,
			lastHeartbeatMs: tsMs,
		}
	}
}

func consumePendingCall(pending *[]pendingToolMeta, wantSchedule bool) (pendingToolMeta, bool) {
	if len(*pending) == 0 {
		return pendingToolMeta{}, false
	}
	for i, c := range *pending {
		isSched := strings.Contains(strings.ToLower(c.name), "schedule")
		if wantSchedule == isSched {
			*pending = append((*pending)[:i], (*pending)[i+1:]...)
			return c, true
		}
	}
	// Fallback: consume first pending call if kind couldn't be inferred from description.
	c := (*pending)[0]
	*pending = (*pending)[1:]
	return c, true
}

func extractPendingToolCalls(step map[string]any) []pendingToolMeta {
	// Search common transcript structures: step.planner_response.tool_calls, step.plannerResponse.toolCalls, step.tool_calls.
	var rawCalls []any
	for _, key := range []string{"planner_response", "plannerResponse", "content", "payload"} {
		if sub, ok := step[key].(map[string]any); ok {
			if tc := findToolCallsSlice(sub); len(tc) > 0 {
				rawCalls = append(rawCalls, tc...)
			}
		}
	}
	if tc := findToolCallsSlice(step); len(tc) > 0 {
		rawCalls = append(rawCalls, tc...)
	}
	if len(rawCalls) == 0 {
		return nil
	}
	out := make([]pendingToolMeta, 0, len(rawCalls))
	for _, rc := range rawCalls {
		m, ok := rc.(map[string]any)
		if !ok {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(taskStrField(m, "name", "tool_name", "toolName")))
		if !strings.Contains(name, "schedule") && !strings.Contains(name, "run_command") {
			continue
		}
		args := extractToolArgsMap(m)
		meta := pendingToolMeta{
			name:            name,
			isDaemon:        parseBoolLoose(args["IsDaemon"]) || parseBoolLoose(args["is_daemon"]) || parseBoolLoose(args["isDaemon"]),
			durationSeconds: parseInt64Loose(args["DurationSeconds"]),
			cronExpression:  strings.TrimSpace(strAny(args["CronExpression"])),
			maxIterations:   int(parseInt64Loose(args["MaxIterations"])),
			label:           strings.Trim(strings.TrimSpace(strAny(args["toolSummary"])), `"`),
		}
		if meta.durationSeconds == 0 {
			meta.durationSeconds = parseInt64Loose(args["duration_seconds"])
		}
		out = append(out, meta)
	}
	return out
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
