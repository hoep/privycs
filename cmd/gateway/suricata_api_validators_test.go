// Coverage tests for suricata_api_validators.go (Phase F-88).
//
// All 12 functions in this file are pure validators with no DB or HTTP
// transport dependencies, so each test asserts behavior directly.
//
// REGRESSION GUARDS pin non-obvious contracts:
//   - isValidInterface caps length at 16 characters (kernel IFNAMSIZ-1)
//     and only permits [A-Za-z0-9_]. Underscore is allowed, hyphen is
//     not -- changing either side would surprise the install flow.
//   - parseAlertFilters treats Limit=0 as "no limit" (not "fetch zero
//     rows"). Validators enforce limit >= 0.
//   - validateAlertFilters allows empty TimeRange/Severity (they are
//     optional and skip validation when blank).
//   - isValidSingleCIDR's IPv6 branch is a coarse "contains a colon"
//     check, not full address parsing. Anything with a colon and a
//     valid 0-128 prefix is accepted.
//   - validateConfigUpdateRequest uses time.ParseDuration semantics,
//     so "1h", "30m", "15s" are valid but "1d" / "1w" are NOT (Go's
//     time package does not parse those units).
package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// =========================================================================
// validateInstallRequest
// =========================================================================

func TestValidateInstallRequest_Happy(t *testing.T) {
	req := &SuricataInstallRequest{
		AgentID:   "agent-uuid",
		Interface: "eth0",
		HomeNet:   "10.0.0.0/24",
	}
	if err := validateInstallRequest(req); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestValidateInstallRequest_MissingAgentID(t *testing.T) {
	req := &SuricataInstallRequest{Interface: "eth0", HomeNet: "10.0.0.0/24"}
	if err := validateInstallRequest(req); err == nil || !strings.Contains(err.Error(), "agent_id") {
		t.Fatalf("expected agent_id error, got %v", err)
	}
}

func TestValidateInstallRequest_MissingInterface(t *testing.T) {
	req := &SuricataInstallRequest{AgentID: "a", HomeNet: "10.0.0.0/24"}
	if err := validateInstallRequest(req); err == nil || !strings.Contains(err.Error(), "interface is required") {
		t.Fatalf("expected interface-required error, got %v", err)
	}
}

func TestValidateInstallRequest_InvalidInterface(t *testing.T) {
	req := &SuricataInstallRequest{AgentID: "a", Interface: "eth0!", HomeNet: "10.0.0.0/24"}
	if err := validateInstallRequest(req); err == nil || !strings.Contains(err.Error(), "alphanumeric") {
		t.Fatalf("expected alphanumeric error, got %v", err)
	}
}

func TestValidateInstallRequest_MissingHomeNet(t *testing.T) {
	req := &SuricataInstallRequest{AgentID: "a", Interface: "eth0"}
	if err := validateInstallRequest(req); err == nil || !strings.Contains(err.Error(), "home_net is required") {
		t.Fatalf("expected home_net-required error, got %v", err)
	}
}

func TestValidateInstallRequest_InvalidCIDR(t *testing.T) {
	req := &SuricataInstallRequest{AgentID: "a", Interface: "eth0", HomeNet: "not-a-cidr"}
	if err := validateInstallRequest(req); err == nil || !strings.Contains(err.Error(), "CIDR") {
		t.Fatalf("expected CIDR error, got %v", err)
	}
}

// =========================================================================
// validateServiceControlRequest
// =========================================================================

func TestValidateServiceControlRequest_Happy(t *testing.T) {
	for _, action := range []string{"start", "stop", "restart"} {
		req := &SuricataServiceControlRequest{AgentID: "a", Action: action}
		if err := validateServiceControlRequest(req); err != nil {
			t.Fatalf("action=%q expected nil err, got %v", action, err)
		}
	}
}

func TestValidateServiceControlRequest_MissingAgentID(t *testing.T) {
	req := &SuricataServiceControlRequest{Action: "start"}
	if err := validateServiceControlRequest(req); err == nil || !strings.Contains(err.Error(), "agent_id") {
		t.Fatalf("expected agent_id error, got %v", err)
	}
}

func TestValidateServiceControlRequest_MissingAction(t *testing.T) {
	req := &SuricataServiceControlRequest{AgentID: "a"}
	if err := validateServiceControlRequest(req); err == nil || !strings.Contains(err.Error(), "action is required") {
		t.Fatalf("expected action-required error, got %v", err)
	}
}

func TestValidateServiceControlRequest_InvalidAction(t *testing.T) {
	req := &SuricataServiceControlRequest{AgentID: "a", Action: "reload"}
	if err := validateServiceControlRequest(req); err == nil || !strings.Contains(err.Error(), "start, stop, restart") {
		t.Fatalf("expected action-enum error, got %v", err)
	}
}

// =========================================================================
// parseAlertFilters
// =========================================================================

func TestParseAlertFilters_AllFieldsPresent(t *testing.T) {
	r := httptest.NewRequest("GET",
		"/?agent_id=a&time_range=24h&severity=high&category=malware&limit=50&offset=100", nil)
	got := parseAlertFilters(r)
	if got.AgentID != "a" || got.TimeRange != "24h" || got.Severity != "high" ||
		got.Category != "malware" || got.Limit != 50 || got.Offset != 100 {
		t.Fatalf("unexpected: %+v", got)
	}
}

// REGRESSION GUARD: Limit defaults to 0 which the validator treats as
// "no limit" -- callers depend on this so they don't have to special-case
// missing limit param.
func TestParseAlertFilters_DefaultsLimitOffsetToZero(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	got := parseAlertFilters(r)
	if got.Limit != 0 || got.Offset != 0 {
		t.Fatalf("want zero defaults, got Limit=%d Offset=%d", got.Limit, got.Offset)
	}
}

// REGRESSION GUARD: malformed integers in limit/offset are silently
// ignored (the field stays at its default), not surfaced as an error.
// The validator catches negative numbers separately; non-numeric noise
// just means "no override".
func TestParseAlertFilters_IgnoresUnparseableLimit(t *testing.T) {
	r := httptest.NewRequest("GET", "/?limit=abc&offset=xyz", nil)
	got := parseAlertFilters(r)
	if got.Limit != 0 || got.Offset != 0 {
		t.Fatalf("want defaults preserved on unparseable, got Limit=%d Offset=%d", got.Limit, got.Offset)
	}
}

// =========================================================================
// validateAlertFilters
// =========================================================================

func TestValidateAlertFilters_HappyEmptyOptionals(t *testing.T) {
	if err := validateAlertFilters(&AlertFilters{}); err != nil {
		t.Fatalf("expected empty-filters to be valid, got %v", err)
	}
}

func TestValidateAlertFilters_InvalidTimeRange(t *testing.T) {
	if err := validateAlertFilters(&AlertFilters{TimeRange: "forever"}); err == nil ||
		!strings.Contains(err.Error(), "time_range") {
		t.Fatalf("expected time_range error, got %v", err)
	}
}

func TestValidateAlertFilters_InvalidSeverity(t *testing.T) {
	if err := validateAlertFilters(&AlertFilters{Severity: "extreme"}); err == nil ||
		!strings.Contains(err.Error(), "severity") {
		t.Fatalf("expected severity error, got %v", err)
	}
}

func TestValidateAlertFilters_NegativeLimit(t *testing.T) {
	if err := validateAlertFilters(&AlertFilters{Limit: -1}); err == nil ||
		!strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected limit error, got %v", err)
	}
}

func TestValidateAlertFilters_NegativeOffset(t *testing.T) {
	if err := validateAlertFilters(&AlertFilters{Offset: -5}); err == nil ||
		!strings.Contains(err.Error(), "offset") {
		t.Fatalf("expected offset error, got %v", err)
	}
}

// =========================================================================
// validateConfigUpdateRequest
// =========================================================================

func ptrStr(s string) *string { return &s }
func ptrInt(i int) *int       { return &i }

func TestValidateConfigUpdateRequest_Happy(t *testing.T) {
	req := &SuricataConfigUpdateRequest{
		AgentID:             "a",
		BanDurationCritical: ptrStr("24h"),
		BanDurationHigh:     ptrStr("1h"),
		BanDurationMedium:   ptrStr("30m"),
		BanDurationLow:      ptrStr("15m"),
		ThresholdWindow:     ptrStr("5m"),
		ThresholdCount:      ptrInt(10),
	}
	if err := validateConfigUpdateRequest(req); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_MissingAgentID(t *testing.T) {
	if err := validateConfigUpdateRequest(&SuricataConfigUpdateRequest{}); err == nil ||
		!strings.Contains(err.Error(), "agent_id") {
		t.Fatalf("expected agent_id error, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_AllowsNilDurations(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a"}
	if err := validateConfigUpdateRequest(req); err != nil {
		t.Fatalf("nil pointers should skip validation, got %v", err)
	}
}

// REGRESSION GUARD: An empty-string duration is treated as "skip
// validation" (same as nil), not an error -- handlers may pass through
// "" values from partial updates.
func TestValidateConfigUpdateRequest_AllowsEmptyStringDurations(t *testing.T) {
	req := &SuricataConfigUpdateRequest{
		AgentID:             "a",
		BanDurationCritical: ptrStr(""),
		BanDurationHigh:     ptrStr(""),
		BanDurationMedium:   ptrStr(""),
		BanDurationLow:      ptrStr(""),
		ThresholdWindow:     ptrStr(""),
	}
	if err := validateConfigUpdateRequest(req); err != nil {
		t.Fatalf("empty-string durations should be tolerated, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_BadCritical(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a", BanDurationCritical: ptrStr("not-a-duration")}
	if err := validateConfigUpdateRequest(req); err == nil ||
		!strings.Contains(err.Error(), "ban_duration_critical") {
		t.Fatalf("expected ban_duration_critical error, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_BadHigh(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a", BanDurationHigh: ptrStr("nope")}
	if err := validateConfigUpdateRequest(req); err == nil ||
		!strings.Contains(err.Error(), "ban_duration_high") {
		t.Fatalf("expected ban_duration_high error, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_BadMedium(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a", BanDurationMedium: ptrStr("nope")}
	if err := validateConfigUpdateRequest(req); err == nil ||
		!strings.Contains(err.Error(), "ban_duration_medium") {
		t.Fatalf("expected ban_duration_medium error, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_BadLow(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a", BanDurationLow: ptrStr("nope")}
	if err := validateConfigUpdateRequest(req); err == nil ||
		!strings.Contains(err.Error(), "ban_duration_low") {
		t.Fatalf("expected ban_duration_low error, got %v", err)
	}
}

func TestValidateConfigUpdateRequest_BadThresholdWindow(t *testing.T) {
	req := &SuricataConfigUpdateRequest{AgentID: "a", ThresholdWindow: ptrStr("nope")}
	if err := validateConfigUpdateRequest(req); err == nil ||
		!strings.Contains(err.Error(), "threshold_window") {
		t.Fatalf("expected threshold_window error, got %v", err)
	}
}

// REGRESSION GUARD: threshold_count must be in [1, 100]. Outside this
// range surfaces an error; boundaries 1 and 100 are inclusive.
func TestValidateConfigUpdateRequest_ThresholdCountBoundaries(t *testing.T) {
	for _, n := range []int{1, 50, 100} {
		req := &SuricataConfigUpdateRequest{AgentID: "a", ThresholdCount: ptrInt(n)}
		if err := validateConfigUpdateRequest(req); err != nil {
			t.Fatalf("count=%d should be valid, got %v", n, err)
		}
	}
	for _, n := range []int{0, -5, 101, 999} {
		req := &SuricataConfigUpdateRequest{AgentID: "a", ThresholdCount: ptrInt(n)}
		if err := validateConfigUpdateRequest(req); err == nil ||
			!strings.Contains(err.Error(), "threshold_count") {
			t.Fatalf("count=%d should be invalid, got err=%v", n, err)
		}
	}
}

// =========================================================================
// isValidUUID
// =========================================================================

func TestIsValidUUID(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"00000000-0000-0000-0000-000000000000", true},
		// REGRESSION GUARD: this is a *basic* shape check, NOT a strict
		// v4-uniqueness check. Any 8-4-4-4-12 hex layout passes.
		{"abcdefab-cdef-abcd-efab-cdefabcdefab", true},
		{"too-short", false},
		{"550e8400e29b41d4a716446655440000", false},     // missing hyphens
		{"550e8400-e29b-41d4-a716-44665544000", false},  // 11-char tail
		{"550e8400-e29b-41d4-a71-4466554400000", false}, // 3-char part 4
		{"", false},
	}
	for _, c := range cases {
		if got := isValidUUID(c.s); got != c.want {
			t.Errorf("isValidUUID(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// =========================================================================
// isValidInterface
// =========================================================================

func TestIsValidInterface(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"eth0", true},
		{"wlan0", true},
		{"enp0s3", true},
		{"under_score_ok", true},
		// 16 chars is the inclusive max (IFNAMSIZ-1 = 15 in Linux, but
		// this validator allows up to 16).
		{strings.Repeat("a", 16), true},
		{strings.Repeat("a", 17), false},
		{"", false},
		{"eth-0", false}, // hyphen rejected
		{"eth 0", false}, // space rejected
		{"eth0!", false}, // punctuation rejected
		{"日本語0", false},  // multibyte chars rejected
	}
	for _, c := range cases {
		if got := isValidInterface(c.s); got != c.want {
			t.Errorf("isValidInterface(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// =========================================================================
// isValidCIDR
// =========================================================================

func TestIsValidCIDR(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"10.0.0.0/24", true},
		{"192.168.1.0/16", true},
		{"0.0.0.0/0", true},
		{"::/0", true},
		{"2001:db8::/32", true},
		// Multi-CIDR list with comma, semicolon, newline separators.
		{"10.0.0.0/24,192.168.0.0/16", true},
		{"10.0.0.0/24;192.168.0.0/16", true},
		{"10.0.0.0/24\n192.168.0.0/16", true},
		// REGRESSION GUARD: blank elements between separators are
		// tolerated (skipped); only NON-blank entries are validated.
		{"10.0.0.0/24,,192.168.0.0/16", true},
		{"", false},
		{"not-a-cidr", false},
		{"10.0.0.0", false},          // missing prefix
		{"10.0.0.0/33", false},       // IPv4 prefix > 32
		{"256.0.0.0/24", false},      // octet > 255
		{"10.0.0.0/24,bogus", false}, // any element invalid -> whole invalid
	}
	for _, c := range cases {
		if got := isValidCIDR(c.s); got != c.want {
			t.Errorf("isValidCIDR(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// =========================================================================
// isValidSingleCIDR
// =========================================================================

func TestIsValidSingleCIDR(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"10.0.0.0/24", true},
		{"0.0.0.0/0", true},
		{"255.255.255.255/32", true},
		{"::1/128", true},
		{"2001:db8::/32", true},
		{"fe80::1/64", true},
		{"", false},
		{"10.0.0.0", false},     // no slash
		{"10.0.0.0/x", false},   // non-numeric prefix
		{"10.0.0.0/33", false},  // IPv4 prefix > 32
		{"10.0.0.0/-1", false},  // negative
		{"256.0.0.0/24", false}, // octet overflow
		{"10.0.0/24", false},    // 3-octet IPv4
		{"::1/129", false},      // IPv6 prefix > 128
		// REGRESSION GUARD: the IPv6 branch is intentionally a coarse
		// "contains colon" check, not full address parsing. Anything
		// with a colon and a valid 0-128 prefix passes.
		{"this::contains::colons/64", true},
	}
	for _, c := range cases {
		if got := isValidSingleCIDR(c.s); got != c.want {
			t.Errorf("isValidSingleCIDR(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// =========================================================================
// isValidServiceAction / isValidTimeRange / isValidSeverity
// =========================================================================

func TestIsValidServiceAction(t *testing.T) {
	for _, a := range []string{"start", "stop", "restart"} {
		if !isValidServiceAction(a) {
			t.Errorf("isValidServiceAction(%q) should be true", a)
		}
	}
	for _, a := range []string{"reload", "kill", "Start", "", " start"} {
		if isValidServiceAction(a) {
			t.Errorf("isValidServiceAction(%q) should be false", a)
		}
	}
}

func TestIsValidTimeRange(t *testing.T) {
	for _, a := range []string{"1h", "24h", "7d", "30d"} {
		if !isValidTimeRange(a) {
			t.Errorf("isValidTimeRange(%q) should be true", a)
		}
	}
	for _, a := range []string{"2h", "365d", "", "1H", "24 h"} {
		if isValidTimeRange(a) {
			t.Errorf("isValidTimeRange(%q) should be false", a)
		}
	}
}

func TestIsValidSeverity(t *testing.T) {
	for _, a := range []string{"critical", "high", "medium", "low"} {
		if !isValidSeverity(a) {
			t.Errorf("isValidSeverity(%q) should be true", a)
		}
	}
	for _, a := range []string{"Critical", "info", "warning", "", "HIGH"} {
		if isValidSeverity(a) {
			t.Errorf("isValidSeverity(%q) should be false", a)
		}
	}
}
