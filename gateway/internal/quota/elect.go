package quota

import (
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func expired(q model.QuotaSample, now int64) bool {
	for _, w := range q.Windows {
		if w.Stale || w.ResetAtMs > 0 && w.ResetAtMs <= now {
			return true
		}
	}
	return false
}

func Elect(state model.AgentSources, samples []model.QuotaSample, activity, now int64, failed bool) *model.AgentQuota {
	var standard string
	enabled := map[string]string{}
	for _, d := range state.Sources {
		if !d.ReadOnly && d.Kind == model.SourceKindStandard {
			standard = d.SourceID
		}
		if d.SessionsEnabled || d.UsageEnabled {
			enabled[d.SourceID] = d.Label
		}
	}
	var rpc, roll, last model.QuotaSample
	for _, q := range samples {
		if q.ObservedMs > now+60000 || q.ActivityMs > now+60000 || len(q.Windows) == 0 {
			continue
		}
		if _, ok := enabled[q.SourceID]; !ok && q.Origin == "rollout" {
			continue
		}
		if q.SourceID == standard {
			activity = max(activity, q.ActivityMs)
		}
		if q.ObservedMs > last.ObservedMs {
			last = q
		}
		if expired(q, now) {
			continue
		}
		if q.Origin != "rollout" {
			if q.SourceID == standard && q.ObservedMs > rpc.ObservedMs {
				rpc = q
			}
			continue
		}
		if q.ActivityMs > roll.ActivityMs || q.ActivityMs == roll.ActivityMs && (q.SourceID == standard && roll.SourceID != standard || q.SourceID == roll.SourceID && q.FileKey < roll.FileKey) {
			roll = q
		}
	}
	best := rpc
	if roll.ActivityMs > activity && roll.ActivityMs >= now-int64(24*time.Hour/time.Millisecond) || len(best.Windows) == 0 {
		best = roll
	}
	if len(best.Windows) == 0 {
		best = last
	}
	if len(best.Windows) == 0 {
		return nil
	}
	signal := model.QuotaSignalDesktopRPC
	if best.Origin == "cli" {
		signal = model.QuotaSignalDesktopCLI
	} else if best.Origin == "rollout" {
		signal = model.QuotaSignalRollout
	}
	q := &model.AgentQuota{Signal: signal, SourceID: best.SourceID, SourceLabel: enabled[best.SourceID], ObservedMs: best.ObservedMs, Windows: append([]model.QuotaWindow(nil), best.Windows...), Stale: expired(best, now) || best.ObservedMs < now-600000 || failed && best.Origin != "rollout"}
	if best.SourceID != standard {
		q.SourceNote = "来自所选历史目录，仅供参考"
	}
	for i := range q.Windows {
		q.Windows[i].Stale = q.Windows[i].Stale || q.Stale
	}
	return q
}

func quotaFamily(label string) string {
	label = strings.ToLower(label)
	switch {
	case strings.Contains(label, "gemini"):
		return "gemini"
	case strings.Contains(label, "claude"), strings.Contains(label, "3p"), strings.Contains(label, "第三方"), strings.Contains(label, "gpt"):
		return "3p"
	}
	return ""
}

func Recovery(q *model.AgentQuota, standard, id string, now int64) bool {
	if q == nil || q.SourceID != standard || q.Stale || q.ObservedMs < now-600000 || q.ObservedMs > now+60000 || q.Signal != model.QuotaSignalDesktopRPC && q.Signal != model.QuotaSignalDesktopCLI {
		return false
	}
	ok := false
	var grouped, gemini, thirdParty bool
	for _, w := range q.Windows {
		if w.GroupLabel != "" && id == "" {
			// Without the original model, require every supported family.
			grouped = true
			switch quotaFamily(w.GroupLabel) {
			case "gemini":
				gemini = true
			case "3p":
				thirdParty = true
			default:
				return false
			}
		}
		if w.GroupLabel != "" && id != "" && !strings.EqualFold(w.GroupLabel, id) && (quotaFamily(id) == "" || quotaFamily(w.GroupLabel) != quotaFamily(id)) {
			continue
		}
		if w.Stale || w.Disabled || w.Blocked || !w.HasOfficialQuota || w.Source != model.QuotaSourceOfficialQuota || w.RemainingPercent <= 0 || w.RemainingPercent > 100 || w.ResetAtMs > 0 && w.ResetAtMs <= now || w.AsOfMs > now+60000 || w.AsOfMs > 0 && w.AsOfMs < now-600000 {
			return false
		}
		ok = true
	}
	return ok && (!grouped || gemini && thirdParty)
}
