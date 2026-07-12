package main

// Unit tests for the shared OpenVPN CCD push defaults
// (cmd/gateway/openvpn_ccd_push_defaults.go).
//
// Both helpers are pure map transforms except for the one config read in
// applyOpenVPNCCDRedirectGateway. That read is made hermetic via the
// PRIVYCS_OPENVPN_SERVER_DIR seam (t.Setenv -> t.TempDir()), the same seam
// openvpn_clients_lifecycle_t12_test.go uses: an empty temp dir means the
// server .conf does not exist, which is exactly the remote-agent case (the
// gateway has no local copy of a clone's config).

import (
	"os"
	"path/filepath"
	"testing"
)

// ===========================================================================
// applyOpenVPNCCDRedirectGateway
// ===========================================================================

func TestApplyOpenVPNCCDRedirectGateway(t *testing.T) {
	tests := []struct {
		name string
		// confDirective, when non-empty, is written into the fixture
		// <iface>.conf as a push "..." line so the config-read branch hits.
		confDirective string
		role          string
		serverIPv6    string
		want          string // "" means the key must be absent
	}{
		{
			name:          "config hit wins over overlay default",
			confDirective: "redirect-gateway def1",
			role:          "overlay_clients",
			want:          "redirect-gateway def1",
		},
		{
			name:          "config hit applies to non-overlay role too",
			confDirective: "redirect-gateway def1 bypass-dhcp",
			role:          "server",
			want:          "redirect-gateway def1 bypass-dhcp",
		},
		{
			name: "overlay_clients v4 default when no config",
			role: "overlay_clients",
			want: "redirect-gateway def1 bypass-dhcp",
		},
		{
			name:       "overlay_clients with server_ipv6 gets ipv6 modifier",
			role:       "overlay_clients",
			serverIPv6: "fd00:dead:beef::1",
			want:       "redirect-gateway def1 ipv6 bypass-dhcp",
		},
		{
			// The remote-clone gap that is deliberately NOT widened: a
			// non-overlay role on an agent whose .conf the gateway cannot
			// read gets no redirect_gateway, preserving split-tunnel.
			name: "non-overlay role with no config leaves key absent",
			role: "server",
			want: "",
		},
		{
			name:       "empty server_ipv6 does not trigger ipv6 modifier",
			role:       "overlay_clients",
			serverIPv6: "",
			want:       "redirect-gateway def1 bypass-dhcp",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Setenv("PRIVYCS_OPENVPN_SERVER_DIR", tmpDir)
			ifaceName := "ovnTest0"
			if tc.confDirective != "" {
				content := "verb 3\npush \"" + tc.confDirective + "\"\n"
				if err := os.WriteFile(filepath.Join(tmpDir, ifaceName+".conf"), []byte(content), 0o600); err != nil {
					t.Fatalf("write fixture conf: %v", err)
				}
			}

			ccd := map[string]interface{}{}
			if tc.serverIPv6 != "" {
				ccd["server_ipv6"] = tc.serverIPv6
			}

			applyOpenVPNCCDRedirectGateway(ccd, ifaceName, tc.role)

			got, has := ccd["redirect_gateway"]
			if tc.want == "" {
				if has {
					t.Fatalf("redirect_gateway should be absent, got %q", got)
				}
				return
			}
			if !has {
				t.Fatalf("redirect_gateway missing, want %q", tc.want)
			}
			if got != tc.want {
				t.Fatalf("redirect_gateway = %q, want %q", got, tc.want)
			}
		})
	}
}

// ===========================================================================
// applyOpenVPNCCDOverlayPushRoutes
// ===========================================================================

func TestApplyOpenVPNCCDOverlayPushRoutes(t *testing.T) {
	tests := []struct {
		name            string
		role            string
		existing        string // client-level push_routes already in the CCD
		ifacePushRoutes string
		serverIPv6      string
		want            string // "" means the key must be absent
	}{
		{
			name:            "non-overlay role is untouched",
			role:            "server",
			ifacePushRoutes: "10.0.0.0/8",
			want:            "",
		},
		{
			name:            "client push_routes win over interface and default",
			role:            "overlay_clients",
			existing:        "192.168.5.0/24",
			ifacePushRoutes: "10.0.0.0/8",
			want:            "192.168.5.0/24",
		},
		{
			name:            "interface push_routes used when client has none",
			role:            "overlay_clients",
			ifacePushRoutes: "10.0.0.0/8,172.16.0.0/12",
			want:            "10.0.0.0/8,172.16.0.0/12",
		},
		{
			// The clone case: the row carries no push_routes, so without this
			// fallback the agent skips the whole push block (push-reset +
			// redirect-gateway) and the client keeps its LAN default route.
			name: "full-tunnel default when nothing is set",
			role: "overlay_clients",
			want: "0.0.0.0/1,128.0.0.0/1",
		},
		{
			name:       "full-tunnel default adds v6 catch-all on dual-stack",
			role:       "overlay_clients",
			serverIPv6: "fd00:dead:beef::1",
			want:       "0.0.0.0/1,128.0.0.0/1,::/1,8000::/1",
		},
		{
			name:     "empty client push_routes string falls through to default",
			role:     "overlay_clients",
			existing: "",
			want:     "0.0.0.0/1,128.0.0.0/1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ccd := map[string]interface{}{}
			if tc.existing != "" {
				ccd["push_routes"] = tc.existing
			}
			if tc.serverIPv6 != "" {
				ccd["server_ipv6"] = tc.serverIPv6
			}

			applyOpenVPNCCDOverlayPushRoutes(ccd, tc.role, tc.ifacePushRoutes)

			got, has := ccd["push_routes"]
			if tc.want == "" {
				if has {
					t.Fatalf("push_routes should be absent, got %q", got)
				}
				return
			}
			if !has {
				t.Fatalf("push_routes missing, want %q", tc.want)
			}
			if got != tc.want {
				t.Fatalf("push_routes = %q, want %q", got, tc.want)
			}
		})
	}
}

// The two helpers are order-dependent: both read ccd["server_ipv6"], which is
// only populated by the buildOpenVPNCCDIPv6Fields merge. This pins the
// combination a clone path produces for a dual-stack overlay client -- the
// exact CCD that was missing before the fix.
func TestApplyOpenVPNCCDDefaults_DualStackOverlayClone(t *testing.T) {
	t.Setenv("PRIVYCS_OPENVPN_SERVER_DIR", t.TempDir())

	// What a clone hands over: identity + IPv6 fields, no push_routes.
	ccd := map[string]interface{}{
		"interface_name": "ovnShield9",
		"client_name":    "client-clone",
		"assigned_ip":    "10.9.0.7",
		"server_ipv6":    "fd00:9::1",
	}

	applyOpenVPNCCDOverlayPushRoutes(ccd, "overlay_clients", "")
	applyOpenVPNCCDRedirectGateway(ccd, "ovnShield9", "overlay_clients")

	if got := ccd["push_routes"]; got != "0.0.0.0/1,128.0.0.0/1,::/1,8000::/1" {
		t.Fatalf("push_routes = %q", got)
	}
	if got := ccd["redirect_gateway"]; got != "redirect-gateway def1 ipv6 bypass-dhcp" {
		t.Fatalf("redirect_gateway = %q", got)
	}
}
