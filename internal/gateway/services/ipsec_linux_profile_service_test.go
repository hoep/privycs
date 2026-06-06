package services

import (
	"strings"
	"testing"
)

func TestGenerateLinuxShellProfile(t *testing.T) {
	out, err := GenerateLinuxShellProfile(LinuxProfileParams{
		ConnectionName: "My VPN", ConnectionSafe: "My-VPN",
		RemoteAddress: "vpn.example.com", RemoteID: "server@example.com", LocalID: "client",
		PKCS12Password: "secret", CACertBase64: "Q0E=", PKCS12Base64: "UDEy",
		ServerNetworks: []string{"10.50.0.0/16"}, DNSServers: []string{"10.50.0.1"},
	})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	s := string(out)
	for _, want := range []string{"My VPN", "vpn.example.com", "server@example.com", "My-VPN-vpn-setup.sh", "10.50.0.0/16"} {
		if !strings.Contains(s, want) {
			t.Errorf("expected output to contain %q", want)
		}
	}
}

// Bypass networks -> the complement (CalculateExcludedAllowedIPs) becomes the
// tunnel remote_ts; the bypass net itself must NOT appear in remote_ts.
func TestGenerateLinuxShellProfile_BypassComplement(t *testing.T) {
	out, _ := GenerateLinuxShellProfile(LinuxProfileParams{
		ConnectionName: "x", ConnectionSafe: "x",
		BypassNetworks: []string{"192.168.0.0/16"},
	})
	if !strings.Contains(string(out), "::/0") {
		t.Errorf("dual-stack complement should include ::/0")
	}
}
