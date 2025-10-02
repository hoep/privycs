package entities

import (
	"encoding/json"
	"fmt"
	"time"
)

// SetTarget sets the target of the security event
func (se *SecurityEvent) SetTarget(target EventTarget) error {
	if err := validateEventTarget(&target); err != nil {
		return fmt.Errorf("invalid target: %w", err)
	}

	se.Target = target
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("target_set", "system")
	return nil
}

// SetContext sets the context for the security event
func (se *SecurityEvent) SetContext(context EventContext) {
	if context.CustomData == nil {
		context.CustomData = make(map[string]interface{})
	}
	se.Context = context
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("context_updated", "system")
}

// SetThreatIndicators sets threat intelligence data
func (se *SecurityEvent) SetThreatIndicators(indicators ThreatIndicators) {
	se.Indicators = indicators
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("threat_indicators_updated", "system")

	// Automatically adjust threat level based on indicators
	se.adjustThreatLevel()
}

// AddResponseAction adds a response action
func (se *SecurityEvent) AddResponseAction(action string) {
	se.ResponseActions = append(se.ResponseActions, action)
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry(fmt.Sprintf("response_action_added: %s", action), "system")
}

// AddRemediationStep adds a remediation step
func (se *SecurityEvent) AddRemediationStep(step string) {
	se.RemediationSteps = append(se.RemediationSteps, step)
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry(fmt.Sprintf("remediation_step_added: %s", step), "system")
}

// AddTag adds a tag to the event
func (se *SecurityEvent) AddTag(tag string) {
	for _, existingTag := range se.Tags {
		if existingTag == tag {
			return // Tag already exists
		}
	}
	se.Tags = append(se.Tags, tag)
	se.UpdatedAt = time.Now().UTC()
}

// SetLabel sets a label on the event
func (se *SecurityEvent) SetLabel(key, value string) {
	se.Labels[key] = value
	se.UpdatedAt = time.Now().UTC()
}

// CorrelateWith correlates this event with another event
func (se *SecurityEvent) CorrelateWith(otherEventID string) {
	if se.CorrelationID == "" {
		se.CorrelationID = generateCorrelationID()
	}
	se.addAuditEntry(fmt.Sprintf("correlated_with_event: %s", otherEventID), "system")
	se.UpdatedAt = time.Now().UTC()
}

// AddChildEvent adds a child event
func (se *SecurityEvent) AddChildEvent(childEventID string) {
	se.ChildEvents = append(se.ChildEvents, childEventID)
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry(fmt.Sprintf("child_event_added: %s", childEventID), "system")
}

// AddExternalReference adds an external reference
func (se *SecurityEvent) AddExternalReference(system, id, url, refType string) {
	ref := ExternalReference{
		System:    system,
		ID:        id,
		URL:       url,
		Type:      refType,
		CreatedAt: time.Now().UTC(),
	}
	se.ExternalReferences = append(se.ExternalReferences, ref)
	se.UpdatedAt = time.Now().UTC()
}

// LogNotification logs a sent notification
func (se *SecurityEvent) LogNotification(channel, recipient, status string) {
	notification := NotificationLog{
		Channel:   channel,
		Recipient: recipient,
		Status:    status,
		SentAt:    time.Now().UTC(),
	}
	se.NotificationsSent = append(se.NotificationsSent, notification)
	se.UpdatedAt = time.Now().UTC()
}

// IsHighPriority returns true if the event is high priority
func (se *SecurityEvent) IsHighPriority() bool {
	return se.Severity == SeverityCritical || se.Severity == SeverityHigh
}

// IsActive returns true if the event is still active (not resolved/closed)
func (se *SecurityEvent) IsActive() bool {
	return se.Status != EventStatusResolved &&
		se.Status != EventStatusClosed &&
		se.Status != EventStatusFalsePositive
}

// ToJSON converts the event to JSON string
func (se *SecurityEvent) ToJSON() (string, error) {
	data, err := json.Marshal(se)
	if err != nil {
		return "", fmt.Errorf("failed to marshal event to JSON: %w", err)
	}
	return string(data), nil
}

// Validate validates the security event
func (se *SecurityEvent) Validate() error {
	if se.ID == "" {
		return fmt.Errorf("event ID is required")
	}

	if se.Type == "" {
		return fmt.Errorf("event type is required")
	}

	if se.Severity == "" {
		return fmt.Errorf("severity is required")
	}

	if err := validateEventTitle(se.Title); err != nil {
		return fmt.Errorf("invalid title: %w", err)
	}

	if err := validateEventDescription(se.Description); err != nil {
		return fmt.Errorf("invalid description: %w", err)
	}

	if err := validateEventSource(&se.Source); err != nil {
		return fmt.Errorf("invalid source: %w", err)
	}

	if se.RiskScore < 0 || se.RiskScore > 100 {
		return fmt.Errorf("risk score must be between 0 and 100")
	}

	if se.Confidence < 0 || se.Confidence > 100 {
		return fmt.Errorf("confidence must be between 0 and 100")
	}

	if se.Priority < 1 || se.Priority > 5 {
		return fmt.Errorf("priority must be between 1 and 5")
	}

	return nil
}

// Private helper methods

func (se *SecurityEvent) addAuditEntry(action, userID string) {
	entry := AuditEntry{
		Timestamp: time.Now().UTC(),
		Action:    action,
		UserID:    userID,
	}
	se.AuditTrail = append(se.AuditTrail, entry)
	se.Version++
}

func (se *SecurityEvent) adjustThreatLevel() {
	// Adjust threat level based on indicators
	if len(se.Indicators.CVEs) > 0 || len(se.Indicators.MITRE_ATT_CK) > 0 {
		if se.ThreatLevel < ThreatLevelMedium {
			se.ThreatLevel = ThreatLevelMedium
		}
	}

	if len(se.Indicators.ThreatActors) > 0 || len(se.Indicators.TTPs) > 0 {
		if se.ThreatLevel < ThreatLevelHigh {
			se.ThreatLevel = ThreatLevelHigh
		}
	}
}
