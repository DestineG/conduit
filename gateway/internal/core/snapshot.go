package core

import (
	"fmt"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"google.golang.org/protobuf/proto"
)

// BuildSessionSnapshot folds historical SessionEvents up to the last event into
// compacted Item blocks plus active pending approvals.
func BuildSessionSnapshot(
	sess *conduitv1.Session,
	events []*conduitv1.SessionEvent,
	pendingApprovals []*conduitv1.Approval,
) *conduitv1.SessionSnapshot {
	var items []*conduitv1.Item
	idxByID := make(map[string]int)

	var snapshotSeq uint64
	if sess != nil {
		snapshotSeq = sess.HeadSeq
	}
	if len(events) > 0 {
		snapshotSeq = events[len(events)-1].Seq
	}

	for _, ev := range events {
		switch p := ev.Payload.(type) {
		case *conduitv1.SessionEvent_ItemStarted:
			if p.ItemStarted == nil || p.ItemStarted.Item == nil {
				continue
			}
			cloned := proto.Clone(p.ItemStarted.Item).(*conduitv1.Item)
			cloned.LastSeq = ev.Seq
			if cloned.StartedAtMs == 0 {
				cloned.StartedAtMs = ev.TsMs
			}
			if cloned.UpdatedAtMs == 0 {
				cloned.UpdatedAtMs = ev.TsMs
			}
			if idx, ok := idxByID[cloned.ItemId]; ok {
				items[idx] = cloned
			} else {
				idxByID[cloned.ItemId] = len(items)
				items = append(items, cloned)
			}

		case *conduitv1.SessionEvent_ItemDelta:
			if p.ItemDelta == nil {
				continue
			}
			idx, ok := idxByID[p.ItemDelta.ItemId]
			var item *conduitv1.Item
			if !ok {
				item = &conduitv1.Item{
					ItemId:      p.ItemDelta.ItemId,
					TurnId:      ev.TurnId,
					Kind:        p.ItemDelta.Kind,
					Status:      conduitv1.ItemStatus_ITEM_STATUS_IN_PROGRESS,
					StartedAtMs: ev.TsMs,
				}
				idxByID[item.ItemId] = len(items)
				items = append(items, item)
			} else {
				item = items[idx]
			}
			if p.ItemDelta.TextDelta != "" {
				item.Text += p.ItemDelta.TextDelta
			}
			if p.ItemDelta.TerminalChunk != "" {
				if item.Terminal == nil {
					item.Terminal = &conduitv1.TerminalOutputData{}
				}
				item.Terminal.ChunkText += p.ItemDelta.TerminalChunk
			}
			item.UpdatedAtMs = ev.TsMs
			item.LastSeq = ev.Seq

		case *conduitv1.SessionEvent_ItemCompleted:
			if p.ItemCompleted == nil || p.ItemCompleted.Item == nil {
				continue
			}
			completed := proto.Clone(p.ItemCompleted.Item).(*conduitv1.Item)
			completed.LastSeq = ev.Seq
			if completed.UpdatedAtMs == 0 {
				completed.UpdatedAtMs = ev.TsMs
			}
			if idx, ok := idxByID[completed.ItemId]; ok {
				existing := items[idx]
				// Preserve accumulated delta text if completed event omitted it.
				if completed.Text == "" && existing.Text != "" {
					completed.Text = existing.Text
				}
				if completed.Terminal != nil && existing.Terminal != nil && completed.Terminal.ChunkText == "" && existing.Terminal.ChunkText != "" {
					completed.Terminal.ChunkText = existing.Terminal.ChunkText
				}
				if completed.StartedAtMs == 0 {
					completed.StartedAtMs = existing.StartedAtMs
				}
				items[idx] = completed
			} else {
				idxByID[completed.ItemId] = len(items)
				items = append(items, completed)
			}

		case *conduitv1.SessionEvent_Extension:
			if p.Extension == nil || p.Extension.FallbackMarkdown == "" {
				continue
			}
			extID := ev.ItemId
			if extID == "" {
				extID = fmt.Sprintf("ext-%d", ev.Seq)
			}
			extItem := &conduitv1.Item{
				ItemId:      extID,
				TurnId:      ev.TurnId,
				Kind:        conduitv1.ItemKind_ITEM_KIND_SYSTEM_NOTICE,
				Status:      conduitv1.ItemStatus_ITEM_STATUS_COMPLETED,
				Text:        p.Extension.FallbackMarkdown,
				StartedAtMs: ev.TsMs,
				UpdatedAtMs: ev.TsMs,
				LastSeq:     ev.Seq,
			}
			if idx, ok := idxByID[extID]; ok {
				items[idx] = extItem
			} else {
				idxByID[extID] = len(items)
				items = append(items, extItem)
			}

		case *conduitv1.SessionEvent_TurnCompleted:
			if p.TurnCompleted == nil || p.TurnCompleted.ErrorMessage == "" {
				continue
			}
			errID := fmt.Sprintf("turn-err-%d", ev.Seq)
			errItem := &conduitv1.Item{
				ItemId:      errID,
				TurnId:      p.TurnCompleted.TurnId,
				Kind:        conduitv1.ItemKind_ITEM_KIND_SYSTEM_NOTICE,
				Status:      conduitv1.ItemStatus_ITEM_STATUS_FAILED,
				Text:        p.TurnCompleted.ErrorMessage,
				StartedAtMs: ev.TsMs,
				UpdatedAtMs: ev.TsMs,
				LastSeq:     ev.Seq,
			}
			idxByID[errID] = len(items)
			items = append(items, errItem)
		}
	}

	var sessClone *conduitv1.Session
	if sess != nil {
		sessClone = proto.Clone(sess).(*conduitv1.Session)
		sessClone.HeadSeq = snapshotSeq
	}

	return &conduitv1.SessionSnapshot{
		Session:          sessClone,
		SnapshotSeq:      snapshotSeq,
		Items:            items,
		PendingApprovals: pendingApprovals,
		GeneratedAtMs:    time.Now().UnixMilli(),
	}
}
