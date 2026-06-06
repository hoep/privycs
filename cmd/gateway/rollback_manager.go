package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// ROLLBACK MANAGER - AUTOMATIC ROLLBACK FRAMEWORK
// ============================================================================
//
// This file implements the RollbackManager for automatic configuration
// rollback with state capture and restoration capabilities.
//
// FEATURES:
// - Pre-command state snapshot creation
// - Automatic rollback on command failure
// - Rollback validation
// - Thread-safe operations
// - Database persistence
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive error handling
// - Thread-safe with sync.RWMutex

// RollbackManager manages configuration snapshots and rollback operations
type RollbackManager struct {
	db        *sql.DB
	snapshots map[uuid.UUID]*ConfigSnapshot
	mu        sync.RWMutex
}

// NewRollbackManager creates a new rollback manager
func NewRollbackManager(db *sql.DB) *RollbackManager {
	rm := &RollbackManager{
		db:        db,
		snapshots: make(map[uuid.UUID]*ConfigSnapshot),
	}

	logger.Info("[RollbackManager] Initialized rollback manager")
	return rm
}

// CreateSnapshot captures pre-command configuration state
func (rm *RollbackManager) CreateSnapshot(
	ctx context.Context,
	commandID uuid.UUID,
	agentID string,
	snapshotType SnapshotType,
	resourceID string,
	configBefore map[string]interface{},
	userID string,
	username string,
) (*ConfigSnapshot, error) {
	// Create snapshot
	snapshot := NewConfigSnapshot(
		commandID,
		agentID,
		snapshotType,
		resourceID,
		configBefore,
		userID,
		username,
	)

	// Validate snapshot
	if err := snapshot.Validate(); err != nil {
		return nil, fmt.Errorf("snapshot validation failed: %w", err)
	}

	// Store in memory cache
	rm.mu.Lock()
	rm.snapshots[snapshot.ID] = snapshot
	rm.mu.Unlock()

	// Persist to database
	if err := rm.insertSnapshotToDB(ctx, snapshot); err != nil {
		return nil, fmt.Errorf("failed to persist snapshot: %w", err)
	}

	logger.Info("[RollbackManager] Created snapshot: id=%s command=%s type=%s resource=%s",
		snapshot.ID, commandID, snapshotType, resourceID)

	return snapshot, nil
}

// Rollback restores configuration from snapshot
func (rm *RollbackManager) Rollback(
	ctx context.Context,
	snapshotID uuid.UUID,
	reason string,
) error {
	// Get snapshot
	rm.mu.RLock()
	snapshot, exists := rm.snapshots[snapshotID]
	rm.mu.RUnlock()

	if !exists {
		var err error
		snapshot, err = rm.GetSnapshot(ctx, snapshotID)
		if err != nil {
			return fmt.Errorf("snapshot not found: %s", snapshotID)
		}
	}

	// Check if rollback is allowed
	if !snapshot.CanRollback() {
		return fmt.Errorf("cannot rollback snapshot in status %s", snapshot.RollbackStatus)
	}

	// Execute rollback
	if err := rm.executeRollback(ctx, snapshot); err != nil {
		snapshot.MarkRollbackFailed(err)
		_ = rm.updateSnapshotInDB(ctx, snapshot)
		return fmt.Errorf("rollback execution failed: %w", err)
	}

	// Mark as rolled back
	if err := snapshot.MarkRolledBack(reason); err != nil {
		return fmt.Errorf("failed to mark snapshot as rolled back: %w", err)
	}

	// Update database
	if err := rm.updateSnapshotInDB(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to update snapshot status: %w", err)
	}

	logger.Info("[RollbackManager] Rollback completed: snapshot=%s reason=%s", snapshotID, reason)
	return nil
}

// executeRollback performs the actual rollback operation
func (rm *RollbackManager) executeRollback(
	ctx context.Context,
	snapshot *ConfigSnapshot,
) error {
	// Get rollback handler for snapshot type
	handler := rm.getRollbackHandler(snapshot.SnapshotType)
	if handler == nil {
		return fmt.Errorf("no rollback handler for type %s", snapshot.SnapshotType)
	}

	// Execute rollback
	return handler(ctx, snapshot)
}

// MarkSnapshotApplied marks a snapshot as applied (command succeeded)
func (rm *RollbackManager) MarkSnapshotApplied(
	ctx context.Context,
	snapshotID uuid.UUID,
) error {
	rm.mu.RLock()
	snapshot, exists := rm.snapshots[snapshotID]
	rm.mu.RUnlock()

	if !exists {
		var err error
		snapshot, err = rm.GetSnapshot(ctx, snapshotID)
		if err != nil {
			return fmt.Errorf("snapshot not found: %s", snapshotID)
		}
	}

	if err := snapshot.MarkApplied(); err != nil {
		return err
	}

	if err := rm.updateSnapshotInDB(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to update snapshot status: %w", err)
	}

	logger.Info("[RollbackManager] Snapshot marked as applied: %s", snapshotID)
	return nil
}

// GetSnapshot retrieves a snapshot by ID
func (rm *RollbackManager) GetSnapshot(ctx context.Context, snapshotID uuid.UUID) (*ConfigSnapshot, error) {
	rm.mu.RLock()
	snapshot, exists := rm.snapshots[snapshotID]
	rm.mu.RUnlock()

	if exists {
		return snapshot, nil
	}

	// Load from database
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return rm.loadSnapshotFromDB(dbCtx, snapshotID)
}

// GetCommandSnapshots retrieves all snapshots for a command
func (rm *RollbackManager) GetCommandSnapshots(commandID uuid.UUID) []*ConfigSnapshot {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	snapshots := make([]*ConfigSnapshot, 0)
	for _, snapshot := range rm.snapshots {
		if snapshot.CommandID == commandID {
			snapshots = append(snapshots, snapshot)
		}
	}

	return snapshots
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

// insertSnapshotToDB inserts a new snapshot into the database
func (rm *RollbackManager) insertSnapshotToDB(
	ctx context.Context,
	snapshot *ConfigSnapshot,
) error {
	configBeforeJSON, err := json.Marshal(snapshot.ConfigBefore)
	if err != nil {
		return fmt.Errorf("failed to marshal config_before: %w", err)
	}

	var configAfterJSON []byte
	if snapshot.ConfigAfter != nil {
		configAfterJSON, err = json.Marshal(snapshot.ConfigAfter)
		if err != nil {
			return fmt.Errorf("failed to marshal config_after: %w", err)
		}
	}

	metadataJSON, err := json.Marshal(snapshot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return repository.NewRollbackManagerSQL(rm.db).InsertConfigSnapshot(ctx,
		snapshot.ID, snapshot.CommandID, snapshot.AgentID,
		snapshot.SnapshotType, snapshot.ResourceID, snapshot.ResourceName,
		configBeforeJSON, configAfterJSON, snapshot.RollbackStatus,
		snapshot.CreatedAt, snapshot.CreatedByUserID,
		snapshot.CreatedByUsername, metadataJSON,
	)
}

// updateSnapshotInDB updates an existing snapshot in the database
func (rm *RollbackManager) updateSnapshotInDB(
	ctx context.Context,
	snapshot *ConfigSnapshot,
) error {
	return repository.NewRollbackManagerSQL(rm.db).UpdateConfigSnapshot(ctx,
		snapshot.RollbackStatus,
		snapshot.AppliedAt,
		snapshot.RolledBackAt,
		snapshot.RollbackReason,
		snapshot.RollbackError,
		snapshot.ID,
	)
}

// loadSnapshotFromDB loads a snapshot from the database
func (rm *RollbackManager) loadSnapshotFromDB(
	ctx context.Context,
	snapshotID uuid.UUID,
) (*ConfigSnapshot, error) {
	var snapshot ConfigSnapshot
	var configBeforeJSON, configAfterJSON, metadataJSON []byte

	err := repository.NewRollbackManagerSQL(rm.db).GetConfigSnapshotRow(ctx, snapshotID).Scan(
		&snapshot.ID, &snapshot.CommandID, &snapshot.AgentID,
		&snapshot.SnapshotType, &snapshot.ResourceID, &snapshot.ResourceName,
		&configBeforeJSON, &configAfterJSON, &snapshot.RollbackStatus,
		&snapshot.CreatedAt, &snapshot.AppliedAt, &snapshot.RolledBackAt,
		&snapshot.RollbackReason, &snapshot.RollbackError,
		&metadataJSON, &snapshot.CreatedByUserID,
		&snapshot.CreatedByUsername, &snapshot.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(configBeforeJSON, &snapshot.ConfigBefore); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config_before: %w", err)
	}

	if configAfterJSON != nil {
		if err := json.Unmarshal(configAfterJSON, &snapshot.ConfigAfter); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config_after: %w", err)
		}
	}

	if err := json.Unmarshal(metadataJSON, &snapshot.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	// Cache in memory
	rm.mu.Lock()
	rm.snapshots[snapshot.ID] = &snapshot
	rm.mu.Unlock()

	return &snapshot, nil
}

// ============================================================================
// EXECUTE WITH ROLLBACK WRAPPER
// ============================================================================

// ExecuteWithRollback executes a command with automatic rollback on failure
func (rm *RollbackManager) ExecuteWithRollback(
	ctx context.Context,
	commandID uuid.UUID,
	agentID string,
	snapshotType SnapshotType,
	resourceID string,
	configBefore map[string]interface{},
	userID string,
	username string,
	executeFunc func() error,
) error {
	// Create snapshot before execution
	snapshot, err := rm.CreateSnapshot(
		ctx,
		commandID,
		agentID,
		snapshotType,
		resourceID,
		configBefore,
		userID,
		username,
	)
	if err != nil {
		return fmt.Errorf("failed to create snapshot: %w", err)
	}

	// Execute command
	executeErr := executeFunc()

	// If execution succeeded, mark snapshot as applied
	if executeErr == nil {
		if err := rm.MarkSnapshotApplied(ctx, snapshot.ID); err != nil {
			logger.Info("[RollbackManager] Warning: failed to mark snapshot as applied: %v", err)
		}
		return nil
	}

	// Execution failed - perform rollback
	logger.Info("[RollbackManager] Command execution failed, initiating rollback: %v", executeErr)

	rollbackErr := rm.Rollback(ctx, snapshot.ID, fmt.Sprintf("command failed: %s", executeErr.Error()))
	if rollbackErr != nil {
		return fmt.Errorf("command failed: %w, rollback also failed: %v", executeErr, rollbackErr)
	}

	return fmt.Errorf("command failed and rolled back: %w", executeErr)
}
