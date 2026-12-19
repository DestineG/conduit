package account

import (
	"net/url"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func IsPlaceholderAccountLabel(label string) bool {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "", "默认账号", "桌面端账号", "default", "host_managed", "未命名账号":
		return true
	}
	return false
}

var displayNames sync.Map

func AgentDisplayName(id string) string {
	id = strings.TrimSpace(id)
	if v, ok := displayNames.Load(id); ok {
		return v.(string)
	}
	if id == "" {
		return ""
	}
	r, n := utf8.DecodeRuneInString(id)
	return string(unicode.ToUpper(r)) + id[n:]
}

func DisplayName(a model.Account) string {
	if !IsPlaceholderAccountLabel(a.Label) {
		return strings.TrimSpace(a.Label)
	}
	if hint := strings.TrimSpace(a.IdentityHint); hint != "" {
		return hint
	}
	switch a.Kind {
	case model.AccountKindHostManaged:
		return ""
	case model.AccountKindAPIKey:
		raw := strings.TrimSpace(a.BaseURL)
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
		} else if !strings.Contains(raw, "://") {
			raw = "//" + raw
		}
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
		return "API Key"
	}
	return "本机登录"
}

func ScopedName(a model.Account, count int) string {
	name := AgentDisplayName(a.AgentID)
	if count > 1 && a.Kind != model.AccountKindHostManaged {
		if label := DisplayName(a); label != "" {
			return name + " · " + label
		}
	}
	return name
}

func EffectiveSwitchLabel(a model.Account, count int) string {
	if label := DisplayName(a); label != "" {
		return label
	}
	return ScopedName(a, count)
}

func IsMultiSlot(accounts []model.Account) bool {
	for _, a := range accounts {
		if a.Kind != model.AccountKindHostManaged {
			return len(accounts) >= 2
		}
	}
	return false
}

func agentCounts(accounts []model.Account) map[string]int {
	counts := map[string]int{}
	for _, a := range accounts {
		counts[a.AgentID]++
	}
	return counts
}
