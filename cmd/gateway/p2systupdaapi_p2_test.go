package main

// Coverage tests for system_updates_api.go (batch P2).
//
// detectGatewayPackageManager shells out only to exec.LookPath (no command
// execution), so it is safe to call directly. To exercise the "no supported
// package manager" branch deterministically (independent of what happens to
// be installed on the host running these tests), PATH is temporarily
// cleared with t.Setenv, which auto-restores it after the test -- this does
// not touch any real package manager or run any command.
//
// getGatewayUpgradablePackages is tested only on its GatewayPMUnknown
// branch, which returns before any exec.Command call.
//
// HandleCheckUpdates is exercised the same way: with PATH cleared, it hits
// the early "no supported package manager" 500 response before any package
// manager binary would be invoked.

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestP2SystUpdaApiDetectGatewayPackageManager_NoPathMeansUnknown(t *testing.T) {
	t.Setenv("PATH", "")

	if got := detectGatewayPackageManager(); got != GatewayPMUnknown {
		t.Errorf("expected GatewayPMUnknown with empty PATH, got %q", got)
	}
}

func TestP2SystUpdaApiDetectGatewayPackageManager_ReturnsKnownValue(t *testing.T) {
	got := detectGatewayPackageManager()
	switch got {
	case GatewayPMAPT, GatewayPMPacman, GatewayPMDNF, GatewayPMYUM, GatewayPMZypper, GatewayPMAPK, GatewayPMUnknown:
		// one of the defined constants -- expected.
	default:
		t.Errorf("detectGatewayPackageManager returned unexpected value %q", got)
	}
}

func TestP2SystUpdaApiGetGatewayUpgradablePackages_UnknownPM(t *testing.T) {
	pkgs, err := getGatewayUpgradablePackages(GatewayPMUnknown)
	if err == nil {
		t.Fatal("expected error for unsupported package manager")
	}
	if pkgs != nil {
		t.Errorf("expected nil packages on error, got %+v", pkgs)
	}
}

func TestP2SystUpdaApiHandleCheckUpdates_NoPackageManagerReturns500(t *testing.T) {
	t.Setenv("PATH", "")

	h := NewSystemUpdatesAPIHandler(&Gateway{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/check", nil)
	rec := httptest.NewRecorder()

	h.HandleCheckUpdates(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 when no supported package manager is found, got %d", rec.Code)
	}
}
