package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// ----------------------------------------------------------------------------
// autoconnect.go: loadAutoConnectConfig
// ----------------------------------------------------------------------------
//
// Each sub-test below relocates PRIVYCS_CONNECT_STATE_DIR to its own fresh
// temp directory (restored via t.Cleanup) so the three branches of
// loadAutoConnectConfig -- file present/valid, file absent, file present but
// containing invalid JSON -- can be exercised deterministically without
// depending on, or disturbing, any state left behind by other tests or by
// a real installation on this host.

func cn2WithFreshStateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	orig, hadOrig := os.LookupEnv("PRIVYCS_CONNECT_STATE_DIR")
	if err := os.Setenv("PRIVYCS_CONNECT_STATE_DIR", dir); err != nil {
		t.Fatalf("failed to set PRIVYCS_CONNECT_STATE_DIR: %v", err)
	}
	t.Cleanup(func() {
		if hadOrig {
			_ = os.Setenv("PRIVYCS_CONNECT_STATE_DIR", orig)
		} else {
			_ = os.Unsetenv("PRIVYCS_CONNECT_STATE_DIR")
		}
	})
	return dir
}

func TestCN2LoadAutoConnectConfig_Present(t *testing.T) {
	cn2WithFreshStateDir(t)

	cfg := &AutoConnectConfig{
		Enabled:          true,
		OnAppStart:       true,
		OnUntrustedWiFi:  true,
		OnCellular:       false,
		OnEthernet:       true,
		TrustedSSIDs:     []string{"office-wifi", "home-wifi"},
		ReconnectOnDrop:  true,
		ReconnectDelayMS: 2500,
	}
	saveAutoConnectConfig(cfg)

	loaded := loadAutoConnectConfig()
	if loaded == nil {
		t.Fatal("expected non-nil config when autoconnect.json is present and valid")
	}
	if loaded.Enabled != cfg.Enabled {
		t.Errorf("Enabled mismatch: got %v want %v", loaded.Enabled, cfg.Enabled)
	}
	if loaded.ReconnectDelayMS != cfg.ReconnectDelayMS {
		t.Errorf("ReconnectDelayMS mismatch: got %d want %d", loaded.ReconnectDelayMS, cfg.ReconnectDelayMS)
	}
	if len(loaded.TrustedSSIDs) != 2 || loaded.TrustedSSIDs[0] != "office-wifi" {
		t.Errorf("TrustedSSIDs did not round-trip: got %+v", loaded.TrustedSSIDs)
	}
}

func TestCN2LoadAutoConnectConfig_Absent(t *testing.T) {
	cn2WithFreshStateDir(t)
	// Fresh temp dir: no autoconnect.json has been written into it.

	cfg := loadAutoConnectConfig()
	if cfg != nil {
		t.Errorf("expected nil config when autoconnect.json does not exist, got %+v", cfg)
	}
}

func TestCN2LoadAutoConnectConfig_BadJSON(t *testing.T) {
	dir := cn2WithFreshStateDir(t)

	path := filepath.Join(dir, "autoconnect.json")
	if err := os.WriteFile(path, []byte("{not valid json"), 0600); err != nil {
		t.Fatalf("failed to write malformed autoconnect.json: %v", err)
	}

	// loadAutoConnectConfig ignores the json.Unmarshal error (data was
	// readable), so it still returns a non-nil, zero-valued config rather
	// than nil.
	cfg := loadAutoConnectConfig()
	if cfg == nil {
		t.Fatal("expected non-nil zero-value config when autoconnect.json contains invalid JSON")
	}
	if cfg.Enabled || cfg.ReconnectOnDrop || len(cfg.TrustedSSIDs) != 0 {
		t.Errorf("expected zero-value config on unmarshal failure, got %+v", cfg)
	}
}

// ----------------------------------------------------------------------------
// autoconnect.go: checkAndReconnect early-return branches
// ----------------------------------------------------------------------------

// TestCN2CheckAndReconnect_NoState hermetically exercises the LoadState-error
// early return: a fresh state dir has no connect.json, so LoadState fails and
// checkAndReconnect must return immediately without invoking onConnect.
func TestCN2CheckAndReconnect_NoState(t *testing.T) {
	cn2WithFreshStateDir(t)

	m := NewAutoConnectManager(NewLogger(false))
	called := false
	m.onConnect = func() { called = true }

	cfg := &AutoConnectConfig{ReconnectOnDrop: true, ReconnectDelayMS: 1}
	m.checkAndReconnect(cfg, time.Millisecond)

	if called {
		t.Error("expected onConnect not to be called when LoadState fails (no state file)")
	}
}

// TestCN2CheckAndReconnect_VPNStillUp exercises the other early-return shape:
// state exists and WireGuardStatus reports the interface as up, so
// checkAndReconnect must return without sleeping or invoking onConnect.
// execCommand is swapped so WireGuardStatus's "wg show <iface>" reports a
// fake "public key:" line, which is exactly what makes isUp true.
func TestCN2CheckAndReconnect_VPNStillUp(t *testing.T) {
	cn2WithFreshStateDir(t)

	if err := SaveState(&ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "agent-cn2",
		InterfName: "privycs0",
	}); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("echo", "public key: deadbeef")
	}

	m := NewAutoConnectManager(NewLogger(false))
	called := false
	m.onConnect = func() { called = true }

	cfg := &AutoConnectConfig{ReconnectOnDrop: true, ReconnectDelayMS: 1}
	m.checkAndReconnect(cfg, time.Millisecond)

	if called {
		t.Error("expected onConnect not to be called when WireGuardStatus reports the interface as up")
	}
}

// ----------------------------------------------------------------------------
// daemon_cmd.go: connectToDaemon error branch
// ----------------------------------------------------------------------------

// TestCN2ConnectToDaemon_NoDaemonRunning exercises connectToDaemon's real
// net.Dial call against the fixed unix socket path. On a host where no
// privycs-connect daemon is listening (the expected state for this test
// environment), the dial fails and an error is returned. If a real daemon
// happens to be listening, the connection is closed immediately and the
// test is skipped rather than asserting on real daemon state.
func TestCN2ConnectToDaemon_NoDaemonRunning(t *testing.T) {
	conn, err := connectToDaemon()
	if err == nil {
		_ = conn.Close()
		t.Skip("a real privycs-connect daemon appears to be listening on this host; skipping error-branch assertion")
	}
	if conn != nil {
		t.Error("expected nil connection on dial error")
	}
}
