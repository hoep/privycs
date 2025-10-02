package entities

import (
	"fmt"
	"time"
)

// NewSecurityEvent creates a new security event with validation
func NewSecurityEvent(eventType EventType, severity Severity, title, description string, source EventSource) (*SecurityEvent, error) {
	if eventType == "" {
		return nil, fmt.Errorf("event type is required")
	}

	if severity == "" {
		return nil, fmt.Errorf("severity is required")
	}

	if err := validateEventTitle(title); err != nil {
		return nil, fmt.Errorf("invalid title: %w", err)
	}

	if err := validateEventDescription(description); err != nil {
		return nil, fmt.Errorf("invalid description: %w", err)
	}

	if err := validateEventSource(&source); err != nil {
		return nil, fmt.Errorf("invalid source: %w", err)
	}

	now := time.Now().UTC()

	event := &SecurityEvent{
		ID:                     SecurityEventID(generateSecurityEventID()),
		Type:                   eventType,
		Severity:               severity,
		Title:                  title,
		Description:            description,
		Source:                 source,
		Context:                EventContext{CustomData: make(map[string]interface{})},
		Timestamp:              now,
		DetectedAt:             now,
		ThreatLevel:            determineThreatLevel(severity),
		RiskScore:              calculateRiskScore(eventType, severity),
		Confidence:             50, // Default confidence
		Status:                 EventStatusNew,
		Priority:               determinePriority(severity),
		CreatedAt:              now,
		UpdatedAt:              now,
		Version:                1,
		Tags:                   []string{},
		Labels:                 make(map[string]string),
		ChildEvents:            []string{},
		ResponseActions:        []string{},
		RemediationSteps:       []string{},
		AutomatedActions:       make(map[string]string),
		ComplianceViolations:   []string{},
		RegulatoryRequirements: []string{},
		AuditTrail:             []AuditEntry{},
		ExternalReferences:     []ExternalReference{},
		NotificationsSent:      []NotificationLog{},
	}

	return event, nil
}
