package entities

import (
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
				e.Lifecycle.Status = EventStatusResolved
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
				e.Lifecycle.Status = EventStatusClosed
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
			initialStatus := testEvent.Lifecycle.Status
			initialVersion := testEvent.Metadata.Version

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
				if testEvent.Lifecycle.Status != initialStatus {
					t.Errorf("Acknowledge() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Acknowledge() unexpected error = %v", err)
				return
			}

			// Verify acknowledgment
			if testEvent.Lifecycle.Status != EventStatusAcknowledged {
				t.Errorf("Acknowledge() status = %v, want %v", testEvent.Lifecycle.Status, EventStatusAcknowledged)
			}
			if testEvent.Lifecycle.AcknowledgedBy != tt.userID {
				t.Errorf("Acknowledge() acknowledgedBy = %v, want %v", testEvent.Lifecycle.AcknowledgedBy, tt.userID)
			}
			if testEvent.Lifecycle.AcknowledgedAt.IsZero() {
				t.Errorf("Acknowledge() acknowledgedAt was not set")
			}
			if testEvent.Metadata.Version != initialVersion+1 {
				t.Errorf("Acknowledge() version = %v, want %v", testEvent.Metadata.Version, initialVersion+1)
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
				e.Lifecycle.Status = EventStatusResolved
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
				e.Lifecycle.Status = EventStatusClosed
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
			initialStatus := testEvent.Lifecycle.Status
			initialVersion := testEvent.Metadata.Version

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
				if testEvent.Lifecycle.Status != initialStatus {
					t.Errorf("Assign() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Assign() unexpected error = %v", err)
				return
			}

			// Verify assignment
			if testEvent.Lifecycle.Status != EventStatusInProgress {
				t.Errorf("Assign() status = %v, want %v", testEvent.Lifecycle.Status, EventStatusInProgress)
			}
			if testEvent.Lifecycle.AssignedTo != tt.userID {
				t.Errorf("Assign() assignedTo = %v, want %v", testEvent.Lifecycle.AssignedTo, tt.userID)
			}
			if testEvent.Metadata.Version != initialVersion+1 {
				t.Errorf("Assign() version = %v, want %v", testEvent.Metadata.Version, initialVersion+1)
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
				e.Lifecycle.Status = EventStatusClosed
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
			initialStatus := testEvent.Lifecycle.Status
			initialVersion := testEvent.Metadata.Version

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
				if testEvent.Lifecycle.Status != initialStatus {
					t.Errorf("Resolve() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Resolve() unexpected error = %v", err)
				return
			}

			// Verify resolution
			if testEvent.Lifecycle.Status != EventStatusResolved {
				t.Errorf("Resolve() status = %v, want %v", testEvent.Lifecycle.Status, EventStatusResolved)
			}
			if testEvent.Lifecycle.ResolvedBy != tt.userID {
				t.Errorf("Resolve() resolvedBy = %v, want %v", testEvent.Lifecycle.ResolvedBy, tt.userID)
			}
			if testEvent.Lifecycle.ResolvedAt.IsZero() {
				t.Errorf("Resolve() resolvedAt was not set")
			}
			if testEvent.Metadata.Version < initialVersion+1 {
				t.Errorf("Resolve() version = %v, want at least %v", testEvent.Metadata.Version, initialVersion+1)
			}

			// Verify audit trail for resolution
			found := false
			for _, entry := range testEvent.Compliance.AuditTrail {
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
				for _, entry := range testEvent.Compliance.AuditTrail {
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

	initialVersion := event.Metadata.Version
	userID := testEventUserID

	err := event.Close(userID)
	if err != nil {
		t.Errorf("Close() unexpected error = %v", err)
		return
	}

	// Verify closure
	if event.Lifecycle.Status != EventStatusClosed {
		t.Errorf("Close() status = %v, want %v", event.Lifecycle.Status, EventStatusClosed)
	}
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("Close() version = %v, want %v", event.Metadata.Version, initialVersion+1)
	}

	// Verify audit trail
	found := false
	for _, entry := range event.Compliance.AuditTrail {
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

	initialVersion := event.Metadata.Version
	userID := testEventUserID
	reason := "Legitimate administrative access during maintenance window"

	err := event.MarkFalsePositive(userID, reason)
	if err != nil {
		t.Errorf("MarkFalsePositive() unexpected error = %v", err)
		return
	}

	// Verify false positive marking
	if event.Lifecycle.Status != EventStatusFalsePositive {
		t.Errorf("MarkFalsePositive() status = %v, want %v", event.Lifecycle.Status, EventStatusFalsePositive)
	}
	if event.Metadata.Version < initialVersion+1 {
		t.Errorf("MarkFalsePositive() version = %v, want at least %v", event.Metadata.Version, initialVersion+1)
	}

	// Verify audit trail
	foundMarking := false
	foundReason := false
	for _, entry := range event.Compliance.AuditTrail {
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
