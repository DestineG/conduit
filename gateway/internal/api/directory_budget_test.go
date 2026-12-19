package api

import (
	"google.golang.org/protobuf/proto"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/driver/antigravity"
	v "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestDirectoryBudget(t *testing.T) {
	s := &v.DirectorySnapshot{HostEpoch: "epoch", Rev: 7, UnreadNotifications: []*v.HostNotification{{SessionId: "8"}}}
	for i := range 10 {
		s.Sessions = append(s.Sessions, &v.SessionRow{SessionId: strconv.Itoa(i), Pinned: i == 9, Title: strings.Repeat("x", 1<<20)})
	}
	limit := access.RelayFrameLimit - access.WireOverheadReserve
	res := directoryResult("cmd", s, limit)
	if res.Ok || res.Error == nil || res.Error.Retryable || res.Error.DetailJson != `{"reason":"directory_too_large"}` {
		t.Fatal("missing structured error")
	}
	frames := fitAndSplitDirectorySnapshot(s, limit)
	if len(frames) < 3 || len(s.Sessions) != 2 || s.Sessions[0].SessionId != "8" {
		t.Fatal(len(frames), len(s.Sessions))
	}
	seen := map[string]bool{}
	for i, env := range frames {
		d := env.GetHostDelta()
		if proto.Size(env) > limit || d.HostEpoch != "epoch" {
			t.Fatal(i)
		}
		rows := d.GetDirectory().GetUpsertedSessions()
		if i == 0 {
			if d.Rev != 0 || d.GetDirectorySnapshot() == nil || s.Rev != 0 {
				t.Fatal(d.Rev)
			}
			rows = s.Sessions
		} else if i == len(frames)-1 {
			if d.Rev != 7 {
				t.Fatal(d.Rev)
			}
		} else if d.Rev != 0 {
			t.Fatal(d.Rev)
		}
		for _, row := range rows {
			seen[row.SessionId] = true
		}
	}
	if len(seen) != 10 {
		t.Fatal(seen)
	}
	for _, s := range []*v.DirectorySnapshot{{HostEpoch: strings.Repeat("e", 200)}, {Sessions: []*v.SessionRow{{Title: strings.Repeat("x", 200)}}}} {
		if fitAndSplitDirectorySnapshot(s, 100) != nil {
			t.Fatal("unfit frame")
		}
	}
}

func TestToolPreviewUTF8(t *testing.T) {
	p := antigravity.ParseTranscriptLine("s", "a", "c", 1, `{"type":"TOOL_RESULT","output":"`+strings.Repeat("界", 684)+`"}`)
	it := p.Items[0]
	tc := it.ToolCall
	if !tc.Truncated || !utf8.ValidString(tc.ResultPreview) || len(tc.ResultPreview) != 2046 {
		t.Fatal(tc)
	}
	if _, err := proto.Marshal(toProtoItem(it)); err != nil {
		t.Fatal(err)
	}
}

func TestOversizedCatchupRequiresFullResync(t *testing.T) {
	batch := []model.HostDelta{{Rev: 1}, {Rev: 2, Kind: model.HostDeltaDirectory, Directory: &model.DirectoryPatch{UpsertedSessions: []model.SessionRow{{Title: strings.Repeat("x", 1024)}}}}}
	if frames, ok := catchupFrames(batch, 500); ok || len(frames) != 0 {
		t.Fatal("partial replay")
	}
}

func TestLiveDeltaOversizeResubscribes(t *testing.T) {
	b, _ := commandFixture(t, ":memory:")
	p := b.kernel.Projection()
	sub := p.Subscribe("live")
	defer p.Unsubscribe("live")
	for i := range 12 {
		p.UpsertSessionRow(model.SessionRow{SessionID: strconv.Itoa(i), Title: strings.Repeat("x", 300)}, true, i == 11)
	}
	delta := <-sub.Ch
	const limit = 2560
	next, frames := b.liveFrames(sub, delta, false, limit)
	if next == nil || next == sub || len(frames) < 3 {
		t.Fatal(next, len(frames))
	}
	count := 0
	for i, env := range frames {
		d := env.GetHostDelta()
		if proto.Size(env) > limit || i < len(frames)-1 && d.Rev != 0 {
			t.Fatal(i, d.Rev)
		}
		count += len(d.GetDirectorySnapshot().GetSessions()) + len(d.GetDirectory().GetUpsertedSessions())
	}
	if count != 12 || frames[len(frames)-1].GetHostDelta().Rev != next.Rev {
		t.Fatal(count, next.Rev)
	}
	rev := p.UpsertSessionRow(model.SessionRow{SessionID: "later"}, true, true)
	if d := <-next.Ch; d.Rev != next.Rev+1 || d.Kind != model.HostDeltaDirectory {
		t.Fatal(d)
	}
	if d := <-next.Ch; d.Rev != rev || d.Kind != model.HostDeltaSummary {
		t.Fatal(d)
	}
}

func TestSingleFrameRetainsRevision(t *testing.T) {
	s := &v.DirectorySnapshot{HostEpoch: "epoch", Rev: 42}
	frames := fitAndSplitDirectorySnapshot(s, 1024)
	if len(frames) != 1 || frames[0].GetHostDelta().Rev != 42 || frames[0].GetHostDelta().GetDirectorySnapshot().Rev != 42 {
		t.Fatal(frames)
	}
}

func TestOversizedZeroRevisionCannotCommit(t *testing.T) {
	s := &v.DirectorySnapshot{Sessions: []*v.SessionRow{{Title: strings.Repeat("a", 70)}, {Title: strings.Repeat("b", 70)}}}
	if got := fitAndSplitDirectorySnapshot(s, 110); got != nil {
		t.Fatal(got)
	}
	s.Rev = 1
	if got := fitAndSplitDirectorySnapshot(s, 110); len(got) < 2 {
		t.Fatal(got)
	}
}
