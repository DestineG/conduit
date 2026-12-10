package antigravity

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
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

func deriveSwarmMemberStatus(phase, wakeMode string, killed bool) model.SubagentStatus {
	upperPhase := strings.ToUpper(strings.TrimSpace(phase))
	lowerWake := strings.ToLower(strings.TrimSpace(wakeMode))
	if killed || upperPhase == "KILLED" {
		return model.SubagentStatusKilled
	}
	if upperPhase == "STOPPED" {
		return model.SubagentStatusStopped
	}
	if lowerWake == "working" {
		return model.SubagentStatusWorking
	}
	return model.SubagentStatusWaiting
}

// ParseSwarmFromDir parses Antigravity's local swarm files (members.json, plan.json, board.jsonl)
// into a pure model.SubagentGraph.
func ParseSwarmFromDir(parentSessionID, swarmDir string, boardLimit int) (*model.SubagentGraph, error) {
	if boardLimit <= 0 {
		boardLimit = 30
	}
	graph := &model.SubagentGraph{
		ParentSessionID: parentSessionID,
		UpdatedAtMs:     time.Now().UnixMilli(),
	}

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
				graph.Threads = append(graph.Threads, model.SubagentThread{
					ID:          th.ID,
					Title:       th.Title,
					Goal:        th.Goal,
					MemberNames: th.Tasks,
				})
			}
		}
	}

	membersPath := filepath.Join(swarmDir, "members.json")
	var membersMtimeMs int64
	if st, err := os.Stat(membersPath); err == nil {
		membersMtimeMs = st.ModTime().UnixMilli()
	}
	if rawMembers, err := os.ReadFile(membersPath); err == nil {
		var mDoc struct {
			Title   string `json:"title"`
			Members map[string]struct {
				ConversationID string `json:"conversation_id"`
				Role           string `json:"role"`
				Phase          string `json:"phase"`
				WakeMode       string `json:"wake_mode"`
				Killed         bool   `json:"killed"`
				Model          string `json:"model"`
				AppliedModel   string `json:"applied_model"`
			} `json:"members"`
		}
		if json.Unmarshal(rawMembers, &mDoc) == nil {
			graph.Title = mDoc.Title
			names := make([]string, 0, len(mDoc.Members))
			for name := range mDoc.Members {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				m := mDoc.Members[name]
				mdl := m.AppliedModel
				if mdl == "" {
					mdl = m.Model
				}
				sid := ""
				if m.ConversationID != "" {
					sid = CanonicalSessionID(m.ConversationID)
				}
				graph.Nodes = append(graph.Nodes, model.SubagentNode{
					SessionID:     sid,
					Name:          name,
					Role:          m.Role,
					Model:         mdl,
					Status:        deriveSwarmMemberStatus(m.Phase, m.WakeMode, m.Killed),
					TaskSummary:   taskSummaries[name],
					UpdatedAtMs:   membersMtimeMs,
					IsCoordinator: strings.EqualFold(m.Role, "coordinator"),
				})
			}
		}
	}

	statusRank := func(n model.SubagentNode) int {
		if n.IsCoordinator {
			return 0
		}
		switch n.Status {
		case model.SubagentStatusWorking:
			return 1
		case model.SubagentStatusWaiting:
			return 2
		default:
			return 3
		}
	}
	sort.SliceStable(graph.Nodes, func(i, j int) bool {
		ri, rj := statusRank(graph.Nodes[i]), statusRank(graph.Nodes[j])
		if ri != rj {
			return ri < rj
		}
		return graph.Nodes[i].Name < graph.Nodes[j].Name
	})

	// board.jsonl (newest tail up to boardLimit)
	if f, err := os.Open(filepath.Join(swarmDir, "board.jsonl")); err == nil {
		defer f.Close()
		var msgs []model.SwarmBoardMessage
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 2*1024*1024)
		for sc.Scan() {
			var row struct {
				Seq    uint64 `json:"seq"`
				Agent  string `json:"agent"`
				Sender string `json:"sender"`
				Text   string `json:"text"`
				Time   string `json:"time"`
				Kind   string `json:"kind"`
			}
			if json.Unmarshal(sc.Bytes(), &row) != nil || row.Text == "" {
				continue
			}
			sender := row.Agent
			if sender == "" {
				sender = row.Sender
			}
			msgs = append(msgs, model.SwarmBoardMessage{
				Seq:         row.Seq,
				Sender:      sender,
				Text:        row.Text,
				TimestampMs: parseBoardTimestampMs(row.Time),
				Kind:        row.Kind,
			})
		}
		if len(msgs) > boardLimit {
			msgs = msgs[len(msgs)-boardLimit:]
		}
		graph.BoardMessages = msgs
	}

	return graph, nil
}
