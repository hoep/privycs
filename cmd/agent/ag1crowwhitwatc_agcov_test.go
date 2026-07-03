package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Note: Start() is intentionally NOT exercised - it spawns a long-lived
// watchLoop goroutine (blocking select over fsnotify channels), which is
// explicitly excluded from this batch.

func AG1CrowWhitWatcNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{AgentID: "test-agent-1"},
	}
}

// ============================================================================
// Stop (never started - no goroutine, watcher is nil)
// ============================================================================

func TestAG1CrowWhitWatcStopNeverStarted(t *testing.T) {
	w := NewWhitelistFileWatcher(AG1CrowWhitWatcNewAgent())
	// watcher field is nil since Start() was never called; Stop must not panic.
	w.Stop()
}

// ============================================================================
// handleFileChange
// ============================================================================

func TestAG1CrowWhitWatcHandleFileChangeValidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs-whitelist.yaml")
	content := `name: privycs/whitelist
description: test
whitelist:
  reason: test whitelist
  expression:
    - "# internal network"
    - "IpInRange(evt.Meta.source_ip, '10.0.0.0/24')"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	w := &WhitelistFileWatcher{
		agent:      AG1CrowWhitWatcNewAgent(),
		parserPath: path,
	}
	w.handleFileChange()

	if w.lastModTime.IsZero() {
		t.Error("expected lastModTime to be updated")
	}
}

func TestAG1CrowWhitWatcHandleFileChangeMissingFile(t *testing.T) {
	w := &WhitelistFileWatcher{
		agent:      AG1CrowWhitWatcNewAgent(),
		parserPath: filepath.Join(t.TempDir(), "does-not-exist.yaml"),
	}
	// os.Stat should fail; function returns early without panicking.
	w.handleFileChange()
}

// ============================================================================
// sendFileUpdateToGateway
// ============================================================================

func TestAG1CrowWhitWatcSendFileUpdateToGatewayNoConn(t *testing.T) {
	w := &WhitelistFileWatcher{
		agent:      AG1CrowWhitWatcNewAgent(),
		parserPath: whitelistParserPath,
	}
	entries := []WhitelistFileEntry{{CIDRNotation: "10.0.0.0/24", Reason: "test"}}

	err := w.sendFileUpdateToGateway(entries, time.Now())
	if err != nil {
		t.Errorf("expected nil error when conn is not connected, got %v", err)
	}
}

// ============================================================================
// UpdateDebounceWindow
// ============================================================================

func TestAG1CrowWhitWatcUpdateDebounceWindow(t *testing.T) {
	w := &WhitelistFileWatcher{}
	before := w.lastModTime
	w.UpdateDebounceWindow()
	if !w.lastModTime.After(before) {
		t.Error("expected lastModTime to advance after UpdateDebounceWindow")
	}
}
