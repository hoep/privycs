package main

// Coverage for cmd/gateway/overlay_namespace_manager.go PURE(-ish)
// functions: sendAgentCommand, GetNamespaceStatusViaAgent, resolveEndpointToIP.
//
// sendAgentCommand and GetNamespaceStatusViaAgent are exercised via their
// "gateway not initialized" fast-fail branch (no WebSocket / goroutine
// involved). resolveEndpointToIP is a pure string helper tested directly
// on its no-network branches (no port / already-an-IP) to avoid any real
// DNS resolution in the test.

import (
	"context"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// sendAgentCommand
// ---------------------------------------------------------------------------

func TestP3OverNameManaSendAgentCommand_NilGateway(t *testing.T) {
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

// ---------------------------------------------------------------------------
// GetNamespaceStatusViaAgent
// ---------------------------------------------------------------------------

func TestP3OverNameManaGetNamespaceStatusViaAgent_NilGateway(t *testing.T) {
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

// ---------------------------------------------------------------------------
// resolveEndpointToIP
// ---------------------------------------------------------------------------

func TestP3OverNameManaResolveEndpointToIP_NoPort(t *testing.T) {
	got := resolveEndpointToIP("hostwithoutport")
	if got != "hostwithoutport" {
		t.Errorf("resolveEndpointToIP(no port) = %q, want unchanged", got)
	}
}

func TestP3OverNameManaResolveEndpointToIP_AlreadyIPv4(t *testing.T) {
	got := resolveEndpointToIP("203.0.113.5:51820")
	if got != "203.0.113.5:51820" {
		t.Errorf("resolveEndpointToIP(IPv4:port) = %q, want unchanged", got)
	}
}

func TestP3OverNameManaResolveEndpointToIP_LoopbackWithPort(t *testing.T) {
	got := resolveEndpointToIP("127.0.0.1:53")
	if got != "127.0.0.1:53" {
		t.Errorf("resolveEndpointToIP(loopback:port) = %q, want unchanged", got)
	}
}
