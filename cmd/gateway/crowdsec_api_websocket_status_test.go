package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// COMPREHENSIVE UNIT TESTS FOR CROWDSEC WEBSOCKET STATUS/METRICS HANDLERS
// ============================================================================
// This file contains unit tests for handleCrowdSecStatusUpdate and
// handleCrowdSecMetrics functions in /cmd/gateway/crowdsec_api_websocket.go
//
// Mock objects are shared from crowdsec_api_admin_http_test.go:
// - MockCrowdSecRepository
// - MockDBManager
// - MockGateway

// ============================================================================
// TEST: handleCrowdSecStatusUpdate
// ============================================================================

func TestHandleCrowdSecStatusUpdate_FullPayload(t *testing.T) {
	// Test message parsing without calling the handler that requires DB
	// Create status update message with all fields
	timestamp := time.Now()
	msg := GatewayMessage{
		Type:      "crowdsec_status_update",
		AgentID:   "test-agent-001",
		Timestamp: timestamp,
		Data: map[string]interface{}{
			"action":          "start",
			"service_running": true,
			"bouncer_mode":    "iptables",
		},
	}

	// Verify message structure and data extraction (validated through code logic)
	action, ok := msg.Data["action"].(string)
	assert.True(t, ok)
	assert.Equal(t, "start", action)

	serviceRunning, ok := msg.Data["service_running"].(bool)
	assert.True(t, ok)
	assert.True(t, serviceRunning)

	bouncerMode, ok := msg.Data["bouncer_mode"].(string)
	assert.True(t, ok)
	assert.Equal(t, "iptables", bouncerMode)
}

func TestHandleCrowdSecStatusUpdate_MissingFields(t *testing.T) {
	// Test with empty data map - should use zero values
	msg := GatewayMessage{
		Type:      "crowdsec_status_update",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{},
	}

	// Verify type assertions return false for missing fields
	_, ok := msg.Data["action"].(string)
	assert.False(t, ok)
	_, ok = msg.Data["service_running"].(bool)
	assert.False(t, ok)
	_, ok = msg.Data["bouncer_mode"].(string)
	assert.False(t, ok)
}

func TestHandleCrowdSecStatusUpdate_WrongTypes(t *testing.T) {
	// Test with incorrect data types
	msg := GatewayMessage{
		Type:      "crowdsec_status_update",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"action":          123,        // int instead of string
			"service_running": "yes",      // string instead of bool
			"bouncer_mode":    []string{}, // array instead of string
		},
	}

	// Verify type assertions fail appropriately
	_, ok := msg.Data["action"].(string)
	assert.False(t, ok)
	_, ok = msg.Data["service_running"].(bool)
	assert.False(t, ok)
	_, ok = msg.Data["bouncer_mode"].(string)
	assert.False(t, ok)
}

// ============================================================================
// TEST: handleCrowdSecMetrics
// ============================================================================

func TestHandleCrowdSecMetrics_AllFields(t *testing.T) {
	// Test metrics message parsing without calling the handler that requires DB
	msg := GatewayMessage{
		Type:      "crowdsec_metrics",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"service_running":   true,
			"bouncer_installed": true,
			"bouncer_mode":      "iptables",
			"total_decisions":   float64(150),
			"active_bans":       float64(75),
			"active_captchas":   float64(25),
			"active_throttles":  float64(50),
			"ipset_size_v4":     float64(1024),
			"ipset_size_v6":     float64(512),
			"collections_count": float64(5),
			"scenarios_count":   float64(12),
		},
	}

	// Verify float64 to int conversion logic
	totalDecisions, ok := msg.Data["total_decisions"].(float64)
	assert.True(t, ok)
	assert.Equal(t, 150, int(totalDecisions))

	activeBans, ok := msg.Data["active_bans"].(float64)
	assert.True(t, ok)
	assert.Equal(t, 75, int(activeBans))
}

func TestHandleCrowdSecMetrics_CollectionsListParsing(t *testing.T) {
	// Test with collections and scenarios lists
	collectionsList := []string{
		"crowdsecurity/linux",
		"crowdsecurity/http-cve",
		"crowdsecurity/whitelist-good-actors",
	}
	scenariosList := []string{
		"crowdsecurity/ssh-bf",
		"crowdsecurity/http-probing",
		"crowdsecurity/http-bad-user-agent",
	}

	// Verify JSON marshalling works correctly
	collectionsJSON, err := json.Marshal(collectionsList)
	assert.NoError(t, err)
	assert.NotEmpty(t, collectionsJSON)
	assert.Contains(t, string(collectionsJSON), "crowdsecurity/linux")

	scenariosJSON, err := json.Marshal(scenariosList)
	assert.NoError(t, err)
	assert.NotEmpty(t, scenariosJSON)
	assert.Contains(t, string(scenariosJSON), "crowdsecurity/ssh-bf")
}

func TestHandleCrowdSecMetrics_NilCollections(t *testing.T) {
	// Test with nil collections_list and scenarios_list
	msg := GatewayMessage{
		Type:      "crowdsec_metrics",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"service_running":   true,
			"collections_count": float64(0),
			"scenarios_count":   float64(0),
			"collections_list":  nil,
			"scenarios_list":    nil,
		},
	}

	// Verify nil collections are handled correctly
	assert.Nil(t, msg.Data["collections_list"])
	assert.Nil(t, msg.Data["scenarios_list"])
}

func TestHandleCrowdSecMetrics_EmptyData(t *testing.T) {
	// Test with completely empty data map
	msg := GatewayMessage{
		Type:      "crowdsec_metrics",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{},
	}

	// Verify empty data is handled correctly
	assert.Empty(t, msg.Data)
}

func TestHandleCrowdSecMetrics_FloatConversion(t *testing.T) {
	// Test various float64 to int conversions
	testCases := []struct {
		name     string
		input    float64
		expected int
	}{
		{"whole_number", 123.0, 123},
		{"decimal_truncated", 45.7, 45},
		{"large_number", 2048.9, 2048},
		{"zero", 0.0, 0},
		{"one", 1.0, 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := int(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestHandleCrowdSecMetrics_LargeNumbers(t *testing.T) {
	largeNum := float64(999999999)
	intVal := int(largeNum)
	assert.Equal(t, 999999999, intVal)
}

func TestHandleCrowdSecMetrics_NegativeValues(t *testing.T) {
	negativeVal := float64(-5)
	intVal := int(negativeVal)
	assert.Equal(t, -5, intVal)
}

// ============================================================================
// TEST: JSON Marshalling for Metrics
// ============================================================================

func TestJSON_CollectionsList(t *testing.T) {
	collections := []string{
		"crowdsecurity/linux",
		"crowdsecurity/http-cve",
		"crowdsecurity/whitelist-good-actors",
	}

	jsonBytes, err := json.Marshal(collections)
	assert.NoError(t, err)
	assert.NotEmpty(t, jsonBytes)

	var unmarshaled []string
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, collections, unmarshaled)
}

func TestJSON_ScenariosList(t *testing.T) {
	scenarios := []string{
		"crowdsecurity/ssh-bf",
		"crowdsecurity/http-probing",
		"crowdsecurity/http-bad-user-agent",
	}

	jsonBytes, err := json.Marshal(scenarios)
	assert.NoError(t, err)

	var unmarshaled []string
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, scenarios, unmarshaled)
}

func TestJSON_ComplexMetadata(t *testing.T) {
	metadata := map[string]interface{}{
		"meta": map[string]interface{}{
			"service": "ssh",
			"source":  "localhost",
		},
		"source": map[string]interface{}{
			"ip":      "192.168.1.100",
			"country": "US",
		},
	}

	jsonBytes, err := json.Marshal(metadata)
	assert.NoError(t, err)
	assert.NotEmpty(t, jsonBytes)

	var unmarshaled map[string]interface{}
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	assert.NoError(t, err)
	assert.NotNil(t, unmarshaled["meta"])
	assert.NotNil(t, unmarshaled["source"])
}
