package kernel

import (
	"fmt"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/vfs"
)

func formatRetryInProgressText(attempt, maxAttempts int32) string {
	if maxAttempts > 0 {
		return fmt.Sprintf("正在自动重试 (%d/%d)...", attempt, maxAttempts)
	}
	return fmt.Sprintf("正在自动重试（第 %d 次）...", attempt)
}

func findActiveRetryNoticeIndex(s *SessionState) int {
	for i := len(s.Items) - 1; i >= 0; i-- {
		it := s.Items[i]
		if it.Kind == model.ItemKindRetryNotice && it.RetryInfo != nil && it.RetryInfo.IsRetrying {
			return i
		}
		if it.Kind == model.ItemKindUserMessage {
			break
		}
	}
	return -1
}

func resolveActiveRetryNotices(s *SessionState, recovered bool, nowMs int64, res *ReduceResult) {
	for i := range s.Items {
		it := &s.Items[i]
		if it.Kind != model.ItemKindRetryNotice || it.RetryInfo == nil || !it.RetryInfo.IsRetrying {
			continue
		}
		ri := *it.RetryInfo
		ri.IsRetrying = false
		if recovered {
			ri.RecoveredAttempts = ri.RetryingAttempt
			it.Status = model.ItemStatusCompleted
			it.Text = fmt.Sprintf("已自动重试恢复（%d 次）", ri.RetryingAttempt)
		} else {
			it.Status = model.ItemStatusFailed
			it.Text = fmt.Sprintf("自动重试失败（共 %d 次）", ri.RetryingAttempt)
		}
		it.RetryInfo = &ri
		it.UpdatedAtMs = nowMs
		cp := *it
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        cp.TurnID,
			StepID:        cp.StepID,
			ItemID:        cp.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &cp,
		})
	}
}

func isAgentOutputItemKind(k model.ItemKind) bool {
	switch k {
	case model.ItemKindMarkdown,
		model.ItemKindThinking,
		model.ItemKindToolCall,
		model.ItemKindTerminalOutput,
		model.ItemKindFileDiff,
		model.ItemKindArtifact,
		model.ItemKindSubagentSpawn:
		return true
	default:
		return false
	}
}

// findAbsorbableUserItem locates the earliest unmatched gateway usr_* item within 15m
// that corresponds to an incoming transcript USER_INPUT item (1:1 absorption; #432 P0-3, #534/#535).
func findAbsorbableUserItem(s *SessionState, incoming model.Item, nowMs int64) int {
	if incoming.Kind != model.ItemKindUserMessage || strings.HasPrefix(incoming.ItemID, "usr_") {
		return -1
	}
	incText := strings.TrimSpace(incoming.Text)
	const windowMs int64 = 15 * 60_000
	for i, existing := range s.Items {
		if existing.Kind != model.ItemKindUserMessage || !strings.HasPrefix(existing.ItemID, "usr_") {
			continue
		}
		if existing.Status == model.ItemStatusFailed || s.AbsorbedUserItems[existing.ItemID] {
			continue
		}
		// Gateway rows are optimistic (even their initial status is completed).
		// A different turn may match text only while this dispatch is live.
		fg := s.Foreground.underlyingTurn()
		if existing.TurnID != "" && existing.TurnID != incoming.TurnID &&
			(existing.TurnID != fg.TurnID && existing.ItemID != fg.UserItemID || incoming.TurnID != "" && incoming.TurnID != fg.NativeTurnID) {
			continue
		}
		exact := incoming.TurnID != "" && existing.TurnID == incoming.TurnID
		if !exact && existing.StartedAtMs > 0 && nowMs-existing.StartedAtMs > windowMs {
			continue
		}
		exText := strings.TrimSpace(existing.Text)
		if exText != "" {
			// An accepted turn may start its user item before filling in
			// text. Reserve the display ID without treating it as delivery.
			if incText == "" && incoming.Status == model.ItemStatusInProgress && (exact || incoming.TurnID != "" && incoming.TurnID == fg.NativeTurnID && existing.ItemID == fg.UserItemID) {
				return i
			}
			if incText == exText || strings.HasPrefix(incText, exText) {
				return i
			}
		} else if incText == "" && len(existing.Attachments) > 0 && len(existing.Attachments) == len(incoming.Attachments) {
			return i
		}
	}
	return -1
}

// A display match may include a formatted attachment trailer. Only a
// fresh echo can release its queue entry. A blank start reserves the
// provider ID for exactly one filled observation on this dispatch.
func confirmsUserDispatch(s *SessionState, item model.Item, observed int64) bool {
	fg := s.Foreground.evidenceTurn()
	if fg.Kind != FGDispatching || !fg.SendStarted || item.Kind != model.ItemKindUserMessage || item.ItemID == "" || strings.HasPrefix(item.ItemID, "usr_") {
		return false
	}
	if idx, seen := s.ItemIndex[item.ItemID]; seen && (fg.tentativeEcho != item.ItemID || item.TurnID == "" || item.TurnID != fg.NativeTurnID || s.Items[idx].ItemID != fg.UserItemID) {
		return false
	}
	if !fg.freshEcho(item, observed) {
		return false
	}
	if item.TurnID == "" && item.StartedAtMs <= 0 && item.UpdatedAtMs <= 0 {
		return false
	}
	if item.TurnID != "" && item.TurnID != fg.TurnID && item.TurnID != fg.NativeTurnID {
		return false
	}
	input := fg.Unsent
	if fg.QueueItemID != "" {
		for i := range s.Queue.Items {
			if s.Queue.Items[i].ItemID == fg.QueueItemID {
				input = &s.Queue.Items[i]
				break
			}
		}
	}
	return exactInput(input, item)
}

func exactInput(input *model.QueueItem, item model.Item) bool {
	if input == nil || strings.TrimSpace(input.Text) != strings.TrimSpace(item.Text) || len(input.Attachments) != len(item.Attachments) {
		return false
	}
	for i, a := range input.Attachments {
		b := item.Attachments[i]
		if a.SHA256Hex != b.SHA256Hex || a.Filename != b.Filename {
			return false
		}
	}
	return true
}

func (fg *ForegroundSlot) freshEcho(item model.Item, observed int64) bool {
	start := max(fg.StartedAtMs, fg.SendStartedAtMs)
	return (item.StartedAtMs <= 0 || item.StartedAtMs >= start) && (item.UpdatedAtMs <= 0 || item.UpdatedAtMs >= start) && (observed <= 0 || observed >= start)
}

func recordReferencedFile(s *SessionState, raw string) bool {
	if s == nil {
		return false
	}
	norm, ok := vfs.NormalizeFileURI(raw)
	if !ok {
		return false
	}
	if s.ReferencedFiles == nil {
		s.ReferencedFiles = make(map[string]struct{})
	}
	if _, exists := s.ReferencedFiles[norm]; exists {
		return false
	}
	if len(s.ReferencedFiles) >= MaxReferencedFilesPerSession {
		return false
	}
	s.ReferencedFiles[norm] = struct{}{}
	return true
}

// recordReferencedFilesFromItem collects explicitly referenced file paths ONLY from
// ItemKindMarkdown (file:// links), ItemKindArtifact (absolute RelativePath), and
// ItemKindUserMessage (Attachments[].FilePath + file:// links). NEVER scans tool/terminal/thinking/system output (#557).
func recordReferencedFilesFromItem(s *SessionState, item model.Item) {
	if s == nil {
		return
	}
	switch item.Kind {
	case model.ItemKindMarkdown:
		for _, p := range vfs.ExtractReferencedFilePaths(item.Text) {
			recordReferencedFile(s, p)
		}
	case model.ItemKindArtifact:
		if item.Artifact != nil && item.Artifact.RelativePath != "" {
			recordReferencedFile(s, item.Artifact.RelativePath)
		}
	case model.ItemKindUserMessage:
		for _, att := range item.Attachments {
			if att.FilePath != "" {
				recordReferencedFile(s, att.FilePath)
			}
		}
		for _, p := range vfs.ExtractReferencedFilePaths(item.Text) {
			recordReferencedFile(s, p)
		}
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// A late transcript read is displayable even if its contents predate the
// current send. Check the original item too, before a delta or upsert
// replaces its timestamps.
func observeOutput(s *SessionState, item model.Item, observed, now int64, res *ReduceResult) {
	fg := s.Foreground.evidenceTurn()
	if fg.Kind == FGDispatching && !fg.SendStarted && s.Foreground.Kind == FGCancelling {
		return
	}
	start := max(fg.StartedAtMs, fg.SendStartedAtMs)
	if now < start || observed > 0 && observed < start {
		return
	}
	bound := fg.SendStarted || fg.Kind == FGActive
	fresh := func(it model.Item) bool {
		return (it.StartedAtMs <= 0 || it.StartedAtMs >= start) &&
			(it.UpdatedAtMs <= 0 || it.UpdatedAtMs >= start) &&
			(!bound || it.TurnID == "" || it.TurnID == fg.TurnID || it.TurnID == fg.NativeTurnID)
	}
	// A live delta may signal external activity before sending. Read time
	// alone never identifies a transcript upsert as output of this send.
	undated := item.TurnID == "" && item.StartedAtMs <= 0 && item.UpdatedAtMs <= 0
	if undated && !fg.HasEvidenceAfterDispatch && (bound || isAgentOutputItemKind(item.Kind)) {
		return
	}
	if !fresh(item) {
		return
	}
	if idx, ok := s.ItemIndex[item.ItemID]; ok && !fresh(s.Items[idx]) {
		return
	}
	if preemptUnsent(s, now, res) {
		s.Foreground.TurnID = item.TurnID
		return
	}
	if fg.Kind == FGDispatching {
		fg.Kind = FGActive
		fg.Provenance = ProvenanceOurs
		fg.Dispatched = true
		fg.Reason = "正在回复"
	}
	if fg.Kind == FGActive {
		fg.HasEvidenceAfterDispatch = true
		fg.IdleConfirmCount = 0
		fg.LastEvidenceMs = now
	}
}

func reduceItems(s *SessionState, fact model.Fact, nowMs int64, res *ReduceResult) {
	switch f := fact.(type) {
	case model.FactItemUpsert:
		item := f.Item.Clone()
		if item.Kind == model.ItemKindUserMessage && !item.FallbackID && item.Status == model.ItemStatusInProgress && strings.TrimSpace(item.Text) == "" && s.holdStream(item) {
			return
		}
		if item.Kind == model.ItemKindUserMessage {
			delete(s.provisional, item.ItemID)
		}
		if item.Kind == model.ItemKindMarkdown && !item.FallbackID {
			if held, ok := s.provisional[item.ItemID]; ok && held.TurnID == item.TurnID && item.Text == "" && item.Status == model.ItemStatusCompleted {
				item.Text = held.Text
			}
			delete(s.provisional, item.ItemID)
			if item.Status == model.ItemStatusInProgress && s.holdStream(item) {
				return
			}
		}
		if item.FallbackID {
			if messageAlias(s, item) >= 0 {
				return
			}
			if key := identityOf(item); s.pagedMessages[key] != "" {
				item.ItemID, item.FallbackID = s.pagedMessages[key], false
				delete(s.pagedMessages, key)
			}
		}
		item.MessageOccurrence = liveOccurrence(s, item)
		if _, known := s.ItemIndex[item.ItemID]; !known {
			bindMessageAlias(s, item)
		}
		// Display defaults below are read time, never delivery evidence.
		confirmed := !f.Historical && confirmsUserDispatch(s, item, f.TsMs)
		if isAgentOutputItemKind(item.Kind) {
			if !f.Rollout || item.TurnID != "" || !s.Foreground.underlyingTurn().SendStarted {
				observeOutput(s, item, f.TsMs, nowMs, res)
			}
		} else {
			if item.UpdatedAtMs == 0 {
				item.UpdatedAtMs = nowMs
			}
			if item.StartedAtMs == 0 {
				item.StartedAtMs = nowMs
			}
		}
		if fg := s.Foreground.evidenceTurn(); fg.tentativeEcho == item.ItemID && strings.TrimSpace(item.Text) != "" {
			fg.tentativeEcho = ""
		}
		if confirmed {
			fg := s.Foreground.evidenceTurn()
			fg.Kind = FGActive
			fg.Dispatched = true
			fg.HasEvidenceAfterDispatch = true
			fg.LastEvidenceMs = nowMs
			fg.IdleConfirmCount = 0
			fg.Reason = ""
			res.DirectoryDirty = true
		}
		if idx, ok := s.ItemIndex[item.ItemID]; ok {
			prev := s.Items[idx]
			if prev.RetryInfo != nil && prev.RetryInfo.IsRetrying && item.RetryInfo == nil {
				ri := *prev.RetryInfo
				ri.IsRetrying = false
				ri.RecoveredAttempts = ri.RetryingAttempt
				item.RetryInfo = &ri
			}
			item.ItemID = prev.ItemID
			item.ProviderItemID = prev.ProviderItemID
			item.FallbackID = prev.FallbackID
			if item.Kind == model.ItemKindUserMessage && strings.TrimSpace(item.Text) == "" && prev.Text != "" {
				item.Text, item.Status = prev.Text, prev.Status
			}
			if len(item.Attachments) == 0 && len(prev.Attachments) > 0 {
				item.Attachments = prev.Attachments
			}
			s.Items[idx] = item
		} else if absorbedIdx := findAbsorbableUserItem(s, item, nowMs); absorbedIdx >= 0 {
			prev := &s.Items[absorbedIdx]
			if s.AbsorbedUserItems == nil {
				s.AbsorbedUserItems = make(map[string]bool)
			}
			s.AbsorbedUserItems[prev.ItemID] = true
			s.ItemIndex[item.ItemID] = absorbedIdx
			fg := s.Foreground.evidenceTurn()
			blank := item.Status == model.ItemStatusInProgress && strings.TrimSpace(item.Text) == ""
			if fg.Kind == FGDispatching && fg.UserItemID == prev.ItemID && item.TurnID != "" && item.TurnID == fg.NativeTurnID && (blank || f.Historical) && fg.freshEcho(f.Item, f.TsMs) {
				fg.tentativeEcho = item.ItemID
			}
			if item.FallbackID {
				prev.FallbackID = true
			} else {
				prev.ProviderItemID = item.ItemID
			}
			prev.MessageOccurrence = item.MessageOccurrence
			if item.TurnID != "" {
				prev.TurnID = item.TurnID
			}
			if len(prev.Attachments) == 0 && len(item.Attachments) > 0 {
				prev.Attachments = item.Attachments
			}
			prev.Status = model.ItemStatusCompleted
			prev.UpdatedAtMs = nowMs
			item = *prev
		} else {
			item.BeforeItemID = s.nextVisible(item.ItemID)
			s.insertDisplayItem(item)
			// #476 #4 + #477 #3: Advance UpdatedAtMs monotonically from item's real timestamp,
			// never blindly clobbering with nowMs (prevents old artifacts from bumping recency).
			itemTs := item.UpdatedAtMs
			if item.StartedAtMs > itemTs {
				itemTs = item.StartedAtMs
			}
			if itemTs > s.Record.UpdatedAtMs {
				s.Record.UpdatedAtMs = itemTs
			}
			res.DirectoryDirty = true
		}

		// Genuine agent output clears stale latched AttentionError (never SystemNotice/RetryNotice/UserMessage)
		// and resolves any active transient API retry notices as recovered.
		if isAgentOutputItemKind(item.Kind) {
			resolveActiveRetryNotices(s, true, nowMs, res)
			if s.AttentionFlags&model.AttentionError != 0 {
				s.AttentionFlags &^= model.AttentionError
				s.AttentionSummary = ""
				res.DirectoryDirty = true
				res.DirectoryImmediate = true
			}
		} else if item.Kind == model.ItemKindSystemNotice && item.Status == model.ItemStatusFailed {
			resolveActiveRetryNotices(s, false, nowMs, res)
		}

		recordReferencedFilesFromItem(s, item)

		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        item.TurnID,
			StepID:        item.StepID,
			ItemID:        item.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &item,
		})

	case model.FactItemDelta:
		// D10: ItemDelta NEVER marks DirectoryDirty unless clearing stale AttentionError or changing phase!
		if isAgentOutputItemKind(f.Kind) {
			resolveActiveRetryNotices(s, true, nowMs, res)
			if s.AttentionFlags&model.AttentionError != 0 {
				s.AttentionFlags &^= model.AttentionError
				s.AttentionSummary = ""
				res.DirectoryDirty = true
				res.DirectoryImmediate = true
			}
			observeOutput(s, model.Item{ItemID: f.ItemID, TurnID: f.TurnID}, f.TsMs, nowMs, res)
		}
		if f.Kind == model.ItemKindMarkdown {
			if idx, ok := s.ItemIndex[f.ItemID]; ok {
				if partial, ok := s.provisional[f.ItemID]; ok && partial.TurnID == f.TurnID {
					partial.Text += f.TextDelta
					partial.UpdatedAtMs = nowMs
					if s.holdStream(partial) {
						return
					}
					// Replace the replay baseline only once the stream diverges.
					reduceItems(s, model.FactItemUpsert{FactMeta: f.FactMeta, Item: partial}, nowMs, res)
					return
				}
				f.ItemID = s.Items[idx].ItemID
			} else {
				partial, held := s.provisional[f.ItemID]
				if !held || partial.TurnID != f.TurnID {
					partial = model.Item{ItemID: f.ItemID, TurnID: f.TurnID, Kind: f.Kind, Status: model.ItemStatusInProgress, StartedAtMs: nowMs}
				}
				partial.Text += f.TextDelta
				partial.UpdatedAtMs = nowMs
				if s.holdStream(partial) {
					return
				}
				if held {
					delete(s.provisional, f.ItemID)
					f.TextDelta = partial.Text
				}
			}
		}
		applyItemDelta(s, f, nowMs)
		if f.Kind == model.ItemKindMarkdown {
			if idx, ok := s.ItemIndex[f.ItemID]; ok {
				recordReferencedFilesFromItem(s, s.Items[idx])
			}
		}
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        f.TurnID,
			StepID:        f.StepID,
			ItemID:        f.ItemID,
			Kind:          model.EventItemDelta,
			ItemDelta: &model.ItemDeltaPayload{
				ItemID:        f.ItemID,
				Kind:          f.Kind,
				TextDelta:     f.TextDelta,
				TerminalChunk: f.TerminalChunk,
			},
		})

	case model.FactAttemptFailed:
		itemID := f.ItemID
		if itemID == "" {
			itemID = fmt.Sprintf("retry:%s:%s", f.TurnID, f.StepID)
		}
		ri := &model.StepRetryInfo{
			RetryingAttempt: f.Attempt,
			MaxAttempts:     f.MaxAttempts,
			LastError:       f.ErrorMessage,
			IsRetrying:      true,
		}
		retryText := formatRetryInProgressText(f.Attempt, f.MaxAttempts)
		var item model.Item
		if idx, ok := s.ItemIndex[itemID]; ok {
			s.Items[idx].Status = model.ItemStatusInProgress
			s.Items[idx].Text = retryText
			s.Items[idx].RetryInfo = ri
			s.Items[idx].UpdatedAtMs = nowMs
			item = s.Items[idx]
		} else if activeIdx := findActiveRetryNoticeIndex(s); activeIdx >= 0 {
			s.Items[activeIdx].Status = model.ItemStatusInProgress
			s.Items[activeIdx].Text = retryText
			s.Items[activeIdx].RetryInfo = ri
			s.Items[activeIdx].UpdatedAtMs = nowMs
			s.ItemIndex[itemID] = activeIdx
			item = s.Items[activeIdx]
		} else {
			item = model.Item{
				ItemID:      itemID,
				TurnID:      f.TurnID,
				StepID:      f.StepID,
				Kind:        model.ItemKindRetryNotice,
				Status:      model.ItemStatusInProgress,
				Text:        retryText,
				RetryInfo:   ri,
				StartedAtMs: nowMs,
				UpdatedAtMs: nowMs,
			}
			s.ItemIndex[itemID] = len(s.Items)
			s.Items = append(s.Items, item)
		}
		res.Events = append(res.Events, model.SessionEvent{
			SchemaVersion: 3,
			SessionID:     s.Record.SessionID,
			TsMs:          nowMs,
			TurnID:        f.TurnID,
			StepID:        f.StepID,
			ItemID:        item.ItemID,
			Kind:          model.EventItemUpsert,
			ItemUpsert:    &item,
		})

	}
}

func applyItemDelta(s *SessionState, f model.FactItemDelta, nowMs int64) {
	if idx, ok := s.ItemIndex[f.ItemID]; ok {
		it := &s.Items[idx]
		if f.TerminalChunk != "" || it.RetryInfo != nil && it.RetryInfo.IsRetrying {
			*it = it.Clone()
		}
		if f.TextDelta != "" {
			it.Text += f.TextDelta
		}
		if f.TerminalChunk != "" {
			if it.Terminal == nil {
				it.Terminal = &model.TerminalOutputData{}
			}
			it.Terminal.ChunkText += f.TerminalChunk
		}
		if it.RetryInfo != nil && it.RetryInfo.IsRetrying {
			it.RetryInfo.IsRetrying = false
			it.RetryInfo.RecoveredAttempts = it.RetryInfo.RetryingAttempt
		}
		it.UpdatedAtMs = nowMs
	} else {
		it := model.Item{
			ItemID:      f.ItemID,
			TurnID:      f.TurnID,
			StepID:      f.StepID,
			Kind:        f.Kind,
			Status:      model.ItemStatusInProgress,
			Text:        f.TextDelta,
			StartedAtMs: nowMs,
			UpdatedAtMs: nowMs,
		}
		if f.TerminalChunk != "" {
			it.Terminal = &model.TerminalOutputData{ChunkText: f.TerminalChunk}
		}
		s.ItemIndex[f.ItemID] = len(s.Items)
		s.Items = append(s.Items, it)
	}
}

// A blank start or prefix cannot distinguish a replay from a new answer.
// While the entire prefix is already visible, delay publishing a second
// identity. Divergence releases the accumulated text as an independent
// stream. Completion binds by exact text and occurrence in reduceItems.
func (s *SessionState) holdStream(it model.Item) bool {
	if it.TurnID == "" || it.ItemID == "" {
		return false
	}
	idx, known := s.ItemIndex[it.ItemID]
	for i, row := range s.Items {
		if (known && i == idx && row.Status == model.ItemStatusCompleted || !known && row.FallbackID && row.ProviderItemID == "") && row.TurnID == it.TurnID && row.Kind == it.Kind &&
			strings.HasPrefix(strings.TrimSpace(row.Text), strings.TrimSpace(it.Text)) {
			if s.provisional == nil {
				s.provisional = make(map[string]model.Item)
			}
			s.provisional[it.ItemID] = it
			return true
		}
	}
	return false
}
