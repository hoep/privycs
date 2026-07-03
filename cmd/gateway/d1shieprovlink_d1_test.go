package main

import (
	"context"
	"testing"
)

func TestD1ShieProvLink_activateWireGuardExitNamespace_dbError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	exit := &ExitSelectionResult{
		ExitID:       1,
		ExitName:     "peer-1",
		ExitProtocol: "wireguard",
		AgentID:      "agent-a",
	}

	err := gw.activateWireGuardExitNamespace(context.Background(), exit)
	if err == nil {
		t.Fatalf("expected error from GetPeerInterfaceID DB failure")
	}
}

func TestD1ShieProvLink_createShieldProviderLinkRecord_dbError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	config := ShieldInterfaceConfig{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ShieldInterfaceName: "shield0",
		ShieldAgentID:       "agent-shield",
		ShieldClientSubnet:  "10.100.113.0/24",
		ProviderInterfaceID: 2,
		ProviderVPNType:     "wireguard",
		RoutingPolicy:       "lowest_latency",
	}
	exit := &ExitSelectionResult{
		ExitID:       5,
		ExitName:     "provider-peer",
		ExitProtocol: "wireguard",
		Namespace:    "ns-5",
		VethHost:     "v0-5",
		VethNs:       "v1-5",
		VethHostIP:   "10.200.0.1/30",
		VethNsIP:     "10.200.0.2/30",
		TunnelDevice: "wg0",
		AgentID:      "agent-provider",
	}

	linkID, err := gw.createShieldProviderLinkRecord(context.Background(), config, exit)
	if err == nil {
		t.Fatalf("expected error from link INSERT DB failure, got linkID=%d", linkID)
	}
	if linkID != 0 {
		t.Fatalf("expected zero linkID on error, got %d", linkID)
	}
}

func TestD1ShieProvLink_activateShieldProviderLinkInternal_dbError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	err := gw.activateShieldProviderLinkInternal(context.Background(), 42)
	if err == nil {
		t.Fatalf("expected error from link-details SELECT DB failure")
	}
}

func TestD1ShieProvLink_updateShieldLinkStatus_noPanic(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	// The UPDATE errors against the unmatched mock and is swallowed
	// internally; this just verifies no panic occurs.
	gw.updateShieldLinkStatus(context.Background(), 42, "error", "boom")
}
