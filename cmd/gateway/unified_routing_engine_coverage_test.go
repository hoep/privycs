package main

// Coverage tests for unified_routing_engine.go (WS5 monolith grind).
//
// Scope: PURE selection/computation logic and sqlmock-driven DB
// retrieval methods. No exec/systemctl/ip/wg shell-outs are reached
// from any function under test. The geo-based paths feed a private /
// invalid last-seen IP so GeoIPLookup.Lookup returns nil WITHOUT a
// network call (it short-circuits on net.ParseIP == nil or
// isPrivateIP).
//
// All names are prefixed ureCov / TestUreCov to avoid collisions with
// the existing unified-routing tests in this package.

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ureCovEngine builds a UnifiedRoutingEngine wired to a sqlmock DB.
func ureCovEngine(t *testing.T) (*UnifiedRoutingEngine, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return db })
	return eng, mock, func() { _ = db.Close() }
}

// ----------------------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------------------

func TestUreCovNewEngine_InitialisesMaps(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	if eng == nil {
		t.Fatal("engine must not be nil")
	}
	if eng.roundRobinIndex == nil {
		t.Error("roundRobinIndex map must be initialised")
	}
	if eng.roundRobinTimers == nil {
		t.Error("roundRobinTimers map must be initialised")
	}
	if eng.geoIP == nil {
		t.Error("geoIP must be initialised")
	}
}

// ----------------------------------------------------------------------------
// selectExitFromUnifiedPool -- pure policy/filter computation
// ----------------------------------------------------------------------------

func ureCovPool() []*UnifiedPoolExit {
	return []*UnifiedPoolExit{
		{ExitID: "10", ExitName: "wg-de", ExitVPNType: ExitProtocolWireGuard, CountryCode: "DE", LatencyMs: 12, Priority: 1},
		{ExitID: "20", ExitName: "ovpn-us", ExitVPNType: ExitProtocolOpenVPN, CountryCode: "US", LatencyMs: 40, Priority: 2},
		{ExitID: "30", ExitName: "ipsec-fr", ExitVPNType: ExitProtocolIPSec, CountryCode: "FR", LatencyMs: 25, Priority: 3},
	}
}

func TestUreCovSelectFromPool_EmptyReturnsError(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	_, err := eng.selectExitFromUnifiedPool(context.Background(), 1, UnifiedPolicyLowestLatency, PreferAny, nil)
	if err == nil {
		t.Fatal("empty pool must error")
	}
}

func TestUreCovSelectFromPool_LowestLatencyPicksFirst(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	// PreferAny + lowest_latency -> first entry (queries are pre-sorted).
	sel, err := eng.selectExitFromUnifiedPool(context.Background(), 1, UnifiedPolicyLowestLatency, PreferAny, ureCovPool())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 10 || sel.Protocol != ExitProtocolWireGuard {
		t.Errorf("expected first WG exit id=10, got id=%d proto=%s", sel.ExitID, sel.Protocol)
	}
	if sel.LatencyMs != 12 {
		t.Errorf("latency carried through wrong: %v", sel.LatencyMs)
	}
}

func TestUreCovSelectFromPool_ProtocolPreferenceFilters(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	cases := []struct {
		pref ProtocolPreference
		want ExitProtocol
		id   int
	}{
		{PreferWireGuard, ExitProtocolWireGuard, 10},
		{PreferOpenVPN, ExitProtocolOpenVPN, 20},
		{PreferIPSec, ExitProtocolIPSec, 30},
	}
	for _, c := range cases {
		sel, err := eng.selectExitFromUnifiedPool(context.Background(), 1, UnifiedPolicyManual, c.pref, ureCovPool())
		if err != nil {
			t.Fatalf("pref %s: %v", c.pref, err)
		}
		if sel.Protocol != c.want || sel.ExitID != c.id {
			t.Errorf("pref %s: expected proto=%s id=%d, got proto=%s id=%d", c.pref, c.want, c.id, sel.Protocol, sel.ExitID)
		}
	}
}

func TestUreCovSelectFromPool_PreferenceFallsBackWhenNoMatch(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	// Pool has only WireGuard, but caller prefers OpenVPN -> falls back to all.
	wgOnly := []*UnifiedPoolExit{
		{ExitID: "10", ExitName: "wg-de", ExitVPNType: ExitProtocolWireGuard, CountryCode: "DE", LatencyMs: 12, Priority: 1},
	}
	sel, err := eng.selectExitFromUnifiedPool(context.Background(), 1, UnifiedPolicyLowestLatency, PreferOpenVPN, wgOnly)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 10 {
		t.Errorf("expected fallback to the single WG exit, got id=%d", sel.ExitID)
	}
}

func TestUreCovSelectFromPool_RoundRobinSelectsInRange(t *testing.T) {
	t.Parallel()
	eng := NewUnifiedRoutingEngine(func() *sql.DB { return nil })
	sel, err := eng.selectExitFromUnifiedPool(context.Background(), 1, UnifiedPolicyRoundRobin, PreferAny, ureCovPool())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// index is time-derived modulo len; must be one of the three pool exits.
	if sel.ExitID != 10 && sel.ExitID != 20 && sel.ExitID != 30 {
		t.Errorf("round robin selected an exit outside the pool: id=%d", sel.ExitID)
	}
}

func TestUreCovSelectFromPool_GeoFallbackWhenNoCountry(t *testing.T) {
	// Geo policy: getClientCountryCode does a DB lookup. Drive it to
	// return no usable country so the fallback (filtered[0]) is taken.
	eng, mock, done := ureCovEngine(t)
	defer done()

	// getClientCountryCode -> WG GetPeerLastSeenAndCountry succeeds with a
	// private IP (no geo network call) and empty stored country.
	mock.ExpectQuery("SELECT").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"last_seen_ip", "country"}).AddRow("10.0.0.5", ""))

	sel, err := eng.selectExitFromUnifiedPool(context.Background(), 7, UnifiedPolicyGeo, PreferAny, ureCovPool())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// No country -> fallback to filtered[0] (first WG exit).
	if sel.ExitID != 10 {
		t.Errorf("geo fallback expected first exit id=10, got id=%d", sel.ExitID)
	}
}

// ----------------------------------------------------------------------------
// selectManualExit -- sqlmock, ErrNoRows branch
// ----------------------------------------------------------------------------

func TestUreCovSelectManualExit_NoAssignment(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{"exit_id", "exit_type"})) // empty -> ErrNoRows

	_, err := eng.selectManualExit(context.Background(), 99)
	if err == nil {
		t.Fatal("expected error for unassigned peer")
	}
}

func TestUreCovSelectManualExit_WireGuardExit(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	// Manual rule resolves to a WireGuard exit id.
	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"exit_id", "exit_type"}).AddRow(42, "wireguard"))
	// getWireGuardExitDetails(42) full-details row.
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs(42).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"is_connected", "health_status", "interface_id", "mtu",
		}).AddRow(42, "exit-de", "DE", "Berlin", 11.0, true, "healthy", 3, 1400))

	sel, err := eng.selectManualExit(context.Background(), 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 42 || sel.Protocol != ExitProtocolWireGuard {
		t.Errorf("expected WG exit 42, got id=%d proto=%s", sel.ExitID, sel.Protocol)
	}
	if sel.OverlayMTU != 1400 || sel.CountryCode != "DE" {
		t.Errorf("detail mapping wrong: mtu=%d country=%s", sel.OverlayMTU, sel.CountryCode)
	}
	if sel.Namespace != "ns-exit-de" {
		t.Errorf("namespace derivation wrong: %s", sel.Namespace)
	}
}

// ----------------------------------------------------------------------------
// getHealthyWireGuardExits -- sqlmock rows
// ----------------------------------------------------------------------------

func TestUreCovGetHealthyWireGuardExits(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}).
			AddRow(1, "wg-a", "DE", "Berlin", 10.0, "healthy", 7, 1420).
			AddRow(2, "wg-b", "US", "NYC", 50.0, "healthy", 7, 1380))

	exits, err := eng.getHealthyWireGuardExits(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exits) != 2 {
		t.Fatalf("expected 2 exits, got %d", len(exits))
	}
	if !exits[0].IsConnected || !exits[0].IsActive {
		t.Error("healthy exits must be marked connected+active")
	}
	if exits[0].Protocol != ExitProtocolWireGuard {
		t.Errorf("wrong protocol: %s", exits[0].Protocol)
	}
}

// ----------------------------------------------------------------------------
// selectLowestLatencyExit -- no candidates path + picks lowest
// ----------------------------------------------------------------------------

func TestUreCovLowestLatency_NoHealthyExits(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	// PreferWireGuard -> only the WG query runs, returns zero rows.
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}))

	_, err := eng.selectLowestLatencyExit(context.Background(), "agent-x", PreferWireGuard)
	if err == nil {
		t.Fatal("expected 'no healthy exits' error")
	}
}

func TestUreCovLowestLatency_PicksLowest(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-2").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}).
			AddRow(1, "wg-slow", "DE", "Berlin", 80.0, "healthy", 7, 1420).
			AddRow(2, "wg-fast", "DE", "Munich", 9.0, "healthy", 7, 1420))

	sel, err := eng.selectLowestLatencyExit(context.Background(), "agent-2", PreferWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitID != 2 {
		t.Errorf("expected lowest-latency exit id=2, got id=%d", sel.ExitID)
	}
}

// ----------------------------------------------------------------------------
// selectRoundRobinExit -- sqlmock rotation
// ----------------------------------------------------------------------------

func TestUreCovRoundRobin_RotatesWithinRegion(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	// Round-robin config lookup (no rows -> default region "europe").
	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"region", "interval"})) // ErrNoRows -> europe

	// getExitsInRegion -> WG-in-region query (PreferWireGuard).
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-3", "europe").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}).
			AddRow(11, "wg-1", "DE", "Berlin", 10.0, "healthy", 7, 1420).
			AddRow(12, "wg-2", "FR", "Paris", 20.0, "healthy", 7, 1420))

	sel, err := eng.selectRoundRobinExit(context.Background(), 3, "agent-3", PreferWireGuard)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.Region != "europe" {
		t.Errorf("region not set: %s", sel.Region)
	}
	if sel.ExitID != 11 && sel.ExitID != 12 {
		t.Errorf("rotation outside region exits: id=%d", sel.ExitID)
	}
}

// ----------------------------------------------------------------------------
// findWireGuardExitByCountry -- sqlmock hit + ErrNoRows
// ----------------------------------------------------------------------------

func TestUreCovFindWGExitByCountry_Hit(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-9", "DE").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}).AddRow(55, "wg-de", "DE", "Berlin", 12.0, "healthy", 7, 1420))

	exit, err := eng.findWireGuardExitByCountry(context.Background(), "agent-9", "DE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit == nil || exit.ExitID != 55 || exit.CountryCode != "DE" {
		t.Errorf("expected WG DE exit 55, got %+v", exit)
	}
}

func TestUreCovFindWGExitByCountry_NoRows(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-9", "ZZ").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		})) // ErrNoRows -> (nil, nil)

	exit, err := eng.findWireGuardExitByCountry(context.Background(), "agent-9", "ZZ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exit != nil {
		t.Errorf("expected nil exit for unmatched country, got %+v", exit)
	}
}

// ----------------------------------------------------------------------------
// GetExitsByProtocol -- dispatch to IPSec path (sqlmock)
// ----------------------------------------------------------------------------

func TestUreCovGetExitsByProtocol_IPSec(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	mock.ExpectQuery("FROM ipsec_overlay_exits e").
		WithArgs("agent-ip").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "exit_name", "provider_id", "country_code", "city",
			"latency_ms", "network_namespace", "veth_host_ip", "veth_ns_ip",
			"is_active", "health_status",
		}).AddRow(7, "ipsec-fr", 3, "FR", "Paris", 18, "ns-ip", "10.0.0.1", "10.0.0.2", true, "healthy"))

	exits, err := eng.GetExitsByProtocol(context.Background(), "agent-ip", ExitProtocolIPSec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exits) != 1 || exits[0].Protocol != ExitProtocolIPSec {
		t.Fatalf("expected 1 IPSec exit, got %+v", exits)
	}
	if !exits[0].IsConnected {
		t.Error("healthy IPSec exit must be marked connected")
	}
}

// ----------------------------------------------------------------------------
// GetExitSummary -- aggregates counts across protocols (sqlmock)
// ----------------------------------------------------------------------------

func TestUreCovGetExitSummary_CountsByProtocol(t *testing.T) {
	eng, mock, done := ureCovEngine(t)
	defer done()

	// WG exits: 2 (both DE)
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs("agent-s").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "peer_name", "country", "city", "latency_ms",
			"health_status", "interface_id", "mtu",
		}).
			AddRow(1, "wg-a", "DE", "Berlin", 10.0, "healthy", 7, 1420).
			AddRow(2, "wg-b", "DE", "Munich", 20.0, "healthy", 7, 1420))
	// OpenVPN exits: 1 (US)
	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WithArgs("agent-s").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "exit_name", "country", "city", "latency_ms", "health_status",
			"provider_id", "namespace", "veth_host", "veth_ns", "veth_subnet", "tunnel_ip",
		}).AddRow(3, "ovpn-us", "US", "NYC", 40, "healthy", 5, "ns-o", "10.1.0.1", "10.1.0.2", "10.1.0.0/30", "10.2.0.1"))
	// IPSec exits: 0
	mock.ExpectQuery("FROM ipsec_overlay_exits e").
		WithArgs("agent-s").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "exit_name", "provider_id", "country_code", "city",
			"latency_ms", "network_namespace", "veth_host_ip", "veth_ns_ip",
			"is_active", "health_status",
		}))

	summary, err := eng.GetExitSummary(context.Background(), "agent-s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary["wireguard_count"] != 2 {
		t.Errorf("wireguard_count = %v, want 2", summary["wireguard_count"])
	}
	if summary["openvpn_count"] != 1 {
		t.Errorf("openvpn_count = %v, want 1", summary["openvpn_count"])
	}
	if summary["total_count"] != 3 {
		t.Errorf("total_count = %v, want 3", summary["total_count"])
	}
	countries, ok := summary["countries"].(map[string]int)
	if !ok || countries["DE"] != 2 || countries["US"] != 1 {
		t.Errorf("country aggregation wrong: %+v", summary["countries"])
	}
}
