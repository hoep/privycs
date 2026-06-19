package main

import (
	"reflect"
	"testing"
)

// ============================================================================
// Tests for the PURE / in-memory helpers in coredns_manager.go.
//
// coredns_manager.go is overwhelmingly process-lifecycle code that execs
// systemctl/curl/apt-get/coredns and writes files. Those functions are NOT
// unit-testable without a live system and are intentionally SKIPPED here:
//
//   EnsureInstalled, installFromBinary, EnsureDirectories, Start,
//   isSystemdAvailable, startWithSystemd, startDirect, Stop, stopWithSystemd,
//   stopDirect, Restart, Reload, IsHealthy
//     -> all run execCommand/exec.Command (systemctl, curl, coredns) or
//        os.MkdirAll/os.Stat with side effects.
//
// The pure helpers covered below are:
//   NewCoreDNSManager  -> deterministic default paths
//   IsRunning          -> reads the in-memory isRunning flag under the mutex
//   GetStatus          -> builds an in-memory status map (the config-derived
//                         branch is fully deterministic)
//
// IsInstalled is only partly pure (it os.Stat's the binary path then falls
// back to /usr/bin/coredns); we exercise it indirectly via GetStatus but do
// NOT over-assert the host-dependent "installed" bool.
// ============================================================================

// TestCoreDNSNewManagerDefaults verifies the constructor wires the documented
// default filesystem paths. These paths are load-bearing: Start() refuses to
// run if the Corefile is missing at configPath, and the generators write the
// zone files under dataDir.
func TestCoreDNSNewManagerDefaults(t *testing.T) {
	m := NewCoreDNSManager()
	if m == nil {
		t.Fatal("NewCoreDNSManager returned nil")
	}

	want := map[string]string{
		"configPath": "/etc/coredns/Corefile",
		"binaryPath": "/usr/local/bin/coredns",
		"dataDir":    "/var/lib/coredns",
		"logPath":    "/var/log/coredns/coredns.log",
	}
	got := map[string]string{
		"configPath": m.configPath,
		"binaryPath": m.binaryPath,
		"dataDir":    m.dataDir,
		"logPath":    m.logPath,
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("NewCoreDNSManager %s = %q, want %q", k, got[k], w)
		}
	}

	// A freshly-constructed manager must not be running and must hold no config.
	if m.isRunning {
		t.Errorf("new manager isRunning = true, want false")
	}
	if m.config != nil {
		t.Errorf("new manager config = %+v, want nil", m.config)
	}
}

// TestCoreDNSIsRunning verifies the IsRunning accessor reflects the in-memory
// flag (it only reads state under the RLock; no exec).
func TestCoreDNSIsRunning(t *testing.T) {
	m := NewCoreDNSManager()
	if m.IsRunning() {
		t.Errorf("IsRunning() = true on fresh manager, want false")
	}

	m.isRunning = true
	if !m.IsRunning() {
		t.Errorf("IsRunning() = false after setting isRunning, want true")
	}

	m.isRunning = false
	if m.IsRunning() {
		t.Errorf("IsRunning() = false expected after clearing flag")
	}
}

// TestCoreDNSGetStatusNoConfig verifies the base status map shape when no
// config has been applied. The map MUST always carry the lifecycle/path keys;
// the config-derived keys MUST be absent (so consumers can distinguish
// "never configured" from "configured to version 0").
func TestCoreDNSGetStatusNoConfig(t *testing.T) {
	m := &CoreDNSManager{
		// Point binaryPath at a path that does not exist so IsInstalled's first
		// os.Stat fails deterministically. (It then falls back to
		// /usr/bin/coredns; we do not assert the resulting bool.)
		configPath: "/tmp/test-coredns/Corefile",
		binaryPath: "/tmp/test-coredns/definitely-not-here/coredns",
		dataDir:    "/tmp/test-coredns/data",
		logPath:    "/tmp/test-coredns/coredns.log",
	}

	status := m.GetStatus()

	// Lifecycle / path keys must always be present.
	for _, key := range []string{"installed", "running", "healthy", "binary_path", "config_path"} {
		if _, ok := status[key]; !ok {
			t.Errorf("GetStatus() missing required key %q; got %#v", key, status)
		}
	}

	// Fresh manager: not running, not healthy.
	if status["running"] != false {
		t.Errorf("GetStatus()[running] = %v, want false", status["running"])
	}
	if status["healthy"] != false {
		t.Errorf("GetStatus()[healthy] = %v, want false", status["healthy"])
	}

	// Path keys echo the manager's configured paths verbatim.
	if status["binary_path"] != m.binaryPath {
		t.Errorf("GetStatus()[binary_path] = %v, want %q", status["binary_path"], m.binaryPath)
	}
	if status["config_path"] != m.configPath {
		t.Errorf("GetStatus()[config_path] = %v, want %q", status["config_path"], m.configPath)
	}

	// Without a config, the config-derived keys must be absent.
	for _, key := range []string{"config_version", "port", "upstream_servers"} {
		if _, ok := status[key]; ok {
			t.Errorf("GetStatus() unexpectedly contains config key %q when config is nil", key)
		}
	}
}

// TestCoreDNSGetStatusWithConfig verifies the config-derived branch of
// GetStatus copies version/port/upstreams from the applied config. This branch
// is fully deterministic (no exec, no IO beyond the IsInstalled stat).
func TestCoreDNSGetStatusWithConfig(t *testing.T) {
	upstreams := []string{"10.0.0.1", "10.0.0.2"}
	m := &CoreDNSManager{
		configPath: "/tmp/test-coredns/Corefile",
		binaryPath: "/tmp/test-coredns/definitely-not-here/coredns",
		dataDir:    "/tmp/test-coredns/data",
		logPath:    "/tmp/test-coredns/coredns.log",
		config: &CoreDNSConfig{
			ConfigVersion:   42,
			CoreDNSPort:     5353,
			UpstreamServers: upstreams,
		},
	}

	status := m.GetStatus()

	if status["config_version"] != 42 {
		t.Errorf("GetStatus()[config_version] = %v, want 42", status["config_version"])
	}
	if status["port"] != 5353 {
		t.Errorf("GetStatus()[port] = %v, want 5353", status["port"])
	}
	gotUp, ok := status["upstream_servers"].([]string)
	if !ok {
		t.Fatalf("GetStatus()[upstream_servers] type = %T, want []string", status["upstream_servers"])
	}
	if !reflect.DeepEqual(gotUp, upstreams) {
		t.Errorf("GetStatus()[upstream_servers] = %v, want %v", gotUp, upstreams)
	}
}
