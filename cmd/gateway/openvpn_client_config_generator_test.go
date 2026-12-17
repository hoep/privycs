package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ovpnTestStrPtr is a small helper for building the pointer-heavy interface
// structs.
func ovpnTestStrPtr(s string) *string { return &s }

// newTestInterface returns a minimally-populated OpenVPNInterface for
// buildConfig assembly tests. Callers mutate the embedded fields they care
// about.
func newTestInterface() *OpenVPNInterface {
	iface := &OpenVPNInterface{}
	iface.InterfaceName = "ovpn0"
	iface.DeviceType = "tun"
	iface.Protocol = "udp"
	iface.Cipher = "AES-256-GCM"
	iface.AuthDigest = "SHA256"
	iface.TLSVersionMin = "1.2"
	iface.KeepaliveInterval = 10
	iface.KeepaliveTimeout = 60
	iface.InterfaceRole = "server"
	iface.LogVerbosity = 3
	return iface
}

// TestBuildConfig_Baseline asserts the core directives produced for a typical
// server interface with no optional features enabled.
func TestBuildConfig_Baseline(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)

	client := &OpenVPNClient{}
	client.ClientName = "laptop"
	iface := newTestInterface()

	data := &ConfigGenerationData{
		Client:        client,
		Interface:     iface,
		ServerAddress: "vpn.example.com",
		ServerPort:    1194,
	}

	cfg := g.buildConfig(data)

	mustContain := []string{
		"# Client: laptop",
		"# Interface: ovpn0",
		"client\n",
		"dev tun\n",
		"proto udp\n",
		"remote vpn.example.com 1194\n",
		"resolv-retry infinite\n",
		"nobind\n",
		"persist-key\n",
		"persist-tun\n",
		"cipher AES-256-GCM\n",
		"auth SHA256\n",
		"tls-version-min 1.2\n",
		"keepalive 10 60\n",
		"remote-cert-tls server\n",
		"verb 3\n",
		"mute-replay-warnings\n",
	}
	for _, want := range mustContain {
		if !strings.Contains(cfg, want) {
			t.Errorf("config missing %q\n---\n%s", want, cfg)
		}
	}

	// No certs/keys/DNS supplied -> none of those blocks may appear.
	mustNotContain := []string{"<ca>", "<cert>", "<key>", "<tls-auth>", "<tls-crypt>", "dhcp-option DNS", "tun-mtu 1320"}
	for _, bad := range mustNotContain {
		if strings.Contains(cfg, bad) {
			t.Errorf("config unexpectedly contains %q\n---\n%s", bad, cfg)
		}
	}
}

// TestBuildConfig_ProtocolNormalization verifies the client-side proto
// downgrade: udp6/tcp6 must become udp/tcp so the client resolver gets both A
// and AAAA records.
func TestBuildConfig_ProtocolNormalization(t *testing.T) {
	cases := []struct {
		proto     string
		wantProto string
	}{
		{"udp", "proto udp\n"},
		{"tcp", "proto tcp\n"},
		{"udp6", "proto udp\n"},
		{"tcp6", "proto tcp\n"},
		{"", "proto udp\n"}, // empty falls back to udp
	}
	g := NewOpenVPNConfigGenerator(nil, nil)
	for _, tc := range cases {
		t.Run(tc.proto, func(t *testing.T) {
			iface := newTestInterface()
			iface.Protocol = tc.proto
			data := &ConfigGenerationData{
				Client:    &OpenVPNClient{},
				Interface: iface,
			}
			cfg := g.buildConfig(data)
			if !strings.Contains(cfg, tc.wantProto) {
				t.Errorf("proto %q -> want %q\n---\n%s", tc.proto, tc.wantProto, cfg)
			}
		})
	}
}

// TestBuildConfig_CompressBranches exercises the nil/lz4/lzo/unknown Compress
// branches, including the nil-pointer guard that buildConfig itself owns.
func TestBuildConfig_CompressBranches(t *testing.T) {
	cases := []struct {
		name        string
		compress    *string
		wantContain string
		wantAbsent  string
	}{
		{"nil", nil, "", "compress"},
		{"lz4", ovpnTestStrPtr("lz4"), "compress lz4\n", "comp-lzo"},
		{"lz4-v2", ovpnTestStrPtr("lz4-v2"), "compress lz4-v2\n", "comp-lzo"},
		{"lzo", ovpnTestStrPtr("lzo"), "comp-lzo\n", "compress lz"},
		{"unknown", ovpnTestStrPtr("stac"), "", "compress"},
	}
	g := NewOpenVPNConfigGenerator(nil, nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			iface := newTestInterface()
			iface.Compress = tc.compress
			data := &ConfigGenerationData{Client: &OpenVPNClient{}, Interface: iface}
			cfg := g.buildConfig(data)
			if tc.wantContain != "" && !strings.Contains(cfg, tc.wantContain) {
				t.Errorf("want %q present\n---\n%s", tc.wantContain, cfg)
			}
			if tc.wantAbsent != "" && strings.Contains(cfg, tc.wantAbsent) {
				t.Errorf("want %q absent\n---\n%s", tc.wantAbsent, cfg)
			}
		})
	}
}

// TestBuildConfig_KeepaliveOmitted verifies keepalive is only emitted when both
// interval and timeout are positive.
func TestBuildConfig_KeepaliveOmitted(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	iface := newTestInterface()
	iface.KeepaliveInterval = 0
	iface.KeepaliveTimeout = 0
	data := &ConfigGenerationData{Client: &OpenVPNClient{}, Interface: iface}
	cfg := g.buildConfig(data)
	if strings.Contains(cfg, "keepalive ") {
		t.Errorf("keepalive should be omitted when interval/timeout are 0\n---\n%s", cfg)
	}
}

// TestBuildConfig_TLSVersionOmitted verifies tls-version-min disappears when
// empty.
func TestBuildConfig_TLSVersionOmitted(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	iface := newTestInterface()
	iface.TLSVersionMin = ""
	data := &ConfigGenerationData{Client: &OpenVPNClient{}, Interface: iface}
	cfg := g.buildConfig(data)
	if strings.Contains(cfg, "tls-version-min") {
		t.Errorf("tls-version-min should be omitted when empty\n---\n%s", cfg)
	}
}

// TestBuildConfig_OverlayMTU verifies the overlay_clients role injects the
// reduced-MTU directives for double encapsulation.
func TestBuildConfig_OverlayMTU(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	iface := newTestInterface()
	iface.InterfaceRole = "overlay_clients"
	data := &ConfigGenerationData{Client: &OpenVPNClient{}, Interface: iface}
	cfg := g.buildConfig(data)
	for _, want := range []string{"tun-mtu 1320\n", "mssfix 1280\n"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("overlay role missing %q\n---\n%s", want, cfg)
		}
	}
}

// TestBuildConfig_DNSServers verifies each DNS server becomes a dhcp-option DNS
// line.
func TestBuildConfig_DNSServers(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	data := &ConfigGenerationData{
		Client:     &OpenVPNClient{},
		Interface:  newTestInterface(),
		DNSServers: []string{"10.0.0.1", "fd00::1"},
	}
	cfg := g.buildConfig(data)
	for _, want := range []string{"dhcp-option DNS 10.0.0.1\n", "dhcp-option DNS fd00::1\n"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("missing %q\n---\n%s", want, cfg)
		}
	}
}

// TestBuildConfig_EmbeddedPEMs verifies CA/cert/key blocks are embedded and PEM
// content is normalized with a trailing newline.
func TestBuildConfig_EmbeddedPEMs(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	data := &ConfigGenerationData{
		Client:        &OpenVPNClient{},
		Interface:     newTestInterface(),
		CACertPEM:     "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----", // no trailing \n
		ClientCertPEM: "-----BEGIN CERTIFICATE-----\nCERT\n-----END CERTIFICATE-----\n",
		ClientKeyPEM:  "  -----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----  ", // surrounding ws
	}
	cfg := g.buildConfig(data)

	if !strings.Contains(cfg, "<ca>\n-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----\n</ca>\n") {
		t.Errorf("CA block not embedded/normalized\n---\n%s", cfg)
	}
	if !strings.Contains(cfg, "<cert>\n-----BEGIN CERTIFICATE-----\nCERT\n-----END CERTIFICATE-----\n</cert>\n") {
		t.Errorf("cert block not embedded\n---\n%s", cfg)
	}
	// Surrounding whitespace must be trimmed, trailing newline guaranteed.
	if !strings.Contains(cfg, "<key>\n-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----\n</key>\n") {
		t.Errorf("key block not trimmed/normalized\n---\n%s", cfg)
	}
}

// TestBuildConfig_TLSAuthPreferredOverCrypt verifies that when BOTH a TLS-Auth
// and a TLS-Crypt key are present, TLS-Auth wins (with key-direction 1) and the
// TLS-Crypt block is suppressed (else-if branch).
func TestBuildConfig_TLSAuthPreferredOverCrypt(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	data := &ConfigGenerationData{
		Client:      &OpenVPNClient{},
		Interface:   newTestInterface(),
		TLSAuthKey:  "AUTHKEYMATERIAL",
		TLSCryptKey: "CRYPTKEYMATERIAL",
	}
	cfg := g.buildConfig(data)
	if !strings.Contains(cfg, "key-direction 1\n") {
		t.Errorf("expected key-direction 1 with tls-auth\n---\n%s", cfg)
	}
	if !strings.Contains(cfg, "<tls-auth>\nAUTHKEYMATERIAL\n</tls-auth>\n") {
		t.Errorf("expected tls-auth block\n---\n%s", cfg)
	}
	if strings.Contains(cfg, "<tls-crypt>") {
		t.Errorf("tls-crypt must be suppressed when tls-auth present\n---\n%s", cfg)
	}
}

// TestBuildConfig_TLSCryptOnly verifies the tls-crypt-only path: no
// key-direction, tls-crypt block embedded.
func TestBuildConfig_TLSCryptOnly(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	data := &ConfigGenerationData{
		Client:      &OpenVPNClient{},
		Interface:   newTestInterface(),
		TLSCryptKey: "CRYPTKEYMATERIAL",
	}
	cfg := g.buildConfig(data)
	if strings.Contains(cfg, "key-direction") {
		t.Errorf("key-direction must NOT appear for tls-crypt\n---\n%s", cfg)
	}
	if !strings.Contains(cfg, "<tls-crypt>\nCRYPTKEYMATERIAL\n</tls-crypt>\n") {
		t.Errorf("expected tls-crypt block\n---\n%s", cfg)
	}
}

// ---------------------------------------------------------------------------
// resolveServerAddress (sqlmock-backed)
// ---------------------------------------------------------------------------

func TestResolveServerAddress(t *testing.T) {
	cases := []struct {
		name       string
		v4, v6     interface{}
		fqdn, pref interface{}
		want       string
		wantErr    bool
	}{
		{"auto_prefers_fqdn", "1.2.3.4", "::1", "host.example", "auto", "host.example", false},
		{"auto_falls_back_to_v4", "1.2.3.4", "::1", nil, "auto", "1.2.3.4", false},
		{"auto_falls_back_to_v6", nil, "::1", nil, "auto", "::1", false},
		{"explicit_fqdn", "1.2.3.4", "::1", "host.example", "fqdn", "host.example", false},
		{"explicit_ipv6", "1.2.3.4", "::1", "host.example", "ipv6", "::1", false},
		{"explicit_ipv4", "1.2.3.4", "::1", "host.example", "ipv4", "1.2.3.4", false},
		// preference set but the chosen field is empty -> falls through to error
		{"fqdn_pref_no_fqdn", "1.2.3.4", "::1", nil, "fqdn", "", true},
		{"auto_nothing", nil, nil, nil, "auto", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()

			mock.ExpectQuery(`SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference`).
				WithArgs("agent-x").
				WillReturnRows(sqlmock.NewRows([]string{"v4", "v6", "fqdn", "pref"}).
					AddRow(tc.v4, tc.v6, tc.fqdn, tc.pref))

			g := NewOpenVPNConfigGenerator(db, nil)
			got, err := g.resolveServerAddress(context.Background(), "agent-x")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestResolveServerAddress_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference`).
		WithArgs("missing").
		WillReturnError(sqlMockErr("no rows"))

	g := NewOpenVPNConfigGenerator(db, nil)
	if _, err := g.resolveServerAddress(context.Background(), "missing"); err == nil {
		t.Fatal("expected error on query failure")
	}
}

// ---------------------------------------------------------------------------
// loadDNSServers (sqlmock-backed)
// ---------------------------------------------------------------------------

func TestLoadDNSServers(t *testing.T) {
	cases := []struct {
		name     string
		v4p, v4s interface{}
		v6p, v6s interface{}
		want     []string
	}{
		{"all_four", "10.0.0.1", "10.0.0.2", "fd00::1", "fd00::2", []string{"10.0.0.1", "10.0.0.2", "fd00::1", "fd00::2"}},
		{"skips_empty_and_null", "10.0.0.1", "", nil, "fd00::2", []string{"10.0.0.1", "fd00::2"}},
		{"all_null", nil, nil, nil, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()

			mock.ExpectQuery(`SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary`).
				WithArgs("agent-x").
				WillReturnRows(sqlmock.NewRows([]string{"v4p", "v4s", "v6p", "v6s"}).
					AddRow(tc.v4p, tc.v4s, tc.v6p, tc.v6s))

			g := NewOpenVPNConfigGenerator(db, nil)
			got := g.loadDNSServers(context.Background(), "agent-x")
			if len(got) != len(tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("idx %d: got %q want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestLoadDNSServers_QueryErrorReturnsNil(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary`).
		WithArgs("agent-x").
		WillReturnError(sqlMockErr("boom"))

	g := NewOpenVPNConfigGenerator(db, nil)
	if got := g.loadDNSServers(context.Background(), "agent-x"); got != nil {
		t.Errorf("expected nil on query error, got %v", got)
	}
}

// sqlMockErr is a tiny error helper to avoid importing errors just for these.
type sqlMockErr string

func (e sqlMockErr) Error() string { return string(e) }

// A site without a public address gets no client configuration: before, the
// config carried "remote <server-address>", which clients accepted and then
// could not connect with.
func TestConfigFromData_NoServerAddressRefuses(t *testing.T) {
	g := NewOpenVPNConfigGenerator(nil, nil)
	client := &OpenVPNClient{}
	client.ClientName = "laptop"
	cfg, err := g.configFromData(&ConfigGenerationData{Client: client, Interface: newTestInterface(), ServerPort: 1194})
	if !errors.Is(err, errOpenVPNNoServerAddress) || cfg != "" {
		t.Fatalf("want errOpenVPNNoServerAddress and no config, got %q, %v", cfg, err)
	}

	cfg, err = g.configFromData(&ConfigGenerationData{Client: client, Interface: newTestInterface(), ServerAddress: "vpn.example.com", ServerPort: 1194})
	if err != nil || !strings.Contains(cfg, "remote vpn.example.com 1194\n") {
		t.Fatalf("with an address want a config with its remote line, got %q, %v", cfg, err)
	}
}

// The download answers the missing address with 409, a code the console can
// recognise and the message saying where to set it; other failures stay 500.
func TestRespondOpenVPNConfigError(t *testing.T) {
	w := httptest.NewRecorder()
	respondOpenVPNConfigError(w, fmt.Errorf("gather: %w", errOpenVPNNoServerAddress))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"code":"site_has_no_public_address"`) ||
		!strings.Contains(w.Body.String(), "Endpoints") {
		t.Fatalf("want 409 site_has_no_public_address naming Endpoints, got %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	respondOpenVPNConfigError(w, errors.New("db down"))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "db down") {
		t.Fatalf("want a plain 500 without internals, got %d %s", w.Code, w.Body.String())
	}
}
