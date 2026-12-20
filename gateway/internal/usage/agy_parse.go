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
	v := counters{Input: o.n("input_tokens"), Cache: o.n("cache_read_tokens"), Output: o.n("output_tokens"), Reasoning: o.n("reasoning_tokens")}
	if v.Cache == 0 {
		v.Cache = u.n("cachedContentTokenCount", "cacheReadTokens")
	}
	if v.Input == 0 {
		in := u.n("promptTokenCount", "inputTokens")
		if in < 0 {
			p.Gap = true
			return nil
		}
		v.Input = max(0, in-v.Cache)
	}
	if v.Output == 0 {
		v.Output = u.n("candidatesTokenCount", "outputTokens")
	}
	if v.Reasoning == 0 {
		v.Reasoning = u.n("thoughtsTokenCount", "reasoningTokens")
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
	return p.event(d, ts, "step/"+step, v)
}
