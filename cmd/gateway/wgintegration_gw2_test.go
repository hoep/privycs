package main

// Coverage tests for wireguard_integration.go targeting the execCommandContext
// seam (wg set / wg genkey / wg pubkey / wg show), covering the interface
// up/down (peer add/remove) and key-generation/status success+failure
// branches that existing wireguard_integration_*_test.go files exercise only
// via validation-error early returns (no real exec is ever mocked there).
//
// execCommand / execCommandContext are process-global (exec_helper.go), so
// NONE of these tests call t.Parallel(); every swap is restored via
// t.Cleanup so the global state never leaks across tests.

import (
	"context"
	"os/exec"
	"testing"
)

// gw2SwapExecCommandContext installs handler as the package-level
// execCommandContext var and restores the original on test cleanup.
func gw2SwapExecCommandContext(t *testing.T, handler func(ctx context.Context, name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, arg ...string) *exec.Cmd {
		return handler(ctx, name, arg)
	}
}

// gw2OKCtx / gw2FailCtx are constant execCommandContext handlers that always
// succeed / fail regardless of arguments.
func gw2OKCtx(context.Context, string, []string) *exec.Cmd   { return exec.Command("true") }
func gw2FailCtx(context.Context, string, []string) *exec.Cmd { return exec.Command("false") }

// TestGw2WgAddPeerToInterface_ExecSuccess covers the happy path of
// AddPeerToInterface: all validation passes and the mocked "wg set ..."
// command succeeds.
func TestGw2WgAddPeerToInterface_ExecSuccess(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2OKCtx)

	w := &WireGuardIntegration{}
	err := w.AddPeerToInterface(context.Background(), "wg0", "somepubkey", "10.0.0.2", []string{"10.0.0.2/32"})
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
}

// TestGw2WgAddPeerToInterface_ExecFailure covers the exec-failure branch of
// AddPeerToInterface: validation passes but the "wg set ..." command fails.
func TestGw2WgAddPeerToInterface_ExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2FailCtx)

	w := &WireGuardIntegration{}
	err := w.AddPeerToInterface(context.Background(), "wg0", "somepubkey", "10.0.0.2", []string{"10.0.0.2/32"})
	if err == nil {
		t.Fatal("expected error from failed wg set command")
	}
}

// TestGw2WgAddPeerToInterface_EmptyAllowedIPsDerivesFromVPNIP covers the
// branch where allowedIPs is empty and the /32 fallback is derived from
// vpnIP before the exec call.
func TestGw2WgAddPeerToInterface_EmptyAllowedIPsDerivesFromVPNIP(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2OKCtx)

	w := &WireGuardIntegration{}
	err := w.AddPeerToInterface(context.Background(), "wg0", "somepubkey", "10.0.0.2", nil)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
}

// TestGw2WgRemovePeerFromInterface_ExecSuccess covers the happy path of
// RemovePeerFromInterface.
func TestGw2WgRemovePeerFromInterface_ExecSuccess(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2OKCtx)

	w := &WireGuardIntegration{}
	err := w.RemovePeerFromInterface(context.Background(), "wg0", "somepubkey")
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
}

// TestGw2WgRemovePeerFromInterface_ExecFailure covers the exec-failure branch
// of RemovePeerFromInterface.
func TestGw2WgRemovePeerFromInterface_ExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2FailCtx)

	w := &WireGuardIntegration{}
	err := w.RemovePeerFromInterface(context.Background(), "wg0", "somepubkey")
	if err == nil {
		t.Fatal("expected error from failed wg set remove command")
	}
}

// TestGw2WgGenerateKeyPair_Success covers the happy path of GenerateKeyPair:
// both the "wg genkey" and "wg pubkey" commands succeed and produce trimmed
// output.
func TestGw2WgGenerateKeyPair_Success(t *testing.T) {
	gw2SwapExecCommandContext(t, func(ctx context.Context, name string, args []string) *exec.Cmd {
		if len(args) > 0 && args[0] == "pubkey" {
			return exec.Command("printf", "%s", "generated-public-key\n")
		}
		return exec.Command("printf", "%s", "generated-private-key\n")
	})

	w := &WireGuardIntegration{}
	priv, pub, err := w.GenerateKeyPair(context.Background())
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if priv != "generated-private-key" {
		t.Errorf("private key = %q, want trimmed %q", priv, "generated-private-key")
	}
	if pub != "generated-public-key" {
		t.Errorf("public key = %q, want trimmed %q", pub, "generated-public-key")
	}
}

// TestGw2WgGenerateKeyPair_PrivateKeyExecFailure covers the branch where the
// "wg genkey" command itself fails, returning before the pubkey step runs.
func TestGw2WgGenerateKeyPair_PrivateKeyExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2FailCtx)

	w := &WireGuardIntegration{}
	priv, pub, err := w.GenerateKeyPair(context.Background())
	if err == nil {
		t.Fatal("expected error from failed wg genkey command")
	}
	if priv != "" || pub != "" {
		t.Errorf("expected empty keys on error, got priv=%q pub=%q", priv, pub)
	}
}

// TestGw2WgGenerateKeyPair_PublicKeyExecFailure covers the branch where
// "wg genkey" succeeds but the subsequent "wg pubkey" command fails.
func TestGw2WgGenerateKeyPair_PublicKeyExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, func(ctx context.Context, name string, args []string) *exec.Cmd {
		if len(args) > 0 && args[0] == "pubkey" {
			return exec.Command("false")
		}
		return exec.Command("printf", "%s", "generated-private-key\n")
	})

	w := &WireGuardIntegration{}
	priv, pub, err := w.GenerateKeyPair(context.Background())
	if err == nil {
		t.Fatal("expected error from failed wg pubkey command")
	}
	if priv != "" || pub != "" {
		t.Errorf("expected empty keys on error, got priv=%q pub=%q", priv, pub)
	}
}

// TestGw2WgGetInterfaceStatus_Success covers the happy path of
// GetInterfaceStatus, parsing a mocked "wg show <iface> dump" output line
// into a peer entry.
func TestGw2WgGetInterfaceStatus_Success(t *testing.T) {
	dump := "private-key-placeholder\n" +
		"peerpubkey1\tpresharedkey1\t1.2.3.4:51820\t10.0.0.2/32\t1717000000\t100\t200\t25\n"
	gw2SwapExecCommandContext(t, func(ctx context.Context, name string, args []string) *exec.Cmd {
		return exec.Command("printf", "%s", dump)
	})

	w := &WireGuardIntegration{}
	status, err := w.GetInterfaceStatus(context.Background(), "wg0")
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if status["interface"] != "wg0" {
		t.Errorf("interface = %v, want wg0", status["interface"])
	}
	peers, ok := status["peers"].([]map[string]string)
	if !ok || len(peers) != 1 {
		t.Fatalf("expected 1 parsed peer, got %v", status["peers"])
	}
	if peers[0]["public_key"] != "peerpubkey1" {
		t.Errorf("public_key = %q, want peerpubkey1", peers[0]["public_key"])
	}
}

// TestGw2WgGetInterfaceStatus_ExecFailure covers the exec-failure branch of
// GetInterfaceStatus.
func TestGw2WgGetInterfaceStatus_ExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2FailCtx)

	w := &WireGuardIntegration{}
	status, err := w.GetInterfaceStatus(context.Background(), "wg0")
	if err == nil {
		t.Fatal("expected error from failed wg show dump command")
	}
	if status != nil {
		t.Errorf("expected nil status on error, got %v", status)
	}
}

// TestGw2WgGetCurrentWireGuardPeers_Success covers the happy path of
// getCurrentWireGuardPeers, parsing a mocked "wg show <iface> peers" output
// into a set of public keys.
func TestGw2WgGetCurrentWireGuardPeers_Success(t *testing.T) {
	gw2SwapExecCommandContext(t, func(ctx context.Context, name string, args []string) *exec.Cmd {
		return exec.Command("printf", "%s", "peerkeyA\npeerkeyB\n")
	})

	w := &WireGuardIntegration{}
	peers, err := w.getCurrentWireGuardPeers(context.Background(), "wg0")
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if !peers["peerkeyA"] || !peers["peerkeyB"] {
		t.Errorf("expected both peer keys present, got %v", peers)
	}
	if len(peers) != 2 {
		t.Errorf("expected exactly 2 peers, got %d", len(peers))
	}
}

// TestGw2WgGetCurrentWireGuardPeers_ExecFailure covers the exec-failure
// branch of getCurrentWireGuardPeers.
func TestGw2WgGetCurrentWireGuardPeers_ExecFailure(t *testing.T) {
	gw2SwapExecCommandContext(t, gw2FailCtx)

	w := &WireGuardIntegration{}
	peers, err := w.getCurrentWireGuardPeers(context.Background(), "wg0")
	if err == nil {
		t.Fatal("expected error from failed wg show peers command")
	}
	if peers != nil {
		t.Errorf("expected nil peers on error, got %v", peers)
	}
}
