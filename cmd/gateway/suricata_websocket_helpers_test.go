package main

// Tests for suricata_websocket_helpers.go -- targets the 5 pure
// extract* funcs (out of 8 total). The other 3 (isIPWhitelisted,
// createCrowdSecDecisionFromSuricata, updateAgentSuricataInstalled)
// all hit the DB and are intentionally out of scope here.
//
// These extractors are the bridge between untyped WebSocket map[string]
// interface{} payloads and the typed SuricataStatus / SuricataAlert
// structs that the rest of the gateway works with. The contract that
// matters most:
//
//   "Missing or wrong-typed values must leave the destination field
//    unmodified (NOT zero it out)."
//
// A regression that zeroed out a field on a missing key would break
// partial updates: every WebSocket payload would have to ship the
// complete struct or the gateway would silently overwrite live state
// with zeros. This file pins that contract explicitly.

import (
	"strings"
	"testing"
)

// ============================================================================
// extractSuricataStatusFields + extractSuricataStatusIntFields
// ============================================================================

func TestExtractSuricataStatusFields_Happy(t *testing.T) {
	t.Parallel()
	s := &SuricataStatus{}
	data := map[string]interface{}{
		"installed":          true,
		"service_running":    true,
		"version":            "7.0.0",
		"ruleset_version":    "2024-05-23",
		"interface":          "eth0",
		"home_net":           "10.0.0.0/8",
		"mode":               "ips",
		"drop_rate":          0.05,
		"cpu_usage":          12.5,
		"packets_per_second": float64(50000),
		"memory_usage_mb":    float64(256),
		"rules_loaded":       float64(40000),
		"rules_enabled":      float64(38000),
		"alerts_critical":    float64(5),
		"alerts_high":        float64(12),
		"alerts_medium":      float64(33),
		"alerts_low":         float64(100),
	}
	extractSuricataStatusFields(s, data)

	// String fields
	if !s.Installed || !s.ServiceRunning {
		t.Errorf("booleans not set: %+v", s)
	}
	if s.Version != "7.0.0" || s.RulesetVersion != "2024-05-23" {
		t.Errorf("string fields: %+v", s)
	}
	if s.Interface != "eth0" || s.HomeNet != "10.0.0.0/8" || s.Mode != "ips" {
		t.Errorf("interface/home_net/mode: %+v", s)
	}
	// Float fields
	if s.DropRate != 0.05 || s.CPUUsage != 12.5 {
		t.Errorf("float fields: %+v", s)
	}
	// Int fields (via extractSuricataStatusIntFields)
	if s.PacketsPerSecond != 50000 || s.MemoryUsageMB != 256 {
		t.Errorf("int fields: %+v", s)
	}
	if s.RulesLoaded != 40000 || s.RulesEnabled != 38000 {
		t.Errorf("rules fields: %+v", s)
	}
	if s.AlertsCritical != 5 || s.AlertsHigh != 12 || s.AlertsMedium != 33 || s.AlertsLow != 100 {
		t.Errorf("alerts fields: %+v", s)
	}
}

// CONTRACT PIN: missing keys must NOT zero out existing fields.
// Partial WebSocket payloads (only a few changed fields shipped) must
// not erase the rest of the struct.
func TestExtractSuricataStatusFields_MissingKeysPreserveExistingValues(t *testing.T) {
	t.Parallel()
	s := &SuricataStatus{
		Installed:      true,
		ServiceRunning: true,
		Version:        "7.0.0",
		Interface:      "eth0",
		AlertsCritical: 42,
	}
	// Ship an empty data map; everything should be left as-is.
	extractSuricataStatusFields(s, map[string]interface{}{})
	if !s.Installed || !s.ServiceRunning || s.Version != "7.0.0" || s.Interface != "eth0" || s.AlertsCritical != 42 {
		t.Errorf("missing keys overwrote existing values: %+v", s)
	}
}

// CONTRACT PIN: wrong-typed values must NOT mutate the destination
// field. (A string in a 'bool' slot would otherwise coerce-trick into
// false; a number-as-string in a 'float' slot is similar.)
func TestExtractSuricataStatusFields_WrongTypesAreSkipped(t *testing.T) {
	t.Parallel()
	s := &SuricataStatus{
		Installed: true,
		Version:   "7.0.0",
		CPUUsage:  10.5,
	}
	data := map[string]interface{}{
		"installed": "true", // string in bool slot
		"version":   42,     // int in string slot
		"cpu_usage": "12.5", // string in float slot
	}
	extractSuricataStatusFields(s, data)
	if !s.Installed {
		t.Error("string-in-bool slot zeroed Installed")
	}
	if s.Version != "7.0.0" {
		t.Errorf("int-in-string slot mutated Version: %q", s.Version)
	}
	if s.CPUUsage != 10.5 {
		t.Errorf("string-in-float slot mutated CPUUsage: %v", s.CPUUsage)
	}
}

func TestExtractSuricataStatusIntFields_OnlySetsProvidedKeys(t *testing.T) {
	t.Parallel()
	s := &SuricataStatus{PacketsPerSecond: 99, MemoryUsageMB: 999, AlertsCritical: 7}
	// Only ship one of the keys.
	extractSuricataStatusIntFields(s, map[string]interface{}{
		"packets_per_second": float64(123),
	})
	if s.PacketsPerSecond != 123 {
		t.Errorf("PacketsPerSecond = %d", s.PacketsPerSecond)
	}
	// Other fields must be untouched.
	if s.MemoryUsageMB != 999 || s.AlertsCritical != 7 {
		t.Errorf("untouched fields mutated: %+v", s)
	}
}

// ============================================================================
// extractSuricataAlertFields + extractSuricataAlertIntFields + HTTP
// ============================================================================

func TestExtractSuricataAlertFields_Happy(t *testing.T) {
	t.Parallel()
	a := &SuricataAlert{}
	data := map[string]interface{}{
		"alert_id":          "alert-1",
		"in_iface":          "eth0",
		"event_type":        "alert",
		"src_ip":            "192.0.2.1",
		"dest_ip":           "192.0.2.2",
		"proto":             "TCP",
		"signature":         "ET MALWARE Generic IRC",
		"category":          "A Network Trojan was detected",
		"severity":          "high",
		"action":            "blocked",
		"flow_id":           float64(12345),
		"src_port":          float64(54321),
		"dest_port":         float64(80),
		"signature_id":      float64(2000001),
		"gid":               float64(1),
		"rev":               float64(3),
		"payload_printable": "GET / HTTP/1.1\r\n",
		"metadata": map[string]interface{}{
			"category": "trojan",
			"author":   "ET-Team",
		},
		"http": map[string]interface{}{
			"hostname":        "attacker.example.com",
			"url":             "/payload.exe",
			"http_method":     "GET",
			"http_user_agent": "WiFiBoy/1.0",
			"status":          float64(200),
		},
	}
	extractSuricataAlertFields(a, data)

	if a.AlertID != "alert-1" || a.InIface != "eth0" {
		t.Errorf("string fields: %+v", a)
	}
	if a.SrcIP != "192.0.2.1" || a.DestIP != "192.0.2.2" {
		t.Errorf("IPs: %+v", a)
	}
	if a.Severity != "high" || a.Action != "blocked" {
		t.Errorf("severity/action: %+v", a)
	}
	// Ints
	if a.FlowID != 12345 || a.SrcPort != 54321 || a.DestPort != 80 {
		t.Errorf("ports: %+v", a)
	}
	if a.SignatureID != 2000001 || a.Gid != 1 || a.Rev != 3 {
		t.Errorf("sig ids: %+v", a)
	}
	// HTTP nested
	if a.HTTPHostname != "attacker.example.com" || a.HTTPURL != "/payload.exe" {
		t.Errorf("HTTP fields: %+v", a)
	}
	if a.HTTPStatus != 200 {
		t.Errorf("HTTPStatus = %d", a.HTTPStatus)
	}
	// Payload
	if !strings.Contains(a.PayloadPrintable, "GET /") {
		t.Errorf("PayloadPrintable: %q", a.PayloadPrintable)
	}
	// Metadata serialised to JSON string.
	if !strings.Contains(a.Metadata, "trojan") {
		t.Errorf("Metadata JSON missing 'trojan': %q", a.Metadata)
	}
}

// CONTRACT PIN: when 'http' is missing from data (non-HTTP alert) the
// extractor must NOT panic and must leave the HTTP* fields untouched.
func TestExtractSuricataAlertHTTPFields_MissingHTTPBlock(t *testing.T) {
	t.Parallel()
	a := &SuricataAlert{
		HTTPHostname: "existing-value",
		HTTPStatus:   42,
	}
	extractSuricataAlertHTTPFields(a, map[string]interface{}{})
	if a.HTTPHostname != "existing-value" {
		t.Errorf("HTTPHostname overwritten when 'http' missing: %q", a.HTTPHostname)
	}
	if a.HTTPStatus != 42 {
		t.Errorf("HTTPStatus overwritten: %d", a.HTTPStatus)
	}
}

func TestExtractSuricataAlertHTTPFields_WrongTypeHTTPBlock(t *testing.T) {
	t.Parallel()
	a := &SuricataAlert{HTTPHostname: "preserve"}
	// 'http' present but not a map[string]interface{} -- function must
	// short-circuit gracefully.
	data := map[string]interface{}{"http": "not-a-map"}
	extractSuricataAlertHTTPFields(a, data)
	if a.HTTPHostname != "preserve" {
		t.Errorf("HTTPHostname mutated on type mismatch: %q", a.HTTPHostname)
	}
}

// CONTRACT PIN: extractSuricataAlertIntFields ignores missing keys
// (don't zero existing values).
func TestExtractSuricataAlertIntFields_PreservesUnsetFields(t *testing.T) {
	t.Parallel()
	a := &SuricataAlert{FlowID: 999, SrcPort: 1234, Rev: 7}
	extractSuricataAlertIntFields(a, map[string]interface{}{
		"src_port": float64(80),
	})
	if a.SrcPort != 80 {
		t.Errorf("SrcPort = %d", a.SrcPort)
	}
	if a.FlowID != 999 || a.Rev != 7 {
		t.Errorf("untouched fields mutated: %+v", a)
	}
}

// CONTRACT PIN: malformed metadata (e.g. unmarshallable) doesn't panic
// or leave a half-formed string in Metadata.
func TestExtractSuricataAlertFields_BadMetadataIsSkipped(t *testing.T) {
	t.Parallel()
	a := &SuricataAlert{}
	// 'metadata' as wrong type -> the type assertion fails -> field
	// stays empty (no panic).
	extractSuricataAlertFields(a, map[string]interface{}{
		"metadata": "not-a-map",
	})
	if a.Metadata != "" {
		t.Errorf("Metadata should be empty when not a map, got %q", a.Metadata)
	}
}
