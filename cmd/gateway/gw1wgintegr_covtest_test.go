package main

import (
	"context"
	"testing"
)

// Gw1WgIntegrNewIntegration verifies the constructor wires fields and returns non-nil.
func Gw1WgIntegrNewIntegration(t *testing.T) {
	w := NewWireGuardIntegration(nil, nil, nil)
	if w == nil {
		t.Fatal("NewWireGuardIntegration returned nil")
	}
	if w.peersRepo != nil || w.networkAccessRepo != nil || w.firewallService != nil {
		t.Fatalf("expected nil repos preserved, got %+v", w)
	}
}

func TestGw1WgIntegrNewIntegration(t *testing.T) { Gw1WgIntegrNewIntegration(t) }

// Gw1WgIntegrPureHelpers covers the TODO stub helpers that return fixed values
// and require no DB or exec.
func Gw1WgIntegrPureHelpers(t *testing.T) {
	w := &WireGuardIntegration{}

	if got := w.getServerPublicKey(1); got != "" {
		t.Errorf("getServerPublicKey = %q, want empty", got)
	}
	if got := w.getServerEndpoint(1); got != "" {
		t.Errorf("getServerEndpoint = %q, want empty", got)
	}
	if got := w.getDNSServer(1); got != "" {
		t.Errorf("getDNSServer = %q, want empty", got)
	}

	cases := map[int]string{0: "wg0", 5: "wg5", 42: "wg42"}
	for id, want := range cases {
		if got := w.getInterfaceName(id); got != want {
			t.Errorf("getInterfaceName(%d) = %q, want %q", id, got, want)
		}
	}
}

func TestGw1WgIntegrPureHelpers(t *testing.T) { Gw1WgIntegrPureHelpers(t) }

// Gw1WgIntegrAddPeerValidation exercises the input-validation error branches of
// AddPeerToInterface that return before any command execution.
func Gw1WgIntegrAddPeerValidation(t *testing.T) {
	w := &WireGuardIntegration{}
	ctx := context.Background()

	// Invalid interface name (contains illegal characters) -> error before exec.
	if err := w.AddPeerToInterface(ctx, "bad iface!", "pubkey", "10.0.0.2", []string{"10.0.0.2/32"}); err == nil {
		t.Error("expected error for invalid interface name")
	}

	// Empty interface name -> error.
	if err := w.AddPeerToInterface(ctx, "", "pubkey", "10.0.0.2", []string{"10.0.0.2/32"}); err == nil {
		t.Error("expected error for empty interface name")
	}

	// Valid interface but invalid VPN IP -> error before exec.
	if err := w.AddPeerToInterface(ctx, "wg0", "pubkey", "not-an-ip", []string{"10.0.0.2/32"}); err == nil {
		t.Error("expected error for invalid VPN IP")
	}

	// Valid interface and IP but invalid allowed IP/CIDR -> error before exec.
	if err := w.AddPeerToInterface(ctx, "wg0", "pubkey", "10.0.0.2", []string{"not-a-cidr/33"}); err == nil {
		t.Error("expected error for invalid allowed IP")
	}
}

func TestGw1WgIntegrAddPeerValidation(t *testing.T) { Gw1WgIntegrAddPeerValidation(t) }

// Gw1WgIntegrRemovePeerValidation exercises the interface-name validation branch
// of RemovePeerFromInterface.
func Gw1WgIntegrRemovePeerValidation(t *testing.T) {
	w := &WireGuardIntegration{}
	ctx := context.Background()

	if err := w.RemovePeerFromInterface(ctx, "bad iface!", "pubkey"); err == nil {
		t.Error("expected error for invalid interface name")
	}
	if err := w.RemovePeerFromInterface(ctx, "", "pubkey"); err == nil {
		t.Error("expected error for empty interface name")
	}
}

func TestGw1WgIntegrRemovePeerValidation(t *testing.T) { Gw1WgIntegrRemovePeerValidation(t) }

// Gw1WgIntegrGetInterfaceStatusError verifies that querying a non-existent
// interface (or a system without the wg binary) returns an error rather than
// panicking. Either the command is missing or the interface does not exist;
// both yield an error, so the assertion is deterministic.
func Gw1WgIntegrGetInterfaceStatusError(t *testing.T) {
	w := &WireGuardIntegration{}
	ctx := context.Background()

	status, err := w.GetInterfaceStatus(ctx, "gw1wgintegrnope0")
	if err == nil {
		t.Errorf("expected error for non-existent interface, got status=%v", status)
	}
	if status != nil {
		t.Errorf("expected nil status on error, got %v", status)
	}
}

func TestGw1WgIntegrGetInterfaceStatusError(t *testing.T) { Gw1WgIntegrGetInterfaceStatusError(t) }
