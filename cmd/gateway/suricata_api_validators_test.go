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

// IsValid* leaf tests moved to internal/gateway/services
// (suricata_validators_service_test.go).
