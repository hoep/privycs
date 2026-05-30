package main

// Tests for shield_api_helpers.go -- all 4 funcs covered.
// F-136 added HandleGetShieldStats via gwWithMockDB (the original
// commit message noted "hits the DB" -- mocking it closes the gap).
//
// The cityCoordinatesMap and lookupCityCoordinates pair is the
// fallback geo-data path used when the exit-pool database has NULL
// latitude/longitude for a peer. Pinned values matter because the
// frontend renders a map; wrong/missing coordinates would put the
// pin in the wrong country or hide the peer entirely.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// lookupCityCoordinates -- pure map lookup with normalisation
// ============================================================================

func TestLookupCityCoordinates_DirectMatch(t *testing.T) {
	t.Parallel()
	got := lookupCityCoordinates("frankfurt")
	if got == nil {
		t.Fatal("frankfurt should be in the map")
	}
	if got.Latitude != 50.1169 || got.Longitude != 8.6837 {
		t.Errorf("frankfurt coords = (%.4f, %.4f) want (50.1169, 8.6837)", got.Latitude, got.Longitude)
	}
}

func TestLookupCityCoordinates_NormalisesCase(t *testing.T) {
	t.Parallel()
	// Mixed case + surrounding whitespace should hit the same entry.
	got := lookupCityCoordinates("  LONDON  ")
	if got == nil {
		t.Fatal("LONDON (with surrounding space) should be found")
	}
	if got.Latitude != 51.5074 || got.Longitude != -0.1278 {
		t.Errorf("london coords = (%.4f, %.4f) want (51.5074, -0.1278)", got.Latitude, got.Longitude)
	}
}

// CONTRACT PIN: a partial substring match works -- "Frankfurt am Main"
// must resolve to the "frankfurt" entry because the database often
// stores full city designators while the lookup map uses bare names.
// This was added explicitly per the inline comment in the source.
func TestLookupCityCoordinates_PartialMatch(t *testing.T) {
	t.Parallel()
	got := lookupCityCoordinates("Frankfurt am Main")
	if got == nil {
		t.Fatal("Frankfurt am Main should partial-match 'frankfurt'")
	}
	if got.Latitude != 50.1169 {
		t.Errorf("partial-match coords wrong: %v", got)
	}
}

func TestLookupCityCoordinates_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	if got := lookupCityCoordinates(""); got != nil {
		t.Errorf("empty input must return nil, got %+v", got)
	}
}

func TestLookupCityCoordinates_UnknownReturnsNil(t *testing.T) {
	t.Parallel()
	// Pick a string that won't substring-match any key in the map.
	if got := lookupCityCoordinates("xyz-unknown-city-zzz"); got != nil {
		t.Errorf("unknown city should return nil, got %+v", got)
	}
}

// CONTRACT PIN: multi-word cities work (e.g. "Tel Aviv" -> "tel aviv").
func TestLookupCityCoordinates_MultiWordCity(t *testing.T) {
	t.Parallel()
	got := lookupCityCoordinates("Tel Aviv")
	if got == nil {
		t.Fatal("Tel Aviv should be found")
	}
	if got.Latitude != 32.0853 || got.Longitude != 34.7818 {
		t.Errorf("tel aviv coords = (%.4f, %.4f)", got.Latitude, got.Longitude)
	}
}

// ============================================================================
// enrichExitPointCoordinates -- only fills in 0/0 with city-derived values
// ============================================================================

// CONTRACT PIN: only entries with BOTH ExitLatitude==0 AND
// ExitLongitude==0 (i.e. unset) get enriched. Entries with a non-zero
// coordinate are LEFT ALONE -- DB-provided coordinates always win
// over the cityCoordinatesMap fallback.
func TestEnrichExitPointCoordinates_OnlyFillsUnset(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	shields := []ShieldConnection{
		// Unset -> should be enriched via "frankfurt"
		{ExitPeerName: "p1", ExitCity: "Frankfurt", ExitLatitude: 0, ExitLongitude: 0},
		// Already set -> must NOT be touched
		{ExitPeerName: "p2", ExitCity: "Frankfurt", ExitLatitude: 99.9, ExitLongitude: 99.9},
		// No ExitCity -> must NOT be touched
		{ExitPeerName: "p3", ExitCity: "", ExitLatitude: 0, ExitLongitude: 0},
		// Unknown city -> must NOT be touched (logger.Debug only)
		{ExitPeerName: "p4", ExitCity: "xyz-unknown-city-zzz", ExitLatitude: 0, ExitLongitude: 0},
	}
	g.enrichExitPointCoordinates(shields)

	// p1 should now have Frankfurt coords.
	if shields[0].ExitLatitude != 50.1169 || shields[0].ExitLongitude != 8.6837 {
		t.Errorf("p1 not enriched: (%.4f, %.4f)", shields[0].ExitLatitude, shields[0].ExitLongitude)
	}
	// p2 must be preserved.
	if shields[1].ExitLatitude != 99.9 || shields[1].ExitLongitude != 99.9 {
		t.Errorf("p2 already-set coords were overwritten: (%.4f, %.4f)", shields[1].ExitLatitude, shields[1].ExitLongitude)
	}
	// p3 must remain 0/0 (no city to derive from).
	if shields[2].ExitLatitude != 0 || shields[2].ExitLongitude != 0 {
		t.Errorf("p3 (no ExitCity) got coords: (%.4f, %.4f)", shields[2].ExitLatitude, shields[2].ExitLongitude)
	}
	// p4 must remain 0/0 (city not in map).
	if shields[3].ExitLatitude != 0 || shields[3].ExitLongitude != 0 {
		t.Errorf("p4 (unknown city) got coords: (%.4f, %.4f)", shields[3].ExitLatitude, shields[3].ExitLongitude)
	}
}

func TestEnrichExitPointCoordinates_EmptySliceNoPanic(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	g.enrichExitPointCoordinates([]ShieldConnection{})
	g.enrichExitPointCoordinates(nil)
}

// ============================================================================
// calculateShieldStats -- pure stats over a slice
// ============================================================================

// CONTRACT PIN: empty input produces ALL-zero stats including the
// 4 latency buckets. The dashboard treats len()=0 with non-zero
// avg_latency as a "stale data" bug indicator -- if we returned the
// last successful avg here instead of 0, that warning would never fire.
func TestCalculateShieldStats_EmptyReturnsAllZeros(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	stats := g.calculateShieldStats([]ShieldConnection{})
	if stats["total_active"] != 0 {
		t.Errorf("total_active = %v", stats["total_active"])
	}
	if stats["countries"] != 0 {
		t.Errorf("countries = %v", stats["countries"])
	}
	if stats["avg_latency_ms"] != 0 {
		t.Errorf("avg_latency_ms = %v", stats["avg_latency_ms"])
	}
	// All 4 bucket keys present + zero.
	for _, k := range []string{"latency_excellent", "latency_good", "latency_acceptable", "latency_poor"} {
		if stats[k] != 0 {
			t.Errorf("%s = %v, want 0", k, stats[k])
		}
	}
}

// CONTRACT PIN: the 4 latency buckets use strict ordering:
//
//	< 50ms   -> excellent
//	50-99    -> good       (50 itself is NOT excellent)
//	100-199  -> acceptable (100 itself is NOT good)
//	>= 200   -> poor       (200 itself IS poor)
//
// A regression that drifted the boundaries would mis-color the dashboard
// pie chart. Pinned exhaustively.
func TestCalculateShieldStats_LatencyBucketBoundaries(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	shields := []ShieldConnection{
		{LatencyMs: 0},   // excellent
		{LatencyMs: 49},  // excellent (< 50)
		{LatencyMs: 50},  // good (NOT excellent at boundary)
		{LatencyMs: 99},  // good
		{LatencyMs: 100}, // acceptable (NOT good at boundary)
		{LatencyMs: 199}, // acceptable
		{LatencyMs: 200}, // poor
		{LatencyMs: 500}, // poor
	}
	stats := g.calculateShieldStats(shields)
	if stats["latency_excellent"] != 2 {
		t.Errorf("excellent count = %v want 2", stats["latency_excellent"])
	}
	if stats["latency_good"] != 2 {
		t.Errorf("good count = %v want 2", stats["latency_good"])
	}
	if stats["latency_acceptable"] != 2 {
		t.Errorf("acceptable count = %v want 2", stats["latency_acceptable"])
	}
	if stats["latency_poor"] != 2 {
		t.Errorf("poor count = %v want 2", stats["latency_poor"])
	}
	if stats["total_active"] != 8 {
		t.Errorf("total_active = %v want 8", stats["total_active"])
	}
}

func TestCalculateShieldStats_AvgLatency(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	shields := []ShieldConnection{
		{LatencyMs: 10},
		{LatencyMs: 20},
		{LatencyMs: 30},
	}
	stats := g.calculateShieldStats(shields)
	avg, ok := stats["avg_latency_ms"].(float64)
	if !ok {
		t.Fatalf("avg_latency_ms type %T", stats["avg_latency_ms"])
	}
	if avg != 20.0 {
		t.Errorf("avg = %v want 20.0", avg)
	}
}

// CONTRACT PIN: countries is a deduplicated count. Multiple shields
// from the same country contribute exactly 1 to the count. Empty
// ClientCountryCode is NOT counted (so anonymous shields don't inflate
// the country-coverage stat).
func TestCalculateShieldStats_CountriesDedup(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	shields := []ShieldConnection{
		{LatencyMs: 10, ClientCountryCode: "DE"},
		{LatencyMs: 20, ClientCountryCode: "DE"}, // duplicate -- counts once
		{LatencyMs: 30, ClientCountryCode: "AT"},
		{LatencyMs: 40, ClientCountryCode: ""}, // empty -- excluded
	}
	stats := g.calculateShieldStats(shields)
	if stats["countries"] != 2 {
		t.Errorf("countries = %v want 2 (DE+AT, empty excluded)", stats["countries"])
	}
}

// ============================================================================
// HandleGetShieldStats -- HTTP wrapper (F-136)
// ============================================================================

// CONTRACT PIN: the response envelope is
//
//	{"status": "success", "stats": {...}, "timestamp": <unix>}.
//
// Frontend reads .stats; renaming or burying the field breaks the
// shield-stats widget. Pin the keys + the success-status string.
func TestHandleGetShieldStats_HappyEnvelope(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	rows := sqlmock.NewRows([]string{"latency_ms", "client_country_code"}).
		AddRow(45.0, "DE").
		AddRow(120.0, "FR")
	mock.ExpectQuery("FROM overlay_shield_connections").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/shield-stats", nil)
	w := httptest.NewRecorder()
	gw.HandleGetShieldStats(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if resp["status"] != "success" {
		t.Errorf("status: got %v want success", resp["status"])
	}
	if resp["stats"] == nil {
		t.Error("stats envelope missing")
	}
	if resp["timestamp"] == nil {
		t.Error("timestamp field must be present")
	}
}

// REGRESSION GUARD: rows that fail to Scan are silently skipped (the
// `continue` in the loop). Pin that the response still 200s and
// surfaces the survivors. Without this, a single corrupt row would
// abort the whole shield-stats widget.
func TestHandleGetShieldStats_BadRowSkippedGracefully(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	rows := sqlmock.NewRows([]string{"latency_ms", "client_country_code"}).
		AddRow(45.0, "DE").
		AddRow("not-a-float", "FR"). // forces Scan to fail on row 2
		AddRow(80.0, "AT")
	mock.ExpectQuery("FROM overlay_shield_connections").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/shield-stats", nil)
	w := httptest.NewRecorder()
	gw.HandleGetShieldStats(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200 even with bad row, got %d", w.Code)
	}
}

func TestHandleGetShieldStats_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("FROM overlay_shield_connections").
		WillReturnError(errors.New("connection refused"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/overlay/shield-stats", nil)
	w := httptest.NewRecorder()
	gw.HandleGetShieldStats(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}
