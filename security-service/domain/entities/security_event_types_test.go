package entities

import (
	"testing"
)

func TestEventTypesDeclaration(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		expected  string
	}{
		{"authentication", EventTypeAuthentication, "authentication"},
		{"authorization", EventTypeAuthorization, "authorization"},
		{"access", EventTypeAccess, "access"},
		{"network", EventTypeNetwork, "network"},
		{"firewall", EventTypeFirewall, "firewall"},
		{"intrusion", EventTypeIntrusion, "intrusion"},
		{"malware", EventTypeMalware, "malware"},
		{"data_access", EventTypeDataAccess, "data_access"},
		{"compliance", EventTypeCompliance, "compliance"},
		{"anomaly", EventTypeAnomaly, "anomaly"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.eventType) != tt.expected {
				t.Errorf("Expected event type %s, got %s", tt.expected, string(tt.eventType))
			}
		})
	}
}

func TestSeverityLevelsDeclaration(t *testing.T) {
	tests := []struct {
		name     string
		severity Severity
		expected string
	}{
		{"critical", SeverityCritical, "critical"},
		{"high", SeverityHigh, "high"},
		{"medium", SeverityMedium, "medium"},
		{"low", SeverityLow, "low"},
		{"info", SeverityInfo, "info"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.severity) != tt.expected {
				t.Errorf("Expected severity %s, got %s", tt.expected, string(tt.severity))
			}
		})
	}
}

func TestEventStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   EventStatus
		expected string
	}{
		{"new", EventStatusNew, "new"},
		{"acknowledged", EventStatusAcknowledged, "acknowledged"},
		{"in_progress", EventStatusInProgress, "in_progress"},
		{"resolved", EventStatusResolved, "resolved"},
		{"closed", EventStatusClosed, "closed"},
		{"false_positive", EventStatusFalsePositive, "false_positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("Expected status %s, got %s", tt.expected, string(tt.status))
			}
		})
	}
}

func TestThreatLevels(t *testing.T) {
	tests := []struct {
		name        string
		threatLevel ThreatLevel
		expected    string
	}{
		{"none", ThreatLevelNone, "none"},
		{"low", ThreatLevelLow, "low"},
		{"medium", ThreatLevelMedium, "medium"},
		{"high", ThreatLevelHigh, "high"},
		{"critical", ThreatLevelCritical, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.threatLevel) != tt.expected {
				t.Errorf("Expected threat level %s, got %s", tt.expected, string(tt.threatLevel))
			}
		})
	}
}

func TestRiskLevels(t *testing.T) {
	tests := []struct {
		name      string
		riskLevel RiskLevel
		expected  string
	}{
		{"very_low", RiskLevelVeryLow, "very_low"},
		{"low", RiskLevelLow, "low"},
		{"medium", RiskLevelMedium, "medium"},
		{"high", RiskLevelHigh, "high"},
		{"very_high", RiskLevelVeryHigh, "very_high"},
		{"critical", RiskLevelCritical, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.riskLevel) != tt.expected {
				t.Errorf("Expected risk level %s, got %s", tt.expected, string(tt.riskLevel))
			}
		})
	}
}

func TestConfidenceLevels(t *testing.T) {
	tests := []struct {
		name            string
		confidenceLevel ConfidenceLevel
		expected        string
	}{
		{"unknown", ConfidenceLevelUnknown, "unknown"},
		{"low", ConfidenceLevelLow, "low"},
		{"medium", ConfidenceLevelMedium, "medium"},
		{"high", ConfidenceLevelHigh, "high"},
		{"confirmed", ConfidenceLevelConfirmed, "confirmed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.confidenceLevel) != tt.expected {
				t.Errorf("Expected confidence level %s, got %s", tt.expected, string(tt.confidenceLevel))
			}
		})
	}
}

func TestPriorityLevels(t *testing.T) {
	tests := []struct {
		name     string
		priority PriorityLevel
		expected string
	}{
		{"p4", PriorityP4, "p4"},
		{"p3", PriorityP3, "p3"},
		{"p2", PriorityP2, "p2"},
		{"p1", PriorityP1, "p1"},
		{"p0", PriorityP0, "p0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.priority) != tt.expected {
				t.Errorf("Expected priority %s, got %s", tt.expected, string(tt.priority))
			}
		})
	}
}

// Test type conversions and comparisons
func TestSeverityOrdering(t *testing.T) {
	severities := []Severity{
		SeverityInfo,
		SeverityLow,
		SeverityMedium,
		SeverityHigh,
		SeverityCritical,
	}

	// Test that we can compare severity levels (basic string comparison)
	for i := 0; i < len(severities)-1; i++ {
		current := string(severities[i])
		next := string(severities[i+1])

		// Verify they are different strings
		if current == next {
			t.Errorf("Severities should be different: %s == %s", current, next)
		}
	}
}

func TestThreatLevelOrdering(t *testing.T) {
	threatLevels := []ThreatLevel{
		ThreatLevelNone,
		ThreatLevelLow,
		ThreatLevelMedium,
		ThreatLevelHigh,
		ThreatLevelCritical,
	}

	// Test that we can identify different threat levels
	for i := 0; i < len(threatLevels)-1; i++ {
		current := string(threatLevels[i])
		next := string(threatLevels[i+1])

		if current == next {
			t.Errorf("Threat levels should be different: %s == %s", current, next)
		}
	}
}

func TestRiskLevelOrdering(t *testing.T) {
	riskLevels := []RiskLevel{
		RiskLevelVeryLow,
		RiskLevelLow,
		RiskLevelMedium,
		RiskLevelHigh,
		RiskLevelVeryHigh,
		RiskLevelCritical,
	}

	// Test that we can identify different risk levels
	for i := 0; i < len(riskLevels)-1; i++ {
		current := string(riskLevels[i])
		next := string(riskLevels[i+1])

		if current == next {
			t.Errorf("Risk levels should be different: %s == %s", current, next)
		}
	}
}

// Test that types have sensible defaults
func TestTypeDefaults(t *testing.T) {
	var eventType EventType
	var severity Severity
	var status EventStatus
	var threatLevel ThreatLevel
	var riskLevel RiskLevel
	var confidenceLevel ConfidenceLevel
	var priority PriorityLevel

	// These should all be empty strings by default
	if string(eventType) != "" {
		t.Errorf("Expected empty EventType, got %s", string(eventType))
	}

	if string(severity) != "" {
		t.Errorf("Expected empty Severity, got %s", string(severity))
	}

	if string(status) != "" {
		t.Errorf("Expected empty EventStatus, got %s", string(status))
	}

	if string(threatLevel) != "" {
		t.Errorf("Expected empty ThreatLevel, got %s", string(threatLevel))
	}

	if string(riskLevel) != "" {
		t.Errorf("Expected empty RiskLevel, got %s", string(riskLevel))
	}

	if string(confidenceLevel) != "" {
		t.Errorf("Expected empty ConfidenceLevel, got %s", string(confidenceLevel))
	}

	if string(priority) != "" {
		t.Errorf("Expected empty PriorityLevel, got %s", string(priority))
	}
}

// Test SecurityEventID type
func TestSecurityEventID(t *testing.T) {
	id := SecurityEventID("test-event-123")
	expected := "test-event-123"

	if string(id) != expected {
		t.Errorf("Expected SecurityEventID %s, got %s", expected, string(id))
	}

	// Test empty ID
	emptyID := SecurityEventID("")
	if string(emptyID) != "" {
		t.Errorf("Expected empty SecurityEventID, got %s", string(emptyID))
	}
}

// Test type safety - these should not compile if types are mixed incorrectly
func TestTypeSafety(t *testing.T) {
	eventType := EventTypeAuthentication
	severity := SeverityHigh
	status := EventStatusNew

	// These should be different types and not equal
	if string(eventType) == string(severity) {
		t.Error("EventType and Severity should not be equal")
	}

	if string(severity) == string(status) {
		t.Error("Severity and EventStatus should not be equal")
	}

	if string(eventType) == string(status) {
		t.Error("EventType and EventStatus should not be equal")
	}
}

// Benchmark tests for type operations
func BenchmarkEventTypeString(b *testing.B) {
	eventType := EventTypeAuthentication
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = string(eventType)
	}
}

func BenchmarkSeverityString(b *testing.B) {
	severity := SeverityHigh
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = string(severity)
	}
}

func BenchmarkEventStatusString(b *testing.B) {
	status := EventStatusAcknowledged
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = string(status)
	}
}
