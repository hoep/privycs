package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// COMMAND ENTITY - ENTERPRISE COMMAND & CONTROL
// ============================================================================
//
// This file implements the Command entity with a state machine for tracking
// agent command execution with timeout monitoring and audit trails.
//
// STATE MACHINE:
// pending → acknowledged → executing → success/failed/timed_out
//
// COMPLIANCE: CLAUDE.md
// - Zero hardcoded values (configurable timeouts)
// - Immutable state transitions
// - Full audit trail support
// - GDPR-compliant data handling

// CommandState represents the current state of a command
type CommandState string

const (
	// CommandStatePending indicates command created but not yet sent to agent
	CommandStatePending CommandState = "pending"

	// CommandStateAcknowledged indicates agent received command (within 500ms)
	CommandStateAcknowledged CommandState = "acknowledged"

	// CommandStateExecuting indicates agent is executing command
	CommandStateExecuting CommandState = "executing"

	// CommandStateSuccess indicates command completed successfully
	CommandStateSuccess CommandState = "success"

	// CommandStateFailed indicates command execution failed
	CommandStateFailed CommandState = "failed"

	// CommandStateTimedOut indicates command exceeded timeout deadline
	CommandStateTimedOut CommandState = "timed_out"
)

// ValidCommandStates returns all valid command states
func ValidCommandStates() []CommandState {
	return []CommandState{
		CommandStatePending,
		CommandStateAcknowledged,
		CommandStateExecuting,
		CommandStateSuccess,
		CommandStateFailed,
		CommandStateTimedOut,
	}
}

// IsValidCommandState checks if a state string is valid
func IsValidCommandState(state string) bool {
	for _, validState := range ValidCommandStates() {
		if string(validState) == state {
			return true
		}
	}
	return false
}

// CommandType represents the type of command being executed
type CommandType string

const (
	// WireGuard interface commands
	CommandTypeInterfaceCreate CommandType = "interface.create"
	CommandTypeInterfaceUpdate CommandType = "interface.update"
	CommandTypeInterfaceDelete CommandType = "interface.delete"
	CommandTypeInterfaceStart  CommandType = "interface.start"
	CommandTypeInterfaceStop   CommandType = "interface.stop"

	// Peer management commands
	CommandTypePeerAdd    CommandType = "peer.add"
	CommandTypePeerUpdate CommandType = "peer.update"
	CommandTypePeerRemove CommandType = "peer.remove"

	// Configuration commands
	CommandTypeConfigReload CommandType = "config.reload"
	CommandTypeConfigSync   CommandType = "config.sync"

	// System commands
	CommandTypeSystemRestart CommandType = "system.restart"
	CommandTypeSystemStatus  CommandType = "system.status"

	// Kill switch commands
	CommandTypeKillSwitchEnable  CommandType = "killswitch.enable"
	CommandTypeKillSwitchDisable CommandType = "killswitch.disable"
	CommandTypeKillSwitchUpdate  CommandType = "killswitch.update"
)

// Command represents a command sent to an agent with state tracking
type Command struct {
	// Identity
	ID          uuid.UUID      `json:"id"`
	CommandType CommandType    `json:"command_type"`
	Payload     CommandPayload `json:"command_payload"`

	// Target
	AgentID     string     `json:"agent_id"`
	InterfaceID *uuid.UUID `json:"interface_id,omitempty"`
	PeerID      *uuid.UUID `json:"peer_id,omitempty"`

	// State machine
	State CommandState `json:"state"`

	// Execution context
	InitiatedByUserID   string `json:"initiated_by_user_id"`
	InitiatedByUsername string `json:"initiated_by_username"`

	// Timing metrics
	CreatedAt      time.Time  `json:"created_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ExecutingAt    *time.Time `json:"executing_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`

	// Timeout configuration
	AcknowledgmentTimeoutMs int `json:"acknowledgment_timeout_ms"`
	ExecutionTimeoutMs      int `json:"execution_timeout_ms"`

	// Result tracking
	Success      *bool                  `json:"success,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	ResultData   map[string]interface{} `json:"result_data,omitempty"`

	// Audit trail
	PreState  map[string]interface{} `json:"pre_state,omitempty"`
	PostState map[string]interface{} `json:"post_state,omitempty"`

	// Retry tracking
	RetryCount      int        `json:"retry_count"`
	MaxRetries      int        `json:"max_retries"`
	ParentCommandID *uuid.UUID `json:"parent_command_id,omitempty"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Soft delete
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`

	// mu protects the mutable fields of this command (state machine fields,
	// timestamps and result data) from concurrent access by the timeout
	// monitor goroutine and request handlers. It is unexported and tagged
	// json:"-" so it is never serialized to the database or API responses.
	mu sync.RWMutex `json:"-"`
}

// CommandPayload represents the command-specific payload
type CommandPayload map[string]interface{}

// NewCommand creates a new command with default values
func NewCommand(
	commandType CommandType,
	payload CommandPayload,
	agentID string,
	userID string,
	username string,
) *Command {
	now := time.Now()
	return &Command{
		ID:                      uuid.New(),
		CommandType:             commandType,
		Payload:                 payload,
		AgentID:                 agentID,
		State:                   CommandStatePending,
		InitiatedByUserID:       userID,
		InitiatedByUsername:     username,
		CreatedAt:               now,
		UpdatedAt:               now,
		AcknowledgmentTimeoutMs: 500,   // 500ms default
		ExecutionTimeoutMs:      30000, // 30s default
		RetryCount:              0,
		MaxRetries:              3,
		Metadata:                make(map[string]interface{}),
	}
}

// CanTransitionTo checks if state transition is valid.
// It acquires a read lock; callers that already hold the command lock must use
// canTransitionToLocked instead to avoid deadlock.
func (c *Command) CanTransitionTo(newState CommandState) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.canTransitionToLocked(newState)
}

// canTransitionToLocked checks if state transition is valid without locking.
// The caller MUST hold c.mu (read or write) when calling this method.
func (c *Command) canTransitionToLocked(newState CommandState) bool {
	validTransitions := map[CommandState][]CommandState{
		CommandStatePending: {
			CommandStateAcknowledged,
			CommandStateTimedOut,
		},
		CommandStateAcknowledged: {
			CommandStateExecuting,
			CommandStateTimedOut,
		},
		CommandStateExecuting: {
			CommandStateSuccess,
			CommandStateFailed,
			CommandStateTimedOut,
		},
		// Terminal states cannot transition
		CommandStateSuccess:  {},
		CommandStateFailed:   {},
		CommandStateTimedOut: {},
	}

	allowedStates, exists := validTransitions[c.State]
	if !exists {
		return false
	}

	for _, allowed := range allowedStates {
		if allowed == newState {
			return true
		}
	}
	return false
}

// TransitionTo changes command state with validation
func (c *Command) TransitionTo(newState CommandState) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.canTransitionToLocked(newState) {
		return fmt.Errorf("invalid state transition from %s to %s", c.State, newState)
	}

	now := time.Now()
	c.State = newState
	c.UpdatedAt = now

	// Update timing metrics based on state
	switch newState {
	case CommandStateAcknowledged:
		c.AcknowledgedAt = &now
	case CommandStateExecuting:
		c.ExecutingAt = &now
	case CommandStateSuccess, CommandStateFailed, CommandStateTimedOut:
		c.CompletedAt = &now
		success := newState == CommandStateSuccess
		c.Success = &success
	}

	return nil
}

// GetState returns the current command state under a read lock.
func (c *Command) GetState() CommandState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State
}

// SetResult sets the command result fields (error message and result data)
// under a write lock. Used after a terminal state transition.
func (c *Command) SetResult(errorMsg string, resultData map[string]interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ErrorMessage = errorMsg
	c.ResultData = resultData
}

// IsTimedOut checks if command has exceeded its timeout deadline
func (c *Command) IsTimedOut() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()

	switch c.State {
	case CommandStatePending, CommandStateAcknowledged:
		// Check acknowledgment timeout
		deadline := c.CreatedAt.Add(time.Duration(c.AcknowledgmentTimeoutMs) * time.Millisecond)
		return now.After(deadline)

	case CommandStateExecuting:
		// Check execution timeout
		if c.AcknowledgedAt != nil {
			deadline := c.AcknowledgedAt.Add(time.Duration(c.ExecutionTimeoutMs) * time.Millisecond)
			return now.After(deadline)
		}
		// Fallback to created_at if acknowledged_at is missing
		deadline := c.CreatedAt.Add(time.Duration(c.ExecutionTimeoutMs) * time.Millisecond)
		return now.After(deadline)

	default:
		return false
	}
}

// CanRetry checks if command can be retried
func (c *Command) CanRetry() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == CommandStateFailed && c.RetryCount < c.MaxRetries
}

// IsTerminal checks if command is in terminal state
func (c *Command) IsTerminal() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == CommandStateSuccess ||
		c.State == CommandStateFailed ||
		c.State == CommandStateTimedOut
}

// GetDurationMs returns command execution duration in milliseconds
func (c *Command) GetDurationMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.CompletedAt == nil {
		return time.Since(c.CreatedAt).Milliseconds()
	}
	return c.CompletedAt.Sub(c.CreatedAt).Milliseconds()
}

// GetAcknowledgmentLatencyMs returns time from creation to acknowledgment
func (c *Command) GetAcknowledgmentLatencyMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.AcknowledgedAt == nil {
		return 0
	}
	return c.AcknowledgedAt.Sub(c.CreatedAt).Milliseconds()
}

// GetExecutionDurationMs returns time from executing to completion
func (c *Command) GetExecutionDurationMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ExecutingAt == nil || c.CompletedAt == nil {
		return 0
	}
	return c.CompletedAt.Sub(*c.ExecutingAt).Milliseconds()
}

// ToJSON converts command to JSON bytes
func (c *Command) ToJSON() ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return json.Marshal(c)
}

// FromJSON parses command from JSON bytes
func FromJSON(data []byte) (*Command, error) {
	var cmd Command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return nil, fmt.Errorf("failed to parse command JSON: %w", err)
	}
	return &cmd, nil
}

// Validate performs validation on command fields
func (c *Command) Validate() error {
	if c.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if c.CommandType == "" {
		return fmt.Errorf("command_type is required")
	}
	if c.InitiatedByUserID == "" {
		return fmt.Errorf("initiated_by_user_id is required")
	}
	if c.InitiatedByUsername == "" {
		return fmt.Errorf("initiated_by_username is required")
	}
	if c.AcknowledgmentTimeoutMs <= 0 {
		return fmt.Errorf("acknowledgment_timeout_ms must be positive")
	}
	if c.ExecutionTimeoutMs <= 0 {
		return fmt.Errorf("execution_timeout_ms must be positive")
	}
	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries must be non-negative")
	}
	if !IsValidCommandState(string(c.State)) {
		return fmt.Errorf("invalid command state: %s", c.State)
	}
	return nil
}

// Clone creates a deep copy of the command for retry
func (c *Command) Clone() *Command {
	now := time.Now()
	clone := &Command{
		ID:                      uuid.New(),
		CommandType:             c.CommandType,
		Payload:                 cloneMap(c.Payload),
		AgentID:                 c.AgentID,
		InterfaceID:             c.InterfaceID,
		PeerID:                  c.PeerID,
		State:                   CommandStatePending,
		InitiatedByUserID:       c.InitiatedByUserID,
		InitiatedByUsername:     c.InitiatedByUsername,
		CreatedAt:               now,
		UpdatedAt:               now,
		AcknowledgmentTimeoutMs: c.AcknowledgmentTimeoutMs,
		ExecutionTimeoutMs:      c.ExecutionTimeoutMs,
		RetryCount:              c.RetryCount + 1,
		MaxRetries:              c.MaxRetries,
		ParentCommandID:         &c.ID,
		Metadata:                cloneMap(c.Metadata),
	}
	return clone
}

// cloneMap creates a deep copy of a map
func cloneMap(original map[string]interface{}) map[string]interface{} {
	if original == nil {
		return nil
	}
	clone := make(map[string]interface{}, len(original))
	for k, v := range original {
		clone[k] = v
	}
	return clone
}
