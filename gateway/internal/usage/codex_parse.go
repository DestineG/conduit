package usage

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/sources"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type parser struct {
	// Earlier checkpoints stopped before an unresolved line. Read them
	// once and transfer verification to the independent pending groups.
	PendingDeltas                       map[string]*pendingDelta `json:",omitempty"`
	DeltaSearch                         *deltaSearch             `json:",omitempty"`
	DeltaGroups                         bool                     `json:",omitempty"`
	CrossSourceSteps                    bool                     `json:",omitempty"`
	SourceEventIDs                      bool                     `json:",omitempty"`
	retainedDeltas                      map[int64][]store.RetainedDelta
	retainedStepTimes                   store.StepTimes // Rebuilt from the active ledger, never serialized.
	Native, Parent, Model, Turn, Header string
	Total                               counters
	Epoch, Ordinal                      int64
	DeltaCounts                         map[string]uint64 `json:",omitempty"`
	Gap                                 bool
	Limits                              *model.QuotaSample
}

type counters struct{ Input, Cache, Output, Reasoning, Total int64 }

func (x counters) valid() bool {
	return min(x.Input, x.Cache, x.Output, x.Reasoning, x.Total) >= 0 && x.Input <= math.MaxInt64-x.Output
}

func (x counters) id() string {
	return fmt.Sprintf("%d/%d/%d/%d/%d", x.Input, x.Cache, x.Output, x.Reasoning, x.Total)
}

type object map[string]json.RawMessage

func obj(raw []byte) object { var o object; _ = json.Unmarshal(raw, &o); return o }
func (o object) str(keys ...string) string {
	for _, k := range keys {
		if v := o[k]; len(v) > 0 {
			var s string
			if json.Unmarshal(v, &s) == nil && len(s) <= 512 && s != "" {
				return s
			}
		}
	}
	return ""
}

func (o object) n(keys ...string) int64 {
	for _, k := range keys {
		if v := o[k]; len(v) > 0 && string(v) != "null" {
			n, e := strconv.ParseInt(strings.Trim(string(v), "\""), 10, 64)
			if e != nil {
				return -1
			}
			return n
		}
	}
	return 0
}

func (o object) ts() int64 {
	for _, k := range []string{"timestamp", "created_at", "createdAt", "ts"} {
		if t, e := time.Parse(time.RFC3339Nano, o.str(k)); e == nil {
			return t.UnixMilli()
		}
		if t := o.n(k); t > 1e12 {
			return t
		} else if t > 1e9 {
			return t * 1000
		}
	}
	return 0
}

func tuple(o object) counters {
	return counters{o.n("input_tokens"), o.n("cached_input_tokens", "cache_read_tokens"), o.n("output_tokens"), o.n("reasoning_output_tokens"), o.n("total_tokens")}
}

func (p *parser) event(d model.DataSource, ts int64, disc string, v counters) *model.UsageObservation {
	if !v.valid() || ts <= 0 || p.Native == "" || v.Input > math.MaxInt64-v.Cache || v.Input+v.Cache > math.MaxInt64-v.Output {
		p.Gap = true
		return nil
	}
	// A compact step with explicit zeroes can still override a later sibling.
	// Its final copy key includes the reconciled counters in selectedUsage.
	var copyKey, legacyCopyKey string
	eventFor := func(source string) string {
		return sources.Hash("event-v1", d.AgentID, source, p.Native, disc)
	}
	eventID := eventFor(d.SourceID)
	var recovered []string
	if strings.HasPrefix(disc, "step/") {
		// Indexed steps have stable identities even when compact and full
		// timestamps differ. Unindexed discriminators already include time.
		copyKey = "step/" + sources.Hash("copy-v3", d.AgentID, p.Native, disc)
		legacyKey := func(at int64) string {
			return "step/" + sources.Hash("copy-v2", d.AgentID, p.Native, fmt.Sprint(at), disc)
		}
		legacyCopyKey = legacyKey(ts)
		seen := map[int64]bool{ts: true}
		recoverTimes := func(times []int64) {
			for _, at := range times {
				if !seen[at] {
					recovered = append(recovered, legacyKey(at))
					seen[at] = true
				}
			}
		}
		recoverTimes(p.retainedStepTimes.ByCopy[copyKey])
		// Probe the same discriminator in every retained source. These
		// aliases only link steps. selectedUsage still compares final counters.
		for source, events := range p.retainedStepTimes.BySource {
			id := eventID
			if source != d.SourceID {
				id = eventFor(source)
			}
			recoverTimes(events[id])
		}
	} else {
		if v.Input+v.Cache+v.Output == 0 {
			return nil
		}
		copyKey = p.rolloutCopyKey(d.AgentID, ts, disc, v)
	}
	return &model.UsageObservation{AgentID: d.AgentID, NativeID: p.Native, SourceID: d.SourceID, ParentNativeID: p.Parent, TurnID: p.Turn, TsMs: ts, ModelID: p.Model, ModelLabel: p.Model, Calls: 1, InputTokens: v.Input, OutputTokens: v.Output, CacheReadTokens: v.Cache, ReasoningTokens: v.Reasoning,
		EventID: eventID, CopyKey: copyKey, LegacyCopyKey: legacyCopyKey, RecoveredStepKeys: recovered}
}

func (p *parser) rolloutCopyKey(agent string, ts int64, disc string, net counters) string {
	return sources.Hash("copy-v1", agent, p.Native, p.Header, fmt.Sprint(ts), disc, net.id())
}

func (p *parser) rollout(d model.DataSource, o object, limits func([]byte, int64) []model.QuotaWindow) *model.UsageObservation {
	v := obj(o["payload"])
	ts := o.ts()
	switch o.str("type") {
	case "session_meta":
		p.Native = v.str("id")
		p.Header = v.str("timestamp")
		if p.Header == "" {
			p.Header = o.str("timestamp")
		}
		p.Parent = v.str("parent_thread_id")
		if p.Parent == "" {
			p.Parent = obj(obj(obj(v["source"])["subagent"])["thread_spawn"]).str("parent_thread_id")
		}
		p.Model = v.str("model")
	case "turn_context":
		p.Model = v.str("model")
		p.Turn = v.str("turn_id")
	case "event_msg":
		if v.str("type") != "token_count" {
			return nil
		}
		if limits != nil && ts > 0 && (p.Limits == nil || p.Limits.ActivityMs <= ts) {
			if w := limits(o["payload"], ts); len(w) > 0 {
				p.Limits = &model.QuotaSample{Origin: "rollout", SourceID: d.SourceID, ObservedMs: ts, ActivityMs: ts, Windows: w}
			}
		}
		info := obj(v["info"])
		if info == nil {
			return nil
		}
		last := tuple(obj(info["last_token_usage"]))
		total := tuple(obj(info["total_token_usage"]))
		if !last.valid() || !total.valid() {
			p.Gap = true
			return nil
		}
		if m := v.str("model"); m != "" {
			p.Model = m
		}
		var disc string
		if total != (counters{}) {
			prev := p.Total
			if total == prev {
				return nil
			}
			if total.Input < prev.Input || total.Output < prev.Output || total.Cache < prev.Cache || total.Total < prev.Total {
				p.Epoch++
				prev = counters{}
			}
			if last == (counters{}) {
				last = counters{total.Input - prev.Input, total.Cache - prev.Cache, total.Output - prev.Output, total.Reasoning - prev.Reasoning, total.Total - prev.Total}
			}
			p.Total = total
			disc = fmt.Sprintf("cdx-total/%d/%s", p.Epoch, total.id())
		} else {
			// v1 advanced the file ordinal even for zero or invalid cache deltas.
			p.Ordinal++
		}
		if last.Input < last.Cache {
			p.Gap = true
			return nil
		}
		gross := last
		last.Input -= last.Cache
		if disc != "" {
			row := p.event(d, ts, disc, last)
			if row != nil {
				// The raw observation is shared across copies. Neither the local
				// reset epoch nor a delta inferred from the local prefix identifies it.
				row.CopyKey = "total/" + sources.Hash("copy-total-v1", d.AgentID, p.Native, p.Header, fmt.Sprint(ts), total.id())
				row.CounterFlags |= model.CumulativeUsage
				row.RecoveredTotalKeys = p.totalAliases(d.AgentID, ts, total)
			}
			return row
		}
		// Copies can have different prefixes. Only earlier observations of
		// this exact delta contribute to its ordinal across scan boundaries.
		key := sources.Hash("cdx-delta", p.Native, p.Header, fmt.Sprint(ts), p.Turn, last.id())
		ordinal := p.DeltaCounts[key] + 1
		row := p.event(d, ts, sources.Hash(key, fmt.Sprint(ordinal)), last)
		if row != nil {
			row.DeltaGroup = "delta/" + sources.Hash(d.AgentID, key)
			if ordinal == 1 {
				row.DeltaAliases = p.deltaAliases(d.AgentID, ts, key, gross, last)
				if p.DeltaSearch != nil {
					if p.PendingDeltas == nil {
						p.PendingDeltas = make(map[string]*pendingDelta)
					}
					p.PendingDeltas[key] = &pendingDelta{Aliases: row.DeltaAliases, Search: p.DeltaSearch, Header: p.Header, Ordinal: p.Ordinal, Gross: gross, Net: last}
					p.DeltaSearch = nil
				}
			}
			old := sources.Hash("cdx-delta", fmt.Sprint(ts), p.Turn, gross.id(), fmt.Sprint(p.Ordinal))
			row.LegacyCopyKey = p.rolloutCopyKey(d.AgentID, ts, old, last)
			if p.DeltaCounts == nil {
				p.DeltaCounts = make(map[string]uint64)
			}
			p.DeltaCounts[key] = ordinal
			if wait := p.PendingDeltas[key]; wait != nil {
				if len(wait.Rows) < wait.Search.Unresolved {
					wait.Rows = append(wait.Rows, *row)
					return nil
				}
				row.DeltaAliases = wait.Aliases
			}
		}
		return row
	}
	return nil
}

// The v1 file ordinal included zero-token lines. Test the full copy
// identity, including header and gross/net counters, independently of
// the incoming ordinal. Never infer a match from counters alone.
func (p *parser) deltaAliases(agent string, ts int64, key string, gross, net counters) []string {
	pending := p.DeltaSearch
	p.DeltaSearch = nil
	wanted := make(map[string]bool)
	unknown := make(map[string]store.RetainedDelta)
	var limit int64
	var hints []int64
	for _, r := range p.retainedDeltas[ts] {
		if r.Cumulative || r.Header != "" && r.Header != p.Header || r.Turn != p.Turn || r.Input != net.Input || r.Cache != net.Cache || r.Output != net.Output || r.Reasoning != net.Reasoning {
			continue
		}
		// Older ledgers lost the class bit. A matching cumulative event
		// identity proves distinction even without an active file header.
		if r.Ordinal == 0 && p.initialTotal(agent, r, gross) {
			continue
		}
		wanted[r.Key] = true
		if r.Ordinal == 0 {
			unknown[r.Key] = r
		}
		limit = max(limit, r.Ordinal)
		hints = append(hints, r.Position)
	}
	if len(wanted) == 0 {
		return nil
	}
	var aliases []string
	check := func(n int64) {
		ord := fmt.Sprint(n)
		legacy := sources.Hash("cdx-delta", fmt.Sprint(ts), p.Turn, gross.id(), ord)
		for _, disc := range []string{legacy, sources.Hash(key, ord)} {
			candidate := p.rolloutCopyKey(agent, ts, disc, net)
			if wanted[candidate] {
				aliases = append(aliases, candidate)
				delete(wanted, candidate)
			}
		}
	}
	// Try aligned copies and the retained insertion positions first.
	// Ordinary files need no search through the rest of the ordinal range.
	check(p.Ordinal)
	for _, hint := range hints {
		if len(wanted) == 0 {
			break
		}
		check(hint)
	}
	for n := int64(1); n <= limit && len(wanted) > 0; n++ {
		check(n)
	}
	// Missing active metadata gives no upper bound. Continue each
	// uncertain peer in bounded batches, independently of file progress.
	unresolved := 0
	for id, r := range unknown {
		if !wanted[id] {
			continue
		}
		through := int64(0)
		if pending != nil && pending.Key == key {
			through = pending.Through[id]
		}
		if through > 0 {
			// Recheck the last ordinal in case this peer was already
			// resolved while another one still needed more work.
			through--
		}
		end := through + deltaSearchBatch
		for n := through + 1; n <= end; n++ {
			ord := strconv.FormatInt(n, 10)
			legacy := sources.Hash("cdx-delta", fmt.Sprint(ts), p.Turn, gross.id(), ord)
			matched := false
			for _, disc := range []string{legacy, sources.Hash(key, ord)} {
				if p.rolloutCopyKey(agent, ts, disc, net) == id {
					aliases = append(aliases, id)
					matched = true
					break
				}
				// The v1 event does not depend on the header. Finding
				// its ordinal with a different copy key proves distinction.
				if sources.Hash("event-v1", agent, r.Source, p.Native, disc) == r.Event {
					matched = true
					break
				}
			}
			if matched {
				delete(wanted, id)
				end = n
				break
			}
		}
		if pending == nil || pending.Key != key {
			pending = &deltaSearch{Key: key, Through: map[string]int64{}}
		}
		pending.Through[id] = end
		if wanted[id] {
			unresolved++
			pending.Unresolved = unresolved
			p.DeltaSearch = pending
		}
	}
	return aliases
}

const deltaSearchBatch = 1024

type deltaSearch struct {
	Key, LineHash string
	Through       map[string]int64
	Unresolved    int
}

// The verified file prefix owns these rows. A replacement discards the
// group along with its parser state. Reserve at most one occurrence per
// uncertain peer. Published surplus and later releases share a DeltaGroup,
// so the ledger ranks them together when aliases arrive.
type pendingDelta struct {
	Aliases    []string
	Search     *deltaSearch
	Header     string
	Ordinal    int64
	Gross, Net counters
	Rows       []model.UsageObservation
}

func (p *parser) resumeDeltas(agent string) []model.UsageObservation {
	var ready []model.UsageObservation
	for key, group := range p.PendingDeltas {
		if group == nil || len(group.Rows) == 0 {
			p.Gap = true
			delete(p.PendingDeltas, key)
			continue
		}
		first := &group.Rows[0]
		verifier := parser{Native: first.NativeID, Turn: first.TurnID, Header: group.Header, Ordinal: group.Ordinal, DeltaSearch: group.Search, retainedDeltas: p.retainedDeltas}
		// Old checkpoints retained proofs only on the first withheld row.
		if group.Aliases == nil {
			group.Aliases = first.DeltaAliases
		}
		for _, alias := range verifier.deltaAliases(agent, first.TsMs, key, group.Gross, group.Net) {
			if !slices.Contains(group.Aliases, alias) {
				group.Aliases = append(group.Aliases, alias)
			}
		}
		first.DeltaAliases = group.Aliases
		if verifier.DeltaSearch != nil {
			group.Search = verifier.DeltaSearch
			if n := group.Search.Unresolved; n < len(group.Rows) {
				group.Rows[n].DeltaAliases = group.Aliases
				ready = append(ready, group.Rows[n:]...)
				group.Rows = group.Rows[:n]
			}
			continue
		}
		ready = append(ready, group.Rows...)
		delete(p.PendingDeltas, key)
	}
	return ready
}

// An initial cumulative observation can be reconstructed from its gross
// counters when the provider omitted total_tokens or included their sum.
// Other shapes stay unresolved unless their full identity can be verified.
func (p *parser) initialTotal(agent string, r store.RetainedDelta, gross counters) bool {
	if r.Position != 1 {
		return false
	}
	for _, total := range []int64{0, gross.Input + gross.Output} {
		gross.Total = total
		if sources.Hash("event-v1", agent, r.Source, p.Native, "cdx-total/0/"+gross.id()) == r.Event {
			return true
		}
	}
	return false
}

// Offline v7 peers cannot rebuild immediately. Verify the old event's
// cumulative discriminator and header against the incoming raw tuple.
// A local subtraction or coincident timestamp alone is never a match.
func (p *parser) totalAliases(agent string, ts int64, total counters) []string {
	var aliases []string
	for _, r := range p.retainedDeltas[ts] {
		if !r.Cumulative || r.Header == "" || r.Header != p.Header {
			continue
		}
		for epoch := int64(0); epoch <= r.Epoch && epoch <= r.Position; epoch++ {
			disc := fmt.Sprintf("cdx-total/%d/%s", epoch, total.id())
			if sources.Hash("event-v1", agent, r.Source, p.Native, disc) == r.Event {
				aliases = append(aliases, r.Key)
				break
			}
		}
	}
	return aliases
}
