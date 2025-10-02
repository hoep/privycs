package entities

import (
	"fmt"
	"time"
)

// Acknowledge acknowledges the security event
func (se *SecurityEvent) Acknowledge(userID string) error {
	if se.Lifecycle.Status == EventStatusResolved || se.Lifecycle.Status == EventStatusClosed {
		return fmt.Errorf("cannot acknowledge resolved or closed event")
	}

	se.Lifecycle.Status = EventStatusAcknowledged
	se.Lifecycle.AcknowledgedAt = time.Now().UTC()
	se.Lifecycle.AcknowledgedBy = userID
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_acknowledged", userID)
	return nil
}

// Assign assigns the event to a user
func (se *SecurityEvent) Assign(userID, assignedBy string) error {
	if se.Lifecycle.Status == EventStatusResolved || se.Lifecycle.Status == EventStatusClosed {
		return fmt.Errorf("cannot assign resolved or closed event")
	}

	se.Lifecycle.AssignedTo = userID
	se.Lifecycle.Status = EventStatusInProgress
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry(fmt.Sprintf("event_assigned_to_%s", userID), assignedBy)
	return nil
}

// Resolve resolves the security event
func (se *SecurityEvent) Resolve(userID, resolution string) error {
	if se.Lifecycle.Status == EventStatusClosed {
		return fmt.Errorf("cannot resolve closed event")
	}

	se.Lifecycle.Status = EventStatusResolved
	se.Lifecycle.ResolvedAt = time.Now().UTC()
	se.Lifecycle.ResolvedBy = userID
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_resolved", userID)

	if resolution != "" {
		se.addAuditEntry(fmt.Sprintf("resolution: %s", resolution), userID)
	}

	return nil
}

// Close closes the security event
func (se *SecurityEvent) Close(userID string) error {
	se.Lifecycle.Status = EventStatusClosed
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_closed", userID)
	return nil
}

// MarkFalsePositive marks the event as a false positive
func (se *SecurityEvent) MarkFalsePositive(userID, reason string) error {
	se.Lifecycle.Status = EventStatusFalsePositive
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("marked_false_positive", userID)

	if reason != "" {
		se.addAuditEntry(fmt.Sprintf("false_positive_reason: %s", reason), userID)
	}

	return nil
}
