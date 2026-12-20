package store

import (
	"fmt"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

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

// Enumerate civil dates, not fixed 24h durations. Long all-time histories
// stay sparse. Occupied buckets were already accumulated while streaming.
func fillBuckets(period string, now, first, last time.Time, out map[string]*model.UsageBucket) {
	if period == "today" {
		for h := 0; h <= now.Hour(); h += 2 {
			b := hourlyBucket(now, h)
			if out[b.Label] == nil {
				out[b.Label] = b
			}
		}
		return
	}
	layout := "01-02"
	if period == "all" {
		if first.IsZero() || last.After(first.AddDate(0, 0, 365)) {
			return
		}
		if first.Year() != last.Year() {
			layout = "06-01-02"
		}
	}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		k := usageKey(d, period)
		if out[k] == nil {
			out[k] = &model.UsageBucket{BucketStartMs: dayStart(d, now.Location()).UnixMilli()}
		}
		out[k].Label = d.Format(layout)
	}
}
