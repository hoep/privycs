package main

// Coverage for cmd/gateway/overlay_namespace_manager.go (Phase P4 batch).
// Prefix: P4OverNameMana
//
// sendAgentCommand and GetNamespaceStatusViaAgent are exercised on two
// conn/websocket-free branches: "gateway not initialized" (nil gateway) and
// "agent not connected" (a real Gateway with an empty agents map, so
// SendCommandAndWait's GetAgentByID lookup fails deterministically before
// any WebSocket I/O). resolveEndpointToIP is a pure string helper tested on
// its no-network branches (no port / already-an-IP) to avoid any real DNS
// resolution in the test.

import (
	"context"
	"strings"
	"sync"
	"testing"
)

func p4OverNameManaGateway() *Gateway {
	return &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
}

// ---------------------------------------------------------------------------
// sendAgentCommand
// ---------------------------------------------------------------------------

func TestP4OverNameManaSendAgentCommand_NilGateway(t *testing.T) {
	m := &OverlayNamespaceManager{gateway: nil}

	result, err := m.sendAgentCommand(context.Background(), "agent-1", "overlay_namespace_create", map[string]interface{}{"peer_name": "p1"})
	if err == nil {
		t.Fatal("expected error when gateway is nil, got nil")
	}
	if !strings.Contains(err.Error(), "gateway not initialized") {
		t.Errorf("unexpected error: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
}

func TestP4OverNameManaSendAgentCommand_AgentNotConnected(t *testing.T) {
	m := &OverlayNamespaceManager{gateway: p4OverNameManaGateway()}

	result, err := m.sendAgentCommand(context.Background(), "agent-missing", "overlay_namespace_status", map[string]interface{}{"peer_name": "p1"})
	if err == nil {
		t.Fatal("expected error when agent is not connected, got nil")
	}
	if !strings.Contains(err.Error(), "overlay_namespace_status") {
		t.Errorf("error must name the failed command, got: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
}

// ---------------------------------------------------------------------------
// GetNamespaceStatusViaAgent
// ---------------------------------------------------------------------------

func TestP4OverNameManaGetNamespaceStatusViaAgent_NilGateway(t *testing.T) {
	m := &OverlayNamespaceManager{gateway: nil}

	status, err := m.GetNamespaceStatusViaAgent(context.Background(), "agent-1", "peer-1")
	if err == nil {
		t.Fatal("expected error when gateway is nil, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get namespace status for peer peer-1") {
		t.Errorf("unexpected error: %v", err)
	}
	if status != nil {
		t.Errorf("expected nil status, got %v", status)
	}
}

func TestP4OverNameManaGetNamespaceStatusViaAgent_AgentNotConnected(t *testing.T) {
	m := &OverlayNamespaceManager{gateway: p4OverNameManaGateway()}

	status, err := m.GetNamespaceStatusViaAgent(context.Background(), "agent-missing", "peer-2")
	if err == nil {
		t.Fatal("expected error when agent is not connected, got nil")
	}
	if status != nil {
		t.Errorf("expected nil status, got %v", status)
	}
}

// ---------------------------------------------------------------------------
// resolveEndpointToIP
// ---------------------------------------------------------------------------

func TestP4OverNameManaResolveEndpointToIP_NoPort(t *testing.T) {
	got := resolveEndpointToIP("hostwithoutport")
	if got != "hostwithoutport" {
		t.Errorf("resolveEndpointToIP(no port) = %q, want unchanged", got)
	}
}

func TestP4OverNameManaResolveEndpointToIP_AlreadyIPv4(t *testing.T) {
	got := resolveEndpointToIP("203.0.113.5:51820")
	if got != "203.0.113.5:51820" {
		t.Errorf("resolveEndpointToIP(IPv4:port) = %q, want unchanged", got)
	}
}

func TestP4OverNameManaResolveEndpointToIP_LoopbackWithPort(t *testing.T) {
	got := resolveEndpointToIP("127.0.0.1:53")
	if got != "127.0.0.1:53" {
		t.Errorf("resolveEndpointToIP(loopback:port) = %q, want unchanged", got)
	}
}
