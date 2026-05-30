package main

// Coverage tests for pure helpers in agent_config_agent_api_handlers.go
// (Phase F-167).
//
// Covers:
//   parseDriftItems   -- []interface{} -> []DriftItemType
//   parseActualState  -- map -> json.RawMessage (with nil fallback)
//   getString         -- map[string]interface{} typed string lookup
//
// These are the load-bearing converters between the WebSocket
// agent->gateway JSON payload and the typed gateway structs.

import (
	"encoding/json"
	"testing"
)

// ============================================================================
// parseDriftItems
// ============================================================================

func TestParseDriftItems_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	got := parseDriftItems(nil)
	if got != nil {
		t.Errorf("nil input must yield nil, got %v", got)
	}
}

// CONTRACT PIN: non-map entries are silently dropped. The agent
// is trusted to send well-shaped items; a misshapen entry should
// not stop the rest of the drift report from landing.
func TestParseDriftItems_SkipsNonMapEntries(t *testing.T) {
	t.Parallel()
	got := parseDriftItems([]interface{}{
		"not-a-map",
		42,
		map[string]interface{}{
			"drift_type":    "missing",
			"resource_type": "interface",
			"resource_path": "wg0",
		},
	})
	if len(got) != 1 {
		t.Fatalf("expected 1 valid entry, got %d", len(got))
	}
	if got[0].DriftType != "missing" {
		t.Errorf("DriftType: got %q", got[0].DriftType)
	}
	if got[0].ResourceType != "interface" {
		t.Errorf("ResourceType: got %q", got[0].ResourceType)
	}
	if got[0].ResourcePath != "wg0" {
		t.Errorf("ResourcePath: got %q", got[0].ResourcePath)
	}
}

// CONTRACT PIN: expected_value and actual_value are pass-through
// interface{} -- they can be strings, numbers, bools, or maps
// depending on the kind of drift. The parser must NOT coerce them.
func TestParseDriftItems_PreservesValueTypes(t *testing.T) {
	t.Parallel()
	got := parseDriftItems([]interface{}{
		map[string]interface{}{
			"drift_type":     "diff",
			"expected_value": float64(42),
			"actual_value":   "string-value",
		},
		map[string]interface{}{
			"drift_type":     "diff",
			"expected_value": map[string]interface{}{"nested": true},
			"actual_value":   nil,
		},
	})
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(got))
	}
	if got[0].ExpectedValue != float64(42) {
		t.Errorf("ExpectedValue type drift: %T %v", got[0].ExpectedValue, got[0].ExpectedValue)
	}
	if got[1].ActualValue != nil {
		t.Errorf("nil ActualValue not preserved: %v", got[1].ActualValue)
	}
}

// ============================================================================
// parseActualState
// ============================================================================

func TestParseActualState_MissingReturnsNil(t *testing.T) {
	t.Parallel()
	got := parseActualState(map[string]interface{}{"other_field": "x"})
	if got != nil {
		t.Errorf("missing actual_state must yield nil, got %v", got)
	}
}

func TestParseActualState_NilValueReturnsNil(t *testing.T) {
	t.Parallel()
	got := parseActualState(map[string]interface{}{"actual_state": nil})
	if got != nil {
		t.Errorf("nil actual_state must yield nil, got %v", got)
	}
}

// CONTRACT PIN: any JSON-serializable value rendering succeeds and
// becomes a json.RawMessage carrying the marshalled bytes. The
// audit pipeline stores this RawMessage verbatim.
func TestParseActualState_MarshalsMapValue(t *testing.T) {
	t.Parallel()
	got := parseActualState(map[string]interface{}{
		"actual_state": map[string]interface{}{"key": "value", "count": 42},
	})
	if got == nil {
		t.Fatal("expected non-nil RawMessage")
	}
	// Round-trip the RawMessage to verify it's valid JSON.
	var rt map[string]interface{}
	if err := json.Unmarshal(got, &rt); err != nil {
		t.Fatalf("RawMessage not valid JSON: %v", err)
	}
	if rt["key"] != "value" {
		t.Errorf("payload not preserved: %v", rt)
	}
}

// ============================================================================
// getString
// ============================================================================

func TestGetString_KeyPresentReturnsValue(t *testing.T) {
	t.Parallel()
	got := getString(map[string]interface{}{"foo": "bar"}, "foo")
	if got != "bar" {
		t.Errorf("got %q want bar", got)
	}
}

// CONTRACT PIN: a non-string value (number, bool, nil, map) MUST
// yield "" rather than panicking on a failed type assertion. The
// drift-parse loop runs against agent-supplied JSON; defensive
// handling is what keeps a malformed payload from killing the
// whole drift report.
func TestGetString_WrongTypeReturnsEmpty(t *testing.T) {
	t.Parallel()
	cases := map[string]interface{}{
		"num":  42,
		"bool": true,
		"nil":  nil,
		"map":  map[string]interface{}{},
	}
	for key, val := range cases {
		m := map[string]interface{}{key: val}
		if got := getString(m, key); got != "" {
			t.Errorf("key=%s value=%v: got %q want \"\"", key, val, got)
		}
	}
}

func TestGetString_MissingKeyReturnsEmpty(t *testing.T) {
	t.Parallel()
	if got := getString(map[string]interface{}{}, "absent"); got != "" {
		t.Errorf("missing key should yield empty string, got %q", got)
	}
}
