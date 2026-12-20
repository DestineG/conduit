package antigravity

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (r *Runtime) RefreshQuota(ctx context.Context) ([]model.QuotaWindow, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	raw, err := r.client.runAgy(ctx, "usage", "--json")
	if err != nil {
		message := strings.ToLower(string(raw))
		for _, hint := range []string{"unauthorized", "unauthenticated", "login required", "not logged in", "please sign in", "please log in", "auth_required"} {
			if strings.Contains(message, hint) {
				return nil, model.NewError(model.ErrorCodeDesktopAuthRequired, "desktop login required")
			}
		}
		return nil, err
	}
	return parseAgyUsage(raw, time.Now().UnixMilli())
}

var errUsage = errors.New("invalid or empty agy usage")

func parseAgyUsage(data []byte, now int64) ([]model.QuotaWindow, error) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	containers := []string{"groups", "quota_groups", "model_groups", "usage_groups", "buckets", "windows", "quota_windows", "quota_buckets"}
	if obj, ok := root.(map[string]any); ok {
		if cmd, exists := obj["command"]; exists {
			command, _ := cmd.(map[string]any)
			data, _ := command["data"].(map[string]any)
			// Wrapper names describe the command, never the quota group.
			root = nil
			for _, key := range containers {
				if child, ok := data[key]; ok {
					root = child
					break
				}
			}
		} else if usage, ok := obj["usage"].(map[string]any); ok && (usage["groups"] != nil || usage["buckets"] != nil) {
			root = usage
		}
	}
	var windows []model.QuotaWindow
	var walk func(any, string) error
	walk = func(node any, group string) error {
		switch v := node.(type) {
		case []any:
			if len(v) == 0 {
				return errUsage
			}
			for _, child := range v {
				if err := walk(child, group); err != nil {
					return err
				}
			}
		case map[string]any:
			label := strField(v, "group_label", "group_name", "group")
			if label == "" && group == "" {
				label = strField(v, "display_name", "name", "label")
			}
			if label != "" {
				group = label
			}
			for _, key := range containers {
				if child, ok := v[key]; ok {
					return walk(child, group)
				}
			}
			found := false
			for _, key := range slices.Sorted(maps.Keys(v)) {
				if child := v[key]; child != nil && v["window_id"] == nil && v["id"] == nil {
					switch child.(type) {
					case []any, map[string]any:
					default:
						continue
					}
					found = true
					if err := walk(child, key); err != nil {
						return err
					}
				}
			}
			if found {
				return nil
			}
			id := strings.TrimSpace(strField(v, "window_id", "id"))
			if id == "" {
				return errUsage
			}
			low := strings.ToLower(id)
			if strings.TrimSpace(group) == "" {
				switch {
				case strings.HasPrefix(low, "gemini-"):
					group = "Gemini Models"
				case strings.HasPrefix(low, "3p-"):
					group = "Claude and GPT models"
				}
			}

			w := model.QuotaWindow{WindowID: id, Label: id, GroupLabel: group, Source: model.QuotaSourceOfficialQuota, HasOfficialQuota: true, AsOfMs: now}
			switch {
			case low == "5h" || strings.HasSuffix(low, "-5h"):
				w.Label = "5 小时"
			case strings.HasSuffix(low, "weekly"), low == "7d", strings.HasSuffix(low, "-7d"):
				w.Label = "7 天"
			}
			if d, ok := v["disabled"]; ok {
				disabled, valid := d.(bool)
				if !valid {
					return errUsage
				}
				w.Disabled = disabled
			}
			if w.Disabled {
				w.Note = "暂不适用"
			} else {
				f, ok := v["remaining_fraction"].(float64)
				if !ok {
					return errUsage
				}
				w.RemainingPercent = math.Max(0, math.Min(100, f*100))
				w.UsedPercent = 100 - w.RemainingPercent
			}
			switch reset := v["reset_time"].(type) {
			case nil:
			case float64:
				w.ResetAtMs = int64(reset)
			case string:
				if reset != "" {
					if ms, err := strconv.ParseInt(reset, 10, 64); err == nil {
						w.ResetAtMs = ms
					} else {
						t, err := time.Parse(time.RFC3339, reset)
						if err != nil {
							return errUsage
						}
						w.ResetAtMs = t.UnixMilli()
					}
				}
			default:
				return errUsage
			}
			if w.ResetAtMs > 0 && w.ResetAtMs < 1e12 {
				w.ResetAtMs *= 1000
			}
			if expired, ok := v["expired"].(bool); ok && expired {
				w.Stale = true
			}
			windows = append(windows, w)
		default:
			return errUsage
		}
		return nil
	}
	if err := walk(root, ""); err != nil || len(windows) == 0 {
		return nil, errUsage
	}
	order := map[string]int{}
	for _, w := range windows {
		if _, ok := order[w.GroupLabel]; !ok {
			order[w.GroupLabel] = len(order)
		}
	}
	sort.SliceStable(windows, func(i, j int) bool {
		a, b := windows[i], windows[j]
		if a.GroupLabel != b.GroupLabel {
			return order[a.GroupLabel] < order[b.GroupLabel]
		}
		return a.Label == "5 小时" && b.Label != "5 小时"
	})
	return windows, nil
}
