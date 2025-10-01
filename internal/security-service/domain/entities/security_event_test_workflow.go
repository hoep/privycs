package entities

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
)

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
