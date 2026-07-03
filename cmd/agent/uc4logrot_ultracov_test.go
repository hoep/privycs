package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// uc4logrot_ultracov_test.go
// ----------------------------------------------------------------------------
// Coverage for cmd/agent/websocket_agent_log_rotation.go via package-level var
// swaps.
//
// The log-rotation handler writes /etc/logrotate.d/* files and validates them
// by shelling out (mkdir, tee, chmod, logrotate -d, rm) through the swappable
// `execCommand` var. By swapping it we exercise BOTH success and failure
// branches of applyLogRotateConfig, validateLogrotateConfig, ensureHourlyCron
// and the full handleLogRotationConfigSync flow without touching a real
// logrotate install.
//
// All identifiers are prefixed "Uc4LogRot" to avoid collisions with the other
// *_ultracov_test.go files. Tests that swap the global `execCommand` MUST NOT
// run in parallel (data race) and always restore via t.Cleanup.
// ============================================================================

// uc4LogRotCmdOK returns an *exec.Cmd that exits 0 with the given stdout.
func uc4LogRotCmdOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc4LogRotCmdTrue returns an *exec.Cmd that exits 0 with empty output.
func uc4LogRotCmdTrue() *exec.Cmd {
	return exec.Command("true")
}

// uc4LogRotCmdFail returns an *exec.Cmd that exits non-zero with empty output.
func uc4LogRotCmdFail() *exec.Cmd {
	return exec.Command("false")
}

// uc4LogRotCmdOutFail returns an *exec.Cmd that prints the given text and then
// exits non-zero (used to hit the "unknown group"/"unknown user" branch).
func uc4LogRotCmdOutFail(out string) *exec.Cmd {
	return exec.Command("sh", "-c", "printf '%s' \""+out+"\"; exit 1")
}

// uc4LogRotSwapExec swaps the package-level execCommand var and restores it via
// t.Cleanup. Never call from a t.Parallel test.
func uc4LogRotSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc4LogRotAgent builds a minimal WebSocketAgent whose sendMessage() can succeed
// (buffered prioritySendCh) so ack paths run to completion.
func uc4LogRotAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "uc4logrot-agent"},
		prioritySendCh: make(chan []byte, 16),
	}
}

// uc4LogRotConfig is a valid single-service config used across tests.
func uc4LogRotConfig(enabled bool) *LogRotationConfig {
	return &LogRotationConfig{
		Enabled:       enabled,
		Frequency:     "daily",
		RetentionDays: 7,
		MaxSizeMB:     100,
		Compress:      true,
		DelayCompress: true,
		Missingok:     true,
		Notifempty:    true,
		CreateMode:    "0640",
		CreateOwner:   "root",
		CreateGroup:   "adm",
		PostrotateCmd: "systemctl reload crowdsec",
		LogPaths:      []string{"/var/log/crowdsec/crowdsec.log", "/var/log/crowdsec/crowdsec.log", " "},
	}
}

// ---------------------------------------------------------------------------
// validateLogRotationConfig
// ---------------------------------------------------------------------------

func TestUc4LogRotValidateConfig(t *testing.T) {
	w := uc4LogRotAgent()

	// Valid config.
	if err := w.validateLogRotationConfig(uc4LogRotConfig(true)); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	// Invalid frequency.
	bad := uc4LogRotConfig(true)
	bad.Frequency = "hourly"
	if err := w.validateLogRotationConfig(bad); err == nil {
		t.Error("expected error for invalid frequency")
	}

	// Retention out of range (low and high).
	bad = uc4LogRotConfig(true)
	bad.RetentionDays = 0
	if err := w.validateLogRotationConfig(bad); err == nil {
		t.Error("expected error for retention 0")
	}
	bad.RetentionDays = 400
	if err := w.validateLogRotationConfig(bad); err == nil {
		t.Error("expected error for retention 400")
	}

	// MaxSize out of range (low and high).
	bad = uc4LogRotConfig(true)
	bad.MaxSizeMB = 0
	if err := w.validateLogRotationConfig(bad); err == nil {
		t.Error("expected error for maxsize 0")
	}
	bad.MaxSizeMB = 20000
	if err := w.validateLogRotationConfig(bad); err == nil {
		t.Error("expected error for maxsize 20000")
	}

	// weekly / monthly are valid frequencies.
	for _, f := range []string{"weekly", "monthly"} {
		ok := uc4LogRotConfig(true)
		ok.Frequency = f
		if err := w.validateLogRotationConfig(ok); err != nil {
			t.Errorf("frequency %s rejected: %v", f, err)
		}
	}
}

// ---------------------------------------------------------------------------
// generateLogrotateContent
// ---------------------------------------------------------------------------

func TestUc4LogRotGenerateContent(t *testing.T) {
	w := uc4LogRotAgent()

	// Full config exercises every optional block plus path dedup.
	content := w.generateLogrotateContent(uc4LogRotConfig(true))
	wantSubstrings := []string{
		"/var/log/crowdsec/crowdsec.log {",
		"    daily",
		"    rotate 7",
		"    maxsize 100M",
		"    compress",
		"    delaycompress",
		"    missingok",
		"    notifempty",
		"    create 0640 root adm",
		"    postrotate",
		"        systemctl reload crowdsec",
		"    endscript",
		"}",
	}
	for _, s := range wantSubstrings {
		if !strings.Contains(content, s) {
			t.Errorf("content missing %q\n---\n%s", s, content)
		}
	}
	// Deduplication: the log path must appear exactly once in the header.
	if strings.Count(content, "/var/log/crowdsec/crowdsec.log") != 1 {
		t.Errorf("expected deduplicated single path occurrence, got:\n%s", content)
	}

	// Minimal config: all optional flags off, no create/postrotate.
	min := &LogRotationConfig{
		Frequency:     "weekly",
		RetentionDays: 3,
		MaxSizeMB:     5,
		LogPaths:      []string{"/var/log/app.log"},
	}
	minContent := w.generateLogrotateContent(min)
	for _, s := range []string{"compress", "delaycompress", "missingok", "notifempty", "create", "postrotate"} {
		if strings.Contains(minContent, s) {
			t.Errorf("minimal content unexpectedly contains %q:\n%s", s, minContent)
		}
	}

	// create with mode but no owner -> no owner/group appended.
	modeOnly := &LogRotationConfig{
		Frequency: "daily", RetentionDays: 1, MaxSizeMB: 1,
		CreateMode: "0644",
		LogPaths:   []string{"/var/log/x.log"},
	}
	moContent := w.generateLogrotateContent(modeOnly)
	if !strings.Contains(moContent, "    create 0644\n") {
		t.Errorf("expected bare create mode line, got:\n%s", moContent)
	}
}

// ---------------------------------------------------------------------------
// validateLogrotateConfig
// ---------------------------------------------------------------------------

func TestUc4LogRotValidateLogrotateConfig(t *testing.T) {
	w := uc4LogRotAgent()

	// Exit 0 -> valid.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdTrue()
	})
	if err := w.validateLogrotateConfig("/etc/logrotate.d/crowdsec"); err != nil {
		t.Errorf("expected nil for exit-0 logrotate, got %v", err)
	}

	// Non-critical "unknown group" warning -> treated as valid (nil).
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdOutFail("error: unknown group 'crowdsec'")
	})
	if err := w.validateLogrotateConfig("/etc/logrotate.d/crowdsec"); err != nil {
		t.Errorf("expected nil for unknown-group warning, got %v", err)
	}

	// "unknown user" warning -> also nil.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdOutFail("error: unknown user 'suricata'")
	})
	if err := w.validateLogrotateConfig("/etc/logrotate.d/suricata"); err != nil {
		t.Errorf("expected nil for unknown-user warning, got %v", err)
	}

	// Genuine failure -> error returned.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdFail()
	})
	if err := w.validateLogrotateConfig("/etc/logrotate.d/broken"); err == nil {
		t.Error("expected error for hard logrotate failure")
	}
}

// ---------------------------------------------------------------------------
// ensureHourlyCron
// ---------------------------------------------------------------------------

func TestUc4LogRotEnsureHourlyCron(t *testing.T) {
	w := uc4LogRotAgent()

	// All commands succeed (tee + chmod).
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdTrue()
	})
	w.ensureHourlyCron("crowdsec", "/etc/logrotate.d/crowdsec")

	// tee fails -> early return via warning (no panic).
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "tee" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	w.ensureHourlyCron("suricata", "/etc/logrotate.d/suricata")

	// chmod fails -> warning branch (no panic).
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "chmod" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	w.ensureHourlyCron("privycs-agent", "/etc/logrotate.d/privycs-agent")
}

// ---------------------------------------------------------------------------
// applyLogRotateConfig
// ---------------------------------------------------------------------------

func TestUc4LogRotApplyConfigSuccess(t *testing.T) {
	w := uc4LogRotAgent()
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdTrue()
	})
	file, err := w.applyLogRotateConfig("crowdsec", uc4LogRotConfig(true))
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if file != filepath.Join(LogrotateDir, "crowdsec") {
		t.Errorf("unexpected config file path: %s", file)
	}
}

func TestUc4LogRotApplyConfigErrors(t *testing.T) {
	w := uc4LogRotAgent()

	// nil config.
	if _, err := w.applyLogRotateConfig("crowdsec", nil); err == nil {
		t.Error("expected error for nil config")
	}

	// empty log paths.
	empty := uc4LogRotConfig(true)
	empty.LogPaths = nil
	if _, err := w.applyLogRotateConfig("crowdsec", empty); err == nil {
		t.Error("expected error for empty log paths")
	}

	// validation failure (bad frequency) -> "validation failed".
	bad := uc4LogRotConfig(true)
	bad.Frequency = "yearly"
	if _, err := w.applyLogRotateConfig("crowdsec", bad); err == nil {
		t.Error("expected error for invalid frequency in apply")
	}

	// mkdir fails.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "mkdir" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	if _, err := w.applyLogRotateConfig("crowdsec", uc4LogRotConfig(true)); err == nil {
		t.Error("expected error when mkdir fails")
	}

	// tee (config write) fails.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "tee" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	if _, err := w.applyLogRotateConfig("crowdsec", uc4LogRotConfig(true)); err == nil {
		t.Error("expected error when tee fails")
	}

	// logrotate -d validation fails -> config removed and error returned.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "logrotate" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	if _, err := w.applyLogRotateConfig("crowdsec", uc4LogRotConfig(true)); err == nil {
		t.Error("expected error when logrotate validation fails")
	}

	// chmod fails -> only a warning, apply still succeeds.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "chmod" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})
	if _, err := w.applyLogRotateConfig("crowdsec", uc4LogRotConfig(true)); err != nil {
		t.Errorf("chmod warning should not fail apply, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleLogRotationConfigSync / handleLogRotationConfigSyncMessage
// ---------------------------------------------------------------------------

// uc4LogRotDataFor marshals a LogRotationFullConfig into the map[string]interface{}
// shape expected by GatewayMessage.Data.
func uc4LogRotDataFor(t *testing.T, cfg LogRotationFullConfig) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal test config: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal test config to map: %v", err)
	}
	return m
}

func TestUc4LogRotHandleSyncAllEnabled(t *testing.T) {
	w := uc4LogRotAgent()
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdTrue()
	})

	cfg := LogRotationFullConfig{
		ConfigVersion: 5,
		PendingID:     "pending-abc",
		CrowdSec:      uc4LogRotConfig(true),
		Suricata:      uc4LogRotConfig(true),
		Privycs:       uc4LogRotConfig(true),
	}
	msg := GatewayMessage{Type: LogRotationMessageTypeConfigSync, Data: uc4LogRotDataFor(t, cfg)}

	// Exercise both the message wrapper and the core handler.
	w.handleLogRotationConfigSyncMessage(msg)

	// An ack should have been enqueued.
	select {
	case <-w.prioritySendCh:
	default:
		t.Error("expected a log rotation ack to be enqueued")
	}
}

func TestUc4LogRotHandleSyncDisabledServices(t *testing.T) {
	w := uc4LogRotAgent()
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc4LogRotCmdTrue()
	})

	cfg := LogRotationFullConfig{
		ConfigVersion: 6,
		CrowdSec:      uc4LogRotConfig(false),
		Suricata:      uc4LogRotConfig(false),
		Privycs:       uc4LogRotConfig(false),
	}
	msg := GatewayMessage{Type: LogRotationMessageTypeConfigSync, Data: uc4LogRotDataFor(t, cfg)}
	w.handleLogRotationConfigSync(&msg)

	select {
	case <-w.prioritySendCh:
	default:
		t.Error("expected an ack even when all services disabled")
	}
}

func TestUc4LogRotHandleSyncApplyErrors(t *testing.T) {
	w := uc4LogRotAgent()
	// logrotate validation fails for all services -> errors accumulated,
	// ack sent with success=false.
	uc4LogRotSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "logrotate" {
			return uc4LogRotCmdFail()
		}
		return uc4LogRotCmdTrue()
	})

	cfg := LogRotationFullConfig{
		ConfigVersion: 7,
		CrowdSec:      uc4LogRotConfig(true),
		Suricata:      uc4LogRotConfig(true),
	}
	msg := GatewayMessage{Type: LogRotationMessageTypeConfigSync, Data: uc4LogRotDataFor(t, cfg)}
	w.handleLogRotationConfigSync(&msg)

	select {
	case <-w.prioritySendCh:
	default:
		t.Error("expected a failure ack to be enqueued")
	}
}

func TestUc4LogRotHandleSyncUnmarshalError(t *testing.T) {
	w := uc4LogRotAgent()
	// crowdsec provided as a string forces the struct unmarshal to fail,
	// hitting the early sendLogRotationConfigAck error branch.
	msg := GatewayMessage{
		Type: LogRotationMessageTypeConfigSync,
		Data: map[string]interface{}{"crowdsec": "not-an-object"},
	}
	w.handleLogRotationConfigSync(&msg)

	select {
	case <-w.prioritySendCh:
	default:
		t.Error("expected an error ack for unmarshal failure")
	}
}

// ---------------------------------------------------------------------------
// sendLogRotationConfigAck / sendLogRotationConfigAckExtended
// ---------------------------------------------------------------------------

func TestUc4LogRotSendAcks(t *testing.T) {
	w := uc4LogRotAgent()

	// Non-extended ack with all optional fields populated.
	w.sendLogRotationConfigAck(true, 3, "pid-1", true, true,
		"/etc/logrotate.d/crowdsec", "/etc/logrotate.d/suricata", "")
	// Extended ack with error message populated.
	w.sendLogRotationConfigAckExtended(false, 4, "pid-2", true, false, true,
		"/etc/logrotate.d/crowdsec", "", "/etc/logrotate.d/privycs-agent", "boom")

	// Both should have enqueued messages.
	got := 0
	for {
		select {
		case <-w.prioritySendCh:
			got++
			continue
		default:
		}
		break
	}
	if got != 2 {
		t.Errorf("expected 2 acks enqueued, got %d", got)
	}

	// Full-channel path: sendMessage returns an error (default branch) without
	// panicking. Use an agent whose channel is nil.
	w2 := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "x"}}
	w2.sendLogRotationConfigAck(false, 0, "", false, false, "", "", "err")
	w2.sendLogRotationConfigAckExtended(true, 0, "", false, false, false, "", "", "", "")
}

// ---------------------------------------------------------------------------
// collectLogRotationStatus / getServiceLogRotationStatus / GetLogRotationStatus
// ---------------------------------------------------------------------------

func TestUc4LogRotServiceStatus(t *testing.T) {
	w := uc4LogRotAgent()

	// Existing config file -> healthy status with modified timestamp.
	dir := t.TempDir()
	existing := filepath.Join(dir, "crowdsec")
	if err := os.WriteFile(existing, []byte("cfg"), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	st := w.getServiceLogRotationStatus("crowdsec", existing)
	if st["status"] != "healthy" {
		t.Errorf("expected healthy status, got %v", st["status"])
	}
	if _, ok := st["config_modified"]; !ok {
		t.Error("expected config_modified to be set for existing file")
	}

	// Non-existent config file -> error status.
	missing := filepath.Join(dir, "does-not-exist")
	stErr := w.getServiceLogRotationStatus("suricata", missing)
	if stErr["status"] != "error" {
		t.Errorf("expected error status for missing file, got %v", stErr["status"])
	}
	if _, ok := stErr["last_error"]; !ok {
		t.Error("expected last_error for missing file")
	}
}

func TestUc4LogRotCollectStatus(t *testing.T) {
	w := uc4LogRotAgent()
	// LogrotateDir may or may not contain crowdsec/suricata on the test host;
	// the call must simply return a non-nil map without panicking. Also cover
	// the public GetLogRotationStatus wrapper.
	if got := w.collectLogRotationStatus(); got == nil {
		t.Error("collectLogRotationStatus returned nil")
	}
	if got := w.GetLogRotationStatus(); got == nil {
		t.Error("GetLogRotationStatus returned nil")
	}
}
