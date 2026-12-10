package core

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
)

func (g *Gateway) handleListAutomations(ctx context.Context, cmdID string, req *conduitv2.ListAutomationsRequest) *conduitv2.CommandResult {
	agentFilter := ""
	if req != nil {
		agentFilter = strings.ToLower(strings.TrimSpace(req.AgentIdFilter))
		if agentFilter == "all" {
			agentFilter = ""
		}
	}

	g.adaptersMu.RLock()
	adps := make(map[string]adapter.AgentAdapter, len(g.adapters))
	for k, v := range g.adapters {
		adps[k] = v
	}
	g.adaptersMu.RUnlock()

	var all []*conduitv2.AutomationJob
	for id, a := range adps {
		if agentFilter != "" && strings.ToLower(id) != agentFilter {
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
		all = append(all, items...)
	}

	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Protected != all[j].Protected {
			return !all[i].Protected
		}
		if all[i].Kind != all[j].Kind {
			return all[i].Kind == conduitv2.AutomationKind_AUTOMATION_KIND_SCHEDULE
		}
		return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
	})

	return &conduitv2.CommandResult{
		CmdId: cmdID,
		Ok:    true,
		Body: &conduitv2.CommandResult_ListAutomations{
			ListAutomations: &conduitv2.ListAutomationsResponse{
				Jobs: all,
			},
		},
	}
}

func (g *Gateway) handleTriggerAutomation(ctx context.Context, cmd *conduitv2.Command, req *conduitv2.TriggerAutomationRequest) *conduitv2.CommandResult {
	cmdID := cmd.CmdId
	if req == nil || strings.TrimSpace(req.AutomationId) == "" {
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INVALID_ARGUMENT, "missing automation_id")
	}
	targetID := strings.TrimSpace(req.AutomationId)
	targetAgent := strings.TrimSpace(req.AgentId)

	return g.withIdempotency(cmd, "", "trigger_automation", func() *conduitv2.CommandResult {
		g.adaptersMu.RLock()
		adps := make(map[string]adapter.AgentAdapter, len(g.adapters))
		for k, v := range g.adapters {
			adps[k] = v
		}
		g.adaptersMu.RUnlock()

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
				if it.Id != targetID {
					continue
				}
				if it.Protected {
					return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, "protected automation cannot be triggered or modified from mobile")
				}
				if it.Kind != conduitv2.AutomationKind_AUTOMATION_KIND_SCHEDULE || !it.CanRunNow {
					return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN, "only schedule automations with run_now capability can be triggered manually")
				}
				sid, err := prov.RunAutomationNow(ctx, it.Id)
				if err != nil {
					return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_INTERNAL, err.Error())
				}
				it.LastRunSessionId = sid
				g.hostHub.PublishAutomationUpdated(it)
				return &conduitv2.CommandResult{
					CmdId: cmdID,
					Ok:    true,
					Body: &conduitv2.CommandResult_TriggerAutomation{
						TriggerAutomation: &conduitv2.TriggerAutomationResponse{
							AutomationId: it.Id,
							SessionId:    sid,
						},
					},
				}
			}
		}
		return errResult(cmdID, conduitv2.ErrorCode_ERROR_CODE_NOT_FOUND, fmt.Sprintf("automation %q not found", targetID))
	})
}
