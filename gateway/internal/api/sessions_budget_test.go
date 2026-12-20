package api

import (
	"strconv"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	v3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"google.golang.org/protobuf/proto"
)

func TestSnapshotBudget(t *testing.T) {
	s := &v3.SessionSnapshot{Detail: &v3.SessionDetail{History: &v3.HistoryWindow{}}, Items: []*v3.Item{{Text: strings.Repeat("x", 3<<20)}, {Text: strings.Repeat("y", 2<<20)}, {Text: "last"}}}
	if env := fitSnapshot(s, access.LANFrameLimit-access.WireOverheadReserve); env == nil || s.Detail.History.HasOlder {
		t.Fatal("LAN trimmed")
	}
	env := fitSnapshot(s, access.RelayFrameLimit-access.WireOverheadReserve)
	raw, err := proto.Marshal(env)
	if err != nil || env == nil || len(raw) > access.RelayFrameLimit-access.WireOverheadReserve || len(s.Items) != 2 || s.Items[1].Text != "last" || !s.Detail.History.HasOlder {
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

func TestTrimmedSnapshotResetsOffset(t *testing.T) {
	s := &v3.SessionSnapshot{Detail: &v3.SessionDetail{History: &v3.HistoryWindow{HasOlder: true, OldestCursor: "60"}}}
	for i := 60; i < 100; i++ {
		s.Items = append(s.Items, &v3.Item{ItemId: strconv.Itoa(i), Text: strings.Repeat("x", 100)})
	}
	want := proto.Clone(s).(*v3.SessionSnapshot)
	want.Items = want.Items[10:]
	want.Detail.History.OldestCursor = ""
	limit := proto.Size(&v3.AppEnvelope{Body: &v3.AppEnvelope_SessionSnapshot{SessionSnapshot: want}})
	if fitSnapshot(s, limit) == nil || !proto.Equal(s, want) {
		t.Fatal("incorrect suffix or cursor", s.Detail.History, len(s.Items))
	}
}

func TestRelayReplayPreflight(t *testing.T) {
	b, _ := commandFixture(t, ":memory:")
	k := b.kernel
	seedAPI(t, k, "codex")
	const sid = "codex:budget"
	k.IngestFact(model.FactSessionDiscovered{FactMeta: model.FactMeta{SID: sid, TsMs: 1000, AgentID: "codex", NativeID: "budget", SourceID: k.Agents().Standard("codex")}})
	var rev uint64
	draft := func(text string) {
		d, _, err := k.PutDraft(sid, "phone", text, nil, rev)
		if err != nil {
			t.Fatal(err)
		}
		rev = d.Rev
	}
	draft("first")
	original, err := k.AttachSession("phone", sid, 0, true, 0)
	if err != nil || original.HeadSeq == 0 {
		t.Fatal(err)
	}
	defer k.DetachSession("phone", sid)
	draft(strings.Repeat("x", 5<<20))
	cmd := &v3.Command{CmdId: "attach", Body: &v3.Command_AttachSession{AttachSession: &v3.AttachSessionRequest{SessionId: sid, AfterSeq: original.HeadSeq}}}
	limit := access.AppPayloadLimit(access.SourceRelay)
	if _, response, _, err := b.prepareAttach("phone", cmd, limit); err == nil || response != nil {
		t.Fatal("acknowledged oversized snapshot")
	}
	select {
	case <-original.Sub.Done():
		t.Fatal("lost previous subscription")
	default:
	}
	draft("small")
	lan, err := k.AttachSession("lan", sid, original.HeadSeq, false, 0)
	if err != nil || len(lan.ReplayEvents) != 2 || proto.Size(replayEnvelope(lan.ReplayEvents[0])) <= limit {
		t.Fatal("missing oversized replay", err)
	}
	defer k.DetachSession("lan", sid)
	ar, response, raw, err := b.prepareAttach("phone", cmd, limit)
	if err != nil || !response.GetCommandResult().GetAttachSession().GetWillSendSnapshot() || ar.HeadSeq != lan.HeadSeq || len(raw) == 0 || len(raw) > limit || proto.Size(response) > limit {
		t.Fatal("missing bounded fallback", err)
	}
}

func TestRelayHistoryBudget(t *testing.T) {
	limit := access.AppPayloadLimit(access.SourceRelay)
	page := &v3.FetchHistoryPageResponse{NextCursor: "60", HasMore: true, Items: []*v3.Item{{Text: strings.Repeat("1", 3<<20)}, {Text: strings.Repeat("2", 2<<20)}, {Text: "last"}}}
	result := fitHistory("history", "63", page, limit)
	raw, err := proto.Marshal(&v3.AppEnvelope{Body: &v3.AppEnvelope_CommandResult{CommandResult: result}})
	if err != nil || len(raw) > limit || !result.Ok || !page.HasMore || page.NextCursor != "61" || len(page.Items) != 2 || page.Items[1].Text != "last" {
		t.Fatal("bad history suffix", err)
	}
	for _, cursor := range []string{"", "opaque"} {
		page = &v3.FetchHistoryPageResponse{NextCursor: cursor, HasMore: cursor != "", Items: []*v3.Item{{Text: strings.Repeat("x", 5<<20)}}}
		if r := fitHistory("history", "", page, limit); r.Ok || r.Error == nil || r.CmdId != "history" {
			t.Fatal("expected scoped error")
		}
	}
}
