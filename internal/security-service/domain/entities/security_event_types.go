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
