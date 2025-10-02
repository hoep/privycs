package entities

import "time"

// SecurityEventID represents a unique security event identifier
type SecurityEventID string

// EventType represents the type of security event
type EventType string

const (
	EventTypeAuthentication   EventType = "authentication"
	EventTypeAuthorization    EventType = "authorization"
	EventTypeAccess           EventType = "access" // Alias for access events
	EventTypeAccessControl    EventType = "access_control"
	EventTypeDataAccess       EventType = "data_access"
	EventTypeDataModification EventType = "data_modification"
	EventTypeConfigChange     EventType = "config_change"
	EventTypeNetwork          EventType = "network"
	EventTypeNetworkTraffic   EventType = "network_traffic"
	EventTypeFirewall         EventType = "firewall"
	EventTypeIntrusion        EventType = "intrusion"
	EventTypeMalware          EventType = "malware"
	EventTypeVulnerability    EventType = "vulnerability"
	EventTypeAnomaly          EventType = "anomaly"
	EventTypeCompliance       EventType = "compliance"
	EventTypeAudit            EventType = "audit"
	EventTypeIncident         EventType = "incident"
	EventTypeOther            EventType = "other"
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

// EventStatus represents the current status of a security event
type EventStatus string

const (
	EventStatusNew           EventStatus = "new"
	EventStatusAcknowledged  EventStatus = "acknowledged"
	EventStatusInProgress    EventStatus = "in_progress"
	EventStatusResolved      EventStatus = "resolved"
	EventStatusClosed        EventStatus = "closed"
	EventStatusFalsePositive EventStatus = "false_positive"
)

// ThreatLevel represents the assessed threat level
type ThreatLevel string

const (
	ThreatLevelNone     ThreatLevel = "none"
	ThreatLevelLow      ThreatLevel = "low"
	ThreatLevelMedium   ThreatLevel = "medium"
	ThreatLevelHigh     ThreatLevel = "high"
	ThreatLevelCritical ThreatLevel = "critical"
)

// EventSource represents the source of the security event
type EventSource struct {
	Type       string            `json:"type" validate:"required"` // service, user, system, network
	Identifier string            `json:"identifier" validate:"required"`
	Name       string            `json:"name,omitempty"`
	IPAddress  string            `json:"ip_address,omitempty"`
	UserAgent  string            `json:"user_agent,omitempty"`
	Location   string            `json:"location,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// EventTarget represents the target of the security event
type EventTarget struct {
	Type       string            `json:"type" validate:"required"` // resource, user, system, service
	Identifier string            `json:"identifier" validate:"required"`
	Name       string            `json:"name,omitempty"`
	Path       string            `json:"path,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// EventContext provides additional context about the event
type EventContext struct {
	SessionID     string                 `json:"session_id,omitempty"`
	RequestID     string                 `json:"request_id,omitempty"`
	UserID        string                 `json:"user_id,omitempty"`
	DeviceID      string                 `json:"device_id,omitempty"`
	Application   string                 `json:"application,omitempty"`
	Environment   string                 `json:"environment,omitempty"`
	GeolocationIP string                 `json:"geolocation_ip,omitempty"`
	CustomData    map[string]interface{} `json:"custom_data,omitempty"`
}

// ThreatIndicators contains threat intelligence data
type ThreatIndicators struct {
	IOCs         []string          `json:"iocs,omitempty"`         // Indicators of Compromise
	TTPs         []string          `json:"ttps,omitempty"`         // Tactics, Techniques, Procedures
	CVEs         []string          `json:"cves,omitempty"`         // Common Vulnerabilities and Exposures
	MITRE_ATT_CK []string          `json:"mitre_attack,omitempty"` // MITRE ATT&CK framework
	ThreatActors []string          `json:"threat_actors,omitempty"`
	Signatures   map[string]string `json:"signatures,omitempty"`
}

// EventTiming contains event time-related information
type EventTiming struct {
	Timestamp  time.Time `json:"timestamp"`
	DetectedAt time.Time `json:"detected_at"`
	OccurredAt time.Time `json:"occurred_at,omitempty"`
}

// ThreatAssessment contains threat analysis data
type ThreatAssessment struct {
	Level      ThreatLevel      `json:"threat_level" validate:"required"`
	RiskScore  int              `json:"risk_score" validate:"min=0,max=100"`
	Confidence int              `json:"confidence" validate:"min=0,max=100"`
	Indicators ThreatIndicators `json:"threat_indicators,omitempty"`
}

// EventLifecycle tracks event processing lifecycle
type EventLifecycle struct {
	Status         EventStatus `json:"status" validate:"required"`
	AssignedTo     string      `json:"assigned_to,omitempty"`
	AcknowledgedAt time.Time   `json:"acknowledged_at,omitempty"`
	AcknowledgedBy string      `json:"acknowledged_by,omitempty"`
	ResolvedAt     time.Time   `json:"resolved_at,omitempty"`
	ResolvedBy     string      `json:"resolved_by,omitempty"`
}

// EventCorrelation handles event relationships and grouping
type EventCorrelation struct {
	CorrelationID string   `json:"correlation_id,omitempty"`
	ParentEventID string   `json:"parent_event_id,omitempty"`
	ChildEvents   []string `json:"child_events,omitempty"`
	GroupID       string   `json:"group_id,omitempty"`
}

// EventResponse contains response and remediation data
type EventResponse struct {
	Actions          []string          `json:"response_actions,omitempty"`
	RemediationSteps []string          `json:"remediation_steps,omitempty"`
	AutomatedActions map[string]string `json:"automated_actions,omitempty"`
}

// ComplianceData contains compliance and regulatory information
type ComplianceData struct {
	Violations             []string     `json:"compliance_violations,omitempty"`
	RegulatoryRequirements []string     `json:"regulatory_requirements,omitempty"`
	AuditTrail             []AuditEntry `json:"audit_trail,omitempty"`
}

// EventMetadata contains tags, labels and priority
type EventMetadata struct {
	Tags     []string          `json:"tags,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`
	Priority int               `json:"priority" validate:"min=1,max=5"`
	Version  int               `json:"version" validate:"min=1"`
}

// EventIntegration contains external system integration data
type EventIntegration struct {
	ExternalReferences []ExternalReference `json:"external_references,omitempty"`
	NotificationsSent  []NotificationLog   `json:"notifications_sent,omitempty"`
}

// SecurityEvent represents a comprehensive security event using composition
type SecurityEvent struct {
	// Core identification
	ID          SecurityEventID `json:"id" validate:"required"`
	Type        EventType       `json:"type" validate:"required"`
	Severity    Severity        `json:"severity" validate:"required"`
	Title       string          `json:"title" validate:"required,min=5,max=200"`
	Description string          `json:"description" validate:"required,min=10,max=2000"`

	// Event details
	Source  EventSource  `json:"source" validate:"required"`
	Target  EventTarget  `json:"target,omitempty"`
	Context EventContext `json:"context,omitempty"`

	// Composed components (reduces direct field count)
	Timing      EventTiming      `json:"timing"`
	Threat      ThreatAssessment `json:"threat_assessment"`
	Lifecycle   EventLifecycle   `json:"lifecycle"`
	Correlation EventCorrelation `json:"correlation,omitempty"`
	Response    EventResponse    `json:"response,omitempty"`
	Compliance  ComplianceData   `json:"compliance,omitempty"`
	Metadata    EventMetadata    `json:"metadata"`
	Integration EventIntegration `json:"integration,omitempty"`

	// System metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuditEntry represents an audit trail entry
type AuditEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	UserID    string    `json:"user_id"`
	Changes   string    `json:"changes"`
}

// ExternalReference represents a reference to external systems
type ExternalReference struct {
	System    string    `json:"system"`
	ID        string    `json:"id"`
	URL       string    `json:"url,omitempty"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

// NotificationLog tracks sent notifications
type NotificationLog struct {
	Channel     string    `json:"channel"` // email, sms, webhook, etc.
	Recipient   string    `json:"recipient"`
	Status      string    `json:"status"`
	SentAt      time.Time `json:"sent_at"`
	DeliveredAt time.Time `json:"delivered_at,omitempty"`
}
