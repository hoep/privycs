package main

// WS5 monolith-grind coverage for unified_routing_engine_cross_protocol.go.
//
// Scope: PURE command/selection computation plus sqlmock-driven DB
// retrieval methods. No exec/systemctl/ip/wg shell-outs are reached
// from any function under test. Geo paths feed a PRIVATE last-seen IP
// (10.x) so GeoIPLookup.Lookup returns nil WITHOUT a network call,
// keeping the test offline and race-clean.
//
// All identifiers use the urxCov / TestUrxCov prefix to avoid collisions
// with the existing unified-routing test helpers (ureCovEngine etc.).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// urxCovEngine builds a UnifiedRoutingEngine wired to a sqlmock DB.
func urxCovEngine(t *testing.T) (*UnifiedRoutingEngine, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return db })
	return eng, mock, func() { _ = db.Close() }
}

// ----------------------------------------------------------------------------
// BuildRoutingCommand -- PURE struct assembly
// ----------------------------------------------------------------------------

func TestUrxCovBuildRoutingCommand_MapsFields(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	exit := &UnifiedExitSelection{
		ExitID:     77,
		Protocol:   ExitProtocolOpenVPN,
		Namespace:  "ns-o",
		VethHost:   "10.1.0.1",
		VethNs:     "10.1.0.2",
		VethSubnet: "10.1.0.0/30",
		TunnelIP:   "10.2.0.1",
		OverlayMTU: 1380,
	}
	cmd := eng.BuildRoutingCommand(5, ClientProtocolWireGuard, "10.8.0.5/32", exit)
	if cmd.Command != "apply_cross_protocol_routing" {
		t.Errorf("command verb: %q", cmd.Command)
	}
	if cmd.ClientID != 5 || cmd.ClientProtocol != "wireguard" || cmd.ClientNetwork != "10.8.0.5/32" {
		t.Errorf("client fields wrong: %+v", cmd)
	}
	if cmd.ExitID != 77 || cmd.ExitProtocol != "openvpn" {
		t.Errorf("exit fields wrong: %+v", cmd)
	}
	if cmd.Namespace != "ns-o" || cmd.VethSubnet != "10.1.0.0/30" || cmd.OverlayMTU != 1380 {
		t.Errorf("namespace/veth/mtu fields wrong: %+v", cmd)
	}
	// RequestID is a uniqueness token; just check it's wired with the prefix.
	if !strings.HasPrefix(cmd.RequestID, "route-wireguard-5-") {
		t.Errorf("request id format: %q", cmd.RequestID)
	}
}

// ----------------------------------------------------------------------------
// getExitByID -- protocol dispatch + unknown-protocol error
// ----------------------------------------------------------------------------

func TestUrxCovGetExitByID_UnknownProtocol(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	_, err := eng.getExitByID(context.Background(), 1, ExitProtocol("carrier-pigeon"))
	if err == nil || !strings.Contains(err.Error(), "unknown exit protocol") {
		t.Fatalf("expected unknown protocol error, got %v", err)
	}
}

func TestUrxCovGetExitByID_WireGuardDispatch(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"is_connected", "health_status", "interface_id", "mtu",
		}).AddRow(42, "exit-de", "DE", "Berlin", 11.0, true, "healthy", 3, 1400))

	exit, err := eng.getExitByID(context.Background(), 42, ExitProtocolWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit.ExitID != 42 || exit.Protocol != ExitProtocolWireGuard {
		t.Errorf("WG dispatch mapping wrong: %+v", exit)
	}
}

// ----------------------------------------------------------------------------
// getClientInterfaceInfo -- WG + OpenVPN branches
// ----------------------------------------------------------------------------

func TestUrxCovGetClientInterfaceInfo_WireGuard(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("interface_id FROM wireguard_peers").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(9))

	id, vpnType := eng.getClientInterfaceInfo(context.Background(), 5, ClientProtocolWireGuard)
	if id != 9 || vpnType != "wireguard" {
		t.Errorf("expected (9, wireguard), got (%d, %s)", id, vpnType)
	}
}

func TestUrxCovGetClientInterfaceInfo_OpenVPNNotFound(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	// OpenVPN branch with no row -> (0, "").
	mock.ExpectQuery("FROM openvpn_clients").
		WithArgs(8).
		WillReturnError(sql.ErrNoRows)

	id, vpnType := eng.getClientInterfaceInfo(context.Background(), 8, ClientProtocolOpenVPN)
	if id != 0 || vpnType != "" {
		t.Errorf("expected (0, \"\") on no row, got (%d, %s)", id, vpnType)
	}
}

// ----------------------------------------------------------------------------
// selectExitFromPoolForClient -- PURE policy/filter computation
// ----------------------------------------------------------------------------

func urxCovPool() []*UnifiedPoolExit {
	return []*UnifiedPoolExit{
		{ExitID: "10", ExitName: "wg-de", ExitVPNType: ExitProtocolWireGuard, CountryCode: "DE", LatencyMs: 12, Priority: 1},
		{ExitID: "20", ExitName: "ovpn-us", ExitVPNType: ExitProtocolOpenVPN, CountryCode: "US", LatencyMs: 40, Priority: 2},
	}
}

func TestUrxCovSelectFromPoolForClient_Empty(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	_, err := eng.selectExitFromPoolForClient(context.Background(), 1, ClientProtocolWireGuard, UnifiedPolicyManual, PreferAny, nil)
	if err == nil {
		t.Fatal("empty pool must error")
	}
}

func TestUrxCovSelectFromPoolForClient_PreferenceFilters(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	sel, err := eng.selectExitFromPoolForClient(context.Background(), 1, ClientProtocolWireGuard, UnifiedPolicyManual, PreferOpenVPN, urxCovPool())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.Protocol != ExitProtocolOpenVPN || sel.ExitID != 20 {
		t.Errorf("OpenVPN preference should pick exit 20, got %+v", sel)
	}
}

func TestUrxCovSelectFromPoolForClient_RoundRobinRotates(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	pool := []*UnifiedPoolExit{
		{ExitID: "10", ExitVPNType: ExitProtocolWireGuard, CountryCode: "DE", Priority: 1},
		{ExitID: "11", ExitVPNType: ExitProtocolWireGuard, CountryCode: "FR", Priority: 2},
	}
	// First call advances index to 1 -> selects pool[1] (id 11).
	sel, err := eng.selectExitFromPoolForClient(context.Background(), 1, ClientProtocolWireGuard, UnifiedPolicyRoundRobin, PreferWireGuard, pool)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 11 {
		t.Errorf("first round-robin tick should land on exit 11, got %+v", sel)
	}
}

// ----------------------------------------------------------------------------
// getClientCountryForCrossProtocol -- WG path, stored-country fallback
// ----------------------------------------------------------------------------

func TestUrxCovGetClientCountry_StoredFallback(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	// Private IP (no geo network call) + a stored country -> stored used.
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"last_seen_ip", "country"}).AddRow("10.0.0.9", "DE"))

	got := eng.getClientCountryForCrossProtocol(context.Background(), 5, ClientProtocolWireGuard)
	if got != "DE" {
		t.Errorf("expected stored country DE, got %q", got)
	}
}

// ----------------------------------------------------------------------------
// selectManualExitForClient -- ErrNoRows + WG dispatch
// ----------------------------------------------------------------------------

func TestUrxCovSelectManualExitForClient_NoAssignment(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{"exit_id", "exit_type"}))

	_, err := eng.selectManualExitForClient(context.Background(), 99, ClientProtocolWireGuard)
	if err == nil || !strings.Contains(err.Error(), "no manual exit assigned") {
		t.Fatalf("expected no-assignment error, got %v", err)
	}
}

func TestUrxCovSelectManualExitForClient_WireGuard(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"exit_id", "exit_type"}).AddRow(42, "wireguard"))
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"is_connected", "health_status", "interface_id", "mtu",
		}).AddRow(42, "exit-de", "DE", "Berlin", 11.0, true, "healthy", 3, 1400))

	sel, err := eng.selectManualExitForClient(context.Background(), 5, ClientProtocolWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 42 || sel.Protocol != ExitProtocolWireGuard {
		t.Errorf("expected WG exit 42, got %+v", sel)
	}
}

// ----------------------------------------------------------------------------
// UpdateRoutingRule -- WG upsert happy + error
// ----------------------------------------------------------------------------

func TestUrxCovUpdateRoutingRule_WireGuardHappy(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectExec("INTO peer_routing_rules").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := eng.UpdateRoutingRule(context.Background(), 5, ClientProtocolWireGuard, 42, ExitProtocolWireGuard, UnifiedPolicyManual, PreferWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUrxCovUpdateRoutingRule_WireGuardError(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectExec("INTO peer_routing_rules").
		WillReturnError(errors.New("conflict boom"))

	err := eng.UpdateRoutingRule(context.Background(), 5, ClientProtocolWireGuard, 42, ExitProtocolOpenVPN, UnifiedPolicyManual, PreferOpenVPN)
	if err == nil || !strings.Contains(err.Error(), "failed to update routing rule") {
		t.Fatalf("expected wrapped update error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// GetRoutingAssignment -- WG happy mapping + ErrNoRows
// ----------------------------------------------------------------------------

func TestUrxCovGetRoutingAssignment_WireGuardHappy(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules r").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{
			"peer_name", "agent_id", "routing_policy", "exit_protocol",
			"exit_id", "exit_name", "namespace",
		}).AddRow("client-a", "agent-1", "manual", "wireguard", 42, "exit-de", "ns-exit"))

	asg, err := eng.GetRoutingAssignment(context.Background(), 5, ClientProtocolWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if asg.ClientName != "client-a" || asg.ExitID != 42 || asg.ExitName != "exit-de" {
		t.Errorf("assignment mapping wrong: %+v", asg)
	}
	if asg.ExitProtocol != ExitProtocolWireGuard || asg.Namespace != "ns-exit" {
		t.Errorf("protocol/namespace mapping wrong: %+v", asg)
	}
	if !asg.IsActive {
		t.Error("IsActive must be true when ExitID > 0")
	}
}

func TestUrxCovGetRoutingAssignment_NoRows(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules r").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{
			"peer_name", "agent_id", "routing_policy", "exit_protocol",
			"exit_id", "exit_name", "namespace",
		}))

	_, err := eng.GetRoutingAssignment(context.Background(), 99, ClientProtocolWireGuard)
	if err == nil || !strings.Contains(err.Error(), "no routing assignment found") {
		t.Fatalf("expected no-assignment error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// findClientsOnUnhealthyExitsInline -- 10-column scan + DB error
// ----------------------------------------------------------------------------

func TestUrxCovFindClientsInline_Rows(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	cols := []string{
		"client_protocol", "client_id", "client_name", "client_network", "agent_id",
		"exit_protocol", "current_exit_id", "current_exit_name",
		"routing_policy", "protocol_pref",
	}
	mock.ExpectQuery("").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("wireguard", 5, "client-a", "10.8.0.5/32", "agent-1",
				"openvpn", 42, "exit-us", "geo_nearest", "any"))

	clients, err := eng.findClientsOnUnhealthyExitsInline(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(clients) != 1 {
		t.Fatalf("expected 1 client, got %d", len(clients))
	}
	c := clients[0]
	if c.ClientID != 5 || c.ClientProtocol != ClientProtocol("wireguard") {
		t.Errorf("client mapping wrong: %+v", c)
	}
	if c.CurrentExitProtocol != "openvpn" || c.ClientNetwork != "10.8.0.5/32" {
		t.Errorf("exit/network mapping wrong: %+v", c)
	}
}

func TestUrxCovFindClientsInline_Error(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("").WillReturnError(errors.New("boom"))

	_, err := eng.findClientsOnUnhealthyExitsInline(context.Background())
	if err == nil || !strings.Contains(err.Error(), "failed to find clients on unhealthy exits") {
		t.Fatalf("expected wrapped error, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// FindClientsOnUnhealthyExits -- DB-function path returns 9 columns
// ----------------------------------------------------------------------------

func TestUrxCovFindClients_DBFunctionPath(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	// find_clients_on_unhealthy_exits() succeeds -> 9-column scan.
	cols := []string{
		"client_protocol", "client_id", "client_name", "agent_id",
		"exit_protocol", "current_exit_id", "current_exit_name",
		"routing_policy", "protocol_pref",
	}
	mock.ExpectQuery("find_clients_on_unhealthy_exits").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("openvpn", 7, "client-b", "agent-2",
				"wireguard", 11, "exit-de", "manual", "wireguard"))

	clients, err := eng.FindClientsOnUnhealthyExits(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(clients) != 1 || clients[0].ClientID != 7 {
		t.Fatalf("expected 1 client id=7, got %+v", clients)
	}
	// DB-function path leaves ClientNetwork empty (resolved by caller).
	if clients[0].ClientNetwork != "" {
		t.Errorf("DB-function path must leave ClientNetwork empty, got %q", clients[0].ClientNetwork)
	}
}

// ----------------------------------------------------------------------------
// GetCrossProtocolStats -- aggregation across the count queries
// ----------------------------------------------------------------------------

func TestUrxCovGetCrossProtocolStats_Aggregates(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	// 1) clients by protocol: 3 WG + 2 OVPN
	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnRows(sqlmock.NewRows([]string{"wg_clients", "ovpn_clients"}).AddRow(3, 2))
	// 2) exits by protocol: 4 WG + 1 OVPN
	mock.ExpectQuery("wireguard_peers p").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"wg", "ovpn"}).AddRow(4, 1))
	// 3) active routing combinations
	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnRows(sqlmock.NewRows([]string{"wg_to_wg", "wg_to_ovpn", "ovpn_to_wg", "ovpn_to_ovpn"}).
			AddRow(2, 1, 0, 1))
	// 4) exit health counts
	mock.ExpectQuery("wireguard_peers p").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"healthy", "unhealthy"}).AddRow(4, 1))
	// 5) pending reroutes -> FindClientsOnUnhealthyExits DB function (empty)
	mock.ExpectQuery("find_clients_on_unhealthy_exits").
		WillReturnRows(sqlmock.NewRows([]string{
			"client_protocol", "client_id", "client_name", "agent_id",
			"exit_protocol", "current_exit_id", "current_exit_name",
			"routing_policy", "protocol_pref",
		}))

	stats, err := eng.GetCrossProtocolStats(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.WireGuardClients != 3 || stats.OpenVPNClients != 2 || stats.TotalClients != 5 {
		t.Errorf("client counts wrong: %+v", stats)
	}
	if stats.WireGuardExits != 4 || stats.OpenVPNExits != 1 || stats.TotalExits != 5 {
		t.Errorf("exit counts wrong: %+v", stats)
	}
	if stats.ActiveWireGuardToWireGuard != 2 || stats.ActiveOpenVPNToOpenVPN != 1 {
		t.Errorf("active combinations wrong: %+v", stats)
	}
	if stats.HealthyExits != 4 || stats.UnhealthyExits != 1 {
		t.Errorf("health counts wrong: %+v", stats)
	}
	if stats.PendingReroutes != 0 {
		t.Errorf("pending reroutes should be 0, got %d", stats.PendingReroutes)
	}
}

func TestUrxCovGetCrossProtocolStats_ClientCountError(t *testing.T) {
	eng, mock, done := urxCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnError(errors.New("boom"))

	_, err := eng.GetCrossProtocolStats(context.Background(), "agent-1")
	if err == nil || !strings.Contains(err.Error(), "failed to count clients") {
		t.Fatalf("expected wrapped count error, got %v", err)
	}
}
