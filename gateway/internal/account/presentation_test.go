package account

import (
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestAccountPresentation(t *testing.T) {
	if got := DisplayName(model.Account{Kind: model.AccountKindAPIKey, BaseURL: "//relay.example.com/v1"}); got != "relay.example.com" {
		t.Fatal(got)
	}
	for _, p := range []string{" ", " 默认账号 ", "桌面端账号", "Default", "HOST_MANAGED", "未命名账号"} {
		if !IsPlaceholderAccountLabel(p) {
			t.Error(p)
		}
	}
	a := model.Account{AgentID: "codex", Label: " Work ", IdentityHint: " me@example.org "}
	if DisplayName(a) != "Work" || ScopedName(a, 1) != "Codex" || ScopedName(a, 2) != "Codex · Work" {
		t.Fatal(a)
	}
	a.Label = "默认账号"
	if DisplayName(a) != "me@example.org" {
		t.Fatal(a)
	}
	a.IdentityHint = ""
	if DisplayName(a) != "本机登录" {
		t.Fatal(a)
	}
	a.Kind = model.AccountKindAPIKey
	if DisplayName(a) != "API Key" {
		t.Fatal(a)
	}
	a.BaseURL = "https://api.example.org/v1"
	if DisplayName(a) != "api.example.org" {
		t.Fatal(a)
	}
	h := model.Account{Kind: model.AccountKindHostManaged, AgentID: "antigravity", Label: "桌面端账号"}
	if DisplayName(h) != "" || EffectiveSwitchLabel(h, 2) != "Antigravity" || ScopedName(h, 2) != "Antigravity" {
		t.Fatal(h)
	}
	if IsMultiSlot([]model.Account{a}) || IsMultiSlot([]model.Account{h, h}) || !IsMultiSlot([]model.Account{h, a}) {
		t.Fatal("slot count")
	}
}
