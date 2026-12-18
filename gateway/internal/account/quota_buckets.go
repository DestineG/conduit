package account

import (
	"fmt"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func usageKey(t time.Time, period string) int64 {
	if period == "today" {
		return int64(t.Hour() / 2)
	}
	return midnight(t).UnixMilli()
}

// QueryUsageLedger returns ascending timestamps. Advance by calendar dates
// because neighboring local midnights need not be 24 hours apart.
func usageBuckets(period string, now time.Time, since int64, entries []model.UsageLedgerEntry) map[int64]*model.UsageBucket {
	out := map[int64]*model.UsageBucket{}
	if period == "today" {
		for h := 0; h <= now.Hour(); h += 2 {
			start := time.Date(now.Year(), now.Month(), now.Day(), h, 0, 0, 0, now.Location())
			out[int64(h/2)] = &model.UsageBucket{BucketStartMs: start.UnixMilli(), Label: fmt.Sprintf("%02d:00", h)}
		}
		return out
	}
	first, last := time.UnixMilli(since).In(now.Location()), midnight(now)
	layout := "01-02"
	if period == "all" {
		if len(entries) == 0 {
			return out
		}
		first = midnight(time.UnixMilli(entries[0].TsMs).In(now.Location()))
		last = midnight(time.UnixMilli(entries[len(entries)-1].TsMs).In(now.Location()))
		if first.Year() != last.Year() {
			layout = "06-01-02"
		}
	}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		out[d.UnixMilli()] = &model.UsageBucket{Label: d.Format(layout), BucketStartMs: d.UnixMilli()}
	}
	return out
}
