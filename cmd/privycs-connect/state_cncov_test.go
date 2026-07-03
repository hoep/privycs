package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// CN1StatTestStateDir verifies stateDir() returns a usable absolute path.
func CN1StatTestStateDir(t *testing.T) {
	t.Parallel()
	dir := stateDir()
	if dir == "" {
		t.Fatal("expected non-empty state dir")
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("expected absolute path, got %q", dir)
	}
}

// CN1StatTestEnsureStateDir verifies the directory can be created/verified
// without error (it already exists as a prerequisite for this package).
func CN1StatTestEnsureStateDir(t *testing.T) {
	t.Parallel()
	if err := ensureStateDir(); err != nil {
		t.Fatalf("expected nil error ensuring state dir, got %v", err)
	}
}

// CN1StatTestSaveLoadClearState_RoundTrip exercises SaveState, LoadState,
// SaveEnrolledConfig, LoadEnrolledConfig, HasEnrollment and ClearState
// together against the real state directory. Any pre-existing state files
// are backed up beforehand and restored via t.Cleanup so this test never
// permanently clobbers a real enrollment on the host it runs on.
func CN1StatTestSaveLoadClearState_RoundTrip(t *testing.T) {
	connectPath := statePath("connect.json")
	wgConfigPath := statePath("wg-config.json")
	confPath := statePath("privycs0.conf")

	backup := func(path string) ([]byte, bool) {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, false
		}
		return b, true
	}

	connectData, connectExisted := backup(connectPath)
	wgData, wgExisted := backup(wgConfigPath)
	confData, confExisted := backup(confPath)

	t.Cleanup(func() {
		if connectExisted {
			_ = os.WriteFile(connectPath, connectData, 0600)
		} else {
			_ = os.Remove(connectPath)
		}
		if wgExisted {
			_ = os.WriteFile(wgConfigPath, wgData, 0600)
		} else {
			_ = os.Remove(wgConfigPath)
		}
		if confExisted {
			_ = os.WriteFile(confPath, confData, 0600)
		} else {
			_ = os.Remove(confPath)
		}
	})

	// Start from a clean slate so the assertions below are deterministic.
	_ = os.Remove(connectPath)
	_ = os.Remove(wgConfigPath)
	_ = os.Remove(confPath)

	if HasEnrollment() {
		t.Fatal("expected HasEnrollment()==false after removing connect.json")
	}
	if _, err := LoadState(); err == nil {
		t.Error("expected error loading nonexistent state")
	}
	if _, err := LoadEnrolledConfig(); err == nil {
		t.Error("expected error loading nonexistent enrolled config")
	}

	enrolledAt := time.Now().Truncate(time.Second)
	s := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "agent-1",
		PeerID:     42,
		InterfName: "privycs0",
		EnrolledAt: enrolledAt,
	}
	if err := SaveState(s); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	if !HasEnrollment() {
		t.Fatal("expected HasEnrollment()==true after SaveState")
	}

	loaded, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if loaded.GatewayURL != s.GatewayURL || loaded.AgentID != s.AgentID || loaded.PeerID != s.PeerID {
		t.Errorf("loaded state mismatch: got %+v, want %+v", loaded, s)
	}

	cfg := &EnrolledConfig{}
	cfg.Interface.Address = "10.8.0.2/32"
	cfg.Interface.DNS = "10.8.0.1"
	cfg.Peer.Endpoint = "vpn.example.com:51820"
	cfg.Peer.AllowedIPs = "0.0.0.0/0"

	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig failed: %v", err)
	}
	loadedCfg, err := LoadEnrolledConfig()
	if err != nil {
		t.Fatalf("LoadEnrolledConfig failed: %v", err)
	}
	if loadedCfg.Interface.Address != cfg.Interface.Address || loadedCfg.Peer.Endpoint != cfg.Peer.Endpoint {
		t.Errorf("loaded config mismatch: got %+v, want %+v", loadedCfg, cfg)
	}

	if err := ClearState(); err != nil {
		t.Fatalf("ClearState failed: %v", err)
	}
	if HasEnrollment() {
		t.Error("expected HasEnrollment()==false after ClearState")
	}
	if _, err := os.Stat(connectPath); !os.IsNotExist(err) {
		t.Error("expected connect.json removed by ClearState")
	}
	if _, err := os.Stat(wgConfigPath); !os.IsNotExist(err) {
		t.Error("expected wg-config.json removed by ClearState")
	}
}
