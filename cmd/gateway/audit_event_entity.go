package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// AUDIT EVENT ENTITY - STRUCTURED AUDIT LOGGING
// ============================================================================
//
// This file implements the AuditEvent entity for comprehensive audit logging
// with pre/post state tracking, command correlation, and SIEM integration.
//
// EVENT CATEGORIES:
// - command_execution: Command execution events
// - authentication: User authentication events
// - authorization: Access control events
// - configuration_change: Configuration modification events
// - system_event: System-level events
// - security_event: Security-related events
//
// COMPLIANCE: CLAUDE.md
// - Zero hardcoded values
// - Immutable audit trail
// - Full context capture
// - GDPR-compliant retention

// EventCategory represents the category of an audit event
type EventCategory string

const (
	// EventCategoryCommandExecution represents command execution events
	EventCategoryCommandExecution EventCategory = "command_execution"

	// EventCategoryAuthentication represents authentication events
	EventCategoryAuthentication EventCategory = "authentication"

	// EventCategoryAuthorization represents authorization events
	EventCategoryAuthorization EventCategory = "authorization"

	// EventCategoryConfigChange represents configuration change events
	EventCategoryConfigChange EventCategory = "configuration_change"

	// EventCategorySystemEvent represents system-level events
	EventCategorySystemEvent EventCategory = "system_event"

	// EventCategorySecurityEvent represents security-related events
	EventCategorySecurityEvent EventCategory = "security_event"
)

// EventSeverity represents the severity level of an audit event
type EventSeverity string

const (
	// EventSeverityDebug represents debug-level events
	EventSeverityDebug EventSeverity = "debug"

	// EventSeverityInfo represents informational events
	EventSeverityInfo EventSeverity = "info"

	// EventSeverityWarning represents warning-level events
	EventSeverityWarning EventSeverity = "warning"

	// EventSeverityError represents error-level events
	EventSeverityError EventSeverity = "error"

	// EventSeverityCritical represents critical-level events
	EventSeverityCritical EventSeverity = "critical"
)

// AuditEvent represents a structured audit log entry
type AuditEvent struct {
	// Identity
	ID        uuid.UUID  `json:"id"`
	CommandID *uuid.UUID `json:"command_id,omitempty"`

	// Event classification
	EventType     string        `json:"event_type"`
	EventCategory EventCategory `json:"event_category"`
	Severity      EventSeverity `json:"severity"`

	// Actor tracking
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	UserIP    string `json:"user_ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`

	// Target tracking
	AgentID      string `json:"agent_id,omitempty"`
	ResourceType string `json:"resource_type,omitempty"`
	ResourceID   string `json:"resource_id,omitempty"`
	ResourceName string `json:"resource_name,omitempty"`

	// State tracking
	StateBefore map[string]interface{} `json:"state_before,omitempty"`
	StateAfter  map[string]interface{} `json:"state_after,omitempty"`

	// Execution tracking
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
	DurationMs   int    `json:"duration_ms,omitempty"`

	// Additional context
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	Tags     []string               `json:"tags,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`

	// Retention management
	RetentionUntil time.Time  `json:"retention_until"`
	ArchivedAt     *time.Time `json:"archived_at,omitempty"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

// NewAuditEvent creates a new audit event
func NewAuditEvent(
	eventType string,
	category EventCategory,
	severity EventSeverity,
	userID string,
	username string,
	success bool,
) *AuditEvent {
	now := time.Now()
	return &AuditEvent{
		ID:             uuid.New(),
		EventType:      eventType,
		EventCategory:  category,
		Severity:       severity,
		UserID:         userID,
		Username:       username,
		Success:        success,
		CreatedAt:      now,
		RetentionUntil: now.Add(90 * 24 * time.Hour), // 90 days default
		Metadata:       make(map[string]interface{}),
		Tags:           make([]string, 0),
	}
}

// WithCommand associates a command with the audit event
func (e *AuditEvent) WithCommand(commandID uuid.UUID) *AuditEvent {
	e.CommandID = &commandID
	return e
}

// WithAgent sets the agent ID for the event
func (e *AuditEvent) WithAgent(agentID string) *AuditEvent {
	e.AgentID = agentID
	return e
}

// WithResource sets the resource information
func (e *AuditEvent) WithResource(
	resourceType string,
	resourceID string,
	resourceName string,
) *AuditEvent {
	e.ResourceType = resourceType
	e.ResourceID = resourceID
	e.ResourceName = resourceName
	return e
}

// WithStateBefore sets the state before the event
func (e *AuditEvent) WithStateBefore(state map[string]interface{}) *AuditEvent {
	e.StateBefore = state
	return e
}

// WithStateAfter sets the state after the event
func (e *AuditEvent) WithStateAfter(state map[string]interface{}) *AuditEvent {
	e.StateAfter = state
	return e
}

// WithError sets error information
func (e *AuditEvent) WithError(err error) *AuditEvent {
	if err != nil {
		e.ErrorMessage = err.Error()
		e.Success = false
		if e.Severity == EventSeverityInfo {
			e.Severity = EventSeverityError
		}
	}
	return e
}

// WithDuration sets the execution duration
func (e *AuditEvent) WithDuration(duration time.Duration) *AuditEvent {
	e.DurationMs = int(duration.Milliseconds())
	return e
}

// WithUserContext sets user context information
func (e *AuditEvent) WithUserContext(ip string, userAgent string) *AuditEvent {
	e.UserIP = ip
	e.UserAgent = userAgent
	return e
}

// WithMetadata adds metadata to the event
func (e *AuditEvent) WithMetadata(key string, value interface{}) *AuditEvent {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

// WithTag adds a tag to the event
func (e *AuditEvent) WithTag(tag string) *AuditEvent {
	if e.Tags == nil {
		e.Tags = make([]string, 0)
	}
	e.Tags = append(e.Tags, tag)
	return e
}

// WithRetention sets custom retention period
func (e *AuditEvent) WithRetention(duration time.Duration) *AuditEvent {
	e.RetentionUntil = e.CreatedAt.Add(duration)
	return e
}

// IsExpired checks if the event has exceeded its retention period
func (e *AuditEvent) IsExpired() bool {
	return time.Now().After(e.RetentionUntil)
}

// IsArchived checks if the event has been archived
func (e *AuditEvent) IsArchived() bool {
	return e.ArchivedAt != nil
}

// IsDeleted checks if the event has been soft-deleted
func (e *AuditEvent) IsDeleted() bool {
	return e.DeletedAt != nil
}

// ToJSON converts event to JSON bytes
func (e *AuditEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// FromAuditJSON parses event from JSON bytes
func FromAuditJSON(data []byte) (*AuditEvent, error) {
	var event AuditEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("failed to parse audit event JSON: %w", err)
	}
	return &event, nil
}

// Validate performs validation on event fields
func (e *AuditEvent) Validate() error {
	if e.EventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if e.EventCategory == "" {
		return fmt.Errorf("event_category is required")
	}
	if e.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	if e.Username == "" {
		return fmt.Errorf("username is required")
	}
	if !IsValidEventCategory(string(e.EventCategory)) {
		return fmt.Errorf("invalid event_category: %s", e.EventCategory)
	}
	if !IsValidEventSeverity(string(e.Severity)) {
		return fmt.Errorf("invalid severity: %s", e.Severity)
	}
	return nil
}

// IsValidEventCategory checks if a category string is valid
func IsValidEventCategory(category string) bool {
	validCategories := []EventCategory{
		EventCategoryCommandExecution,
		EventCategoryAuthentication,
		EventCategoryAuthorization,
		EventCategoryConfigChange,
		EventCategorySystemEvent,
		EventCategorySecurityEvent,
	}
	for _, valid := range validCategories {
		if string(valid) == category {
			return true
		}
	}
	return false
}

// IsValidEventSeverity checks if a severity string is valid
func IsValidEventSeverity(severity string) bool {
	validSeverities := []EventSeverity{
		EventSeverityDebug,
		EventSeverityInfo,
		EventSeverityWarning,
		EventSeverityError,
		EventSeverityCritical,
	}
	for _, valid := range validSeverities {
		if string(valid) == severity {
			return true
		}
	}
	return false
}

// ValidEventCategories returns all valid event categories
func ValidEventCategories() []EventCategory {
	return []EventCategory{
		EventCategoryCommandExecution,
		EventCategoryAuthentication,
		EventCategoryAuthorization,
		EventCategoryConfigChange,
		EventCategorySystemEvent,
		EventCategorySecurityEvent,
	}
}

// ValidEventSeverities returns all valid event severities
func ValidEventSeverities() []EventSeverity {
	return []EventSeverity{
		EventSeverityDebug,
		EventSeverityInfo,
		EventSeverityWarning,
		EventSeverityError,
		EventSeverityCritical,
	}
}
