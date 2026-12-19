package api

import (
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"google.golang.org/protobuf/proto"
)

func TestSnapshotBudget(t *testing.T) {
	s := &v3.SessionSnapshot{Detail: &v3.SessionDetail{History: &v3.HistoryWindow{}}, Items: []*v3.Item{{Text: strings.Repeat("x", 3<<20)}, {Text: strings.Repeat("y", 2<<20)}, {Text: "last"}}}
	if env := fitSnapshot(s, 16<<20-256); env == nil || s.Detail.History.HasOlder {
		t.Fatal("LAN trimmed")
	}
	env := fitSnapshot(s, 4<<20-256)
	raw, err := proto.Marshal(env)
	if err != nil || env == nil || len(raw) > 4<<20-256 || len(s.Items) != 2 || s.Items[1].Text != "last" || !s.Detail.History.HasOlder {
		t.Fatal("relay suffix", err)
	}
	if fitSnapshot(s, 1) != nil {
		t.Fatal("oversized final item")
	}
}

func TestPayloadScheduling(t *testing.T) {
	b := new(Bridge)
	for i, cmd := range []*v3.Command{
		{Body: &v3.Command_AttachSession{AttachSession: &v3.AttachSessionRequest{SessionId: "s"}}},
		{Body: &v3.Command_DetachSession{DetachSession: &v3.DetachSessionRequest{SessionId: "s"}}},
		{Body: &v3.Command_GetDirectorySnapshot{GetDirectorySnapshot: &v3.GetDirectorySnapshotRequest{}}},
		{Body: &v3.Command_FetchHistoryPage{FetchHistoryPage: &v3.FetchHistoryPageRequest{}}},
	} {
		raw, err := proto.Marshal(&v3.AppEnvelope{Body: &v3.AppEnvelope_Command{Command: cmd}})
		p, key := b.PayloadSchedule(raw)
		if err != nil || i < 2 && (key != "s" || p != access.PriorityNormal) || i >= 2 && (p != access.PriorityBulk || key != "") {
			t.Fatal(i, p, key, err)
		}
	}
}
