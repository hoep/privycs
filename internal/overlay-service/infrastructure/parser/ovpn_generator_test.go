package parser

// Tests for ConfigGenerator (pure string-building from domain entities).
//
// We exercise:
//   - GenerateExitConfig with each auth-type / TLS-mode / DCO / extra-options /
//     server-IP-override branch and confirm the resulting config string
//     contains the expected directives plus a stable SHA-256 hash.
//   - GenerateAuthFile (trivial, but cheap to lock in)
//   - GenerateNamespaceStartScript / StopScript with both DCO toggle states.

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// minProvider returns a usable provider whose fields the generator reads.
// The test mutates fields as needed for each scenario.
func minProvider() *entities.OpenVPNOverlayProvider {
	return &entities.OpenVPNOverlayProvider{
		Name:            "test-provider",
		ProviderType:    value_objects.Mullvad,
		AuthType:        value_objects.Certificate,
		CACertificate:   "-----BEGIN CERTIFICATE-----\nfakeCA\n-----END CERTIFICATE-----",
		DefaultPort:     1194,
		DefaultProtocol: "udp",
		DefaultCipher:   "AES-256-GCM",
		DefaultAuth:     "SHA256",
	}
}

func minExit() *entities.OpenVPNOverlayExit {
	return &entities.OpenVPNOverlayExit{
		ExitName:       "exit-1",
		ServerHostname: "vpn.example.org",
		Port:           1301,
		Protocol:       "udp",
	}
}

func TestGenerateExitConfig_BasicCertAuth(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	p.ClientCertificate = strPtr("-----BEGIN CERTIFICATE-----\nclient\n-----END CERTIFICATE-----")
	cfg, hash, err := g.GenerateExitConfig(p, minExit(), "client-key-pem", "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg == "" {
		t.Fatal("empty config")
	}
	mustContain(t, cfg,
		"client", "pull", "dev tun", "remote vpn.example.org 1301 udp",
		"proto udp", "resolv-retry infinite", "cipher AES-256-GCM",
		"auth SHA256", "remote-cert-tls server", "tls-client",
		"<ca>", "<cert>", "<key>", "client-key-pem", "verb 3",
	)
	if strings.Contains(cfg, "auth-user-pass") {
		t.Error("cert-only auth must NOT request user/pass")
	}
	wantHash := fmt.Sprintf("%x", sha256.Sum256([]byte(cfg)))
	if hash != wantHash {
		t.Errorf("hash mismatch: got %s want %s", hash, wantHash)
	}
}

func TestGenerateExitConfig_UserPassAuth(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	p.AuthType = value_objects.UserPass
	cfg, _, err := g.GenerateExitConfig(p, minExit(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg, "auth-user-pass /etc/openvpn/overlays/auth.txt") {
		t.Error("user/pass auth path should include the auth-user-pass directive")
	}
	if strings.Contains(cfg, "<cert>") {
		t.Error("UserPass auth should not inline a client cert")
	}
}

func TestGenerateExitConfig_CertAndUserPass(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	p.AuthType = value_objects.CertificateUserPass
	p.ClientCertificate = strPtr("client cert pem")
	cfg, _, err := g.GenerateExitConfig(p, minExit(), "client-key", "pwd")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, cfg, "<cert>", "<key>", "auth-user-pass")
}

func TestGenerateExitConfig_ResolvedServerIPPreferred(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	e := minExit()
	e.ServerIP = strPtr("198.51.100.5")
	cfg, _, err := g.GenerateExitConfig(p, e, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// When ServerIP is resolved, BOTH the IP and the hostname are emitted
	// (IP first as primary, hostname as backup).
	if !strings.Contains(cfg, "remote 198.51.100.5 1301 udp") {
		t.Error("config should use resolved IP as primary remote")
	}
	if !strings.Contains(cfg, "remote vpn.example.org 1301 udp") {
		t.Error("config should still include hostname as backup remote")
	}
}

func TestGenerateExitConfig_PerExitCipherAndAuthOverride(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	e := minExit()
	e.Cipher = strPtr("AES-128-CBC")
	e.Auth = strPtr("SHA512")
	cfg, _, err := g.GenerateExitConfig(p, e, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg, "cipher AES-128-CBC") {
		t.Error("per-exit cipher override should win over provider default")
	}
	if !strings.Contains(cfg, "auth SHA512") {
		t.Error("per-exit auth override should win over provider default")
	}
}

func TestGenerateExitConfig_TLSCryptVsTLSAuth(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()

	// TLSCrypt takes precedence when both are set.
	p := minProvider()
	p.TLSCryptKey = strPtr("tlscrypt-key-blob")
	p.TLSAuthKey = strPtr("tlsauth-key-blob")
	cfg, _, _ := g.GenerateExitConfig(p, minExit(), "", "")
	if !strings.Contains(cfg, "<tls-crypt>") {
		t.Error("TLSCrypt should be emitted when set")
	}
	if strings.Contains(cfg, "<tls-auth>") {
		t.Error("TLSAuth should NOT be emitted when TLSCrypt is set (precedence)")
	}

	// TLSAuth only: emits tls-auth + key-direction.
	p2 := minProvider()
	p2.TLSAuthKey = strPtr("ta-key")
	p2.TLSAuthDirection = intPtr(1)
	cfg2, _, _ := g.GenerateExitConfig(p2, minExit(), "", "")
	if !strings.Contains(cfg2, "<tls-auth>") {
		t.Error("TLSAuth-only config should emit tls-auth block")
	}
	if !strings.Contains(cfg2, "key-direction 1") {
		t.Error("TLSAuth direction should be included when set")
	}
}

func TestGenerateExitConfig_ExtraOptionsInjected(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	p.ExtraOptions = strPtr("mssfix 1400\ntun-mtu 1500")
	cfg, _, _ := g.GenerateExitConfig(p, minExit(), "", "")
	if !strings.Contains(cfg, "mssfix 1400") || !strings.Contains(cfg, "tun-mtu 1500") {
		t.Error("provider ExtraOptions should be emitted verbatim into the config")
	}
}

func TestGenerateExitConfig_DCOEnabledMarkerInComment(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	p := minProvider()
	p.UseDCO = true
	cfg, _, _ := g.GenerateExitConfig(p, minExit(), "", "")
	if !strings.Contains(cfg, "data channel offload") {
		t.Error("DCO-enabled config should include the documentation comment")
	}
}

func TestGenerateAuthFile(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	got := g.GenerateAuthFile("alice", "s3cret")
	if got != "alice\ns3cret\n" {
		t.Errorf("auth file format wrong: %q", got)
	}
}

func TestGenerateNamespaceStartScript_DCOOn(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	s := g.GenerateNamespaceStartScript("ns-foo", "/etc/openvpn/foo.conf", true)
	mustContain(t, s,
		"#!/bin/bash", "set -e",
		`NAMESPACE="ns-foo"`,
		`CONFIG="/etc/openvpn/foo.conf"`,
		"ip netns list", "ip netns exec $NAMESPACE openvpn",
		"--daemon openvpn-$NAMESPACE",
	)
	if strings.Contains(s, "--disable-dco") {
		t.Error("DCO-on script must not include --disable-dco")
	}
}

func TestGenerateNamespaceStartScript_DCOOff(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	s := g.GenerateNamespaceStartScript("ns-foo", "/etc/openvpn/foo.conf", false)
	if !strings.Contains(s, "--disable-dco") {
		t.Error("DCO-off script must include --disable-dco")
	}
}

func TestGenerateNamespaceStopScript(t *testing.T) {
	t.Parallel()
	g := NewConfigGenerator()
	s := g.GenerateNamespaceStopScript("ns-foo")
	mustContain(t, s,
		"#!/bin/bash", "set -e",
		`NAMESPACE="ns-foo"`,
		`PIDFILE="/var/run/openvpn-$NAMESPACE.pid"`,
		"kill $PID", "kill -9 $PID",
		"rm -f $PIDFILE",
	)
}

// mustContain asserts every needle appears in haystack and fails fast.
func mustContain(t *testing.T, haystack string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(haystack, n) {
			t.Errorf("string is missing %q\n--- full output ---\n%s\n--- end ---", n, haystack)
		}
	}
}
