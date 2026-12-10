package core

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
)

func (g *Gateway) handleAutomationsExtension(ctx context.Context, cmdID string, req *conduitv1.InvokeExtensionRequest) *conduitv1.CommandResult {
	g.adaptersMu.RLock()
	adps := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		adps[k] = v
	}
	g.adaptersMu.RUnlock()

	switch strings.ToLower(strings.TrimSpace(req.Method)) {
	case "list":
		var all []adapter.AutomationItem
		for _, a := range adps {
			prov, ok := a.(adapter.AutomationsProvider)
			if !ok {
				continue
			}
			items, err := prov.ListAutomations(ctx)
			if err != nil {
				continue
			}
			all = append(all, items...)
		}
		sort.SliceStable(all, func(i, j int) bool {
			// Schedules first, then daemons; protected items last; alphabetical tie-break.
			if all[i].Protected != all[j].Protected {
				return !all[i].Protected
			}
			if all[i].Kind != all[j].Kind {
				return all[i].Kind == "schedule"
			}
			return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
		})
		if all == nil {
			all = []adapter.AutomationItem{}
		}
		raw, _ := json.Marshal(map[string]any{
			"ok":    true,
			"items": all,
		})
		return &conduitv1.CommandResult{
			CmdId: cmdID,
			Ok:    true,
			Body: &conduitv1.CommandResult_InvokeExtension{
				InvokeExtension: &conduitv1.InvokeExtensionResponse{
					PayloadJson: string(raw),
				},
			},
		}

	case "run_now":
		var body struct {
			ID      string `json:"id"`
			AgentID string `json:"agent_id"`
		}
		if err := json.Unmarshal([]byte(req.PayloadJson), &body); err != nil || strings.TrimSpace(body.ID) == "" {
			return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing automation id")
		}
		targetID := strings.TrimSpace(body.ID)
		targetAgent := strings.TrimSpace(body.AgentID)

		for id, a := range adps {
			if targetAgent != "" && !strings.EqualFold(id, targetAgent) {
				continue
			}
			prov, ok := a.(adapter.AutomationsProvider)
			if !ok {
				continue
			}
			items, err := prov.ListAutomations(ctx)
			if err != nil {
				continue
			}
			for _, it := range items {
				if it.ID != targetID {
					continue
				}
				if it.Protected {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, "protected automation cannot be triggered or modified from mobile")
				}
				if it.Kind != "schedule" || !it.CanRunNow {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN, "only schedule automations with run_now capability can be triggered manually")
				}
				sid, err := prov.RunAutomationNow(ctx, it.ID)
				if err != nil {
					return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
				}
				raw, _ := json.Marshal(map[string]any{
					"ok":         true,
					"id":         it.ID,
					"session_id": sid,
				})
				return &conduitv1.CommandResult{
					CmdId: cmdID,
					Ok:    true,
					Body: &conduitv1.CommandResult_InvokeExtension{
						InvokeExtension: &conduitv1.InvokeExtensionResponse{
							PayloadJson: string(raw),
						},
					},
				}
			}
		}
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_NOT_FOUND, fmt.Sprintf("automation %q not found", targetID))

	default:
		return errResult(cmdID, conduitv1.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, fmt.Sprintf("unknown conduit.automations.v1 method %q", req.Method))
	}
}
