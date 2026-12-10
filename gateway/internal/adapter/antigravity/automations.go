package antigravity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

type sidecarConfigJSON struct {
	DisplayName   string   `json:"display_name"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Builtin       string   `json:"builtin"`
	Command       string   `json:"command"`
	Args          []string `json:"args"`
	Schedule      string   `json:"schedule"`
	Cron          string   `json:"cron"`
	Prompt        string   `json:"prompt"`
	Model         string   `json:"model"`
	RestartPolicy string   `json:"restart_policy"`
}

func (a *Adapter) sidecarsDir() string {
	cfgDir := strings.TrimSpace(a.cfg.ConfigDir)
	if cfgDir == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			cfgDir = filepath.Join(home, ".gemini", "config")
		}
	}
	if cfgDir == "" {
		return ""
	}
	return filepath.Join(cfgDir, "sidecars")
}

func readSidecarJSON(path string) (*sidecarConfigJSON, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sc sidecarConfigJSON
	if err := json.Unmarshal(raw, &sc); err != nil {
		return nil, err
	}
	return &sc, nil
}

func sessionStatusLabel(st conduitv2.SessionStatus) string {
	switch st {
	case conduitv2.SessionStatus_SESSION_STATUS_RUNNING:
		return "running"
	case conduitv2.SessionStatus_SESSION_STATUS_WAITING_APPROVAL:
		return "waiting_approval"
	case conduitv2.SessionStatus_SESSION_STATUS_ERROR:
		return "error"
	default:
		return "idle"
	}
}

func extractScheduleSpecFromSidecar(sc *sidecarConfigJSON) (schedText, model, prompt string) {
	schedText = strings.TrimSpace(sc.Schedule)
	if schedText == "" {
		schedText = strings.TrimSpace(sc.Cron)
	}
	model = strings.TrimSpace(sc.Model)
	prompt = strings.TrimSpace(sc.Prompt)

	if len(sc.Args) == 0 {
		return schedText, model, prompt
	}
	// Real Antigravity schedule sidecar.json args format:
	// ["CRON_TZ=Asia/Shanghai 0 9 * * *", "(--reuse-conversation)", "agentapi", "new-conversation", "--model=...", "--", "<prompt>"]
	if schedText == "" {
		first := strings.TrimSpace(sc.Args[0])
		if first != "" && !strings.HasPrefix(first, "-") && !strings.EqualFold(first, "agentapi") {
			schedText = first
		}
	}
	dashDashIdx := -1
	newConvIdx := -1
	for i := 0; i < len(sc.Args); i++ {
		arg := sc.Args[i]
		if arg == "--" {
			dashDashIdx = i
			break
		}
		if arg == "new-conversation" {
			newConvIdx = i
		}
		if model == "" {
			if strings.HasPrefix(arg, "--model=") {
				model = strings.TrimSpace(strings.TrimPrefix(arg, "--model="))
			} else if arg == "--model" && i+1 < len(sc.Args) {
				model = strings.TrimSpace(sc.Args[i+1])
				i++
			}
		}
	}
	if prompt == "" {
		if dashDashIdx >= 0 && dashDashIdx+1 < len(sc.Args) {
			prompt = strings.TrimSpace(strings.Join(sc.Args[dashDashIdx+1:], " "))
		} else if newConvIdx >= 0 {
			for i := len(sc.Args) - 1; i > newConvIdx; i-- {
				a := strings.TrimSpace(sc.Args[i])
				if a != "" && !strings.HasPrefix(a, "-") && (i == 0 || sc.Args[i-1] != "--model" && sc.Args[i-1] != "--title") {
					prompt = a
					break
				}
			}
		}
	}
	return schedText, model, prompt
}

// ListAutomations implements adapter.AutomationsProvider by reading ~/.gemini/config/sidecars/*/sidecar.json
// strictly read-only without touching user_config.json or any sidecar process.
func (a *Adapter) ListAutomations(ctx context.Context) ([]*conduitv2.AutomationJob, error) {
	dir := a.sidecarsDir()
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	a.mu.Lock()
	sessions := make([]*conduitv2.Session, 0, len(a.sessions))
	for _, s := range a.sessions {
		sessions = append(sessions, s)
	}
	a.mu.Unlock()

	canUseAgentAPI := a.sidecar != nil && a.sidecar.agentAPIBin != ""
	var out []*conduitv2.AutomationJob

	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		scPath := filepath.Join(dir, e.Name(), "sidecar.json")
		sc, err := readSidecarJSON(scPath)
		if err != nil {
			continue
		}

		dirID := e.Name()
		isProtected := strings.EqualFold(dirID, "conduit")
		isSchedule := strings.EqualFold(strings.TrimSpace(sc.Builtin), "schedule")
		kind := conduitv2.AutomationKind_AUTOMATION_KIND_DAEMON
		if isSchedule {
			kind = conduitv2.AutomationKind_AUTOMATION_KIND_SCHEDULE
		}
		name := strings.TrimSpace(sc.DisplayName)
		if name == "" {
			name = strings.TrimSpace(sc.Name)
		}
		if name == "" {
			name = dirID
		}
		schedText, model, prompt := extractScheduleSpecFromSidecar(sc)

		item := &conduitv2.AutomationJob{
			Id:            "agy:" + dirID,
			AgentId:       AgentID,
			Name:          name,
			Description:   strings.TrimSpace(sc.Description),
			Kind:          kind,
			ScheduleText:  schedText,
			Prompt:        prompt,
			Model:         model,
			RestartPolicy: strings.TrimSpace(sc.RestartPolicy),
			CanRunNow:     isSchedule && !isProtected && canUseAgentAPI,
			CanToggle:     false,
			Protected:     isProtected,
		}

		if !isProtected {
			lowerName := strings.ToLower(name)
			lowerDir := strings.ToLower(dirID)
			var bestSess *conduitv2.Session
			for _, s := range sessions {
				if s == nil {
					continue
				}
				isBg := s.Kind == conduitv2.SessionKind_SESSION_KIND_BACKGROUND
				lt := strings.ToLower(s.Title)
				hasTag := false
				for _, t := range s.Tags {
					if t == "sidecar:"+dirID {
						hasTag = true
						break
					}
				}
				if isBg && (hasTag || strings.Contains(lt, lowerName) || strings.Contains(lt, lowerDir)) {
					if bestSess == nil || s.UpdatedAtMs > bestSess.UpdatedAtMs {
						bestSess = s
					}
				}
			}
			if bestSess != nil {
				item.LastRunSessionId = bestSess.SessionId
				item.LastRunStatus = bestSess.GetActivity().GetStatus()
				item.LastRunAtMs = bestSess.UpdatedAtMs
			}
		}

		out = append(out, item)
	}
	return out, nil
}

// RunAutomationNow triggers a one-shot run of a "builtin": "schedule" sidecar via official
// `agentapi new-conversation` and returns the created session_id.
func (a *Adapter) RunAutomationNow(ctx context.Context, automationID string) (string, error) {
	dirID := strings.TrimPrefix(strings.TrimSpace(automationID), "agy:")
	if dirID == "" || strings.ContainsAny(dirID, `/\`) || dirID == "." || dirID == ".." {
		return "", errors.New("invalid automation id")
	}
	if strings.EqualFold(dirID, "conduit") {
		return "", errors.New("protected automation cannot be triggered")
	}
	scPath := filepath.Join(a.sidecarsDir(), dirID, "sidecar.json")
	sc, err := readSidecarJSON(scPath)
	if err != nil {
		return "", fmt.Errorf("read sidecar config: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(sc.Builtin), "schedule") {
		return "", errors.New("only schedule automations support manual run_now")
	}
	if a.sidecar == nil || a.sidecar.agentAPIBin == "" {
		return "", errors.New("agentapi unavailable for manual automation trigger")
	}

	title := strings.TrimSpace(sc.DisplayName)
	if title == "" {
		title = dirID
	}
	_, model, prompt := extractScheduleSpecFromSidecar(sc)
	if prompt == "" {
		prompt = fmt.Sprintf("执行定时任务：%s", title)
	}
	convID, err := a.sidecar.NewConversationViaAgentAPI(ctx, title, model, prompt)
	if err != nil {
		return "", err
	}
	sid := CanonicalSessionID(convID)
	now := time.Now().UnixMilli()
	tp := ""
	if a.sidecar.BrainDir() != "" {
		tp = PreferFullTranscriptPath(filepath.Join(a.sidecar.BrainDir(), convID, ".system_generated", "logs", "transcript.jsonl"))
	}
	var activeModel *conduitv2.ModelSelection
	if model != "" {
		activeModel = &conduitv2.ModelSelection{ModelId: model, DisplayLabel: model}
	}
	sess := &conduitv2.Session{
		SessionId:    sid,
		AgentId:      AgentID,
		NativeId:     convID,
		Origin:       conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
		Kind:         conduitv2.SessionKind_SESSION_KIND_BACKGROUND,
		Title:        title,
		Activity:     &conduitv2.ActivityState{Status: conduitv2.SessionStatus_SESSION_STATUS_RUNNING, StartedAtMs: now},
		ActiveModel:  activeModel,
		Capabilities: a.effectiveAttachedCapabilities(),
		Tags:         []string{"sidecar:" + dirID},
		CreatedAtMs:  now,
		UpdatedAtMs:  now,
	}
	a.mu.Lock()
	a.sessions[sid] = sess
	a.metas[sid] = &sessionMeta{lastSendTurnAt: time.Now()}
	if tp != "" {
		a.transcriptPaths[sid] = tp
	}
	a.mu.Unlock()
	if a.sink != nil {
		_ = a.sink.UpsertSession(sess)
	}
	if tp != "" {
		a.ensureActiveWatch(sid, tp, false, watchKeepAliveWindow)
	}
	return sid, nil
}
