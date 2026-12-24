package main

// Tests for unified_vpn_repository.go.
//
// Three notable patterns this repo exercises that the test fixtures
// have to mirror:
//   1. Each interface row in ListInterfaces triggers twinInfoFor(), which
//      does TWO extra queries (clone-lookup QueryRow + source-clone Query).
//      Per-row test fixtures therefore need 2 follow-up Expect* calls.
//   2. Each WireGuard connection row triggers ComputeWGClientAllowedIPsBase
//      to populate ClientAllowedIPs -- no extra DB calls but the assertion
//      must check the computed string.
//   3. ListExitPoints calls GetExitPointStats() at the end to compute
//      atomic stats -- main-query expectations must be followed by the
//      stats COUNT(*) expectation.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newUnifiedVPNRepoForTest(t *testing.T) (*UnifiedVPNRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewUnifiedVPNRepository(db), mock
}

// 23-column SELECT used by ListInterfaces and GetInterface.
var unifiedInterfaceCols = []string{
	"protocol", "id", "agent_id", "interface_name", "interface_type",
	"interface_role", "interface_mode", "listen_port", "network_address",
	"server_network", "dns_servers", "mtu", "has_private_key", "public_key",
	"status", "overlay_provider_interface_id", "overlay_routing_policy",
	"autostart", "connection_count", "connected_count", "created_at", "updated_at",
	"obfuscation_enabled",
}

// SELECT used by ListConnections / GetConnection / GetInterfaceConnections.
var unifiedConnectionCols = []string{
	"protocol", "id", "interface_id", "interface_name", "agent_id",
	"connection_name", "identifier", "certificate_cn", "endpoint",
	"assigned_networks", "peer_networks", "server_networks", "persistent_keepalive", "is_connected",
	"last_handshake_time", "transfer_rx", "transfer_tx",
	"routing_provider_peer_id", "routing_policy", "created_at", "updated_at",
	"peer_type", "client_type", "interface_role", "user_id",
	"obfuscation_enabled", "tunnel_address",
}

// 14-column SELECT used by ListExitPoints.
var unifiedExitPointListCols = []string{
	"exit_vpn_type", "exit_id", "exit_name", "country_code", "city",
	"endpoint", "health_status", "latency_ms",
	"direct_interface_id", "direct_interface_name", "direct_agent_id",
	"created_at", "updated_at", "dns_only", "geo_country_code",
}

// 13-column SELECT used by GetExitPoint / GetInterfaceExitPoints (no dns_only).
var unifiedExitPointSingleCols = []string{
	"exit_vpn_type", "exit_id", "exit_name", "country_code", "city",
	"endpoint", "health_status", "latency_ms",
	"direct_interface_id", "direct_interface_name", "direct_agent_id",
	"created_at", "updated_at",
}

// expectTwinInfoEmpty queues the two twinInfoFor lookups that fire for
// every interface scanned in ListInterfaces. Both come back empty so the
// helper returns ("", 0, false, 0).
func expectTwinInfoEmpty(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`SELECT source_interface_id, id, autosync FROM interface_twins WHERE protocol=\$1 AND clone_interface_id=\$2`).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`SELECT clone_interface_id, id, autosync FROM interface_twins WHERE protocol=\$1 AND source_interface_id=\$2`).
		WillReturnRows(sqlmock.NewRows([]string{"clone_interface_id", "id", "autosync"}))
}

// ============================================================================
// NewUnifiedVPNRepository
// ============================================================================

func TestNewUnifiedVPNRepository(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewUnifiedVPNRepository(db)
	if r == nil || r.db == nil {
		t.Fatal("constructor did not initialise repo")
	}
}

// ============================================================================
// scanNullableTime (pure helper)
// ============================================================================

func TestScanNullableTime(t *testing.T) {
	t.Parallel()
	var dst time.Time
	now := time.Now()
	scanNullableTime(&dst, sql.NullTime{Valid: true, Time: now})
	if !dst.Equal(now) {
		t.Errorf("valid case: got %v want %v", dst, now)
	}
	// Invalid NullTime should leave dst unchanged.
	dst = time.Time{}
	scanNullableTime(&dst, sql.NullTime{Valid: false})
	if !dst.IsZero() {
		t.Errorf("invalid case should leave dst zero, got %v", dst)
	}
}

// ============================================================================
// ListInterfaces
// ============================================================================

func TestUnifiedVPNRepo_ListInterfaces_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)

	// COUNT query
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*FROM unified_vpn_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// Main query with 1 row -> exercises ALL nullable-field unwrap branches
	mtu := int64(1420)
	overlayID := int64(7)
	mock.ExpectQuery(`FROM unified_vpn_interfaces.*ORDER BY created_at DESC LIMIT`).
		WillReturnRows(sqlmock.NewRows(unifiedInterfaceCols).AddRow(
			"wireguard", 1, "agent-1", "wg0", "server",
			"server", "hybrid", 51820, "10.0.0.1/24",
			"10.0.0.0/24", "8.8.8.8", mtu, true, "pubkey1==",
			"active", overlayID, "auto",
			true, 5, 3, now, now, true,
		))

	// twinInfoFor for that row
	expectTwinInfoEmpty(mock)

	got, err := r.ListInterfaces(context.Background(), UnifiedInterfaceFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || len(got.Interfaces) != 1 {
		t.Fatalf("got = %+v", got)
	}
	iface := got.Interfaces[0]
	if iface.Protocol != "wireguard" || !iface.ObfuscationEnabled {
		t.Errorf("iface = %+v", iface)
	}
	// All nullable pointers should be populated.
	if iface.NetworkAddress == nil || *iface.NetworkAddress != "10.0.0.1/24" {
		t.Errorf("NetworkAddress not unwrapped: %v", iface.NetworkAddress)
	}
	if iface.MTU == nil || *iface.MTU != 1420 {
		t.Errorf("MTU not unwrapped: %v", iface.MTU)
	}
	if iface.OverlayProviderInterfaceID == nil || *iface.OverlayProviderInterfaceID != 7 {
		t.Errorf("OverlayProviderInterfaceID = %v", iface.OverlayProviderInterfaceID)
	}
	// Default page/pageSize defaulting (0 -> 20 / 1).
	if got.Page != 1 || got.PageSize != 20 {
		t.Errorf("page defaults: page=%d size=%d", got.Page, got.PageSize)
	}
	if got.TotalPages != 1 {
		t.Errorf("TotalPages = %d", got.TotalPages)
	}
}

func TestUnifiedVPNRepo_ListInterfaces_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	// All 5 filter pointers set -> 5 AND clauses appended.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*AND protocol = \$1.*AND agent_id = \$2.*AND interface_role = \$3.*AND status = \$4.*AND interface_name ILIKE \$5`).
		WithArgs("wireguard", "agent-1", "server", "active", "%wg%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_interfaces.*AND protocol = \$1.*ORDER BY created_at DESC LIMIT \$6 OFFSET \$7`).
		WithArgs("wireguard", "agent-1", "server", "active", "%wg%", 50, 0).
		WillReturnRows(sqlmock.NewRows(unifiedInterfaceCols))
	proto := "wireguard"
	agentID := "agent-1"
	role := "server"
	status := "active"
	search := "wg"
	got, err := r.ListInterfaces(context.Background(), UnifiedInterfaceFilter{
		Protocol: &proto, AgentID: &agentID, Role: &role, Status: &status, Search: &search,
		Page: 1, PageSize: 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 || len(got.Interfaces) != 0 {
		t.Errorf("expected empty, got %+v", got)
	}
}

func TestUnifiedVPNRepo_ListInterfaces_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	if _, err := r.ListInterfaces(context.Background(), UnifiedInterfaceFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_ListInterfaces_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).WillReturnError(errors.New("list boom"))
	if _, err := r.ListInterfaces(context.Background(), UnifiedInterfaceFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_ListInterfaces_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"protocol"}).AddRow("wireguard"))
	if _, err := r.ListInterfaces(context.Background(), UnifiedInterfaceFilter{}); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetInterface
// ============================================================================

func TestUnifiedVPNRepo_GetInterface_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_vpn_interfaces\s+WHERE protocol = \$1 AND id = \$2`).
		WithArgs("wireguard", 1).
		WillReturnRows(sqlmock.NewRows(unifiedInterfaceCols).AddRow(
			"wireguard", 1, "agent-1", "wg0", "server",
			"server", "hybrid", 51820, "10.0.0.1/24",
			nil, nil, nil, false, nil, // null fields
			"active", nil, nil,
			false, 0, 0, now, now, false,
		))
	got, err := r.GetInterface(context.Background(), "wireguard", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.InterfaceName != "wg0" {
		t.Errorf("got = %+v", got)
	}
	// Null fields stayed nil.
	if got.MTU != nil || got.PublicKey != nil {
		t.Errorf("expected nil nullable fields: MTU=%v PublicKey=%v", got.MTU, got.PublicKey)
	}
}

func TestUnifiedVPNRepo_GetInterface_NotFoundReturnsNilNil(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetInterface(context.Background(), "wireguard", 99)
	// Production returns (nil, nil) on ErrNoRows -- caller-friendly contract.
	if got != nil || err != nil {
		t.Errorf("ErrNoRows -> (nil, nil) contract violated: got=%v err=%v", got, err)
	}
}

func TestUnifiedVPNRepo_GetInterface_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterface(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetInterfaceStats (calls stored function)
// ============================================================================

func TestUnifiedVPNRepo_GetInterfaceStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT \* FROM get_unified_vpn_interface_stats\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "active", "wg", "ovpn", "ipsec", "total_conn", "connected",
		}).AddRow(10, 8, 5, 3, 2, 50, 30))
	stats, err := r.GetInterfaceStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalInterfaces != 10 || stats.WireGuardCount != 5 || stats.ConnectedConnections != 30 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestUnifiedVPNRepo_GetInterfaceStats_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`get_unified_vpn_interface_stats`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterfaceStats(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ListConnections
// ============================================================================

func TestUnifiedVPNRepo_ListConnections_WireGuardRow(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*FROM unified_vpn_connections`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM unified_vpn_connections.*ORDER BY created_at DESC LIMIT`).
		WillReturnRows(sqlmock.NewRows(unifiedConnectionCols).AddRow(
			"wireguard", 1, 10, "wg0", "agent-1",
			"client-1", "pubkey-abc", nil, "1.2.3.4:51820",
			"10.0.0.5/32", "10.0.0.0/24", "10.0.0.0/24", int64(25), true,
			now, int64(1024), int64(2048),
			nil, nil, now, now,
			"client", "", "server", "user-99",
			false, "10.8.0.7",
		))
	got, err := r.ListConnections(context.Background(), UnifiedConnectionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || len(got.Connections) != 1 {
		t.Fatalf("got = %+v", got)
	}
	conn := got.Connections[0]
	if conn.Protocol != "wireguard" || conn.UserID == nil || *conn.UserID != "user-99" {
		t.Errorf("conn = %+v", conn)
	}
	// WireGuard branch should populate ClientAllowedIPs.
	if conn.ClientAllowedIPs == "" {
		t.Error("ClientAllowedIPs should be computed for WireGuard")
	}
	if conn.LastHandshake == nil {
		t.Error("LastHandshake should be unwrapped")
	}
}

func TestUnifiedVPNRepo_ListConnections_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*AND protocol = \$1.*AND interface_id = \$2.*AND agent_id = \$3.*AND is_connected = \$4.*AND \(connection_name ILIKE \$5.*u\.email ILIKE \$5`).
		WithArgs("openvpn", 5, "agent-1", true, "%client%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_connections.*ORDER BY created_at DESC LIMIT \$6 OFFSET \$7`).
		WithArgs("openvpn", 5, "agent-1", true, "%client%", 10, 0).
		WillReturnRows(sqlmock.NewRows(unifiedConnectionCols))
	proto := "openvpn"
	ifaceID := 5
	agentID := "agent-1"
	connected := true
	search := "client"
	got, err := r.ListConnections(context.Background(), UnifiedConnectionFilter{
		Protocol: &proto, InterfaceID: &ifaceID, AgentID: &agentID,
		IsConnected: &connected, Search: &search, Page: 1, PageSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 {
		t.Errorf("Total = %d", got.Total)
	}
}

func TestUnifiedVPNRepo_ListConnections_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	if _, err := r.ListConnections(context.Background(), UnifiedConnectionFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_ListConnections_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnError(errors.New("list boom"))
	if _, err := r.ListConnections(context.Background(), UnifiedConnectionFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_ListConnections_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WillReturnRows(sqlmock.NewRows([]string{"protocol"}).AddRow("wireguard"))
	if _, err := r.ListConnections(context.Background(), UnifiedConnectionFilter{}); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetConnection
// ============================================================================

func TestUnifiedVPNRepo_GetConnection_WireGuard(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	serverNets := "10.0.0.0/24"
	mock.ExpectQuery(`FROM unified_vpn_connections\s+WHERE protocol = \$1 AND id = \$2`).
		WithArgs("wireguard", 1).
		WillReturnRows(sqlmock.NewRows(unifiedConnectionCols).AddRow(
			"wireguard", 1, 10, "wg0", "agent-1",
			"peer-1", "pubkey", "cert-cn", "1.2.3.4:51820",
			"10.0.0.5/32", "10.0.0.0/24", serverNets, int64(25), true,
			now, int64(100), int64(200),
			int64(5), "default", now, now,
			"client", "", "server", "user-1",
			true, "10.8.0.7",
		))
	got, err := r.GetConnection(context.Background(), "wireguard", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Protocol != "wireguard" {
		t.Fatalf("got = %+v", got)
	}
	// All nullable pointers should be populated since we passed non-null values.
	if got.Identifier == nil || got.CertificateCN == nil || got.Endpoint == nil ||
		got.AssignedNetworks == nil || got.PeerNetworks == nil || got.ServerNetworks == nil ||
		got.PersistentKeepalive == nil || got.LastHandshake == nil ||
		got.RoutingProviderPeerID == nil || got.RoutingPolicy == nil || got.UserID == nil {
		t.Errorf("nullable field unwrap failed: %+v", got)
	}
	// WireGuard branch should compute ClientAllowedIPs.
	if got.ClientAllowedIPs == "" {
		t.Error("ClientAllowedIPs should be computed")
	}
}

func TestUnifiedVPNRepo_GetConnection_OpenVPNSkipsCompute(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WillReturnRows(sqlmock.NewRows(unifiedConnectionCols).AddRow(
			"openvpn", 1, 10, "tun0", "agent-1",
			"client-1", nil, "CN=client1", nil,
			nil, nil, nil, nil, false,
			nil, int64(0), int64(0),
			nil, nil, now, now,
			"", "standard", "server", nil,
			false, "",
		))
	got, err := r.GetConnection(context.Background(), "openvpn", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Protocol != "openvpn" {
		t.Errorf("got = %+v", got)
	}
	// OpenVPN branch should skip the ClientAllowedIPs compute.
	if got.ClientAllowedIPs != "" {
		t.Errorf("ClientAllowedIPs should be empty for OpenVPN, got %q", got.ClientAllowedIPs)
	}
}

func TestUnifiedVPNRepo_GetConnection_NotFoundReturnsNilNil(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetConnection(context.Background(), "wireguard", 99)
	if got != nil || err != nil {
		t.Errorf("ErrNoRows -> (nil, nil): got=%v err=%v", got, err)
	}
}

func TestUnifiedVPNRepo_GetConnection_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnError(errors.New("boom"))
	if _, err := r.GetConnection(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetInterfaceConnections
// ============================================================================

func TestUnifiedVPNRepo_GetInterfaceConnections_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_vpn_connections\s+WHERE protocol = \$1 AND interface_id = \$2\s+ORDER BY connection_name`).
		WithArgs("wireguard", 10).
		WillReturnRows(sqlmock.NewRows(unifiedConnectionCols).AddRow(
			"wireguard", 1, 10, "wg0", "agent-1",
			"peer-a", "pubA", nil, nil,
			nil, nil, "10.0.0.0/24", nil, true,
			now, int64(0), int64(0),
			nil, nil, now, now,
			"client", "", "server", nil,
			false, "10.8.0.7",
		))
	got, err := r.GetInterfaceConnections(context.Background(), "wireguard", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	// ClientAllowedIPs computed for WireGuard.
	if got[0].ClientAllowedIPs == "" {
		t.Error("ClientAllowedIPs should be computed")
	}
}

func TestUnifiedVPNRepo_GetInterfaceConnections_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterfaceConnections(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_GetInterfaceConnections_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_vpn_connections`).
		WillReturnRows(sqlmock.NewRows([]string{"protocol"}).AddRow("wg"))
	if _, err := r.GetInterfaceConnections(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListExitPoints (followed by GetExitPointStats call)
// ============================================================================

func TestUnifiedVPNRepo_ListExitPoints_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*FROM unified_provider_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM unified_provider_exits.*ORDER BY country_code, exit_name LIMIT`).
		WillReturnRows(sqlmock.NewRows(unifiedExitPointListCols).AddRow(
			"wireguard", "exit-1", "London-1", "GB", "London",
			"1.2.3.4:51820", "healthy", int64(25),
			int64(7), "wg-exit", "agent-1",
			now, now, false, "RO",
		))
	// GetExitPointStats follow-up call
	mock.ExpectQuery(`FROM unified_provider_exits$`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "healthy", "wg", "ovpn", "connected", "countries",
		}).AddRow(10, 8, 5, 5, 8, 3))

	got, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || len(got.Exits) != 1 {
		t.Fatalf("got = %+v", got)
	}
	exit := got.Exits[0]
	if exit.GeoCountryCode == nil || *exit.GeoCountryCode != "RO" {
		t.Fatalf("geo country mismatch not exposed: %+v", exit.GeoCountryCode)
	}
	// healthy -> IsConnected=true
	if !exit.IsConnected {
		t.Error("healthy exit should be IsConnected=true")
	}
	if exit.CountryCode == nil || *exit.CountryCode != "GB" {
		t.Errorf("CountryCode unwrap failed: %v", exit.CountryCode)
	}
	if got.Stats == nil || got.Stats.TotalExits != 10 {
		t.Errorf("stats not populated: %+v", got.Stats)
	}
}

func TestUnifiedVPNRepo_ListExitPoints_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM \(.*AND exit_vpn_type = \$1.*AND direct_interface_id = \$2.*AND health_status = \$3.*AND country_code = \$4.*AND \(exit_name ILIKE \$5`).
		WithArgs("wireguard", 7, "healthy", "GB", "%lon%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_provider_exits.*ORDER BY country_code, exit_name LIMIT \$6 OFFSET \$7`).
		WithArgs("wireguard", 7, "healthy", "GB", "%lon%", 100, 0).
		WillReturnRows(sqlmock.NewRows(unifiedExitPointListCols))
	mock.ExpectQuery(`FROM unified_provider_exits$`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "healthy", "wg", "ovpn", "connected", "countries",
		}).AddRow(0, 0, 0, 0, 0, 0))
	proto := "wireguard"
	ifaceID := 7
	health := "healthy"
	cc := "GB"
	search := "lon"
	got, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{
		Protocol: &proto, InterfaceID: &ifaceID, HealthStatus: &health,
		CountryCode: &cc, Search: &search, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 {
		t.Errorf("Total = %d", got.Total)
	}
}

func TestUnifiedVPNRepo_ListExitPoints_PageSizeClamp(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	// pageSize > 500 should clamp to 500.
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_provider_exits.*LIMIT \$1 OFFSET \$2`).
		WithArgs(500, 0). // clamped from 9999
		WillReturnRows(sqlmock.NewRows(unifiedExitPointListCols))
	mock.ExpectQuery(`FROM unified_provider_exits$`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "healthy", "wg", "ovpn", "connected", "countries",
		}).AddRow(0, 0, 0, 0, 0, 0))
	got, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{PageSize: 9999})
	if err != nil {
		t.Fatal(err)
	}
	if got.PageSize != 500 {
		t.Errorf("PageSize should be clamped to 500, got %d", got.PageSize)
	}
}

func TestUnifiedVPNRepo_ListExitPoints_StatsErrorTolerated(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_provider_exits.*LIMIT`).
		WillReturnRows(sqlmock.NewRows(unifiedExitPointListCols))
	// Stats query fails -> production logs Warning but does NOT propagate.
	mock.ExpectQuery(`FROM unified_provider_exits$`).WillReturnError(errors.New("stats boom"))
	got, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Stats != nil {
		t.Errorf("Stats should be nil when stats query fails, got %+v", got.Stats)
	}
}

func TestUnifiedVPNRepo_ListExitPoints_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("boom"))
	if _, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_ListExitPoints_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM unified_provider_exits.*LIMIT`).WillReturnError(errors.New("boom"))
	if _, err := r.ListExitPoints(context.Background(), UnifiedExitPointFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetExitPoint
// ============================================================================

func TestUnifiedVPNRepo_GetExitPoint_HealthyConnected(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_provider_exits\s+WHERE exit_vpn_type = \$1 AND exit_id = \$2`).
		WithArgs("wireguard", "exit-1").
		WillReturnRows(sqlmock.NewRows(unifiedExitPointSingleCols).AddRow(
			"wireguard", "exit-1", "London", "GB", "London",
			"1.2.3.4:51820", "healthy", int64(25),
			int64(7), "wg-exit", "agent-1",
			now, now,
		))
	got, err := r.GetExitPoint(context.Background(), "wireguard", "exit-1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.IsConnected {
		t.Errorf("healthy -> IsConnected, got %+v", got)
	}
}

func TestUnifiedVPNRepo_GetExitPoint_OfflineNotConnected(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_provider_exits`).
		WillReturnRows(sqlmock.NewRows(unifiedExitPointSingleCols).AddRow(
			"wireguard", "exit-2", "Berlin", nil, nil,
			nil, "offline", nil,
			nil, nil, nil,
			now, now,
		))
	got, err := r.GetExitPoint(context.Background(), "wireguard", "exit-2")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.IsConnected {
		t.Errorf("offline -> NOT IsConnected, got %+v", got)
	}
}

func TestUnifiedVPNRepo_GetExitPoint_NotFoundReturnsNilNil(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_provider_exits`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetExitPoint(context.Background(), "wg", "missing")
	if got != nil || err != nil {
		t.Errorf("ErrNoRows -> (nil, nil): got=%v err=%v", got, err)
	}
}

func TestUnifiedVPNRepo_GetExitPoint_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_provider_exits`).WillReturnError(errors.New("boom"))
	if _, err := r.GetExitPoint(context.Background(), "wg", "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetExitPointStats
// ============================================================================

func TestUnifiedVPNRepo_GetExitPointStats_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`COUNT\(\*\) AS total_exits.*COUNT\(DISTINCT country_code\)`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total", "healthy", "wg", "ovpn", "connected", "countries",
		}).AddRow(15, 12, 8, 7, 12, 5))
	stats, err := r.GetExitPointStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalExits != 15 || stats.CountriesCount != 5 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestUnifiedVPNRepo_GetExitPointStats_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`COUNT\(\*\) AS total_exits`).WillReturnError(errors.New("boom"))
	if _, err := r.GetExitPointStats(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetInterfaceExitPoints
// ============================================================================

func TestUnifiedVPNRepo_GetInterfaceExitPoints_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM unified_provider_exits\s+WHERE direct_interface_type = \$1 AND direct_interface_id = \$2`).
		WithArgs("wireguard", 7).
		WillReturnRows(sqlmock.NewRows(unifiedExitPointSingleCols).
			AddRow("wireguard", "exit-1", "London", "GB", "London",
				"1.2.3.4", "healthy", int64(10),
				int64(7), "wg-exit", "agent-1", now, now).
			AddRow("wireguard", "exit-2", "Paris", "FR", nil,
				nil, "degraded", nil,
				nil, nil, nil, now, now))
	got, err := r.GetInterfaceExitPoints(context.Background(), "wireguard", 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// Both healthy and degraded -> IsConnected.
	if !got[0].IsConnected || !got[1].IsConnected {
		t.Errorf("both should be IsConnected, got %+v", got)
	}
	// Row 0 has all NullString fields populated; row 1 has nulls.
	if got[0].City == nil || *got[0].City != "London" {
		t.Errorf("row0 City = %v", got[0].City)
	}
	if got[1].City != nil {
		t.Errorf("row1 City should be nil, got %v", got[1].City)
	}
}

func TestUnifiedVPNRepo_GetInterfaceExitPoints_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_provider_exits`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterfaceExitPoints(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnifiedVPNRepo_GetInterfaceExitPoints_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newUnifiedVPNRepoForTest(t)
	mock.ExpectQuery(`FROM unified_provider_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"protocol"}).AddRow("wireguard"))
	if _, err := r.GetInterfaceExitPoints(context.Background(), "wg", 1); err == nil {
		t.Fatal("expected scan error")
	}
}
