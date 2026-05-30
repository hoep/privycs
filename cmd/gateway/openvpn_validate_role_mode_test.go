package main

// Coverage tests for validateOpenVPNRoleModeCombination (Phase F-174).
//
// Pin every branch: legacy InterfaceType path, Role+Mode required-
// together rule, role allow-list, mode allow-list, and the
// server/hybrid listen_port requirement.

import (
	"net/http"
	"strings"
	"testing"
)

// CONTRACT PIN: when only Role OR only Mode is provided, the
// handler returns 400 with a wording that lists "both" so the UI
// can highlight both fields.
func TestValidateOpenVPNRoleModeCombination_RoleAndModeRequiredTogether(t *testing.T) {
	t.Parallel()
	cases := []OpenVPNInterfaceCreateRequest{
		{InterfaceRole: "server", InterfaceMode: ""},
		{InterfaceRole: "", InterfaceMode: "hybrid"},
	}
	for _, req := range cases {
		code, msg := validateOpenVPNRoleModeCombination(req)
		if code != http.StatusBadRequest {
			t.Errorf("%+v: want 400, got %d", req, code)
		}
		if !strings.Contains(msg, "both interface_role and interface_mode") {
			t.Errorf("%+v: wording missing, got %q", req, msg)
		}
	}
}

// CONTRACT PIN: legacy clients pass only InterfaceType; the
// validator must accept {server, client, p2p} and reject everything
// else with a specific message naming the three legal values.
func TestValidateOpenVPNRoleModeCombination_LegacyInterfaceType(t *testing.T) {
	t.Parallel()
	for _, valid := range []string{"server", "client", "p2p"} {
		code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
			InterfaceType: valid,
		})
		if code != 0 {
			t.Errorf("legacy %q should pass, got code=%d", valid, code)
		}
	}
	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
		InterfaceType: "invalid",
	})
	if code != http.StatusBadRequest {
		t.Errorf("invalid legacy type: want 400, got %d", code)
	}
	if !strings.Contains(msg, "must be server, client, or p2p") {
		t.Errorf("legacy wording missing, got %q", msg)
	}
}

// CONTRACT PIN: Role must be one of 6 allowed values. Drift here
// would silently let new strings through that downstream consumers
// don't handle.
func TestValidateOpenVPNRoleModeCombination_RoleAllowList(t *testing.T) {
	t.Parallel()
	allowed := []string{"server", "client", "routing", "overlay", "overlay_providers", "overlay_clients"}
	for _, role := range allowed {
		code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
			InterfaceRole: role,
			InterfaceMode: "client", // bypasses listen_port check
		})
		if code != 0 {
			t.Errorf("role %q should pass, got code=%d", role, code)
		}
	}

	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
		InterfaceRole: "rogue-role",
		InterfaceMode: "client",
	})
	if code != http.StatusBadRequest {
		t.Errorf("unknown role: want 400, got %d", code)
	}
	if !strings.Contains(msg, "invalid interface_role") {
		t.Errorf("role wording missing, got %q", msg)
	}
}

// CONTRACT PIN: Mode must be one of 3 allowed values.
func TestValidateOpenVPNRoleModeCombination_ModeAllowList(t *testing.T) {
	t.Parallel()
	allowed := []struct {
		mode string
		port int
	}{
		{"server", 1194},
		{"client", 0},
		{"hybrid", 1194},
	}
	for _, c := range allowed {
		code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
			InterfaceRole: "server",
			InterfaceMode: c.mode,
			ListenPort:    c.port,
		})
		if code != 0 {
			t.Errorf("mode %q should pass, got code=%d", c.mode, code)
		}
	}

	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
		InterfaceRole: "server",
		InterfaceMode: "rogue-mode",
	})
	if code != http.StatusBadRequest {
		t.Errorf("unknown mode: want 400, got %d", code)
	}
	if !strings.Contains(msg, "invalid interface_mode") {
		t.Errorf("mode wording missing, got %q", msg)
	}
}

// CONTRACT PIN: server and hybrid modes require listen_port > 0.
// Client mode does NOT require it. The differentiation matters --
// a server with listen_port=0 would silently bind to ephemeral.
func TestValidateOpenVPNRoleModeCombination_ServerHybridRequireListenPort(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"server", "hybrid"} {
		code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
			InterfaceRole: "server",
			InterfaceMode: mode,
			ListenPort:    0,
		})
		if code != http.StatusBadRequest {
			t.Errorf("mode %q with port=0: want 400, got %d", mode, code)
		}
		if !strings.Contains(msg, "requires a valid listen_port") {
			t.Errorf("mode %q wording missing, got %q", mode, msg)
		}
	}

	// client mode: port=0 is fine.
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
		InterfaceRole: "client",
		InterfaceMode: "client",
		ListenPort:    0,
	})
	if code != 0 {
		t.Errorf("client mode with port=0 should pass, got %d", code)
	}
}
