package main

import (
	"testing"
)

// A full, valid Privycs-emitted cert profile (mirrors the keys produced by
// services.GenerateAndroidSSWANProfile: remote.{addr,id,cert,cert_chain},
// local.{id,p12,p12-password,ppk_id,ppk_psk}, split-tunneling, dns-servers).
const validPrivycsCertProfile = `{
  "uuid": "11111111-2222-3333-4444-555555555555",
  "name": "Home Exit",
  "type": "ikev2-cert",
  "remote": {
    "addr": "exit.example.com",
    "id": "exit.example.com",
    "cert": "BASE64DERCERT",
    "cert_chain": "-----BEGIN CERTIFICATE-----\nMIIB...\n-----END CERTIFICATE-----"
  },
  "local": {
    "id": "client@example.com",
    "p12": "BASE64P12",
    "p12-password": "s3cret",
    "ppk_id": "ppk-1",
    "ppk_psk": "deadbeef"
  },
  "mtu": 1320,
  "split-tunneling": ["10.0.0.0/8", "192.168.0.0/16"],
  "dns-servers": ["10.100.10.150"]
}`

// A standard strongSwan EAP profile using the stock-app key names
// (ike-proposal, esp-proposal, remote-id top-level, local.eap_id / eap_password,
// includes / excludes). Privycs does not emit these, but uploaded files may.
const validStockEAPProfile = `{
  "uuid": "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
  "name": "Corp VPN",
  "type": "ikev2-eap",
  "remote": {
    "addr": "vpn.corp.example",
    "ca_cert": "BASE64CACERT"
  },
  "local": {
    "eap_id": "alice",
    "eap_password": "hunter2",
    "rsa_pss": false
  },
  "remote-id": "vpn-gw.corp.example",
  "ike-proposal": "aes256-sha256-modp2048",
  "esp-proposal": "aes256-sha256",
  "includes": ["0.0.0.0/0"],
  "excludes": ["10.0.0.0/8"]
}`

func TestParseSswanProfile_Table(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool

		wantHostname    string
		wantRemoteID    string
		wantDisplayName string

		// Optional deeper assertions; checked only when wantErr is false.
		check func(t *testing.T, p *SswanProfile)
	}{
		{
			name:            "valid privycs cert profile",
			input:           validPrivycsCertProfile,
			wantHostname:    "exit.example.com",
			wantRemoteID:    "exit.example.com",
			wantDisplayName: "Home Exit",
			check: func(t *testing.T, p *SswanProfile) {
				if p.Type != "ikev2-cert" {
					t.Errorf("Type = %q, want ikev2-cert", p.Type)
				}
				if p.Local.P12Password != "s3cret" {
					t.Errorf("Local.P12Password = %q, want s3cret", p.Local.P12Password)
				}
				if p.Local.PPKID != "ppk-1" || p.Local.PPKPSK != "deadbeef" {
					t.Errorf("PPK = %q/%q, want ppk-1/deadbeef", p.Local.PPKID, p.Local.PPKPSK)
				}
				if p.MTU != 1320 {
					t.Errorf("MTU = %d, want 1320", p.MTU)
				}
				if p.Remote.CertChain == "" {
					t.Error("Remote.CertChain unexpectedly empty")
				}
				if len(p.SplitTunneling) != 2 || p.SplitTunneling[0] != "10.0.0.0/8" {
					t.Errorf("SplitTunneling = %v, want [10.0.0.0/8 192.168.0.0/16]", p.SplitTunneling)
				}
				if len(p.DNSServers) != 1 || p.DNSServers[0] != "10.100.10.150" {
					t.Errorf("DNSServers = %v, want [10.100.10.150]", p.DNSServers)
				}
			},
		},
		{
			name:            "valid stock strongSwan EAP profile (fallback keys)",
			input:           validStockEAPProfile,
			wantHostname:    "vpn.corp.example",
			wantRemoteID:    "vpn-gw.corp.example", // from top-level remote-id (no remote.id present)
			wantDisplayName: "Corp VPN",
			check: func(t *testing.T, p *SswanProfile) {
				if p.Type != "ikev2-eap" {
					t.Errorf("Type = %q, want ikev2-eap", p.Type)
				}
				if p.Local.EAPID != "alice" || p.Local.EAPPassword != "hunter2" {
					t.Errorf("EAP = %q/%q, want alice/hunter2", p.Local.EAPID, p.Local.EAPPassword)
				}
				if p.IKEProposal != "aes256-sha256-modp2048" {
					t.Errorf("IKEProposal = %q", p.IKEProposal)
				}
				if p.ESPProposal != "aes256-sha256" {
					t.Errorf("ESPProposal = %q", p.ESPProposal)
				}
				if p.Remote.CACert != "BASE64CACERT" {
					t.Errorf("Remote.CACert = %q, want BASE64CACERT", p.Remote.CACert)
				}
				if len(p.Includes) != 1 || len(p.Excludes) != 1 {
					t.Errorf("Includes/Excludes = %v/%v", p.Includes, p.Excludes)
				}
			},
		},
		{
			name: "minimal profile (only remote.addr) — RemoteID falls back to addr",
			input: `{
				"remote": { "addr": "minimal.example.net" }
			}`,
			wantHostname:    "minimal.example.net",
			wantRemoteID:    "minimal.example.net", // falls back to addr
			wantDisplayName: "",                    // no name field
		},
		{
			name:            "remote.id absent but remote-id top-level present is preferred over addr",
			input:           `{"name":"X","remote":{"addr":"a.example"},"remote-id":"id.example"}`,
			wantHostname:    "a.example",
			wantRemoteID:    "id.example",
			wantDisplayName: "X",
		},
		{
			name:    "missing remote.addr returns error",
			input:   `{"name":"NoAddr","remote":{"id":"x.example"}}`,
			wantErr: true,
		},
		{
			name:    "empty remote.addr (whitespace) returns error",
			input:   `{"remote":{"addr":"   "}}`,
			wantErr: true,
		},
		{
			name:    "invalid JSON returns error",
			input:   `{ this is not json `,
			wantErr: true,
		},
		{
			name:    "empty input returns error",
			input:   ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parseSswanProfile([]byte(tt.input))

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseSswanProfile() expected error, got nil (profile=%+v)", p)
				}
				if p != nil {
					t.Errorf("parseSswanProfile() returned non-nil profile alongside error: %+v", p)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseSswanProfile() unexpected error: %v", err)
			}
			if p == nil {
				t.Fatal("parseSswanProfile() returned nil profile without error")
			}

			if got := p.ServerHostname(); got != tt.wantHostname {
				t.Errorf("ServerHostname() = %q, want %q", got, tt.wantHostname)
			}
			if got := p.RemoteID(); got != tt.wantRemoteID {
				t.Errorf("RemoteID() = %q, want %q", got, tt.wantRemoteID)
			}
			if got := p.DisplayName(); got != tt.wantDisplayName {
				t.Errorf("DisplayName() = %q, want %q", got, tt.wantDisplayName)
			}

			if tt.check != nil {
				tt.check(t, p)
			}
		})
	}
}

// TestParseSswanProfile_NilAccessors documents that the accessor methods are
// nil-safe (defensive: a caller may hold a nil *SswanProfile after an error).
func TestParseSswanProfile_NilAccessors(t *testing.T) {
	var p *SswanProfile
	if got := p.ServerHostname(); got != "" {
		t.Errorf("nil ServerHostname() = %q, want empty", got)
	}
	if got := p.RemoteID(); got != "" {
		t.Errorf("nil RemoteID() = %q, want empty", got)
	}
	if got := p.DisplayName(); got != "" {
		t.Errorf("nil DisplayName() = %q, want empty", got)
	}
}

// TestParseSswanProfile_AddrTrimmed verifies ServerHostname trims surrounding
// whitespace (and that a non-empty trimmed addr passes the mandatory check).
func TestParseSswanProfile_AddrTrimmed(t *testing.T) {
	p, err := parseSswanProfile([]byte(`{"remote":{"addr":"  host.example  "}}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := p.ServerHostname(); got != "host.example" {
		t.Errorf("ServerHostname() = %q, want %q", got, "host.example")
	}
}
