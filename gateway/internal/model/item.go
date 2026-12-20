package model

import "encoding/json"

// UnmarshalJSON normalizes retired timeline dividers in both snapshots and events.
// Rebuild the item so no old labels or provider metadata reach the projection.
func (i *Item) UnmarshalJSON(data []byte) error {
	type plain Item
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	if p.Kind == 10 {
		*i = Item{Kind: ItemKindSystemNotice, ItemID: p.ItemID, TurnID: p.TurnID, StepID: p.StepID, Status: p.Status,
			Text: "Session history", StartedAtMs: p.StartedAtMs, UpdatedAtMs: p.UpdatedAtMs, LastSeq: p.LastSeq}
	} else {
		*i = Item(p)
	}
	return nil
}
