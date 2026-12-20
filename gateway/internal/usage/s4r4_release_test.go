package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestS4R4MissingV2StepWithoutPriorRow(t *testing.T) {
	for _, mode := range []string{"first scan", "append after rotation", "different counters"} {
		t.Run(mode, func(t *testing.T) {
			layout := driver.SourceLayout{Tree: "brain", Transcript: true}
			c, a, b := s4Sources(t, layout)
			path := s4Stem + "transcript_full.jsonl"
			seed := func(d model.DataSource) {
				t.Helper()
				p := parser{Native: "conv1"}
				row := p.transcript(d, obj([]byte(s4Full)))
				row.CopyKey = "step/" + sources.Hash("copy-v2", d.AgentID, p.Native, fmt.Sprint(row.TsMs), "step/21")
				row.LegacyCopyKey = ""
				if mode == "different counters" {
					row.OutputTokens++
				}
				cur := model.UsageScanCursor{
					SourceID: d.SourceID, FileKey: sources.Hash("file", path), FileIdentity: "v2", Purpose: "usage",
					RelPath: path, ParserVersion: 2, SourceGen: d.UsageGen, ScanGeneration: 1, ActiveGeneration: 1, NativeID: p.Native,
				}
				if _, err := c.DB.CommitUsageBatch(store.UsageBatch{Cursor: cur, Observations: []model.UsageObservation{*row}}); err != nil {
					t.Fatal(err)
				}
			}
			seed(b)
			c.Scan(t.Context(), b, layout, true)
			if mode == "append after rotation" {
				seed(a)
				s4Write(t, a, path, "{}")
				c.Scan(t.Context(), a, layout, true)
				s4Check(t, c, 140)
				file, err := os.OpenFile(filepath.Join(a.RootPath, path), os.O_WRONLY|os.O_APPEND, 0600)
				if err != nil {
					t.Fatal(err)
				}
				_, err = file.WriteString(s4Full + "\n")
				if closeErr := file.Close(); err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			} else {
				s4Write(t, a, path, s4Full)
			}
			for range 2 {
				c.Scan(t.Context(), a, layout, true)
				r, err := c.DB.QueryUsageStats("all", "", "", time.Now())
				if err != nil || !r.Incomplete {
					t.Fatal(err, r)
				}
				if mode == "different counters" {
					if r.TotalTokens != 281 || r.Calls != 2 {
						t.Fatal("merged distinct counters", r)
					}
				} else if r.TotalTokens != 140 || r.Calls != 1 {
					t.Fatal("duplicated retained copy", r)
				}
			}
		})
	}
}
