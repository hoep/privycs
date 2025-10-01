package entities

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
)

// Shared test constants used across all security event test modules
const (
	// Source identifiers
	testSourceIdentifier = "test-source-001"

	// Event identifiers
	testEventTitle       = "Test Security Event"
	testEventDescription = "Test security event description for comprehensive testing"

	// User identifiers
	testEventUserID = "test-event-user-001"
)

// TestSecurityEvent_NewSecurityEvent tests basic security event creation
func TestSecurityEvent_NewSecurityEvent(t *testing.T) {
	source := EventSource{
		Type:       "service",
		Identifier: testSourceIdentifier,
		Name:       "Test Service",
		IPAddress:  net.IPv4(127, 0, 0, 100).String(),
		Location:   "datacenter-1",
	}

	tests := []struct {
		name        string
		eventType   EventType
		severity    Severity
		title       string
		description string
		source      EventSource
		wantErr     bool
	}{
		{
			name:        "valid_authentication_event",
			eventType:   EventTypeAuthentication,
			severity:    SeverityMedium,
			title:       testEventTitle,
			description: testEventDescription,
			source:      source,
			wantErr:     false,
		},
		{
			name:        "valid_intrusion_critical_event",
			eventType:   EventTypeIntrusion,
			severity:    SeverityCritical,
			title:       "Critical Intrusion Detected",
			description: "Critical security breach detected",
			source:      source,
			wantErr:     false,
		},
		{
			name:        "empty_title",
			eventType:   EventTypeAccess,
			severity:    SeverityMedium,
			title:       "",
			description: testEventDescription,
			source:      source,
			wantErr:     true,
		},
		{
			name:        "empty_event_type",
			eventType:   "",
			severity:    SeverityMedium,
			title:       testEventTitle,
			description: testEventDescription,
			source:      source,
			wantErr:     true,
		},
		{
			name:        "empty_source_identifier",
			eventType:   EventTypeAccess,
			severity:    SeverityMedium,
			title:       testEventTitle,
			description: testEventDescription,
			source:      EventSource{Type: "service", Identifier: ""},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := NewSecurityEvent(tt.eventType, tt.severity, tt.title, tt.description, tt.source)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewSecurityEvent() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewSecurityEvent() unexpected error = %v", err)
				return
			}

			if event.Type != tt.eventType {
				t.Errorf("NewSecurityEvent() Type = %v, want %v", event.Type, tt.eventType)
			}

			if event.Severity != tt.severity {
				t.Errorf("NewSecurityEvent() Severity = %v, want %v", event.Severity, tt.severity)
			}

			if event.Title != tt.title {
				t.Errorf("NewSecurityEvent() Title = %v, want %v", event.Title, tt.title)
			}

			if event.Status != EventStatusNew {
				t.Errorf("NewSecurityEvent() Status = %v, want %v (new events should have 'new' status)", event.Status, EventStatusNew)
			}

			if event.ID == "" {
				t.Errorf("NewSecurityEvent() ID should not be empty")
			}

			if event.CreatedAt.IsZero() {
				t.Errorf("NewSecurityEvent() CreatedAt should not be zero")
			}

			if event.RiskScore < 0 || event.RiskScore > 100 {
				t.Errorf("NewSecurityEvent() RiskScore = %v, should be between 0 and 100", event.RiskScore)
			}

			if event.Confidence < 0 || event.Confidence > 100 {
				t.Errorf("NewSecurityEvent() Confidence = %v, should be between 0 and 100", event.Confidence)
			}
		})
	}
}

// TestSecurityEvent_EventTypes tests all supported event types
func TestSecurityEvent_EventTypes(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	eventTypes := []EventType{
		EventTypeAuthentication,
		EventTypeAuthorization,
		EventTypeAccess,
		EventTypeNetwork,
		EventTypeFirewall,
		EventTypeIntrusion,
		EventTypeMalware,
		EventTypeDataAccess,
		EventTypeCompliance,
		EventTypeAnomaly,
	}

	for _, eventType := range eventTypes {
		t.Run(string(eventType), func(t *testing.T) {
			event, err := NewSecurityEvent(eventType, SeverityMedium, testEventTitle, testEventDescription, source)
			if err != nil {
				t.Errorf("NewSecurityEvent() with event type %v failed: %v", eventType, err)
				return
			}

			if event.Type != eventType {
				t.Errorf("NewSecurityEvent() Type = %v, want %v", event.Type, eventType)
			}
		})
	}
}

// TestSecurityEvent_SeverityLevels tests all supported severity levels
func TestSecurityEvent_SeverityLevels(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	severityLevels := []Severity{
		SeverityInfo,
		SeverityLow,
		SeverityMedium,
		SeverityHigh,
		SeverityCritical,
	}

	for _, severity := range severityLevels {
		t.Run(string(severity), func(t *testing.T) {
			event, err := NewSecurityEvent(EventTypeAccess, severity, testEventTitle, testEventDescription, source)
			if err != nil {
				t.Errorf("NewSecurityEvent() with severity %v failed: %v", severity, err)
				return
			}

			if event.Severity != severity {
				t.Errorf("NewSecurityEvent() Severity = %v, want %v", event.Severity, severity)
			}

			// Verify threat level is set appropriately based on severity
			expectedMinThreatLevel := ThreatLevelLow
			switch severity {
			case SeverityCritical:
				expectedMinThreatLevel = ThreatLevelCritical
			case SeverityHigh:
				expectedMinThreatLevel = ThreatLevelHigh
			case SeverityMedium:
				expectedMinThreatLevel = ThreatLevelMedium
			case SeverityLow, SeverityInfo:
				expectedMinThreatLevel = ThreatLevelLow
			}

			if event.ThreatLevel < expectedMinThreatLevel {
				t.Errorf("NewSecurityEvent() ThreatLevel = %v, want at least %v for severity %v", event.ThreatLevel, expectedMinThreatLevel, severity)
			}
		})
	}
}

// TestSecurityEvent_SetTarget tests setting event target
func TestSecurityEvent_SetTarget(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	target := EventTarget{
		Type:       "database",
		Identifier: "prod-db-001",
		Name:       "Production Database",
		Path:       "/var/lib/mysql",
		Attributes: map[string]string{
			"classification": "confidential",
			"backup_status":  "enabled",
		},
	}

	initialVersion := event.Version

	event.SetTarget(target)

	if event.Target.Type != target.Type {
		t.Errorf("SetTarget() Type = %v, want %v", event.Target.Type, target.Type)
	}

	if event.Target.Identifier != target.Identifier {
		t.Errorf("SetTarget() Identifier = %v, want %v", event.Target.Identifier, target.Identifier)
	}

	if event.Target.Name != target.Name {
		t.Errorf("SetTarget() Name = %v, want %v", event.Target.Name, target.Name)
	}

	if event.Version != initialVersion+1 {
		t.Errorf("SetTarget() version = %v, want %v", event.Version, initialVersion+1)
	}
}

// TestSecurityEvent_AuditTrail tests audit trail functionality
func TestSecurityEvent_AuditTrail(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Initial audit entry should be created
	if len(event.AuditTrail) < 1 {
		t.Errorf("AuditTrail should have at least one entry for event creation")
	}

	// Perform actions that should create audit entries
	event.AddTag("test-tag")
	event.SetLabel("test-label", "test-value")
	event.Acknowledge(testEventUserID)

	// Verify audit trail has grown
	if len(event.AuditTrail) < 3 {
		t.Errorf("AuditTrail should have at least 3 entries after multiple actions, got %v", len(event.AuditTrail))
	}

	// Verify audit entries are well-formed
	for i, entry := range event.AuditTrail {
		if entry.Timestamp.IsZero() {
			t.Errorf("AuditTrail entry %d has zero timestamp", i)
		}
		if entry.Action == "" {
			t.Errorf("AuditTrail entry %d has empty action", i)
		}
	}
}

// TestSecurityEvent_StatusTransitions tests valid and invalid status transitions
func TestSecurityEvent_StatusTransitions(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	tests := []struct {
		name          string
		initialStatus EventStatus
		action        func(*SecurityEvent) error
		wantErr       bool
		expectedFinal EventStatus
	}{
		{
			name:          "acknowledge_new_event",
			initialStatus: EventStatusNew,
			action: func(e *SecurityEvent) error {
				return e.Acknowledge(testEventUserID)
			},
			wantErr:       false,
			expectedFinal: EventStatusAcknowledged,
		},
		{
			name:          "assign_acknowledged_event",
			initialStatus: EventStatusAcknowledged,
			action: func(e *SecurityEvent) error {
				return e.Assign(testEventUserID, "assigner")
			},
			wantErr:       false,
			expectedFinal: EventStatusInProgress,
		},
		{
			name:          "resolve_in_progress_event",
			initialStatus: EventStatusInProgress,
			action: func(e *SecurityEvent) error {
				return e.Resolve(testEventUserID, "Resolution text")
			},
			wantErr:       false,
			expectedFinal: EventStatusResolved,
		},
		{
			name:          "close_resolved_event",
			initialStatus: EventStatusResolved,
			action: func(e *SecurityEvent) error {
				return e.Close(testEventUserID)
			},
			wantErr:       false,
			expectedFinal: EventStatusClosed,
		},
		{
			name:          "mark_false_positive_new_event",
			initialStatus: EventStatusNew,
			action: func(e *SecurityEvent) error {
				return e.MarkFalsePositive(testEventUserID, "False alarm")
			},
			wantErr:       false,
			expectedFinal: EventStatusFalsePositive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)
			event.Status = tt.initialStatus

			err := tt.action(event)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Action expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Action unexpected error = %v", err)
				return
			}

			if event.Status != tt.expectedFinal {
				t.Errorf("Status = %v, want %v", event.Status, tt.expectedFinal)
			}
		})
	}
}

// TestSecurityEvent_Serialization tests JSON serialization and deserialization
func TestSecurityEvent_Serialization(t *testing.T) {
	source := EventSource{
		Type:       "network",
		Identifier: testSourceIdentifier,
		Name:       "Test Network Device",
		IPAddress:  net.IPv4(127, 0, 0, 100).String(),
		Location:   "datacenter-1",
	}

	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical,
		"Test Intrusion Event",
		"Test intrusion event for serialization testing",
		source)

	// Add some complex data
	event.AddTag("test-tag-1")
	event.AddTag("test-tag-2")
	event.SetLabel("test-label-1", "value-1")
	event.SetLabel("test-label-2", "value-2")

	target := EventTarget{
		Type:       "server",
		Identifier: "srv-001",
		Name:       "Test Server",
	}
	event.SetTarget(target)

	// Serialize to JSON
	jsonStr, err := event.ToJSON()
	if err != nil {
		t.Errorf("ToJSON() unexpected error = %v", err)
		return
	}

	if jsonStr == "" {
		t.Errorf("ToJSON() returned empty string")
		return
	}

	// Deserialize from JSON
	var unmarshalled SecurityEvent
	err = json.Unmarshal([]byte(jsonStr), &unmarshalled)
	if err != nil {
		t.Errorf("JSON unmarshal failed: %v", err)
		return
	}

	// Verify key fields
	if unmarshalled.ID != event.ID {
		t.Errorf("JSON round-trip ID mismatch: got %v, want %v", unmarshalled.ID, event.ID)
	}

	if unmarshalled.Type != event.Type {
		t.Errorf("JSON round-trip Type mismatch: got %v, want %v", unmarshalled.Type, event.Type)
	}

	if unmarshalled.Severity != event.Severity {
		t.Errorf("JSON round-trip Severity mismatch: got %v, want %v", unmarshalled.Severity, event.Severity)
	}

	if unmarshalled.Title != event.Title {
		t.Errorf("JSON round-trip Title mismatch: got %v, want %v", unmarshalled.Title, event.Title)
	}

	if len(unmarshalled.Tags) != len(event.Tags) {
		t.Errorf("JSON round-trip Tags count mismatch: got %v, want %v", len(unmarshalled.Tags), len(event.Tags))
	}

	if len(unmarshalled.Labels) != len(event.Labels) {
		t.Errorf("JSON round-trip Labels count mismatch: got %v, want %v", len(unmarshalled.Labels), len(event.Labels))
	}
}

// TestSecurityEvent_VersionIncrement tests that version is properly incremented
func TestSecurityEvent_VersionIncrement(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	initialVersion := event.Version

	// Actions that should increment version
	actions := []func(){
		func() { event.AddTag("tag1") },
		func() { event.SetLabel("key1", "value1") },
		func() { event.AddResponseAction("action1") },
		func() { event.AddRemediationStep("step1") },
		func() { event.AddChildEvent("child1") },
	}

	expectedVersion := initialVersion
	for i, action := range actions {
		action()
		expectedVersion++
		if event.Version != expectedVersion {
			t.Errorf("After action %d: version = %v, want %v", i, event.Version, expectedVersion)
		}
	}
}

// Benchmark tests for performance validation

// BenchmarkNewSecurityEvent benchmarks security event creation
func BenchmarkNewSecurityEvent(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)
	}
}

// BenchmarkSecurityEvent_ToJSON benchmarks JSON serialization
func BenchmarkSecurityEvent_ToJSON(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Add some data to make serialization realistic
	event.AddTag("tag1")
	event.SetLabel("key1", "value1")
	event.AddResponseAction("action1")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event.ToJSON()
	}
}

// BenchmarkSecurityEvent_Validate benchmarks validation performance
func BenchmarkSecurityEvent_Validate(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event.Validate()
	}
}

// Helper function to verify error contains expected pattern
func assertErrorContains(t *testing.T, err error, pattern string) {
	t.Helper()
	if err == nil {
		t.Errorf("Expected error containing '%s' but got nil", pattern)
		return
	}
	if !strings.Contains(err.Error(), pattern) {
		t.Errorf("Error '%v' does not contain expected pattern '%s'", err, pattern)
	}
}

// Helper function to verify no error
func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
}
