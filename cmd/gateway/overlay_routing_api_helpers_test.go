package main

// Tests for overlay_routing_api_helpers.go -- all 4 funcs 0%% -> 100%%.
// Pure transformation helpers used by the overlay-routing API handlers.

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ============================================================================
// buildRoutingInterfacesResponse -- domain entity -> API DTO mapper
// ============================================================================

func TestBuildRoutingInterfacesResponse_Empty(t *testing.T) {
	t.Parallel()
	got := buildRoutingInterfacesResponse([]*entities.OverlayProvider{})
	if got["total"] != 0 {
		t.Errorf("total = %v want 0", got["total"])
	}
	interfaces, ok := got["routing_interfaces"].([]RoutingInterfaceResponse)
	if !ok {
		t.Fatalf("routing_interfaces type %T", got["routing_interfaces"])
	}
	if len(interfaces) != 0 {
		t.Errorf("len = %d want 0", len(interfaces))
	}
}

func TestBuildRoutingInterfacesResponse_Happy(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	id2, _ := uuid.NewRandom()
	cc1 := "DE"
	city1 := "Frankfurt"
	lat1 := 12
	providers := []*entities.OverlayProvider{
		{
			ID:            id1,
			ProviderName:  "Mullvad",
			CountryCode:   &cc1,
			City:          &city1,
			InterfaceName: "wg-mullvad-de",
			PeerEndpoint:  "146.70.116.98:51820",
			HealthStatus:  value_objects.Healthy,
			LatencyMs:     &lat1,
			ClientAddress: "10.70.23.254/32",
			ClientDNS:     []string{"10.64.0.1"},
		},
		// Minimal -- nil pointers for CountryCode/City/LatencyMs.
		{
			ID:            id2,
			ProviderName:  "NoLocation",
			InterfaceName: "wg-anon",
			PeerEndpoint:  "1.2.3.4:51820",
			HealthStatus:  value_objects.HealthStatus("unknown"),
			ClientAddress: "10.0.0.1/32",
			ClientDNS:     []string{},
		},
	}
	got := buildRoutingInterfacesResponse(providers)
	if got["total"] != 2 {
		t.Errorf("total = %v want 2", got["total"])
	}
	interfaces, ok := got["routing_interfaces"].([]RoutingInterfaceResponse)
	if !ok || len(interfaces) != 2 {
		t.Fatalf("routing_interfaces shape: %T %d", got["routing_interfaces"], len(interfaces))
	}
	// First entry: pointer fields passed through verbatim.
	if interfaces[0].ID != id1.String() {
		t.Errorf("[0].ID = %q want %q", interfaces[0].ID, id1.String())
	}
	if *interfaces[0].CountryCode != "DE" {
		t.Errorf("[0].CountryCode")
	}
	if *interfaces[0].City != "Frankfurt" {
		t.Errorf("[0].City")
	}
	if *interfaces[0].LatencyMs != 12 {
		t.Errorf("[0].LatencyMs")
	}
	if interfaces[0].HealthStatus != "healthy" {
		t.Errorf("[0].HealthStatus = %q", interfaces[0].HealthStatus)
	}
	// Second entry: nil pointers stay nil.
	if interfaces[1].CountryCode != nil {
		t.Errorf("[1].CountryCode should be nil, got %v", *interfaces[1].CountryCode)
	}
	if interfaces[1].LatencyMs != nil {
		t.Errorf("[1].LatencyMs should be nil")
	}
}

// ============================================================================
// buildGeoRulesResponse -- filters out nil PeerCountryCode
// ============================================================================

// CONTRACT PIN: rules with nil PeerCountryCode are FILTERED OUT (those
// are per-peer-ID rules, not geo rules). A regression that returned
// them with empty CountryCode would crash the frontend's country-flag
// lookup.
func TestBuildGeoRulesResponse_FiltersNilCountryCode(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	id2, _ := uuid.NewRandom()
	cc1, cc2 := "DE", "AT"
	rules := []*entities.PeerRoutingRule{
		{ID: 1, PeerCountryCode: &cc1, RoutingInterfaceID: id1, Priority: 10, Enabled: true},
		// nil PeerCountryCode -- a per-peer rule, MUST be excluded
		{ID: 2, PeerCountryCode: nil, RoutingInterfaceID: id2, Priority: 20, Enabled: true},
		{ID: 3, PeerCountryCode: &cc2, RoutingInterfaceID: id2, Priority: 30, Enabled: false},
	}
	got := buildGeoRulesResponse(rules)
	if got["total"] != 2 {
		t.Errorf("total = %v want 2 (nil-country rule excluded)", got["total"])
	}
	geoRules, ok := got["geo_rules"].([]GeoRuleResponse)
	if !ok || len(geoRules) != 2 {
		t.Fatalf("geo_rules shape: %T len=%d", got["geo_rules"], len(geoRules))
	}
	// Field copy verification.
	if geoRules[0].ID != 1 || geoRules[0].CountryCode != "DE" || !geoRules[0].Enabled {
		t.Errorf("[0] = %+v", geoRules[0])
	}
	if geoRules[1].ID != 3 || geoRules[1].CountryCode != "AT" || geoRules[1].Enabled {
		t.Errorf("[1] = %+v", geoRules[1])
	}
}

func TestBuildGeoRulesResponse_AllNilEmpty(t *testing.T) {
	t.Parallel()
	rules := []*entities.PeerRoutingRule{
		{ID: 1, PeerCountryCode: nil},
		{ID: 2, PeerCountryCode: nil},
	}
	got := buildGeoRulesResponse(rules)
	if got["total"] != 0 {
		t.Errorf("total = %v want 0 (all entries excluded)", got["total"])
	}
}

// ============================================================================
// parseProviderIDs -- UUID-list parser
// ============================================================================

// CONTRACT PIN: empty input returns an error, NOT an empty slice. The
// caller treats 'no providers' as a validation error (the user must
// pick at least one to route through).
func TestParseProviderIDs_EmptyReturnsError(t *testing.T) {
	t.Parallel()
	_, err := parseProviderIDs([]string{})
	if err == nil {
		t.Fatal("empty input must error")
	}
	if !strings.Contains(err.Error(), "at least one") {
		t.Errorf("error message lost contract: %v", err)
	}
}

func TestParseProviderIDs_HappyPath(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	id2, _ := uuid.NewRandom()
	got, err := parseProviderIDs([]string{id1.String(), id2.String()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != id1 || got[1] != id2 {
		t.Errorf("got %+v", got)
	}
}

func TestParseProviderIDs_InvalidUUIDReturnsError(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	// Second ID is malformed.
	_, err := parseProviderIDs([]string{id1.String(), "not-a-uuid"})
	if err == nil {
		t.Fatal("malformed UUID must error")
	}
	if !strings.Contains(err.Error(), "invalid provider ID") {
		t.Errorf("error message lost contract: %v", err)
	}
}

// ============================================================================
// parseGeoRules
// ============================================================================

func TestParseGeoRules_EmptyReturnsError(t *testing.T) {
	t.Parallel()
	_, err := parseGeoRules([]GeoRuleInput{})
	if err == nil {
		t.Fatal("empty input must error")
	}
}

func TestParseGeoRules_HappyPath(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	got, err := parseGeoRules([]GeoRuleInput{
		{CountryCode: "DE", RoutingInterfaceID: id1.String(), Priority: 10},
		{CountryCode: "AT", RoutingInterfaceID: id1.String(), Priority: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d want 2", len(got))
	}
	if got[0].CountryCode != "DE" || got[0].Priority != 10 || got[0].RoutingInterfaceID != id1 {
		t.Errorf("[0] = %+v", got[0])
	}
}

// CONTRACT PIN: empty CountryCode is rejected with a rule-index-aware
// error message ('rule 1', 'rule 2' rather than 'rule 0') so the
// frontend can highlight the right row.
func TestParseGeoRules_EmptyCountryCodeReturnsError(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	_, err := parseGeoRules([]GeoRuleInput{
		{CountryCode: "DE", RoutingInterfaceID: id1.String()},
		{CountryCode: "", RoutingInterfaceID: id1.String()}, // rule 2 invalid
	})
	if err == nil {
		t.Fatal("empty country code must error")
	}
	if !strings.Contains(err.Error(), "rule 2") {
		t.Errorf("error should reference rule 2 (1-indexed), got: %v", err)
	}
}

// CONTRACT PIN: country code MUST be exactly 2 letters (ISO 3166-1
// alpha-2). 1- or 3-letter codes are rejected with a clear message.
func TestParseGeoRules_BadCountryCodeLengthReturnsError(t *testing.T) {
	t.Parallel()
	id1, _ := uuid.NewRandom()
	for _, bad := range []string{"D", "GER", "DEU", "USA"} {
		_, err := parseGeoRules([]GeoRuleInput{
			{CountryCode: bad, RoutingInterfaceID: id1.String()},
		})
		if err == nil {
			t.Errorf("country code %q (len %d) should be rejected", bad, len(bad))
		}
		if err != nil && !strings.Contains(err.Error(), "2 letters") {
			t.Errorf("error for %q should mention '2 letters', got: %v", bad, err)
		}
	}
}

func TestParseGeoRules_InvalidUUIDReturnsError(t *testing.T) {
	t.Parallel()
	_, err := parseGeoRules([]GeoRuleInput{
		{CountryCode: "DE", RoutingInterfaceID: "not-a-uuid"},
	})
	if err == nil {
		t.Fatal("malformed UUID must error")
	}
	if !strings.Contains(err.Error(), "invalid routing interface ID") {
		t.Errorf("error message: %v", err)
	}
}
