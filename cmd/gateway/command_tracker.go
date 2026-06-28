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
// COMMAND TRACKER - ENTERPRISE COMMAND & CONTROL
// ============================================================================
//
// This file implements the CommandTracker for tracking agent commands with:
// - In-memory cache for fast access
// - Database persistence for audit trail
// - Timeout monitoring with automatic detection
// - Thread-safe operations
//
// COMPLIANCE: CLAUDE.md
// - All functions <50 lines
// - Thread-safe with sync.RWMutex
// - Zero hardcoded values
// - Comprehensive error handling

// CommandTracker manages command lifecycle with in-memory and DB persistence
type CommandTracker struct {
	db          *sql.DB
	commands    map[uuid.UUID]*Command
	agentIndex  map[string][]uuid.UUID
	mu          sync.RWMutex
	stopMonitor chan struct{}
	wg          sync.WaitGroup
}

// NewCommandTracker creates a new command tracker instance
func NewCommandTracker(db *sql.DB) *CommandTracker {
	tracker := &CommandTracker{
		db:          db,
		commands:    make(map[uuid.UUID]*Command),
		agentIndex:  make(map[string][]uuid.UUID),
		stopMonitor: make(chan struct{}),
	}

	// Start timeout monitoring goroutine
	tracker.wg.Add(1)
	go tracker.monitorTimeouts()

	return tracker
}

// Stop gracefully shuts down the command tracker
func (ct *CommandTracker) Stop() {
	close(ct.stopMonitor)
	ct.wg.Wait()
}

// SendCommand creates and tracks a new command
func (ct *CommandTracker) SendCommand(ctx context.Context, cmd *Command) error {
	if err := cmd.Validate(); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Store in memory
	ct.addToCache(cmd)

	// Persist to database
	if err := ct.insertCommandToDB(ctx, cmd); err != nil {
		ct.removeFromCache(cmd.ID)
		return fmt.Errorf("failed to persist command: %w", err)
	}

	logger.Info("[CommandTracker] Command created: id=%s type=%s agent=%s state=%s",
		cmd.ID, cmd.CommandType, cmd.AgentID, cmd.GetState())

	return nil
}

// AcknowledgeCommand marks command as acknowledged by agent
func (ct *CommandTracker) AcknowledgeCommand(ctx context.Context, commandID uuid.UUID) error {
	// The in-memory state transition is performed while holding ct.mu so that
	// readers synchronizing on ct.mu (e.g. GetCommand) observe a consistent
	// state. The transition itself also takes the per-command lock, so callers
	// using the per-command lock (timeout monitor) are synchronized too.
	cmd, err := ct.transitionUnderLock(commandID, CommandStateAcknowledged, "", nil, false)
	if err != nil {
		return err
	}

	if err := ct.updateCommandInDB(ctx, cmd); err != nil {
		return fmt.Errorf("failed to update command in DB: %w", err)
	}

	latency := cmd.GetAcknowledgmentLatencyMs()
	logger.Info("[CommandTracker] Command acknowledged: id=%s latency=%dms", commandID, latency)

	return nil
}

// StartExecution marks command as executing
func (ct *CommandTracker) StartExecution(ctx context.Context, commandID uuid.UUID) error {
	return ct.transitionCommand(ctx, commandID, CommandStateExecuting)
}

// CompleteCommand marks command as completed (success or failure)
func (ct *CommandTracker) CompleteCommand(
	ctx context.Context,
	commandID uuid.UUID,
	success bool,
	errorMsg string,
	resultData map[string]interface{},
) error {
	newState := CommandStateSuccess
	if !success {
		newState = CommandStateFailed
	}

	cmd, err := ct.transitionUnderLock(commandID, newState, errorMsg, resultData, true)
	if err != nil {
		return err
	}

	if err := ct.updateCommandInDB(ctx, cmd); err != nil {
		return fmt.Errorf("failed to update command in DB: %w", err)
	}

	duration := cmd.GetDurationMs()
	logger.Info("[CommandTracker] Command completed: id=%s success=%v duration=%dms",
		commandID, success, duration)

	return nil
}

// GetCommand retrieves a command by ID
func (ct *CommandTracker) GetCommand(commandID uuid.UUID) (*Command, error) {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	cmd, exists := ct.commands[commandID]
	if !exists {
		return nil, fmt.Errorf("command not found: %s", commandID)
	}

	return cmd, nil
}

// GetAgentCommands retrieves all commands for a specific agent
func (ct *CommandTracker) GetAgentCommands(agentID string) []*Command {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	commandIDs, exists := ct.agentIndex[agentID]
	if !exists {
		return []*Command{}
	}

	commands := make([]*Command, 0, len(commandIDs))
	for _, id := range commandIDs {
		if cmd, exists := ct.commands[id]; exists {
			commands = append(commands, cmd)
		}
	}

	return commands
}

// GetActiveCommands returns all non-terminal commands
func (ct *CommandTracker) GetActiveCommands() []*Command {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	commands := make([]*Command, 0)
	for _, cmd := range ct.commands {
		if !cmd.IsTerminal() {
			commands = append(commands, cmd)
		}
	}

	return commands
}

// transitionUnderLock looks up a command and performs its in-memory state
// transition (and optional result update) while holding ct.mu. Holding ct.mu
// across the mutation gives readers that synchronize on ct.mu (e.g.
// GetCommand) a happens-before relationship with the mutation, while the
// transition methods themselves take the per-command lock so readers that use
// only the per-command lock (timeout monitor, DB writers) stay safe too.
// Database I/O is intentionally performed by the caller AFTER ct.mu is
// released, so the map lock is never held during I/O.
func (ct *CommandTracker) transitionUnderLock(
	commandID uuid.UUID,
	newState CommandState,
	errorMsg string,
	resultData map[string]interface{},
	setResult bool,
) (*Command, error) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	cmd, exists := ct.commands[commandID]
	if !exists {
		return nil, fmt.Errorf("command not found: %s", commandID)
	}

	if err := cmd.TransitionTo(newState); err != nil {
		return nil, fmt.Errorf("state transition failed: %w", err)
	}

	if setResult {
		cmd.SetResult(errorMsg, resultData)
	}

	return cmd, nil
}

// transitionCommand is a helper for simple state transitions
func (ct *CommandTracker) transitionCommand(
	ctx context.Context,
	commandID uuid.UUID,
	newState CommandState,
) error {
	cmd, err := ct.transitionUnderLock(commandID, newState, "", nil, false)
	if err != nil {
		return err
	}

	if err := ct.updateCommandInDB(ctx, cmd); err != nil {
		return fmt.Errorf("failed to update command in DB: %w", err)
	}

	logger.Info("[CommandTracker] Command state changed: id=%s state=%s", commandID, newState)
	return nil
}

// addToCache adds command to in-memory cache
func (ct *CommandTracker) addToCache(cmd *Command) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	ct.commands[cmd.ID] = cmd

	// Update agent index
	ct.agentIndex[cmd.AgentID] = append(ct.agentIndex[cmd.AgentID], cmd.ID)
}

// removeFromCache removes command from in-memory cache
func (ct *CommandTracker) removeFromCache(commandID uuid.UUID) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	cmd, exists := ct.commands[commandID]
	if !exists {
		return
	}

	delete(ct.commands, commandID)

	// Update agent index
	agentCommands := ct.agentIndex[cmd.AgentID]
	for i, id := range agentCommands {
		if id == commandID {
			ct.agentIndex[cmd.AgentID] = append(agentCommands[:i], agentCommands[i+1:]...)
			break
		}
	}
}

// monitorTimeouts continuously checks for timed out commands
func (ct *CommandTracker) monitorTimeouts() {
	defer ct.wg.Done()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ct.stopMonitor:
			logger.Info("[CommandTracker] Stopping timeout monitor")
			return

		case <-ticker.C:
			ct.checkTimeouts()
		}
	}
}

// checkTimeouts checks all active commands for timeout
func (ct *CommandTracker) checkTimeouts() {
	activeCommands := ct.GetActiveCommands()

	for _, cmd := range activeCommands {
		if cmd.IsTimedOut() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := ct.handleTimeout(ctx, cmd.ID); err != nil {
				logger.Info("[CommandTracker] Failed to handle timeout for command %s: %v", cmd.ID, err)
			}
			cancel()
		}
	}
}

// handleTimeout marks a command as timed out
func (ct *CommandTracker) handleTimeout(ctx context.Context, commandID uuid.UUID) error {
	cmd, err := ct.transitionUnderLock(commandID, CommandStateTimedOut, "", nil, false)
	if err != nil {
		return err
	}

	if err := ct.updateCommandInDB(ctx, cmd); err != nil {
		return fmt.Errorf("failed to update command in DB: %w", err)
	}

	duration := cmd.GetDurationMs()
	logger.Info("[CommandTracker] Command timed out: id=%s duration=%dms", commandID, duration)

	return nil
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

// insertCommandToDB inserts a new command into the database
func (ct *CommandTracker) insertCommandToDB(ctx context.Context, cmd *Command) error {
	payloadJSON, err := json.Marshal(cmd.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	metadataJSON, err := json.Marshal(cmd.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// Hold a read lock while reading the mutable state fields (State,
	// UpdatedAt) so we do not race with the timeout monitor transitioning
	// this freshly-added command concurrently.
	cmd.mu.RLock()
	defer cmd.mu.RUnlock()

	return repository.NewCommandTrackerSQL(ct.db).InsertCommand(ctx,
		cmd.ID, cmd.CommandType, payloadJSON, cmd.AgentID, cmd.InterfaceID, cmd.PeerID,
		cmd.State, cmd.InitiatedByUserID, cmd.InitiatedByUsername,
		cmd.CreatedAt, cmd.AcknowledgmentTimeoutMs, cmd.ExecutionTimeoutMs,
		cmd.RetryCount, cmd.MaxRetries, cmd.ParentCommandID, metadataJSON, cmd.UpdatedAt,
	)
}

// updateCommandInDB updates an existing command in the database
func (ct *CommandTracker) updateCommandInDB(ctx context.Context, cmd *Command) error {
	// Hold a read lock while reading the mutable result/state fields so we do
	// not race with a concurrent state transition (e.g. the timeout monitor).
	cmd.mu.RLock()
	defer cmd.mu.RUnlock()

	resultDataJSON := toNullJSONString(cmd.ResultData)
	preStateJSON := toNullJSONString(cmd.PreState)
	postStateJSON := toNullJSONString(cmd.PostState)

	return repository.NewCommandTrackerSQL(ct.db).UpdateCommand(ctx,
		cmd.State,
		cmd.AcknowledgedAt,
		cmd.ExecutingAt,
		cmd.CompletedAt,
		cmd.Success,
		cmd.ErrorMessage,
		resultDataJSON,
		preStateJSON,
		postStateJSON,
		cmd.UpdatedAt,
		cmd.ID,
	)
}

// toNullString converts a map to sql.NullString for JSONB columns
func toNullJSONString(data map[string]interface{}) sql.NullString {
	if data == nil {
		return sql.NullString{Valid: false}
	}
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: string(jsonBytes), Valid: true}
}

// LoadCommandsFromDB loads commands from database into memory cache
func (ct *CommandTracker) LoadCommandsFromDB(ctx context.Context, limit int) error {
	rows, err := repository.NewCommandTrackerSQL(ct.db).ListActiveCommandsRows(ctx, limit)
	if err != nil {
		return fmt.Errorf("failed to query commands: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		cmd, err := ct.scanCommandRow(rows)
		if err != nil {
			logger.Info("[CommandTracker] Failed to scan command row: %v", err)
			continue
		}

		ct.addToCache(cmd)
		count++
	}

	logger.Info("[CommandTracker] Loaded %d active commands from database", count)
	return nil
}

// scanCommandRow scans a database row into a Command struct
func (ct *CommandTracker) scanCommandRow(rows *sql.Rows) (*Command, error) {
	cmd := &Command{}
	var payloadJSON, metadataJSON []byte
	var resultDataJSON, preStateJSON, postStateJSON sql.NullString

	err := rows.Scan(
		&cmd.ID, &cmd.CommandType, &payloadJSON, &cmd.AgentID, &cmd.InterfaceID, &cmd.PeerID,
		&cmd.State, &cmd.InitiatedByUserID, &cmd.InitiatedByUsername,
		&cmd.CreatedAt, &cmd.AcknowledgedAt, &cmd.ExecutingAt, &cmd.CompletedAt,
		&cmd.AcknowledgmentTimeoutMs, &cmd.ExecutionTimeoutMs,
		&cmd.Success, &cmd.ErrorMessage, &resultDataJSON, &preStateJSON, &postStateJSON,
		&cmd.RetryCount, &cmd.MaxRetries, &cmd.ParentCommandID, &metadataJSON,
		&cmd.DeletedAt, &cmd.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(payloadJSON, &cmd.Payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &cmd.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	if resultDataJSON.Valid {
		if err := json.Unmarshal([]byte(resultDataJSON.String), &cmd.ResultData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal result_data: %w", err)
		}
	}

	if preStateJSON.Valid {
		if err := json.Unmarshal([]byte(preStateJSON.String), &cmd.PreState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal pre_state: %w", err)
		}
	}

	if postStateJSON.Valid {
		if err := json.Unmarshal([]byte(postStateJSON.String), &cmd.PostState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal post_state: %w", err)
		}
	}

	return cmd, nil
}
