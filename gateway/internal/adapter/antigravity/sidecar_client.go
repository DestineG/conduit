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
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

const (
	ModeSidecarFull        = "sidecar_full"
	ModeSidecarAgentAPI    = "sidecar_agentapi"
	ModeStandaloneAgy      = "standalone_agy"
	ModeStandaloneReadOnly = "standalone_readonly"
)

// ErrConversationNotFound is returned when ConversationService explicitly reports HTTP 404 / not_found.
var ErrConversationNotFound = errors.New("antigravity: conversation not found")

// ErrIsSideQuestion is returned when ConversationService rejects GetConversation with
// CORTEX_TRAJECTORY_TYPE_SIDE_QUESTION (valid branch conversation; must never be pruned).
var ErrIsSideQuestion = errors.New("antigravity: conversation is side question")

// EnvProbe summarizes detected Antigravity integration channels using non-secret values only.
type EnvProbe struct {
	Mode           string `json:"mode"`
	HasLSAddr      bool   `json:"has_ls_addr"`
	HasCSRF        bool   `json:"has_csrf"`
	HasAgentAPI    bool   `json:"has_agentapi"`
	HasAgy         bool   `json:"has_agy"`
	DataDir        string `json:"data_dir"`
	BrainDir       string `json:"brain_dir"`
	BrainDirExists bool   `json:"brain_dir_exists"`
}

type Conversation struct {
	ID       string `json:"id"`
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
}

type SidecarClient struct {
	lsAddr            string
	csrfToken         string
	agentAPIBin       string
	agentAPIDirectExe bool
	agyBin            string
	dataDir           string
	configDir         string
	httpClient        *http.Client
}

// ResolveDataDir resolves the Antigravity app data directory in strict priority order:
// explicit -> ANTIGRAVITY_APP_DATA_DIR -> filepath.Join(ANTIGRAVITY_GEMINI_DIR, "antigravity") -> ~/.gemini/antigravity.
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

// resolveAgentAPIBinary prefers ANTIGRAVITY_AGENTAPI_EXE directly (directExe=true, prepending "agentapi")
// to avoid Windows .bat shell-metacharacter issues, falling back to PATH / ~/.gemini/antigravity/bin.
func resolveAgentAPIBinary(explicit string) (path string, directExe bool) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err == nil {
			return explicit, false
		}
		if p, err := exec.LookPath(explicit); err == nil {
			return p, false
		}
		return "", false
	}
	if exe := strings.TrimSpace(os.Getenv("ANTIGRAVITY_AGENTAPI_EXE")); exe != "" {
		if _, err := os.Stat(exe); err == nil {
			return filepath.Clean(exe), true
		}
	}
	for _, name := range []string{"agentapi", "agentapi.bat", "agentapi.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, false
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, candidate := range []string{
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi.exe"),
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi.bat"),
			filepath.Join(home, ".gemini", "antigravity", "bin", "agentapi"),
		} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate, false
			}
		}
	}
	return "", false
}

func resolveAgyBinary(explicit string) string {
	if explicit != "" {
		if _, err := os.Stat(explicit); err == nil {
			return explicit
		}
		if p, err := exec.LookPath(explicit); err == nil {
			return p
		}
		return ""
	}
	if p, err := exec.LookPath("agy"); err == nil {
		return p
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		candidate := filepath.Join(localAppData, "agy", "bin", "agy.exe")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func NewSidecarClient(cfg Config) *SidecarClient {
	lsAddr := cfg.LSAddress
	if lsAddr == "" {
		lsAddr = strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	}
	csrf := cfg.CSRFToken
	if csrf == "" {
		csrf = strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	}
	agentBin, directExe := resolveAgentAPIBinary(cfg.AgentAPIBinary)
	return &SidecarClient{
		lsAddr:            lsAddr,
		csrfToken:         csrf,
		agentAPIBin:       agentBin,
		agentAPIDirectExe: directExe,
		agyBin:            resolveAgyBinary(cfg.AgyBinary),
		dataDir:           ResolveDataDir(cfg.DataDir),
		configDir:         resolveConfigDir(cfg.ConfigDir),
		httpClient:        &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *SidecarClient) HasLS() bool {
	return c.lsAddr != "" && c.csrfToken != ""
}

func (c *SidecarClient) HasAgentAPI() bool {
	return c.agentAPIBin != "" && c.HasLS()
}

func (c *SidecarClient) HasAgy() bool {
	return c.agyBin != ""
}

func (c *SidecarClient) DataDir() string {
	return c.dataDir
}

func (c *SidecarClient) ConfigDir() string {
	return c.configDir
}

func (c *SidecarClient) ProjectsDir() string {
	if c.configDir == "" {
		return ""
	}
	return filepath.Join(c.configDir, "projects")
}

func (c *SidecarClient) BrainDir() string {
	if c.dataDir == "" {
		return ""
	}
	return filepath.Join(c.dataDir, "brain")
}

func (c *SidecarClient) BrainDirExists() bool {
	bd := c.BrainDir()
	if bd == "" {
		return false
	}
	info, err := os.Stat(bd)
	return err == nil && info.IsDir()
}

func (c *SidecarClient) AnnotationsDir() string {
	if c.dataDir == "" {
		return ""
	}
	return filepath.Join(c.dataDir, "annotations")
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
		BrainDir:       c.BrainDir(),
		BrainDirExists: c.BrainDirExists(),
	}
}

func (c *SidecarClient) callConversationService(ctx context.Context, method string, reqBody any, respOut any) error {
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
		if resp.StatusCode == http.StatusNotFound || strings.Contains(strings.ToLower(bodyStr), `"code":"not_found"`) || strings.Contains(strings.ToLower(bodyStr), `"code": "not_found"`) {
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
	err := c.callConversationService(ctx, "ListConversations", reqBody, &out)
	return out.Conversations, out.NextPageToken, err
}

func (c *SidecarClient) ListConversations(ctx context.Context, pageSize int, includeArchived bool) ([]Conversation, error) {
	convs, _, err := c.ListConversationsPage(ctx, pageSize, "", includeArchived)
	return convs, err
}

// ListAllTopLevelConversationIDs paginates ListConversations(pageSize=100, includeArchived=true)
// up to maxPages (default 10 = 1,000 conversations). Returns complete=false if more pages remain
// so callers never blindly prune valid older conversations.
func (c *SidecarClient) ListAllTopLevelConversationIDs(ctx context.Context, maxPages int) (map[string]struct{}, bool, error) {
	if maxPages <= 0 {
		maxPages = 10
	}
	ids := make(map[string]struct{})
	pageToken := ""
	for page := 0; page < maxPages; page++ {
		convs, nextToken, err := c.ListConversationsPage(ctx, 100, pageToken, true)
		if err != nil {
			return nil, false, err
		}
		for _, conv := range convs {
			if conv.ID != "" {
				ids[conv.ID] = struct{}{}
			}
		}
		if nextToken == "" {
			return ids, true, nil
		}
		pageToken = nextToken
	}
	// Reached maxPages while nextPageToken is still non-empty -> incomplete!
	return ids, false, nil
}

// ListChildConversations queries subagent / child conversations belonging to parentConvID.
func (c *SidecarClient) ListChildConversations(ctx context.Context, parentConvID string) ([]Conversation, error) {
	if parentConvID == "" {
		return nil, nil
	}
	var out struct {
		Conversations []Conversation `json:"conversations"`
	}
	err := c.callConversationService(ctx, "ListConversations", map[string]any{
		"parentConversationId": parentConvID,
		"pageSize":             50,
		"includeArchived":      false,
	}, &out)
	return out.Conversations, err
}

func (c *SidecarClient) UpdateConversation(ctx context.Context, conversationID string, annotations map[string]any) (*Conversation, error) {
	var raw json.RawMessage
	if err := c.callConversationService(ctx, "UpdateConversation", map[string]any{
		"conversationId": conversationID,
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

func (c *SidecarClient) DeleteConversation(ctx context.Context, conversationID string) error {
	return c.callConversationService(ctx, "DeleteConversation", map[string]any{
		"conversationId": conversationID,
	}, nil)
}

// GetConversation decodes both unwrapped Conversation JSON and {"conversation": {...}} wrapped JSON.
func (c *SidecarClient) GetConversation(ctx context.Context, conversationID string) (*Conversation, error) {
	var raw json.RawMessage
	if err := c.callConversationService(ctx, "GetConversation", map[string]any{
		"conversationId": conversationID,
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
	if err := json.Unmarshal(raw, &direct); err != nil {
		return nil, err
	}
	return &direct, nil
}

func (c *SidecarClient) CreateConversation(ctx context.Context, title, model, initialPrompt string) (*Conversation, error) {
	payload := map[string]any{}
	if title != "" {
		payload["title"] = title
	}
	if model != "" {
		payload["model"] = model
	}
	if initialPrompt != "" {
		payload["prompt"] = []map[string]string{{"text": initialPrompt}}
	}
	var out struct {
		Conversation Conversation `json:"conversation"`
	}
	if err := c.callConversationService(ctx, "CreateConversation", payload, &out); err != nil {
		return nil, err
	}
	return &out.Conversation, nil
}

func (c *SidecarClient) buildAgentAPICmd(ctx context.Context, args ...string) *exec.Cmd {
	if c.agentAPIDirectExe {
		full := append([]string{"agentapi"}, args...)
		return exec.CommandContext(ctx, c.agentAPIBin, full...)
	}
	return exec.CommandContext(ctx, c.agentAPIBin, args...)
}

// SendMessageAsUser submits a follow-up user message to an existing Antigravity conversation
// using the official `agentapi send-message --as-user` CLI.
func (c *SidecarClient) SendMessageAsUser(ctx context.Context, conversationID, content, model string) error {
	if c.agentAPIBin == "" {
		return errors.New("agentapi executable not found")
	}
	args := []string{"send-message", "--as-user"}
	if model != "" {
		args = append(args, "--model="+model)
	}
	args = append(args, conversationID, content)

	cmdCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := c.buildAgentAPICmd(cmdCtx, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("agentapi send-message failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// NewConversationViaAgentAPI creates a new conversation via `agentapi new-conversation`.
func (c *SidecarClient) NewConversationViaAgentAPI(ctx context.Context, title, model, prompt string) (string, error) {
	if c.agentAPIBin == "" {
		return "", errors.New("agentapi executable not found")
	}
	args := []string{"new-conversation"}
	if title != "" {
		args = append(args, "--title="+title)
	}
	if model != "" {
		args = append(args, "--model="+model)
	}
	if prompt == "" {
		prompt = "Hello"
	}
	args = append(args, prompt)

	cmdCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := c.buildAgentAPICmd(cmdCtx, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("agentapi new-conversation failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func mapRunState(rs string) conduitv2.SessionStatus {
	switch strings.ToUpper(rs) {
	case "RUN_STATE_RUNNING":
		return conduitv2.SessionStatus_SESSION_STATUS_RUNNING
	case "RUN_STATE_CANCELLING":
		return conduitv2.SessionStatus_SESSION_STATUS_CANCELLED
	default:
		return conduitv2.SessionStatus_SESSION_STATUS_IDLE
	}
}

func parseRFC3339Ms(s string) int64 {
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
