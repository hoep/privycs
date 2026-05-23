package value_objects

// Comprehensive table-driven tests for every value-object enum.
//
// These types are pure data with switch-based validators -- one test pass per
// type covers IsValid / Validate / String / behavioural predicates plus the
// default branch of every switch. The shape is identical across files so the
// helpers below stay simple.

import (
	"strings"
	"testing"
)

// ===== HealthStatus =====

func TestHealthStatus(t *testing.T) {
	t.Parallel()
	for _, s := range AllHealthStatuses() {
		if !s.IsValid() {
			t.Errorf("AllHealthStatuses returned an invalid value: %q", s)
		}
		if s.String() != string(s) {
			t.Errorf("String mismatch for %q", s)
		}
		if err := s.Validate(); err != nil {
			t.Errorf("Validate(%q) returned unexpected error: %v", s, err)
		}
	}
	invalid := HealthStatus("bogus")
	if invalid.IsValid() {
		t.Error("bogus value should not be valid")
	}
	if err := invalid.Validate(); err == nil {
		t.Error("Validate should return an error for invalid value")
	}
}

func TestHealthStatus_OperationalAndFailure(t *testing.T) {
	t.Parallel()
	if !Healthy.IsOperational() || !Degraded.IsOperational() {
		t.Error("Healthy and Degraded should be operational")
	}
	if Unreachable.IsOperational() || Unknown.IsOperational() {
		t.Error("Unreachable and Unknown must not be operational")
	}
	if !Unreachable.IsFailure() {
		t.Error("Unreachable should be a failure")
	}
	if Healthy.IsFailure() || Degraded.IsFailure() || Unknown.IsFailure() {
		t.Error("Healthy/Degraded/Unknown must not count as failure")
	}
}

func TestHealthStatus_Priority(t *testing.T) {
	t.Parallel()
	want := map[HealthStatus]int{
		Healthy:     1,
		Degraded:    2,
		Unknown:     3,
		Unreachable: 4,
	}
	for s, p := range want {
		if got := s.Priority(); got != p {
			t.Errorf("Priority(%q) = %d, want %d", s, got, p)
		}
	}
	if HealthStatus("bogus").Priority() != 5 {
		t.Error("invalid status should have priority 5 (lowest)")
	}
}

// ===== OpenVPNAuthType =====

func TestOpenVPNAuthType(t *testing.T) {
	t.Parallel()
	for _, a := range AllOpenVPNAuthTypes() {
		if !a.IsValid() || a.String() != string(a) || a.Validate() != nil {
			t.Errorf("%q failed enum invariants", a)
		}
	}
	if OpenVPNAuthType("xxx").IsValid() {
		t.Error("invalid auth type accepted")
	}
	if OpenVPNAuthType("xxx").Validate() == nil {
		t.Error("Validate must reject invalid")
	}
}

func TestOpenVPNAuthType_Requires(t *testing.T) {
	t.Parallel()
	tests := []struct {
		t           OpenVPNAuthType
		needsCert   bool
		needsUserPw bool
	}{
		{Certificate, true, false},
		{UserPass, false, true},
		{CertificateUserPass, true, true},
	}
	for _, tc := range tests {
		if tc.t.RequiresCertificate() != tc.needsCert {
			t.Errorf("RequiresCertificate(%q): got %v want %v", tc.t, tc.t.RequiresCertificate(), tc.needsCert)
		}
		if tc.t.RequiresUserPass() != tc.needsUserPw {
			t.Errorf("RequiresUserPass(%q): got %v want %v", tc.t, tc.t.RequiresUserPass(), tc.needsUserPw)
		}
	}
}

func TestOpenVPNAuthTypeFromString(t *testing.T) {
	t.Parallel()
	tests := map[string]OpenVPNAuthType{
		"certificate":          Certificate,
		"userpass":             UserPass,
		"certificate_userpass": CertificateUserPass,
		"":                     Certificate, // default branch
		"unknown":              Certificate, // default branch
	}
	for in, want := range tests {
		if got := OpenVPNAuthTypeFromString(in); got != want {
			t.Errorf("FromString(%q) = %q, want %q", in, got, want)
		}
	}
}

// ===== OpenVPNProviderType =====

func TestOpenVPNProviderType(t *testing.T) {
	t.Parallel()
	for _, p := range AllOpenVPNProviderTypes() {
		if !p.IsValid() || p.String() != string(p) || p.Validate() != nil {
			t.Errorf("%q failed enum invariants", p)
		}
	}
	if OpenVPNProviderType("nope").IsValid() {
		t.Error("invalid provider accepted")
	}
	if OpenVPNProviderType("nope").Validate() == nil {
		t.Error("Validate must reject invalid provider")
	}
}

func TestOpenVPNProviderType_Defaults(t *testing.T) {
	t.Parallel()
	// Confirm the documented defaults; default branch returns 1194.
	if Mullvad.DefaultPort() != 1301 {
		t.Errorf("Mullvad default port should be 1301, got %d", Mullvad.DefaultPort())
	}
	if NordVPN.DefaultPort() != 1194 {
		t.Errorf("NordVPN default port should be 1194, got %d", NordVPN.DefaultPort())
	}
	if Custom.DefaultPort() != 1194 {
		t.Errorf("Custom (default branch) should be 1194, got %d", Custom.DefaultPort())
	}
	if Mullvad.DefaultProtocol() != "udp" {
		t.Error("DefaultProtocol should be 'udp' across all providers")
	}
	if !Mullvad.SupportsDCO() {
		t.Error("SupportsDCO must return true (kernel-feature gate, not per-provider)")
	}
	for _, p := range []OpenVPNProviderType{Mullvad, NordVPN, ProtonVPN, Custom} {
		if p.DefaultCipher() != "AES-256-GCM" {
			t.Errorf("DefaultCipher(%q) = %q, want AES-256-GCM", p, p.DefaultCipher())
		}
	}
	if Mullvad.DefaultAuth() != "SHA512" {
		t.Error("DefaultAuth must be SHA512")
	}
}

func TestOpenVPNProviderTypeFromString(t *testing.T) {
	t.Parallel()
	for _, p := range AllOpenVPNProviderTypes() {
		if got := OpenVPNProviderTypeFromString(string(p)); got != p {
			t.Errorf("FromString(%q) = %q, want %q", p, got, p)
		}
	}
	if OpenVPNProviderTypeFromString("unknown-thing") != Custom {
		t.Error("Unknown input should fall back to Custom")
	}
}

// ===== PoolRoutingStrategy =====

func TestPoolRoutingStrategy(t *testing.T) {
	t.Parallel()
	valid := []PoolRoutingStrategy{
		PoolRoutingLowestLatency, PoolRoutingRoundRobin, PoolRoutingWeighted,
		PoolRoutingRandom, PoolRoutingFailover, PoolRoutingManual,
	}
	for _, s := range valid {
		if err := s.Validate(); err != nil {
			t.Errorf("Validate(%q) returned error: %v", s, err)
		}
		if s.String() != string(s) {
			t.Errorf("String mismatch for %q", s)
		}
	}
	if PoolRoutingStrategy("???").Validate() == nil {
		t.Error("invalid strategy must fail Validate")
	}
}

func TestPoolRoutingStrategy_Requires(t *testing.T) {
	t.Parallel()
	if !PoolRoutingLowestLatency.RequiresHealthChecks() {
		t.Error("LowestLatency requires health checks")
	}
	if !PoolRoutingFailover.RequiresHealthChecks() {
		t.Error("Failover requires health checks")
	}
	if PoolRoutingRandom.RequiresHealthChecks() {
		t.Error("Random does not require health checks")
	}
	if !PoolRoutingWeighted.SupportsWeights() {
		t.Error("Weighted supports weights")
	}
	if !PoolRoutingRoundRobin.SupportsWeights() {
		t.Error("RoundRobin supports weights")
	}
	if PoolRoutingRandom.SupportsWeights() {
		t.Error("Random does not support weights")
	}
}

// ===== PoolType =====

func TestPoolType(t *testing.T) {
	t.Parallel()
	for _, p := range []PoolType{PoolTypeRegional, PoolTypeCustom, PoolTypeProvider, PoolTypeGlobal} {
		if err := p.Validate(); err != nil {
			t.Errorf("Validate(%q): %v", p, err)
		}
		if p.String() != string(p) {
			t.Errorf("String mismatch for %q", p)
		}
	}
	err := PoolType("invalid").Validate()
	if err == nil {
		t.Error("Validate must reject invalid pool type")
	}
	if !strings.Contains(err.Error(), "invalid pool_type") {
		t.Errorf("error should mention 'invalid pool_type', got %q", err)
	}
}

func TestPoolType_Predicates(t *testing.T) {
	t.Parallel()
	if !PoolTypeRegional.IsRegional() {
		t.Error("Regional should be Regional")
	}
	if PoolTypeCustom.IsRegional() {
		t.Error("Custom is not Regional")
	}
	if !PoolTypeRegional.IsAutoPopulated() ||
		!PoolTypeProvider.IsAutoPopulated() ||
		!PoolTypeGlobal.IsAutoPopulated() {
		t.Error("Regional/Provider/Global should be auto-populated")
	}
	if PoolTypeCustom.IsAutoPopulated() {
		t.Error("Custom is manually populated")
	}
}

// ===== RoutingPolicy =====

func TestRoutingPolicy(t *testing.T) {
	t.Parallel()
	for _, r := range AllRoutingPolicies() {
		if !r.IsValid() || r.String() != string(r) || r.Validate() != nil {
			t.Errorf("%q failed enum invariants", r)
		}
	}
	if RoutingPolicy("nope").IsValid() {
		t.Error("invalid policy accepted")
	}
	if RoutingPolicy("nope").Validate() == nil {
		t.Error("invalid policy must fail Validate")
	}
}

func TestRoutingPolicy_Requires(t *testing.T) {
	t.Parallel()
	if !GeoPolicy.RequiresGeoData() {
		t.Error("GeoPolicy requires geo data")
	}
	if ManualPolicy.RequiresGeoData() {
		t.Error("ManualPolicy does not require geo data")
	}
	if !LowestLatencyPolicy.RequiresLatencyMetrics() {
		t.Error("LowestLatency requires latency metrics")
	}
	if !ManualPolicy.RequiresManualSelection() {
		t.Error("ManualPolicy requires manual selection")
	}
	if !RoundRobinPolicy.SupportsAutoRotation() {
		t.Error("RoundRobin supports auto rotation")
	}
	if ManualPolicy.SupportsAutoRotation() {
		t.Error("Manual does not support auto rotation")
	}
}

// ===== SelectionStrategy =====

func TestSelectionStrategy(t *testing.T) {
	t.Parallel()
	for _, s := range AllSelectionStrategies() {
		if !s.IsValid() || s.String() != string(s) || s.Validate() != nil {
			t.Errorf("%q failed enum invariants", s)
		}
	}
	if SelectionStrategy("xxx").IsValid() {
		t.Error("invalid strategy accepted")
	}
	if SelectionStrategy("xxx").Validate() == nil {
		t.Error("invalid strategy must fail Validate")
	}
}

func TestSelectionStrategy_Predicates(t *testing.T) {
	t.Parallel()
	if !CountryPreference.RequiresCountryPreferences() {
		t.Error("CountryPreference needs country prefs")
	}
	if Manual.RequiresCountryPreferences() {
		t.Error("Manual does not need country prefs")
	}
	if !RoundRobin.SupportsRotation() || !Random.SupportsRotation() {
		t.Error("RoundRobin and Random support rotation")
	}
	if LowestLatency.SupportsRotation() {
		t.Error("LowestLatency does not support rotation")
	}
	if !LowestLatency.RequiresLatencyMetrics() {
		t.Error("LowestLatency requires latency metrics")
	}
	if Random.RequiresLatencyMetrics() {
		t.Error("Random does not require latency metrics")
	}
}
