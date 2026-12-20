package codex

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (d *Driver) SourceLayout() driver.SourceLayout {
	return driver.SourceLayout{Root: d.home, Tree: "sessions", Shapes: []string{".codex"}, ExtraEnv: "CONDUIT_EXTRA_CODEX_HOMES", Header: header, Decode: decodeMessage, Limits: limits}
}

func header(raw []byte) (string, bool) {
	var e struct {
		Type    string
		Payload struct {
			ID        string
			Source    json.RawMessage
			Parent    string `json:"parent_thread_id"`
			Ephemeral bool
		}
	}
	if json.Unmarshal(raw, &e) != nil || e.Type != "session_meta" {
		return "", false
	}
	p := e.Payload
	k, _ := classifyCodexSource(p.Source, p.Parent)
	var name string
	_ = json.Unmarshal(p.Source, &name)
	switch strings.ToLower(name) {
	case "", "desktop", "cli", "ide", "vscode", "appserver", "app-server":
	default:
		return p.ID, false
	}
	return p.ID, k == model.SessionKindUser && !p.Ephemeral && (name != "" || len(p.Source) == 0)
}

func decodeMessage(sid, id string, off int, raw []byte) []model.Item {
	var e struct {
		Type, Timestamp string
		Payload         struct {
			Type, Role string
			Content    []struct{ Text string }
		}
	}
	if json.Unmarshal(raw, &e) != nil {
		return nil
	}
	if e.Type != "response_item" || e.Payload.Type != "message" {
		return nil
	}
	p := e.Payload
	var parts []string
	for _, v := range p.Content {
		if v.Text != "" && !isCodexSystemInjectedBlock(v.Text) {
			parts = append(parts, v.Text)
		}
	}
	if len(parts) == 0 {
		return nil
	}
	kind := model.ItemKindUserMessage
	if p.Role == "assistant" {
		kind = model.ItemKindMarkdown
	} else if p.Role != "user" {
		return nil
	}
	t, _ := time.Parse(time.RFC3339Nano, e.Timestamp)
	return []model.Item{{ItemID: fmt.Sprintf("%s:%d", sid, off), Text: strings.Join(parts, "\n"), Kind: kind, Status: model.ItemStatusCompleted, StartedAtMs: t.UnixMilli(), UpdatedAtMs: t.UnixMilli()}}
}

func limits(raw []byte, ms int64) []model.QuotaWindow {
	var e struct {
		RateLimits          *rateLimitPayload
		Snake               *rateLimitPayload `json:"rate_limits"`
		RateLimitsByLimitID map[string]*rateLimitPayload
		ByLimitID           map[string]*rateLimitPayload `json:"rate_limits_by_limit_id"`
	}
	if json.Unmarshal(raw, &e) != nil {
		return nil
	}
	if len(e.RateLimitsByLimitID) == 0 {
		e.RateLimitsByLimitID = e.ByLimitID
	}
	var out []model.QuotaWindow
	for _, key := range slices.Sorted(maps.Keys(e.RateLimitsByLimitID)) {
		for _, w := range convertRateLimitPayload(e.RateLimitsByLimitID[key], ms) {
			w.GroupLabel = key
			out = append(out, w)
		}
	}
	if len(out) > 0 {
		return out
	}
	if e.RateLimits == nil {
		e.RateLimits = e.Snake
	}
	return convertRateLimitPayload(e.RateLimits, ms)
}
