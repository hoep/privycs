package services

import (
	"strings"
	"testing"
)

// Full-tunnel render (no bypass): name + address substituted, non-empty.
func TestGenerateWindowsPowerShellProfile(t *testing.T) {
	out, err := GenerateWindowsPowerShellProfile(MobileProfileParams{
		ConnectionName: "Corp VPN", RemoteAddress: "vpn.example.com",
		CACertBase64: "Q0E=", PKCS12Base64: "UDEy", PKCS12Password: "pw",
		DNSServers: []string{"10.20.0.1"},
	})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	s := string(out)
	for _, want := range []string{"Corp VPN", "vpn.example.com"} {
		if !strings.Contains(s, want) {
			t.Errorf("expected output to contain %q", want)
		}
	}
	if len(s) == 0 {
		t.Error("empty output")
	}
}

// Bypass networks -> IPv4 complement + IPv6 2000::/3 carve; DNS gets a /32 host
// route (the template's split-tunnel route section is gated on BypassNetworks).
func TestGenerateWindowsPowerShellProfile_BypassSplitTunnel(t *testing.T) {
	out, _ := GenerateWindowsPowerShellProfile(MobileProfileParams{
		ConnectionName: "x", RemoteAddress: "h", CACertBase64: "Q0E=", PKCS12Base64: "UA==",
		BypassNetworks: []string{"192.168.0.0/16"},
		DNSServers:     []string{"10.0.0.53"},
	})
	s := string(out)
	if !strings.Contains(s, "10.0.0.53/32") {
		t.Errorf("DNS host route /32 expected")
	}
	if !strings.Contains(s, "2000::/3") {
		t.Errorf("IPv6 2000::/3 route expected (no IPv6 excludes)")
	}
}

// The SYSTEM-context re-launch wrapper (a2) must be present: when the helper
// runs the script as SYSTEM it re-runs itself as the interactive target user so
// the per-user VPN connection lands in the user's profile, not SYSTEM's.
func TestGenerateWindowsPowerShellProfile_RelaunchAsUserWrapper(t *testing.T) {
	out, err := GenerateWindowsPowerShellProfile(MobileProfileParams{
		ConnectionName: "Corp VPN", RemoteAddress: "vpn.example.com",
		CACertBase64: "Q0E=", PKCS12Base64: "UDEy", PKCS12Password: "pw",
	})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		"$env:PRIVYCS_TARGET_USER",   // target user passed by the client helper
		"IsSystem",                   // SYSTEM-context detection
		"New-ScheduledTaskPrincipal", // re-launch as the target user
		"-LogonType Interactive",     // in the user's session
		"$PSCommandPath",             // re-runs THIS script
		"exit 0",                     // short-circuit after a successful user run
	} {
		if !strings.Contains(s, want) {
			t.Errorf("relaunch wrapper missing %q", want)
		}
	}
	// The body must still be present (cert import + per-user connection).
	for _, want := range []string{"LocalMachine", "Add-VpnConnection"} {
		if !strings.Contains(s, want) {
			t.Errorf("script body missing %q after wrapper insertion", want)
		}
	}
}
