package usage

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R3UpgradeRetainsMissingStepCopy(t *testing.T) {
	layout := driver.SourceLayout{Tree: "brain", Transcript: true}
	c, a, b := s4Sources(t, layout)
	path := s4Stem + "transcript_full.jsonl"
	key := sources.Hash("file", path)
	for _, d := range []model.DataSource{a, b} {
		p := parser{Native: "conv1"}
		row := p.transcript(d, obj([]byte(s4Full)))
		row.CopyKey = "step/" + sources.Hash("copy-v2", d.AgentID, p.Native, fmt.Sprint(row.TsMs), "step/21")
		cur := model.UsageScanCursor{SourceID: d.SourceID, FileKey: key, FileIdentity: "v2", Purpose: "usage", RelPath: path, ParserVersion: 2, SourceGen: d.UsageGen, ScanGeneration: 1, ActiveGeneration: 1, NativeID: p.Native}
		if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{*row}}); err != nil {
			t.Fatal(err)
		}
	}
	s4Check(t, c, 140)
	// Stage the step before the final batch. The mapping must survive
	// across batches even if the new timestamp differs from v2.
	s4Write(t, a, path, strings.Replace(s4Full, "00:00:00Z", "00:00:01Z", 1)+strings.Repeat("\n{}", 256))
	c.Scan(t.Context(), a, layout, true)
	s4Check(t, c, 140)
	c.Scan(t.Context(), b, layout, true)
	r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
	if err != nil || !r.Incomplete || r.TotalTokens != 140 || r.Calls != 1 {
		t.Fatal(err, r)
	}
	s4Write(t, b, path, s4Full)
	c.Scan(t.Context(), b, layout, true)
	s4Check(t, c, 140)
}
