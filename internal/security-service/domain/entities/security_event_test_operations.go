package entities

import (
	"strings"
	"testing"
)

func TestSecurityEvent_ActionManagement(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical, testEventTitle, testEventDescription, source)

	// Test AddResponseAction
	responseAction := "Blocked suspicious IP address"
	initialVersion := event.Metadata.Version

	event.AddResponseAction(responseAction)

	if len(event.Response.Actions) != 1 {
		t.Errorf("AddResponseAction() count = %v, want 1", len(event.Response.Actions))
	}
	if event.Response.Actions[0] != responseAction {
		t.Errorf("AddResponseAction() action = %v, want %v", event.Response.Actions[0], responseAction)
	}
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("AddResponseAction() version = %v, want %v", event.Metadata.Version, initialVersion+1)
	}

	// Test AddRemediationStep
	remediationStep := "Updated firewall rules to prevent future attacks"
	initialVersion = event.Metadata.Version

	event.AddRemediationStep(remediationStep)

	if len(event.Response.RemediationSteps) != 1 {
		t.Errorf("AddRemediationStep() count = %v, want 1", len(event.Response.RemediationSteps))
	}
	if event.Response.RemediationSteps[0] != remediationStep {
		t.Errorf("AddRemediationStep() step = %v, want %v", event.Response.RemediationSteps[0], remediationStep)
	}
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("AddRemediationStep() version = %v, want %v", event.Metadata.Version, initialVersion+1)
	}
}

func TestSecurityEvent_CorrelationAndGrouping(t *testing.T) {
	source := EventSource{Type: "service", Identifier: testSourceIdentifier}
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityHigh, testEventTitle, testEventDescription, source)

	// Test CorrelateWith
	otherEventID := "related-event-456"

	event.CorrelateWith(otherEventID)

	if event.Correlation.CorrelationID == "" {
		t.Errorf("CorrelateWith() correlationID was not set")
	}

	// Verify audit trail
	found := false
	for _, entry := range event.Compliance.AuditTrail {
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
	initialVersion := event.Metadata.Version

	event.AddChildEvent(childEventID)

	if len(event.Correlation.ChildEvents) != 1 {
		t.Errorf("AddChildEvent() count = %v, want 1", len(event.Correlation.ChildEvents))
	}
	if event.Correlation.ChildEvents[0] != childEventID {
		t.Errorf("AddChildEvent() childEvent = %v, want %v", event.Correlation.ChildEvents[0], childEventID)
	}
	if event.Metadata.Version != initialVersion+1 {
		t.Errorf("AddChildEvent() version = %v, want %v", event.Metadata.Version, initialVersion+1)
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

	if len(event.Integration.ExternalReferences) != 1 {
		t.Errorf("AddExternalReference() count = %v, want 1", len(event.Integration.ExternalReferences))
	}

	ref := event.Integration.ExternalReferences[0]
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

	if len(event.Integration.NotificationsSent) != 1 {
		t.Errorf("LogNotification() count = %v, want 1", len(event.Integration.NotificationsSent))
	}

	notification := event.Integration.NotificationsSent[0]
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
