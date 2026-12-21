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
	// OpenVPN interfaces are servers only (client/p2p had no client side).
	for _, valid := range []string{"server"} {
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
	if !strings.Contains(msg, "must be of type server") {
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
			InterfaceMode: "server",
			ListenPort:    1194,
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
	if !strings.Contains(msg, "support only interface_mode") {
		t.Errorf("mode wording missing, got %q", msg)
	}
}

// CONTRACT PIN: server mode requires listen_port > 0 -- a server with
// listen_port=0 would silently bind to ephemeral.
func TestValidateOpenVPNRoleModeCombination_ServerRequiresListenPort(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"server"} {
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
}

// Client and hybrid mode are rejected for OpenVPN interfaces; the message
// points to OpenVPN exits.
func TestValidateOpenVPNRoleModeCombination_ServerModeOnly(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"client", "hybrid"} {
		code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{
			InterfaceRole: "server", InterfaceMode: mode, ListenPort: 1194,
		})
		if code != http.StatusBadRequest || !strings.Contains(msg, "OpenVPN exit") {
			t.Errorf("mode %q: want 400 pointing to OpenVPN exits, got %d %q", mode, code, msg)
		}
	}
	for _, legacy := range []string{"client", "p2p"} {
		if code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceType: legacy}); code != http.StatusBadRequest {
			t.Errorf("legacy type %q: want 400, got %d", legacy, code)
		}
	}
}
