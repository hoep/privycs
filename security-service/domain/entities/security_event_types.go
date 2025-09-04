package entities

// SecurityEventID represents a unique identifier for security events
type SecurityEventID string

// EventType represents the type of security event
type EventType string

const (
	EventTypeAuthentication EventType = "authentication"
	EventTypeAuthorization  EventType = "authorization"
	EventTypeAccess         EventType = "access"
	EventTypeNetwork        EventType = "network"
	EventTypeFirewall       EventType = "firewall"
	EventTypeIntrusion      EventType = "intrusion"
	EventTypeMalware        EventType = "malware"
	EventTypeDataAccess     EventType = "data_access"
	EventTypeCompliance     EventType = "compliance"
	EventTypeAnomaly        EventType = "anomaly"
)

// Severity represents the severity level of a security event
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// EventStatus represents the status of event processing
type EventStatus string

const (
	EventStatusNew           EventStatus = "new"
	EventStatusAcknowledged  EventStatus = "acknowledged"
	EventStatusInProgress    EventStatus = "in_progress"
	EventStatusResolved      EventStatus = "resolved"
	EventStatusClosed        EventStatus = "closed"
	EventStatusFalsePositive EventStatus = "false_positive"
)

// RiskLevel represents the assessed risk level
type RiskLevel string

const (
	RiskLevelVeryLow  RiskLevel = "very_low"
	RiskLevelLow      RiskLevel = "low"
	RiskLevelMedium   RiskLevel = "medium"
	RiskLevelHigh     RiskLevel = "high"
	RiskLevelVeryHigh RiskLevel = "very_high"
	RiskLevelCritical RiskLevel = "critical"
)

// ConfidenceLevel represents the confidence level of assessment
type ConfidenceLevel string

const (
	ConfidenceLevelUnknown   ConfidenceLevel = "unknown"
	ConfidenceLevelLow       ConfidenceLevel = "low"
	ConfidenceLevelMedium    ConfidenceLevel = "medium"
	ConfidenceLevelHigh      ConfidenceLevel = "high"
	ConfidenceLevelConfirmed ConfidenceLevel = "confirmed"
)

// PriorityLevel represents priority levels
type PriorityLevel string

const (
	PriorityP4 PriorityLevel = "p4"
	PriorityP3 PriorityLevel = "p3"
	PriorityP2 PriorityLevel = "p2"
	PriorityP1 PriorityLevel = "p1"
	PriorityP0 PriorityLevel = "p0"
)
