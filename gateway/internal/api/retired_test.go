package api

import (
	"testing"

	conduitv3 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestRetiredTags(t *testing.T) {
	mark := func(msg proto.Message, n protowire.Number) {
		msg.ProtoReflect().SetUnknown(protowire.AppendString(protowire.AppendTag(nil, n, protowire.BytesType), "legacy"))
	}
	for n := 33; n <= 40; n++ {
		c := new(conduitv3.Command)
		mark(c, protowire.Number(n))
		if !retired(c) {
			t.Fatal(n)
		}
	}
	for _, c := range []*conduitv3.Command{
		{Body: &conduitv3.Command_SubmitInput{SubmitInput: &conduitv3.SubmitInputRequest{Target: &conduitv3.SubmitInputRequest_NewSession{NewSession: &conduitv3.NewSessionTarget{}}}}},
		{Body: &conduitv3.Command_EditQueueItem{EditQueueItem: &conduitv3.EditQueueItemRequest{}}},
		{Body: &conduitv3.Command_GetControlCatalog{GetControlCatalog: &conduitv3.GetControlCatalogRequest{}}},
		{Body: &conduitv3.Command_GetUsageStats{GetUsageStats: &conduitv3.GetUsageStatsRequest{}}},
	} {
		if retired(c) {
			t.Fatal(c)
		}
		switch c.Body.(type) {
		case *conduitv3.Command_SubmitInput:
			mark(c.GetSubmitInput().GetNewSession(), 4)
		case *conduitv3.Command_EditQueueItem:
			mark(c.GetEditQueueItem(), 8)
		case *conduitv3.Command_GetControlCatalog:
			mark(c.GetGetControlCatalog(), 3)
		case *conduitv3.Command_GetUsageStats:
			mark(c.GetGetUsageStats(), 3)
		}
		if !retired(c) {
			t.Fatal(c)
		}
	}
}
