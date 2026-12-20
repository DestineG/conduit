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

func TestSourceAndDesktopAuthPresentation(t *testing.T) {
	row := toProtoAgentRow(model.AgentInfo{Quota: &model.AgentQuota{StatusCode: "DESKTOP_AUTH_REQUIRED"}})
	if row.GetQuota().GetStatusCode() != "DESKTOP_AUTH_REQUIRED" {
		t.Fatal(row)
	}
	state := toState(model.AgentSources{Sources: []model.DataSource{{RootPath: "private/root", PathHint: "…/root"}}})
	if state.Sources[0].PathHint != "…/root" {
		t.Fatal(state)
	}
}
