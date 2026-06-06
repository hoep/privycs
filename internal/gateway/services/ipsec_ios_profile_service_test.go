package services

import (
	"strings"
	"testing"
)

func TestGenerateIOSMobileConfig(t *testing.T) {
	out, err := GenerateIOSMobileConfig(MobileProfileParams{
		ConnectionName: "Corp VPN", ProfileDisplayName: "Corp VPN", RemoteAddress: "vpn.example.com",
		RemoteID: "vpn.example.com", LocalID: "client@example.com",
		CACertBase64: "Q0E=", PKCS12Base64: "UDEy", PKCS12Password: "pw",
		CertKeyType: "RSA", DNSServers: []string{"10.0.0.53"},
	}, "Example Root CA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	s := string(out)
	for _, want := range []string{"<?xml", "</plist>", "Corp VPN", "vpn.example.com", "Example Root CA"} {
		if !strings.Contains(s, want) {
			t.Errorf("expected output to contain %q", want)
		}
	}
}

// Deterministic v5 UUIDs: same connection name -> byte-identical output (so iOS
// replaces the profile instead of duplicating it).
func TestGenerateIOSMobileConfig_Deterministic(t *testing.T) {
	p := MobileProfileParams{ConnectionName: "Same", RemoteAddress: "h", RemoteID: "h", LocalID: "c", CACertBase64: "Q0E=", PKCS12Base64: "UA=="}
	a, _ := GenerateIOSMobileConfig(p, "CA")
	b, _ := GenerateIOSMobileConfig(p, "CA")
	if string(a) != string(b) {
		t.Error("same input must produce identical output (deterministic v5 UUIDs)")
	}
}
