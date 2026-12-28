package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

type oneProvider struct {
	repositories.OpenVPNOverlayProviderRepository
}

func (oneProvider) GetByID(context.Context, int) (*entities.OpenVPNOverlayProvider, error) {
	return &entities.OpenVPNOverlayProvider{AgentID: ovrsAgentID}, nil
}

// An inactive exit has files with login data on its site as well.
func TestRemoveOpenVPNExitFromSite_InactiveExitToo(t *testing.T) {
	for _, active := range []bool{true, false} {
		gw := ovrsGateway()
		received := ovrsConnectAgent(t, gw)
		exit := &entities.OpenVPNOverlayExit{ID: 5, ExitName: "EXIT-5", IsActive: active}
		if err := gw.removeOpenVPNExitFromSite(context.Background(), oneProvider{}, exit); err != nil {
			t.Fatalf("active=%v: %v", active, err)
		}
		data, _ := (<-received)["data"].(map[string]interface{})
		args, _ := data["args"].(map[string]interface{})
		if data["command"] != "ovpn_overlay_deactivate" || args["exit_name"] != "EXIT-5" || args["remove_autostart"] != true {
			t.Errorf("active=%v: sent %v", active, data)
		}
	}
}

func TestRemoveOpenVPNExitFromSite_Failures(t *testing.T) {
	ctx := context.Background()
	offline := ovrsGateway()
	if err := offline.removeOpenVPNExitFromSite(ctx, oneProvider{}, &entities.OpenVPNOverlayExit{IsActive: true}); !errors.Is(err, ErrAgentNotFound) {
		t.Errorf("active exit, site offline: %v", err)
	}
	// a site that never comes back must not keep its exits for ever
	if err := offline.removeOpenVPNExitFromSite(ctx, oneProvider{}, &entities.OpenVPNOverlayExit{}); err != nil {
		t.Errorf("inactive exit, site offline: %v", err)
	}

	gw := ovrsGateway()
	ovrsConnectAgent(t, gw, map[string]interface{}{"success": false, "error": "disk is full"})
	if err := gw.removeOpenVPNExitFromSite(ctx, oneProvider{}, &entities.OpenVPNOverlayExit{}); err == nil || !strings.Contains(err.Error(), "disk is full") {
		t.Errorf("site reports an error: %v", err)
	}
}
