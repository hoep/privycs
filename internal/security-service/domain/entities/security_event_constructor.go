package entities

import (
	"fmt"
	"time"
)

// SecurityEventParams contains parameters for creating a new SecurityEvent
type SecurityEventParams struct {
	Type        EventType
	Severity    Severity
	Title       string
	Description string
	Source      EventSource
}

// NewSecurityEvent creates a new security event with validation
func NewSecurityEvent(eventType EventType, severity Severity, title, description string, source EventSource) (*SecurityEvent, error) {
	params := SecurityEventParams{
		Type:        eventType,
		Severity:    severity,
		Title:       title,
		Description: description,
		Source:      source,
	}
	return NewSecurityEventFromParams(params)
}

// NewSecurityEventFromParams creates a new security event from params struct
func NewSecurityEventFromParams(params SecurityEventParams) (*SecurityEvent, error) {
	if params.Type == "" {
		return nil, fmt.Errorf("event type is required")
	}

	if params.Severity == "" {
		return nil, fmt.Errorf("severity is required")
	}

	if err := validateEventTitle(params.Title); err != nil {
		return nil, fmt.Errorf("invalid title: %w", err)
	}

	if err := validateEventDescription(params.Description); err != nil {
		return nil, fmt.Errorf("invalid description: %w", err)
	}

	if err := validateEventSource(&params.Source); err != nil {
		return nil, fmt.Errorf("invalid source: %w", err)
	}

	now := time.Now().UTC()

	event := &SecurityEvent{
		// Core fields
		ID:          SecurityEventID(generateSecurityEventID()),
		Type:        params.Type,
		Severity:    params.Severity,
		Title:       params.Title,
		Description: params.Description,
		Source:      params.Source,
		Context:     EventContext{CustomData: make(map[string]interface{})},

		// Timing component
		Timing: EventTiming{
			Timestamp:  now,
			DetectedAt: now,
		},

		// Threat assessment component
		Threat: ThreatAssessment{
			Level:      determineThreatLevel(params.Severity),
			RiskScore:  calculateRiskScore(params.Type, params.Severity),
			Confidence: 50, // Default confidence
		},

		// Lifecycle component
		Lifecycle: EventLifecycle{
			Status: EventStatusNew,
		},

		// Correlation component (initialized empty)
		Correlation: EventCorrelation{
			ChildEvents: []string{},
		},

		// Response component (initialized empty)
		Response: EventResponse{
			Actions:          []string{},
			RemediationSteps: []string{},
			AutomatedActions: make(map[string]string),
		},

		// Compliance component (initialized empty)
		Compliance: ComplianceData{
			Violations:             []string{},
			RegulatoryRequirements: []string{},
			AuditTrail:             []AuditEntry{},
		},

		// Metadata component
		Metadata: EventMetadata{
			Tags:     []string{},
			Labels:   make(map[string]string),
			Priority: determinePriority(params.Severity),
			Version:  1,
		},

		// Integration component (initialized empty)
		Integration: EventIntegration{
			ExternalReferences: []ExternalReference{},
			NotificationsSent:  []NotificationLog{},
		},

		// System metadata
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Add initial audit trail entry for event creation
	event.Compliance.AuditTrail = append(event.Compliance.AuditTrail, AuditEntry{
		Timestamp: now,
		Action:    "event_created",
		UserID:    "system",
	})

	return event, nil
}
