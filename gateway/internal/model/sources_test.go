package model

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestFactSourceOwnership(t *testing.T) {
	meta := FactMeta{AgentID: "agent", SourceID: "source", NativeID: "native", SID: "stable", TsMs: 1}
	f := FactSessionDiscovered{FactMeta: meta}
	a, s, n := f.OwnerTuple()
	if a != "agent" || s != "source" || n != "native" || f.SessionID() != "stable" || f.TimestampMs() != 1 {
		t.Fatal(f)
	}
}

func TestSourcePathsStayLocal(t *testing.T) {
	for _, v := range []any{DataSource{RootPath: "private", PathKey: "private"}, CustomSource{Root: "private"}} {
		raw, err := json.Marshal(v)
		if err != nil || bytes.Contains(raw, []byte("private")) {
			t.Fatal(string(raw), err)
		}
	}
}

func TestItemWireValuesAndRetiredDivider(t *testing.T) {
	var item Item
	if err := json.Unmarshal([]byte(`{"Kind":10,"ItemID":"item","TurnID":"turn","UpdatedAtMs":42,"LastSeq":12,"Text":"old","Attachments":[{}]}`), &item); err != nil {
		t.Fatal(err)
	}
	if item.Kind != 9 || item.LastSeq != 12 || item.UpdatedAtMs != 42 || item.ItemID != "item" || item.TurnID != "turn" || item.Text == "old" || len(item.Attachments) != 0 {
		t.Fatal(item)
	}
	if err := json.Unmarshal([]byte(`{"Kind":9,"Text":"ordinary"}`), &item); err != nil || item.Text != "ordinary" {
		t.Fatal(item, err)
	}
	if NotificationKindDesktopAuthRequired != 7 || ErrorCodeDesktopAuthRequired != 13 {
		t.Fatal("desktop auth wire value drift")
	}
}
