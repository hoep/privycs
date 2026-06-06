package main

// Coverage tests for wireguard_integration.go (Phase F-155).
//
// Covers NewWireGuardIntegration (constructor). The pure .conf-string
// builder (formatClientConfig) moved to internal/gateway/services as
// BuildWireGuardClientConfig; its contract-pin tests moved with it to
// wireguard_client_config_service_test.go.

import (
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// NewWireGuardIntegration
// ============================================================================

func TestNewWireGuardIntegration_WiresDependencies(t *testing.T) {
	t.Parallel()
	pr := &repository.VPNPeersRepository{}
	nar := &NetworkAccessRepository{}
	fs := &FirewallService{}

	wgi := NewWireGuardIntegration(pr, nar, fs)
	if wgi == nil {
		t.Fatal("integration must not be nil")
	}
	if wgi.peersRepo != pr {
		t.Error("peersRepo dependency lost")
	}
	if wgi.networkAccessRepo != nar {
		t.Error("networkAccessRepo dependency lost")
	}
	if wgi.firewallService != fs {
		t.Error("firewallService dependency lost")
	}
}
