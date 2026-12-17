package api

import (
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
