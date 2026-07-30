package vpn

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Hermetic tests for the wg/awg stats path. privCommand is stubbed so the full
// parser runs identically on any machine -- no root, no wireguard-tools, no
// /etc or /var writes -- which is what makes these count towards coverage in CI
// as well as locally.

// stubPrivCommand replaces privCommand for the duration of a test, returning the
// given canned stdout for `wg show` and `awg show` respectively.
func stubPrivCommand(t *testing.T, wgOut, awgOut string) {
	t.Helper()
	orig := privCommand
	t.Cleanup(func() { privCommand = orig })
	privCommand = func(name string, args ...string) *exec.Cmd {
		out := ""
		switch name {
		case "wg":
			out = wgOut
		case "awg":
			out = awgOut
		}
		if out == "" {
			// A command that succeeds with no stdout.
			return exec.Command("true")
		}
		return exec.Command("printf", "%s", out)
	}
}

func TestGetRealWireGuardStats_ParsesMergedOutput(t *testing.T) {
	wg := `interface: wgMobile1
  public key: AAA
peer: PEER1
  latest handshake: 30 seconds ago
  transfer: 1.47 MiB received, 1.34 MiB sent
peer: PEER2
  latest handshake: 2 hours ago
  transfer: 1.00 KiB received, 2.00 KiB sent
`
	awg := `interface: awgShield1
peer: PEER3
  latest handshake: 3 minutes ago
  transfer: 1.00 MiB received, 0 B sent
`
	stubPrivCommand(t, wg, awg)

	avm := &AgentVPNManager{}
	stats := avm.GetInterfaceStats()

	if len(stats) != 2 {
		t.Fatalf("expected both the wg and the awg interface, got %d: %+v", len(stats), stats)
	}

	byName := map[string]map[string]interface{}{}
	for _, s := range stats {
		byName[s["name"].(string)] = s
	}

	mob, ok := byName["wgMobile1"]
	if !ok {
		t.Fatalf("wgMobile1 missing from %+v", byName)
	}
	if mob["total_peers"].(int) != 2 {
		t.Errorf("wgMobile1 total_peers = %v, want 2", mob["total_peers"])
	}
	// Only the "30 seconds ago" peer counts as connected; "2 hours ago" does not.
	if mob["connected_peers"].(int) != 1 {
		t.Errorf("wgMobile1 connected_peers = %v, want 1", mob["connected_peers"])
	}
	if mob["bytes_received"].(int64) <= 0 || mob["bytes_sent"].(int64) <= 0 {
		t.Errorf("wgMobile1 transfer not aggregated: %+v", mob)
	}
	if mob["status"] != "active" || mob["type"] != "wireguard" {
		t.Errorf("unexpected static fields: %+v", mob)
	}

	// The AmneziaWG interface must be merged in -- wg show alone cannot see it.
	shield, ok := byName["awgShield1"]
	if !ok {
		t.Fatalf("awgShield1 missing -- awg output was not merged: %+v", byName)
	}
	// "3 minutes ago" is within the 5-minute window.
	if shield["connected_peers"].(int) != 1 || shield["total_peers"].(int) != 1 {
		t.Errorf("awgShield1 peers = %v/%v, want 1/1", shield["connected_peers"], shield["total_peers"])
	}
}

func TestGetRealWireGuardStats_NoOutputYieldsEmptySlice(t *testing.T) {
	stubPrivCommand(t, "", "")
	avm := &AgentVPNManager{}
	stats := avm.GetInterfaceStats()
	if stats == nil {
		t.Fatal("expected a non-nil empty slice, got nil")
	}
	if len(stats) != 0 {
		t.Errorf("expected no interfaces, got %+v", stats)
	}
}

func TestGetRealWireGuardStats_WgOnlyWithoutTrailingNewline(t *testing.T) {
	// No trailing newline on the wg output: the merge must insert one, otherwise
	// the awg interface line would be glued onto the last wg line and lost.
	stubPrivCommand(t, "interface: wg0\npeer: P1\n  latest handshake: now", "interface: awg0\n")
	avm := &AgentVPNManager{}
	stats := avm.GetInterfaceStats()
	if len(stats) != 2 {
		t.Fatalf("expected 2 interfaces after newline-safe merge, got %d: %+v", len(stats), stats)
	}
}

func TestGetRealWireGuardStats_PeerLinesWithoutInterfaceIgnored(t *testing.T) {
	// Peer/handshake/transfer lines before any interface header must not panic
	// and must not invent an interface.
	stubPrivCommand(t, "peer: ORPHAN\n  latest handshake: now\n  transfer: 1 B received, 1 B sent\n", "")
	avm := &AgentVPNManager{}
	if stats := avm.GetInterfaceStats(); len(stats) != 0 {
		t.Errorf("orphan peer lines produced interfaces: %+v", stats)
	}
}

func TestPrivCommandUsesSudoOnlyWhenNotRoot(t *testing.T) {
	cmd := privCommand("wg", "show")
	joined := strings.Join(cmd.Args, " ")
	if os.Geteuid() == 0 {
		if strings.HasPrefix(joined, "sudo") {
			t.Errorf("as root the command must not be wrapped in sudo: %q", joined)
		}
		if !strings.Contains(joined, "wg show") {
			t.Errorf("command lost its arguments: %q", joined)
		}
		return
	}
	if !strings.HasPrefix(joined, "sudo ") {
		t.Errorf("as non-root the command must be prefixed with sudo: %q", joined)
	}
	if !strings.Contains(joined, "wg show") {
		t.Errorf("command lost its arguments: %q", joined)
	}
}
