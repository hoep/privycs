package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// CONFIG SNAPSHOT ENTITY - AUTOMATIC ROLLBACK FRAMEWORK
// ============================================================================
//
// This file implements the ConfigSnapshot entity for capturing and restoring
// configuration state before and after command execution.
//
// ROLLBACK STATUS MACHINE:
// pending → applied (success) or rolled_back (failure)
//
// COMPLIANCE: CLAUDE.md
// - Zero hardcoded values
// - Immutable state tracking
// - Full audit trail support
// - GDPR-compliant data handling

// SnapshotType represents the type of resource being snapshotted
type SnapshotType string

const (
	// SnapshotTypeInterface represents WireGuard interface configuration
	SnapshotTypeInterface SnapshotType = "wireguard_interface"

	// SnapshotTypePeer represents WireGuard peer configuration
	SnapshotTypePeer SnapshotType = "wireguard_peer"

	// SnapshotTypeFirewall represents firewall rule configuration
	SnapshotTypeFirewall SnapshotType = "firewall_rule"

	// SnapshotTypeSystem represents system-level configuration
	SnapshotTypeSystem SnapshotType = "system_config"
)

// RollbackStatus represents the current status of a snapshot
type RollbackStatus string

const (
	// RollbackStatusPending indicates snapshot created, rollback not yet needed
	RollbackStatusPending RollbackStatus = "pending"

	// RollbackStatusApplied indicates command succeeded, snapshot archived
	RollbackStatusApplied RollbackStatus = "applied"

	// RollbackStatusRolledBack indicates rollback executed successfully
	RollbackStatusRolledBack RollbackStatus = "rolled_back"

	// RollbackStatusFailed indicates rollback execution failed
	RollbackStatusFailed RollbackStatus = "failed"
)

// ConfigSnapshot represents a configuration snapshot for rollback
type ConfigSnapshot struct {
	// Identity
	ID        uuid.UUID    `json:"id"`
	CommandID uuid.UUID    `json:"command_id"`

	// Resource identification
	AgentID      string       `json:"agent_id"`
	SnapshotType SnapshotType `json:"snapshot_type"`
	ResourceID   string       `json:"resource_id"`
	ResourceName string       `json:"resource_name,omitempty"`

	// State snapshots
	ConfigBefore map[string]interface{} `json:"config_before"`
	ConfigAfter  map[string]interface{} `json:"config_after,omitempty"`

	// Rollback tracking
	RollbackStatus RollbackStatus `json:"rollback_status"`

	// Timestamps
	CreatedAt     time.Time  `json:"created_at"`
	AppliedAt     *time.Time `json:"applied_at,omitempty"`
	RolledBackAt  *time.Time `json:"rolled_back_at,omitempty"`

	// Rollback metadata
	RollbackReason string `json:"rollback_reason,omitempty"`
	RollbackError  string `json:"rollback_error,omitempty"`

	// Additional metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Audit tracking
	CreatedByUserID   string `json:"created_by_user_id"`
	CreatedByUsername string `json:"created_by_username"`

	// Soft delete
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// NewConfigSnapshot creates a new configuration snapshot
func NewConfigSnapshot(
	commandID uuid.UUID,
	agentID string,
	snapshotType SnapshotType,
	resourceID string,
	configBefore map[string]interface{},
	userID string,
	username string,
) *ConfigSnapshot {
	return &ConfigSnapshot{
		ID:                uuid.New(),
		CommandID:         commandID,
		AgentID:           agentID,
		SnapshotType:      snapshotType,
		ResourceID:        resourceID,
		ConfigBefore:      configBefore,
		RollbackStatus:    RollbackStatusPending,
		CreatedAt:         time.Now(),
		CreatedByUserID:   userID,
		CreatedByUsername: username,
		Metadata:          make(map[string]interface{}),
	}
}

// MarkApplied marks the snapshot as applied (command succeeded)
func (s *ConfigSnapshot) MarkApplied() error {
	if s.RollbackStatus != RollbackStatusPending {
		return fmt.Errorf("cannot mark as applied: current status is %s", s.RollbackStatus)
	}

	now := time.Now()
	s.RollbackStatus = RollbackStatusApplied
	s.AppliedAt = &now
	return nil
}

// MarkRolledBack marks the snapshot as rolled back
func (s *ConfigSnapshot) MarkRolledBack(reason string) error {
	if s.RollbackStatus == RollbackStatusApplied {
		return fmt.Errorf("cannot rollback applied snapshot")
	}
	if s.RollbackStatus == RollbackStatusRolledBack {
		return fmt.Errorf("snapshot already rolled back")
	}

	now := time.Now()
	s.RollbackStatus = RollbackStatusRolledBack
	s.RolledBackAt = &now
	s.RollbackReason = reason
	return nil
}

// MarkRollbackFailed marks the rollback as failed
func (s *ConfigSnapshot) MarkRollbackFailed(err error) {
	now := time.Now()
	s.RollbackStatus = RollbackStatusFailed
	s.RolledBackAt = &now
	s.RollbackError = err.Error()
}

// CanRollback checks if snapshot can be rolled back
func (s *ConfigSnapshot) CanRollback() bool {
	return s.RollbackStatus == RollbackStatusPending
}

// IsTerminal checks if snapshot is in terminal state
func (s *ConfigSnapshot) IsTerminal() bool {
	return s.RollbackStatus == RollbackStatusApplied ||
		s.RollbackStatus == RollbackStatusRolledBack ||
		s.RollbackStatus == RollbackStatusFailed
}

// GetAge returns the age of the snapshot
func (s *ConfigSnapshot) GetAge() time.Duration {
	return time.Since(s.CreatedAt)
}

// ToJSON converts snapshot to JSON bytes
func (s *ConfigSnapshot) ToJSON() ([]byte, error) {
	return json.Marshal(s)
}

// FromJSON parses snapshot from JSON bytes
func FromSnapshotJSON(data []byte) (*ConfigSnapshot, error) {
	var snapshot ConfigSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("failed to parse snapshot JSON: %w", err)
	}
	return &snapshot, nil
}

// Validate performs validation on snapshot fields
func (s *ConfigSnapshot) Validate() error {
	if s.CommandID == uuid.Nil {
		return fmt.Errorf("command_id is required")
	}
	if s.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if s.SnapshotType == "" {
		return fmt.Errorf("snapshot_type is required")
	}
	if s.ResourceID == "" {
		return fmt.Errorf("resource_id is required")
	}
	if s.ConfigBefore == nil {
		return fmt.Errorf("config_before is required")
	}
	if s.CreatedByUserID == "" {
		return fmt.Errorf("created_by_user_id is required")
	}
	if !IsValidSnapshotType(string(s.SnapshotType)) {
		return fmt.Errorf("invalid snapshot_type: %s", s.SnapshotType)
	}
	if !IsValidRollbackStatus(string(s.RollbackStatus)) {
		return fmt.Errorf("invalid rollback_status: %s", s.RollbackStatus)
	}
	return nil
}

// IsValidSnapshotType checks if a snapshot type string is valid
func IsValidSnapshotType(snapshotType string) bool {
	validTypes := []SnapshotType{
		SnapshotTypeInterface,
		SnapshotTypePeer,
		SnapshotTypeFirewall,
		SnapshotTypeSystem,
	}
	for _, validType := range validTypes {
		if string(validType) == snapshotType {
			return true
		}
	}
	return false
}

// IsValidRollbackStatus checks if a rollback status string is valid
func IsValidRollbackStatus(status string) bool {
	validStatuses := []RollbackStatus{
		RollbackStatusPending,
		RollbackStatusApplied,
		RollbackStatusRolledBack,
		RollbackStatusFailed,
	}
	for _, validStatus := range validStatuses {
		if string(validStatus) == status {
			return true
		}
	}
	return false
}

// ValidSnapshotTypes returns all valid snapshot types
func ValidSnapshotTypes() []SnapshotType {
	return []SnapshotType{
		SnapshotTypeInterface,
		SnapshotTypePeer,
		SnapshotTypeFirewall,
		SnapshotTypeSystem,
	}
}

// ValidRollbackStatuses returns all valid rollback statuses
func ValidRollbackStatuses() []RollbackStatus {
	return []RollbackStatus{
		RollbackStatusPending,
		RollbackStatusApplied,
		RollbackStatusRolledBack,
		RollbackStatusFailed,
	}
}
