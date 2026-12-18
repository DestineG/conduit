package account

import (
	"fmt"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// Enumerate dates in UTC so a midnight transition cannot shift subsequent dates.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func dayStart(date time.Time, loc *time.Location) time.Time {
	y, m, d := date.Date()
	t := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if civil(t).Before(date) {
		_, end := t.ZoneBounds()
		if !end.IsZero() {
			return end
		}
	}
	return t
}

func hourlyBucket(t time.Time, h int) *model.UsageBucket {
	start := time.Date(t.Year(), t.Month(), t.Day(), h, 0, 0, 0, t.Location())
	if h == 0 {
		start = dayStart(civil(t), t.Location())
	}
	return &model.UsageBucket{Label: fmt.Sprintf("%02d:00", h), BucketStartMs: start.UnixMilli()}
}

func usageKey(t time.Time, period string) string {
	if period == "today" {
		return fmt.Sprintf("%02d:00", t.Hour()/2*2)
	}
	return t.Format("2006-01-02")
}

// QueryUsageLedger returns ascending timestamps. Advance by calendar dates
// because neighboring local midnights need not be 24 hours apart.
func usageBuckets(period string, now, first time.Time, entries []model.UsageLedgerEntry) map[string]*model.UsageBucket {
	out := map[string]*model.UsageBucket{}
	if period == "today" {
		for h := 0; h <= now.Hour(); h += 2 {
			b := hourlyBucket(now, h)
			out[b.Label] = b
		}
		return out
	}
	last := civil(now)
	layout := "01-02"
	if period == "all" {
		for len(entries) > 0 && entries[0].TsMs <= 0 {
			entries = entries[1:]
		}
		if len(entries) == 0 {
			return out
		}
		first = civil(time.UnixMilli(entries[0].TsMs).In(now.Location()))
		last = civil(time.UnixMilli(entries[len(entries)-1].TsMs).In(now.Location()))
		// For longer histories the report inserts only occupied days.
		if last.After(first.AddDate(0, 0, 365)) {
			return out
		}
		if first.Year() != last.Year() {
			layout = "06-01-02"
		}
	}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		out[usageKey(d, period)] = &model.UsageBucket{Label: d.Format(layout), BucketStartMs: dayStart(d, now.Location()).UnixMilli()}
	}
	return out
}
