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
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
)

var (
	ErrConversationNotFound = errors.New("antigravity: conversation not found")
	ErrIsSideQuestion       = errors.New("antigravity: conversation is side question")
)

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

func NewSidecarClient(dataDir string) *SidecarClient {
	dd := ResolveDataDir(dataDir)
	agentBin, direct := resolveAgentAPIBinary()
	return &SidecarClient{
		lsAddr:            strings.TrimRight(strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDR")), "/"),
		csrfToken:         strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN")),
		agentAPIBin:       agentBin,
		agentAPIDirectExe: direct,
		agyBin:            resolveAgyBinary(),
		dataDir:           dd,
		httpClient:        &http.Client{Timeout: 8 * time.Second},
	}
}

func resolveAgentAPIBinary() (string, bool) {
	if exe := strings.TrimSpace(os.Getenv("ANTIGRAVITY_AGENTAPI_EXE")); exe != "" {
		if _, err := os.Stat(exe); err == nil {
			return filepath.Clean(exe), true
		}
	}
	for _, name := range []string{"agentapi", "agentapi.exe", "agentapi.bat"} {
		if p, err := procx.LookPath(name); err == nil {
			return p, false
		}
	}
	return "", false
}

func resolveAgyBinary() string {
	for _, name := range []string{"agy", "agy.exe"} {
		if p, err := procx.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func (c *SidecarClient) DataDir() string  { return c.dataDir }
func (c *SidecarClient) BrainDir() string { return filepath.Join(c.dataDir, "brain") }
func (c *SidecarClient) HasLS() bool      { return c.lsAddr != "" && c.csrfToken != "" }
func (c *SidecarClient) CanSend() bool    { return c.HasLS() || c.agentAPIBin != "" || c.agyBin != "" }

func (c *SidecarClient) postRPC(ctx context.Context, service, method string, body any, out any) error {
	if !c.HasLS() {
		return errors.New("antigravity LS not configured")
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/%s/%s", c.lsAddr, service, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Codeium-Csrf-Token", c.csrfToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if resp.StatusCode == http.StatusNotFound {
		return ErrConversationNotFound
	}
	if resp.StatusCode >= 400 {
		msg := string(respBytes)
		if strings.Contains(msg, "SIDE_QUESTION") {
			return ErrIsSideQuestion
		}
		return fmt.Errorf("antigravity RPC %s/%s HTTP %d: %s", service, method, resp.StatusCode, strings.TrimSpace(msg))
	}
	if out != nil && len(respBytes) > 0 {
		return json.Unmarshal(respBytes, out)
	}
	return nil
}

func (c *SidecarClient) ListConversations(ctx context.Context) ([]Conversation, error) {
	if !c.HasLS() {
		return c.scanBrainDirFallback(), nil
	}
	var resp struct {
		Conversations []Conversation `json:"conversations"`
	}
	if err := c.postRPC(ctx, "exa.conversation_pb.ConversationService", "ListConversations", map[string]any{}, &resp); err != nil {
		return c.scanBrainDirFallback(), nil
	}
	return resp.Conversations, nil
}

func (c *SidecarClient) GetConversation(ctx context.Context, convID string) (*Conversation, error) {
	var resp struct {
		Conversation *Conversation `json:"conversation"`
	}
	if err := c.postRPC(ctx, "exa.conversation_pb.ConversationService", "GetConversation", map[string]any{"conversationId": convID}, &resp); err != nil {
		return nil, err
	}
	if resp.Conversation == nil {
		return nil, ErrConversationNotFound
	}
	return resp.Conversation, nil
}

func (c *SidecarClient) CreateConversation(ctx context.Context, title, prompt, workspaceRoot string) (string, error) {
	if c.HasLS() {
		var resp struct {
			Conversation struct {
				ID string `json:"id"`
			} `json:"conversation"`
			ConversationID string `json:"conversationId"`
		}
		body := map[string]any{}
		if prompt != "" {
			body["initialPrompt"] = prompt
		}
		if title != "" {
			body["title"] = title
		}
		if err := c.postRPC(ctx, "exa.conversation_pb.ConversationService", "CreateConversation", body, &resp); err == nil {
			if resp.Conversation.ID != "" {
				return resp.Conversation.ID, nil
			}
			if resp.ConversationID != "" {
				return resp.ConversationID, nil
			}
		}
	}
	if c.agyBin != "" {
		args := []string{"chat", "--new"}
		if prompt != "" {
			args = append(args, prompt)
		}
		out, err := procx.Run(ctx, procx.Spec{
			Path:    c.agyBin,
			Args:    args,
			Dir:     workspaceRoot,
			AgentID: "antigravity",
		})
		if err == nil {
			id := strings.TrimSpace(string(out))
			if id != "" {
				return id, nil
			}
		}
	}
	return "", errors.New("antigravity: unable to create conversation (no LS or agy CLI)")
}

func (c *SidecarClient) SendMessage(ctx context.Context, convID, text, workspaceRoot string) error {
	if c.HasLS() {
		if err := c.postRPC(ctx, "exa.conversation_pb.ConversationService", "SendMessage", map[string]any{
			"conversationId": convID,
			"message":        text,
		}, nil); err == nil {
			return nil
		}
	}
	if c.agentAPIBin != "" {
		args := []string{"conversations", "send", convID, text}
		if c.agentAPIDirectExe {
			args = append([]string{"agentapi"}, args...)
		}
		_, err := procx.Run(ctx, procx.Spec{
			Path:    c.agentAPIBin,
			Args:    args,
			Dir:     workspaceRoot,
			AgentID: "antigravity",
		})
		return err
	}
	if c.agyBin != "" {
		_, err := procx.Run(ctx, procx.Spec{
			Path:    c.agyBin,
			Args:    []string{"chat", "--conversation", convID, text},
			Dir:     workspaceRoot,
			AgentID: "antigravity",
		})
		return err
	}
	return errors.New("antigravity: no send channel available")
}

func (c *SidecarClient) CancelConversation(ctx context.Context, convID string) error {
	if !c.HasLS() {
		return nil
	}
	return c.postRPC(ctx, "exa.conversation_pb.ConversationService", "CancelConversation", map[string]any{
		"conversationId": convID,
	}, nil)
}

func (c *SidecarClient) scanBrainDirFallback() []Conversation {
	entries, err := os.ReadDir(c.BrainDir())
	if err != nil {
		return nil
	}
	var out []Conversation
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || !isUUIDLike(name) {
			continue
		}
		tPath := TranscriptPath(c.BrainDir(), name)
		tInfo, tErr := os.Stat(tPath)
		if tErr != nil || tInfo.IsDir() {
			// Skip non-session dirs (e.g. tempmediaStorage or empty dirs without transcript.jsonl)
			continue
		}
		var conv Conversation
		conv.ID = name
		title, isSwarmChild := peekTranscriptSummary(tPath)
		if title == "" {
			title = name
		}
		conv.Annotations.Title = title
		if isSwarmChild {
			conv.Metadata.ParentConversationID = "swarm"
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
