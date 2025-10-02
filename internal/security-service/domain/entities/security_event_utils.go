package entities

import (
	"fmt"
	"net"
	"time"
)

// Validation functions

func validateEventTitle(title string) error {
	if len(title) < 5 || len(title) > 200 {
		return fmt.Errorf("title must be between 5 and 200 characters")
	}
	return nil
}

func validateEventDescription(description string) error {
	if len(description) < 10 || len(description) > 2000 {
		return fmt.Errorf("description must be between 10 and 2000 characters")
	}
	return nil
}

func validateEventSource(source *EventSource) error {
	if source.Type == "" {
		return fmt.Errorf("source type is required")
	}
	if source.Identifier == "" {
		return fmt.Errorf("source identifier is required")
	}
	if source.IPAddress != "" {
		if net.ParseIP(source.IPAddress) == nil {
			return fmt.Errorf("invalid IP address")
		}
	}
	return nil
}

func validateEventTarget(target *EventTarget) error {
	if target.Type == "" {
		return fmt.Errorf("target type is required")
	}
	if target.Identifier == "" {
		return fmt.Errorf("target identifier is required")
	}
	return nil
}

// Utility functions

func determineThreatLevel(severity Severity) ThreatLevel {
	switch severity {
	case SeverityCritical:
		return ThreatLevelCritical
	case SeverityHigh:
		return ThreatLevelHigh
	case SeverityMedium:
		return ThreatLevelMedium
	case SeverityLow:
		return ThreatLevelLow
	default:
		return ThreatLevelNone
	}
}

func calculateRiskScore(eventType EventType, severity Severity) int {
	baseScore := 0

	switch severity {
	case SeverityCritical:
		baseScore = 90
	case SeverityHigh:
		baseScore = 75
	case SeverityMedium:
		baseScore = 50
	case SeverityLow:
		baseScore = 25
	case SeverityInfo:
		baseScore = 10
	}

	// Adjust based on event type
	switch eventType {
	case EventTypeIntrusion, EventTypeMalware:
		baseScore += 10
	case EventTypeAuthentication, EventTypeAuthorization:
		baseScore += 5
	}

	if baseScore > 100 {
		baseScore = 100
	}

	return baseScore
}

func determinePriority(severity Severity) int {
	switch severity {
	case SeverityCritical:
		return 1
	case SeverityHigh:
		return 2
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 4
	case SeverityInfo:
		return 5
	default:
		return 3
	}
}

func generateSecurityEventID() string {
	return fmt.Sprintf("sev_%d_%s", time.Now().Unix(), generateRandomString(12))
}

func generateCorrelationID() string {
	return fmt.Sprintf("cor_%d_%s", time.Now().Unix(), generateRandomString(8))
}
