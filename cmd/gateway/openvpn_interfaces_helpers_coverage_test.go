package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Coverage tests for openvpn_interfaces_helpers.go.
// Prefix "ovih" (OpenVPN Interfaces Helpers) keeps test/helper names distinct.

func ovihStrPtr(s string) *string { return &s }

// ---------------------------------------------------------------------------
// resolveAgentPublicEndpoint
// ---------------------------------------------------------------------------

func TestOvihResolveAgentPublicEndpoint_AutoPrefersFQDN(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference"}
	mock.ExpectQuery(`SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("1.2.3.4", "::1", "vpn.example.com", "auto"))

	got := resolveAgentPublicEndpoint(context.Background(), db, "agent-1")
	if got != "vpn.example.com" {
		t.Fatalf("auto should prefer FQDN, got %q", got)
	}
}

func TestOvihResolveAgentPublicEndpoint_AutoFallsBackToIPv4(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference"}
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-2").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("1.2.3.4", "::1", nil, ""))

	got := resolveAgentPublicEndpoint(context.Background(), db, "agent-2")
	if got != "1.2.3.4" {
		t.Fatalf("auto with no FQDN should use IPv4, got %q", got)
	}
}

func TestOvihResolveAgentPublicEndpoint_ExplicitIPv6Preference(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference"}
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("agent-3").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("1.2.3.4", "2001:db8::5", "vpn.example.com", "ipv6"))

	got := resolveAgentPublicEndpoint(context.Background(), db, "agent-3")
	if got != "2001:db8::5" {
		t.Fatalf("ipv6 preference should return IPv6, got %q", got)
	}
}

func TestOvihResolveAgentPublicEndpoint_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT public_ipv4`).
		WithArgs("missing").
		WillReturnError(context.DeadlineExceeded)

	got := resolveAgentPublicEndpoint(context.Background(), db, "missing")
	if got != "" {
		t.Fatalf("query error should yield empty endpoint, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// resolveAgentPublicEndpoints (batch)
// ---------------------------------------------------------------------------

func TestOvihResolveAgentPublicEndpoints_EmptyInput(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	got := resolveAgentPublicEndpoints(context.Background(), db, nil)
	if len(got) != 0 {
		t.Fatalf("empty input should yield empty map, got %v", got)
	}
}

func TestOvihResolveAgentPublicEndpoints_MixedPreferences(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"agent_id", "public_ipv4", "public_ipv6", "public_fqdn", "endpoint_preference"}
	mock.ExpectQuery(`SELECT agent_id, public_ipv4`).
		WithArgs("a1", "a2", "a3").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("a1", "10.0.0.1", nil, "fqdn.a1", "fqdn").
			AddRow("a2", "10.0.0.2", nil, nil, "auto").
			AddRow("a3", nil, nil, nil, "auto")) // no endpoint -> skipped

	got := resolveAgentPublicEndpoints(context.Background(), db, []string{"a1", "a2", "a3"})
	if got["a1"] != "fqdn.a1" {
		t.Errorf("a1 fqdn preference wrong: %q", got["a1"])
	}
	if got["a2"] != "10.0.0.2" {
		t.Errorf("a2 auto->ipv4 wrong: %q", got["a2"])
	}
	if _, ok := got["a3"]; ok {
		t.Errorf("a3 with no endpoint should be omitted, got %q", got["a3"])
	}
}

func TestOvihResolveAgentPublicEndpoints_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT agent_id, public_ipv4`).
		WithArgs("x").
		WillReturnError(context.DeadlineExceeded)

	got := resolveAgentPublicEndpoints(context.Background(), db, []string{"x"})
	if len(got) != 0 {
		t.Fatalf("query error should yield empty map, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// convertOpenVPNInterfaceToResponse
// ---------------------------------------------------------------------------

func TestOvihConvertInterfaceToResponse_CopiesCoreAndPointers(t *testing.T) {
	t.Parallel()
	pid := 4242
	iface := OpenVPNInterface{}
	iface.ID = 7
	iface.AgentID = "agent-x"
	iface.InterfaceName = "tun0"
	iface.InterfaceRole = "server"
	iface.Status = "active"
	iface.ServerNetwork = ovihStrPtr("10.8.0.0/24")
	iface.ServerNetworkIPv6 = ovihStrPtr("fd00::/64")
	iface.ProcessID = &pid
	iface.Compress = ovihStrPtr("lz4")
	iface.TLSCipher = ovihStrPtr("TLS-CHACHA20")
	iface.OverlayRoutingPolicy = "manual"
	iface.PushRoutes = []string{"10.0.0.0/8"}

	resp := convertOpenVPNInterfaceToResponse(iface)

	if resp.ID != 7 || resp.AgentID != "agent-x" || resp.InterfaceName != "tun0" {
		t.Errorf("core fields not copied: %+v", resp)
	}
	if resp.ServerNetwork != "10.8.0.0/24" || resp.ServerNetworkIPv6 != "fd00::/64" {
		t.Errorf("server networks not dereferenced: %q %q", resp.ServerNetwork, resp.ServerNetworkIPv6)
	}
	if resp.ProcessID == nil || *resp.ProcessID != pid {
		t.Errorf("process id not copied: %v", resp.ProcessID)
	}
	if resp.Compress != "lz4" || resp.TLSCipher != "TLS-CHACHA20" {
		t.Errorf("compress/tlscipher not dereferenced: %q %q", resp.Compress, resp.TLSCipher)
	}
	if len(resp.PushRoutes) != 1 || resp.PushRoutes[0] != "10.0.0.0/8" {
		t.Errorf("push routes not copied: %v", resp.PushRoutes)
	}
}

func TestOvihConvertInterfaceToResponse_NilPointersStayEmpty(t *testing.T) {
	t.Parallel()
	iface := OpenVPNInterface{}
	iface.InterfaceName = "tun9"

	resp := convertOpenVPNInterfaceToResponse(iface)

	if resp.ServerNetwork != "" || resp.ServerNetworkIPv6 != "" {
		t.Errorf("nil server networks should stay empty: %q %q", resp.ServerNetwork, resp.ServerNetworkIPv6)
	}
	if resp.ProcessID != nil {
		t.Errorf("nil process id should stay nil, got %v", resp.ProcessID)
	}
	if resp.Compress != "" || resp.TLSCipher != "" {
		t.Errorf("nil compress/tlscipher should stay empty: %q %q", resp.Compress, resp.TLSCipher)
	}
}

// ---------------------------------------------------------------------------
// convertOpenVPNClientToResponse
// ---------------------------------------------------------------------------

func TestOvihConvertClientToResponse_DownloadableWhenCertPresent(t *testing.T) {
	t.Parallel()
	client := OpenVPNClient{}
	client.ID = 11
	client.InterfaceID = 3
	client.ClientName = "laptop"
	client.CertificatePEM = ovihStrPtr("-----BEGIN CERTIFICATE-----")
	client.CertificateRevoked = false
	client.AssignedIP = ovihStrPtr("10.8.0.5")
	client.VirtualAddress = ovihStrPtr("10.8.0.5")
	client.UserID = ovihStrPtr("user-1")

	resp := convertOpenVPNClientToResponse(client)

	if resp.ID != 11 || resp.ClientName != "laptop" {
		t.Errorf("core client fields not copied: %+v", resp)
	}
	if !resp.CanDownloadConfig {
		t.Errorf("non-revoked cert should be downloadable")
	}
	if resp.AssignedIP != "10.8.0.5" || resp.VirtualAddress != "10.8.0.5" {
		t.Errorf("address pointers not dereferenced: %q %q", resp.AssignedIP, resp.VirtualAddress)
	}
	if resp.UserID != "user-1" {
		t.Errorf("user id not dereferenced: %q", resp.UserID)
	}
}

func TestOvihConvertClientToResponse_RevokedNotDownloadable(t *testing.T) {
	t.Parallel()
	client := OpenVPNClient{}
	client.CertificatePEM = ovihStrPtr("-----BEGIN CERTIFICATE-----")
	client.CertificateRevoked = true

	resp := convertOpenVPNClientToResponse(client)
	if resp.CanDownloadConfig {
		t.Errorf("revoked cert must not be downloadable")
	}
}

func TestOvihConvertClientToResponse_NoCertNotDownloadable(t *testing.T) {
	t.Parallel()
	client := OpenVPNClient{}
	client.CertificatePEM = nil

	resp := convertOpenVPNClientToResponse(client)
	if resp.CanDownloadConfig {
		t.Errorf("absent cert must not be downloadable")
	}
}

// ---------------------------------------------------------------------------
// logOpenVPNControlEvent
// ---------------------------------------------------------------------------

func TestOvihLogControlEvent_InsertsRow(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	mock.ExpectExec(`INSERT INTO openvpn_control_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	ctx := context.WithValue(req.Context(), ctxKeyUserEmail, "admin@example.com")
	req = req.WithContext(ctx)

	g.logOpenVPNControlEvent("agent-1", "tun0", "start", req, true, "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestOvihLogControlEvent_SwallowsDBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	mock.ExpectExec(`INSERT INTO openvpn_control_events`).
		WillReturnError(context.DeadlineExceeded)

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	// No user_email in context -> userEmail empty branch.
	g.logOpenVPNControlEvent("agent-1", "tun0", "stop", req, false, "boom")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// validateOpenVPNRoleModeCombination
// ---------------------------------------------------------------------------

func TestOvihValidateRoleMode_LegacyValidType(t *testing.T) {
	t.Parallel()
	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceType: "server"})
	if code != 0 || msg != "" {
		t.Fatalf("valid legacy type should pass, got %d %q", code, msg)
	}
}

func TestOvihValidateRoleMode_LegacyInvalidType(t *testing.T) {
	t.Parallel()
	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceType: "bogus"})
	if code != http.StatusBadRequest || msg == "" {
		t.Fatalf("invalid legacy type should fail, got %d %q", code, msg)
	}
}

func TestOvihValidateRoleMode_RoleWithoutMode(t *testing.T) {
	t.Parallel()
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "server"})
	if code != http.StatusBadRequest {
		t.Fatalf("role without mode should fail, got %d", code)
	}
}

func TestOvihValidateRoleMode_InvalidRole(t *testing.T) {
	t.Parallel()
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "nope", InterfaceMode: "server", ListenPort: 1194})
	if code != http.StatusBadRequest {
		t.Fatalf("invalid role should fail, got %d", code)
	}
}

func TestOvihValidateRoleMode_InvalidMode(t *testing.T) {
	t.Parallel()
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "server", InterfaceMode: "nope"})
	if code != http.StatusBadRequest {
		t.Fatalf("invalid mode should fail, got %d", code)
	}
}

func TestOvihValidateRoleMode_ServerModeRequiresPort(t *testing.T) {
	t.Parallel()
	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "server", InterfaceMode: "server", ListenPort: 0})
	if code != http.StatusBadRequest || msg == "" {
		t.Fatalf("server mode with no port should fail, got %d %q", code, msg)
	}
}

func TestOvihValidateRoleMode_HybridRequiresPort(t *testing.T) {
	t.Parallel()
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "overlay", InterfaceMode: "hybrid", ListenPort: 0})
	if code != http.StatusBadRequest {
		t.Fatalf("hybrid mode with no port should fail, got %d", code)
	}
}

func TestOvihValidateRoleMode_ValidServerRoleMode(t *testing.T) {
	t.Parallel()
	code, msg := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "server", InterfaceMode: "server", ListenPort: 1194})
	if code != 0 || msg != "" {
		t.Fatalf("valid server role+mode should pass, got %d %q", code, msg)
	}
}

func TestOvihValidateRoleMode_ClientModeRejected(t *testing.T) {
	t.Parallel()
	code, _ := validateOpenVPNRoleModeCombination(OpenVPNInterfaceCreateRequest{InterfaceRole: "client", InterfaceMode: "client", ListenPort: 0})
	if code != http.StatusBadRequest {
		t.Fatalf("client mode must be rejected for OpenVPN interfaces, got %d", code)
	}
}

// ---------------------------------------------------------------------------
// coalesce* helpers + ptrToString
// ---------------------------------------------------------------------------

func TestOvihCoalesceHelpers(t *testing.T) {
	t.Parallel()
	if coalesceString("new", "old") != "new" || coalesceString("", "old") != "old" {
		t.Errorf("coalesceString wrong")
	}
	if got := coalesceStringPtr("new", nil); got == nil || *got != "new" {
		t.Errorf("coalesceStringPtr non-empty wrong: %v", got)
	}
	keep := "keep"
	if got := coalesceStringPtr("", &keep); got != &keep {
		t.Errorf("coalesceStringPtr empty should keep existing pointer")
	}
	if got := coalesceStringPtrFromString("new", nil); got == nil || *got != "new" {
		t.Errorf("coalesceStringPtrFromString wrong")
	}
	if coalesceInt(5, 9) != 5 || coalesceInt(0, 9) != 9 {
		t.Errorf("coalesceInt wrong")
	}
	n := 3
	if coalesceIntPtr(&n, 7) != 3 || coalesceIntPtr(nil, 7) != 7 {
		t.Errorf("coalesceIntPtr wrong")
	}
	if !coalesceBool(true, false) || coalesceBool(false, false) {
		t.Errorf("coalesceBool wrong")
	}
	if got := coalesceStringSlice([]string{"a"}, []string{"b"}); len(got) != 1 || got[0] != "a" {
		t.Errorf("coalesceStringSlice new wrong: %v", got)
	}
	if got := coalesceStringSlice(nil, []string{"b"}); len(got) != 1 || got[0] != "b" {
		t.Errorf("coalesceStringSlice empty should keep existing: %v", got)
	}
	s := "ptr"
	if ptrToString(&s) != "ptr" || ptrToString(nil) != "" {
		t.Errorf("ptrToString wrong")
	}
}

// ---------------------------------------------------------------------------
// resolveOpenVPNPushDNS
// ---------------------------------------------------------------------------

func TestOvihResolveOpenVPNPushDNS_PrependsAgentDNS(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	mock.ExpectQuery(`SELECT dns_ipv4_primary FROM agent_configurations`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.8.0.1"))

	got := g.resolveOpenVPNPushDNS(context.Background(), []string{"1.1.1.1", "10.8.0.1"}, "agent-1")
	// Agent DNS first, then non-duplicate explicit entries.
	if len(got) != 2 || got[0] != "10.8.0.1" || got[1] != "1.1.1.1" {
		t.Fatalf("expected agent DNS first + dedup, got %v", got)
	}
}

func TestOvihResolveOpenVPNPushDNS_NoAgentDNS(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}

	mock.ExpectQuery(`SELECT dns_ipv4_primary FROM agent_configurations`).
		WithArgs("agent-2").
		WillReturnError(context.DeadlineExceeded)

	got := g.resolveOpenVPNPushDNS(context.Background(), []string{"9.9.9.9"}, "agent-2")
	if len(got) != 1 || got[0] != "9.9.9.9" {
		t.Fatalf("with no agent DNS, explicit entries pass through, got %v", got)
	}
}
