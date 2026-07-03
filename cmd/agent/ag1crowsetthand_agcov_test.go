package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/crowdsec_settings_handler.go
//
// updateCrowdSecProfiles is intentionally NOT exercised here: it hardcodes
// the real system path /etc/crowdsec/profiles.yaml (not injectable), and on
// a host where CrowdSec is actually installed (as this one is) that is live
// production configuration. handleCrowdSecSettingsUpdate's early-return
// branches below never reach it (missing ban_duration / CrowdSec not
// installed), so they stay fully safe regardless of host state.

// ---------------------------------------------------------------------------
// handleCrowdSecSettingsUpdate (PURE)
// ---------------------------------------------------------------------------

func TestAG1CrowSettHand_handleCrowdSecSettingsUpdate_MissingBanDuration(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// conn is nil, so sendCrowdSecSettingsUpdateResponse just logs and
	// returns; no panic is the success criterion.
	w.handleCrowdSecSettingsUpdate(map[string]interface{}{})
}

func TestAG1CrowSettHand_handleCrowdSecSettingsUpdate_NotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Force isCrowdSecInstalled() to false regardless of host state so the
	// function short-circuits before ever touching profiles.yaml.
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, forces "not installed" branch
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	w.handleCrowdSecSettingsUpdate(map[string]interface{}{
		"ban_duration":           "4h",
		"progressive_ban":        true,
		"progressive_multiplier": float64(2),
		"debug_mode":             false,
	})
}

// ---------------------------------------------------------------------------
// sendCrowdSecSettingsUpdateResponse (PURE) - nil conn branch
// ---------------------------------------------------------------------------

func TestAG1CrowSettHand_sendCrowdSecSettingsUpdateResponse_NilConn(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	w.sendCrowdSecSettingsUpdateResponse(true, "ok", "")
	w.sendCrowdSecSettingsUpdateResponse(false, "", "boom")
}

// ---------------------------------------------------------------------------
// reloadCrowdSecService (EXEC) - fully swappable via execCommand, no real
// system path involved (just systemctl reload/restart invocations).
// ---------------------------------------------------------------------------

func TestAG1CrowSettHand_reloadCrowdSecService_ReloadSucceeds(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, no-op success stub
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	if err := w.reloadCrowdSecService(); err != nil {
		t.Fatalf("expected reload to succeed, got %v", err)
	}
}

func TestAG1CrowSettHand_reloadCrowdSecService_ReloadFailsRestartFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, forces both reload and restart to fail
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	if err := w.reloadCrowdSecService(); err == nil {
		t.Fatalf("expected error when both reload and restart fail")
	}
}

func TestAG1CrowSettHand_reloadCrowdSecService_ReloadFailsRestartSucceeds(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "restart" {
				// #nosec G204 -- constant, no-op success stub
				return exec.Command("true")
			}
		}
		// reload always fails
		// #nosec G204 -- constant, forces reload failure
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	if err := w.reloadCrowdSecService(); err != nil {
		t.Fatalf("expected restart fallback to succeed, got %v", err)
	}
}
