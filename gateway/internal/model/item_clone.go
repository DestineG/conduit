package model

import "slices"

func clonePointer[T any](v *T) *T {
	if v == nil {
		return nil
	}
	copy := *v
	return &copy
}

// Clone detaches every mutable part of a transcript row.
func (it Item) Clone() Item {
	it.ToolCall = clonePointer(it.ToolCall)
	it.FileDiff = clonePointer(it.FileDiff)
	it.Terminal = clonePointer(it.Terminal)
	if it.Terminal != nil {
		it.Terminal.ExitCode = clonePointer(it.Terminal.ExitCode)
	}
	it.Artifact = clonePointer(it.Artifact)
	it.Subagent = clonePointer(it.Subagent)
	it.RetryInfo = clonePointer(it.RetryInfo)
	it.Attachments = slices.Clone(it.Attachments)
	return it
}

func (ap Approval) Clone() Approval {
	ap.AllowedActions = slices.Clone(ap.AllowedActions)
	return ap
}

// CloneItemPayload isolates the transcript and approval payloads handed to
// each subscriber from the actor and the pending journal batch.
func (ev SessionEvent) CloneItemPayload() SessionEvent {
	if ev.ItemUpsert != nil {
		it := ev.ItemUpsert.Clone()
		ev.ItemUpsert = &it
	}
	ev.ItemDelta = clonePointer(ev.ItemDelta)
	if ev.ApprovalRequested != nil {
		ap := ev.ApprovalRequested.Clone()
		ev.ApprovalRequested = &ap
	}
	if ev.ApprovalResolved != nil {
		ap := ev.ApprovalResolved.Clone()
		ev.ApprovalResolved = &ap
	}
	return ev
}
