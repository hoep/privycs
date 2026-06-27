package main

// Coverage tests for system_updates_api.go.
//
// These tests deliberately avoid executing any real package-manager command.
// They exercise:
//   - the pure helpers (classifyOutputLine, getOSInfo, detectGatewayPackageManager),
//   - the constructor,
//   - the dispatch functions' "unknown package manager" error branches
//     (which return an error WITHOUT running any command),
//   - getGatewayUpgradeCommand's command-construction branches (build a
//     *exec.Cmd but never .Run() it, so nothing is executed),
//   - RegisterSystemUpdatesRoutes' invalid-router-type guard.
//
// HandleCheckUpdates / HandleUpgrade are NOT driven here because they invoke
// the host package manager (and httptest.Recorder is an http.Flusher, so
// HandleUpgrade would run a real upgrade). Helper / test names are prefixed
// suCov to keep them unique.

import (
	"testing"
)

// ===========================================================================
// Pure helpers
// ===========================================================================

func TestSuCovClassifyOutputLine(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"E: something failed":      "error",
		"this is an ERROR":         "error",
		"warning: deprecated":      "warning",
		"warn about it":            "warning",
		"Unpacking package foo":    "success",
		"Setting up bar":           "success",
		"installation complete":    "success",
		"done processing triggers": "success",
		"Reading package lists":    "info",
		"":                         "info",
	}
	for line, want := range cases {
		if got := classifyOutputLine(line); got != want {
			t.Errorf("classifyOutputLine(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestSuCovGetOSInfo(t *testing.T) {
	t.Parallel()
	// getOSInfo reads /etc/os-release on the test host; whatever the host
	// reports, it must return a non-empty string and never panic.
	if got := getOSInfo(); got == "" {
		t.Error("getOSInfo returned empty string")
	}
}

func TestSuCovDetectPackageManager(t *testing.T) {
	t.Parallel()
	// The detected value depends on the host but must be one of the known
	// constants (never an out-of-range value), and the call must not panic.
	pm := detectGatewayPackageManager()
	switch pm {
	case GatewayPMAPT, GatewayPMPacman, GatewayPMDNF, GatewayPMYUM,
		GatewayPMZypper, GatewayPMAPK, GatewayPMUnknown:
		// ok
	default:
		t.Errorf("unexpected package manager value: %q", pm)
	}
}

func TestSuCovNewHandler(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	h := NewSystemUpdatesAPIHandler(g)
	if h == nil || h.gateway != g {
		t.Fatal("constructor did not wire the gateway")
	}
}

// ===========================================================================
// Dispatch "unknown package manager" error branches.
// These return an error before running any command.
// ===========================================================================

func TestSuCovUpdateDatabase_Unknown_Error(t *testing.T) {
	t.Parallel()
	if err := updateGatewayPackageDatabase(GatewayPMUnknown); err == nil {
		t.Error("expected error for unknown package manager")
	}
}

func TestSuCovUpgradablePackages_Unknown_Error(t *testing.T) {
	t.Parallel()
	pkgs, err := getGatewayUpgradablePackages(GatewayPMUnknown)
	if err == nil {
		t.Error("expected error for unknown package manager")
	}
	if pkgs != nil {
		t.Errorf("expected nil packages, got %v", pkgs)
	}
}

func TestSuCovUpgradeCommand_Unknown_Error(t *testing.T) {
	t.Parallel()
	cmd, err := getGatewayUpgradeCommand(GatewayPMUnknown)
	if err == nil {
		t.Error("expected error for unknown package manager")
	}
	if cmd != nil {
		t.Errorf("expected nil cmd, got %v", cmd)
	}
}

// ===========================================================================
// getGatewayUpgradeCommand builds (but never runs) a *exec.Cmd per manager.
// ===========================================================================

func TestSuCovUpgradeCommand_BuildsPerManager(t *testing.T) {
	t.Parallel()
	for _, pm := range []GatewayPackageManager{
		GatewayPMAPT, GatewayPMPacman, GatewayPMDNF,
		GatewayPMYUM, GatewayPMZypper, GatewayPMAPK,
	} {
		cmd, err := getGatewayUpgradeCommand(pm)
		if err != nil {
			t.Errorf("%s: unexpected error %v", pm, err)
			continue
		}
		if cmd == nil || len(cmd.Args) == 0 {
			t.Errorf("%s: produced empty command", pm)
		}
	}
}

// ===========================================================================
// RegisterSystemUpdatesRoutes -- invalid router type guard (no panic, no-op)
// ===========================================================================

func TestSuCovRegisterRoutes_InvalidRouter(t *testing.T) {
	t.Parallel()
	h := NewSystemUpdatesAPIHandler(&Gateway{})
	// A plain int does not satisfy the expected HandleFunc interface, so the
	// type assertion fails and the function logs a warning and returns.
	h.RegisterSystemUpdatesRoutes(42, &AuthMiddleware{})
}

// NOTE: HandleCheckUpdates and HandleUpgrade are intentionally NOT exercised
// here: both invoke the host's real package manager (apt/dnf/...) once a valid
// PM is detected, and httptest.ResponseRecorder satisfies http.Flusher, so
// HandleUpgrade would actually run `apt-get upgrade`. Driving them would mutate
// the host, so they are left to integration tests with a mocked exec layer.
