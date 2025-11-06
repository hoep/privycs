package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// CONFIG SNAPSHOT ENTITY UNIT TESTS
// ============================================================================
//
// Comprehensive test suite for ConfigSnapshot entity.
//
// COVERAGE TARGET: 90%+
// TEST AREAS:
// - Snapshot creation
// - Status transitions
// - Validation logic
// - Helper functions

// TestNewConfigSnapshot tests snapshot creation with defaults
func TestNewConfigSnapshot(t *testing.T) {
	commandID := uuid.New()
	agentID := "agent-001"
	configBefore := map[string]interface{}{"interface": "wg0", "port": 51820}

	snapshot := NewConfigSnapshot(
		commandID,
		agentID,
		SnapshotTypeInterface,
		"wg0",
		configBefore,
		"user-123",
		"test@example.com",
	)

	if snapshot.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}
	if snapshot.CommandID != commandID {
		t.Errorf("Expected command ID %s, got %s", commandID, snapshot.CommandID)
	}
	if snapshot.AgentID != agentID {
		t.Errorf("Expected agent ID %s, got %s", agentID, snapshot.AgentID)
	}
	if snapshot.SnapshotType != SnapshotTypeInterface {
		t.Errorf("Expected snapshot type %s, got %s", SnapshotTypeInterface, snapshot.SnapshotType)
	}
	if snapshot.RollbackStatus != RollbackStatusPending {
		t.Errorf("Expected status pending, got %s", snapshot.RollbackStatus)
	}
	if snapshot.CreatedByUserID != "user-123" {
		t.Error("CreatedByUserID not set correctly")
	}
}

// TestMarkApplied tests marking snapshot as applied
func TestMarkApplied(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	err := snapshot.MarkApplied()
	if err != nil {
		t.Fatalf("Failed to mark as applied: %v", err)
	}

	if snapshot.RollbackStatus != RollbackStatusApplied {
		t.Errorf("Expected status applied, got %s", snapshot.RollbackStatus)
	}
	if snapshot.AppliedAt == nil {
		t.Error("AppliedAt should be set")
	}
}

// TestMarkApplied_InvalidTransition tests invalid status transition
func TestMarkApplied_InvalidTransition(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	// Mark as rolled back first
	snapshot.RollbackStatus = RollbackStatusRolledBack

	// Try to mark as applied
	err := snapshot.MarkApplied()
	if err == nil {
		t.Error("Expected error for invalid transition")
	}
}

// TestMarkRolledBack tests marking snapshot as rolled back
func TestMarkRolledBack(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	reason := "command failed"
	err := snapshot.MarkRolledBack(reason)
	if err != nil {
		t.Fatalf("Failed to mark as rolled back: %v", err)
	}

	if snapshot.RollbackStatus != RollbackStatusRolledBack {
		t.Errorf("Expected status rolled_back, got %s", snapshot.RollbackStatus)
	}
	if snapshot.RolledBackAt == nil {
		t.Error("RolledBackAt should be set")
	}
	if snapshot.RollbackReason != reason {
		t.Errorf("Expected reason '%s', got '%s'", reason, snapshot.RollbackReason)
	}
}

// TestMarkRolledBack_InvalidTransitions tests invalid rollback transitions
func TestMarkRolledBack_InvalidTransitions(t *testing.T) {
	tests := []struct {
		name   string
		status RollbackStatus
	}{
		{"already applied", RollbackStatusApplied},
		{"already rolled back", RollbackStatusRolledBack},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := NewConfigSnapshot(
				uuid.New(),
				"agent-001",
				SnapshotTypeInterface,
				"wg0",
				map[string]interface{}{"test": "value"},
				"user-123",
				"test@example.com",
			)
			snapshot.RollbackStatus = tt.status

			err := snapshot.MarkRolledBack("test")
			if err == nil {
				t.Errorf("Expected error for transition from %s", tt.status)
			}
		})
	}
}

// TestMarkRollbackFailed tests marking rollback as failed
func TestMarkRollbackFailed(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	testErr := fmt.Errorf("rollback command failed")
	snapshot.MarkRollbackFailed(testErr)

	if snapshot.RollbackStatus != RollbackStatusFailed {
		t.Errorf("Expected status failed, got %s", snapshot.RollbackStatus)
	}
	if snapshot.RolledBackAt == nil {
		t.Error("RolledBackAt should be set")
	}
	if snapshot.RollbackError != testErr.Error() {
		t.Errorf("Expected error '%s', got '%s'", testErr.Error(), snapshot.RollbackError)
	}
}

// TestCanRollback tests rollback capability check
func TestCanRollback(t *testing.T) {
	tests := []struct {
		name        string
		status      RollbackStatus
		canRollback bool
	}{
		{"pending can rollback", RollbackStatusPending, true},
		{"applied cannot rollback", RollbackStatusApplied, false},
		{"rolled back cannot rollback", RollbackStatusRolledBack, false},
		{"failed cannot rollback", RollbackStatusFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := NewConfigSnapshot(
				uuid.New(),
				"agent-001",
				SnapshotTypeInterface,
				"wg0",
				map[string]interface{}{"test": "value"},
				"user-123",
				"test@example.com",
			)
			snapshot.RollbackStatus = tt.status

			if got := snapshot.CanRollback(); got != tt.canRollback {
				t.Errorf("CanRollback() = %v, want %v", got, tt.canRollback)
			}
		})
	}
}

// TestRollbackStatusIsTerminal tests rollback status terminal detection
func TestRollbackStatusIsTerminal(t *testing.T) {
	tests := []struct {
		name       string
		status     RollbackStatus
		isTerminal bool
	}{
		{"pending not terminal", RollbackStatusPending, false},
		{"applied is terminal", RollbackStatusApplied, true},
		{"rolled back is terminal", RollbackStatusRolledBack, true},
		{"failed is terminal", RollbackStatusFailed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := NewConfigSnapshot(
				uuid.New(),
				"agent-001",
				SnapshotTypeInterface,
				"wg0",
				map[string]interface{}{"test": "value"},
				"user-123",
				"test@example.com",
			)
			snapshot.RollbackStatus = tt.status

			if got := snapshot.IsTerminal(); got != tt.isTerminal {
				t.Errorf("IsTerminal() = %v, want %v", got, tt.isTerminal)
			}
		})
	}
}

// TestGetAge tests snapshot age calculation
func TestGetAge(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	// Set created time to 5 seconds ago
	snapshot.CreatedAt = time.Now().Add(-5 * time.Second)

	age := snapshot.GetAge()
	if age < 4*time.Second || age > 6*time.Second {
		t.Errorf("Expected age ~5s, got %v", age)
	}
}

// TestSnapshotValidate tests validation logic
func TestSnapshotValidate(t *testing.T) {
	tests := []struct {
		name     string
		snapshot *ConfigSnapshot
		wantErr  bool
	}{
		{
			name: "Valid snapshot",
			snapshot: &ConfigSnapshot{
				CommandID:         uuid.New(),
				AgentID:           "agent-001",
				SnapshotType:      SnapshotTypeInterface,
				ResourceID:        "wg0",
				ConfigBefore:      map[string]interface{}{"test": "value"},
				RollbackStatus:    RollbackStatusPending,
				CreatedByUserID:   "user-123",
				CreatedByUsername: "test@example.com",
			},
			wantErr: false,
		},
		{
			name: "Missing command_id",
			snapshot: &ConfigSnapshot{
				AgentID:           "agent-001",
				SnapshotType:      SnapshotTypeInterface,
				ResourceID:        "wg0",
				ConfigBefore:      map[string]interface{}{"test": "value"},
				RollbackStatus:    RollbackStatusPending,
				CreatedByUserID:   "user-123",
				CreatedByUsername: "test@example.com",
			},
			wantErr: true,
		},
		{
			name: "Missing agent_id",
			snapshot: &ConfigSnapshot{
				CommandID:         uuid.New(),
				SnapshotType:      SnapshotTypeInterface,
				ResourceID:        "wg0",
				ConfigBefore:      map[string]interface{}{"test": "value"},
				RollbackStatus:    RollbackStatusPending,
				CreatedByUserID:   "user-123",
				CreatedByUsername: "test@example.com",
			},
			wantErr: true,
		},
		{
			name: "Missing config_before",
			snapshot: &ConfigSnapshot{
				CommandID:         uuid.New(),
				AgentID:           "agent-001",
				SnapshotType:      SnapshotTypeInterface,
				ResourceID:        "wg0",
				RollbackStatus:    RollbackStatusPending,
				CreatedByUserID:   "user-123",
				CreatedByUsername: "test@example.com",
			},
			wantErr: true,
		},
		{
			name: "Invalid snapshot type",
			snapshot: &ConfigSnapshot{
				CommandID:         uuid.New(),
				AgentID:           "agent-001",
				SnapshotType:      "invalid_type",
				ResourceID:        "wg0",
				ConfigBefore:      map[string]interface{}{"test": "value"},
				RollbackStatus:    RollbackStatusPending,
				CreatedByUserID:   "user-123",
				CreatedByUsername: "test@example.com",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.snapshot.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestSnapshotToJSON tests JSON serialization
func TestSnapshotToJSON(t *testing.T) {
	snapshot := NewConfigSnapshot(
		uuid.New(),
		"agent-001",
		SnapshotTypeInterface,
		"wg0",
		map[string]interface{}{"test": "value"},
		"user-123",
		"test@example.com",
	)

	jsonData, err := snapshot.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize to JSON: %v", err)
	}

	if len(jsonData) == 0 {
		t.Error("JSON data should not be empty")
	}

	// Verify can deserialize
	parsed, err := FromSnapshotJSON(jsonData)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if parsed.ID != snapshot.ID {
		t.Error("Parsed snapshot should have same ID")
	}
	if parsed.SnapshotType != snapshot.SnapshotType {
		t.Error("Parsed snapshot should have same type")
	}
}

// TestIsValidSnapshotType tests snapshot type validation
func TestIsValidSnapshotType(t *testing.T) {
	validTypes := []string{
		"wireguard_interface",
		"wireguard_peer",
		"firewall_rule",
		"system_config",
	}

	for _, snapshotType := range validTypes {
		if !IsValidSnapshotType(snapshotType) {
			t.Errorf("Type %s should be valid", snapshotType)
		}
	}

	invalidTypes := []string{"", "invalid", "INTERFACE", "Peer"}
	for _, snapshotType := range invalidTypes {
		if IsValidSnapshotType(snapshotType) {
			t.Errorf("Type %s should be invalid", snapshotType)
		}
	}
}

// TestIsValidRollbackStatus tests rollback status validation
func TestIsValidRollbackStatus(t *testing.T) {
	validStatuses := []string{"pending", "applied", "rolled_back", "failed"}

	for _, status := range validStatuses {
		if !IsValidRollbackStatus(status) {
			t.Errorf("Status %s should be valid", status)
		}
	}

	invalidStatuses := []string{"", "invalid", "PENDING", "Rolled_Back"}
	for _, status := range invalidStatuses {
		if IsValidRollbackStatus(status) {
			t.Errorf("Status %s should be invalid", status)
		}
	}
}

// TestValidSnapshotTypes tests ValidSnapshotTypes helper
func TestValidSnapshotTypes(t *testing.T) {
	types := ValidSnapshotTypes()
	if len(types) != 4 {
		t.Errorf("Expected 4 types, got %d", len(types))
	}
}

// TestValidRollbackStatuses tests ValidRollbackStatuses helper
func TestValidRollbackStatuses(t *testing.T) {
	statuses := ValidRollbackStatuses()
	if len(statuses) != 4 {
		t.Errorf("Expected 4 statuses, got %d", len(statuses))
	}
}
