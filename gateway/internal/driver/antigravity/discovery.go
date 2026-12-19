package antigravity

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
)

func (d *Driver) ColdDiscover(ctx context.Context, env driver.AccountEnv) ([]model.FactSessionDiscovered, error) {
	client := NewSidecarClientWithConfig(d.cfg)
	convs, _, fromLS, err := client.ListConversationsWithStatus(ctx)
	if err != nil && len(convs) == 0 {
		convs = client.scanBrainDirFallback()
		fromLS = false
	}
	return d.convsToFacts(env.AccountID, convs, fromLS), nil
}

func (r *Runtime) Discover(ctx context.Context) ([]model.FactSessionDiscovered, error) {
	convs, _, fromLS, err := r.client.ListConversationsWithStatus(ctx)
	if err != nil && len(convs) == 0 {
		return nil, err
	}
	return r.driver.convsToFacts(r.env.AccountID, convs, fromLS), nil
}

func (r *Runtime) ReconcileMissingSessions(ctx context.Context, req driver.ReconcileRequest) (driver.ReconcileResponse, error) {
	out := make(map[string]driver.ReconcileResult)
	if !r.client.HasLS() {
		return driver.ReconcileResponse{Results: out}, nil
	}
	for _, id := range req.NativeIDs {
		if len(out) >= 50 || ctx.Err() != nil {
			break
		}
		if _, seen := out[id]; seen || strings.TrimSpace(id) == "" {
			continue
		}
		conv, err := r.client.GetConversation(ctx, id)
		out[id] = classifyMissing(conv, err)
	}
	return driver.ReconcileResponse{Results: out}, nil
}

func classifyMissing(conv *Conversation, err error) driver.ReconcileResult {
	switch {
	case errors.Is(err, ErrIsSideQuestion):
		return driver.ReconcileResult{Action: driver.ReconcileReclassify, NewKind: model.SessionKindBranch}
	case errors.Is(err, ErrConversationNotFound):
		return driver.ReconcileResult{Action: driver.ReconcileDelete}
	case err != nil || conv == nil:
		return driver.ReconcileResult{}
	case conv.Metadata.ParentConversationID != "":
		return driver.ReconcileResult{Action: driver.ReconcileReclassify, NewKind: model.SessionKindSubagent}
	case conv.Annotations.Archived:
		return driver.ReconcileResult{Action: driver.ReconcileArchive, Archived: true}
	}
	return driver.ReconcileResult{}
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (d *Driver) convsToFacts(accountID string, convs []Conversation, fromLS bool) []model.FactSessionDiscovered {
	now := time.Now().UnixMilli()
	baseCaps := d.Capabilities()
	brainDir := NewSidecarClientWithConfig(d.cfg).BrainDir()
	out := make([]model.FactSessionDiscovered, 0, len(convs))
	for _, c := range convs {
		if c.ID == "" {
			continue
		}
		title := strings.TrimSpace(c.Annotations.Title)
		if title == "" {
			title = strings.TrimSpace(c.State.Summary)
		}
		if title == "" {
			title = c.ID
		}
		parentNat := strings.TrimSpace(c.Metadata.ParentConversationID)
		if strings.EqualFold(parentNat, "swarm") {
			// #459: Treat LS parent="swarm" as parentless; real parent is bound via members.json T3 topology.
			parentNat = ""
		}
		kind := model.SessionKindUser
		if c.FallbackKind != model.SessionKindUnspecified {
			kind = c.FallbackKind
		} else if parentNat != "" {
			kind = model.SessionKindSubagent
		} else if strings.HasPrefix(title, "@[Quote]") {
			kind = model.SessionKindBranch
		}
		caps := baseCaps.ForSessionKind(kind)
		createdMs := parseRFC3339Ms(c.Metadata.CreateTime)
		updatedMs := parseRFC3339Ms(c.State.UpdateTime)
		if createdMs == 0 {
			createdMs = now
		}
		if updatedMs == 0 {
			updatedMs = createdMs
		}
		var authRoots []string
		if brainDir != "" {
			authRoots = append(authRoots, filepath.Join(brainDir, c.ID))
		}
		tPath := TranscriptPath(brainDir, c.ID)
		hasOlder := false
		var activeModel *model.ModelSelection
		if tInfo, err := os.Stat(tPath); err == nil {
			hasOlder = true
			// #400 #2, #405 P0-5: Hydrate initial ActiveConfig.Model only for recent non-archived sessions
			// to avoid synchronously reading 512 KiB across 1,000 cold/archived transcripts!
			if !c.Annotations.Archived && time.Since(tInfo.ModTime()) <= ModelHydrateMtimeWindow {
				_, activeModel = ComputeSessionContextUsage(tPath)
			}
		}
		wsRoot := strings.TrimSpace(c.Metadata.ProjectID)
		if wsRoot != "" && !filepath.IsAbs(wsRoot) {
			wsRoot = ""
		}
		var virtWsID, virtWsName string
		groupID := firstNonEmptyStr(c.Annotations.ConversationGroupID, c.Metadata.ProjectID)
		if groupID != "" && !strings.EqualFold(groupID, "outside-of-project") {
			if p, ok := d.projects.Get(groupID); ok {
				if p.IsBackground {
					kind = model.SessionKindBackground
				} else if p.WorkspacePath != "" {
					wsRoot = p.WorkspacePath
					if len(p.WorkspacePaths) > 1 {
						authRoots = append(authRoots, p.WorkspacePaths[1:]...)
					}
				} else {
					virtWsID = "agy-project:" + p.ID
					virtWsName = p.Name
				}
			}
		}
		out = append(out, model.FactSessionDiscovered{
			FactMeta:             model.FactMeta{SID: CanonicalSessionID(c.ID), TsMs: now},
			AgentID:              AgentID,
			AccountID:            accountID,
			NativeID:             c.ID,
			Title:                title,
			WorkspaceRoot:        wsRoot,
			VirtualWorkspaceID:   virtWsID,
			VirtualWorkspaceName: virtWsName,
			AuthorizedRoots:      authRoots,
			Origin:               model.SessionOriginAttached,
			Kind:                 kind,
			ParentNativeID:       parentNat,
			Model:                activeModel,
			Capabilities:         &caps,
			CreatedAtMs:          createdMs,
			UpdatedAtMs:          updatedMs,
			HasOlderHistory:      hasOlder,
			Pinned:               c.Annotations.Pinned,
			Starred:              c.Annotations.Starred,
			Archived:             c.Annotations.Archived,
			TitleAuthoritative:   fromLS, HasRemoteAnnotations: fromLS, AllowRevive: fromLS,
		})
	}
	return out
}

func (d *Driver) BackfillUsage(ctx context.Context, env driver.AccountEnv, sinceMs int64) []model.UsageLedgerEntry {
	brainDir := NewSidecarClientWithConfig(d.cfg).BrainDir()
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}
	var out []model.UsageLedgerEntry
	// #432 P1-5: Build worker -> parent map from Swarm members.json so worker usage rolls up to root session.
	workerToParent := make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() || !isUUIDLike(e.Name()) || !HasSwarmDir(brainDir, e.Name()) {
			continue
		}
		if g, err := ParseSwarmFromDir(CanonicalSessionID(e.Name()), swarmDirForConv(brainDir, e.Name()), 0); err == nil {
			for _, node := range g.Nodes {
				wID := strings.TrimPrefix(strings.TrimPrefix(node.SessionID, "agy:"), AgentID+":")
				if wID != "" && wID != e.Name() {
					workerToParent[wID] = e.Name()
				}
			}
		}
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		if !e.IsDir() || !isUUIDLike(e.Name()) {
			continue
		}
		tPath := TranscriptPath(brainDir, e.Name())
		info, err := os.Stat(tPath)
		if err != nil || info.ModTime().UnixMilli() < sinceMs {
			continue
		}
		targetConvID := e.Name()
		if pID, ok := workerToParent[e.Name()]; ok {
			targetConvID = pID
		}
		sid := CanonicalSessionID(targetConvID)
		parsed, _ := TailTranscriptFromOffset(tPath, sid, env.AccountID, e.Name(), 0)
		for idx, p := range parsed {
			if p.UsageFact == nil || p.UsageFact.TsMs < sinceMs {
				continue
			}
			u := p.UsageFact
			dedupeID := "bf_agy_" + ids.HashString(fmt.Sprintf("%s|%d|%d|%d|%d", e.Name(), idx, u.TsMs, u.InputTokens, u.OutputTokens))
			out = append(out, model.UsageLedgerEntry{
				ID:              dedupeID,
				TsMs:            u.TsMs,
				AgentID:         AgentID,
				AccountID:       env.AccountID,
				SessionID:       sid,
				ModelID:         u.ModelID,
				ModelLabel:      u.ModelLabel,
				ModelGroup:      u.ModelGroup,
				InputTokens:     u.InputTokens,
				CacheReadTokens: u.CacheReadTokens,
				OutputTokens:    u.OutputTokens,
				ReasoningTokens: u.ReasoningTokens,
				Calls:           1,
			})
		}
	}
	return out
}

const projectCacheTTL = 15 * time.Second

// ProjectInfo summarizes one Antigravity project from ~/.gemini/config/projects/*.json (#388 1(c)).
type ProjectInfo struct {
	ID             string
	Name           string
	WorkspacePath  string
	WorkspacePaths []string
	IsBackground   bool
}

type projectCache struct {
	mu           sync.Mutex
	dir          string
	loadedAt     time.Time
	dirModTime   time.Time
	projectsByID map[string]ProjectInfo
}

func resolveProjectsDir(dataDir string) string {
	if gemDir := strings.TrimSpace(os.Getenv("ANTIGRAVITY_GEMINI_DIR")); gemDir != "" {
		return filepath.Join(gemDir, "config", "projects")
	}
	if dataDir != "" {
		cand := filepath.Join(filepath.Dir(dataDir), "config", "projects")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			return cand
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".gemini", "config", "projects")
	}
	return ""
}

func newProjectCache(projectsDir string) *projectCache {
	return &projectCache{
		dir:          projectsDir,
		projectsByID: make(map[string]ProjectInfo),
	}
}

func (c *projectCache) Get(projectID string) (ProjectInfo, bool) {
	if c == nil || projectID == "" || c.dir == "" {
		return ProjectInfo{}, false
	}
	c.refreshIfNeeded()
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.projectsByID[projectID]
	return p, ok
}

func (c *projectCache) refreshIfNeeded() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dir == "" {
		return
	}
	info, err := os.Stat(c.dir)
	if err != nil || !info.IsDir() {
		return
	}
	if !c.loadedAt.IsZero() && time.Since(c.loadedAt) < projectCacheTTL && info.ModTime().Equal(c.dirModTime) {
		return
	}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	loaded := make(map[string]ProjectInfo, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(c.dir, e.Name()))
		if err != nil {
			continue
		}
		if p, ok := ParseProjectJSON(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())), raw); ok {
			loaded[p.ID] = p
		}
	}
	c.projectsByID = loaded
	c.dirModTime = info.ModTime()
	c.loadedAt = time.Now()
}

func ParseProjectJSON(fallbackID string, raw []byte) (ProjectInfo, bool) {
	var doc struct {
		ID               string `json:"id"`
		Name             string `json:"name"`
		ProjectResources struct {
			Resources []struct {
				FolderURI string `json:"folderUri"`
			} `json:"resources"`
		} `json:"projectResources"`
		Sidecar *struct {
			SidecarID string `json:"sidecarId"`
		} `json:"sidecar"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ProjectInfo{}, false
	}
	id := strings.TrimSpace(doc.ID)
	if id == "" {
		id = strings.TrimSpace(fallbackID)
	}
	if id == "" {
		return ProjectInfo{}, false
	}
	wsPath := ""
	var paths []string
	for _, resource := range doc.ProjectResources.Resources {
		raw := strings.TrimSpace(resource.FolderURI)
		if strings.Contains(raw, "://") {
			u, err := url.Parse(raw)
			if err != nil || u.Scheme != "file" || u.Path == "" {
				continue
			}
		}
		p := DecodeFileURI(raw)
		slash := filepath.ToSlash(p)
		if p == "" || (!filepath.IsAbs(p) && !strings.HasPrefix(slash, "/") && !(len(slash) > 2 && slash[1:3] == ":/")) {
			continue
		}
		if wsPath == "" {
			wsPath = p
		}
		paths = append(paths, p)
	}
	name := strings.TrimSpace(doc.Name)
	if name == "" && wsPath != "" {
		name = filepath.Base(wsPath)
	}
	if name == "" {
		name = id
	}
	isBg := doc.Sidecar != nil && strings.TrimSpace(doc.Sidecar.SidecarID) != ""
	return ProjectInfo{
		ID:             id,
		Name:           name,
		WorkspacePath:  wsPath,
		WorkspacePaths: paths,
		IsBackground:   isBg,
	}, true
}

func DecodeFileURI(rawURI string) string {
	s := strings.TrimSpace(rawURI)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(strings.ToLower(s), "file://") {
		return filepath.Clean(s)
	}
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	p := u.Path
	if unesc, err := url.PathUnescape(p); err == nil {
		p = unesc
	}
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.Clean(p)
}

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

func (c *projectCache) FindByWorkspacePath(rootPath string) (string, bool) {
	if c == nil || rootPath == "" {
		return "", false
	}
	normalize := func(p string) string {
		p = filepath.ToSlash(filepath.Clean(strings.ReplaceAll(p, "\\", "/")))
		if runtime.GOOS == "windows" || len(p) > 1 && p[1] == ':' || strings.HasPrefix(p, "//") {
			return strings.ToLower(p)
		}
		return p
	}
	root := normalize(rootPath)
	c.refreshIfNeeded()
	c.mu.Lock()
	defer c.mu.Unlock()
	var match string
	for id, p := range c.projectsByID {
		found := p.WorkspacePath != "" && normalize(p.WorkspacePath) == root
		for _, path := range p.WorkspacePaths {
			if normalize(path) == root {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		if match != "" {
			return "", false
		}
		match = id
	}
	return match, match != ""
}

func (r *Runtime) IsReconcileFresh(driver.ReconcileRequest, uint64) bool { return true }
