package main

// Coverage tests for the pure, cleanly-testable helpers in
// log_rotation_websocket_handler.go:
//
//   (*LogRotationSyncMessage).ToMap  -- builds the WebSocket Data map,
//                                        with conditional inclusion of
//                                        optional fields.
//   extractServiceStatus             -- type-asserts a nested service
//                                        status map out of message Data.
//
// The remaining functions in that file (SendLogRotationSync,
// PushLogRotationConfigToAgent, HandleLogRotationConfigAck,
// HandleLogRotationStatus, the sync worker, ...) are WebSocket /
// DB-manager bound and are intentionally not exercised here.

import (
	"testing"
	"time"
)

// ============================================================================
// (*LogRotationSyncMessage).ToMap
// ============================================================================

// UcLogRotToMapAlwaysPresentFields verifies the four unconditional keys are
// always emitted with the correct values and formats.
func UcLogRotToMapAlwaysPresentFields(t *testing.T) {
	ts := time.Date(2026, 7, 3, 10, 20, 30, 0, time.UTC)
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       "agent-xyz",
		Timestamp:     ts,
		ConfigVersion: 7,
	}

	data := msg.ToMap()

	if data["type"] != MessageTypeLogRotationConfigSync {
		t.Errorf("type = %v, want %q", data["type"], MessageTypeLogRotationConfigSync)
	}
	if data["agent_id"] != "agent-xyz" {
		t.Errorf("agent_id = %v, want agent-xyz", data["agent_id"])
	}
	if data["config_version"] != 7 {
		t.Errorf("config_version = %v, want 7", data["config_version"])
	}
	if got, want := data["timestamp"], ts.Format(time.RFC3339); got != want {
		t.Errorf("timestamp = %v, want %v", got, want)
	}
}

// UcLogRotToMapOmitsEmptyOptionals verifies that empty/nil optional fields are
// NOT added to the map.
func UcLogRotToMapOmitsEmptyOptionals(t *testing.T) {
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       "a1",
		Timestamp:     time.Now(),
		ConfigVersion: 1,
		// RequestID, PendingID empty; CrowdSec, Suricata nil
	}

	data := msg.ToMap()

	for _, k := range []string{"request_id", "pending_id", "crowdsec", "suricata"} {
		if _, ok := data[k]; ok {
			t.Errorf("expected key %q to be omitted, but it was present: %v", k, data[k])
		}
	}
}

// UcLogRotToMapIncludesPopulatedOptionals verifies that populated optional
// fields are added, and that the service configs are passed through by
// reference.
func UcLogRotToMapIncludesPopulatedOptionals(t *testing.T) {
	crowd := DefaultCrowdSecConfig()
	suri := DefaultSuricataConfig()
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       "a2",
		Timestamp:     time.Now(),
		ConfigVersion: 3,
		RequestID:     "req-1",
		PendingID:     "pend-1",
		CrowdSec:      crowd,
		Suricata:      suri,
	}

	data := msg.ToMap()

	if data["request_id"] != "req-1" {
		t.Errorf("request_id = %v, want req-1", data["request_id"])
	}
	if data["pending_id"] != "pend-1" {
		t.Errorf("pending_id = %v, want pend-1", data["pending_id"])
	}
	if data["crowdsec"] != crowd {
		t.Errorf("crowdsec = %v, want same pointer as input", data["crowdsec"])
	}
	if data["suricata"] != suri {
		t.Errorf("suricata = %v, want same pointer as input", data["suricata"])
	}
}

// UcLogRotToMapPartialOptionals verifies mixed presence: RequestID set but
// PendingID empty; CrowdSec set but Suricata nil.
func UcLogRotToMapPartialOptionals(t *testing.T) {
	msg := &LogRotationSyncMessage{
		Type:          MessageTypeLogRotationConfigSync,
		AgentID:       "a3",
		Timestamp:     time.Now(),
		ConfigVersion: 2,
		RequestID:     "only-request",
		CrowdSec:      DefaultCrowdSecConfig(),
	}

	data := msg.ToMap()

	if _, ok := data["request_id"]; !ok {
		t.Error("request_id should be present")
	}
	if _, ok := data["pending_id"]; ok {
		t.Error("pending_id should be omitted")
	}
	if _, ok := data["crowdsec"]; !ok {
		t.Error("crowdsec should be present")
	}
	if _, ok := data["suricata"]; ok {
		t.Error("suricata should be omitted")
	}
}

// ============================================================================
// extractServiceStatus
// ============================================================================

// UcLogRotExtractServiceStatusPresent verifies a nested map is returned
// unchanged for a matching service name.
func UcLogRotExtractServiceStatusPresent(t *testing.T) {
	nested := map[string]interface{}{
		"status":         "healthy",
		"rotation_count": 4,
	}
	data := map[string]interface{}{
		"crowdsec": nested,
	}

	got := extractServiceStatus(data, "crowdsec")
	if got == nil {
		t.Fatal("expected non-nil status map")
	}
	if got["status"] != "healthy" {
		t.Errorf("status = %v, want healthy", got["status"])
	}
	if got["rotation_count"] != 4 {
		t.Errorf("rotation_count = %v, want 4", got["rotation_count"])
	}
}

// UcLogRotExtractServiceStatusMissing verifies nil is returned when the key
// is absent.
func UcLogRotExtractServiceStatusMissing(t *testing.T) {
	data := map[string]interface{}{
		"suricata": map[string]interface{}{"status": "warning"},
	}
	if got := extractServiceStatus(data, "crowdsec"); got != nil {
		t.Errorf("expected nil for missing key, got %v", got)
	}
}

// UcLogRotExtractServiceStatusWrongType verifies nil is returned when the key
// exists but the value is not a map[string]interface{}.
func UcLogRotExtractServiceStatusWrongType(t *testing.T) {
	data := map[string]interface{}{
		"crowdsec": "not-a-map",
		"suricata": 42,
	}
	if got := extractServiceStatus(data, "crowdsec"); got != nil {
		t.Errorf("expected nil for string value, got %v", got)
	}
	if got := extractServiceStatus(data, "suricata"); got != nil {
		t.Errorf("expected nil for int value, got %v", got)
	}
}

// UcLogRotExtractServiceStatusEmptyData verifies nil is returned from an empty
// data map.
func UcLogRotExtractServiceStatusEmptyData(t *testing.T) {
	if got := extractServiceStatus(map[string]interface{}{}, "crowdsec"); got != nil {
		t.Errorf("expected nil for empty data, got %v", got)
	}
}

// ============================================================================
// Top-level test entry points (Go test discovery requires TestXxx names).
// ============================================================================

func TestUcLogRotToMap(t *testing.T) {
	t.Run("AlwaysPresentFields", UcLogRotToMapAlwaysPresentFields)
	t.Run("OmitsEmptyOptionals", UcLogRotToMapOmitsEmptyOptionals)
	t.Run("IncludesPopulatedOptionals", UcLogRotToMapIncludesPopulatedOptionals)
	t.Run("PartialOptionals", UcLogRotToMapPartialOptionals)
}

func TestUcLogRotExtractServiceStatus(t *testing.T) {
	t.Run("Present", UcLogRotExtractServiceStatusPresent)
	t.Run("Missing", UcLogRotExtractServiceStatusMissing)
	t.Run("WrongType", UcLogRotExtractServiceStatusWrongType)
	t.Run("EmptyData", UcLogRotExtractServiceStatusEmptyData)
}
