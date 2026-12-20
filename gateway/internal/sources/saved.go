package sources

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// savedPage keeps migrated history readable when there is no verified
// rollout. Only persisted text is replayed, never live controls or file refs.
func (h *History) savedPage(ctx context.Context, rec model.SessionRecord, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	var out driver.HistoryPageResult
	var seq uint64
	var items []model.Item
	byID := map[string]int{}
	put := func(it model.Item) {
		if it.ItemID == "" {
			return
		}
		text := model.Item{ItemID: it.ItemID, TurnID: it.TurnID, Kind: it.Kind, Text: it.Text, Status: it.Status, LastSeq: it.LastSeq, StartedAtMs: it.StartedAtMs, UpdatedAtMs: it.UpdatedAtMs}
		if i, ok := byID[it.ItemID]; ok {
			items[i] = text
			return
		}
		byID[it.ItemID] = len(items)
		items = append(items, text)
	}
	if snap, e := h.db.GetSessionSnapshot(rec.SessionID); e == nil && snap != nil {
		seq = snap.SnapshotSeq
		for _, it := range snap.Items {
			put(it)
		}
	}
	for ctx.Err() == nil {
		events, e := h.db.ListEventsAfter(rec.SessionID, seq, 256)
		if e != nil {
			return out, e
		}
		start := seq
		for _, ev := range events {
			seq = max(seq, ev.Seq)
			if it := ev.ItemUpsert; it != nil {
				put(*it)
			}
			if dx := ev.ItemDelta; dx != nil {
				if _, ok := byID[dx.ItemID]; !ok {
					put(model.Item{ItemID: dx.ItemID, Kind: dx.Kind})
				}
				if i, ok := byID[dx.ItemID]; ok {
					items[i].Text += dx.TextDelta
					items[i].LastSeq = ev.Seq
				}
			}
		}
		if seq == start || len(events) < 256 {
			break
		}
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	end := len(items)
	prefix := Hash("saved", rec.SessionID, rec.SourceID)[:20] + ":"
	if req.BeforeCursor != "" {
		v, ok := strings.CutPrefix(req.BeforeCursor, prefix)
		n, e := strconv.Atoi(v)
		if !ok || e != nil || n < 0 || n > end {
			return out, model.NewError(model.ErrorCodeInvalidArgument, "invalid history cursor")
		}
		end = n
	}
	if req.Limit <= 0 {
		req.Limit = 40
	}
	start := max(0, end-min(req.Limit, 256))
	out.Items = items[start:end]
	if start > 0 {
		out.HasMore = true
		out.NextCursor = fmt.Sprint(prefix, start)
	}
	return out, nil
}
