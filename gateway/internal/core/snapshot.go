package core

import (
	"time"

	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"google.golang.org/protobuf/proto"
)

// FoldEventsToSnapshot compacts an optional base SessionSnapshot plus ordered tail
// SessionEvents into a materialized SessionSnapshot up to the last event's seq.
// All item.delta text chunks are folded into their parent Item blocks.
func FoldEventsToSnapshot(
	base *conduitv2.SessionSnapshot,
	sess *conduitv2.Session,
	events []*conduitv2.SessionEvent,
	pendingApprovals []*conduitv2.Approval,
	queueState *conduitv2.QueueState,
) *conduitv2.SessionSnapshot {
	order := make([]string, 0, 64)
	items := make(map[string]*conduitv2.Item, 64)
	var snapSeq uint64

	if base != nil {
		snapSeq = base.SnapshotSeq
		for _, it := range base.Items {
			if it == nil || it.ItemId == "" {
				continue
			}
			c := proto.Clone(it).(*conduitv2.Item)
			if _, exists := items[c.ItemId]; !exists {
				order = append(order, c.ItemId)
			}
			items[c.ItemId] = c
		}
	}

	ensureItem := func(itemID, turnID string, seq uint64, tsMs int64, kind conduitv2.ItemKind) *conduitv2.Item {
		if it, ok := items[itemID]; ok {
			it.LastSeq = seq
			it.UpdatedAtMs = tsMs
			return it
		}
		it := &conduitv2.Item{
			ItemId:      itemID,
			TurnId:      turnID,
			Kind:        kind,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
			StartedAtMs: tsMs,
			UpdatedAtMs: tsMs,
			LastSeq:     seq,
		}
		order = append(order, itemID)
		items[itemID] = it
		return it
	}

	for _, ev := range events {
		if ev.Seq <= snapSeq {
			continue
		}
		snapSeq = ev.Seq
		switch p := ev.Payload.(type) {
		case *conduitv2.SessionEvent_ItemStarted:
			if p.ItemStarted == nil || p.ItemStarted.Item == nil {
				continue
			}
			it := proto.Clone(p.ItemStarted.Item).(*conduitv2.Item)
			if it.StartedAtMs == 0 {
				it.StartedAtMs = ev.TsMs
			}
			it.UpdatedAtMs = ev.TsMs
			it.LastSeq = ev.Seq
			if _, exists := items[it.ItemId]; !exists {
				order = append(order, it.ItemId)
			}
			items[it.ItemId] = it

		case *conduitv2.SessionEvent_ItemDelta:
			if p.ItemDelta == nil {
				continue
			}
			itemID := p.ItemDelta.ItemId
			if itemID == "" {
				itemID = ev.ItemId
			}
			kind := p.ItemDelta.Kind
			if kind == conduitv2.ItemKind_ITEM_KIND_UNSPECIFIED {
				if p.ItemDelta.TerminalChunk != "" {
					kind = conduitv2.ItemKind_ITEM_KIND_TERMINAL_OUTPUT
				} else {
					kind = conduitv2.ItemKind_ITEM_KIND_MARKDOWN
				}
			}
			it := ensureItem(itemID, ev.TurnId, ev.Seq, ev.TsMs, kind)
			if p.ItemDelta.TerminalChunk != "" {
				if it.Terminal == nil {
					it.Terminal = &conduitv2.TerminalOutputData{}
				}
				it.Terminal.ChunkText += p.ItemDelta.TerminalChunk
			}
			if p.ItemDelta.TextDelta != "" {
				it.Text += p.ItemDelta.TextDelta
			}

		case *conduitv2.SessionEvent_ItemCompleted:
			if p.ItemCompleted == nil || p.ItemCompleted.Item == nil {
				continue
			}
			incoming := proto.Clone(p.ItemCompleted.Item).(*conduitv2.Item)
			if existing, exists := items[incoming.ItemId]; exists {
				if incoming.StartedAtMs == 0 {
					incoming.StartedAtMs = existing.StartedAtMs
				}
				if incoming.Text == "" && existing.Text != "" {
					incoming.Text = existing.Text
				}
				if len(incoming.Attachments) == 0 && len(existing.Attachments) > 0 {
					incoming.Attachments = existing.Attachments
				}
				if incoming.Terminal != nil && existing.Terminal != nil && incoming.Terminal.ChunkText == "" {
					incoming.Terminal.ChunkText = existing.Terminal.ChunkText
				}
				incoming.UpdatedAtMs = ev.TsMs
				incoming.LastSeq = ev.Seq
				items[incoming.ItemId] = incoming
			} else {
				if incoming.StartedAtMs == 0 {
					incoming.StartedAtMs = ev.TsMs
				}
				incoming.UpdatedAtMs = ev.TsMs
				incoming.LastSeq = ev.Seq
				order = append(order, incoming.ItemId)
				items[incoming.ItemId] = incoming
			}
		}
	}

	outItems := make([]*conduitv2.Item, 0, len(order))
	for _, id := range order {
		if it, ok := items[id]; ok {
			outItems = append(outItems, it)
		}
	}

	return &conduitv2.SessionSnapshot{
		Session:          sess,
		SnapshotSeq:      snapSeq,
		Items:            outItems,
		PendingApprovals: pendingApprovals,
		QueueState:       queueState,
		GeneratedAtMs:    time.Now().UnixMilli(),
	}
}
