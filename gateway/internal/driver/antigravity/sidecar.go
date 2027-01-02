package antigravity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
)

// VerifiedConversationServiceMethods is the single static source of truth for officially documented
// Antigravity product.v1.ConversationService RPCs (conversations/SKILL.md; #534/#535).
// Any method not in this allowlist is rejected before sending HTTP requests.
var VerifiedConversationServiceMethods = map[string]bool{
	"CreateConversation": true,
	"ListConversations":  true,
	"GetConversation":    true,
	"UpdateConversation": true,
	"DeleteConversation": true,
}

// VerifiedAgentAPICommands is the static allowlist of verified agentapi CLI subcommands (#534/#535).
var VerifiedAgentAPICommands = map[string]bool{
	"get-conversation-metadata": true,
	"new-conversation":          true,
	"send-message":              true,
}

const (
	ModeSidecarFull        = "sidecar_full"
	ModeSidecarAgentAPI    = "sidecar_agentapi"
	ModeStandaloneAgy      = "standalone_agy"
	ModeStandaloneReadOnly = "standalone_readonly"
)

var (
	ErrConversationNotFound = errors.New("antigravity: conversation not found")
	ErrIsSideQuestion       = errors.New("antigravity: conversation is side question")
)

// EnvProbe summarizes detected Antigravity integration channels using non-secret values only (#400 #6).
type EnvProbe struct {
	Mode           string `json:"mode"`
	HasLSAddr      bool   `json:"has_ls_addr"`
	HasCSRF        bool   `json:"has_csrf"`
	HasAgentAPI    bool   `json:"has_agentapi"`
	HasAgy         bool   `json:"has_agy"`
	DataDir        string `json:"data_dir"`
	ConfigDir      string `json:"config_dir"`
	BrainDir       string `json:"brain_dir"`
	BrainDirExists bool   `json:"brain_dir_exists"`
}

type Conversation struct {
	captured time.Time // local monotonic start of the LS request
	ID       string    `json:"id"`
	Metadata struct {
		CreateTime           string   `json:"createTime"`
		ProjectID            string   `json:"projectId"`
		EnvironmentID        string   `json:"environmentId"`
		ParentConversationID string   `json:"parentConversationId"`
		RootConversationID   string   `json:"rootConversationId"`
		Tags                 []string `json:"tags"`
	} `json:"metadata"`
	Annotations struct {
		Title               string   `json:"title"`
		Tags                []string `json:"tags"`
		Archived            bool     `json:"archived"`
		Pinned              bool     `json:"pinned"`
		Starred             bool     `json:"starred"`
		ConversationGroupID string   `json:"conversationGroupId"`
	} `json:"annotations"`
	State struct {
		Summary    string `json:"summary"`
		RunState   string `json:"runState"`
		UpdateTime string `json:"updateTime"`
	} `json:"state"`
	FallbackKind model.SessionKind `json:"-"`
}

type SidecarClient struct {
	childTokens       sync.Map // parent ID -> next page token
	lsAddr            string
	csrfToken         string
	agentAPIBin       string
	agentAPIDirectExe bool
	agyBin            string
	dataDir           string
	configDir         string
	httpClient        *http.Client
}

func ResolveDataDir(explicit string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return filepath.Clean(s)
	}
	if envDir := strings.TrimSpace(os.Getenv("ANTIGRAVITY_APP_DATA_DIR")); envDir != "" {
		return filepath.Clean(envDir)
	}
	if gemDir := strings.TrimSpace(os.Getenv("ANTIGRAVITY_GEMINI_DIR")); gemDir != "" {
		return filepath.Clean(filepath.Join(gemDir, "antigravity"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Clean(filepath.Join(home, ".gemini", "antigravity"))
	}
	return ""
}

func resolveConfigDir(explicit string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return filepath.Clean(s)
	}
	if gemDir := strings.TrimSpace(os.Getenv("ANTIGRAVITY_GEMINI_DIR")); gemDir != "" {
		return filepath.Clean(filepath.Join(gemDir, "config"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Clean(filepath.Join(home, ".gemini", "config"))
	}
	return ""
}

func resolveAgentAPIBinary(explicit, dataDir string) (string, bool) {
	if s := strings.TrimSpace(explicit); s != "" {
		if _, err := os.Stat(s); err == nil {
			return filepath.Clean(s), false
		}
		if p, err := procx.LookPath(s); err == nil {
			return p, false
		}
		return "", false
	}
	if exe := strings.TrimSpace(os.Getenv("ANTIGRAVITY_AGENTAPI_EXE")); exe != "" {
		if _, err := os.Stat(exe); err == nil {
			return filepath.Clean(exe), true
		}
	}
	if dataDir != "" {
		for _, name := range []string{"agentapi", "agentapi.exe", "agentapi.bat"} {
			p := filepath.Join(dataDir, "bin", name)
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p, false
			}
		}
	}
	for _, name := range []string{"agentapi", "agentapi.bat", "agentapi.exe"} {
		if p, err := procx.LookPath(name); err == nil {
			return p, false
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, cand := range []string{
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi.exe"),
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi.bat"),
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi"),
		} {
			if _, err := os.Stat(cand); err == nil {
				return cand, false
			}
		}
	}
	return "", false
}

func resolveAgyBinary(explicit string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		if _, err := os.Stat(s); err == nil {
			return filepath.Clean(s)
		}
		if p, err := procx.LookPath(s); err == nil {
			return p
		}
		return ""
	}
	if path := strings.TrimSpace(os.Getenv("ANTIGRAVITY_AGY_EXE")); path != "" {
		if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
			return filepath.Clean(path)
		}
	}
	for _, name := range []string{"agy", "agy.exe"} {
		if p, err := procx.LookPath(name); err == nil {
			return p
		}
	}
	if runtime.GOOS != "windows" {
		paths := []string{"/usr/local/bin/agy", "/opt/homebrew/bin/agy"}
		if home, err := os.UserHomeDir(); err == nil {
			paths = append([]string{filepath.Join(home, ".local", "bin", "agy")}, paths...)
		}
		for _, path := range paths {
			if fi, err := os.Stat(path); err == nil && !fi.IsDir() && fi.Mode()&0111 != 0 {
				return path
			}
		}
	} else if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		cand := filepath.Join(localAppData, "agy", "bin", "agy.exe")
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}

func NewSidecarClient(dataDir string) *SidecarClient {
	return NewSidecarClientWithConfig(Config{DataDir: dataDir})
}

func NewSidecarClientWithConfig(cfg Config) *SidecarClient {
	// #400 #1: Prefer ANTIGRAVITY_LS_ADDRESS (verified real env var), fallback to ANTIGRAVITY_LS_ADDR.
	lsAddr := strings.TrimSpace(cfg.LSAddress)
	if lsAddr == "" {
		lsAddr = strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	}
	if lsAddr == "" {
		lsAddr = strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDR"))
	}
	csrf := strings.TrimSpace(cfg.CSRFToken)
	if csrf == "" {
		csrf = strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	}
	agentBin, direct := resolveAgentAPIBinary(cfg.AgentAPIBinary, ResolveDataDir(cfg.DataDir))
	return &SidecarClient{
		lsAddr:            lsAddr,
		csrfToken:         csrf,
		agentAPIBin:       agentBin,
		agentAPIDirectExe: direct,
		agyBin:            resolveAgyBinary(cfg.AgyBinary),
		dataDir:           ResolveDataDir(cfg.DataDir),
		configDir:         resolveConfigDir(cfg.ConfigDir),
		httpClient:        &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *SidecarClient) DataDir() string   { return c.dataDir }
func (c *SidecarClient) ConfigDir() string { return c.configDir }
func (c *SidecarClient) BrainDir() string  { return filepath.Join(c.dataDir, "brain") }
func (c *SidecarClient) HasLS() bool       { return c.lsAddr != "" && c.csrfToken != "" }
func (c *SidecarClient) HasAgentAPI() bool { return c.agentAPIBin != "" }
func (c *SidecarClient) HasAgy() bool      { return c.agyBin != "" }
func (c *SidecarClient) CanSend() bool     { return c.HasAgentAPI() }

func (c *SidecarClient) BrainDirExists() bool {
	bd := c.BrainDir()
	if bd == "" {
		return false
	}
	info, err := os.Stat(bd)
	return err == nil && info.IsDir()
}

func (c *SidecarClient) Mode() string {
	if c.HasLS() {
		return ModeSidecarFull
	}
	if c.agentAPIBin != "" && os.Getenv("ANTIGRAVITY_CONVERSATION_ID") != "" {
		return ModeSidecarAgentAPI
	}
	if c.HasAgy() {
		return ModeStandaloneAgy
	}
	return ModeStandaloneReadOnly
}

func (c *SidecarClient) Probe() EnvProbe {
	return EnvProbe{
		Mode:           c.Mode(),
		HasLSAddr:      c.lsAddr != "",
		HasCSRF:        c.csrfToken != "",
		HasAgentAPI:    c.agentAPIBin != "",
		HasAgy:         c.agyBin != "",
		DataDir:        c.dataDir,
		ConfigDir:      c.configDir,
		BrainDir:       c.BrainDir(),
		BrainDirExists: c.BrainDirExists(),
	}
}

// callConversationService invokes the verified ConnectRPC endpoint
// /product.v1.ConversationService/<method> with Connect-Protocol-Version: 1 and x-antigravity-csrf-token.
func (c *SidecarClient) callConversationService(ctx context.Context, method string, reqBody any, respOut any) error {
	if !VerifiedConversationServiceMethods[method] {
		return model.NewError(model.ErrorCodeUnsupported, fmt.Sprintf("unverified ConversationService method %q", method))
	}
	if !c.HasLS() {
		return errors.New("ANTIGRAVITY_LS_ADDRESS / ANTIGRAVITY_CSRF_TOKEN not available")
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	base := c.lsAddr
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	targetURL := strings.TrimRight(base, "/") + "/product.v1.ConversationService/" + method
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", c.csrfToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		bodyStr := strings.TrimSpace(string(body))
		if strings.Contains(bodyStr, "CORTEX_TRAJECTORY_TYPE_SIDE_QUESTION") {
			return fmt.Errorf("%w: ConversationService.%s HTTP %d: %s", ErrIsSideQuestion, method, resp.StatusCode, bodyStr)
		}
		low := strings.ToLower(bodyStr)
		if resp.StatusCode == http.StatusNotFound || strings.Contains(low, `"code":"not_found"`) || strings.Contains(low, `"code": "not_found"`) {
			return fmt.Errorf("%w: ConversationService.%s HTTP %d: %s", ErrConversationNotFound, method, resp.StatusCode, bodyStr)
		}
		return fmt.Errorf("ConversationService.%s HTTP %d: %s", method, resp.StatusCode, bodyStr)
	}
	if respOut != nil && len(body) > 0 {
		if err := json.Unmarshal(body, respOut); err != nil {
			return fmt.Errorf("decode ConversationService.%s: %w", method, err)
		}
	}
	return nil
}

func (c *SidecarClient) ListConversationsPage(ctx context.Context, pageSize int, pageToken string, includeArchived bool) ([]Conversation, string, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	reqBody := map[string]any{
		"pageSize":        pageSize,
		"includeArchived": includeArchived,
	}
	if pageToken != "" {
		reqBody["pageToken"] = pageToken
	}
	var out struct {
		Conversations []Conversation `json:"conversations"`
		NextPageToken string         `json:"nextPageToken"`
	}
	captured := time.Now()
	if err := c.callConversationService(ctx, "ListConversations", reqBody, &out); err != nil {
		return nil, "", err
	}
	for i := range out.Conversations {
		out.Conversations[i].captured = captured
	}
	return out.Conversations, out.NextPageToken, nil
}

func (c *SidecarClient) ListConversations(ctx context.Context) ([]Conversation, error) {
	convs, _, _, err := c.ListConversationsWithStatus(ctx)
	return convs, err
}

// ListConversationsWithStatus returns (convs, complete, fromLS, err) so callers know
// whether the top-level list is authoritative and complete for LS reconciliation (#419).
func (c *SidecarClient) ListConversationsWithStatus(ctx context.Context) ([]Conversation, bool, bool, error) {
	if !c.HasLS() {
		return c.scanBrainDirFallback(), false, false, nil
	}
	var scan conversationScan
	rows, complete, fromLS, err := c.listRound(ctx, &scan, 200)
	if err != nil {
		return c.scanBrainDirFallback(), false, false, err
	}
	return rows, complete, fromLS, nil
}

func (c *SidecarClient) ListChildConversations(ctx context.Context, parentConvID string) ([]Conversation, bool, error) {
	var all []Conversation
	seen := map[string]bool{}
	saved, _ := c.childTokens.Load(parentConvID)
	token, _ := saved.(string)
	defer func() {
		if token == "" {
			c.childTokens.Delete(parentConvID)
		} else {
			c.childTokens.Store(parentConvID, token)
		}
	}()
	ctx, cancelRound := context.WithTimeout(ctx, 4*time.Second)
	defer cancelRound()
	for page := 0; page < 20; page++ {
		var out struct {
			Conversations []Conversation
			NextPageToken string
		}
		params := map[string]any{"pageSize": 100, "includeArchived": true, "parentConversationId": parentConvID}
		if token != "" {
			params["pageToken"] = token
		}
		pageCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		captured := time.Now()
		err := c.callConversationService(pageCtx, "ListConversations", params, &out)
		cancel()
		if err != nil {
			if page == 0 || ctx.Err() == nil {
				token = ""
			}
			return all, false, err
		}
		for i := range out.Conversations {
			out.Conversations[i].captured = captured
		}
		all = append(all, out.Conversations...)
		token = out.NextPageToken
		if token == "" {
			return all, true, nil
		}
		if seen[token] {
			token = ""
			break
		}
		seen[token] = true
	}
	return all, false, nil
}

func (c *SidecarClient) GetConversation(ctx context.Context, convID string) (*Conversation, error) {
	var raw json.RawMessage
	if err := c.callConversationService(ctx, "GetConversation", map[string]any{"conversationId": convID}, &raw); err != nil {
		return nil, err
	}
	var wrapped struct {
		Conversation *Conversation `json:"conversation"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Conversation != nil {
		if wrapped.Conversation.ID == "" {
			wrapped.Conversation.ID = convID
		}
		return wrapped.Conversation, nil
	}
	var direct Conversation
	if err := json.Unmarshal(raw, &direct); err != nil {
		return nil, err
	}
	return &direct, nil
}

func (c *SidecarClient) UpdateConversation(ctx context.Context, convID string, annotations map[string]any) (*Conversation, error) {
	var raw json.RawMessage
	if err := c.callConversationService(ctx, "UpdateConversation", map[string]any{
		"conversationId": convID,
		"annotations":    annotations,
	}, &raw); err != nil {
		return nil, err
	}
	var wrapped struct {
		Conversation *Conversation `json:"conversation"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Conversation != nil && wrapped.Conversation.ID != "" {
		return wrapped.Conversation, nil
	}
	var direct Conversation
	if err := json.Unmarshal(raw, &direct); err == nil && direct.ID != "" {
		return &direct, nil
	}
	return nil, nil
}

func (c *SidecarClient) DeleteConversation(ctx context.Context, convID string) error {
	return c.callConversationService(ctx, "DeleteConversation", map[string]any{
		"conversationId": convID,
	}, nil)
}

func (c *SidecarClient) CreateConversation(ctx context.Context, title, modelName, projectID string) (string, error) {
	payload := map[string]any{}
	if title != "" {
		payload["title"] = title
	}
	if modelName != "" {
		payload["model"] = modelName
	}
	if projectID != "" {
		payload["projectId"] = projectID
	}
	var out struct {
		Conversation   Conversation `json:"conversation"`
		ConversationID string       `json:"conversationId"`
	}
	if err := c.callConversationService(ctx, "CreateConversation", payload, &out); err != nil {
		return "", err
	}
	for _, id := range []string{out.Conversation.ID, out.ConversationID} {
		if id = strings.TrimSpace(id); id != "" {
			return id, nil
		}
	}
	return "", errors.New("antigravity: CreateConversation returned empty conversation ID")
}

func (c *SidecarClient) runAgentAPI(ctx context.Context, args ...string) ([]byte, error) {
	if len(args) == 0 || !VerifiedAgentAPICommands[args[0]] {
		cmd := ""
		if len(args) > 0 {
			cmd = args[0]
		}
		return nil, model.NewError(model.ErrorCodeUnsupported, fmt.Sprintf("unverified agentapi subcommand %q", cmd))
	}
	if c.agentAPIBin == "" {
		return nil, errors.New("agentapi executable not found")
	}
	fullArgs := args
	if c.agentAPIDirectExe {
		fullArgs = append([]string{"agentapi"}, args...)
	}
	// Ensure LS env vars are present when configured explicitly via Config as well as inherited os.Environ().
	var extraEnv []string
	if c.lsAddr != "" {
		extraEnv = append(extraEnv, "ANTIGRAVITY_LS_ADDRESS="+c.lsAddr)
	}
	if c.csrfToken != "" {
		extraEnv = append(extraEnv, "ANTIGRAVITY_CSRF_TOKEN="+c.csrfToken)
	}
	out, stderr, err := procx.RunOutput(ctx, procx.Spec{
		Path:    c.agentAPIBin,
		Args:    fullArgs,
		AgentID: AgentID,
		Env:     extraEnv,
	})
	if err != nil {
		return stderr, err
	}
	return out, nil
}

// SendMessageAsUser submits a follow-up user message using the verified official CLI:
// `agentapi send-message --as-user [--model=<folded>] <convID> <content>` (#400 #1).
func (c *SidecarClient) SendMessageAsUser(ctx context.Context, convID, content, modelName string) error {
	args := []string{"send-message", "--as-user"}
	if strings.TrimSpace(modelName) != "" {
		args = append(args, "--model="+strings.TrimSpace(modelName))
	}
	args = append(args, convID, content)
	cmdCtx := ctx
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		cmdCtx, cancel = context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
	}
	out, err := c.runAgentAPI(cmdCtx, args...)
	if cmdCtx.Err() != nil {
		return fmt.Errorf("agentapi send-message: %w", cmdCtx.Err())
	}
	if err != nil {
		return fmt.Errorf("agentapi send-message failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// NewConversationViaAgentAPI creates a new conversation via `agentapi new-conversation`.
func (c *SidecarClient) NewConversationViaAgentAPI(ctx context.Context, title, modelName, prompt string) (string, error) {
	args := []string{"new-conversation"}
	if title != "" {
		args = append(args, "--title="+title)
	}
	if modelName != "" {
		args = append(args, "--model="+modelName)
	}
	if strings.TrimSpace(prompt) == "" {
		return "", model.NewError(model.ErrorCodeInvalidArgument, "首条指令不能为空")
	}
	args = append(args, prompt)
	cmdCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := c.runAgentAPI(cmdCtx, args...)
	if err != nil {
		return "", fmt.Errorf("agentapi new-conversation failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	var id string
	for _, field := range strings.FieldsFunc(string(out), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-')
	}) {
		if isUUIDLike(field) {
			if id != "" && id != field {
				return "", errors.New("agentapi returned ambiguous conversation IDs")
			}
			id = field
		}
	}
	if id == "" {
		return "", errors.New("agentapi returned no valid conversation UUID")
	}
	return id, nil
}

func (c *SidecarClient) scanBrainDirFallback() []Conversation {
	brainDir := c.BrainDir()
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil
	}
	// A worker may sort before its coordinator or outlive its own membership.
	// Include killed workers here even though T3 excludes them from live topology.
	workers := make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		doc := readSwarmMembers(filepath.Join(swarmDirForConv(brainDir, e.Name()), "members.json"))
		if doc == nil {
			continue
		}
		for name, member := range doc.Members {
			id := strings.TrimSpace(member.ConversationID)
			if id == "" || strings.EqualFold(id, e.Name()) || strings.EqualFold(strings.TrimSpace(member.Role), "coordinator") {
				continue
			}
			workers[strings.ToLower(id)] = strings.TrimSpace(name)
		}
	}
	var out []Conversation
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || !isUUIDLike(name) {
			continue
		}
		tPath := TranscriptPath(brainDir, name)
		tInfo, tErr := os.Stat(tPath)
		if tErr != nil || tInfo.IsDir() {
			continue
		}
		var conv Conversation
		conv.ID = name
		if workerName, ok := workers[strings.ToLower(name)]; ok {
			conv.Annotations.Title = firstNonEmptyStr(workerName, name)
			conv.FallbackKind = model.SessionKindSwarmWorker
		} else {
			title, isSwarmChild, isQuote, hasUserInput := peekTranscriptSummary(tPath)
			conv.Annotations.Title = firstNonEmptyStr(title, name)
			switch {
			case isSwarmChild:
				conv.FallbackKind = model.SessionKindSwarmWorker
			case isQuote:
				conv.FallbackKind = model.SessionKindBranch
			case !hasUserInput:
				conv.FallbackKind = model.SessionKindSubagent
			default:
				conv.FallbackKind = model.SessionKindUser
			}
		}
		conv.State.UpdateTime = tInfo.ModTime().UTC().Format(time.RFC3339)
		out = append(out, conv)
	}
	return out
}

func isUUIDLike(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func parseRFC3339Ms(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UnixMilli()
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UnixMilli()
	}
	return 0
}
