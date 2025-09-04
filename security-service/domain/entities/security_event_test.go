package entities

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

// Test data constants for security events
const (
	testEventTitle       = "Test Security Event"
	testEventDescription = "A comprehensive test security event for validation"
	testEventUserID      = "test-user-123"
	testSourceIdentifier = "test-source-001"
	testTargetIdentifier = "test-target-001"
)

func TestNewSecurityEvent(t *testing.T) {
	validSource := EventSource{
		Type:       "service",
		Identifier: testSourceIdentifier,
		Name:       "Test Service",
		IPAddress:  net.IPv4(127, 0, 0, 100).String(),
		UserAgent:  "Test-Agent/1.0",
	}

	tests := []struct {
		name         string
		eventType    EventType
		severity     Severity
		title        string
		description  string
		source       EventSource
		wantErr      bool
		errorPattern string
	}{
		{
			name:        "valid_authentication_event",
			eventType:   EventTypeAuthentication,
			severity:    SeverityHigh,
			title:       testEventTitle,
			description: testEventDescription,
			source:      validSource,
			wantErr:     false,
		},
		{
			name:        "valid_intrusion_event",
			eventType:   EventTypeIntrusion,
			severity:    SeverityCritical,
			title:       "Intrusion Detected",
			description: "Multiple failed login attempts detected from suspicious IP",
			source:      validSource,
			wantErr:     false,
		},
		{
			name:         "empty_event_type",
			eventType:    "",
			severity:     SeverityHigh,
			title:        testEventTitle,
			description:  testEventDescription,
			source:       validSource,
			wantErr:      true,
			errorPattern: "event type is required",
		},
		{
			name:         "empty_severity",
			eventType:    EventTypeAuthentication,
			severity:     "",
			title:        testEventTitle,
			description:  testEventDescription,
			source:       validSource,
			wantErr:      true,
			errorPattern: "severity is required",
		},
		{
			name:         "short_title",
			eventType:    EventTypeAuthentication,
			severity:     SeverityHigh,
			title:        "Test",
			description:  testEventDescription,
			source:       validSource,
			wantErr:      true,
			errorPattern: "title must be between 5 and 200 characters",
		},
		{
			name:         "long_title",
			eventType:    EventTypeAuthentication,
			severity:     SeverityHigh,
			title:        strings.Repeat("A", 201),
			description:  testEventDescription,
			source:       validSource,
			wantErr:      true,
			errorPattern: "title must be between 5 and 200 characters",
		},
		{
			name:         "short_description",
			eventType:    EventTypeAuthentication,
			severity:     SeverityHigh,
			title:        testEventTitle,
			description:  "Short",
			source:       validSource,
			wantErr:      true,
			errorPattern: "description must be between 10 and 2000 characters",
		},
		{
			name:         "long_description",
			eventType:    EventTypeAuthentication,
			severity:     SeverityHigh,
			title:        testEventTitle,
			description:  strings.Repeat("A", 2001),
			source:       validSource,
			wantErr:      true,
			errorPattern: "description must be between 10 and 2000 characters",
		},
		{
			name:        "invalid_source_empty_type",
			eventType:   EventTypeAuthentication,
			severity:    SeverityHigh,
			title:       testEventTitle,
			description: testEventDescription,
			source: EventSource{
				Identifier: testSourceIdentifier,
				Name:       "Test Source",
			},
			wantErr:      true,
			errorPattern: "source type is required",
		},
		{
			name:        "invalid_source_empty_identifier",
			eventType:   EventTypeAuthentication,
			severity:    SeverityHigh,
			title:       testEventTitle,
			description: testEventDescription,
			source: EventSource{
				Type: "service",
				Name: "Test Source",
			},
			wantErr:      true,
			errorPattern: "source identifier is required",
		},
		{
			name:        "invalid_source_bad_ip",
			eventType:   EventTypeAuthentication,
			severity:    SeverityHigh,
			title:       testEventTitle,
			description: testEventDescription,
			source: EventSource{
				Type:       "service",
				Identifier: testSourceIdentifier,
				IPAddress:  "invalid-ip-address",
			},
			wantErr:      true,
			errorPattern: "invalid IP address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := NewSecurityEvent(tt.eventType, tt.severity, tt.title, tt.description, tt.source)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewSecurityEvent() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("NewSecurityEvent() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("NewSecurityEvent() unexpected error = %v", err)
				return
			}

			if event == nil {
				t.Errorf("NewSecurityEvent() returned nil event")
				return
			}

			// Validate created event
			if event.Type != tt.eventType {
				t.Errorf("NewSecurityEvent() type = %v, want %v", event.Type, tt.eventType)
			}
			if event.Severity != tt.severity {
				t.Errorf("NewSecurityEvent() severity = %v, want %v", event.Severity, tt.severity)
			}
			if event.Title != tt.title {
				t.Errorf("NewSecurityEvent() title = %v, want %v", event.Title, tt.title)
			}
			if event.Description != tt.description {
				t.Errorf("NewSecurityEvent() description = %v, want %v", event.Description, tt.description)
			}
			if event.Source.Type != tt.source.Type || event.Source.Identifier != tt.source.Identifier {
				t.Errorf("NewSecurityEvent() source type/identifier mismatch")
			}
			if event.Status != EventStatusNew {
				t.Errorf("NewSecurityEvent() status = %v, want %v", event.Status, EventStatusNew)
			}
			if event.Version != 1 {
				t.Errorf("NewSecurityEvent() version = %v, want %v", event.Version, 1)
			}
			if event.Confidence != 50 {
				t.Errorf("NewSecurityEvent() confidence = %v, want %v", event.Confidence, 50)
			}

			// Validate threat level assignment
			expectedThreatLevel := determineThreatLevel(tt.severity)
			if event.ThreatLevel != expectedThreatLevel {
				t.Errorf("NewSecurityEvent() threatLevel = %v, want %v", event.ThreatLevel, expectedThreatLevel)
			}

			// Validate risk score calculation
			expectedRiskScore := calculateRiskScore(tt.eventType, tt.severity)
			if event.RiskScore != expectedRiskScore {
				t.Errorf("NewSecurityEvent() riskScore = %v, want %v", event.RiskScore, expectedRiskScore)
			}

			// Validate priority assignment
			expectedPriority := determinePriority(tt.severity)
			if event.Priority != expectedPriority {
				t.Errorf("NewSecurityEvent() priority = %v, want %v", event.Priority, expectedPriority)
			}

			// Validate initialization of collections
			if event.Tags == nil {
				t.Errorf("NewSecurityEvent() tags not initialized")
			}
			if event.Labels == nil {
				t.Errorf("NewSecurityEvent() labels not initialized")
			}
			if event.Context.CustomData == nil {
				t.Errorf("NewSecurityEvent() context.customData not initialized")
			}
		})
	}
}

func TestSecurityEvent_SetTarget(t *testing.T) {
	source := EventSource{
		Type:       "service",
		Identifier: testSourceIdentifier,
	}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	tests := []struct {
		name         string
		target       EventTarget
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_target",
			target: EventTarget{
				Type:       "resource",
				Identifier: testTargetIdentifier,
				Name:       "Test Resource",
				Path:       "/api/v1/test",
			},
			wantErr: false,
		},
		{
			name: "invalid_target_empty_type",
			target: EventTarget{
				Identifier: testTargetIdentifier,
				Name:       "Test Resource",
			},
			wantErr:      true,
			errorPattern: "target type is required",
		},
		{
			name: "invalid_target_empty_identifier",
			target: EventTarget{
				Type: "resource",
				Name: "Test Resource",
			},
			wantErr:      true,
			errorPattern: "target identifier is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialUpdatedAt := event.UpdatedAt
			initialVersion := event.Version
			time.Sleep(1 * time.Millisecond)

			err := event.SetTarget(tt.target)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetTarget() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetTarget() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetTarget() unexpected error = %v", err)
				return
			}

			// Verify target was set
			if event.Target.Type != tt.target.Type {
				t.Errorf("SetTarget() target type = %v, want %v", event.Target.Type, tt.target.Type)
			}
			if event.Target.Identifier != tt.target.Identifier {
				t.Errorf("SetTarget() target identifier = %v, want %v", event.Target.Identifier, tt.target.Identifier)
			}

			// Verify UpdatedAt was updated
			if !event.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("SetTarget() UpdatedAt was not updated")
			}

			// Verify audit trail was updated
			if event.Version != initialVersion+1 {
				t.Errorf("SetTarget() version = %v, want %v", event.Version, initialVersion+1)
			}

			// Verify audit entry was added
			if len(event.AuditTrail) == 0 {
				t.Errorf("SetTarget() audit trail not updated")
			} else {
				lastEntry := event.AuditTrail[len(event.AuditTrail)-1]
				if lastEntry.Action != "target_set" {
					t.Errorf("SetTarget() audit action = %v, want 'target_set'", lastEntry.Action)
				}
			}
		})
	}
}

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
	initialVersion := event.Version
	time.Sleep(1 * time.Millisecond)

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
	if event.Version != initialVersion+1 {
		t.Errorf("SetContext() version = %v, want %v", event.Version, initialVersion+1)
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

	initialThreatLevel := event.ThreatLevel
	initialVersion := event.Version

	event.SetThreatIndicators(indicators)

	// Verify indicators were set
	if len(event.Indicators.IOCs) != len(indicators.IOCs) {
		t.Errorf("SetThreatIndicators() IOCs count = %v, want %v", len(event.Indicators.IOCs), len(indicators.IOCs))
	}
	if len(event.Indicators.CVEs) != len(indicators.CVEs) {
		t.Errorf("SetThreatIndicators() CVEs count = %v, want %v", len(event.Indicators.CVEs), len(indicators.CVEs))
	}
	if len(event.Indicators.ThreatActors) != len(indicators.ThreatActors) {
		t.Errorf("SetThreatIndicators() ThreatActors count = %v, want %v", len(event.Indicators.ThreatActors), len(indicators.ThreatActors))
	}

	// Verify threat level was adjusted
	if event.ThreatLevel <= initialThreatLevel {
		// With threat actors, should be at least high
		if event.ThreatLevel < ThreatLevelHigh {
			t.Errorf("SetThreatIndicators() threatLevel = %v, want at least %v", event.ThreatLevel, ThreatLevelHigh)
		}
	}

	// Verify version was incremented
	if event.Version != initialVersion+1 {
		t.Errorf("SetThreatIndicators() version = %v, want %v", event.Version, initialVersion+1)
	}
}

func TestSecurityEvent_Acknowledge(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	tests := []struct {
		name         string
		setupEvent   func() *SecurityEvent
		userID       string
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_acknowledgment",
			setupEvent: func() *SecurityEvent {
				return event
			},
			userID:  testEventUserID,
			wantErr: false,
		},
		{
			name: "acknowledge_resolved_event",
			setupEvent: func() *SecurityEvent {
				e := event
				e.Status = EventStatusResolved
				return e
			},
			userID:       testEventUserID,
			wantErr:      true,
			errorPattern: "cannot acknowledge resolved or closed event",
		},
		{
			name: "acknowledge_closed_event",
			setupEvent: func() *SecurityEvent {
				e := event
				e.Status = EventStatusClosed
				return e
			},
			userID:       testEventUserID,
			wantErr:      true,
			errorPattern: "cannot acknowledge resolved or closed event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testEvent := tt.setupEvent()
			initialStatus := testEvent.Status
			initialVersion := testEvent.Version

			err := testEvent.Acknowledge(tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Acknowledge() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Acknowledge() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if testEvent.Status != initialStatus {
					t.Errorf("Acknowledge() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Acknowledge() unexpected error = %v", err)
				return
			}

			// Verify acknowledgment
			if testEvent.Status != EventStatusAcknowledged {
				t.Errorf("Acknowledge() status = %v, want %v", testEvent.Status, EventStatusAcknowledged)
			}
			if testEvent.AcknowledgedBy != tt.userID {
				t.Errorf("Acknowledge() acknowledgedBy = %v, want %v", testEvent.AcknowledgedBy, tt.userID)
			}
			if testEvent.AcknowledgedAt.IsZero() {
				t.Errorf("Acknowledge() acknowledgedAt was not set")
			}
			if testEvent.Version != initialVersion+1 {
				t.Errorf("Acknowledge() version = %v, want %v", testEvent.Version, initialVersion+1)
			}
		})
	}
}

func TestSecurityEvent_Assign(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	tests := []struct {
		name         string
		setupEvent   func() *SecurityEvent
		userID       string
		assignedBy   string
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_assignment",
			setupEvent: func() *SecurityEvent {
				return event
			},
			userID:     testEventUserID,
			assignedBy: "admin-user",
			wantErr:    false,
		},
		{
			name: "assign_resolved_event",
			setupEvent: func() *SecurityEvent {
				e := event
				e.Status = EventStatusResolved
				return e
			},
			userID:       testEventUserID,
			assignedBy:   "admin-user",
			wantErr:      true,
			errorPattern: "cannot assign resolved or closed event",
		},
		{
			name: "assign_closed_event",
			setupEvent: func() *SecurityEvent {
				e := event
				e.Status = EventStatusClosed
				return e
			},
			userID:       testEventUserID,
			assignedBy:   "admin-user",
			wantErr:      true,
			errorPattern: "cannot assign resolved or closed event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testEvent := tt.setupEvent()
			initialStatus := testEvent.Status
			initialVersion := testEvent.Version

			err := testEvent.Assign(tt.userID, tt.assignedBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Assign() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Assign() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if testEvent.Status != initialStatus {
					t.Errorf("Assign() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Assign() unexpected error = %v", err)
				return
			}

			// Verify assignment
			if testEvent.Status != EventStatusInProgress {
				t.Errorf("Assign() status = %v, want %v", testEvent.Status, EventStatusInProgress)
			}
			if testEvent.AssignedTo != tt.userID {
				t.Errorf("Assign() assignedTo = %v, want %v", testEvent.AssignedTo, tt.userID)
			}
			if testEvent.Version != initialVersion+1 {
				t.Errorf("Assign() version = %v, want %v", testEvent.Version, initialVersion+1)
			}
		})
	}
}

func TestSecurityEvent_Resolve(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	tests := []struct {
		name         string
		setupEvent   func() *SecurityEvent
		userID       string
		resolution   string
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_resolution",
			setupEvent: func() *SecurityEvent {
				return event
			},
			userID:     testEventUserID,
			resolution: "Issue was a false positive, access was legitimate",
			wantErr:    false,
		},
		{
			name: "resolve_with_empty_resolution",
			setupEvent: func() *SecurityEvent {
				return event
			},
			userID:     testEventUserID,
			resolution: "",
			wantErr:    false,
		},
		{
			name: "resolve_closed_event",
			setupEvent: func() *SecurityEvent {
				e := event
				e.Status = EventStatusClosed
				return e
			},
			userID:       testEventUserID,
			resolution:   "Resolution text",
			wantErr:      true,
			errorPattern: "cannot resolve closed event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testEvent := tt.setupEvent()
			initialStatus := testEvent.Status
			initialVersion := testEvent.Version

			err := testEvent.Resolve(tt.userID, tt.resolution)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Resolve() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Resolve() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if testEvent.Status != initialStatus {
					t.Errorf("Resolve() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Resolve() unexpected error = %v", err)
				return
			}

			// Verify resolution
			if testEvent.Status != EventStatusResolved {
				t.Errorf("Resolve() status = %v, want %v", testEvent.Status, EventStatusResolved)
			}
			if testEvent.ResolvedBy != tt.userID {
				t.Errorf("Resolve() resolvedBy = %v, want %v", testEvent.ResolvedBy, tt.userID)
			}
			if testEvent.ResolvedAt.IsZero() {
				t.Errorf("Resolve() resolvedAt was not set")
			}
			if testEvent.Version < initialVersion+1 {
				t.Errorf("Resolve() version = %v, want at least %v", testEvent.Version, initialVersion+1)
			}

			// Verify audit trail for resolution
			found := false
			for _, entry := range testEvent.AuditTrail {
				if entry.Action == "event_resolved" {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Resolve() audit trail missing 'event_resolved' entry")
			}

			// Verify resolution text in audit trail if provided
			if tt.resolution != "" {
				found = false
				for _, entry := range testEvent.AuditTrail {
					if strings.Contains(entry.Action, "resolution:") {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Resolve() audit trail missing resolution text")
				}
			}
		})
	}
}

func TestSecurityEvent_Close(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	initialVersion := event.Version
	userID := testEventUserID

	err := event.Close(userID)
	if err != nil {
		t.Errorf("Close() unexpected error = %v", err)
		return
	}

	// Verify closure
	if event.Status != EventStatusClosed {
		t.Errorf("Close() status = %v, want %v", event.Status, EventStatusClosed)
	}
	if event.Version != initialVersion+1 {
		t.Errorf("Close() version = %v, want %v", event.Version, initialVersion+1)
	}

	// Verify audit trail
	found := false
	for _, entry := range event.AuditTrail {
		if entry.Action == "event_closed" && entry.UserID == userID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Close() audit trail missing 'event_closed' entry")
	}
}

func TestSecurityEvent_MarkFalsePositive(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	initialVersion := event.Version
	userID := testEventUserID
	reason := "Legitimate administrative access during maintenance window"

	err := event.MarkFalsePositive(userID, reason)
	if err != nil {
		t.Errorf("MarkFalsePositive() unexpected error = %v", err)
		return
	}

	// Verify false positive marking
	if event.Status != EventStatusFalsePositive {
		t.Errorf("MarkFalsePositive() status = %v, want %v", event.Status, EventStatusFalsePositive)
	}
	if event.Version < initialVersion+1 {
		t.Errorf("MarkFalsePositive() version = %v, want at least %v", event.Version, initialVersion+1)
	}

	// Verify audit trail
	foundMarking := false
	foundReason := false
	for _, entry := range event.AuditTrail {
		if entry.Action == "marked_false_positive" && entry.UserID == userID {
			foundMarking = true
		}
		if strings.Contains(entry.Action, "false_positive_reason:") && strings.Contains(entry.Action, reason) {
			foundReason = true
		}
	}
	if !foundMarking {
		t.Errorf("MarkFalsePositive() audit trail missing 'marked_false_positive' entry")
	}
	if !foundReason {
		t.Errorf("MarkFalsePositive() audit trail missing reason entry")
	}
}

func TestSecurityEvent_ActionManagement(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical, testEventTitle, testEventDescription, source)

	// Test AddResponseAction
	responseAction := "Blocked suspicious IP address"
	initialVersion := event.Version

	event.AddResponseAction(responseAction)

	if len(event.ResponseActions) != 1 {
		t.Errorf("AddResponseAction() count = %v, want 1", len(event.ResponseActions))
	}
	if event.ResponseActions[0] != responseAction {
		t.Errorf("AddResponseAction() action = %v, want %v", event.ResponseActions[0], responseAction)
	}
	if event.Version != initialVersion+1 {
		t.Errorf("AddResponseAction() version = %v, want %v", event.Version, initialVersion+1)
	}

	// Test AddRemediationStep
	remediationStep := "Updated firewall rules to prevent future attacks"
	initialVersion = event.Version

	event.AddRemediationStep(remediationStep)

	if len(event.RemediationSteps) != 1 {
		t.Errorf("AddRemediationStep() count = %v, want 1", len(event.RemediationSteps))
	}
	if event.RemediationSteps[0] != remediationStep {
		t.Errorf("AddRemediationStep() step = %v, want %v", event.RemediationSteps[0], remediationStep)
	}
	if event.Version != initialVersion+1 {
		t.Errorf("AddRemediationStep() version = %v, want %v", event.Version, initialVersion+1)
	}
}

func TestSecurityEvent_TagsAndLabels(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Test AddTag
	tag1 := "security-incident"
	tag2 := "network-access"

	event.AddTag(tag1)
	if len(event.Tags) != 1 || event.Tags[0] != tag1 {
		t.Errorf("AddTag() failed to add tag: got %v", event.Tags)
	}

	event.AddTag(tag2)
	if len(event.Tags) != 2 {
		t.Errorf("AddTag() failed to add second tag: got %v", event.Tags)
	}

	// Test adding duplicate tag
	event.AddTag(tag1)
	if len(event.Tags) != 2 {
		t.Errorf("AddTag() added duplicate tag: got %v", event.Tags)
	}

	// Test SetLabel
	key := "incident_category"
	value := "authentication_failure"

	event.SetLabel(key, value)
	if event.Labels[key] != value {
		t.Errorf("SetLabel() failed: got %v, want %v", event.Labels[key], value)
	}

	// Test overwriting label
	newValue := "access_violation"
	event.SetLabel(key, newValue)
	if event.Labels[key] != newValue {
		t.Errorf("SetLabel() failed to overwrite: got %v, want %v", event.Labels[key], newValue)
	}
}

func TestSecurityEvent_CorrelationAndGrouping(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityHigh, testEventTitle, testEventDescription, source)

	// Test CorrelateWith
	otherEventID := "related-event-456"

	event.CorrelateWith(otherEventID)

	if event.CorrelationID == "" {
		t.Errorf("CorrelateWith() correlationID was not set")
	}

	// Verify audit trail
	found := false
	for _, entry := range event.AuditTrail {
		if strings.Contains(entry.Action, "correlated_with_event:") && strings.Contains(entry.Action, otherEventID) {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("CorrelateWith() audit trail missing correlation entry")
	}

	// Test AddChildEvent
	childEventID := "child-event-789"
	initialVersion := event.Version

	event.AddChildEvent(childEventID)

	if len(event.ChildEvents) != 1 {
		t.Errorf("AddChildEvent() count = %v, want 1", len(event.ChildEvents))
	}
	if event.ChildEvents[0] != childEventID {
		t.Errorf("AddChildEvent() childEvent = %v, want %v", event.ChildEvents[0], childEventID)
	}
	if event.Version != initialVersion+1 {
		t.Errorf("AddChildEvent() version = %v, want %v", event.Version, initialVersion+1)
	}
}

func TestSecurityEvent_ExternalReferences(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeCompliance, SeverityMedium, testEventTitle, testEventDescription, source)

	system := "SIEM"
	id := "incident-12345"
	url := "https://siem.company.com/incidents/12345"
	refType := "incident"

	event.AddExternalReference(system, id, url, refType)

	if len(event.ExternalReferences) != 1 {
		t.Errorf("AddExternalReference() count = %v, want 1", len(event.ExternalReferences))
	}

	ref := event.ExternalReferences[0]
	if ref.System != system {
		t.Errorf("AddExternalReference() system = %v, want %v", ref.System, system)
	}
	if ref.ID != id {
		t.Errorf("AddExternalReference() id = %v, want %v", ref.ID, id)
	}
	if ref.URL != url {
		t.Errorf("AddExternalReference() url = %v, want %v", ref.URL, url)
	}
	if ref.Type != refType {
		t.Errorf("AddExternalReference() type = %v, want %v", ref.Type, refType)
	}
	if ref.CreatedAt.IsZero() {
		t.Errorf("AddExternalReference() createdAt was not set")
	}
}

func TestSecurityEvent_NotificationLogging(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical, testEventTitle, testEventDescription, source)

	channel := "email"
	recipient := "admin@company.com"
	status := "sent"

	event.LogNotification(channel, recipient, status)

	if len(event.NotificationsSent) != 1 {
		t.Errorf("LogNotification() count = %v, want 1", len(event.NotificationsSent))
	}

	notification := event.NotificationsSent[0]
	if notification.Channel != channel {
		t.Errorf("LogNotification() channel = %v, want %v", notification.Channel, channel)
	}
	if notification.Recipient != recipient {
		t.Errorf("LogNotification() recipient = %v, want %v", notification.Recipient, recipient)
	}
	if notification.Status != status {
		t.Errorf("LogNotification() status = %v, want %v", notification.Status, status)
	}
	if notification.SentAt.IsZero() {
		t.Errorf("LogNotification() sentAt was not set")
	}
}

func TestSecurityEvent_IsHighPriority(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	// Test critical event (should be high priority)
	criticalEvent, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical, testEventTitle, testEventDescription, source)
	if !criticalEvent.IsHighPriority() {
		t.Errorf("IsHighPriority() expected true for critical event")
	}

	// Test high event (should be high priority)
	highEvent, _ := NewSecurityEvent(EventTypeAuthentication, SeverityHigh, testEventTitle, testEventDescription, source)
	if !highEvent.IsHighPriority() {
		t.Errorf("IsHighPriority() expected true for high severity event")
	}

	// Test medium event (should not be high priority)
	mediumEvent, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)
	if mediumEvent.IsHighPriority() {
		t.Errorf("IsHighPriority() expected false for medium severity event")
	}

	// Test low event (should not be high priority)
	lowEvent, _ := NewSecurityEvent(EventTypeCompliance, SeverityLow, testEventTitle, testEventDescription, source)
	if lowEvent.IsHighPriority() {
		t.Errorf("IsHighPriority() expected false for low severity event")
	}
}

func TestSecurityEvent_IsActive(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Test new event (should be active)
	if !event.IsActive() {
		t.Errorf("IsActive() expected true for new event")
	}

	// Test acknowledged event (should be active)
	event.Acknowledge(testEventUserID)
	if !event.IsActive() {
		t.Errorf("IsActive() expected true for acknowledged event")
	}

	// Test in progress event (should be active)
	event.Assign(testEventUserID, "admin")
	if !event.IsActive() {
		t.Errorf("IsActive() expected true for in progress event")
	}

	// Test resolved event (should not be active)
	event.Resolve(testEventUserID, "Resolved")
	if event.IsActive() {
		t.Errorf("IsActive() expected false for resolved event")
	}

	// Test closed event (should not be active)
	source2 := EventSource{Type: "service", Identifier: "source2"}
	event2, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source2)
	event2.Close(testEventUserID)
	if event2.IsActive() {
		t.Errorf("IsActive() expected false for closed event")
	}

	// Test false positive event (should not be active)
	source3 := EventSource{Type: "service", Identifier: "source3"}
	event3, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source3)
	event3.MarkFalsePositive(testEventUserID, "Not a real issue")
	if event3.IsActive() {
		t.Errorf("IsActive() expected false for false positive event")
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
				event.RiskScore = 150 // Too high
				return event
			},
			wantErr:      true,
			errorPattern: "risk score must be between 0 and 100",
		},
		{
			name: "invalid_confidence_too_low",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Confidence = -10 // Too low
				return event
			},
			wantErr:      true,
			errorPattern: "confidence must be between 0 and 100",
		},
		{
			name: "invalid_priority_too_high",
			setupEvent: func() *SecurityEvent {
				event, _ := NewSecurityEvent(EventTypeAuthentication, SeverityMedium, testEventTitle, testEventDescription, source)
				event.Priority = 10 // Too high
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

// Test all event types
func TestEventTypes(t *testing.T) {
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
				t.Errorf("NewSecurityEvent() with type %v failed: %v", eventType, err)
				return
			}

			if event.Type != eventType {
				t.Errorf("NewSecurityEvent() type = %v, want %v", event.Type, eventType)
			}
		})
	}
}

// Test all severity levels
func TestSeverityLevels(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	severityLevels := []Severity{
		SeverityCritical,
		SeverityHigh,
		SeverityMedium,
		SeverityLow,
		SeverityInfo,
	}

	for _, severity := range severityLevels {
		t.Run(string(severity), func(t *testing.T) {
			event, err := NewSecurityEvent(EventTypeAccess, severity, testEventTitle, testEventDescription, source)
			if err != nil {
				t.Errorf("NewSecurityEvent() with severity %v failed: %v", severity, err)
				return
			}

			if event.Severity != severity {
				t.Errorf("NewSecurityEvent() severity = %v, want %v", event.Severity, severity)
			}

			// Verify threat level mapping
			expectedThreatLevel := determineThreatLevel(severity)
			if event.ThreatLevel != expectedThreatLevel {
				t.Errorf("NewSecurityEvent() threatLevel = %v, want %v", event.ThreatLevel, expectedThreatLevel)
			}

			// Verify priority mapping
			expectedPriority := determinePriority(severity)
			if event.Priority != expectedPriority {
				t.Errorf("NewSecurityEvent() priority = %v, want %v", event.Priority, expectedPriority)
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

			if event.ThreatLevel < tt.expectedMinThreat {
				t.Errorf("SetThreatIndicators() threatLevel = %v, want at least %v", event.ThreatLevel, tt.expectedMinThreat)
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

			if event.RiskScore < tt.expectedMinimum {
				t.Errorf("RiskScore = %v, want at least %v", event.RiskScore, tt.expectedMinimum)
			}
			if event.RiskScore > tt.expectedMaximum {
				t.Errorf("RiskScore = %v, want at most %v", event.RiskScore, tt.expectedMaximum)
			}
		})
	}
}

// Benchmark tests for performance validation
func BenchmarkNewSecurityEvent(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)
	}
}

func BenchmarkSecurityEvent_ToJSON(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	// Add some complexity
	event.AddTag("benchmark-tag")
	event.SetLabel("benchmark", "true")
	event.AddResponseAction("Test action")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event.ToJSON()
	}
}

func BenchmarkSecurityEvent_Validate(b *testing.B) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeAccess, SeverityMedium, testEventTitle, testEventDescription, source)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event.Validate()
	}
}

// Test edge cases and complex scenarios
func TestSecurityEvent_ComplexScenarios(t *testing.T) {
	source := EventSource{
		Type:       "network",
		Identifier: "fw-001",
		Name:       "Main Firewall",
		IPAddress:  net.IPv4(127, 0, 0, 1).String(),
		Location:   "datacenter-1",
	}

	// Create a complex security event with all features
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical,
		"Advanced Persistent Threat Detected",
		"Sophisticated attack campaign detected with multiple indicators of compromise including known threat actor TTPs and malware signatures",
		source)

	// Set complex target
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
	event.SetTarget(target)

	// Set rich context
	context := EventContext{
		SessionID:     "sess_abc123def456",
		RequestID:     "req_789ghi012jkl",
		UserID:        "compromised_user_001",
		DeviceID:      "device_malicious_001",
		Application:   "web-portal",
		Environment:   "production",
		GeolocationIP: net.IPv4(127, 0, 0, 100).String(),
		CustomData: map[string]interface{}{
			"attack_vector":    "sql_injection",
			"payload_size":     1024,
			"detection_method": "behavioral_analysis",
			"confidence_score": 0.95,
		},
	}
	event.SetContext(context)

	// Set comprehensive threat indicators
	indicators := ThreatIndicators{
		IOCs:         []string{"malicious.example.com", net.IPv4(127, 0, 0, 199).String(), "bad-file.exe"},
		TTPs:         []string{"T1190", "T1055", "T1059", "T1083"},
		CVEs:         []string{"CVE-2021-44228", "CVE-2021-45046", "CVE-2022-22965"},
		MITRE_ATT_CK: []string{"T1566.001", "T1105", "T1027", "T1036"},
		ThreatActors: []string{"APT29", "Lazarus", "FIN7"},
		Signatures: map[string]string{
			"yara_rule":   "APT_Malware_Generic",
			"snort_rule":  "sid:1000001",
			"sigma_rule":  "proc_creation_susp_powershell",
			"custom_rule": "behavioral_anomaly_detected",
		},
	}
	event.SetThreatIndicators(indicators)

	// Process the event through its lifecycle
	event.Acknowledge("soc_analyst_001")
	event.Assign("incident_responder_001", "soc_manager_001")

	// Add multiple response actions
	responseActions := []string{
		"Isolated affected systems from network",
		"Blocked malicious IP addresses at firewall",
		"Disabled compromised user accounts",
		"Initiated forensic data collection",
		"Notified CISO and executive team",
		"Engaged external incident response team",
	}
	for _, action := range responseActions {
		event.AddResponseAction(action)
	}

	// Add remediation steps
	remediationSteps := []string{
		"Applied security patches for identified CVEs",
		"Updated firewall rules to prevent similar attacks",
		"Enhanced monitoring for IOCs and TTPs",
		"Conducted threat hunt across environment",
		"Updated incident response procedures",
		"Scheduled security awareness training",
	}
	for _, step := range remediationSteps {
		event.AddRemediationStep(step)
	}

	// Add tags and labels
	tags := []string{
		"apt-campaign",
		"critical-infrastructure",
		"data-exfiltration",
		"lateral-movement",
		"persistence-established",
		"regulatory-notification-required",
	}
	for _, tag := range tags {
		event.AddTag(tag)
	}

	labels := map[string]string{
		"attack_campaign":     "operation_ghost_writer",
		"affected_systems":    "15",
		"data_classification": "confidential",
		"regulatory_impact":   "gdpr_breach",
		"business_impact":     "high",
		"estimated_cost":      "500000",
	}
	for key, value := range labels {
		event.SetLabel(key, value)
	}

	// Add correlation and child events
	event.CorrelateWith("related-event-001")
	event.CorrelateWith("related-event-002")
	event.AddChildEvent("child-event-001")
	event.AddChildEvent("child-event-002")
	event.AddChildEvent("child-event-003")

	// Add external references
	references := []struct {
		system, id, url, refType string
	}{
		{"SIEM", "incident-12345", "https://siem.company.com/incidents/12345", "incident"},
		{"Ticketing", "TICKET-67890", "https://tickets.company.com/67890", "ticket"},
		{"ThreatIntel", "IOC-54321", "https://threatelintel.company.com/iocs/54321", "ioc"},
		{"MITRE", "T1190", "https://attack.mitre.org/techniques/T1190/", "technique"},
	}
	for _, ref := range references {
		event.AddExternalReference(ref.system, ref.id, ref.url, ref.refType)
	}

	// Log notifications
	notifications := []struct {
		channel, recipient, status string
	}{
		{"email", "soc@company.com", "sent"},
		{"email", "ciso@company.com", "sent"},
		{"sms", "+1234567890", "sent"},
		{"webhook", "https://alerts.company.com/webhook", "delivered"},
		{"slack", "#security-alerts", "sent"},
	}
	for _, notif := range notifications {
		event.LogNotification(notif.channel, notif.recipient, notif.status)
	}

	// Finally resolve the event
	resolution := "Advanced persistent threat successfully contained and eradicated. All affected systems cleaned and patched. Enhanced monitoring implemented to detect similar threats. Post-incident review completed with lessons learned documented."
	event.Resolve("incident_commander_001", resolution)

	// Comprehensive validation
	err := event.Validate()
	if err != nil {
		t.Errorf("Complex event validation failed: %v", err)
		return
	}

	// Verify all components were set correctly
	if event.ThreatLevel < ThreatLevelHigh {
		t.Errorf("Complex event should have high threat level, got %v", event.ThreatLevel)
	}

	if len(event.ResponseActions) != len(responseActions) {
		t.Errorf("Response actions count = %v, want %v", len(event.ResponseActions), len(responseActions))
	}

	if len(event.RemediationSteps) != len(remediationSteps) {
		t.Errorf("Remediation steps count = %v, want %v", len(event.RemediationSteps), len(remediationSteps))
	}

	if len(event.Tags) != len(tags) {
		t.Errorf("Tags count = %v, want %v", len(event.Tags), len(tags))
	}

	if len(event.Labels) != len(labels) {
		t.Errorf("Labels count = %v, want %v", len(event.Labels), len(labels))
	}

	if len(event.ExternalReferences) != len(references) {
		t.Errorf("External references count = %v, want %v", len(event.ExternalReferences), len(references))
	}

	if len(event.NotificationsSent) != len(notifications) {
		t.Errorf("Notifications count = %v, want %v", len(event.NotificationsSent), len(notifications))
	}

	if event.Status != EventStatusResolved {
		t.Errorf("Event should be resolved, got %v", event.Status)
	}

	if len(event.AuditTrail) < 10 { // Should have many audit entries
		t.Errorf("Audit trail too short: %v entries", len(event.AuditTrail))
	}

	// Test JSON serialization of complex event
	jsonStr, err := event.ToJSON()
	if err != nil {
		t.Errorf("Complex event JSON serialization failed: %v", err)
		return
	}

	if len(jsonStr) < 1000 { // Should be a large JSON document
		t.Errorf("Complex event JSON too small: %v characters", len(jsonStr))
	}

	// Test JSON deserialization
	var unmarshalled SecurityEvent
	err = json.Unmarshal([]byte(jsonStr), &unmarshalled)
	if err != nil {
		t.Errorf("Complex event JSON deserialization failed: %v", err)
		return
	}

	// Verify key fields after round-trip
	if unmarshalled.ID != event.ID {
		t.Errorf("JSON round-trip ID mismatch")
	}
	if unmarshalled.Type != event.Type {
		t.Errorf("JSON round-trip Type mismatch")
	}
	if len(unmarshalled.Indicators.ThreatActors) != len(event.Indicators.ThreatActors) {
		t.Errorf("JSON round-trip ThreatActors mismatch")
	}
}
