package kernel

import (
	"crypto/sha256"
	"reflect"
	"slices"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func indexWindow(s *SessionState) {
	clear(s.ItemIndex)
	clear(s.AbsorbedUserItems)
	for i, it := range s.Items {
		s.ItemIndex[it.ItemID] = i
		if it.FallbackID && strings.HasPrefix(it.ItemID, "usr_") {
			s.AbsorbedUserItems[it.ItemID] = true
		}
		if it.ProviderItemID != "" {
			s.ItemIndex[it.ProviderItemID] = i
			s.AbsorbedUserItems[it.ItemID] = true
		}
	}
}

// Replay only display events. Queue review, drafts and runtime state have
// separate authoritative owners. Withdrawal deliberately leaves sequence gaps.
func (k *Kernel) restoreWindow(s *SessionState) {
	s.streamFloor = s.Record.HeadSeq
	id := s.Record.SessionID
	snap, err := k.st.GetSessionSnapshot(id)
	if err != nil && err != store.ErrNotFound {
		k.logger.Printf("read session snapshot: %v", err)
	}
	var seq uint64
	if snap != nil {
		s.Items, s.History, seq = snap.Items, snap.Detail.History, snap.SnapshotSeq
		indexWindow(s)
	}
	for seq < s.Record.HeadSeq {
		events, err := k.st.ListEventsAfter(id, seq, 500)
		if err != nil {
			k.logger.Printf("read session journal: %v", err)
			break
		}
		if len(events) == 0 {
			s.reservedHead = s.Record.HeadSeq
			break
		}
		for _, ev := range events {
			seq = ev.Seq
			if seq > s.Record.HeadSeq {
				break
			}
			if it := ev.ItemUpsert; it != nil {
				idx, ok := s.ItemIndex[it.ItemID]
				if !ok {
					idx = s.insertDisplayItem(*it)
				} else {
					s.Items[idx] = *it
				}
				if it.ProviderItemID != "" {
					s.ItemIndex[it.ProviderItemID] = idx
				}
			} else if d := ev.ItemDelta; d != nil {
				applyItemDelta(s, model.FactItemDelta{ItemID: d.ItemID, TurnID: ev.TurnID, StepID: ev.StepID, Kind: d.Kind, TextDelta: d.TextDelta, TerminalChunk: d.TerminalChunk}, ev.TsMs)
				s.Items[s.ItemIndex[d.ItemID]].LastSeq = ev.Seq
			}
		}
	}
	before := len(s.Items)
	if d, ok := k.agents.Driver(s.Record.AgentID); ok {
		if cleaner, ok := d.(driver.SnapshotCleaner); ok {
			s.Items = cleaner.CleanSnapshotItems(s.Items)
		}
	}
	indexWindow(s)
	if before != len(s.Items) && snap != nil {
		s.Record.HeadSeq++
		snap.Items = s.Items
		snap.SnapshotSeq = s.Record.HeadSeq
		snap.Detail.HeadSeq = s.Record.HeadSeq
		snap.GeneratedAtMs = k.clk.NowMs()
		if err := k.st.UpsertSession(&s.Record); err != nil {
			k.logger.Printf("persist scrubbed session head: %v", err)
		} else if err := k.st.SaveSessionSnapshot(snap); err != nil {
			k.logger.Printf("persist scrubbed snapshot: %v", err)
		}
	}
}

// A cursor page can reach the client before a lagging rollout. Retain
// only the provider identity and a digest, not the older transcript.
type messageIdentity struct {
	turn       string
	role       model.ItemKind
	occurrence int
	text       [sha256.Size]byte
}

func identityOf(it model.Item) messageIdentity {
	return messageIdentity{it.TurnID, it.Kind, it.MessageOccurrence, sha256.Sum256([]byte(strings.TrimSpace(it.Text)))}
}

// Only pair a synthetic identity with a provider identity. Two distinct
// provider IDs, or two equal occurrences from the same source, stay separate.
func messageAlias(s *SessionState, it model.Item) int {
	if it.MessageOccurrence == 0 || it.TurnID == "" {
		return -1
	}
	for i, old := range s.Items {
		if old.FallbackID != it.FallbackID && old.MessageOccurrence == it.MessageOccurrence && old.Kind == it.Kind &&
			old.TurnID == it.TurnID && sameMessageText(old, it) {
			return i
		}
	}
	return -1
}

// Claim each fallback at most once. Keep its display identity and
// index the provider ID so subsequent updates use that same row.
func bindMessageAlias(s *SessionState, it model.Item) int {
	if it.FallbackID || it.ItemID == "" {
		return -1
	}
	i := messageAlias(s, it)
	if i < 0 || s.Items[i].ProviderItemID != "" {
		return -1
	}
	s.Items[i].ProviderItemID = it.ItemID
	s.ItemIndex[it.ItemID] = i
	return i
}

// Live messages have no page ordinal. Count distinct provider rows in
// this turn, excluding unclaimed fallback and local optimistic rows.
func liveOccurrence(s *SessionState, it model.Item) int {
	if it.MessageOccurrence != 0 || it.TurnID == "" || it.Kind != model.ItemKindMarkdown && it.Kind != model.ItemKindUserMessage {
		return it.MessageOccurrence
	}
	n := 1
	for _, row := range s.Items {
		if row.TurnID != it.TurnID || row.Kind != it.Kind || !sameMessageText(row, it) {
			continue
		}
		if row.ItemID == it.ItemID || row.ProviderItemID == it.ItemID {
			if row.MessageOccurrence > 0 {
				return row.MessageOccurrence
			}
			break
		}
		if row.ProviderItemID != "" || !row.FallbackID && !strings.HasPrefix(row.ItemID, "usr_") {
			n = max(n+1, row.MessageOccurrence+1)
		}
	}
	return n
}

func protectsStream(prev, it model.Item, page driver.HistoryPageResult, floor uint64) bool {
	if prev.Status == model.ItemStatusCompleted && page.TerminalTurns != nil && !page.TerminalTurns[it.TurnID] &&
		truncatesContent(prev, it) {
		return true
	}
	if prev.Status == model.ItemStatusCompleted && (it.Status == model.ItemStatusInProgress || it.Kind == model.ItemKindUserMessage && strings.TrimSpace(it.Text) == "" && strings.TrimSpace(prev.Text) != "") {
		return true
	}
	if prev.Status != model.ItemStatusInProgress {
		return false
	}
	if prev.LastSeq > floor || it.Status == model.ItemStatusInProgress || prev.TurnID != it.TurnID {
		return true
	}
	if page.TerminalTurns == nil || page.TerminalTurns[it.TurnID] {
		return false
	}
	// Without an authoritative end only accept a strict extension.
	return len(it.Text) <= len(prev.Text) || !strings.HasPrefix(it.Text, prev.Text) || prev.Terminal != nil
}

// Insert missing provider items before their next known neighbour. Preserve
// journal and local-only rows, including writes that raced the unlocked read.
func mergeHistory(s *SessionState, page driver.HistoryPageResult, readHead uint64) {
	merged := make([]model.Item, 0, len(s.Items)+len(page.Items))
	next := 0
	seen := make(map[string]bool)
	for _, it := range page.Items {
		it = it.Clone()
		if seen[it.ItemID] {
			continue
		}
		seen[it.ItemID] = true
		// A read can contain the same echo waiting for turn/start. Keep
		// the live observation (and its original timestamp) authoritative.
		if deferUserEcho(s, model.FactItemUpsert{Item: it, Historical: true}) {
			continue
		}
		if !s.Record.SourceReadOnly {
			recordReferencedFilesFromItem(s, it)
		}
		idx, ok := s.ItemIndex[it.ItemID]
		if !ok && it.TurnID != "" {
			fg := s.Foreground.underlyingTurn()
			if i := bindMessageAlias(s, it); i >= 0 {
				idx, ok = i, true
			} else if i := findAbsorbableUserItem(s, it, it.StartedAtMs); i >= 0 && s.Items[i].LastSeq <= readHead {
				prev := &s.Items[i]
				accepted := fg.UserItemID == prev.ItemID && fg.NativeTurnID == it.TurnID
				if accepted || prev.TurnID == it.TurnID {
					idx, ok = i, true
					prev.ProviderItemID, prev.TurnID = it.ItemID, it.TurnID
					s.AbsorbedUserItems[prev.ItemID] = true
					if accepted && fg.Kind == FGDispatching && fg.freshEcho(it, 0) {
						fg.tentativeEcho = it.ItemID
					}
				}
			}
		}
		if !ok && !it.FallbackID && it.Kind == model.ItemKindMarkdown && page.TerminalTurns != nil && !page.TerminalTurns[it.TurnID] && s.holdStream(it) {
			continue
		}
		if ok {
			delete(s.provisional, it.ItemID)
			// Prefer a newer provider revision, preserving local display IDs,
			// journal sequence and attachments omitted by history readers.
			prev := s.Items[idx]
			// A provider read may stamp its response at fetch time. It
			// cannot finish a live stream or supersede a racing mutation.
			protected := protectsStream(prev, it, page, s.streamFloor)
			if prev.LastSeq <= readHead && !protected && it.UpdatedAtMs > prev.UpdatedAtMs && prev.Status != model.ItemStatusFailed {
				it.ItemID, it.ProviderItemID, it.LastSeq = prev.ItemID, prev.ProviderItemID, prev.LastSeq
				it.FallbackID = prev.FallbackID
				if len(it.Attachments) == 0 {
					it.Attachments = prev.Attachments
				}
				s.Items[idx] = it
			}
			if idx >= next {
				merged = append(merged, s.Items[next:idx+1]...)
				next = idx + 1
			}
		} else {
			for next < len(s.Items) && it.StartedAtMs > 0 && s.Items[next].StartedAtMs > 0 && s.Items[next].StartedAtMs < it.StartedAtMs {
				merged = append(merged, s.Items[next])
				next++
			}
			merged = append(merged, it)
		}
	}
	s.Items = append(merged, s.Items[next:]...)
	indexWindow(s)
	s.History = model.HistoryWindow{HasOlder: page.HasMore, OldestCursor: page.NextCursor}
	s.Hydrated = true
}

// History changes have no corresponding journal event. Reserve a gap
// atomically with the window so every incremental reader must resync.
func (a *SessionActor) hydrateLocked(page driver.HistoryPageResult, head uint64, now int64) error {
	s := a.state
	old, history := s.Items, s.History
	fg := s.Foreground.underlyingTurn()
	tentative := fg.tentativeEcho
	s.Items = slices.Clone(old)
	mergeHistory(s, page, head)
	if s.Record.SourceReadOnly || s.hasReservedHead() {
		return nil
	}
	if len(old) == 0 && len(s.Items) == 0 || reflect.DeepEqual(old, s.Items) {
		return nil
	}
	s.Record.HeadSeq++
	snap := a.SnapshotLocked(now)
	if err := a.st.PublishHistoryWindow(&snap); err != nil {
		s.Record.HeadSeq--
		fg.tentativeEcho = tentative
		s.Items, s.History, s.Hydrated = old, history, false
		indexWindow(s)
		return err
	}
	for id, sub := range a.subs {
		sub.overflow.Store(true)
		sub.Close()
		delete(a.subs, id)
	}
	return nil
}

func (s *SessionState) hasReservedHead() bool {
	return s.reservedHead != 0 && s.reservedHead == s.Record.HeadSeq
}

// Older pages share the same optimistic display rows as the hydrated
// window. Only bind an exact turn that existed before the unlocked read.
func bindPageAlias(s *SessionState, it model.Item, head uint64) int {
	if idx := bindMessageAlias(s, it); idx >= 0 {
		return idx
	}
	if it.TurnID == "" || it.FallbackID || it.ItemID == "" {
		return -1
	}
	i := findAbsorbableUserItem(s, it, it.StartedAtMs)
	if i < 0 {
		return -1
	}
	row := &s.Items[i]
	if row.LastSeq > head || row.TurnID != it.TurnID || row.ProviderItemID != "" ||
		it.MessageOccurrence > 1 && row.MessageOccurrence != it.MessageOccurrence {
		return -1
	}
	row.ProviderItemID, row.MessageOccurrence = it.ItemID, it.MessageOccurrence
	s.AbsorbedUserItems[row.ItemID] = true
	s.ItemIndex[it.ItemID] = i
	return i
}

func sameMessageText(a, b model.Item) bool {
	left, right := strings.TrimSpace(a.Text), strings.TrimSpace(b.Text)
	if left == right {
		return true
	}
	if a.Kind != model.ItemKindUserMessage {
		return false
	}
	if len(left) > len(right) {
		left, right = right, left
	}
	return strings.HasPrefix(right, left+"\n\n<attachments>") && strings.HasSuffix(right, "</attachments>")
}

func truncatesContent(prev, it model.Item) bool {
	shorter := func(old, new string) bool { return len(new) < len(old) && strings.HasPrefix(old, new) }
	return shorter(prev.Text, it.Text) ||
		prev.Terminal != nil && (it.Terminal == nil || shorter(prev.Terminal.ChunkText, it.Terminal.ChunkText)) ||
		prev.FileDiff != nil && (it.FileDiff == nil || shorter(prev.FileDiff.UnifiedDiff, it.FileDiff.UnifiedDiff))
}

// Record adjacency across cursor pages without retaining their bodies.
// The provider can later announce the same rows in any order.
func (s *SessionState) indexPage(items []model.Item) {
	if s.pagedNext == nil {
		s.pagedNext = make(map[string]string)
	}
	next := s.pageFront
	if next == "" && len(s.Items) > 0 {
		next = s.Items[0].ItemID
	}
	for i := len(items) - 1; i >= 0; i-- {
		id := items[i].ItemID
		if id == "" {
			continue
		}
		if _, known := s.pagedNext[id]; !known && id != next {
			s.pagedNext[id] = next
		}
		next = id
	}
	s.pageFront = next
}

func (s *SessionState) nextVisible(id string) string {
	for n := 0; n < len(s.pagedNext); n++ {
		id = s.pagedNext[id]
		if id == "" {
			break
		}
		if idx, ok := s.ItemIndex[id]; ok {
			return s.Items[idx].ItemID
		}
	}
	return ""
}

func (s *SessionState) insertDisplayItem(it model.Item) int {
	if idx, ok := s.ItemIndex[it.BeforeItemID]; it.BeforeItemID != "" && ok {
		s.Items = slices.Insert(s.Items, idx, it)
		for id, pos := range s.ItemIndex {
			if pos >= idx {
				s.ItemIndex[id] = pos + 1
			}
		}
		s.ItemIndex[it.ItemID] = idx
		return idx
	}
	idx := len(s.Items)
	s.ItemIndex[it.ItemID] = idx
	s.Items = append(s.Items, it)
	return idx
}
