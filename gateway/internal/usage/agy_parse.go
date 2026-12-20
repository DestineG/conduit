package usage

import (
	"fmt"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (p *parser) transcript(d model.DataSource, o object) *model.UsageObservation {
	if strings.ToUpper(o.str("type")) != "PLANNER_RESPONSE" {
		return nil
	}
	pr := obj(o["plannerResponse"])
	u := obj(o["usageMetadata"])
	if u == nil {
		u = obj(pr["usageMetadata"])
	}
	var flags uint8
	counter := func(bit uint8, field string, aliases ...string) int64 {
		if raw := o[field]; len(raw) > 0 && string(raw) != "null" {
			return o.n(field)
		}
		for _, key := range aliases {
			if raw := u[key]; len(raw) > 0 && string(raw) != "null" {
				return u.n(key)
			}
		}
		flags |= bit
		return 0
	}
	v := counters{
		Input:     counter(model.MissingInput, "input_tokens", "promptTokenCount", "inputTokens"),
		Cache:     counter(model.MissingCache, "cache_read_tokens", "cachedContentTokenCount", "cacheReadTokens"),
		Output:    counter(model.MissingOutput, "output_tokens", "candidatesTokenCount", "outputTokens"),
		Reasoning: counter(model.MissingReasoning, "reasoning_tokens", "thoughtsTokenCount", "reasoningTokens"),
	}
	// Nested prompt totals include cache reads. Flat input_tokens excludes them.
	if flags&model.MissingInput == 0 && (len(o["input_tokens"]) == 0 || string(o["input_tokens"]) == "null") && v.Input >= 0 && v.Cache >= 0 {
		flags |= model.NestedPrompt
		v.Input = max(0, v.Input-v.Cache)
	}
	if m := o.str("model"); m != "" {
		p.Model = m
	}
	ts := o.ts()
	if ts == 0 {
		ts = obj(o["metadata"]).ts()
	}
	index := o.n("step_index", "stepIndex")
	if index < 0 {
		p.Gap = true
		return nil
	}
	step := fmt.Sprint(index)
	if o["step_index"] == nil && o["stepIndex"] == nil {
		p.Ordinal++
		step = fmt.Sprintf("%d/%d", ts, p.Ordinal)
	}
	row := p.event(d, ts, "step/"+step, v)
	if row != nil {
		row.CounterFlags = flags
	}
	return row
}
