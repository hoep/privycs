package main

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// Coverage tests for openvpn_client_config_generator.go.
// Covered: NewOpenVPNConfigGenerator, resolveServerAddress (all preference
// branches + error), loadDNSServers (happy + error), buildConfig (pure
// assembly via services.BuildOpenVPNClientConfig).
// DB access is sqlmock-only; no real DB / network / exec.
// ============================================================================

// ovpngenCovMockDB returns a sqlmock-backed *sql.DB with regexp matching and
// out-of-order expectations disabled (single-query-per-test paths here).
func ovpngenCovMockDB(t *testing.T) (*OpenVPNConfigGenerator, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gen := NewOpenVPNConfigGenerator(db, nil)
	return gen, mock
}

func TestOVPNGenNewConstructor(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()
	km := &AgentKeyManager{}
	gen := NewOpenVPNConfigGenerator(db, km)
	if gen == nil || gen.db != db || gen.agentKeyManager != km {
		t.Fatalf("constructor did not wire dependencies")
	}
}

func ovpngenAddrRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference"})
}

func TestOVPNGenResolveServerAddressAutoPrefersFQDN(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference`).
		WithArgs("agent-1").
		WillReturnRows(ovpngenAddrRows().AddRow("198.51.100.1", "2001:db8::1", "vpn.example.com", "auto"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-1")
	if err != nil || got != "vpn.example.com" {
		t.Fatalf("auto: got=%q err=%v (want vpn.example.com)", got, err)
	}
}

func TestOVPNGenResolveServerAddressAutoFallsToIPv4(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-2").
		WillReturnRows(ovpngenAddrRows().AddRow("198.51.100.2", nil, nil, "auto"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-2")
	if err != nil || got != "198.51.100.2" {
		t.Fatalf("auto-fallback: got=%q err=%v (want 198.51.100.2)", got, err)
	}
}

func TestOVPNGenResolveServerAddressAutoFallsToIPv6(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-3").
		WillReturnRows(ovpngenAddrRows().AddRow(nil, "2001:db8::3", nil, "auto"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-3")
	if err != nil || got != "2001:db8::3" {
		t.Fatalf("auto-v6: got=%q err=%v (want 2001:db8::3)", got, err)
	}
}

func TestOVPNGenResolveServerAddressFQDNPreference(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-4").
		WillReturnRows(ovpngenAddrRows().AddRow("198.51.100.4", "2001:db8::4", "named.example", "fqdn"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-4")
	if err != nil || got != "named.example" {
		t.Fatalf("fqdn: got=%q err=%v (want named.example)", got, err)
	}
}

func TestOVPNGenResolveServerAddressIPv4Preference(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-5").
		WillReturnRows(ovpngenAddrRows().AddRow("203.0.113.5", "2001:db8::5", "x.example", "ipv4"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-5")
	if err != nil || got != "203.0.113.5" {
		t.Fatalf("ipv4: got=%q err=%v (want 203.0.113.5)", got, err)
	}
}

func TestOVPNGenResolveServerAddressIPv6Preference(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-6").
		WillReturnRows(ovpngenAddrRows().AddRow("203.0.113.6", "2001:db8::6", "x.example", "ipv6"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-6")
	if err != nil || got != "2001:db8::6" {
		t.Fatalf("ipv6: got=%q err=%v (want 2001:db8::6)", got, err)
	}
}

func TestOVPNGenResolveServerAddressNoValidAddress(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	// fqdn preference but no fqdn present -> no valid address.
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-7").
		WillReturnRows(ovpngenAddrRows().AddRow("203.0.113.7", nil, nil, "fqdn"))

	got, err := gen.resolveServerAddress(context.Background(), "agent-7")
	if err == nil || got != "" {
		t.Fatalf("no-valid: got=%q err=%v (want error)", got, err)
	}
	if !strings.Contains(err.Error(), "no valid server address") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOVPNGenResolveServerAddressQueryError(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("ghost").
		WillReturnError(context.DeadlineExceeded)

	got, err := gen.resolveServerAddress(context.Background(), "ghost")
	if err == nil || got != "" {
		t.Fatalf("query-error: got=%q err=%v (want error)", got, err)
	}
	if !strings.Contains(err.Error(), "failed to query agent configuration") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOVPNGenLoadDNSServersHappy(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`dns_ipv4_primary`).
		WithArgs("agent-d").
		WillReturnRows(sqlmock.NewRows([]string{"p4", "s4", "p6", "s6"}).
			AddRow("10.0.0.53", "", "fd00::53", nil))

	got := gen.loadDNSServers(context.Background(), "agent-d")
	// Empty/NULL entries are skipped; valid ones kept in order.
	if len(got) != 2 || got[0] != "10.0.0.53" || got[1] != "fd00::53" {
		t.Fatalf("dns happy: got %v (want [10.0.0.53 fd00::53])", got)
	}
}

func TestOVPNGenLoadDNSServersError(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`dns_ipv4_primary`).
		WithArgs("agent-e").
		WillReturnError(context.DeadlineExceeded)

	got := gen.loadDNSServers(context.Background(), "agent-e")
	if got != nil {
		t.Fatalf("dns error: expected nil, got %v", got)
	}
}

func TestOVPNGenLoadDNSServersAllNull(t *testing.T) {
	gen, mock := ovpngenCovMockDB(t)
	mock.ExpectQuery(`dns_ipv4_primary`).
		WithArgs("agent-f").
		WillReturnRows(sqlmock.NewRows([]string{"p4", "s4", "p6", "s6"}).
			AddRow(nil, nil, nil, nil))

	got := gen.loadDNSServers(context.Background(), "agent-f")
	if len(got) != 0 {
		t.Fatalf("dns all-null: expected empty, got %v", got)
	}
}

func ovpngenBuildIface(role string, compress *string) *OpenVPNInterface {
	iface := &OpenVPNInterface{}
	iface.InterfaceName = "ovpn0"
	iface.InterfaceRole = role
	iface.Protocol = "udp6"
	iface.DeviceType = "tun"
	iface.Cipher = "AES-256-GCM"
	iface.AuthDigest = "SHA256"
	iface.TLSVersionMin = "1.2"
	iface.KeepaliveInterval = 10
	iface.KeepaliveTimeout = 60
	iface.LogVerbosity = 3
	iface.TLSMode = "tls-crypt"
	iface.Compress = compress
	return iface
}

func TestOVPNGenBuildConfigBasic(t *testing.T) {
	gen, _ := ovpngenCovMockDB(t)
	client := &OpenVPNClient{}
	client.ClientName = "laptop"

	data := &ConfigGenerationData{
		Client:        client,
		Interface:     ovpngenBuildIface("server", nil),
		ServerAddress: "vpn.example.com",
		ServerPort:    1194,
		DNSServers:    []string{"10.0.0.53"},
	}

	cfg := gen.buildConfig(data)
	// Client-side proto normalization: udp6 -> udp.
	if !strings.Contains(cfg, "proto udp\n") {
		t.Fatalf("expected normalized proto udp, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, "remote vpn.example.com 1194\n") {
		t.Fatalf("expected remote line, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, "# Client: laptop") {
		t.Fatalf("expected client name comment, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, "dhcp-option DNS 10.0.0.53") {
		t.Fatalf("expected DNS option, got:\n%s", cfg)
	}
	// Non-overlay role must NOT inject the overlay MTU reduction.
	if strings.Contains(cfg, "tun-mtu 1320") {
		t.Fatalf("non-overlay role should not have overlay MTU, got:\n%s", cfg)
	}
}

func TestOVPNGenBuildConfigOverlayRoleWithCompress(t *testing.T) {
	gen, _ := ovpngenCovMockDB(t)
	client := &OpenVPNClient{}
	client.ClientName = "phone"
	comp := "lz4"

	data := &ConfigGenerationData{
		Client:        client,
		Interface:     ovpngenBuildIface("overlay_clients", &comp),
		ServerAddress: "198.51.100.9",
		ServerPort:    1195,
	}

	cfg := gen.buildConfig(data)
	if !strings.Contains(cfg, "tun-mtu 1320") || !strings.Contains(cfg, "mssfix 1280") {
		t.Fatalf("expected overlay MTU lines, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, "compress lz4") {
		t.Fatalf("expected compress lz4, got:\n%s", cfg)
	}
}
