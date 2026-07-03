package main

import (
	"testing"
)

// ============================================================================
// Coverage for cleanly-testable helpers in websocket_agent_openvpn.go.
// All tests exercise pure validators/formatters and the early-return
// validation branches of the command handlers (which return before any
// system command is executed). No root, WebSocket, or netns access required.
// ============================================================================

func TestUcAgWsOvpnIsValidInterfaceName(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple", "tun0", true},
		{"underscore", "ovpn_server", true},
		{"hyphen", "ovpn-1", true},
		{"mixed_case", "OpenVPN_Srv-2", true},
		{"empty", "", false},
		{"space", "tun 0", false},
		{"slash", "tun/0", false},
		{"dot", "tun.0", false},
		{"unicode", "täun", false},
		{"too_long", string(make([]byte, 65)), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isValidInterfaceName(tc.input); got != tc.want {
				t.Errorf("isValidInterfaceName(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}

	// Boundary: exactly 64 valid chars should pass.
	sixtyFour := ""
	for i := 0; i < 64; i++ {
		sixtyFour += "a"
	}
	if !isValidInterfaceName(sixtyFour) {
		t.Errorf("64-char valid name should pass")
	}
}

func TestUcAgWsOvpnGetNetworkFromCIDR(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		got, err := getNetworkFromCIDR("10.100.120.254/24")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10.100.120.0/24" {
			t.Errorf("got %q, want 10.100.120.0/24", got)
		}
	})

	t.Run("valid_already_network", func(t *testing.T) {
		got, err := getNetworkFromCIDR("192.168.0.0/16")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "192.168.0.0/16" {
			t.Errorf("got %q, want 192.168.0.0/16", got)
		}
	})

	t.Run("empty", func(t *testing.T) {
		if _, err := getNetworkFromCIDR(""); err == nil {
			t.Errorf("expected error for empty CIDR")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		if _, err := getNetworkFromCIDR("not-a-cidr"); err == nil {
			t.Errorf("expected error for invalid CIDR")
		}
	})

	t.Run("missing_mask", func(t *testing.T) {
		if _, err := getNetworkFromCIDR("10.0.0.1"); err == nil {
			t.Errorf("expected error for CIDR without mask")
		}
	})
}

func TestUcAgWsOvpnValidateOpenVPNRoleMode(t *testing.T) {
	t.Run("valid_server_server_with_port", func(t *testing.T) {
		args := map[string]interface{}{"listen_port": float64(1194)}
		if err := validateOpenVPNRoleMode("server", "server", args); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("valid_hybrid_with_port", func(t *testing.T) {
		args := map[string]interface{}{"port": float64(1195)}
		if err := validateOpenVPNRoleMode("overlay", "hybrid", args); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("valid_client_no_port", func(t *testing.T) {
		args := map[string]interface{}{}
		if err := validateOpenVPNRoleMode("routing", "client", args); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("invalid_role", func(t *testing.T) {
		if err := validateOpenVPNRoleMode("bogus", "server", map[string]interface{}{"port": float64(1194)}); err == nil {
			t.Errorf("expected error for invalid role")
		}
	})

	t.Run("invalid_mode", func(t *testing.T) {
		if err := validateOpenVPNRoleMode("server", "bogus", map[string]interface{}{"port": float64(1194)}); err == nil {
			t.Errorf("expected error for invalid mode")
		}
	})

	t.Run("server_missing_port", func(t *testing.T) {
		if err := validateOpenVPNRoleMode("server", "server", map[string]interface{}{}); err == nil {
			t.Errorf("expected error for server mode without listen_port")
		}
	})

	t.Run("server_zero_port", func(t *testing.T) {
		if err := validateOpenVPNRoleMode("server", "server", map[string]interface{}{"port": float64(0)}); err == nil {
			t.Errorf("expected error for server mode with zero port")
		}
	})

	t.Run("client_with_port", func(t *testing.T) {
		if err := validateOpenVPNRoleMode("routing", "client", map[string]interface{}{"port": float64(1194)}); err == nil {
			t.Errorf("expected error for client mode with listen_port")
		}
	})
}

// ---------------------------------------------------------------------------
// Command handlers: missing interface_name early-return branch. These return
// before any system command runs, so they are safe to invoke directly.
// ---------------------------------------------------------------------------

func TestUcAgWsOvpnCommandsRequireInterfaceName(t *testing.T) {
	w := &WebSocketAgent{}
	empty := map[string]interface{}{}

	type handler struct {
		name string
		fn   func(map[string]interface{}) *CommandResult
	}
	handlers := []handler{
		{"create", w.createOpenVPNInterfaceCommand},
		{"update", w.updateOpenVPNInterfaceCommand},
		{"delete", w.deleteOpenVPNInterfaceCommand},
		{"start", w.startOpenVPNInterfaceCommand},
		{"stop", w.stopOpenVPNInterfaceCommand},
		{"restart", w.restartOpenVPNInterfaceCommand},
		{"reload", w.reloadOpenVPNInterfaceCommand},
		{"status", w.getOpenVPNStatusCommand},
		{"autostart", w.setOpenVPNAutostartCommand},
		{"pkidata", w.getOpenVPNPKIDataCommand},
	}

	for _, h := range handlers {
		t.Run(h.name, func(t *testing.T) {
			res := h.fn(empty)
			if res == nil {
				t.Fatalf("%s: nil result", h.name)
			}
			if res.Success {
				t.Errorf("%s: expected Success=false for missing interface_name", h.name)
			}
			if res.Error != "interface_name is required" {
				t.Errorf("%s: got error %q, want %q", h.name, res.Error, "interface_name is required")
			}
		})
	}
}

func TestUcAgWsOvpnCreateInvalidInterfaceName(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name": "bad name/with slash",
	})
	if res == nil || res.Success {
		t.Fatalf("expected failure for invalid interface name, got %+v", res)
	}
	if res.Error == "" {
		t.Errorf("expected non-empty error for invalid interface name")
	}
}

func TestUcAgWsOvpnSetAutostartRequiresBool(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setOpenVPNAutostartCommand(map[string]interface{}{
		"interface_name": "tun0",
		// autostart deliberately omitted
	})
	if res == nil || res.Success {
		t.Fatalf("expected failure when autostart bool missing, got %+v", res)
	}
	if res.Error != "autostart (boolean) is required" {
		t.Errorf("got error %q, want %q", res.Error, "autostart (boolean) is required")
	}
}

// sendOpenVPNActivityEvent must be a safe no-op when no WebSocket connection
// is present (w.conn == nil) rather than panicking.
func TestUcAgWsOvpnSendActivityEventNilConn(t *testing.T) {
	w := &WebSocketAgent{}
	// Should return early without panic.
	w.sendOpenVPNActivityEvent("openvpn_started", "tun0", map[string]interface{}{
		"protocol": "openvpn",
	})
	w.sendOpenVPNActivityEvent("openvpn_stopped", "tun0", nil)
}
