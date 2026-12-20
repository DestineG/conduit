package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type History struct {
	db    *store.Store
	reg   *agent.Registry
	index sync.Map
	watch Watch
}

type entry struct {
	path, identity, native string
	mtime, size            int64
}

func NewHistory(db *store.Store, r *agent.Registry) *History { return &History{db: db, reg: r} }
func readHeader(l driver.SourceLayout, f *os.File, path string) (string, bool) {
	if l.Transcript {
		if l.Header != nil {
			data, _ := io.ReadAll(io.LimitReader(f, 128<<10))
			if _, ok := l.Header(data); !ok {
				return "", false
			}
		}
		return strings.Split(filepath.ToSlash(path), "/")[1], true
	}
	if l.Header == nil {
		return "", false
	}
	data, _ := io.ReadAll(io.LimitReader(f, 128<<10))
	line, _, ok := bytes.Cut(data, []byte{10})
	if !ok {
		return "", false
	}
	return l.Header(line)
}

func (h *History) Scan(ctx context.Context, d model.DataSource, visit func(model.SessionRecord)) {
	if !d.SessionsEnabled || !d.ReadOnly || d.Kind == model.SourceKindHistory {
		return
	}
	drv, ok := h.reg.Driver(d.AgentID)
	if !ok {
		return
	}
	l := Layout(drv)
	x, e := Open(d, l, h.reg.DataDir)
	if e != nil {
		return
	}
	defer x.Close()
	_ = h.watch.Walk(ctx, x, d, d.SessionGen, false, func(path string, i os.FileInfo) bool {
		key := Hash(d.SourceID, path, fmt.Sprint(d.SessionGen))
		cached, _ := h.index.Load(key)
		old, _ := cached.(entry)

		f, identity, e := x.File(path)
		if e != nil {
			return true
		}
		defer f.Close()
		if old.mtime == i.ModTime().UnixNano() && old.size == i.Size() && old.identity == identity {
			return true
		}
		native, interactive := readHeader(l, f, path)
		if ctx.Err() != nil {
			return false
		}
		if !interactive || native == "" || strings.ContainsAny(native, "/\\:\x00") || len(native) > 256 {
			h.index.Store(key, entry{path, identity, native, i.ModTime().UnixNano(), i.Size()})
			return true
		}
		sid := SessionID(d.AgentID, d.SourceID, native)
		ent := entry{path, identity, native, i.ModTime().UnixNano(), i.Size()}
		if l.Transcript && strings.HasSuffix(path, "_full.jsonl") {
			if v, ok := h.index.Load(sid); ok && !strings.HasSuffix(v.(entry).path, "_full.jsonl") {
				return true
			}
		}
		h.index.Store(sid, ent)
		rec := model.SessionRecord{SessionID: sid, AgentID: d.AgentID, SourceID: d.SourceID, SourceLabel: d.Label, SessionGen: d.SessionGen, SourceReadOnly: true, NativeID: native, Kind: model.SessionKindUser, Origin: model.SessionOriginAttached, CreatedAtMs: i.ModTime().UnixMilli(), UpdatedAtMs: i.ModTime().UnixMilli(), Title: d.Label}
		if pg, e := readPage(ctx, f, identity, withSibling(x, path, l), rec, driver.HistoryPageReq{Limit: 20}); e == nil {
			for _, item := range pg.Items {
				if item.Kind == model.ItemKindUserMessage && item.Text != "" {
					rec.Title, _ = model.TruncateUTF8(strings.Join(strings.Fields(item.Text), " "), 128)
					break
				}
			}
		}
		visit(rec)
		h.index.Store(key, ent)
		return true
	})
}

func (h *History) Page(ctx context.Context, rec model.SessionRecord, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	empty := driver.HistoryPageResult{}
	drv, ok := h.reg.Driver(rec.AgentID)
	if !ok {
		return empty, ErrUnsafe
	}
	l := Layout(drv)
	state, e := h.db.ListDataSources(rec.AgentID)
	if e != nil {
		return empty, e
	}
	for _, d := range state.Sources {
		if d.SourceID != rec.SourceID || !d.SessionsEnabled || !d.ReadOnly || d.SessionGen != rec.SessionGen {
			continue
		}
		var x *Root
		legacyOnly := d.Kind == model.SourceKindHistory
		if legacyOnly {
			x, e = legacy(h.db, h.reg.DataDir, rec, l)
		} else {
			x, e = Open(d, l, h.reg.DataDir)
		}
		if e != nil {
			return h.savedPage(ctx, rec, req)
		}
		defer x.Close()
		var result driver.HistoryPageResult
		found := false
		read := func(path string, _ os.FileInfo) bool {
			f, id, err := x.File(path)
			if err != nil {
				return true
			}
			defer f.Close()
			native, interactive := readHeader(l, f, path)
			if native != rec.NativeID || !legacyOnly && !interactive {
				return true
			}
			result, e = readPage(ctx, f, id, withSibling(x, path, l), rec, req)
			found = true
			return false
		}
		if !legacyOnly {
			if ent, ok := h.index.Load(SessionID(rec.AgentID, rec.SourceID, rec.NativeID)); ok {
				read(ent.(entry).path, nil)
			}
		}
		if !found {
			_ = x.Walk(ctx, read)
		}
		if found {
			return result, e
		}
		return h.savedPage(ctx, rec, req)
	}
	return empty, model.NewError(model.ErrorCodeNotFound, "history unavailable")
}

// previousBoundary skips the payload of an oversized line. end excludes
// its terminating newline, so the returned cursor strictly decreases.
func previousBoundary(ctx context.Context, f *os.File, end int64) (int64, error) {
	var buf [64 << 10]byte
	for end > 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		start := max(int64(0), end-int64(len(buf)))
		part := buf[:end-start]
		if _, err := f.ReadAt(part, start); err != nil {
			return 0, ErrUnsafe
		}
		if pos := bytes.LastIndexByte(part, 10); pos >= 0 {
			return start + int64(pos) + 1, nil
		}
		end = start
	}
	return 0, nil
}

func readPage(ctx context.Context, f *os.File, id string, l driver.SourceLayout, rec model.SessionRecord, req driver.HistoryPageReq) (driver.HistoryPageResult, error) {
	var out driver.HistoryPageResult
	i, e := f.Stat()
	if e != nil {
		return out, ErrUnsafe
	}
	end := i.Size()
	prefix := Hash("history", id, rec.SessionID, rec.SourceID)[:20] + ":"
	if req.BeforeCursor != "" {
		s, ok := strings.CutPrefix(req.BeforeCursor, prefix)
		end, e = strconv.ParseInt(s, 10, 64)
		if !ok || e != nil || end < 0 || end > i.Size() {
			return out, model.NewError(model.ErrorCodeInvalidArgument, "invalid history cursor")
		}
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 40
	}
	limit = min(limit, 256)
	// Reuse one window across oversized records, including a partial EOF.
	// Skip directly to older content so the client need not page through
	// empty results when the file ends in a large tool output.
	data := make([]byte, min(end, 2<<20))
	var start int64
	var at int
	for {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		start = max(int64(0), end-int64(len(data)))
		data = data[:end-start]
		if _, e = f.ReadAt(data, start); e != nil {
			return out, ErrUnsafe
		}
		at = bytes.LastIndexByte(data, 10)
		if start == 0 || at >= 0 && (at < len(data)-1 || bytes.LastIndexByte(data[:at], 10) >= 0) {
			break
		}
		end, e = previousBoundary(ctx, f, start)
		if e != nil || end == 0 {
			return out, e
		}
	}
	before := start
	for at >= 0 && len(out.Items) < limit {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		prev := bytes.LastIndexByte(data[:at], 10)
		before = start + int64(prev+1)
		if prev < 0 && start != 0 {
			before = start + int64(at+1)
			break
		}
		items := l.Decode(rec.SessionID, rec.NativeID, int(before), data[prev+1:at])
		out.Items = append(items, out.Items...)
		at = prev
	}
	if before > 0 && before < end {
		out.HasMore = true
		out.NextCursor = prefix + strconv.FormatInt(before, 10)
	}
	return out, nil
}

// withSibling hydrates requested compact steps only. A page never trusts a
// filename from the transcript and reads at most one bounded sibling tail.
func withSibling(root *Root, path string, l driver.SourceLayout) driver.SourceLayout {
	if l.HydrationStep == nil || filepath.Base(path) != "transcript.jsonl" {
		return l
	}
	decode := l.Decode
	var steps map[int64][]byte
	l.Decode = func(sid, native string, off int, raw []byte) []model.Item {
		if step, ok := l.HydrationStep(raw); ok {
			if steps == nil {
				steps = map[int64][]byte{}
				f, _, e := root.File(filepath.Join(filepath.Dir(path), "transcript_full.jsonl"))
				if e == nil {
					defer f.Close()
					if info, e := f.Stat(); e == nil {
						start := max(int64(0), info.Size()-(2<<20))
						data, _ := io.ReadAll(io.NewSectionReader(f, start, 2<<20))
						if start != 0 {
							_, data, _ = bytes.Cut(data, []byte{10})
						}
						for len(data) > 0 {
							line, rest, ok := bytes.Cut(data, []byte{10})
							if !ok {
								break
							}
							data = rest
							var probe struct {
								Index *int64 `json:"step_index"`
							}
							if json.Unmarshal(line, &probe) == nil && probe.Index != nil {
								steps[*probe.Index] = line
							}
						}
					}
				}
			}
			if line := steps[step]; len(line) > 0 {
				if items := decode(sid, native, off, line); len(items) > 0 {
					return items
				}
			}
		}
		return decode(sid, native, off, raw)
	}
	return l
}
