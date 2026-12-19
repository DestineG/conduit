package api

import (
	"google.golang.org/protobuf/proto"
	"sort"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	v "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v3"
	w "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/projection"
)

func directoryError() *w.ProtocolError {
	e := toProtoError(model.NewError(model.ErrorCodeInvalidArgument, "目录超出连接容量，请使用局域网直连或关闭包含归档会话"))
	e.DetailJson = `{"reason":"directory_too_large"}`
	return e
}

func directoryResult(cmdID string, s *v.DirectorySnapshot, limit int) *v.CommandResult {
	res := &v.CommandResult{CmdId: cmdID, Ok: true, AppliedRev: s.Rev, Body: &v.CommandResult_GetDirectorySnapshot{GetDirectorySnapshot: &v.GetDirectorySnapshotResponse{Snapshot: s}}}
	if proto.Size(&v.AppEnvelope{Body: &v.AppEnvelope_CommandResult{CommandResult: res}}) > limit {
		return &v.CommandResult{CmdId: cmdID, Error: directoryError()}
	}
	return res
}

func hostFrame(d *v.HostDelta) *v.AppEnvelope {
	return &v.AppEnvelope{Body: &v.AppEnvelope_HostDelta{HostDelta: d}}
}

// A false result asks the caller to replace incremental replay with a full resync.
// Never send a partial replay before discovering an oversized delta.
func catchupFrames(batch []model.HostDelta, limit int) ([]*v.AppEnvelope, bool) {
	var frames []*v.AppEnvelope
	for _, delta := range batch {
		d := toProtoHostDelta(delta)
		env := hostFrame(d)
		if proto.Size(env) <= limit {
			frames = append(frames, env)
			continue
		}
		s := d.GetDirectorySnapshot()
		if s == nil {
			return nil, false
		}
		split := fitAndSplitDirectorySnapshot(s, limit)
		if split == nil {
			return nil, true
		}
		if len(split) > 1 && len(frames) > 0 {
			if prev := frames[len(frames)-1].GetHostDelta(); prev.GetResync() != nil {
				prev.Rev = 0
			}
		}
		frames = append(frames, split...)
	}
	return frames, true
}

// Takes ownership of the converted snapshot. Preflight every frame before sending any.
func fitAndSplitDirectorySnapshot(s *v.DirectorySnapshot, limit int) []*v.AppEnvelope {
	main := hostFrame(&v.HostDelta{HostEpoch: s.HostEpoch, Rev: s.Rev, Body: &v.HostDelta_DirectorySnapshot{DirectorySnapshot: s}})
	frames := []*v.AppEnvelope{main}
	if proto.Size(main) <= limit {
		return frames
	}
	if s.Rev == 0 {
		return nil
	}
	// Stage the prefix. Only the last patch commits the snapshot revision.
	rev := s.Rev
	s.Rev = 0
	main.GetHostDelta().Rev = 0
	refs := map[string]bool{}
	for _, n := range s.UnreadNotifications {
		refs[n.SessionId] = true
	}
	rows := s.Sessions
	s.Sessions = nil
	var rest []*v.SessionRow
	for _, r := range rows {
		if r.Pinned || r.AttentionFlags != 0 || r.PendingApprovalCount != 0 || r.PendingInputCount != 0 || refs[r.SessionId] {
			s.Sessions = append(s.Sessions, r)
		} else {
			rest = append(rest, r)
		}
	}
	if len(rest) == 0 {
		if len(s.Sessions) == 0 {
			return nil
		}
		last := len(s.Sessions) - 1
		rest = append(rest, s.Sessions[last])
		s.Sessions = s.Sessions[:last]
	}
	if proto.Size(main) > limit {
		// If priority rows alone fill the frame, spill the suffix before ordinary rows.
		priority := s.Sessions
		n := sort.Search(len(priority)+1, func(i int) bool { s.Sessions = priority[:i]; return proto.Size(main) > limit })
		if n == 0 {
			return nil
		}
		s.Sessions = priority[:n-1]
		rest = append(priority[n-1:], rest...)
	}
	for len(rest) > 0 {
		patch := &v.DirectoryPatch{}
		env := hostFrame(&v.HostDelta{HostEpoch: s.HostEpoch, Body: &v.HostDelta_Directory{Directory: patch}})
		fits := func(n int) bool {
			patch.UpsertedSessions = rest[:n]
			env.GetHostDelta().Rev = 0
			if n == len(rest) {
				env.GetHostDelta().Rev = rev
			}
			return proto.Size(env) <= limit
		}
		hi := 1
		for hi < len(rest) && fits(hi) {
			hi = min(len(rest), hi*2)
		}
		n := sort.Search(hi, func(i int) bool { return !fits(i + 1) })
		if n == 0 {
			return nil
		}
		fits(n)
		frames = append(frames, env)
		rest = rest[n:]
	}
	return frames
}

func sendDirectoryFailure(c *access.Conn) {
	_ = c.SendWire(&w.WireEnvelope{Message: &w.WireEnvelope_ProtocolError{ProtocolError: directoryError()}})
	// Ordered command error also drains the high priority wire error before closing.
	_ = sendOrdered(c, access.PriorityHigh, &v.AppEnvelope{Body: &v.AppEnvelope_CommandResult{CommandResult: &v.CommandResult{Error: directoryError()}}})
	_ = c.Close()
}

// A replacement must capture the snapshot and its live tail together.
func (b *Bridge) liveFrames(sub *projection.HostSubscriber, d model.HostDelta, archived bool, limit int) (*projection.HostSubscriber, []*v.AppEnvelope) {
	env := hostFrame(toProtoHostDelta(d))
	if proto.Size(env) <= limit {
		return sub, []*v.AppEnvelope{env}
	}
	next, batch := b.kernel.Projection().ReplaceSnapshot(sub, archived)
	if next == nil {
		return nil, nil
	}
	frames, _ := catchupFrames(batch, limit)
	return next, frames
}
