package main

import (
	"testing"
)

// These tests exercise the pure/validation branches of
// cmd/agent/ipsec_overlay_commands.go. The command functions shell out to the
// real system (ip netns, swanctl, iptables) once validation passes, so only the
// early-return validation branches and genuinely pure helpers are covered here.
// All top-level identifiers are prefixed with UcAgIpsecCmd for collision-free
// merge.

// UcAgIpsecCmdNewAgent builds a zero-value WebSocketAgent. The validation
// branches under test never dereference agent state, so this is safe.
func UcAgIpsecCmdNewAgent() *WebSocketAgent {
	return &WebSocketAgent{}
}

func TestUcAgIpsecCmdCreateValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	// Missing exit_name.
	res := w.ipsecOverlayCreateCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}

	// exit_name present but exit_id defaults to 0.
	res = w.ipsecOverlayCreateCommand(map[string]interface{}{"exit_name": "alpha"})
	if res.Success || res.Error != "exit_id required" {
		t.Fatalf("missing exit_id: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdSetupRoutingValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlaySetupRoutingCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}

	res = w.ipsecOverlaySetupRoutingCommand(map[string]interface{}{"exit_name": "beta"})
	if res.Success || res.Error != "exit_id required" {
		t.Fatalf("missing exit_id: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdStartValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayStartCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdStopValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayStopCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdDeleteValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayDeleteCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}

	res = w.ipsecOverlayDeleteCommand(map[string]interface{}{"exit_name": "gamma"})
	if res.Success || res.Error != "exit_id required" {
		t.Fatalf("missing exit_id: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdStatusValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayStatusCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdActivateValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	// Missing exit_name.
	res := w.ipsecOverlayActivateCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}

	// Missing exit_id.
	res = w.ipsecOverlayActivateCommand(map[string]interface{}{"exit_name": "delta"})
	if res.Success || res.Error != "exit_id required" {
		t.Fatalf("missing exit_id: got success=%v err=%q", res.Success, res.Error)
	}

	// Missing server_hostname (exit_id supplied as float64, mimicking JSON).
	res = w.ipsecOverlayActivateCommand(map[string]interface{}{
		"exit_name": "delta",
		"exit_id":   float64(7),
	})
	if res.Success || res.Error != "server_hostname required" {
		t.Fatalf("missing server_hostname: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdDeactivateValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayDeactivateCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdHealthCheckValidation(t *testing.T) {
	w := UcAgIpsecCmdNewAgent()

	res := w.ipsecOverlayHealthCheckCommand(map[string]interface{}{})
	if res.Success || res.Error != "exit_name required" {
		t.Fatalf("missing exit_name: got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUcAgIpsecCmdBuildOverlayExitConfigWithPSK(t *testing.T) {
	name := "overlay-alpha"
	cfg := BuildOverlayExitConfig(name, "vpn.example.com", 4500, "client@example.com", "server@example.com", "psk", "s3cr3t")

	if cfg == nil {
		t.Fatal("BuildOverlayExitConfig returned nil")
	}

	conn, ok := cfg.Connections[name]
	if !ok || conn == nil {
		t.Fatalf("connection %q missing from config", name)
	}
	if conn.Version != 2 {
		t.Errorf("Version = %d, want 2", conn.Version)
	}
	if len(conn.RemoteAddrs) != 1 || conn.RemoteAddrs[0] != "vpn.example.com" {
		t.Errorf("RemoteAddrs = %v, want [vpn.example.com]", conn.RemoteAddrs)
	}
	if conn.RemotePort != 4500 {
		t.Errorf("RemotePort = %d, want 4500", conn.RemotePort)
	}
	if conn.Local == nil || conn.Local.Auth != "psk" || conn.Local.ID != "client@example.com" {
		t.Errorf("Local auth = %+v, want psk/client@example.com", conn.Local)
	}
	if conn.Remote == nil || conn.Remote.Auth != "psk" || conn.Remote.ID != "server@example.com" {
		t.Errorf("Remote auth = %+v, want psk/server@example.com", conn.Remote)
	}
	if _, ok := conn.Children[name+"-child"]; !ok {
		t.Errorf("child %q-child missing", name)
	}

	if len(cfg.Secrets) != 1 {
		t.Fatalf("Secrets len = %d, want 1", len(cfg.Secrets))
	}
	sec := cfg.Secrets[0]
	if sec.Type != "ike" || sec.Secret != "s3cr3t" || sec.ID != "client@example.com" {
		t.Errorf("secret = %+v, want ike/s3cr3t/client@example.com", sec)
	}
}

func TestUcAgIpsecCmdBuildOverlayExitConfigNoPSK(t *testing.T) {
	// Empty PSK: no secret should be emitted even for psk auth.
	cfg := BuildOverlayExitConfig("overlay-beta", "10.0.0.1", 500, "a", "b", "psk", "")
	if len(cfg.Secrets) != 0 {
		t.Errorf("Secrets len = %d, want 0 for empty psk", len(cfg.Secrets))
	}

	// Non-psk auth with a supplied secret: still no PSK secret.
	cfg = BuildOverlayExitConfig("overlay-gamma", "10.0.0.2", 500, "a", "b", "pubkey", "ignored")
	if len(cfg.Secrets) != 0 {
		t.Errorf("Secrets len = %d, want 0 for pubkey auth", len(cfg.Secrets))
	}
}

func TestUcAgIpsecCmdCalculateVethIPs(t *testing.T) {
	m := NewIPSecNamespaceManager()

	cases := []struct {
		exitID   int
		wantHost string
		wantNS   string
		wantSub  string
	}{
		{0, "10.202.0.1", "10.202.0.2", "10.202.0.0/30"},
		{1, "10.202.0.5", "10.202.0.6", "10.202.0.4/30"},
		{64, "10.202.1.1", "10.202.1.2", "10.202.1.0/30"},
	}

	for _, c := range cases {
		host, ns, sub := m.calculateVethIPs(c.exitID)
		if host != c.wantHost || ns != c.wantNS || sub != c.wantSub {
			t.Errorf("calculateVethIPs(%d) = (%q,%q,%q), want (%q,%q,%q)",
				c.exitID, host, ns, sub, c.wantHost, c.wantNS, c.wantSub)
		}
	}
}
