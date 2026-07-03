package main

import (
	"os"
	"testing"
	"time"
)

// CN1AutoTestNewAutoConnectManager verifies the constructor produces a
// non-running manager.
func CN1AutoTestNewAutoConnectManager(t *testing.T) {
	t.Parallel()
	m := NewAutoConnectManager(NewLogger(false))
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.IsRunning() {
		t.Error("expected new manager to not be running")
	}
}

// CN1AutoTestStopWhenNotRunning verifies Stop() is a safe no-op when the
// monitor was never started (avoids ever exercising Start(), which spawns a
// goroutine).
func CN1AutoTestStopWhenNotRunning(t *testing.T) {
	t.Parallel()
	m := NewAutoConnectManager(NewLogger(false))
	m.Stop()
	if m.IsRunning() {
		t.Error("expected IsRunning()==false after Stop on a non-running manager")
	}
}

// CN1AutoTestIsRunning verifies the initial state reported by IsRunning.
func CN1AutoTestIsRunning(t *testing.T) {
	t.Parallel()
	m := NewAutoConnectManager(NewLogger(false))
	if m.IsRunning() {
		t.Fatal("expected false before Start")
	}
}

// CN1AutoTestCheckAndReconnect_NoState exercises checkAndReconnect's early
// return when LoadState fails (no enrollment on this host), which happens
// synchronously without sleeping or invoking onConnect.
func CN1AutoTestCheckAndReconnect_NoState(t *testing.T) {
	if HasEnrollment() {
		t.Skip("device already enrolled in this environment; skipping to avoid real reconnect side effects")
	}

	m := NewAutoConnectManager(NewLogger(false))
	called := false
	m.onConnect = func() { called = true }

	cfg := &AutoConnectConfig{ReconnectOnDrop: true, ReconnectDelayMS: 1}
	m.checkAndReconnect(cfg, time.Millisecond)

	if called {
		t.Error("expected onConnect not to be called when LoadState fails")
	}
}

// CN1AutoTestLoadSaveAutoConnectConfig_RoundTrip exercises saveAutoConnectConfig
// and loadAutoConnectConfig together. Any pre-existing autoconnect.json is
// backed up and restored via t.Cleanup.
func CN1AutoTestLoadSaveAutoConnectConfig_RoundTrip(t *testing.T) {
	path := statePath("autoconnect.json")
	orig, origErr := os.ReadFile(path)
	t.Cleanup(func() {
		if origErr == nil {
			_ = os.WriteFile(path, orig, 0600)
		} else {
			_ = os.Remove(path)
		}
	})

	cfg := &AutoConnectConfig{
		Enabled:          true,
		OnAppStart:       true,
		OnUntrustedWiFi:  false,
		TrustedSSIDs:     []string{"home-wifi"},
		ReconnectOnDrop:  true,
		ReconnectDelayMS: 3000,
	}
	saveAutoConnectConfig(cfg)

	loaded := loadAutoConnectConfig()
	if loaded == nil {
		t.Fatal("expected non-nil config after save")
	}
	if loaded.Enabled != cfg.Enabled || loaded.ReconnectDelayMS != cfg.ReconnectDelayMS {
		t.Errorf("loaded config mismatch: got %+v, want %+v", loaded, cfg)
	}
	if len(loaded.TrustedSSIDs) != 1 || loaded.TrustedSSIDs[0] != "home-wifi" {
		t.Errorf("expected TrustedSSIDs to round-trip, got %+v", loaded.TrustedSSIDs)
	}
}

// CN1AutoTestLoadAutoConnectConfig_Missing exercises the "file absent" branch
// of loadAutoConnectConfig, only when no real config exists on this host so
// we never assert behavior based on a file we did not create ourselves.
func CN1AutoTestLoadAutoConnectConfig_Missing(t *testing.T) {
	realPath := statePath("autoconnect.json")
	if _, err := os.Stat(realPath); err == nil {
		t.Skip("a real autoconnect.json exists on this host; skipping absent-file assertion")
	}

	cfg := loadAutoConnectConfig()
	if cfg != nil {
		t.Error("expected nil config when autoconnect.json does not exist")
	}
}
