package entities

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
)

func TestSecurityEvent_SetContext(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	context := EventContext{
		SessionID:   "session-123",
		RequestID:   "request-456",
		UserID:      testEventUserID,
		DeviceID:    "device-789",
		Application: "test-app",
		CustomData: map[string]interface{}{
			"custom_field": "custom_value",
		},
	}

	initialUpdatedAt := event.UpdatedAt
	initialVersion := event.Metadata.Version

	event.SetContext(context)

	// Verify context was set
	if event.Context.SessionID != context.SessionID {
		t.Errorf("SetContext() sessionID = %v, want %v", event.Context.SessionID, context.SessionID)
	}
	if event.Context.RequestID != context.RequestID {
		t.Errorf("SetContext() requestID = %v, want %v", event.Context.RequestID, context.RequestID)
	}
	if event.Context.UserID != context.UserID {
		t.Errorf("SetContext() userID = %v, want %v", event.Context.UserID, context.UserID)
	}

	// Verify CustomData was initialized if nil
	if event.Context.CustomData == nil {
		t.Errorf("SetContext() customData was not initialized")
	}

	// Verify UpdatedAt was updated
	if !event.UpdatedAt.After(initialUpdatedAt) {
		t.Errorf("SetContext() UpdatedAt was not updated")
	}

	// Verify version was incremented
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("SetContext() version = %v, want %v", event.Metadata.Version, initialVersion+1)
	}
}

func TestSecurityEvent_SetThreatIndicators(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityHigh, testEventTitle, testEventDescription, source)

	indicators := ThreatIndicators{
		IOCs:         []string{"malicious-domain.com", net.IPv4(127, 0, 0, 199).String()},
		TTPs:         []string{"T1566", "T1059"},
		CVEs:         []string{"CVE-2021-44228", "CVE-2021-45046"},
		MITRE_ATT_CK: []string{"T1190", "T1055"},
		ThreatActors: []string{"APT29", "Lazarus"},
		Signatures: map[string]string{
			"yara":  "rule_malware_detection",
			"snort": "sid:1000001",
		},
	}

	initialThreatLevel := event.Threat.Level
	initialVersion := event.Metadata.Version

	event.SetThreatIndicators(indicators)

	// Verify indicators were set
	if len(event.Threat.Indicators.IOCs) != len(indicators.IOCs) {
		t.Errorf("SetThreatIndicators() IOCs count = %v, want %v", len(event.Threat.Indicators.IOCs), len(indicators.IOCs))
	}
	if len(event.Threat.Indicators.CVEs) != len(indicators.CVEs) {
		t.Errorf("SetThreatIndicators() CVEs count = %v, want %v", len(event.Threat.Indicators.CVEs), len(indicators.CVEs))
	}
	if len(event.Threat.Indicators.ThreatActors) != len(indicators.ThreatActors) {
		t.Errorf("SetThreatIndicators() ThreatActors count = %v, want %v", len(event.Threat.Indicators.ThreatActors), len(indicators.ThreatActors))
	}

	// Verify threat level was adjusted
	if event.Threat.Level <= initialThreatLevel {
		// With threat actors, should be at least high
		if event.Threat.Level < ThreatLevelHigh {
			t.Errorf("SetThreatIndicators() threatLevel = %v, want at least %v", event.Threat.Level, ThreatLevelHigh)
		}
	}

	// Verify version was incremented
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("SetThreatIndicators() version = %v, want %v", event.Metadata.Version, initialVersion+1)
	}
}

func TestSecurityEvent_TagsAndLabels(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Test AddTag
	tag1 := "security-incident"
	tag2 := "network-access"

	event.AddTag(tag1)
	if len(event.Metadata.Tags) != 1 || event.Metadata.Tags[0] != tag1 {
		t.Errorf("AddTag() failed to add tag: got %v", event.Metadata.Tags)
	}

	event.AddTag(tag2)
	if len(event.Metadata.Tags) != 2 {
		t.Errorf("AddTag() failed to add second tag: got %v", event.Metadata.Tags)
	}

	// Test adding duplicate tag
	event.AddTag(tag1)
	if len(event.Metadata.Tags) != 2 {
		t.Errorf("AddTag() added duplicate tag: got %v", event.Metadata.Tags)
	}

	// Test SetLabel
	key := "incident_category"
	value := "authentication_failure"

	event.SetLabel(key, value)
	if event.Metadata.Labels[key] != value {
		t.Errorf("SetLabel() failed: got %v, want %v", event.Metadata.Labels[key], value)
	}

	// Test overwriting label
	newValue := "access_violation"
	event.SetLabel(key, newValue)
	if event.Metadata.Labels[key] != newValue {
		t.Errorf("SetLabel() failed to overwrite: got %v, want %v", event.Metadata.Labels[key], newValue)
	}
}

func TestSecurityEvent_ToJSON(t *testing.T) {
	source := EventSource{
		Type:       "service",
		Identifier: testSourceIdentifier,
		Name:       "Test Service",
		IPAddress:  net.IPv4(127, 0, 0, 100).String(),
	}

	event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityHigh, testEventTitle, testEventDescription, source)
	event.AddTag("test-tag")
	event.SetLabel("test-label", "test-value")

	jsonStr, err := event.ToJSON()
	if err != nil {
		t.Errorf("ToJSON() unexpected error = %v", err)
		return
	}

	if jsonStr == "" {
		t.Errorf("ToJSON() returned empty string")
		return
	}

	// Test JSON can be unmarshalled
	var unmarshalledEvent SecurityEvent
	err = json.Unmarshal([]byte(jsonStr), &unmarshalledEvent)
	if err != nil {
		t.Errorf("ToJSON() produced invalid JSON: %v", err)
		return
	}

	// Basic validation
	if unmarshalledEvent.ID != event.ID {
		t.Errorf("ToJSON() ID mismatch: got %v, want %v", unmarshalledEvent.ID, event.ID)
	}
	if unmarshalledEvent.Title != event.Title {
		t.Errorf("ToJSON() Title mismatch: got %v, want %v", unmarshalledEvent.Title, event.Title)
	}
	if unmarshalledEvent.Type != event.Type {
		t.Errorf("ToJSON() Type mismatch: got %v, want %v", unmarshalledEvent.Type, event.Type)
	}
}

func TestSecurityEvent_Validate(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	tests := []struct {
		name         string
		setupEvent   func() *SecurityEvent
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_event",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				return event
			},
			wantErr: false,
		},
		{
			name: "invalid_empty_id",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.ID = ""
				return event
			},
			wantErr:      true,
			errorPattern: "event ID is required",
		},
		{
			name: "invalid_empty_type",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Type = ""
				return event
			},
			wantErr:      true,
			errorPattern: "event type is required",
		},
		{
			name: "invalid_risk_score_too_high",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Threat.RiskScore = 150 // Too high
				return event
			},
			wantErr:      true,
			errorPattern: "risk score must be between 0 and 100",
		},
		{
			name: "invalid_confidence_too_low",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Threat.Confidence = -10 // Too low
				return event
			},
			wantErr:      true,
			errorPattern: "confidence must be between 0 and 100",
		},
		{
			name: "invalid_priority_too_high",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Metadata.Priority = 10 // Too high
				return event
			},
			wantErr:      true,
			errorPattern: "priority must be between 1 and 5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := tt.setupEvent()

			err := event.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Validate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

// Test threat level adjustment based on indicators
func TestSecurityEvent_ThreatLevelAdjustment(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	tests := []struct {
		name              string
		initialSeverity   Severity
		indicators        ThreatIndicators
		expectedMinThreat ThreatLevel
	}{
		{
			name:            "cve_indicators_raise_threat",
			initialSeverity: SeverityLow,
			indicators: ThreatIndicators{
				CVEs: []string{"CVE-2021-44228"},
			},
			expectedMinThreat: ThreatLevelMedium,
		},
		{
			name:            "mitre_attack_indicators_raise_threat",
			initialSeverity: SeverityLow,
			indicators: ThreatIndicators{
				MITRE_ATT_CK: []string{"T1190", "T1055"},
			},
			expectedMinThreat: ThreatLevelMedium,
		},
		{
			name:            "threat_actors_raise_to_high",
			initialSeverity: SeverityMedium,
			indicators: ThreatIndicators{
				ThreatActors: []string{"APT29"},
			},
			expectedMinThreat: ThreatLevelHigh,
		},
		{
			name:            "ttps_raise_to_high",
			initialSeverity: SeverityMedium,
			indicators: ThreatIndicators{
				TTPs: []string{"T1566", "T1059"},
			},
			expectedMinThreat: ThreatLevelHigh,
		},
		{
			name:              "no_indicators_no_change",
			initialSeverity:   SeverityLow,
			indicators:        ThreatIndicators{},
			expectedMinThreat: ThreatLevelLow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, _ := NewSecurityEvent(EventTypeIntrusion, tt.initialSeverity, testEventTitle, testEventDescription, source)

			event.SetThreatIndicators(tt.indicators)

			if event.Threat.Level < tt.expectedMinThreat {
				t.Errorf("SetThreatIndicators() threatLevel = %v, want at least %v", event.Threat.Level, tt.expectedMinThreat)
			}
		})
	}
}

// Test risk score calculation
func TestRiskScoreCalculation(t *testing.T) {
	tests := []struct {
		name            string
		eventType       EventType
		severity        Severity
		expectedMinimum int
		expectedMaximum int
	}{
		{
			name:            "critical_intrusion",
			eventType:       EventTypeIntrusion,
			severity:        SeverityCritical,
			expectedMinimum: 90,
			expectedMaximum: 100,
		},
		{
			name:            "high_malware",
			eventType:       EventTypeMalware,
			severity:        SeverityHigh,
			expectedMinimum: 75,
			expectedMaximum: 100,
		},
		{
			name:            "medium_authentication",
			eventType:       EventTypeAuthentication,
			severity:        SeverityMedium,
			expectedMinimum: 50,
			expectedMaximum: 80,
		},
		{
			name:            "low_compliance",
			eventType:       EventTypeCompliance,
			severity:        SeverityLow,
			expectedMinimum: 20,
			expectedMaximum: 35,
		},
		{
			name:            "info_access",
			eventType:       EventTypeAccess,
			severity:        SeverityInfo,
			expectedMinimum: 10,
			expectedMaximum: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := EventSource{Type: "service", Identifier: testSourceIdentifier}
			event, _ := NewSecurityEvent(tt.eventType, tt.severity, testEventTitle, testEventDescription, source)

			if event.Threat.RiskScore < tt.expectedMinimum {
				t.Errorf("RiskScore = %v, want at least %v", event.Threat.RiskScore, tt.expectedMinimum)
			}
			if event.Threat.RiskScore > tt.expectedMaximum {
				t.Errorf("RiskScore = %v, want at most %v", event.Threat.RiskScore, tt.expectedMaximum)
			}
		})
	}
}
