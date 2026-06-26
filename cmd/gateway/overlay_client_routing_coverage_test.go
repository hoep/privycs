package main

// WS5 monolith-grind coverage for overlay_client_routing.go.
//
// Scope: PURE selection/computation logic plus sqlmock-driven DB
// retrieval methods. No exec/systemctl/ip/wg shell-outs are reached
// from any function under test. Geo paths feed a PRIVATE last-seen IP
// (10.x) so GeoIPLookup.Lookup returns nil WITHOUT a network call (it
// short-circuits on private/invalid IPs), keeping the test offline and
// race-clean.
//
// All identifiers use the ocrCov / TestOcrCov prefix to avoid
// collisions with the existing overlay_client_routing_test.go helpers
// (e.g. orcmWithMockDB) in this package.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ocrCovManager builds an OverlayClientRoutingManager whose getDB
// callback returns a sqlmock-backed *sql.DB. We bypass the Gateway
// graph by constructing the struct directly and wiring getDB + geoIP
// the same way NewOverlayClientRoutingManager does.
func ocrCovManager(t *testing.T) (*OverlayClientRoutingManager, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	m := &OverlayClientRoutingManager{
		getDB:            func() *sql.DB { return db },
		geoIP:            NewGeoIPLookup(),
		roundRobinTimers: make(map[int]*time.Timer),
	}
	return m, mock, func() { _ = db.Close() }
}

// ----------------------------------------------------------------------------
// SelectExitForPeerWithPool -- policy dispatch over the standard
// (non-pool) provider path. clientInterfaceID == 0 skips pool lookup.
// ----------------------------------------------------------------------------

func TestOcrCovSelectExitForPeerWithPool_ManualDispatch(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	// Manual policy -> selectManualExit -> ManualExitForPeerRow.
	mock.ExpectQuery("FROM peer_routing_rules prr").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}).
			AddRow(42, "exit-de", "DE", "Berlin", 12.5))

	sel, err := m.SelectExitForPeerWithPool(context.Background(), 5, RoutingPolicyManual, 3, 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitPeerID != 42 || sel.ExitPeerName != "exit-de" {
		t.Errorf("manual exit mapping wrong: %+v", sel)
	}
	if sel.SelectionReason != "manual assignment" {
		t.Errorf("selection reason: %q", sel.SelectionReason)
	}
}

func TestOcrCovSelectExitForPeer_DelegatesToWithPool(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules prr").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}).
			AddRow(9, "ex", "FR", "Paris", 8.0))

	sel, err := m.SelectExitForPeer(context.Background(), 7, RoutingPolicyManual, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitPeerID != 9 {
		t.Errorf("delegation lost exit id: %+v", sel)
	}
}

// ----------------------------------------------------------------------------
// selectExitFromPool -- PURE policy/filter computation, no DB except
// the geo branch.
// ----------------------------------------------------------------------------

func ocrCovPool() []*PoolExitSelection {
	return []*PoolExitSelection{
		{ExitID: "10", ExitName: "wg-de", ExitVPNType: "wireguard", CountryCode: "DE", LatencyMs: 12, Priority: 1},
		{ExitID: "20", ExitName: "ovpn-us", ExitVPNType: "openvpn", CountryCode: "US", LatencyMs: 40, Priority: 2},
	}
}

func TestOcrCovSelectExitFromPool_EmptyErrors(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	_, err := m.selectExitFromPool(context.Background(), 1, RoutingPolicyLowestLatency, nil)
	if err == nil {
		t.Fatal("empty pool must error")
	}
}

func TestOcrCovSelectExitFromPool_WireGuardPreference(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	// Mixed pool (1 WG, 1 OVPN). Lowest-latency policy: WG preference
	// restricts to WG-only, so the OVPN exit (lower latency irrelevant)
	// is dropped and the WG exit is selected.
	sel, err := m.selectExitFromPool(context.Background(), 1, RoutingPolicyLowestLatency, ocrCovPool())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitProtocol != "wireguard" || sel.ExitPeerID != 10 {
		t.Errorf("WG preference should pick the WG exit id=10, got %+v", sel)
	}
}

func TestOcrCovSelectExitFromPool_OpenVPNOnlyFallsBack(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	// No WG exit available -> full (OVPN) pool used.
	ovpnOnly := []*PoolExitSelection{
		{ExitID: "20", ExitName: "ovpn-us", ExitVPNType: "openvpn", CountryCode: "US", LatencyMs: 40, Priority: 2},
	}
	sel, err := m.selectExitFromPool(context.Background(), 1, RoutingPolicyManual, ovpnOnly)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitProtocol != "openvpn" || sel.ExitPeerID != 20 {
		t.Errorf("expected OVPN fallback exit 20, got %+v", sel)
	}
}

func TestOcrCovSelectExitFromPool_RoundRobinInRange(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	// WG-only pool with two entries so round-robin has range.
	pool := []*PoolExitSelection{
		{ExitID: "10", ExitName: "wg-de", ExitVPNType: "wireguard", CountryCode: "DE", LatencyMs: 12, Priority: 1},
		{ExitID: "11", ExitName: "wg-fr", ExitVPNType: "wireguard", CountryCode: "FR", LatencyMs: 18, Priority: 2},
	}
	sel, err := m.selectExitFromPool(context.Background(), 1, RoutingPolicyRoundRobin, pool)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitPeerID != 10 && sel.ExitPeerID != 11 {
		t.Errorf("round robin selected outside pool: %+v", sel)
	}
}

// ----------------------------------------------------------------------------
// selectManualExit -- ErrNoRows branch
// ----------------------------------------------------------------------------

func TestOcrCovSelectManualExit_NoAssignment(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM peer_routing_rules prr").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}))

	_, err := m.selectManualExit(context.Background(), 99)
	if err == nil {
		t.Fatal("expected 'no manual exit assigned' error")
	}
	if !strings.Contains(err.Error(), "no manual exit assigned") {
		t.Errorf("error wording is part of contract: %v", err)
	}
}

// ----------------------------------------------------------------------------
// selectLowestLatencyExit -- happy + ErrNoRows
// ----------------------------------------------------------------------------

func TestOcrCovSelectLowestLatencyExit_Happy(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	// GetPeerRTT first (returns NULL -> 0 client latency).
	mock.ExpectQuery("client_rtt_ms").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"client_rtt_ms"}).AddRow(nil))
	// LowestLatencyExitForInterfaceRow.
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}).
			AddRow(7, "wg-fast", "DE", "Munich", 9.0))

	sel, err := m.selectLowestLatencyExit(context.Background(), 5, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitPeerID != 7 || sel.ExitLatencyMs != 9.0 {
		t.Errorf("lowest-latency mapping wrong: %+v", sel)
	}
	if sel.TotalLatencyMs != 9.0 {
		t.Errorf("total latency should equal exit latency when RTT is null: %v", sel.TotalLatencyMs)
	}
}

func TestOcrCovSelectLowestLatencyExit_NoExits(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("client_rtt_ms").
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"client_rtt_ms"}).AddRow(20.0))
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}))

	_, err := m.selectLowestLatencyExit(context.Background(), 5, 3)
	if err == nil {
		t.Fatal("expected 'no healthy connected exits' error")
	}
}

// ----------------------------------------------------------------------------
// findLowestLatencyExitFromDB -- happy + DB error
// ----------------------------------------------------------------------------

func TestOcrCovFindLowestLatencyExitFromDB_Happy(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms"}).
			AddRow(8, "wg-x", "US", "NYC", 30.0))

	sel, err := m.findLowestLatencyExitFromDB(context.Background(), 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ExitPeerID != 8 || sel.ExitCountryCode != "US" {
		t.Errorf("mapping wrong: %+v", sel)
	}
}

func TestOcrCovFindLowestLatencyExitFromDB_Error(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnError(errors.New("connection refused"))

	_, err := m.findLowestLatencyExitFromDB(context.Background(), 3)
	if err == nil {
		t.Fatal("expected DB error to propagate")
	}
}

// ----------------------------------------------------------------------------
// getExitsInRegion -- multi-row deserialization
// ----------------------------------------------------------------------------

func TestOcrCovGetExitsInRegion_Rows(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3, "europe").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "country", "city", "latency_ms"}).
			AddRow(1, "wg-a", "DE", "Berlin", 10.0).
			AddRow(2, "wg-b", "FR", "Paris", 20.0))

	exits, err := m.getExitsInRegion(context.Background(), 3, "europe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exits) != 2 || exits[0].ExitPeerID != 1 || exits[1].ExitCountryCode != "FR" {
		t.Errorf("region exits mapping wrong: %+v", exits)
	}
}

// ----------------------------------------------------------------------------
// getRegionForCountry -- pass-through to repository
// ----------------------------------------------------------------------------

func TestOcrCovGetRegionForCountry_Happy(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("region_code FROM overlay_exit_regions").
		WithArgs("DE").
		WillReturnRows(sqlmock.NewRows([]string{"region_code"}).AddRow("europe"))

	region, err := m.getRegionForCountry(context.Background(), "DE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if region != "europe" {
		t.Errorf("region: got %q want europe", region)
	}
}

// ----------------------------------------------------------------------------
// GetAvailableExits -- multi-row deserialization (incl. region)
// ----------------------------------------------------------------------------

func TestOcrCovGetAvailableExits_Rows(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "country", "city", "latency_ms", "region"}).
			AddRow(1, "wg-a", "DE", "Berlin", 10.0, "europe").
			AddRow(2, "wg-b", "US", "NYC", 50.0, nil)) // NULL region

	exits, err := m.GetAvailableExits(context.Background(), 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exits) != 2 {
		t.Fatalf("expected 2 exits, got %d", len(exits))
	}
	if exits[0].Region != "europe" {
		t.Errorf("region 0: %q", exits[0].Region)
	}
	if exits[1].Region != "" {
		t.Errorf("NULL region must become empty string, got %q", exits[1].Region)
	}
}

func TestOcrCovGetAvailableExits_Error(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(3).
		WillReturnError(errors.New("boom"))

	_, err := m.GetAvailableExits(context.Background(), 3)
	if err == nil {
		t.Fatal("expected DB error")
	}
}

// ----------------------------------------------------------------------------
// GetAvailableRegions -- map projection
// ----------------------------------------------------------------------------

func TestOcrCovGetAvailableRegions_Rows(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	mock.ExpectQuery("FROM").
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"region_code", "region_name", "exit_count"}).
			AddRow("europe", "Europe", 4).
			AddRow("asia", "Asia", 2))

	regions, err := m.GetAvailableRegions(context.Background(), 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(regions) != 2 {
		t.Fatalf("expected 2 regions, got %d", len(regions))
	}
	if regions[0]["region_code"] != "europe" || regions[0]["exit_count"] != 4 {
		t.Errorf("region map projection wrong: %+v", regions[0])
	}
}

// ----------------------------------------------------------------------------
// AddPeerBypassNetwork -- input validation gates (no DB reached)
// ----------------------------------------------------------------------------

func TestOcrCovAddPeerBypassNetwork_InvalidCIDR(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	err := m.AddPeerBypassNetwork(context.Background(), 1, "not-a-cidr")
	if err == nil || !strings.Contains(err.Error(), "invalid CIDR") {
		t.Fatalf("expected invalid CIDR rejection, got %v", err)
	}
}

func TestOcrCovAddPeerBypassNetwork_InvalidNetworkType(t *testing.T) {
	t.Parallel()
	m := &OverlayClientRoutingManager{geoIP: NewGeoIPLookup()}
	err := m.AddPeerBypassNetwork(context.Background(), 1, "10.0.0.0/8", "bogus")
	if err == nil || !strings.Contains(err.Error(), "invalid network_type") {
		t.Fatalf("expected invalid network_type rejection, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// DetectClientType -- IPSec match path
// ----------------------------------------------------------------------------

func TestOcrCovDetectClientType_IPSec(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	// 1) OpenVPN overlay client count -> 0
	mock.ExpectQuery("FROM openvpn_clients c").
		WithArgs(50).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// 2) WireGuard overlay peer count -> 0
	mock.ExpectQuery("FROM wireguard_peers p").
		WithArgs(50).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// 3) IPSec overlay connection count -> 1 (match)
	mock.ExpectQuery("FROM ipsec_connections c").
		WithArgs(50).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	ct, ok := m.DetectClientType(context.Background(), 50)
	if !ok {
		t.Fatal("expected client to be detected")
	}
	if ct != ClientTypeIPSec {
		t.Errorf("expected IPSec client type, got %q", ct)
	}
}

func TestOcrCovDetectClientType_NotFound(t *testing.T) {
	m, mock, done := ocrCovManager(t)
	defer done()

	// All five detection queries return 0 / false, in source order.
	mock.ExpectQuery("FROM openvpn_clients c").WithArgs(77).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM wireguard_peers p").WithArgs(77).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM ipsec_connections c").WithArgs(77).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM openvpn_clients WHERE").WithArgs(77).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM wireguard_peers WHERE").WithArgs(77).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	_, ok := m.DetectClientType(context.Background(), 77)
	if ok {
		t.Error("expected client NOT found")
	}
}
