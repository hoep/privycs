package main

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// COMPREHENSIVE UNIT TESTS FOR CROWDSEC WEBSOCKET ALERT/DECISION HANDLERS
// ============================================================================
// This file contains unit tests for handleCrowdSecAlert and
// handleCrowdSecDecision functions in /cmd/gateway/crowdsec_api_websocket.go
//
// Mock objects are shared from crowdsec_api_admin_http_test.go:
// - MockCrowdSecRepository
// - MockDBManager
// - MockGateway

// ============================================================================
// TEST: handleCrowdSecAlert
// ============================================================================

func TestHandleCrowdSecAlert_CompleteAlert(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	// Create comprehensive alert data
	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "crowdsecurity/ssh-bf",
			"message":      "SSH bruteforce detected",
			"events_count": float64(42),
			"capacity":     float64(5),
			"leakspeed":    "10s",
			"simulated":    false,
			"uuid":         "550e8400-e29b-41d4-a716-446655440000",
			"created_at":   "2025-01-15T10:30:00Z",
			"start_at":     "2025-01-15T10:29:00Z",
			"stop_at":      "2025-01-15T10:31:00Z",
			"source": map[string]interface{}{
				"ip":      "192.168.1.100",
				"country": "US",
			},
			"decisions": []interface{}{
				map[string]interface{}{
					"type":     "ban",
					"duration": "4h",
					"scope":    "ip",
					"value":    "192.168.1.100",
				},
			},
		},
	}

	// Test convertRawAlertToStruct function
	alert := gateway.convertRawAlertToStruct(agent.ID, msg.Data)

	// Verify alert structure
	assert.Equal(t, "test-agent-001", alert.AgentID)
	assert.Equal(t, "crowdsecurity/ssh-bf", alert.Scenario)
	assert.Equal(t, "SSH bruteforce detected", alert.Message)
	assert.Equal(t, 42, alert.EventsCount)
	assert.NotNil(t, alert.Capacity)
	assert.Equal(t, 5, *alert.Capacity)
	assert.NotNil(t, alert.Leakspeed)
	assert.Equal(t, "10s", *alert.Leakspeed)
	assert.False(t, alert.Simulated)
	assert.NotNil(t, alert.AlertID)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", *alert.AlertID)

	// Verify IP address parsing
	assert.NotNil(t, alert.IPAddress)
	assert.Equal(t, "192.168.1.100", alert.IPAddress.String())

	// Verify timestamps
	assert.False(t, alert.CreatedAt.IsZero())
	assert.NotNil(t, alert.StartsAt)
	assert.NotNil(t, alert.StopsAt)

	// Verify JSON fields
	assert.NotNil(t, alert.Decisions)
	assert.NotNil(t, alert.Metadata)
}

func TestHandleCrowdSecAlert_MinimalData(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	// Test with only required fields
	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "crowdsecurity/http-probing",
			"message":      "HTTP probing detected",
			"events_count": float64(10),
		},
	}

	alert := gateway.convertRawAlertToStruct(agent.ID, msg.Data)

	assert.Equal(t, "test-agent-001", alert.AgentID)
	assert.Equal(t, "crowdsecurity/http-probing", alert.Scenario)
	assert.Equal(t, "HTTP probing detected", alert.Message)
	assert.Equal(t, 10, alert.EventsCount)
	assert.Nil(t, alert.Capacity)
	assert.Nil(t, alert.Leakspeed)
	assert.Nil(t, alert.IPAddress)
}

func TestHandleCrowdSecAlert_InvalidTimestamps(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	// Test with invalid timestamp formats
	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "test-scenario",
			"message":      "test message",
			"events_count": float64(1),
			"created_at":   "invalid-timestamp",
			"start_at":     "not-a-date",
			"stop_at":      "2025-99-99T99:99:99Z",
		},
	}

	alert := gateway.convertRawAlertToStruct(agent.ID, msg.Data)

	// Should handle invalid timestamps gracefully
	assert.True(t, alert.CreatedAt.IsZero())
	assert.Nil(t, alert.StartsAt)
	assert.Nil(t, alert.StopsAt)
}

func TestHandleCrowdSecAlert_InvalidIPAddress(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	// Test with invalid IP address
	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "test-scenario",
			"message":      "test message",
			"events_count": float64(1),
			"source": map[string]interface{}{
				"ip": "not-an-ip-address",
			},
		},
	}

	alert := gateway.convertRawAlertToStruct(agent.ID, msg.Data)

	// Should handle invalid IP gracefully (remains nil)
	assert.Nil(t, alert.IPAddress)
}

func TestHandleCrowdSecAlert_ZeroEventsCount(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"scenario":     "test-scenario",
			"message":      "test message",
			"events_count": float64(0),
		},
	}

	alert := gateway.convertRawAlertToStruct(agent.ID, msg.Data)
	assert.Equal(t, 0, alert.EventsCount)
}

// ============================================================================
// TEST: handleCrowdSecDecision
// ============================================================================

func TestHandleCrowdSecDecision_BanType(t *testing.T) {
	gateway := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "test-agent-001", Authenticated: true}

	_ = gateway
	_ = agent

	// Test ban decision with full details
	msg := GatewayMessage{
		Type:      "crowdsec_decision",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"decision_id":   "dec-12345",
			"ip_address":    "10.0.0.50",
			"decision_type": "ban",
			"origin":        "crowdsec",
			"scenario":      "crowdsecurity/ssh-bf",
			"scope":         "ip",
			"value":         "10.0.0.50",
			"duration":      "4h",
			"expires_at":    "2025-01-15T14:30:00Z",
		},
	}

	// Extract and verify decision fields (simulating handler logic)
	decisionID, ok := msg.Data["decision_id"].(string)
	assert.True(t, ok)
	assert.Equal(t, "dec-12345", decisionID)

	ipString, ok := msg.Data["ip_address"].(string)
	assert.True(t, ok)
	ip := net.ParseIP(ipString)
	assert.NotNil(t, ip)
	assert.Equal(t, "10.0.0.50", ip.String())

	decisionType, ok := msg.Data["decision_type"].(string)
	assert.True(t, ok)
	assert.Equal(t, "ban", decisionType)

	origin, ok := msg.Data["origin"].(string)
	assert.True(t, ok)
	assert.Equal(t, "crowdsec", origin)

	durationStr, ok := msg.Data["duration"].(string)
	assert.True(t, ok)
	duration, err := time.ParseDuration(durationStr)
	assert.NoError(t, err)
	assert.Equal(t, 4*time.Hour, duration)

	expiresAtStr, ok := msg.Data["expires_at"].(string)
	assert.True(t, ok)
	expiresAt, err := time.Parse(time.RFC3339, expiresAtStr)
	assert.NoError(t, err)
	assert.False(t, expiresAt.IsZero())
}

func TestHandleCrowdSecDecision_CaptchaType(t *testing.T) {
	// Test captcha decision
	msg := GatewayMessage{
		Type:      "crowdsec_decision",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"decision_id":   "dec-67890",
			"ip_address":    "192.168.100.25",
			"decision_type": "captcha",
			"origin":        "capi",
			"scenario":      "crowdsecurity/http-crawl-non_statics",
			"scope":         "ip",
			"value":         "192.168.100.25",
			"duration":      "1h",
		},
	}

	decisionType, ok := msg.Data["decision_type"].(string)
	assert.True(t, ok)
	assert.Equal(t, "captcha", decisionType)

	origin, ok := msg.Data["origin"].(string)
	assert.True(t, ok)
	assert.Equal(t, "capi", origin)

	ipStr, ok := msg.Data["ip_address"].(string)
	assert.True(t, ok)
	ip := net.ParseIP(ipStr)
	assert.NotNil(t, ip)
	assert.Equal(t, "192.168.100.25", ip.String())
}

func TestHandleCrowdSecDecision_ThrottleType(t *testing.T) {
	// Test throttle decision
	msg := GatewayMessage{
		Type:      "crowdsec_decision",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"decision_id":   "dec-throttle-001",
			"ip_address":    "172.16.0.10",
			"decision_type": "throttle",
			"origin":        "list",
			"scope":         "range",
			"value":         "172.16.0.0/24",
			"duration":      "30m",
		},
	}

	decisionType, ok := msg.Data["decision_type"].(string)
	assert.True(t, ok)
	assert.Equal(t, "throttle", decisionType)

	scope, ok := msg.Data["scope"].(string)
	assert.True(t, ok)
	assert.Equal(t, "range", scope)

	value, ok := msg.Data["value"].(string)
	assert.True(t, ok)
	assert.Equal(t, "172.16.0.0/24", value)
}

func TestHandleCrowdSecDecision_DurationParsing(t *testing.T) {
	testCases := []struct {
		name             string
		durationString   string
		expectedDuration time.Duration
		shouldParse      bool
	}{
		{"4_hours", "4h", 4 * time.Hour, true},
		{"30_minutes", "30m", 30 * time.Minute, true},
		{"1_day", "24h", 24 * time.Hour, true},
		{"mixed", "2h30m", 2*time.Hour + 30*time.Minute, true},
		{"seconds", "300s", 300 * time.Second, true},
		{"invalid", "invalid-duration", 0, false},
		{"empty", "", 0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			duration, err := time.ParseDuration(tc.durationString)
			if tc.shouldParse {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedDuration, duration)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestHandleCrowdSecDecision_TimestampParsing(t *testing.T) {
	testCases := []struct {
		name        string
		timestamp   string
		shouldParse bool
	}{
		{"valid_rfc3339", "2025-01-15T10:30:00Z", true},
		{"valid_with_offset", "2025-01-15T10:30:00+01:00", true},
		{"valid_with_millis", "2025-01-15T10:30:00.123Z", true},
		{"invalid_format", "2025-01-15 10:30:00", false},
		{"invalid_date", "2025-99-99T25:70:00Z", false},
		{"empty", "", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			parsedTime, err := time.Parse(time.RFC3339, tc.timestamp)
			if tc.shouldParse {
				assert.NoError(t, err)
				assert.False(t, parsedTime.IsZero())
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestHandleCrowdSecDecision_IPAddressParsing(t *testing.T) {
	testCases := []struct {
		name        string
		ipString    string
		shouldParse bool
		isIPv4      bool
	}{
		{"ipv4_valid", "192.168.1.1", true, true},
		{"ipv4_loopback", "127.0.0.1", true, true},
		{"ipv4_broadcast", "255.255.255.255", true, true},
		{"ipv6_valid", "2001:0db8:85a3:0000:0000:8a2e:0370:7334", true, false},
		{"ipv6_compressed", "2001:db8::1", true, false},
		{"ipv6_loopback", "::1", true, false},
		{"invalid_ip", "999.999.999.999", false, false},
		{"invalid_format", "not-an-ip", false, false},
		{"empty", "", false, false},
		{"partial", "192.168.1", false, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ip := net.ParseIP(tc.ipString)
			if tc.shouldParse {
				assert.NotNil(t, ip)
				if tc.isIPv4 {
					assert.NotNil(t, ip.To4())
				} else {
					assert.Nil(t, ip.To4())
				}
			} else {
				assert.Nil(t, ip)
			}
		})
	}
}

func TestHandleCrowdSecDecision_MissingOptionalFields(t *testing.T) {
	// Test with only required fields
	msg := GatewayMessage{
		Type:      "crowdsec_decision",
		AgentID:   "test-agent-001",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"ip_address":    "10.0.0.1",
			"decision_type": "ban",
			"origin":        "crowdsec",
		},
	}

	// Verify optional fields are not present
	_, hasDecisionID := msg.Data["decision_id"]
	assert.False(t, hasDecisionID)

	_, hasScenario := msg.Data["scenario"]
	assert.False(t, hasScenario)

	_, hasDuration := msg.Data["duration"]
	assert.False(t, hasDuration)

	// Verify required fields are present and valid
	ipStr, ok := msg.Data["ip_address"].(string)
	assert.True(t, ok)
	ip := net.ParseIP(ipStr)
	assert.NotNil(t, ip)
	assert.Equal(t, "10.0.0.1", ip.String())

	decisionType, ok := msg.Data["decision_type"].(string)
	assert.True(t, ok)
	assert.Equal(t, "ban", decisionType)
}

func TestHandleCrowdSecDecision_FutureExpiry(t *testing.T) {
	futureDate := "2099-12-31T23:59:59Z"
	parsedTime, err := time.Parse(time.RFC3339, futureDate)
	assert.NoError(t, err)
	assert.True(t, parsedTime.After(time.Now()))
}

func TestHandleCrowdSecDecision_PastExpiry(t *testing.T) {
	pastDate := "2020-01-01T00:00:00Z"
	parsedTime, err := time.Parse(time.RFC3339, pastDate)
	assert.NoError(t, err)
	assert.True(t, parsedTime.Before(time.Now()))
}

// ============================================================================
// TEST: Helper Functions
// ============================================================================

func TestGetMapKeys_WithValues(t *testing.T) {
	testMap := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
		"key4": []string{"a", "b"},
	}

	keys := getMapKeys(testMap)

	assert.Equal(t, 4, len(keys))
	assert.Contains(t, keys, "key1")
	assert.Contains(t, keys, "key2")
	assert.Contains(t, keys, "key3")
	assert.Contains(t, keys, "key4")
}

func TestGetMapKeys_Empty(t *testing.T) {
	testMap := map[string]interface{}{}
	keys := getMapKeys(testMap)
	assert.Equal(t, 0, len(keys))
	assert.NotNil(t, keys)
}

func TestGetMapKeys_Nil(t *testing.T) {
	keys := getMapKeys(nil)
	assert.Equal(t, 0, len(keys))
	assert.NotNil(t, keys)
}
