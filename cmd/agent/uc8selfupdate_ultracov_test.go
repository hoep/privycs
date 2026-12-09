package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/version"
)

// uc8SelfUpdateBinPath resolves the running test binary path the same way the
// production code does (os.Executable + EvalSymlinks), so tests can place and
// clean up marker/backup files at the exact locations the functions inspect.
func uc8SelfUpdateBinPath(t *testing.T) string {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Skipf("cannot determine executable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Skipf("cannot resolve symlinks: %v", err)
	}
	return resolved
}

// uc8SelfUpdateCleanupArtifacts removes all self-update sidecar files that the
// tests may have created next to the test binary.
func uc8SelfUpdateCleanupArtifacts(t *testing.T, bin string) {
	t.Helper()
	for _, suffix := range []string{updateMarkerSuffix, updatePreviousSuffix, updateBootAttemptSuffix, ".rollback-pending"} {
		_ = os.Remove(bin + suffix)
	}
}

// uc8SelfUpdateNewAgent builds a minimally-wired WebSocketAgent that is safe to
// call synchronous methods on (buffered priority channel so sendMessage never
// blocks and never touches a live connection).
func uc8SelfUpdateNewAgent(agentID, gatewayURL string) *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{
			AgentID:    agentID,
			GatewayURL: gatewayURL,
		},
		prioritySendCh: make(chan []byte, 16),
	}
}

func TestUc8SelfUpdateBuildDownloadURL(t *testing.T) {
	cases := []struct {
		name       string
		gatewayURL string
		relPath    string
		want       string
		wantErr    bool
	}{
		{
			name:       "wss to https",
			gatewayURL: "wss://10.100.10.150:8443/ws/agent",
			relPath:    "/downloads/privycs-agent-amd64",
			want:       "https://10.100.10.150:8443/downloads/privycs-agent-amd64",
		},
		{
			name:       "ws to http",
			gatewayURL: "ws://gw.example:8080/ws/agent",
			relPath:    "/downloads/privycs-agent-arm64",
			want:       "http://gw.example:8080/downloads/privycs-agent-arm64",
		},
		{
			name:       "https preserved and query stripped",
			gatewayURL: "https://gw.example:9000/ws/agent?token=abc",
			relPath:    "/downloads/x",
			want:       "https://gw.example:9000/downloads/x",
		},
		{
			name:       "invalid gateway URL",
			gatewayURL: "wss://host%zz/ws",
			relPath:    "/downloads/x",
			wantErr:    true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := uc8SelfUpdateNewAgent("agent-1", tc.gatewayURL)
			got, err := w.buildDownloadURL(tc.relPath)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got url=%q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("buildDownloadURL = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUc8SelfUpdateCheckAndRollbackNoMarker(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	// No marker file present -> nothing to do, returns false.
	if got := checkAndRollbackAfterCrash(); got != false {
		t.Fatalf("checkAndRollbackAfterCrash with no marker = %v, want false", got)
	}
}

func TestUc8SelfUpdateCheckAndRollbackMarkerNoPrevious(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	// Marker exists but no previous binary -> stale marker removed, returns false.
	markerPath := bin + updateMarkerSuffix
	if err := os.WriteFile(markerPath, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if got := checkAndRollbackAfterCrash(); got != false {
		t.Fatalf("checkAndRollbackAfterCrash marker-no-previous = %v, want false", got)
	}
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatalf("expected stale marker to be removed, stat err=%v", err)
	}
}

func TestUc8SelfUpdateCheckAndRollbackCorruptMarker(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	markerPath := bin + updateMarkerSuffix
	previousPath := bin + updatePreviousSuffix
	// A previous file exists AND marker is corrupt -> marker removed, NO rename.
	if err := os.WriteFile(previousPath, []byte("dummy-backup"), 0600); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	if err := os.WriteFile(markerPath, []byte("not-a-number"), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if got := checkAndRollbackAfterCrash(); got != false {
		t.Fatalf("checkAndRollbackAfterCrash corrupt-marker = %v, want false", got)
	}
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatalf("expected corrupt marker removed, stat err=%v", err)
	}
	// Previous must be untouched (no rollback happened).
	if _, err := os.Stat(previousPath); err != nil {
		t.Fatalf("expected previous file preserved, stat err=%v", err)
	}
}

func TestUc8SelfUpdateCheckAndRollbackAgedMarker(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	markerPath := bin + updateMarkerSuffix
	previousPath := bin + updatePreviousSuffix
	// Previous exists AND marker is older than the grace period -> both cleaned
	// up, returns false, and crucially NO rename of the previous over the binary.
	aged := time.Now().Add(-rollbackGracePeriod - time.Minute).Unix()
	if err := os.WriteFile(previousPath, []byte("dummy-backup"), 0600); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	if err := os.WriteFile(markerPath, []byte(strconv.FormatInt(aged, 10)), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if got := checkAndRollbackAfterCrash(); got != false {
		t.Fatalf("checkAndRollbackAfterCrash aged-marker = %v, want false", got)
	}
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatalf("expected aged marker removed, stat err=%v", err)
	}
	if _, err := os.Stat(previousPath); !os.IsNotExist(err) {
		t.Fatalf("expected aged previous removed, stat err=%v", err)
	}
}

// TestUc8SelfUpdateFirstBootDoesNotRollBack is the regression pin for the bug that
// surfaced on 2026-07-15: once the marker path was made consistent (canonicalBinaryPath),
// checkAndRollbackAfterCrash rolled back on EVERY post-update first boot, because a
// fresh marker plus a .previous backup is exactly the normal first-boot state. No
// update could stick. The boot-attempt flag must make the first boot a no-op.
func TestUc8SelfUpdateFirstBootDoesNotRollBack(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	markerPath := bin + updateMarkerSuffix
	previousPath := bin + updatePreviousSuffix
	bootAttemptPath := bin + updateBootAttemptSuffix

	// Fresh marker + a .previous backup, no boot-attempt recorded yet: the healthy
	// first boot after an update.
	if err := os.WriteFile(previousPath, []byte("dummy-backup"), 0600); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	if err := os.WriteFile(markerPath, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	if got := checkAndRollbackAfterCrash(); got != false {
		t.Fatalf("first boot after update = %v, want false (must not roll back a healthy first boot)", got)
	}
	// The attempt is recorded, and neither the marker nor the backup was touched.
	if _, err := os.Stat(bootAttemptPath); err != nil {
		t.Fatalf("first boot must record a boot-attempt flag, stat err=%v", err)
	}
	if _, err := os.Stat(markerPath); err != nil {
		t.Fatalf("first boot must leave the marker in place, stat err=%v", err)
	}
	if _, err := os.Stat(previousPath); err != nil {
		t.Fatalf("first boot must not touch the backup, stat err=%v", err)
	}
}

// TestUc8SelfUpdateSecondBootRollsBack pins the other half: a SECOND post-update boot
// (boot-attempt already recorded, health never confirmed) is the crash the rollback
// exists for, and must restore the previous binary.
func TestUc8SelfUpdateSecondBootRollsBack(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)

	// The rollback renames .previous over the running binary. Seed .previous with the
	// binary's OWN bytes so the rename restores an identical file, and back up/restore
	// defensively in cleanup.
	orig, err := os.ReadFile(bin)
	if err != nil {
		t.Skipf("cannot read test binary: %v", err)
	}
	t.Cleanup(func() {
		if _, statErr := os.Stat(bin); os.IsNotExist(statErr) {
			_ = os.WriteFile(bin, orig, 0o755)
		}
		uc8SelfUpdateCleanupArtifacts(t, bin)
	})

	markerPath := bin + updateMarkerSuffix
	previousPath := bin + updatePreviousSuffix
	bootAttemptPath := bin + updateBootAttemptSuffix
	rollbackPath := bin + ".rollback-pending"

	if err := os.WriteFile(previousPath, orig, 0o755); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	if err := os.WriteFile(markerPath, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	// A prior boot already recorded an attempt but never confirmed health.
	if err := os.WriteFile(bootAttemptPath, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0600); err != nil {
		t.Fatalf("write boot-attempt: %v", err)
	}

	if got := checkAndRollbackAfterCrash(); got != true {
		t.Fatalf("second boot without health confirmation = %v, want true (rollback)", got)
	}
	// Rollback restores the binary and clears both sidecar flags, then records the
	// rollback so the next startup can report it to the gateway.
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatalf("marker must be removed after rollback, stat err=%v", err)
	}
	if _, err := os.Stat(bootAttemptPath); !os.IsNotExist(err) {
		t.Fatalf("boot-attempt must be removed after rollback, stat err=%v", err)
	}
	if _, err := os.Stat(rollbackPath); err != nil {
		t.Fatalf("rollback indicator must be written, stat err=%v", err)
	}
}

func TestUc8SelfUpdateMarkerLifecycle(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	markerPath := bin + updateMarkerSuffix

	// Initially absent.
	if hasUpdateMarker() {
		t.Fatalf("hasUpdateMarker = true before creation, want false")
	}

	// createUpdateMarker writes a parseable, recent timestamp.
	if err := createUpdateMarker(); err != nil {
		t.Fatalf("createUpdateMarker: %v", err)
	}
	if !hasUpdateMarker() {
		t.Fatalf("hasUpdateMarker = false after createUpdateMarker, want true")
	}
	data, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	ts, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		t.Fatalf("marker content not a timestamp: %q err=%v", string(data), err)
	}
	if age := time.Since(time.Unix(ts, 0)); age < 0 || age > time.Minute {
		t.Fatalf("marker timestamp age = %v, want recent", age)
	}

	// removeUpdateMarker clears both the marker and any backup binary.
	previousPath := bin + updatePreviousSuffix
	if err := os.WriteFile(previousPath, []byte("dummy"), 0600); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	removeUpdateMarker()
	if hasUpdateMarker() {
		t.Fatalf("hasUpdateMarker = true after removeUpdateMarker, want false")
	}
	if _, err := os.Stat(previousPath); !os.IsNotExist(err) {
		t.Fatalf("expected previous removed by removeUpdateMarker, stat err=%v", err)
	}

	// removeUpdateMarker on an already-clean state must not panic.
	removeUpdateMarker()
}

func TestUc8SelfUpdateRollbackIndicatorLifecycle(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	rollbackPath := bin + ".rollback-pending"

	if hasRollbackIndicator() {
		t.Fatalf("hasRollbackIndicator = true before creation, want false")
	}

	if err := os.WriteFile(rollbackPath, []byte(fmt.Sprintf("%d", time.Now().Unix())), 0600); err != nil {
		t.Fatalf("write rollback indicator: %v", err)
	}
	if !hasRollbackIndicator() {
		t.Fatalf("hasRollbackIndicator = false after creation, want true")
	}

	removeRollbackIndicator()
	if hasRollbackIndicator() {
		t.Fatalf("hasRollbackIndicator = true after removal, want false")
	}
	// Idempotent.
	removeRollbackIndicator()
}

func TestUc8SelfUpdateSendBinaryUpdateStatus(t *testing.T) {
	w := uc8SelfUpdateNewAgent("agent-status", "wss://gw/ws")
	w.sendBinaryUpdateStatus("downloading", 42, "")

	select {
	case raw := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal queued message: %v", err)
		}
		if msg.Type != "agent_binary_update_status" {
			t.Fatalf("msg.Type = %q, want agent_binary_update_status", msg.Type)
		}
		if msg.AgentID != "agent-status" {
			t.Fatalf("msg.AgentID = %q, want agent-status", msg.AgentID)
		}
		if state, _ := msg.Data["state"].(string); state != "downloading" {
			t.Fatalf("state = %q, want downloading", state)
		}
		// JSON numbers decode to float64.
		if prog, _ := msg.Data["progress"].(float64); prog != 42 {
			t.Fatalf("progress = %v, want 42", prog)
		}
	default:
		t.Fatalf("expected a message on prioritySendCh, got none")
	}
}

func TestUc8SelfUpdateRunHealthChecks(t *testing.T) {
	w := uc8SelfUpdateNewAgent("agent-hc", "wss://gw/ws")
	// authenticated=false and conn=nil -> websocket check should be unhealthy;
	// config present with non-empty AgentID -> config check healthy.
	results := w.runHealthChecks()
	if len(results) != 4 {
		t.Fatalf("runHealthChecks returned %d results, want 4", len(results))
	}

	byName := map[string]healthCheckResult{}
	for _, r := range results {
		byName[r.name] = r
	}
	for _, want := range []string{"config_readable", "websocket_connected", "wireguard_interfaces", "systemd_service"} {
		if _, ok := byName[want]; !ok {
			t.Fatalf("missing health check %q; got %+v", want, results)
		}
	}
	if !byName["config_readable"].healthy {
		t.Fatalf("config_readable should be healthy with a valid config")
	}
	if byName["websocket_connected"].healthy {
		t.Fatalf("websocket_connected should be unhealthy when not authenticated/connected")
	}
}

func TestUc8SelfUpdateRunHealthChecksNilConfig(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 4)}
	results := w.runHealthChecks()
	if len(results) != 4 {
		t.Fatalf("runHealthChecks (nil config) returned %d results, want 4", len(results))
	}
	// First check is config_readable and must be unhealthy for a nil config.
	if results[0].name != "config_readable" || results[0].healthy {
		t.Fatalf("config_readable should be unhealthy for nil config; got %+v", results[0])
	}
}

func TestUc8SelfUpdateHandleBinaryUpdateAlreadyAtTarget(t *testing.T) {
	w := uc8SelfUpdateNewAgent("agent-target", "wss://gw/ws")
	msg := GatewayMessage{
		Type:    "agent_binary_update",
		AgentID: "agent-target",
		Data: map[string]interface{}{
			"gateway_version": version.Version,
			"gateway_build":   version.BuildNumber,
			"checksum":        "sha256:deadbeef",
			"download_url":    "/downloads/privycs-agent-amd64",
			"file_size":       float64(1024),
		},
	}
	// Same version+build -> early "complete" status, NO download/restart.
	w.handleAgentBinaryUpdate(msg)

	select {
	case raw := <-w.prioritySendCh:
		var out GatewayMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if out.Type != "agent_binary_update_status" {
			t.Fatalf("type = %q, want agent_binary_update_status", out.Type)
		}
		if state, _ := out.Data["state"].(string); state != "complete" {
			t.Fatalf("state = %q, want complete", state)
		}
	default:
		t.Fatalf("expected a status message, got none")
	}
}

func TestUc8SelfUpdateHandleBinaryUpdateInvalidURL(t *testing.T) {
	// Version mismatch forces the update path; an unparseable GatewayURL makes
	// buildDownloadURL fail, so we get a "failed" status and NO network/restart.
	w := uc8SelfUpdateNewAgent("agent-badurl", "wss://host%zz/ws")
	msg := GatewayMessage{
		Type:    "agent_binary_update",
		AgentID: "agent-badurl",
		Data: map[string]interface{}{
			"gateway_version": "0.0.0-uc8-test-mismatch",
			"gateway_build":   "0",
			"checksum":        "sha256:deadbeef",
			"download_url":    "/downloads/privycs-agent-amd64",
			"file_size":       float64(1024),
		},
	}
	w.handleAgentBinaryUpdate(msg)

	select {
	case raw := <-w.prioritySendCh:
		var out GatewayMessage
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if state, _ := out.Data["state"].(string); state != "failed" {
			t.Fatalf("state = %q, want failed", state)
		}
	default:
		t.Fatalf("expected a failed status message, got none")
	}
}

// TestUc8SelfUpdateDeliberateStopDoesNotRollBack pins the v0.9.5.140 incident: a
// service restart inside the post-update confirmation window was read as a crash
// and rolled back a healthy update. A signal stop clears the boot-attempt flag, so
// the next start is a first boot again. A crash (no signal handler) still rolls
// back: see TestUc8SelfUpdateSecondBootRollsBack.
func TestUc8SelfUpdateDeliberateStopDoesNotRollBack(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)

	// If the fix regresses, the rollback renames .previous over the test binary:
	// seed it with the binary's own bytes so that stays harmless.
	orig, err := os.ReadFile(bin)
	if err != nil {
		t.Skipf("cannot read test binary: %v", err)
	}
	t.Cleanup(func() {
		if _, statErr := os.Stat(bin); os.IsNotExist(statErr) {
			_ = os.WriteFile(bin, orig, 0o755)
		}
		uc8SelfUpdateCleanupArtifacts(t, bin)
	})

	markerPath := bin + updateMarkerSuffix
	previousPath := bin + updatePreviousSuffix
	bootAttemptPath := bin + updateBootAttemptSuffix

	if err := os.WriteFile(previousPath, orig, 0o755); err != nil {
		t.Fatalf("write previous: %v", err)
	}
	if err := os.WriteFile(markerPath, []byte(strconv.FormatInt(time.Now().Unix(), 10)), 0600); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	// First boot after the update records the attempt.
	if checkAndRollbackAfterCrash() {
		t.Fatal("first boot rolled back")
	}
	if _, err := os.Stat(bootAttemptPath); err != nil {
		t.Fatalf("first boot did not record the attempt: %v", err)
	}

	// Deliberate stop before health is confirmed.
	clearBootAttemptOnDeliberateStop()
	if _, err := os.Stat(bootAttemptPath); !os.IsNotExist(err) {
		t.Fatalf("deliberate stop left the boot-attempt flag: %v", err)
	}
	for _, p := range []string{markerPath, previousPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("deliberate stop removed %s: %v", p, err)
		}
	}

	// Next start: no rollback, health check pending again.
	if checkAndRollbackAfterCrash() {
		t.Fatal("start after a deliberate stop rolled back a healthy update")
	}
	if _, err := os.Stat(bootAttemptPath); err != nil {
		t.Fatalf("next start did not record a new attempt: %v", err)
	}
	if _, err := os.Stat(bin + ".rollback-pending"); !os.IsNotExist(err) {
		t.Fatalf("rollback indicator written after a deliberate stop: %v", err)
	}
}

// Without a pending update the deliberate-stop hook is a no-op.
func TestUc8SelfUpdateDeliberateStopWithoutUpdate(t *testing.T) {
	bin := uc8SelfUpdateBinPath(t)
	uc8SelfUpdateCleanupArtifacts(t, bin)
	t.Cleanup(func() { uc8SelfUpdateCleanupArtifacts(t, bin) })

	clearBootAttemptOnDeliberateStop()
	for _, suffix := range []string{updateMarkerSuffix, updatePreviousSuffix, updateBootAttemptSuffix, ".rollback-pending"} {
		if _, err := os.Stat(bin + suffix); !os.IsNotExist(err) {
			t.Fatalf("%s created by a stop without an update: %v", suffix, err)
		}
	}
}
