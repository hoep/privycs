package main

import (
	"testing"
	"time"
)

// These tests cover the pure field-extraction / classification helpers in
// suricata_reporter_helpers.go. Every function under test is a method on
// *SuricataReporter but only reads the supplied EVE-JSON entry map, so a
// zero-value reporter is sufficient (no agent / WebSocket / file IO needed).

func newTestReporter() *SuricataReporter { return &SuricataReporter{} }

func TestSuricataHelper_ExtractTimestamp(t *testing.T) {
	r := newTestReporter()

	// Valid RFC3339Nano timestamp is parsed exactly.
	got := r.extractTimestamp(map[string]interface{}{
		"timestamp": "2026-06-19T12:34:56.789012Z",
	})
	want, _ := time.Parse(time.RFC3339Nano, "2026-06-19T12:34:56.789012Z")
	if !got.Equal(want) {
		t.Errorf("valid timestamp: got %v, want %v", got, want)
	}

	// Suricata default eve.json offset format (e.g. +00:00) is also RFC3339-ish.
	gotOff := r.extractTimestamp(map[string]interface{}{
		"timestamp": "2026-06-19T12:34:56.000000+00:00",
	})
	wantOff, _ := time.Parse(time.RFC3339Nano, "2026-06-19T12:34:56.000000+00:00")
	if !gotOff.Equal(wantOff) {
		t.Errorf("offset timestamp: got %v, want %v", gotOff, wantOff)
	}

	// For missing / wrong-type / unparseable values it falls back to ~now.
	for name, entry := range map[string]map[string]interface{}{
		"missing":      {},
		"wrong type":   {"timestamp": 12345},
		"unparseable":  {"timestamp": "not-a-timestamp"},
		"empty string": {"timestamp": ""},
	} {
		before := time.Now().Add(-2 * time.Second)
		got := r.extractTimestamp(entry)
		after := time.Now().Add(2 * time.Second)
		if got.Before(before) || got.After(after) {
			t.Errorf("%s: fallback timestamp %v not within [%v,%v]", name, got, before, after)
		}
	}
}

func TestSuricataHelper_ExtractString(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name  string
		entry map[string]interface{}
		key   string
		want  string
	}{
		{"present string", map[string]interface{}{"src_ip": "10.0.0.5"}, "src_ip", "10.0.0.5"},
		{"empty string value", map[string]interface{}{"proto": ""}, "proto", ""},
		{"missing key", map[string]interface{}{"src_ip": "10.0.0.5"}, "dest_ip", ""},
		{"wrong type (number)", map[string]interface{}{"src_port": float64(443)}, "src_port", ""},
		{"wrong type (nil)", map[string]interface{}{"x": nil}, "x", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractString(tc.entry, tc.key); got != tc.want {
				t.Errorf("extractString(%q) = %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}

func TestSuricataHelper_ExtractNestedString(t *testing.T) {
	r := newTestReporter()
	entry := map[string]interface{}{
		"alert": map[string]interface{}{
			"signature": "ET SCAN Nmap",
			"category":  "Attempted Information Leak",
			"metadata": map[string]interface{}{
				"created_at": "2024_01_01",
			},
		},
		"top": "value",
	}
	cases := []struct {
		name string
		keys []string
		want string
	}{
		{"single key present", []string{"top"}, "value"},
		{"two levels", []string{"alert", "signature"}, "ET SCAN Nmap"},
		{"three levels", []string{"alert", "metadata", "created_at"}, "2024_01_01"},
		{"missing leaf", []string{"alert", "does_not_exist"}, ""},
		{"missing intermediate", []string{"alert", "nope", "leaf"}, ""},
		{"intermediate not a map", []string{"alert", "signature", "leaf"}, ""},
		{"top key missing", []string{"absent"}, ""},
		{"empty key list", []string{}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractNestedString(entry, tc.keys); got != tc.want {
				t.Errorf("extractNestedString(%v) = %q, want %q", tc.keys, got, tc.want)
			}
		})
	}
}

func TestSuricataHelper_ExtractInt(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name  string
		entry map[string]interface{}
		key   string
		want  int
	}{
		{"present float", map[string]interface{}{"sid": float64(2001219)}, "sid", 2001219},
		{"zero", map[string]interface{}{"sid": float64(0)}, "sid", 0},
		{"truncates fractional", map[string]interface{}{"x": float64(3.9)}, "x", 3},
		{"missing key", map[string]interface{}{}, "sid", 0},
		// JSON unmarshals all numbers to float64; an int literal is the wrong type.
		{"wrong type (int literal)", map[string]interface{}{"sid": 2001219}, "sid", 0},
		{"wrong type (string)", map[string]interface{}{"sid": "2001219"}, "sid", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractInt(tc.entry, tc.key); got != tc.want {
				t.Errorf("extractInt(%q) = %d, want %d", tc.key, got, tc.want)
			}
		})
	}
}

// TestSuricataHelper_ExtractInt_EngineEventSIDRange exercises extractInt at the
// documented Suricata engine-event SID range boundaries (2200000-2299999).
// extractInt itself does NOT classify; it just returns the integer. This test
// pins the boundary values so any future classifier built on top has a stable
// numeric contract.
func TestSuricataHelper_ExtractInt_EngineEventSIDRange(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name string
		sid  int
	}{
		{"just below engine range", 2199999},
		{"engine range low edge", 2200000},
		{"engine range high edge", 2299999},
		{"just above engine range", 2300000},
		{"real ET sid", 2001219},
		{"real GPL sid (icmp ping)", 2100366},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := map[string]interface{}{"signature_id": float64(tc.sid)}
			if got := r.extractInt(entry, "signature_id"); got != tc.sid {
				t.Errorf("SID round-trip = %d, want %d", got, tc.sid)
			}
		})
	}
}

func TestSuricataHelper_ExtractInt64(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name  string
		entry map[string]interface{}
		key   string
		want  int64
	}{
		{"present", map[string]interface{}{"flow_id": float64(1234567890123)}, "flow_id", 1234567890123},
		{"zero", map[string]interface{}{"flow_id": float64(0)}, "flow_id", 0},
		{"missing", map[string]interface{}{}, "flow_id", 0},
		{"wrong type", map[string]interface{}{"flow_id": "x"}, "flow_id", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractInt64(tc.entry, tc.key); got != tc.want {
				t.Errorf("extractInt64(%q) = %d, want %d", tc.key, got, tc.want)
			}
		})
	}
}

func TestSuricataHelper_ExtractSeverityFromInt(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name     string
		alertObj map[string]interface{}
		want     string
	}{
		{"sev 1 critical", map[string]interface{}{"severity": float64(1)}, "critical"},
		{"sev 2 high", map[string]interface{}{"severity": float64(2)}, "high"},
		{"sev 3 medium", map[string]interface{}{"severity": float64(3)}, "medium"},
		{"sev 4 low", map[string]interface{}{"severity": float64(4)}, "low"},
		// Out-of-range / unknown numeric severities default to medium.
		{"sev 0 default medium", map[string]interface{}{"severity": float64(0)}, "medium"},
		{"sev 5 default medium", map[string]interface{}{"severity": float64(5)}, "medium"},
		// Missing severity field defaults to medium (not "unknown").
		{"missing field default medium", map[string]interface{}{}, "medium"},
		// Wrong type also defaults to medium.
		{"wrong type default medium", map[string]interface{}{"severity": "1"}, "medium"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractSeverityFromInt(tc.alertObj); got != tc.want {
				t.Errorf("extractSeverityFromInt(%v) = %q, want %q", tc.alertObj, got, tc.want)
			}
		})
	}
}

func TestSuricataHelper_ExtractSeverity(t *testing.T) {
	r := newTestReporter()
	cases := []struct {
		name  string
		entry map[string]interface{}
		want  string
	}{
		{
			"nested alert critical",
			map[string]interface{}{"alert": map[string]interface{}{"severity": float64(1)}},
			"critical",
		},
		{
			"nested alert low",
			map[string]interface{}{"alert": map[string]interface{}{"severity": float64(4)}},
			"low",
		},
		{
			"alert present but no severity -> medium",
			map[string]interface{}{"alert": map[string]interface{}{"signature": "x"}},
			"medium",
		},
		// No alert object at all -> "unknown" (distinct from the missing-severity
		// case, which yields "medium").
		{"no alert object -> unknown", map[string]interface{}{}, "unknown"},
		{"alert wrong type -> unknown", map[string]interface{}{"alert": "not-a-map"}, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.extractSeverity(tc.entry); got != tc.want {
				t.Errorf("extractSeverity(%v) = %q, want %q", tc.entry, got, tc.want)
			}
		})
	}
}
