package drivertest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

// RunDriverComplianceSuite takes ownership of an isolated test runtime.
func RunDriverComplianceSuite(t *testing.T, drv driver.Driver, rt driver.Runtime) {
	t.Helper()
	c := drv.Capabilities()
	if c.InteractiveApproval == 0 || c.InteractiveInput == 0 || c.StreamingGranularity == 0 || c.Interrupt == 0 || c.ModelScope == 0 || c.SlashCommandScope == 0 || c.PermissionScope == 0 || c.AccountSwitchMode == 0 {
		t.Fatalf("unspecified capability: %+v", c)
	}
	_, responder := rt.(driver.InputResponder)
	if responder != (c.InteractiveInput == model.InputCapabilityNativeRPC) {
		t.Fatal("InputResponder and capability disagree")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer func() {
		for i := 0; i < 2; i++ {
			if err := rt.Stop(); err != nil {
				t.Error(err)
			}
		}
	}()
	for i := 0; i < 2; i++ {
		if err := rt.Start(ctx, func(model.Fact) {}); err != nil {
			t.Fatal(err)
		}
	}
	if c.Interrupt == model.InterruptCapabilityNone {
		var e *model.DomainError
		if err := rt.CancelTurn(ctx, "test", "test"); !errors.As(err, &e) || e.Code != model.ErrorCodeUnsupported {
			t.Fatalf("CancelTurn: %v", err)
		}
	}
	cat, err := rt.GetControlCatalog(ctx, "", t.TempDir())
	if err != nil || cat == nil || cat.AgentID == "" || cat.AgentID != drv.ID() || len(cat.SlashCommands) == 0 {
		t.Fatalf("invalid catalog: %+v, %v", cat, err)
	}
	seen := map[string]bool{}
	for _, cmd := range cat.SlashCommands {
		if strings.TrimSpace(cmd.Name) == "" || seen[cmd.Name] || cmd.ExecutionMode == 0 || cmd.Behavior == 0 || cmd.Source == 0 {
			t.Errorf("invalid slash command %+v", cmd)
		}
		seen[cmd.Name] = true
	}
}
