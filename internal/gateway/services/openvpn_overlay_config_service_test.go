package services

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func ptrStr(s string) *string { return &s }
func ptrInt(i int) *int       { return &i }

func baseExit() *entities.OpenVPNOverlayExit {
	var e entities.OpenVPNOverlayExit
	e.Protocol = "udp"
	e.ServerHostname = "vpn.example.com"
	e.Port = 1194
	return &e
}

func baseProvider() *entities.OpenVPNOverlayProvider {
	var p entities.OpenVPNOverlayProvider
	p.AuthType = value_objects.Certificate
	p.DefaultCipher = "AES-256-GCM"
	p.DefaultAuth = "SHA256"
	p.CACertificate = "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----"
	p.ClientCertificate = ptrStr("-----BEGIN CERTIFICATE-----\nCLIENT\n-----END CERTIFICATE-----")
	p.ClientKeyEncrypted = ptrStr("-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----")
	return &p
}

// Golden captured from the original cmd/gateway generateOpenVPNOverlayConfig
// (byte-identical body) for the certificate-auth case.
func TestBuildOpenVPNOverlayConfig_Golden(t *testing.T) {
	got := BuildOpenVPNOverlayConfig(baseExit(), baseProvider(),
		"-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----")
	want := "client\ndev tun\nproto udp\nremote vpn.example.com 1194\n" +
		"resolv-retry infinite\nnobind\nremote-cert-tls server\n" +
		"cipher AES-256-GCM\nauth SHA256\nverb 3\nmute 20\n" +
		"\n<ca>\n-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----\n</ca>\n" +
		"\n<cert>\n-----BEGIN CERTIFICATE-----\nCLIENT\n-----END CERTIFICATE-----\n</cert>\n" +
		"\n<key>\n-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----\n</key>\n"
	if got != want {
		t.Errorf("config mismatch:\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
}

func TestBuildOpenVPNOverlayConfig_Variants(t *testing.T) {
	t.Run("exit overrides cipher/auth", func(t *testing.T) {
		e := baseExit()
		e.Cipher = ptrStr("CHACHA20-POLY1305")
		e.Auth = ptrStr("SHA512")
		got := BuildOpenVPNOverlayConfig(e, baseProvider(), "k")
		if !strings.Contains(got, "cipher CHACHA20-POLY1305\n") || !strings.Contains(got, "auth SHA512\n") {
			t.Errorf("exit override not applied:\n%s", got)
		}
		if strings.Contains(got, "AES-256-GCM") || strings.Contains(got, "auth SHA256\n") {
			t.Errorf("provider default leaked despite override:\n%s", got)
		}
	})

	t.Run("DCO comment when UseDCO", func(t *testing.T) {
		p := baseProvider()
		p.UseDCO = true
		got := BuildOpenVPNOverlayConfig(baseExit(), p, "k")
		if !strings.Contains(got, "# Data Channel Offload enabled\n") {
			t.Errorf("DCO comment missing:\n%s", got)
		}
	})

	t.Run("auth-user-pass line for userpass auth", func(t *testing.T) {
		p := baseProvider()
		p.AuthType = value_objects.UserPass
		got := BuildOpenVPNOverlayConfig(baseExit(), p, "k")
		if !strings.Contains(got, "auth-user-pass /tmp/ovpn-auth.txt\n") {
			t.Errorf("auth-user-pass line missing:\n%s", got)
		}
	})

	t.Run("certificate auth omits auth-user-pass", func(t *testing.T) {
		got := BuildOpenVPNOverlayConfig(baseExit(), baseProvider(), "k")
		if strings.Contains(got, "auth-user-pass") {
			t.Errorf("certificate auth must NOT emit auth-user-pass:\n%s", got)
		}
	})

	t.Run("tls-crypt preferred over tls-auth", func(t *testing.T) {
		p := baseProvider()
		p.TLSCryptKey = ptrStr("CRYPTKEY")
		p.TLSAuthKey = ptrStr("AUTHKEY") // should be ignored when crypt present
		got := BuildOpenVPNOverlayConfig(baseExit(), p, "k")
		if !strings.Contains(got, "<tls-crypt>\nCRYPTKEY\n</tls-crypt>\n") {
			t.Errorf("tls-crypt block missing:\n%s", got)
		}
		if strings.Contains(got, "<tls-auth>") {
			t.Errorf("tls-auth must be omitted when tls-crypt present:\n%s", got)
		}
	})

	t.Run("tls-auth with key-direction", func(t *testing.T) {
		p := baseProvider()
		p.TLSAuthKey = ptrStr("AUTHKEY")
		p.TLSAuthDirection = ptrInt(1)
		got := BuildOpenVPNOverlayConfig(baseExit(), p, "k")
		if !strings.Contains(got, "<tls-auth>\nAUTHKEY\n</tls-auth>\nkey-direction 1\n") {
			t.Errorf("tls-auth + key-direction missing:\n%s", got)
		}
	})

	t.Run("empty CA omits ca block", func(t *testing.T) {
		p := baseProvider()
		p.CACertificate = ""
		got := BuildOpenVPNOverlayConfig(baseExit(), p, "k")
		if strings.Contains(got, "<ca>") {
			t.Errorf("empty CA must omit <ca> block:\n%s", got)
		}
	})

	t.Run("provider + exit extra options/config appended", func(t *testing.T) {
		p := baseProvider()
		p.ExtraOptions = ptrStr("mssfix 1400")
		e := baseExit()
		e.ExtraConfig = ptrStr("route 10.9.0.0 255.255.255.0")
		got := BuildOpenVPNOverlayConfig(e, p, "k")
		if !strings.Contains(got, "# Provider extra options\nmssfix 1400\n") {
			t.Errorf("provider extra options missing:\n%s", got)
		}
		if !strings.Contains(got, "# Exit-specific config\nroute 10.9.0.0 255.255.255.0\n") {
			t.Errorf("exit extra config missing:\n%s", got)
		}
	})
}
