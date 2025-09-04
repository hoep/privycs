package entities

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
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

// SecurityEvent represents a comprehensive security event
type SecurityEvent struct {
	ID          SecurityEventID `json:"id" validate:"required"`
	Type        EventType       `json:"type" validate:"required"`
	Severity    Severity        `json:"severity" validate:"required"`
	Title       string          `json:"title" validate:"required,min=5,max=200"`
	Description string          `json:"description" validate:"required,min=10,max=2000"`

	// Event details
	Source  EventSource  `json:"source" validate:"required"`
	Target  EventTarget  `json:"target,omitempty"`
	Context EventContext `json:"context,omitempty"`

	// Timing
	Timestamp  time.Time `json:"timestamp"`
	DetectedAt time.Time `json:"detected_at"`
	OccurredAt time.Time `json:"occurred_at,omitempty"`

	// Threat assessment
	ThreatLevel ThreatLevel      `json:"threat_level" validate:"required"`
	RiskScore   int              `json:"risk_score" validate:"min=0,max=100"`
	Confidence  int              `json:"confidence" validate:"min=0,max=100"`
	Indicators  ThreatIndicators `json:"threat_indicators,omitempty"`

	// Event processing
	Status         EventStatus `json:"status" validate:"required"`
	AssignedTo     string      `json:"assigned_to,omitempty"`
	AcknowledgedAt time.Time   `json:"acknowledged_at,omitempty"`
	AcknowledgedBy string      `json:"acknowledged_by,omitempty"`
	ResolvedAt     time.Time   `json:"resolved_at,omitempty"`
	ResolvedBy     string      `json:"resolved_by,omitempty"`

	// Correlation and grouping
	CorrelationID string   `json:"correlation_id,omitempty"`
	ParentEventID string   `json:"parent_event_id,omitempty"`
	ChildEvents   []string `json:"child_events,omitempty"`
	GroupID       string   `json:"group_id,omitempty"`

	// Response and remediation
	ResponseActions  []string          `json:"response_actions,omitempty"`
	RemediationSteps []string          `json:"remediation_steps,omitempty"`
	AutomatedActions map[string]string `json:"automated_actions,omitempty"`

	// Compliance and audit
	ComplianceViolations   []string     `json:"compliance_violations,omitempty"`
	RegulatoryRequirements []string     `json:"regulatory_requirements,omitempty"`
	AuditTrail             []AuditEntry `json:"audit_trail,omitempty"`

	// Metadata
	Tags     []string          `json:"tags,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`
	Priority int               `json:"priority" validate:"min=1,max=5"`

	// System metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version" validate:"min=1"`

	// Integration data
	ExternalReferences []ExternalReference `json:"external_references,omitempty"`
	NotificationsSent  []NotificationLog   `json:"notifications_sent,omitempty"`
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

// Acknowledge acknowledges the security event
func (se *SecurityEvent) Acknowledge(userID string) error {
	if se.Status == EventStatusResolved || se.Status == EventStatusClosed {
		return fmt.Errorf("cannot acknowledge resolved or closed event")
	}

	se.Status = EventStatusAcknowledged
	se.AcknowledgedAt = time.Now().UTC()
	se.AcknowledgedBy = userID
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_acknowledged", userID)
	return nil
}

// Assign assigns the event to a user
func (se *SecurityEvent) Assign(userID, assignedBy string) error {
	if se.Status == EventStatusResolved || se.Status == EventStatusClosed {
		return fmt.Errorf("cannot assign resolved or closed event")
	}

	se.AssignedTo = userID
	se.Status = EventStatusInProgress
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry(fmt.Sprintf("event_assigned_to_%s", userID), assignedBy)
	return nil
}

// Resolve resolves the security event
func (se *SecurityEvent) Resolve(userID, resolution string) error {
	if se.Status == EventStatusClosed {
		return fmt.Errorf("cannot resolve closed event")
	}

	se.Status = EventStatusResolved
	se.ResolvedAt = time.Now().UTC()
	se.ResolvedBy = userID
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_resolved", userID)

	if resolution != "" {
		se.addAuditEntry(fmt.Sprintf("resolution: %s", resolution), userID)
	}

	return nil
}

// Close closes the security event
func (se *SecurityEvent) Close(userID string) error {
	se.Status = EventStatusClosed
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("event_closed", userID)
	return nil
}

// MarkFalsePositive marks the event as a false positive
func (se *SecurityEvent) MarkFalsePositive(userID, reason string) error {
	se.Status = EventStatusFalsePositive
	se.UpdatedAt = time.Now().UTC()
	se.addAuditEntry("marked_false_positive", userID)

	if reason != "" {
		se.addAuditEntry(fmt.Sprintf("false_positive_reason: %s", reason), userID)
	}

	return nil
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

// Helper functions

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
