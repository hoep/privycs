package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/crowdsec_whitelist_handler.go
//
// Process-global var swaps (execCommand, writeFileWithSudo) are used, therefore
// NEVER t.Parallel() and ALWAYS restore via t.Cleanup. Background goroutines /
// tickers are never started here.
// ============================================================================

func uc8CrowdWlNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{AgentID: "uc8-agent-1"},
		conn:   nil,
		// sendWhitelistSyncResponseToGateway now enqueues via sendMessage ->
		// prioritySendCh (the serialized writerLoop path) instead of writing
		// w.conn directly, so the test agent needs a buffered priority channel
		// for the enqueue to succeed (a nil channel makes sendMessage return
		// "priority send channel full").
		prioritySendCh: make(chan []byte, 200),
	}
}

// ---------------------------------------------------------------------------
// parseWhitelistSyncCommand
// ---------------------------------------------------------------------------

func TestUc8CrowdWlParseSyncCommand_WithSyncID(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	data := map[string]interface{}{
		"command": "sync",
		"sync_id": "sync-abc",
		"entries": []interface{}{
			map[string]interface{}{
				"id":            float64(1),
				"agent_id":      "uc8-agent-1",
				"ip_address":    "10.0.0.1/32",
				"cidr_notation": "10.0.0.1/32",
				"is_active":     true,
			},
		},
	}
	cmd, err := agent.parseWhitelistSyncCommand(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cmd.SyncID != "sync-abc" {
		t.Fatalf("expected sync_id preserved, got %q", cmd.SyncID)
	}
	if len(cmd.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(cmd.Entries))
	}
	if cmd.Entries[0].CIDRNotation != "10.0.0.1/32" {
		t.Fatalf("unexpected cidr: %q", cmd.Entries[0].CIDRNotation)
	}
}

func TestUc8CrowdWlParseSyncCommand_GeneratesSyncID(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	data := map[string]interface{}{
		"command": "sync",
		"entries": []interface{}{},
	}
	cmd, err := agent.parseWhitelistSyncCommand(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(cmd.SyncID, "sync-") {
		t.Fatalf("expected generated sync id prefix, got %q", cmd.SyncID)
	}
}

func TestUc8CrowdWlParseSyncCommand_MarshalError(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	// A channel value cannot be JSON-marshalled -> exercises the marshal error branch.
	data := map[string]interface{}{
		"entries": make(chan int),
	}
	if _, err := agent.parseWhitelistSyncCommand(data); err == nil {
		t.Fatalf("expected marshal error, got nil")
	}
}

func TestUc8CrowdWlParseSyncCommand_UnmarshalError(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	// entries as a string re-marshals fine but fails to unmarshal into []WhitelistEntry.
	data := map[string]interface{}{
		"entries": "not-an-array",
	}
	if _, err := agent.parseWhitelistSyncCommand(data); err == nil {
		t.Fatalf("expected unmarshal error, got nil")
	}
}

// ---------------------------------------------------------------------------
// sendWhitelistSyncResponseToGateway / sendWhitelistSyncResponse
// ---------------------------------------------------------------------------

func TestUc8CrowdWlSendResponseToGateway_NilConn(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	resp := WhitelistSyncResponse{
		AgentID:        "uc8-agent-1",
		SyncID:         "sync-1",
		Success:        true,
		EntriesWritten: 3,
		ParserLoaded:   true,
		ParserName:     "parser.yaml",
	}
	if err := agent.sendWhitelistSyncResponseToGateway(resp); err != nil {
		t.Fatalf("expected nil error with nil conn, got %v", err)
	}
}

func TestUc8CrowdWlSendResponseToGateway_WithError(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	msg := "boom"
	resp := WhitelistSyncResponse{
		AgentID: "uc8-agent-1",
		SyncID:  "sync-2",
		Success: false,
		Error:   &msg,
	}
	if err := agent.sendWhitelistSyncResponseToGateway(resp); err != nil {
		t.Fatalf("expected nil error with nil conn, got %v", err)
	}
}

func TestUc8CrowdWlSendResponse_SuccessAndFailure(t *testing.T) {
	agent := uc8CrowdWlNewAgent()

	// Success path.
	agent.sendWhitelistSyncResponse(&syncResponseParams{
		syncID:         "s-ok",
		success:        true,
		entriesWritten: 2,
		parserLoaded:   true,
		parserName:     "p.yaml",
	})

	// Failure path with error message set.
	agent.sendWhitelistSyncResponse(&syncResponseParams{
		syncID:   "s-fail",
		success:  false,
		errorMsg: "write failed",
	})
	// No panic and no observable state; nil conn keeps this a no-op send.
}

// ---------------------------------------------------------------------------
// isSuricataInstalled
// ---------------------------------------------------------------------------

func TestUc8CrowdWlIsSuricataInstalled_WhichFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
	agent := uc8CrowdWlNewAgent()
	if agent.isSuricataInstalled() {
		t.Fatalf("expected false when which fails")
	}
}

func TestUc8CrowdWlIsSuricataInstalled_ServiceListed(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch name {
		case "which":
			return exec.Command("true")
		case "systemctl":
			return exec.Command("printf", "%s", "suricata.service enabled\n")
		default:
			return exec.Command("true")
		}
	}
	agent := uc8CrowdWlNewAgent()
	if !agent.isSuricataInstalled() {
		t.Fatalf("expected true when suricata.service is listed")
	}
}

func TestUc8CrowdWlIsSuricataInstalled_ServiceNotListed(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch name {
		case "which":
			return exec.Command("true")
		case "systemctl":
			return exec.Command("printf", "%s", "0 unit files listed\n")
		default:
			return exec.Command("true")
		}
	}
	agent := uc8CrowdWlNewAgent()
	if agent.isSuricataInstalled() {
		t.Fatalf("expected false when suricata.service not listed")
	}
}

func TestUc8CrowdWlIsSuricataInstalled_SystemctlFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch name {
		case "which":
			return exec.Command("true")
		case "systemctl":
			return exec.Command("false")
		default:
			return exec.Command("true")
		}
	}
	agent := uc8CrowdWlNewAgent()
	if agent.isSuricataInstalled() {
		t.Fatalf("expected false when systemctl fails")
	}
}

// ---------------------------------------------------------------------------
// syncWhitelistToBouncerExcludeCIDRs
// ---------------------------------------------------------------------------

const uc8CrowdWlBouncerConfig = `mode: iptables
update_frequency: 10s
deny_action: DROP
deny_log: false
log_mode: file
`

const uc8CrowdWlBouncerConfigWithExisting = `mode: iptables
deny_action: DROP
deny_log: false
# Privycs managed bouncer whitelist
exclude_cidrs:
  - "9.9.9.9/32"
log_mode: file
`

// uc8CrowdWlBouncerMock returns an execCommand replacement that serves catOut
// for "cat" and succeeds for mv/systemctl.
func uc8CrowdWlBouncerMock(catOut string, catFail bool) func(string, ...string) *exec.Cmd {
	return func(name string, args ...string) *exec.Cmd {
		switch name {
		case "cat":
			if catFail {
				return exec.Command("false")
			}
			return exec.Command("printf", "%s", catOut)
		default:
			return exec.Command("true")
		}
	}
}

func TestUc8CrowdWlBouncerSync_NoCIDRs(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	// Entries with neither CIDRNotation nor IPAddress => nothing to sync => nil.
	err := agent.syncWhitelistToBouncerExcludeCIDRs([]WhitelistEntry{{ID: 1}})
	if err != nil {
		t.Fatalf("expected nil for empty cidrs, got %v", err)
	}
}

func TestUc8CrowdWlBouncerSync_CatFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = uc8CrowdWlBouncerMock("", true)

	agent := uc8CrowdWlNewAgent()
	err := agent.syncWhitelistToBouncerExcludeCIDRs([]WhitelistEntry{{CIDRNotation: "10.0.0.0/24"}})
	if err == nil {
		t.Fatalf("expected error when cat fails")
	}
}

func TestUc8CrowdWlBouncerSync_NoInsertionPoint(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Config lacks both deny_log and deny_action.
	execCommand = uc8CrowdWlBouncerMock("mode: iptables\nlog_mode: file\n", false)

	agent := uc8CrowdWlNewAgent()
	err := agent.syncWhitelistToBouncerExcludeCIDRs([]WhitelistEntry{{CIDRNotation: "10.0.0.0/24"}})
	if err == nil || !strings.Contains(err.Error(), "insertion point") {
		t.Fatalf("expected insertion point error, got %v", err)
	}
}

func TestUc8CrowdWlBouncerSync_HappyPath(t *testing.T) {
	origExec := execCommand
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		writeFileWithSudo = origWrite
	})
	execCommand = uc8CrowdWlBouncerMock(uc8CrowdWlBouncerConfig, false)

	var wroteContent string
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		wroteContent = string(data)
		return nil
	}

	agent := uc8CrowdWlNewAgent()
	entries := []WhitelistEntry{
		{CIDRNotation: "10.0.0.0/24"},
		{IPAddress: "192.168.1.5/32"}, // falls back to IPAddress
	}
	if err := agent.syncWhitelistToBouncerExcludeCIDRs(entries); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(wroteContent, "exclude_cidrs:") {
		t.Fatalf("written config missing exclude_cidrs block: %q", wroteContent)
	}
	if !strings.Contains(wroteContent, "10.0.0.0/24") || !strings.Contains(wroteContent, "192.168.1.5/32") {
		t.Fatalf("written config missing cidrs: %q", wroteContent)
	}
}

func TestUc8CrowdWlBouncerSync_ReplacesExistingBlock(t *testing.T) {
	origExec := execCommand
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		writeFileWithSudo = origWrite
	})
	execCommand = uc8CrowdWlBouncerMock(uc8CrowdWlBouncerConfigWithExisting, false)

	var wroteContent string
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		wroteContent = string(data)
		return nil
	}

	agent := uc8CrowdWlNewAgent()
	if err := agent.syncWhitelistToBouncerExcludeCIDRs([]WhitelistEntry{{CIDRNotation: "10.1.0.0/16"}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(wroteContent, "9.9.9.9/32") {
		t.Fatalf("stale exclude_cidrs entry not removed: %q", wroteContent)
	}
	if !strings.Contains(wroteContent, "10.1.0.0/16") {
		t.Fatalf("new cidr not present: %q", wroteContent)
	}
}

func TestUc8CrowdWlBouncerSync_WriteFails(t *testing.T) {
	origExec := execCommand
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		writeFileWithSudo = origWrite
	})
	execCommand = uc8CrowdWlBouncerMock(uc8CrowdWlBouncerConfig, false)
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return os.ErrPermission
	}

	agent := uc8CrowdWlNewAgent()
	err := agent.syncWhitelistToBouncerExcludeCIDRs([]WhitelistEntry{{CIDRNotation: "10.0.0.0/24"}})
	if err == nil || !strings.Contains(err.Error(), "temp file") {
		t.Fatalf("expected temp file write error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// syncWhitelistToSuricata
// ---------------------------------------------------------------------------

func TestUc8CrowdWlSyncSuricata_NoEntries(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	hn, err := agent.syncWhitelistToSuricata(nil)
	if err != nil {
		t.Fatalf("expected nil for no entries, got %v", err)
	}
	if hn != "" {
		t.Fatalf("expected empty HOME_NET for no entries, got %q", hn)
	}
}

func TestUc8CrowdWlSyncSuricata_NoValidCIDR(t *testing.T) {
	agent := uc8CrowdWlNewAgent()
	// Entries present but none carry a CIDRNotation => "no valid CIDR" error.
	_, err := agent.syncWhitelistToSuricata([]WhitelistEntry{{IPAddress: "1.2.3.4/32"}})
	if err == nil || !strings.Contains(err.Error(), "no valid CIDR") {
		t.Fatalf("expected no valid CIDR error, got %v", err)
	}
}

func TestUc8CrowdWlSyncSuricata_WithCIDR(t *testing.T) {
	// Exercises the CIDR-join + updateSuricataHomeNet call. On a host WITHOUT a
	// real suricata.yaml this returns an error; on a host that HAS one (a live
	// VPN/dev box) the unmocked path would rewrite the real config via `tee` and
	// restart the real suricata service (~90s + side effects). Swap execCommand
	// to an inert stub so the write/reload commands are no-ops: the test stays
	// fast and hermetic, and we only assert it completes without panicking.
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }

	agent := uc8CrowdWlNewAgent()
	// updateSuricataHomeNet reads/writes the real suricata.yaml, which is absent in
	// the test env, so this returns an error and an empty HOME_NET -- we only assert
	// it completes without panicking (the real effective-HOME_NET reporting is
	// exercised end-to-end on a live box).
	_, _ = agent.syncWhitelistToSuricata([]WhitelistEntry{
		{CIDRNotation: "10.0.0.0/24"},
		{CIDRNotation: "192.168.0.0/16"},
	})
}
