package api

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/proto"
)

func TestInputContract(t *testing.T) {
	if got := toProtoSessionDetail(model.SessionDetail{}); len(got.PendingInputs) != 0 || got.Capabilities.InteractiveInput != conduitv3.InputCapability_INPUT_CAPABILITY_UNSPECIFIED {
		t.Fatal("empty detail advertised interactive input")
	}
	detail := toProtoSessionDetail(model.SessionDetail{
		Row:          model.SessionRow{AttentionFlags: model.AttentionFlagInput},
		Capabilities: model.Capabilities{InteractiveInput: model.InputCapabilityObserveOnly},
		PendingInputs: []model.PendingInput{{
			RequestID: "r", TurnID: "t", Title: "title", Summary: "summary", DesktopHint: "desktop", CreatedAtMs: 123, Incomplete: true,
			ReplyMode: model.InputReplyModeDesktopOnly,
			Questions: []model.InputQuestion{{ID: "q", Prompt: "choose", MultiSelect: true,
				Options: []model.InputOption{{ID: "o", Label: "label", Description: "description"}},
			}},
		}},
	})
	want := &conduitv3.PendingInput{
		RequestId: "r", TurnId: "t", Title: "title", Summary: "summary", DesktopHint: "desktop", CreatedAtMs: 123, Incomplete: true,
		ReplyMode: conduitv3.InputReplyMode_INPUT_REPLY_MODE_DESKTOP_ONLY,
		Questions: []*conduitv3.InputQuestion{{Id: "q", Prompt: "choose", MultiSelect: true,
			Options: []*conduitv3.InputOption{{Id: "o", Label: "label", Description: "description"}},
		}},
	}
	if len(detail.PendingInputs) != 1 || !proto.Equal(detail.PendingInputs[0], want) ||
		detail.Capabilities.InteractiveInput != conduitv3.InputCapability_INPUT_CAPABILITY_OBSERVE_ONLY ||
		detail.Row.AttentionFlags != uint32(conduitv3.AttentionFlag_ATTENTION_FLAG_INPUT) {
		t.Fatalf("input contract mismatch: %v", detail)
	}
	notification := toProtoNotification(model.HostNotification{Kind: model.NotificationKindNeedsInput})
	if notification.Kind != conduitv3.NotificationKind_NOTIFICATION_KIND_NEEDS_INPUT {
		t.Fatal(notification)
	}
}

// The fixtures are raw SessionDetailPatch messages (no transport framing).
func TestInputPatchVectors(t *testing.T) {
	desktop := model.PendingInput{RequestID: "askq:demo:8", Title: "选择方案", CreatedAtMs: 1700000000000, ReplyMode: model.InputReplyModeDesktopOnly, DesktopHint: "请在电脑端 Antigravity 完成选择，确认后这里会自动同步", Questions: []model.InputQuestion{
		{ID: "theme", Prompt: "选择主题", Options: []model.InputOption{{ID: "light", Label: "浅色"}, {ID: "dark", Label: "深色", Description: "适合夜间"}}},
		{ID: "formats", Prompt: "选择导出格式", MultiSelect: true, Options: []model.InputOption{{ID: "text", Label: "文本"}, {ID: "pdf", Label: "PDF"}}},
	}}
	text := model.PendingInput{RequestID: "demo-text", TurnID: "demo-turn", CreatedAtMs: 1700000001000, ReplyMode: model.InputReplyModeText, Questions: []model.InputQuestion{{ID: "name", Prompt: "为项目命名"}}}
	incomplete := desktop
	incomplete.RequestID = "askq:demo:9"
	incomplete.Questions = nil
	incomplete.Incomplete = true
	incomplete.Summary = "内容不完整，请在桌面查看"
	for name, inputs := range map[string][]model.PendingInput{"desktop_only": {desktop}, "text": {text}, "incomplete": {incomplete}, "clear": nil} {
		d := model.SessionDetail{Row: model.SessionRow{SessionID: "agy:demo", Phase: model.SessionPhaseIdle, AgentID: "antigravity"}, Capabilities: model.Capabilities{InteractiveInput: model.InputCapabilityObserveOnly}, PendingInputs: inputs}
		if name == "text" {
			d.Row.AgentID = "codex"
			d.Row.SessionID = "codex:demo"
			d.Capabilities.InteractiveInput = model.InputCapabilityNativeRPC
		}
		if len(inputs) > 0 {
			d.Row.Phase = model.SessionPhaseWaitingInput
			d.Row.PendingInputCount = int32(len(inputs))
			d.Row.AttentionFlags = model.AttentionFlagInput
			d.Row.Section = model.DirectorySectionAttention
		}
		patch := toProtoSessionEvent(model.SessionEvent{Kind: model.EventDetailPatch, DetailPatch: &model.SessionDetailPatch{Detail: &d}}).GetDetailPatch()
		data, err := proto.MarshalOptions{Deterministic: true}.Marshal(patch)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("testdata", "input", name+".pb")
		if os.Getenv("UPDATE_INPUT_VECTORS") == "1" {
			if err := os.WriteFile(path, data, 0644); err != nil {
				t.Fatal(err)
			}
		}
		expected, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(expected, data) {
			t.Fatalf("input fixture %s mismatch: %v", path, err)
		}
	}
}
