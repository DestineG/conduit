package api

import (
	"reflect"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestQuotaWindowRoundTrip(t *testing.T) {
	want := []model.QuotaWindow{
		{WindowID: "weekly"},
		{
			WindowID: "5h", GroupLabel: "Claude & GPT", Disabled: true,
			ByModel: []model.ModelUsageBreakdown{{ModelID: "example", Calls: 3}},
		},
	}
	if got := fromProtoQuotaWindows(toProtoQuotaWindows(want)); !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip got %+v, want %+v", got, want)
	}
}
