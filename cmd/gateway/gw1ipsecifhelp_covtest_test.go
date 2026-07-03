package main

// Coverage tests for cmd/gateway/ipsec_interfaces_helpers.go.
//
// Focus (in priority order):
//  1. Pure helpers/formatters with no HTTP and no DB: ipsecPublicCertFileNames,
//     buildSANsFromInterface, resolveIPv6Pool, convertIPSecInterfaceToResponse.
//  2. *Gateway methods driven against a sqlmock DB — either with no expectations
//     (query errors -> documented empty/nil fallback) or with a single
//     registered expectation (applyIPSecServerCertData public-cert branch).
//
// No goroutines / schedulers are started; the request-handling and pure methods
// are exercised directly. Every top-level identifier is prefixed Gw1IpsecIfHelp
// and the shared helper newSQLMockDBManager (test_db_helper_test.go) is reused,
// not redeclared.

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Gw1IpsecIfHelpStr is a small pointer helper for building request/interface
// structs whose optional fields are *string.
func Gw1IpsecIfHelpStr(s string) *string { return &s }

// ---------------------------------------------------------------------------
// 1. Pure helpers
// ---------------------------------------------------------------------------

func TestGw1IpsecIfHelpPublicCertFileNames(t *testing.T) {
	cert, chain := ipsecPublicCertFileNames("vpn.example.com")
	// SanitizeCertName leaves [a-zA-Z0-9-_.] intact, so the apex+"-ike" base is
	// preserved verbatim.
	if cert != "vpn.example.com-ike.pem" {
		t.Fatalf("cert file = %q, want vpn.example.com-ike.pem", cert)
	}
	if chain != "vpn.example.com-ike-chain.pem" {
		t.Fatalf("chain file = %q, want vpn.example.com-ike-chain.pem", chain)
	}

	// Characters outside the allow-list are replaced with '_'.
	cert2, chain2 := ipsecPublicCertFileNames("a b/c")
	if cert2 != "a_b_c-ike.pem" {
		t.Fatalf("sanitized cert = %q, want a_b_c-ike.pem", cert2)
	}
	if chain2 != "a_b_c-ike-chain.pem" {
		t.Fatalf("sanitized chain = %q, want a_b_c-ike-chain.pem", chain2)
	}
}

func TestGw1IpsecIfHelpBuildSANsFromInterface(t *testing.T) {
	// nil LocalID -> no SANs.
	if got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{}); len(got) != 0 {
		t.Fatalf("nil LocalID: got %v, want empty", got)
	}

	// empty-string LocalID -> no SANs.
	empty := ""
	if got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{LocalID: &empty}); len(got) != 0 {
		t.Fatalf("empty LocalID: got %v, want empty", got)
	}

	// non-empty LocalID -> single SAN.
	got := buildSANsFromInterface(&CreateIPSecInterfaceRequest{LocalID: Gw1IpsecIfHelpStr("vpn.example.com")})
	if len(got) != 1 || got[0] != "vpn.example.com" {
		t.Fatalf("set LocalID: got %v, want [vpn.example.com]", got)
	}
}

func TestGw1IpsecIfHelpResolveIPv6Pool(t *testing.T) {
	// Explicit non-empty IPv6 pool wins verbatim.
	explicit := "fd12:3456::/64"
	if got := resolveIPv6Pool(&explicit, Gw1IpsecIfHelpStr("10.100.126.0/24")); got != explicit {
		t.Fatalf("explicit pool: got %q, want %q", got, explicit)
	}

	// nil explicit -> derived from IPv4 via services.GenerateIPv6PoolFromIPv4Ptr.
	if got := resolveIPv6Pool(nil, Gw1IpsecIfHelpStr("10.100.126.0/24")); got != "fd0a:647e:0000::/112" {
		t.Fatalf("derived pool: got %q, want fd0a:647e:0000::/112", got)
	}

	// empty explicit + nil IPv4 -> empty string.
	empty := ""
	if got := resolveIPv6Pool(&empty, nil); got != "" {
		t.Fatalf("empty inputs: got %q, want empty", got)
	}
}

func TestGw1IpsecIfHelpConvertInterfaceToResponse(t *testing.T) {
	var iface IPSecInterface
	iface.ID = 42
	iface.AgentID = "agent-xyz"
	iface.InterfaceName = "ipsec0"
	iface.InterfaceType = "roadwarrior"
	iface.InterfaceRole = "server"
	iface.ListenPort = 500
	iface.Status = "active"
	iface.Autostart = true
	iface.EAPEnabled = true
	iface.LocalID = Gw1IpsecIfHelpStr("vpn.example.com")
	iface.VirtualIPPool = Gw1IpsecIfHelpStr("10.100.126.0/24")
	iface.ConnectionCount = 3
	iface.ConnectedCount = 2
	iface.CAName = "my-ca"

	resp := convertIPSecInterfaceToResponse(iface)

	if resp.ID != 42 || resp.AgentID != "agent-xyz" || resp.InterfaceName != "ipsec0" {
		t.Fatalf("identity fields not copied: %+v", resp)
	}
	if resp.InterfaceType != "roadwarrior" || resp.InterfaceRole != "server" || resp.ListenPort != 500 {
		t.Fatalf("network/type fields not copied: %+v", resp)
	}
	if resp.Status != "active" || !resp.Autostart || !resp.EAPEnabled {
		t.Fatalf("status fields not copied: %+v", resp)
	}
	if resp.LocalID == nil || *resp.LocalID != "vpn.example.com" {
		t.Fatalf("LocalID pointer not copied: %+v", resp.LocalID)
	}
	if resp.VirtualIPPool == nil || *resp.VirtualIPPool != "10.100.126.0/24" {
		t.Fatalf("VirtualIPPool pointer not copied: %+v", resp.VirtualIPPool)
	}
	if resp.ConnectionCount != 3 || resp.ConnectedCount != 2 || resp.CAName != "my-ca" {
		t.Fatalf("computed fields not copied: %+v", resp)
	}
}

// ---------------------------------------------------------------------------
// 2. Gateway methods against sqlmock
// ---------------------------------------------------------------------------

// TestGw1IpsecIfHelpResolvePoolDNSDomainsNilDB exercises the nil-dbManager
// short-circuit (returns nil without touching the DB).
func TestGw1IpsecIfHelpResolvePoolDNSDomainsNilDB(t *testing.T) {
	g := &Gateway{dbManager: nil}
	if got := g.resolveIPSecPoolDNSDomains(context.Background()); got != nil {
		t.Fatalf("nil dbManager: got %v, want nil", got)
	}
}

// TestGw1IpsecIfHelpResolvePoolDNSDomainsDBError exercises the settings-load
// error branch: with no sqlmock expectations the GetGlobalDNSSettings query
// errors and the method returns nil.
func TestGw1IpsecIfHelpResolvePoolDNSDomainsDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	if got := g.resolveIPSecPoolDNSDomains(context.Background()); got != nil {
		t.Fatalf("DB error path: got %v, want nil", got)
	}
}

// TestGw1IpsecIfHelpResolvePoolDNSWithPushDNS: the agent-DNS lookup errors
// (no expectations) so agentDNSIP is empty; the explicit push_dns list is then
// returned unchanged.
func TestGw1IpsecIfHelpResolvePoolDNSWithPushDNS(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	got := g.resolveIPSecPoolDNS(context.Background(), []string{"8.8.8.8", "1.1.1.1"}, "agent-1")
	if len(got) != 2 || got[0] != "8.8.8.8" || got[1] != "1.1.1.1" {
		t.Fatalf("push_dns path: got %v, want [8.8.8.8 1.1.1.1]", got)
	}
}

// TestGw1IpsecIfHelpResolvePoolDNSFallbackError: no push_dns and both the
// agent-DNS lookup and the DNS-config fallback error (no expectations) -> nil.
func TestGw1IpsecIfHelpResolvePoolDNSFallbackError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	if got := g.resolveIPSecPoolDNS(context.Background(), nil, "agent-1"); got != nil {
		t.Fatalf("fallback error path: got %v, want nil", got)
	}
}

// TestGw1IpsecIfHelpApplyServerCertDataLegacy exercises the self-signed
// (legacy) branch: the public_cert_domain lookup errors (no expectations) so
// publicCertDomain stays invalid and the legacy fields are populated verbatim.
func TestGw1IpsecIfHelpApplyServerCertDataLegacy(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	existing := &IPSecInterface{}
	existing.RemoteID = Gw1IpsecIfHelpStr("client@example.com")
	existing.LocalID = Gw1IpsecIfHelpStr("vpn.example.com")

	data := map[string]interface{}{}
	g.applyIPSecServerCertData(context.Background(), data, existing, 7,
		[]string{"server.pem"}, []string{"ca.pem"})

	if data["remote_id"] != "client@example.com" {
		t.Fatalf("remote_id = %v, want client@example.com", data["remote_id"])
	}
	if data["local_id"] != "vpn.example.com" {
		t.Fatalf("local_id = %v, want vpn.example.com", data["local_id"])
	}
	if lc, ok := data["local_certs"].([]string); !ok || len(lc) != 1 || lc[0] != "server.pem" {
		t.Fatalf("local_certs = %v, want [server.pem]", data["local_certs"])
	}
	if ca, ok := data["ca_certs"].([]string); !ok || len(ca) != 1 || ca[0] != "ca.pem" {
		t.Fatalf("ca_certs = %v, want [ca.pem]", data["ca_certs"])
	}
	// Legacy branch also constrains peer matching to this CA.
	if rc, ok := data["remote_ca_certs"].([]string); !ok || len(rc) != 1 || rc[0] != "ca.pem" {
		t.Fatalf("remote_ca_certs = %v, want [ca.pem]", data["remote_ca_certs"])
	}
	// send_cert is NOT set on the legacy path.
	if _, present := data["send_cert"]; present {
		t.Fatalf("send_cert should be absent on legacy path, got %v", data["send_cert"])
	}
}

// TestGw1IpsecIfHelpApplyServerCertDataPublic exercises the public-cert branch
// by registering a sqlmock expectation that returns a non-empty
// public_cert_domain. The method then emits the ACME/LE split-auth fields.
func TestGw1IpsecIfHelpApplyServerCertDataPublic(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectQuery("SELECT public_cert_domain FROM ipsec_interfaces WHERE id").
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"public_cert_domain"}).AddRow("apex.example.com"))

	g := &Gateway{dbManager: &DatabaseManager{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}}

	existing := &IPSecInterface{}
	existing.RemoteID = Gw1IpsecIfHelpStr("client@example.com")
	existing.LocalID = Gw1IpsecIfHelpStr("ignored-legacy-id")

	data := map[string]interface{}{}
	g.applyIPSecServerCertData(context.Background(), data, existing, 9,
		[]string{"unused.pem"}, []string{"privycs-client-ca.pem"})

	// remote_id still copied.
	if data["remote_id"] != "client@example.com" {
		t.Fatalf("remote_id = %v, want client@example.com", data["remote_id"])
	}
	// local_id is the apex SAN, NOT the legacy LocalID.
	if data["local_id"] != "apex.example.com" {
		t.Fatalf("local_id = %v, want apex.example.com", data["local_id"])
	}
	if data["send_cert"] != "always" {
		t.Fatalf("send_cert = %v, want always", data["send_cert"])
	}
	wantCert, wantChain := ipsecPublicCertFileNames("apex.example.com")
	if lc, ok := data["local_certs"].([]string); !ok || len(lc) != 1 || lc[0] != wantCert {
		t.Fatalf("local_certs = %v, want [%s]", data["local_certs"], wantCert)
	}
	if ca, ok := data["ca_certs"].([]string); !ok || len(ca) != 1 || ca[0] != wantChain {
		t.Fatalf("ca_certs = %v, want [%s]", data["ca_certs"], wantChain)
	}
	// Privycs client CA is preserved for client-cert auth.
	if rc, ok := data["remote_ca_certs"].([]string); !ok || len(rc) != 1 || rc[0] != "privycs-client-ca.pem" {
		t.Fatalf("remote_ca_certs = %v, want [privycs-client-ca.pem]", data["remote_ca_certs"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}
