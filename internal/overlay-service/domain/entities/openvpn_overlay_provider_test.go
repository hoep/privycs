package entities

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewOpenVPNOverlayProvider(t *testing.T) {
	t.Parallel()
	p, err := NewOpenVPNOverlayProvider("agent-1", "Mullvad", value_objects.Mullvad, value_objects.Certificate, "CA-PEM")
	if err != nil {
		t.Fatal(err)
	}
	if p.DefaultPort != 1301 || p.DefaultProtocol != "udp" || p.DefaultCipher != "AES-256-GCM" {
		t.Errorf("defaults wrong: port=%d proto=%s cipher=%s", p.DefaultPort, p.DefaultProtocol, p.DefaultCipher)
	}
	if !p.UseDCO {
		t.Error("DCO should default to true")
	}
	if !p.Enabled {
		t.Error("Enabled should default to true")
	}

	tests := []struct {
		name, agent, pname, ca string
		ptype                  value_objects.OpenVPNProviderType
		atype                  value_objects.OpenVPNAuthType
		expect                 string
	}{
		{"empty agent", "", "P", "ca", value_objects.Mullvad, value_objects.Certificate, "agent_id"},
		{"empty name", "a", "", "ca", value_objects.Mullvad, value_objects.Certificate, "name required"},
		{"bad name", "a", "@", "ca", value_objects.Mullvad, value_objects.Certificate, "invalid name format"},
		{"bad ptype", "a", "p", "ca", "x", value_objects.Certificate, "provider_type"},
		{"bad atype", "a", "p", "ca", value_objects.Mullvad, "x", "auth_type"},
		{"empty ca", "a", "p", "", value_objects.Mullvad, value_objects.Certificate, "ca_certificate"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOpenVPNOverlayProvider(tc.agent, tc.pname, tc.ptype, tc.atype, tc.ca)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err=%v want %q", err, tc.expect)
			}
		})
	}
}

func TestOpenVPNOverlayProvider_Validate(t *testing.T) {
	t.Parallel()
	cert := "client-cert"
	key := "encrypted-key"
	user := "alice"
	pw := "encrypted-pw"

	mk := func(modify func(*OpenVPNOverlayProvider)) *OpenVPNOverlayProvider {
		p := &OpenVPNOverlayProvider{
			AgentID:            "a",
			Name:               "P",
			ProviderType:       value_objects.Mullvad,
			AuthType:           value_objects.Certificate,
			CACertificate:      "ca",
			DefaultPort:        1194,
			DefaultProtocol:    "udp",
			ClientCertificate:  &cert,
			ClientKeyEncrypted: &key,
		}
		if modify != nil {
			modify(p)
		}
		return p
	}

	cases := map[string]struct {
		p   *OpenVPNOverlayProvider
		msg string
	}{
		"happy":       {mk(nil), ""},
		"empty agent": {mk(func(p *OpenVPNOverlayProvider) { p.AgentID = "" }), "agent_id"},
		"empty name":  {mk(func(p *OpenVPNOverlayProvider) { p.Name = "" }), "name required"},
		"bad name":    {mk(func(p *OpenVPNOverlayProvider) { p.Name = "@" }), "invalid name format"},
		"bad ptype":   {mk(func(p *OpenVPNOverlayProvider) { p.ProviderType = "x" }), "invalid OpenVPN provider type"},
		"bad atype":   {mk(func(p *OpenVPNOverlayProvider) { p.AuthType = "x" }), "invalid OpenVPN auth type"},
		"empty ca":    {mk(func(p *OpenVPNOverlayProvider) { p.CACertificate = "" }), "ca_certificate"},
		"cert auth no cert": {
			mk(func(p *OpenVPNOverlayProvider) { p.ClientCertificate = nil }),
			"client_certificate required",
		},
		"cert auth no key": {
			mk(func(p *OpenVPNOverlayProvider) { p.ClientKeyEncrypted = nil }),
			"client_key required",
		},
		"userpass missing user": {
			mk(func(p *OpenVPNOverlayProvider) {
				p.AuthType = value_objects.UserPass
				p.ClientCertificate = nil
				p.ClientKeyEncrypted = nil
			}),
			"auth_username",
		},
		"userpass missing pw": {
			mk(func(p *OpenVPNOverlayProvider) {
				p.AuthType = value_objects.UserPass
				p.ClientCertificate = nil
				p.ClientKeyEncrypted = nil
				p.AuthUsername = &user
			}),
			"auth_password",
		},
		"userpass full": {
			mk(func(p *OpenVPNOverlayProvider) {
				p.AuthType = value_objects.UserPass
				p.ClientCertificate = nil
				p.ClientKeyEncrypted = nil
				p.AuthUsername = &user
				p.AuthPasswordEncrypted = &pw
			}),
			"",
		},
		"bad tls dir": {
			mk(func(p *OpenVPNOverlayProvider) { d := 2; p.TLSAuthDirection = &d }),
			"tls_auth_direction",
		},
		"bad port":  {mk(func(p *OpenVPNOverlayProvider) { p.DefaultPort = 0 }), "default_port"},
		"bad proto": {mk(func(p *OpenVPNOverlayProvider) { p.DefaultProtocol = "sctp" }), "default_protocol"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err=%v want %q", err, tc.msg)
			}
		})
	}
}

func TestOpenVPNOverlayProvider_Setters(t *testing.T) {
	t.Parallel()
	p := &OpenVPNOverlayProvider{}
	p.SetDescription("my provider")
	if *p.Description != "my provider" {
		t.Error("description not stored")
	}

	if err := p.SetClientCertificate("cert", "key"); err != nil {
		t.Fatal(err)
	}
	if *p.ClientCertificate != "cert" || *p.ClientKeyEncrypted != "key" {
		t.Error("cert/key not stored")
	}
	if err := p.SetClientCertificate("", "k"); err == nil {
		t.Error("empty cert rejected")
	}
	if err := p.SetClientCertificate("c", ""); err == nil {
		t.Error("empty key rejected")
	}

	if err := p.SetUserPassAuth("u", "pw"); err != nil {
		t.Fatal(err)
	}
	if *p.AuthUsername != "u" || *p.AuthPasswordEncrypted != "pw" {
		t.Error("user/pass not stored")
	}
	if err := p.SetUserPassAuth("", "pw"); err == nil {
		t.Error("empty user rejected")
	}
	if err := p.SetUserPassAuth("u", ""); err == nil {
		t.Error("empty pw rejected")
	}

	if err := p.SetTLSAuth("tls-key", 1); err != nil {
		t.Fatal(err)
	}
	if *p.TLSAuthKey != "tls-key" || *p.TLSAuthDirection != 1 {
		t.Error("tls auth not stored")
	}
	if err := p.SetTLSAuth("", 0); err == nil {
		t.Error("empty key rejected")
	}
	if err := p.SetTLSAuth("k", 2); err == nil {
		t.Error("bad direction rejected")
	}

	if err := p.SetTLSCrypt("crypt-key"); err != nil {
		t.Fatal(err)
	}
	if *p.TLSCryptKey != "crypt-key" || p.TLSAuthKey != nil {
		t.Error("TLS-Crypt should clear TLS-Auth")
	}
	if err := p.SetTLSCrypt(""); err == nil {
		t.Error("empty key rejected")
	}

	if err := p.SetConnectionDefaults(443, "tcp", "AES-128-GCM", "SHA512"); err != nil {
		t.Fatal(err)
	}
	if p.DefaultPort != 443 || p.DefaultProtocol != "tcp" {
		t.Error("conn defaults not stored")
	}
	if err := p.SetConnectionDefaults(0, "tcp", "", ""); err == nil {
		t.Error("bad port rejected")
	}
	if err := p.SetConnectionDefaults(80, "icmp", "", ""); err == nil {
		t.Error("bad protocol rejected")
	}

	p.SetDCO(false)
	if p.UseDCO {
		t.Error("DCO should be false")
	}

	p.SetExtraOptions("mssfix 1400")
	if p.ExtraOptions == nil || *p.ExtraOptions != "mssfix 1400" {
		t.Error("extra options not stored")
	}
	p.SetExtraOptions("")
	if p.ExtraOptions != nil {
		t.Error("empty extra options should clear to nil")
	}
}

func TestOpenVPNOverlayProvider_Lifecycle(t *testing.T) {
	t.Parallel()
	p := &OpenVPNOverlayProvider{Enabled: false}
	p.Enable()
	if !p.IsActive() {
		t.Error("Enable should activate")
	}
	p.Disable()
	if p.IsActive() {
		t.Error("Disable should deactivate")
	}
}

func TestOpenVPNOverlayProvider_TLSPredicates(t *testing.T) {
	t.Parallel()
	auth := "tls-auth-key"
	crypt := "tls-crypt-key"

	p := &OpenVPNOverlayProvider{}
	if p.HasTLSSecurity() || p.UsesTLSCrypt() {
		t.Error("empty provider has no TLS security")
	}

	p.TLSAuthKey = &auth
	if !p.HasTLSSecurity() {
		t.Error("with TLSAuth, HasTLSSecurity true")
	}
	if p.UsesTLSCrypt() {
		t.Error("TLSAuth-only is not TLS-Crypt")
	}

	p2 := &OpenVPNOverlayProvider{TLSCryptKey: &crypt}
	if !p2.HasTLSSecurity() || !p2.UsesTLSCrypt() {
		t.Error("TLSCrypt config wrong")
	}
}
