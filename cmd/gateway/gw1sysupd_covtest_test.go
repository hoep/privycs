package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// Gw1SysUpdTestNewHandler verifies the constructor wires the gateway pointer.
func TestGw1SysUpdNewHandler(t *testing.T) {
	gw := &Gateway{}
	h := NewSystemUpdatesAPIHandler(gw)
	if h == nil {
		t.Fatal("NewSystemUpdatesAPIHandler returned nil")
	}
	if h.gateway != gw {
		t.Fatal("handler did not retain the provided gateway pointer")
	}
}

// Gw1SysUpdTestClassifyOutputLine exercises every classification branch.
func TestGw1SysUpdClassifyOutputLine(t *testing.T) {
	cases := []struct {
		line string
		want string
	}{
		{"E: some ERROR occurred", "error"},
		{"the operation failed badly", "error"},
		{"this is a WARNING message", "warning"},
		{"warn: low disk", "warning"},
		{"Unpacking new package", "success"},
		{"Setting up package ...", "success"},
		{"job done", "success"},
		{"upgrade complete", "success"},
		{"Reading package lists", "info"},
		{"", "info"},
	}
	for _, tc := range cases {
		if got := classifyOutputLine(tc.line); got != tc.want {
			t.Errorf("classifyOutputLine(%q) = %q, want %q", tc.line, got, tc.want)
		}
	}
}

// Gw1SysUpdTestClassifyPrecedence confirms error wins over warning/success.
func TestGw1SysUpdClassifyPrecedence(t *testing.T) {
	// contains both "error" and "warning" and "done" -> error must win
	if got := classifyOutputLine("error: warning done"); got != "error" {
		t.Errorf("expected error precedence, got %q", got)
	}
	// contains "warning" and "done" -> warning wins over success
	if got := classifyOutputLine("warning: unpacking done"); got != "warning" {
		t.Errorf("expected warning precedence over success, got %q", got)
	}
}

// Gw1SysUpdTestGetOSInfo just ensures a non-empty string is returned.
func TestGw1SysUpdGetOSInfo(t *testing.T) {
	info := getOSInfo()
	if info == "" {
		t.Fatal("getOSInfo returned empty string")
	}
}

// Gw1SysUpdTestDetectPackageManager ensures detection returns a known enum value.
func TestGw1SysUpdDetectPackageManager(t *testing.T) {
	pm := detectGatewayPackageManager()
	switch pm {
	case GatewayPMAPT, GatewayPMPacman, GatewayPMDNF, GatewayPMYUM,
		GatewayPMZypper, GatewayPMAPK, GatewayPMUnknown:
		// acceptable
	default:
		t.Fatalf("detectGatewayPackageManager returned unexpected value %q", pm)
	}
}

// Gw1SysUpdTestUpgradeCommandKnownPMs verifies the command builder for each PM.
func TestGw1SysUpdUpgradeCommandKnownPMs(t *testing.T) {
	cases := []struct {
		pm       GatewayPackageManager
		wantTool string
	}{
		{GatewayPMAPT, "apt-get"},
		{GatewayPMPacman, "pacman"},
		{GatewayPMDNF, "dnf"},
		{GatewayPMYUM, "yum"},
		{GatewayPMZypper, "zypper"},
		{GatewayPMAPK, "apk"},
	}
	for _, tc := range cases {
		cmd, err := getGatewayUpgradeCommand(tc.pm)
		if err != nil {
			t.Errorf("getGatewayUpgradeCommand(%q) unexpected error: %v", tc.pm, err)
			continue
		}
		if cmd == nil {
			t.Errorf("getGatewayUpgradeCommand(%q) returned nil cmd", tc.pm)
			continue
		}
		joined := strings.Join(cmd.Args, " ")
		if !strings.Contains(joined, tc.wantTool) {
			t.Errorf("getGatewayUpgradeCommand(%q) args %q missing tool %q", tc.pm, joined, tc.wantTool)
		}
		if len(cmd.Args) == 0 || cmd.Args[0] != "sudo" {
			t.Errorf("getGatewayUpgradeCommand(%q) expected sudo prefix, got %v", tc.pm, cmd.Args)
		}
	}
}

// Gw1SysUpdTestUpgradeCommandUnknown verifies the error path for an unknown PM.
func TestGw1SysUpdUpgradeCommandUnknown(t *testing.T) {
	cmd, err := getGatewayUpgradeCommand(GatewayPMUnknown)
	if err == nil {
		t.Fatal("expected error for unknown package manager")
	}
	if cmd != nil {
		t.Fatal("expected nil cmd for unknown package manager")
	}
}

// Gw1SysUpdTestUpgradablePackagesUnknown verifies the error path for an unknown PM.
func TestGw1SysUpdUpgradablePackagesUnknown(t *testing.T) {
	pkgs, err := getGatewayUpgradablePackages(GatewayPMUnknown)
	if err == nil {
		t.Fatal("expected error for unknown package manager")
	}
	if pkgs != nil {
		t.Fatal("expected nil packages for unknown package manager")
	}
}

// Gw1SysUpdTestUpdatePackageDatabaseUnknown verifies the default error branch.
// Only the unknown PM is tested so no real package-manager command is executed.
func TestGw1SysUpdUpdatePackageDatabaseUnknown(t *testing.T) {
	if err := updateGatewayPackageDatabase(GatewayPMUnknown); err == nil {
		t.Fatal("expected error for unknown package manager")
	}
}

// Gw1SysUpdTestSendStreamLine verifies the streaming line JSON shape.
func TestGw1SysUpdSendStreamLine(t *testing.T) {
	rec := httptest.NewRecorder()
	sendStreamLine(rec, rec, "info", "hello world")

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode stream line: %v", err)
	}
	if got["line"] != "hello world" {
		t.Errorf("line = %v, want %q", got["line"], "hello world")
	}
	if got["type"] != "info" {
		t.Errorf("type = %v, want %q", got["type"], "info")
	}
	if _, ok := got["timestamp"]; !ok {
		t.Error("missing timestamp field")
	}
}

// Gw1SysUpdTestSendStreamComplete verifies the completion JSON shape.
func TestGw1SysUpdSendStreamComplete(t *testing.T) {
	rec := httptest.NewRecorder()
	sendStreamComplete(rec, rec, false, "boom")

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode stream complete: %v", err)
	}
	if got["complete"] != true {
		t.Errorf("complete = %v, want true", got["complete"])
	}
	if got["success"] != false {
		t.Errorf("success = %v, want false", got["success"])
	}
	if got["error"] != "boom" {
		t.Errorf("error = %v, want %q", got["error"], "boom")
	}
}

// Gw1SysUpdTestRegisterRoutesInvalidRouter verifies the guard for a router
// type that does not satisfy the expected mux interface (returns early, no panic).
func TestGw1SysUpdRegisterRoutesInvalidRouter(t *testing.T) {
	h := NewSystemUpdatesAPIHandler(&Gateway{})
	// Pass a plain string as the router: the type assertion fails and the
	// method logs a warning and returns without touching authMiddleware.
	h.RegisterSystemUpdatesRoutes("not-a-router", nil)
}
