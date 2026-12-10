package antigravity

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

func swarmDirForConv(brainDir, convID string) string {
	if brainDir == "" || convID == "" {
		return ""
	}
	return filepath.Join(brainDir, convID, ".system_generated", "swarm")
}

func HasSwarmDir(brainDir, convID string) bool {
	sd := swarmDirForConv(brainDir, convID)
	if sd == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(sd, "members.json"))
	return err == nil && !info.IsDir()
}

func parseBoardTimestampMs(raw string) int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local); err == nil {
		return t.UnixMilli()
	}
	return parseRFC3339Ms(s)
}

func deriveSwarmMemberStatus(phase, wakeMode string, killed bool) conduitv2.SubagentStatus {
	upperPhase := strings.ToUpper(strings.TrimSpace(phase))
	lowerWake := strings.ToLower(strings.TrimSpace(wakeMode))
	if killed || upperPhase == "KILLED" {
		return conduitv2.SubagentStatus_SUBAGENT_STATUS_KILLED
	}
	if upperPhase == "STOPPED" {
		return conduitv2.SubagentStatus_SUBAGENT_STATUS_STOPPED
	}
	if lowerWake == "working" {
		return conduitv2.SubagentStatus_SUBAGENT_STATUS_WORKING
	}
	return conduitv2.SubagentStatus_SUBAGENT_STATUS_WAITING
}

// ParseSwarmFromDir parses Antigravity's local swarm files (members.json, plan.json, board.jsonl)
// into a transport-agnostic L1 SubagentGraph.
func ParseSwarmFromDir(parentSessionID, swarmDir string, boardLimit int32) (*conduitv2.SubagentGraph, error) {
	if boardLimit <= 0 {
		boardLimit = 30
	}
	graph := &conduitv2.SubagentGraph{
		ParentSessionId: parentSessionID,
		UpdatedAtMs:     time.Now().UnixMilli(),
	}

	// 1. plan.json (optional)
	taskSummaries := make(map[string]string)
	if rawPlan, err := os.ReadFile(filepath.Join(swarmDir, "plan.json")); err == nil {
		var plan struct {
			Goal struct {
				Title string `json:"title"`
				Line  string `json:"line"`
			} `json:"goal"`
			Tasks   map[string]string `json:"tasks"`
			Threads []struct {
				ID    string   `json:"id"`
				Title string   `json:"title"`
				Goal  string   `json:"goal"`
				Tasks []string `json:"tasks"`
			} `json:"threads"`
		}
		if json.Unmarshal(rawPlan, &plan) == nil {
			graph.GoalTitle = plan.Goal.Title
			graph.GoalLine = plan.Goal.Line
			if plan.Tasks != nil {
				taskSummaries = plan.Tasks
			}
			for _, th := range plan.Threads {
				graph.Threads = append(graph.Threads, &conduitv2.SubagentThread{
					Id:          th.ID,
					Title:       th.Title,
					Goal:        th.Goal,
					MemberNames: th.Tasks,
				})
			}
		}
	}

	// 2. members.json
	membersPath := filepath.Join(swarmDir, "members.json")
	var membersMtimeMs int64
	if st, err := os.Stat(membersPath); err == nil {
		membersMtimeMs = st.ModTime().UnixMilli()
	}
	if rawMembers, err := os.ReadFile(membersPath); err == nil {
		var mDoc struct {
			Title   string `json:"title"`
			Members map[string]struct {
				ConversationID string          `json:"conversation_id"`
				Role           string          `json:"role"`
				Phase          string          `json:"phase"`
				WakeMode       string          `json:"wake_mode"`
				Killed         bool            `json:"killed"`
				Model          string          `json:"model"`
				AppliedModel   string          `json:"applied_model"`
				WaitSince      json.RawMessage `json:"wait_since"`
			} `json:"members"`
		}
		if err := json.Unmarshal(rawMembers, &mDoc); err == nil {
			graph.Title = mDoc.Title
			names := make([]string, 0, len(mDoc.Members))
			for name := range mDoc.Members {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				m := mDoc.Members[name]
				model := m.AppliedModel
				if model == "" {
					model = m.Model
				}
				sid := ""
				if m.ConversationID != "" {
					sid = CanonicalSessionID(m.ConversationID)
				}
				isCoord := strings.EqualFold(m.Role, "coordinator")
				graph.Nodes = append(graph.Nodes, &conduitv2.SubagentNode{
					SessionId:     sid,
					Name:          name,
					Role:          m.Role,
					Model:         model,
					Status:        deriveSwarmMemberStatus(m.Phase, m.WakeMode, m.Killed),
					TaskSummary:   taskSummaries[name],
					UpdatedAtMs:   membersMtimeMs,
					IsCoordinator: isCoord,
				})
			}
		}
	}

	// Sort coordinator first, then working, then waiting, then stopped/killed.
	statusRank := func(n *conduitv2.SubagentNode) int {
		if n.IsCoordinator {
			return 0
		}
		switch n.Status {
		case conduitv2.SubagentStatus_SUBAGENT_STATUS_WORKING:
			return 1
		case conduitv2.SubagentStatus_SUBAGENT_STATUS_WAITING:
			return 2
		case conduitv2.SubagentStatus_SUBAGENT_STATUS_STOPPED:
			return 3
		default:
			return 4
		}
	}
	sort.SliceStable(graph.Nodes, func(i, j int) bool {
		ri, rj := statusRank(graph.Nodes[i]), statusRank(graph.Nodes[j])
		if ri != rj {
			return ri < rj
		}
		return graph.Nodes[i].Name < graph.Nodes[j].Name
	})

	// 3. board.jsonl (latest boardLimit messages)
	if f, err := os.Open(filepath.Join(swarmDir, "board.jsonl")); err == nil {
		defer f.Close()
		indexed, _, _ := readCompleteLines(f, 0)
		start := 0
		if len(indexed) > int(boardLimit) {
			start = len(indexed) - int(boardLimit)
		}
		for _, il := range indexed[start:] {
			var msg struct {
				Seq   uint64 `json:"seq"`
				Agent string `json:"agent"`
				Text  string `json:"text"`
				Time  string `json:"time"`
				Kind  string `json:"kind"`
			}
			if json.Unmarshal(il.raw, &msg) == nil && msg.Seq > 0 {
				graph.BoardMessages = append(graph.BoardMessages, &conduitv2.SwarmBoardMessage{
					Seq:         msg.Seq,
					Sender:      msg.Agent,
					Text:        truncateString(msg.Text, 2048),
					TimestampMs: parseBoardTimestampMs(msg.Time),
					Kind:        msg.Kind,
				})
			}
		}
	}

	return graph, nil
}

// GetSubagentGraph implements adapter.SubagentGraphProvider.
func (a *Adapter) GetSubagentGraph(ctx context.Context, sessionID string, boardLimit int32) (*conduitv2.SubagentGraph, error) {
	a.mu.Lock()
	sess := a.sessions[sessionID]
	a.mu.Unlock()

	nativeID := strings.TrimPrefix(sessionID, "agy:")
	if sess != nil && sess.NativeId != "" {
		nativeID = sess.NativeId
	}

	var graph *conduitv2.SubagentGraph
	sd := swarmDirForConv(a.sidecar.BrainDir(), nativeID)
	if HasSwarmDir(a.sidecar.BrainDir(), nativeID) {
		g, err := ParseSwarmFromDir(sessionID, sd, boardLimit)
		if err == nil {
			graph = g
		}
	}

	// Overlay or fallback via ConversationService ListChildConversations when available.
	if a.sidecar.HasLS() {
		childCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if children, err := a.sidecar.ListChildConversations(childCtx, nativeID); err == nil && len(children) > 0 {
			if graph == nil {
				graph = &conduitv2.SubagentGraph{
					ParentSessionId: sessionID,
					UpdatedAtMs:     time.Now().UnixMilli(),
				}
				for _, ch := range children {
					st := conduitv2.SubagentStatus_SUBAGENT_STATUS_WAITING
					if mapRunState(ch.State.RunState) == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
						st = conduitv2.SubagentStatus_SUBAGENT_STATUS_WORKING
					}
					name := strings.TrimSpace(ch.Annotations.Title)
					if name == "" {
						name = strings.TrimSpace(ch.State.Summary)
					}
					if name == "" {
						name = truncateRunes(ch.ID, 8)
					}
					graph.Nodes = append(graph.Nodes, &conduitv2.SubagentNode{
						SessionId:   CanonicalSessionID(ch.ID),
						Name:        name,
						Role:        "worker",
						Status:      st,
						UpdatedAtMs: parseRFC3339Ms(ch.State.UpdateTime),
					})
				}
			} else {
				type childOverlay struct {
					status   conduitv2.SessionStatus
					updateMs int64
				}
				bySID := make(map[string]childOverlay, len(children))
				for _, ch := range children {
					bySID[CanonicalSessionID(ch.ID)] = childOverlay{
						status:   mapRunState(ch.State.RunState),
						updateMs: parseRFC3339Ms(ch.State.UpdateTime),
					}
				}
				for _, n := range graph.Nodes {
					if ov, ok := bySID[n.SessionId]; ok {
						if ov.updateMs > 0 {
							n.UpdatedAtMs = ov.updateMs
						}
						if n.Status != conduitv2.SubagentStatus_SUBAGENT_STATUS_KILLED &&
							n.Status != conduitv2.SubagentStatus_SUBAGENT_STATUS_STOPPED &&
							ov.status == conduitv2.SessionStatus_SESSION_STATUS_RUNNING {
							n.Status = conduitv2.SubagentStatus_SUBAGENT_STATUS_WORKING
						}
					}
				}
			}
		}
	}

	if graph == nil {
		graph = &conduitv2.SubagentGraph{
			ParentSessionId: sessionID,
			UpdatedAtMs:     time.Now().UnixMilli(),
		}
	}

	// Lazily register read-only subagent sessions for non-coordinator Swarm workers so
	// mobile drill-down (AttachSession + HydrateSession) succeeds without surfacing
	// subagents in the top-level session list.
	if a.sink != nil && len(graph.Nodes) > 0 {
		parentTitle := ""
		workspaceRoot := ""
		if sess != nil {
			parentTitle = sess.Title
			if sess.Project != nil {
				workspaceRoot = sess.Project.WorkspaceRoot
			}
		}
		a.ensureWorkerSessions(sessionID, parentTitle, workspaceRoot, graph.Nodes)
	}
	return graph, nil
}

func subagentReadOnlyCapabilities() *conduitv2.Capabilities {
	return &conduitv2.Capabilities{
		InteractiveApproval:          conduitv2.ApprovalCapability_APPROVAL_CAPABILITY_NONE,
		StreamingGranularity:         conduitv2.StreamingGranularity_STREAMING_GRANULARITY_TURN,
		Interrupt:                    conduitv2.InterruptCapability_INTERRUPT_CAPABILITY_NONE,
		SendMessage:                  false,
		CreateSession:                false,
		AttachExistingDesktopSession: true,
		HistoryPagination:            true,
		FileAccess:                   true,
		ModelScope:                   conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
		SlashCommandScope:            conduitv2.ControlScope_CONTROL_SCOPE_UNSUPPORTED,
		PermissionScope:              conduitv2.ControlScope_CONTROL_SCOPE_READ_ONLY,
	}
}

func (a *Adapter) ensureWorkerSessions(parentSID, parentTitle, workspaceRoot string, nodes []*conduitv2.SubagentNode) {
	nowMs := time.Now().UnixMilli()
	brainDir := a.sidecar.BrainDir()
	var toUpsert []*conduitv2.Session

	a.mu.Lock()
	for _, n := range nodes {
		if n == nil || n.IsCoordinator || n.SessionId == "" || n.SessionId == parentSID {
			continue
		}
		if existing, exists := a.sessions[n.SessionId]; exists {
			changed := false
			if existing.Kind != conduitv2.SessionKind_SESSION_KIND_SUBAGENT {
				existing.Kind = conduitv2.SessionKind_SESSION_KIND_SUBAGENT
				changed = true
			}
			if existing.Collaboration == nil {
				existing.Collaboration = &conduitv2.CollaborationSummary{}
			}
			if existing.Collaboration.ParentSessionId == "" {
				existing.Collaboration.ParentSessionId = parentSID
				changed = true
			}
			if existing.Collaboration.RootSessionId == "" {
				existing.Collaboration.RootSessionId = parentSID
				changed = true
			}
			if existing.Collaboration.ParentTitle == "" && parentTitle != "" {
				existing.Collaboration.ParentTitle = parentTitle
				changed = true
			}
			if existing.Capabilities == nil || existing.Capabilities.SendMessage {
				existing.Capabilities = subagentReadOnlyCapabilities()
				changed = true
			}
			if changed {
				toUpsert = append(toUpsert, existing)
			}
			continue
		}
		convID := strings.TrimPrefix(n.SessionId, "agy:")
		title := strings.TrimSpace(n.Name)
		if title == "" {
			title = n.SessionId
		}
		status := conduitv2.SessionStatus_SESSION_STATUS_IDLE
		if n.Status == conduitv2.SubagentStatus_SUBAGENT_STATUS_WORKING {
			status = conduitv2.SessionStatus_SESSION_STATUS_RUNNING
		}
		ts := n.UpdatedAtMs
		if ts <= 0 {
			ts = nowMs
		}
		var proj *conduitv2.ProjectRef
		if workspaceRoot != "" {
			proj = &conduitv2.ProjectRef{WorkspaceRoot: workspaceRoot}
		}
		var activeModel *conduitv2.ModelSelection
		if n.Model != "" {
			activeModel = &conduitv2.ModelSelection{ModelId: n.Model, DisplayLabel: n.Model}
		}
		ws := &conduitv2.Session{
			SessionId:    n.SessionId,
			AgentId:      AgentID,
			NativeId:     convID,
			Origin:       conduitv2.SessionOrigin_SESSION_ORIGIN_ATTACHED,
			Kind:         conduitv2.SessionKind_SESSION_KIND_SUBAGENT,
			Title:        title,
			Project:      proj,
			Activity:     &conduitv2.ActivityState{Status: status},
			ActiveModel:  activeModel,
			Collaboration: &conduitv2.CollaborationSummary{
				ParentSessionId: parentSID,
				RootSessionId:   parentSID,
				ParentTitle:     parentTitle,
			},
			CreatedAtMs:  ts,
			UpdatedAtMs:  ts,
			Capabilities: subagentReadOnlyCapabilities(),
		}
		a.sessions[n.SessionId] = ws
		a.metas[n.SessionId] = &sessionMeta{}
		if brainDir != "" && convID != "" {
			tp := filepath.Join(brainDir, convID, ".system_generated", "logs", "transcript.jsonl")
			a.transcriptPaths[n.SessionId] = PreferFullTranscriptPath(tp)
		}
		toUpsert = append(toUpsert, ws)
	}
	a.mu.Unlock()

	for _, ws := range toUpsert {
		_ = a.sink.UpsertSession(ws)
	}
}
