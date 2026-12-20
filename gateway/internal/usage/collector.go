package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/agent"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type Collector struct {
	DB             *store.Store
	Registry       *agent.Registry
	Changed        func(string)
	wake           chan bool
	watch          sources.Watch
	force          atomic.Bool
	limitsRevision atomic.Uint64
	workers        chan struct{}
	mu             sync.Mutex
	cancel         map[string]context.CancelFunc
}

func New(db *store.Store, r *agent.Registry, changed func(string)) *Collector {
	return &Collector{DB: db, Registry: r, Changed: changed, workers: make(chan struct{}, 2), wake: make(chan bool, 1), cancel: map[string]context.CancelFunc{}}
}

func (c *Collector) Wake() {
	c.watch.DiscoverTranscripts()
	select {
	case c.wake <- true:
	default:
	}
}

func (c *Collector) Resweep() { c.force.Store(true); c.Wake() }
func (c *Collector) Invalidate(id string) {
	c.mu.Lock()
	if stop := c.cancel[id]; stop != nil {
		stop()
	}
	c.mu.Unlock()
	c.Resweep()
}

type task struct {
	path  string
	stamp time.Time
}

func (c *Collector) Run(ctx context.Context) {
	hot := time.NewTicker(2 * time.Second)
	defer hot.Stop()
	last := time.Time{}
	for {
		full := c.force.Swap(false) || time.Since(last) >= 30*time.Second
		if full {
			last = time.Now()
		}
		for _, drv := range c.Registry.ListDrivers() {
			if ctx.Err() != nil {
				return
			}
			l := sources.Layout(drv)
			if l.Tree == "" {
				continue
			}
			limits := c.limitsRevision.Load()
			state, _ := c.DB.ListDataSources(drv.ID())
			for _, d := range state.Sources {
				if d.Kind == model.SourceKindHistory || !d.UsageEnabled && (!d.SessionsEnabled || l.Limits == nil) {
					continue
				}
				c.Scan(ctx, d, l, full)
			}
			if after, e := c.DB.AgentDataState(drv.ID()); e == nil && (full || limits != c.limitsRevision.Load() || after.UsageRev != state.UsageRev) {
				c.Changed(drv.ID())
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-hot.C:
		case <-c.wake:
		}
	}
}

// Scan returns the number of newly committed rows. A concurrent owner
// keeps its lease until both workers have observed invalidation.
func (c *Collector) Scan(ctx context.Context, d model.DataSource, l driver.SourceLayout, full bool) int64 {
	if l.Tree == "" || ctx.Err() != nil {
		return 0
	}
	c.mu.Lock()
	if c.cancel[d.SourceID] != nil {
		c.mu.Unlock()
		return 0
	}
	sub, cancel := context.WithCancel(ctx)
	c.cancel[d.SourceID] = cancel
	c.mu.Unlock()
	defer func() { cancel(); c.mu.Lock(); delete(c.cancel, d.SourceID); c.mu.Unlock() }()
	state, e := c.DB.ListDataSources(d.AgentID)
	if e != nil {
		return 0
	}
	for _, active := range state.Sources {
		if active.SourceID == d.SourceID && active.SessionGen == d.SessionGen && active.UsageGen == d.UsageGen {
			var count atomic.Int64
			c.scan(sub, active, l, full, &count)
			return count.Load()
		}
	}
	return 0
}

func (c *Collector) scan(ctx context.Context, d model.DataSource, l driver.SourceLayout, full bool, count *atomic.Int64) {
	mark := func(status model.ScanState, code string) {
		if d.UsageEnabled && ctx.Err() == nil {
			_ = c.DB.SetUsageScanState(d.SourceID, d.UsageGen, status, code, time.Now().UnixMilli())
		}
	}
	x, err := sources.Open(d, l, c.Registry.DataDir)
	if err != nil {
		mark(model.ScanStateUnavailable, "UNAVAILABLE")
		return
	}
	defer x.Close()
	if full && d.UsageEnabled && (d.ScanState == model.ScanStatePending || d.LastScanMs == 0) {
		mark(model.ScanStateScanning, "")
		c.Changed(d.AgentID)
	}
	var known map[string]bool
	if full && d.UsageEnabled {
		known, err = c.DB.UsageFiles(d.SourceID)
		if err != nil {
			mark(model.ScanStateError, "SCAN_FAILED")
			return
		}
	}
	var list []task
	err = c.watch.Walk(ctx, x, d, d.UsageGen, full, func(p string, i os.FileInfo) bool {
		if len(known) > 0 {
			delete(known, sources.Hash("file", filepath.ToSlash(p)))
		}
		list = append(list, task{p, i.ModTime()})
		return true
	})
	if err != nil {
		mark(model.ScanStateError, "SCAN_FAILED")
		return
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].stamp.After(list[j].stamp) })
	jobs := make(chan task, 8)
	var wg sync.WaitGroup
	var mu sync.Mutex
	gap := len(known) > 0 || !full && d.ErrorCode != ""
	for range 2 {
		wg.Go(func() {
			for j := range jobs {
				select {
				case <-ctx.Done():
					return
				case c.workers <- struct{}{}:
				}
				bad, err := c.file(ctx, x, d, l, j.path, count)
				<-c.workers
				if bad || err != nil {
					mu.Lock()
					gap = true
					mu.Unlock()
				}
			}
		})
	}
send:
	for _, j := range list {
		select {
		case jobs <- j:
		case <-ctx.Done():
			break send
		}
	}
	close(jobs)
	wg.Wait()
	if !full && d.ScanState != model.ScanStateReady {
		return
	}
	if gap {
		mark(model.ScanStateReady, "GAP")
	} else {
		mark(model.ScanStateReady, "")
	}
}

func hashAt(f *os.File, start, end int64) string {
	b := make([]byte, end-start)
	if _, e := f.ReadAt(b, start); e != nil {
		return ""
	}
	return sources.Hash("boundary", string(b))
}

const chunk = 1 << 20
const rolloutParserVersion = 2 // Rebuild v1 file-wide delta ordinals.

func (c *Collector) file(ctx context.Context, x *sources.Root, d model.DataSource, l driver.SourceLayout, path string, count *atomic.Int64) (bool, error) {
	f, id, e := x.File(path)
	if e != nil {
		return false, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return false, e
	}
	size, mtime := info.Size(), info.ModTime().UnixNano()
	purpose, gen := "usage", d.UsageGen
	if !d.UsageEnabled {
		purpose, gen = "limits", d.SessionGen
	}
	key := sources.Hash("file", filepath.ToSlash(path))
	prev, e := c.DB.GetUsageScanCursor(d.SourceID, key, purpose)
	if e != nil && e != store.ErrNotFound {
		return false, e
	}
	cur := model.UsageScanCursor{SourceID: d.SourceID, SourceGen: gen, FileKey: key, Purpose: purpose, FileIdentity: id, RelPath: path, ParserVersion: rolloutParserVersion, ScanGeneration: 1, ActiveGeneration: 1}
	if l.Transcript {
		cur.ParserVersion = 3
		// Preserve the v1 -> v2 cursor transition for legacy transcripts.
		// Both rebuilds use the current parser, including late step fills.
		if prev != nil && prev.ParserVersion == 1 {
			cur.ParserVersion = 2
		}
	}
	var state parser
	if prev != nil {
		same := prev.FileIdentity == id && prev.ParserVersion == cur.ParserVersion && prev.SourceGen == gen
		// Rebuild once if the old reader only matched other sources by copy key.
		same = same && json.Unmarshal([]byte(prev.ParserStateJSON), &state) == nil &&
			(!l.Transcript || state.CrossSourceSteps && state.SourceEventIDs) &&
			(l.Transcript || purpose != "usage" || state.DeltaGroups)
		if same && prev.SizeBytes == size && prev.MtimeNs == mtime && prev.ActiveGeneration == prev.ScanGeneration {
			return state.Gap, nil
		}
		off := prev.CommittedOffset
		if same && size >= off && prev.SizeBytes <= size && !(prev.SizeBytes == size && prev.MtimeNs != mtime) && prev.PrefixHash == hashAt(f, 0, min(off, 4096)) && prev.BoundaryHash == hashAt(f, max(0, off-4096), off) {
			cur = *prev
		} else {
			cur.ActiveGeneration = prev.ActiveGeneration
			cur.ScanGeneration = prev.ScanGeneration + 1
			state = parser{}
		}
	}
	if !l.Transcript && purpose == "usage" {
		// Rebuild early v2 files once to publish immutable occurrence groups.
		state.DeltaGroups = true
	}
	if l.Transcript {
		state.Native = strings.Split(filepath.ToSlash(path), "/")[1]
		state.CrossSourceSteps = true
		state.SourceEventIDs = true
		state.retainedStepTimes, e = c.DB.UnaliasedStepTimes(d.AgentID, state.Native)
		if e != nil {
			return false, e
		}
	}
	partialStart := purpose == "limits" && size-cur.CommittedOffset > chunk
	if partialStart {
		cur.CommittedOffset = size - chunk
	}
	buf := make([]byte, min(int64(chunk), size-cur.CommittedOffset))
	var pending []byte
	// The unconsumed line is outside the verified prefix. A rewrite or
	// truncation here invalidates its search but not preceding commits.
	search := state.DeltaSearch
	state.DeltaSearch = nil
	for {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		start := cur.CommittedOffset
		data := buf[:min(int64(len(buf)), size-start)]
		reused := copy(data, pending)
		pending = nil
		if reused < len(data) {
			if _, err := f.ReadAt(data[reused:], start+int64(reused)); err != nil {
				return false, err
			}
		}
		var rows []model.UsageObservation
		finished := false
		for n := 0; n < 256; n++ {
			end := bytes.IndexByte(data, '\n')
			if end < 0 {
				if len(data) == chunk && cur.CommittedOffset+chunk < size {
					off := cur.CommittedOffset + chunk
					data = nil
					for off < size && ctx.Err() == nil {
						part := buf[:min(int64(len(buf)), size-off)]
						if _, err := f.ReadAt(part, off); err != nil {
							return false, err
						}
						i := bytes.IndexByte(part, '\n')
						if i >= 0 {
							cur.CommittedOffset = off + int64(i) + 1
							cur.LineNo++
							state.Gap = true
							break
						}
						off += int64(len(part))
					}
					finished = off >= size
				} else {
					finished = start+int64(len(buf)) >= size
				}
				break
			}
			raw := data[:end]
			data = data[end+1:]
			cur.CommittedOffset += int64(end + 1)
			cur.LineNo++
			if partialStart {
				partialStart = false
				continue
			}
			o := obj(raw)
			if o == nil {
				state.Gap = true
				continue
			}
			var row *model.UsageObservation
			if l.Transcript {
				row = state.transcript(d, o)
			} else {
				if purpose == "usage" && o.str("type") == "event_msg" && state.Native != "" && state.retainedDeltas == nil {
					state.retainedDeltas, e = c.DB.RetainedDeltas(d.AgentID, state.Native, d.SourceID, key)
					if e != nil {
						return false, e
					}
				}
				before := state
				if search != nil {
					if search.LineHash == sources.Hash("delta-line", string(raw)) {
						state.DeltaSearch = search
					}
					search = nil
				}
				row = state.rollout(d, o, l.Limits)
				if state.DeltaSearch != nil {
					// No occurrence has been admitted yet. Persist only
					// verification progress alongside the preceding rows.
					before.DeltaSearch = state.DeltaSearch
					before.DeltaSearch.LineHash = sources.Hash("delta-line", string(raw))
					state = before
					cur.LineNo--
					cur.CommittedOffset -= int64(end + 1)
					break
				}
			}
			if row != nil && d.UsageEnabled {
				rows = append(rows, *row)
			}
		}
		pending = data
		if cur.CommittedOffset >= size {
			finished = true
		}
		cur.SizeBytes = -1
		cur.MtimeNs = mtime
		cur.NativeID = state.Native
		cur.LastScanMs = time.Now().UnixMilli()
		if finished {
			cur.ActiveGeneration = cur.ScanGeneration
			cur.SizeBytes = size
		}
		cur.PrefixHash = hashAt(f, 0, min(4096, cur.CommittedOffset))
		cur.BoundaryHash = hashAt(f, max(0, cur.CommittedOffset-4096), cur.CommittedOffset)
		if state.Limits != nil {
			state.Limits.FileKey = key
		}
		raw, _ := json.Marshal(state)
		cur.ParserStateJSON = string(raw)
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if v, e := f.Stat(); e != nil || v.Size() < size || v.Size() == size && v.ModTime().UnixNano() != mtime {
			return false, sources.ErrUnsafe
		}
		verify, actual, e := x.File(path)
		if e != nil {
			return false, e
		}
		verify.Close()
		if actual != id {
			return false, sources.ErrUnsafe
		}
		batch := store.UsageBatch{Previous: prev, Cursor: cur, Observations: rows}
		if finished && l.Limits != nil {
			batch.ReplaceLimits = true
			batch.Sample = state.Limits
		}
		n, e := c.DB.CommitUsageBatch(batch)
		if e != nil {
			return false, e
		}
		if batch.ReplaceLimits {
			c.limitsRevision.Add(1)
		}
		count.Add(n)
		if state.DeltaSearch != nil {
			return true, nil
		}
		if finished {
			return state.Gap, nil
		}
		old := cur
		prev = &old
	}
}

func (c *Collector) RPC(f model.FactUsageObserved) {
	v := f.Observation
	if v.EventID == "" || v.EventID == "0/0/0/0/0" || f.NativeID == "" || v.InputTokens+v.OutputTokens+v.CacheReadTokens <= 0 {
		return
	}
	state, _ := c.DB.ListDataSources(f.AgentID)
	for _, d := range state.Sources {
		if d.SourceID != f.SourceID || !d.UsageEnabled || d.ReadOnly {
			continue
		}
		key := "@rpc/" + sources.Hash("native", f.NativeID)
		old, _ := c.DB.GetUsageScanCursor(d.SourceID, key, "usage")
		cur := model.UsageScanCursor{FileKey: key, SourceID: d.SourceID, Purpose: "usage", FileIdentity: key, NativeID: f.NativeID, ActiveGeneration: 1, ScanGeneration: 1, SourceGen: d.UsageGen, LastScanMs: f.TsMs}
		v.AgentID = f.AgentID
		v.SourceID = d.SourceID
		v.NativeID = f.NativeID
		v.TsMs = f.TsMs
		v.EventID = sources.Hash("event-v1", v.AgentID, v.SourceID, v.NativeID, fmt.Sprintf("cdx-total/0/%s", v.EventID))
		v.CopyKey = sources.Hash("rpc", v.EventID)
		_, _ = c.DB.CommitUsageBatch(store.UsageBatch{Previous: old, Cursor: cur, Observations: []model.UsageObservation{v}})
	}
}
