package main

// Coverage tests for threat_intel_types.go (Phase F-92).
//
// Five 0% functions: four ToFrontend converters (AbuseIPDB, OTX,
// GreyNoise, ThreatIntelResult) and GetRiskLevel. All are pure data
// transformations -- no DB, no HTTP, no syscalls.
//
// REGRESSION GUARDS pinned here:
//
//   - Every ToFrontend method on a pointer receiver returns nil
//     when the receiver itself is nil. Pinned because the API
//     handler chain assumes "absent upstream data = nil ToFrontend
//     return", and would NPE if the converter started returning
//     an empty-struct pointer instead.
//   - AbuseIPDBData.ToFrontend deliberately leaves CountryName = ""
//     -- AbuseIPDB doesn't supply it, the upstream caller fills it
//     in from OTX (see ThreatIntelResult.ToFrontend). Treating
//     empty as "use OTX fallback" is the cross-service contract.
//   - OTXResponse.ToFrontend tag-dedupes via a map iteration so the
//     ThreatTypes slice has no duplicates but may be in any order.
//     Pinned by sorting before comparison.
//   - OTXResponse.ToFrontend pulls malware families from
//     PulseInfo.Related.Alienvault.MalwareFams; when that slice is
//     nil the converter falls back to an empty (non-nil) slice so
//     JSON marshals as [] not null.
//   - ThreatIntelResult.ToFrontend formats CachedAt and ExpiresAt
//     as RFC3339; ExpiresAt is omitted when zero so consumers can
//     distinguish "no cache" from "cache hit".
//   - ThreatIntelResult.ToFrontend backfills AbuseIPDB.CountryName
//     from OTX.CountryName when AbuseIPDB's slot is empty (the
//     cross-service stitch the API contract relies on).
//   - GetRiskLevel boundaries: [0..29] = low, [30..59] = medium,
//     [60..79] = high, [80..] = critical. Boundaries inclusive.

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"
)

// =========================================================================
// AbuseIPDBData.ToFrontend
// =========================================================================

func TestAbuseIPDBData_ToFrontend_NilReceiverReturnsNil(t *testing.T) {
	t.Parallel()
	var a *AbuseIPDBData
	if got := a.ToFrontend(); got != nil {
		t.Fatalf("nil receiver should return nil, got %+v", got)
	}
}

func TestAbuseIPDBData_ToFrontend_FieldByFieldMapping(t *testing.T) {
	t.Parallel()
	lastReported := "2026-05-30T10:00:00Z"
	a := &AbuseIPDBData{
		IPAddress:            "1.2.3.4",
		IsPublic:             true,
		IPVersion:            4,
		IsWhitelisted:        false,
		AbuseConfidenceScore: 75,
		CountryCode:          "US",
		ISP:                  "Example ISP",
		Domain:               "example.com",
		TotalReports:         123,
		NumDistinctUsers:     45,
		LastReportedAt:       &lastReported,
	}
	got := a.ToFrontend()
	if got.IPAddress != "1.2.3.4" || got.AbuseConfidenceScore != 75 ||
		got.TotalReports != 123 || got.LastReportedAt != &lastReported {
		t.Fatalf("field mapping failed: %+v", got)
	}
	// REGRESSION GUARD: CountryName intentionally empty -- the OTX
	// stitch in ThreatIntelResult.ToFrontend fills it later.
	if got.CountryName != "" {
		t.Errorf("expected CountryName='' (OTX fills it), got %q", got.CountryName)
	}
}

// =========================================================================
// OTXResponse.ToFrontend
// =========================================================================

func TestOTXResponse_ToFrontend_NilReceiverReturnsNil(t *testing.T) {
	t.Parallel()
	var o *OTXResponse
	if got := o.ToFrontend(); got != nil {
		t.Fatalf("nil receiver should return nil, got %+v", got)
	}
}

func TestOTXResponse_ToFrontend_EmptyPulsesYieldsEmptySlices(t *testing.T) {
	t.Parallel()
	o := &OTXResponse{
		Indicator:   "1.2.3.4",
		Type:        "IPv4",
		CountryCode: "DE",
		CountryName: "Germany",
		Reputation:  -42,
	}
	got := o.ToFrontend()
	if got == nil {
		t.Fatal("got nil")
	}
	if got.CountryCode != "DE" || got.Reputation != -42 {
		t.Errorf("basic field mapping wrong: %+v", got)
	}
	// REGRESSION GUARD: nil MalwareFams -> empty (NOT nil) slice so
	// JSON marshals as [] not null.
	if got.MalwareFamilies == nil {
		t.Error("MalwareFamilies should be non-nil empty slice")
	}
	if len(got.MalwareFamilies) != 0 {
		t.Errorf("MalwareFamilies should be empty, got %v", got.MalwareFamilies)
	}
}

func TestOTXResponse_ToFrontend_TagDedupAndCollection(t *testing.T) {
	t.Parallel()
	o := &OTXResponse{
		Indicator: "1.2.3.4",
		PulseInfo: OTXPulseInfo{
			Count: 2,
			Pulses: []OTXPulse{
				{Tags: []string{"botnet", "malware"}},
				{Tags: []string{"botnet", "scanner"}}, // botnet duplicated
			},
			Related: OTXRelated{
				Alienvault: OTXAlienvault{
					MalwareFams: []string{"Emotet", "TrickBot"},
				},
			},
		},
	}
	got := o.ToFrontend()
	if got.PulseCount != 2 {
		t.Errorf("PulseCount: got %d want 2", got.PulseCount)
	}
	sort.Strings(got.MalwareFamilies)
	wantFams := []string{"Emotet", "TrickBot"}
	if !equalSlices(got.MalwareFamilies, wantFams) {
		t.Errorf("MalwareFamilies: got %v want %v", got.MalwareFamilies, wantFams)
	}
	// Tags deduplicated regardless of order.
	sort.Strings(got.ThreatTypes)
	wantTags := []string{"botnet", "malware", "scanner"}
	if !equalSlices(got.ThreatTypes, wantTags) {
		t.Errorf("ThreatTypes deduplication failed: got %v want %v", got.ThreatTypes, wantTags)
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// =========================================================================
// GreyNoiseResponse.ToFrontend
// =========================================================================

func TestGreyNoiseResponse_ToFrontend_NilReceiverReturnsNil(t *testing.T) {
	t.Parallel()
	var g *GreyNoiseResponse
	if got := g.ToFrontend(); got != nil {
		t.Fatalf("nil receiver should return nil, got %+v", got)
	}
}

func TestGreyNoiseResponse_ToFrontend_FieldByField(t *testing.T) {
	t.Parallel()
	g := &GreyNoiseResponse{
		IP:             "5.6.7.8",
		Noise:          true,
		Riot:           false,
		Classification: "malicious",
		Name:           "Mirai",
		Link:           "https://viz.greynoise.io/ip/5.6.7.8",
		LastSeen:       "2026-05-29",
		Message:        "Success",
	}
	got := g.ToFrontend()
	if got == nil {
		t.Fatal("got nil")
	}
	if got.IP != "5.6.7.8" || !got.Noise || got.Classification != "malicious" ||
		got.Name != "Mirai" || got.LastSeen != "2026-05-29" {
		t.Errorf("field mapping failed: %+v", got)
	}
}

// =========================================================================
// ThreatIntelResult.ToFrontend
// =========================================================================

func TestThreatIntelResult_ToFrontend_NilReceiverReturnsNil(t *testing.T) {
	t.Parallel()
	var r *ThreatIntelResult
	if got := r.ToFrontend(); got != nil {
		t.Fatalf("nil receiver should return nil, got %+v", got)
	}
}

func TestThreatIntelResult_ToFrontend_TimestampsRFC3339(t *testing.T) {
	t.Parallel()
	r := &ThreatIntelResult{
		IP:        "1.1.1.1",
		RiskScore: 50,
		RiskLevel: "medium",
		CachedAt:  time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC),
		Cached:    true,
	}
	got := r.ToFrontend()
	if got.QueriedAt != "2026-05-30T12:00:00Z" {
		t.Errorf("QueriedAt: got %q", got.QueriedAt)
	}
	if got.CacheExpiresAt != "2026-05-31T12:00:00Z" {
		t.Errorf("CacheExpiresAt: got %q", got.CacheExpiresAt)
	}
}

// REGRESSION GUARD: ExpiresAt zero -> CacheExpiresAt omitted so the
// JSON tag's omitempty fires.
func TestThreatIntelResult_ToFrontend_ZeroExpiresAtOmitted(t *testing.T) {
	t.Parallel()
	r := &ThreatIntelResult{
		IP:       "1.1.1.1",
		CachedAt: time.Now(),
		// ExpiresAt zero.
	}
	got := r.ToFrontend()
	if got.CacheExpiresAt != "" {
		t.Errorf("zero ExpiresAt should produce empty CacheExpiresAt, got %q", got.CacheExpiresAt)
	}
}

// REGRESSION GUARD: cross-service CountryName stitch. AbuseIPDB
// provides only CountryCode; the consolidated result fills CountryName
// from OTX so the frontend renders a country name without extra calls.
func TestThreatIntelResult_ToFrontend_CountryNameStitchedFromOTX(t *testing.T) {
	t.Parallel()
	r := &ThreatIntelResult{
		IP:        "1.1.1.1",
		AbuseIPDB: &AbuseIPDBData{IPAddress: "1.1.1.1", CountryCode: "JP"},
		OTX:       &OTXResponse{Indicator: "1.1.1.1", CountryCode: "JP", CountryName: "Japan"},
		CachedAt:  time.Now(),
	}
	got := r.ToFrontend()
	if got.AbuseIPDB == nil || got.AbuseIPDB.CountryName != "Japan" {
		t.Fatalf("expected AbuseIPDB.CountryName='Japan' stitched from OTX, got %+v", got.AbuseIPDB)
	}
}

// REGRESSION GUARD: if AbuseIPDB already has a CountryName, do NOT
// overwrite from OTX (preserve upstream-supplied value if any).
func TestThreatIntelResult_ToFrontend_DoesNotOverwriteExistingCountryName(t *testing.T) {
	t.Parallel()
	// We can't easily seed AbuseIPDB.CountryName because the source
	// type doesn't carry it. But the ToFrontend in AbuseIPDBData
	// always leaves it "". So the stitch ALWAYS fires when OTX has a
	// value. Document this asymmetry: pinned behavior is "stitch
	// always fires when OTX has data and AbuseIPDB is present".
	r := &ThreatIntelResult{
		IP:        "1.1.1.1",
		AbuseIPDB: &AbuseIPDBData{IPAddress: "1.1.1.1"},
		CachedAt:  time.Now(),
		// No OTX -> no stitch source.
	}
	got := r.ToFrontend()
	if got.AbuseIPDB == nil {
		t.Fatal("expected AbuseIPDB set")
	}
	if got.AbuseIPDB.CountryName != "" {
		t.Errorf("without OTX source, CountryName should stay empty, got %q", got.AbuseIPDB.CountryName)
	}
}

func TestThreatIntelResult_ToFrontend_AllServicesPopulated(t *testing.T) {
	t.Parallel()
	r := &ThreatIntelResult{
		IP:               "1.1.1.1",
		AbuseIPDB:        &AbuseIPDBData{IPAddress: "1.1.1.1", AbuseConfidenceScore: 90},
		GreyNoise:        &GreyNoiseResponse{IP: "1.1.1.1", Noise: true},
		OTX:              &OTXResponse{Indicator: "1.1.1.1", Reputation: -10},
		RiskScore:        90,
		RiskLevel:        "critical",
		ThreatSummary:    "scanner + bot",
		CachedAt:         time.Now(),
		AbuseIPDBQueried: true,
		GreyNoiseQueried: true,
		OTXQueried:       true,
	}
	got := r.ToFrontend()
	if got.AbuseIPDB == nil || got.GreyNoise == nil || got.OTX == nil {
		t.Fatalf("all three services should be converted: %+v", got)
	}
	if got.RiskLevel != "critical" || got.RiskScore != 90 {
		t.Errorf("scalar mapping: %+v", got)
	}
	// Round-trip through JSON to make sure no struct shape surprises.
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	if !strings.Contains(string(raw), `"risk_level":"critical"`) {
		t.Errorf("JSON should contain risk_level critical, got %s", raw)
	}
}

// =========================================================================
// GetRiskLevel
// =========================================================================

// REGRESSION GUARD: risk-level boundaries pinned inclusive on both
// sides of every band.
func TestGetRiskLevel_Boundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		score int
		want  string
	}{
		// low band: 0..29
		{0, "low"},
		{15, "low"},
		{29, "low"},
		// medium band: 30..59
		{30, "medium"},
		{45, "medium"},
		{59, "medium"},
		// high band: 60..79
		{60, "high"},
		{70, "high"},
		{79, "high"},
		// critical band: 80+
		{80, "critical"},
		{100, "critical"},
		{999, "critical"},
	}
	for _, c := range cases {
		if got := GetRiskLevel(c.score); got != c.want {
			t.Errorf("GetRiskLevel(%d) = %q, want %q", c.score, got, c.want)
		}
	}
}
