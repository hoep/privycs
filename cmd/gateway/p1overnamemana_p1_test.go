package main

// Coverage for cmd/gateway/overlay_namespace_manager.go
// Prefix: P1OverNameMana

import (
	"context"
	"strings"
	"testing"
)

// P1OverNameManaFreshManager returns an OverlayNamespaceManager with a nil
// gateway -- enough to exercise the "gateway not initialized" short-circuit
// path shared by every Via-agent helper without touching any real WebSocket
// or DB state.
func P1OverNameManaFreshManager() *OverlayNamespaceManager {
	return &OverlayNamespaceManager{}
}

func TestP1OverNameManaSendAgentCommandNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	result, err := m.sendAgentCommand(context.Background(), "agent-1", "some_command", nil)
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
	if !strings.Contains(err.Error(), "gateway not initialized") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaCreateNamespaceViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	err := m.CreateNamespaceViaAgent(context.Background(), "agent-1", "peer-a", 42)
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if !strings.Contains(err.Error(), "failed to create namespace for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaSetupRoutingViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	err := m.SetupRoutingViaAgent(context.Background(), "agent-1", "peer-a", 42, 3, "10.90.0.0/30", "1.2.3.4:51820")
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if !strings.Contains(err.Error(), "failed to setup routing for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaSetupRoutingViaAgentNilGatewayNoVethSubnet(t *testing.T) {
	m := P1OverNameManaFreshManager()
	// Empty vethSubnetCIDR takes the "no veth_subnet arg" branch inside the
	// function; still short-circuits on the nil gateway before any network call.
	err := m.SetupRoutingViaAgent(context.Background(), "agent-1", "peer-a", 42, 3, "", "1.2.3.4:51820")
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
}

func TestP1OverNameManaStartWireGuardViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	err := m.StartWireGuardViaAgent(context.Background(), "agent-1", "peer-a", 42, "[Interface]\n")
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if !strings.Contains(err.Error(), "failed to start WireGuard for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaStopWireGuardViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	err := m.StopWireGuardViaAgent(context.Background(), "agent-1", "peer-a")
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if !strings.Contains(err.Error(), "failed to stop WireGuard for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaDeleteNamespaceViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	err := m.DeleteNamespaceViaAgent(context.Background(), "agent-1", "peer-a", 42)
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if !strings.Contains(err.Error(), "failed to delete namespace for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaGetNamespaceStatusViaAgentNilGateway(t *testing.T) {
	m := P1OverNameManaFreshManager()
	status, err := m.GetNamespaceStatusViaAgent(context.Background(), "agent-1", "peer-a")
	if err == nil {
		t.Fatal("expected error when gateway is nil")
	}
	if status != nil {
		t.Errorf("expected nil status, got %v", status)
	}
	if !strings.Contains(err.Error(), "failed to get namespace status for peer peer-a") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestP1OverNameManaResolveEndpointToIPNoPort(t *testing.T) {
	// No colon at all -- function returns the endpoint unchanged, logging a
	// warning, without ever touching the network.
	got := resolveEndpointToIP("no-port-here")
	if got != "no-port-here" {
		t.Errorf("expected unchanged endpoint, got %q", got)
	}
}

func TestP1OverNameManaResolveEndpointToIPAlreadyIP(t *testing.T) {
	// Host portion already parses as an IP -- short-circuits before any DNS
	// lookup and returns the endpoint unchanged.
	got := resolveEndpointToIP("127.0.0.1:51820")
	if got != "127.0.0.1:51820" {
		t.Errorf("expected unchanged endpoint, got %q", got)
	}
}
