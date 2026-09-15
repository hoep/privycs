package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// COMMAND ENTITY UNIT TESTS
// ============================================================================
//
// Comprehensive test suite for Command entity with state machine validation.
//
// COVERAGE TARGET: 90%+
// TEST AREAS:
// - State machine transitions
// - Validation logic
// - Timeout detection
// - Retry logic
// - Helper functions

// TestNewCommand tests command creation with defaults
func TestNewCommand(t *testing.T) {
	cmd := NewCommand(
		CommandTypeInterfaceCreate,
		CommandPayload{"test": "value"},
		"agent-001",
		"user-123",
		"test@example.com",
	)

	if cmd.ID == uuid.Nil {
		t.Error("Expected non-nil UUID")
	}
	if cmd.CommandType != CommandTypeInterfaceCreate {
		t.Errorf("Expected CommandTypeInterfaceCreate, got %s", cmd.CommandType)
	}
	if cmd.AgentID != "agent-001" {
		t.Errorf("Expected agent-001, got %s", cmd.AgentID)
	}
	if cmd.InitiatedByUserID != "user-123" {
		t.Errorf("Expected user-123, got %s", cmd.InitiatedByUserID)
	}
	if cmd.State != CommandStatePending {
		t.Errorf("Expected pending state, got %s", cmd.State)
	}
	if cmd.AcknowledgmentTimeoutMs != DefaultAcknowledgmentTimeoutMs {
		t.Errorf("Expected %dms ack timeout, got %d",
			DefaultAcknowledgmentTimeoutMs, cmd.AcknowledgmentTimeoutMs)
	}
	// The execution timeout is per command type, not a flat 30s: interface.create
	// tears down both the wg-quick and awg-quick variants and brings the
	// interface back up, which does not fit in 30s.
	if cmd.ExecutionTimeoutMs != ExecutionTimeoutMsFor(CommandTypeInterfaceCreate) {
		t.Errorf("Expected %dms exec timeout for %s, got %d",
			ExecutionTimeoutMsFor(CommandTypeInterfaceCreate),
			CommandTypeInterfaceCreate, cmd.ExecutionTimeoutMs)
	}
	if cmd.MaxRetries != 3 {
		t.Errorf("Expected 3 max retries, got %d", cmd.MaxRetries)
	}
}

// TestCommandStateTransitions tests valid state transitions
func TestCommandStateTransitions(t *testing.T) {
	tests := []struct {
		name     string
		from     CommandState
		to       CommandState
		shouldOK bool
	}{
		{"pending to acknowledged", CommandStatePending, CommandStateAcknowledged, true},
		{"pending to timed_out", CommandStatePending, CommandStateTimedOut, true},
		{"acknowledged to executing", CommandStateAcknowledged, CommandStateExecuting, true},
		{"acknowledged to timed_out", CommandStateAcknowledged, CommandStateTimedOut, true},
		{"executing to success", CommandStateExecuting, CommandStateSuccess, true},
		{"executing to failed", CommandStateExecuting, CommandStateFailed, true},
		{"executing to timed_out", CommandStateExecuting, CommandStateTimedOut, true},
		// Forward skips are ALLOWED. These two used to be expected failures, and
		// that expectation was the bug: the agent's three progress reports are
		// applied by four parallel queue workers, so "executing" can be applied
		// before "ack" and a completion before either. Refusing the skip is what
		// filed a peer.add the agent confirmed in 5ms as timed out 60s later.
		{"pending to executing (ack applied later)", CommandStatePending, CommandStateExecuting, true},
		{"pending to success (only the outcome arrived first)", CommandStatePending, CommandStateSuccess, true},
		{"acknowledged to success (start applied later)", CommandStateAcknowledged, CommandStateSuccess, true},
		// Backwards and terminal-to-terminal stay refused: that is the invariant.
		{"executing to acknowledged", CommandStateExecuting, CommandStateAcknowledged, false},
		{"executing to pending", CommandStateExecuting, CommandStatePending, false},
		{"success to failed", CommandStateSuccess, CommandStateFailed, false},
		{"failed to success", CommandStateFailed, CommandStateSuccess, false},
		{"timed_out to success", CommandStateTimedOut, CommandStateSuccess, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &Command{State: tt.from}
			canTransition := cmd.CanTransitionTo(tt.to)
			if canTransition != tt.shouldOK {
				t.Errorf("Transition %s->%s: expected %v, got %v",
					tt.from, tt.to, tt.shouldOK, canTransition)
			}
		})
	}
}

// TestCommandTransitionToSuccess tests successful state transition
func TestCommandTransitionToSuccess(t *testing.T) {
	cmd := &Command{
		State:     CommandStatePending,
		CreatedAt: time.Now(),
	}

	// Transition to acknowledged
	err := cmd.TransitionTo(CommandStateAcknowledged)
	if err != nil {
		t.Fatalf("Failed to transition to acknowledged: %v", err)
	}
	if cmd.State != CommandStateAcknowledged {
		t.Errorf("Expected acknowledged state, got %s", cmd.State)
	}
	if cmd.AcknowledgedAt == nil {
		t.Error("AcknowledgedAt should be set")
	}

	// Transition to executing
	err = cmd.TransitionTo(CommandStateExecuting)
	if err != nil {
		t.Fatalf("Failed to transition to executing: %v", err)
	}
	if cmd.ExecutingAt == nil {
		t.Error("ExecutingAt should be set")
	}

	// Transition to success
	err = cmd.TransitionTo(CommandStateSuccess)
	if err != nil {
		t.Fatalf("Failed to transition to success: %v", err)
	}
	if cmd.CompletedAt == nil {
		t.Error("CompletedAt should be set")
	}
	if cmd.Success == nil || *cmd.Success != true {
		t.Error("Success should be true")
	}
}

// TestCommandTransitionToInvalid tests invalid state transition.
//
// The invalid transition is OUT OF A TERMINAL STATE, not a forward skip:
// pending -> success is now legitimate (the agent's outcome report can be applied
// before its ack and start reports), while an outcome that contradicts a recorded
// one must still be refused so a second report cannot overwrite the first.
func TestCommandTransitionToInvalid(t *testing.T) {
	cmd := &Command{State: CommandStateSuccess}

	if err := cmd.TransitionTo(CommandStateFailed); err == nil {
		t.Error("Expected error transitioning out of the terminal state success")
	}

	cmd2 := &Command{State: CommandStateSuccess}
	if err := cmd2.TransitionTo(CommandStateTimedOut); err == nil {
		t.Error("Expected error: a timeout must not overwrite a recorded completion")
	}
}

// TestIsTimedOut tests timeout detection
func TestIsTimedOut(t *testing.T) {
	// Test pending command timeout (500ms)
	cmd := &Command{
		State:                   CommandStatePending,
		CreatedAt:               time.Now().Add(-600 * time.Millisecond),
		AcknowledgmentTimeoutMs: 500,
	}
	if !cmd.IsTimedOut() {
		t.Error("Pending command should be timed out after 600ms")
	}

	// Test pending command not timed out
	cmd2 := &Command{
		State:                   CommandStatePending,
		CreatedAt:               time.Now().Add(-400 * time.Millisecond),
		AcknowledgmentTimeoutMs: 500,
	}
	if cmd2.IsTimedOut() {
		t.Error("Pending command should not be timed out after 400ms")
	}

	// Test executing command timeout (30s)
	now := time.Now()
	ackTime := now.Add(-31 * time.Second)
	cmd3 := &Command{
		State:              CommandStateExecuting,
		CreatedAt:          now.Add(-32 * time.Second),
		AcknowledgedAt:     &ackTime,
		ExecutionTimeoutMs: 30000,
	}
	if !cmd3.IsTimedOut() {
		t.Error("Executing command should be timed out after 31s")
	}

	// Test success command not timed out
	cmd4 := &Command{
		State:     CommandStateSuccess,
		CreatedAt: time.Now().Add(-1 * time.Hour),
	}
	if cmd4.IsTimedOut() {
		t.Error("Success command should never be timed out")
	}
}

// TestCanRetry tests retry logic
func TestCanRetry(t *testing.T) {
	// Failed command with retries remaining
	cmd := &Command{
		State:      CommandStateFailed,
		RetryCount: 1,
		MaxRetries: 3,
	}
	if !cmd.CanRetry() {
		t.Error("Failed command with retries remaining should be retryable")
	}

	// Failed command with max retries reached
	cmd2 := &Command{
		State:      CommandStateFailed,
		RetryCount: 3,
		MaxRetries: 3,
	}
	if cmd2.CanRetry() {
		t.Error("Failed command with max retries should not be retryable")
	}

	// Success command
	cmd3 := &Command{
		State:      CommandStateSuccess,
		RetryCount: 0,
		MaxRetries: 3,
	}
	if cmd3.CanRetry() {
		t.Error("Success command should not be retryable")
	}
}

// TestCommandStateIsTerminal tests command state terminal detection
func TestCommandStateIsTerminal(t *testing.T) {
	tests := []struct {
		state      CommandState
		isTerminal bool
	}{
		{CommandStatePending, false},
		{CommandStateAcknowledged, false},
		{CommandStateExecuting, false},
		{CommandStateSuccess, true},
		{CommandStateFailed, true},
		{CommandStateTimedOut, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			cmd := &Command{State: tt.state}
			if cmd.IsTerminal() != tt.isTerminal {
				t.Errorf("State %s: expected terminal=%v, got %v",
					tt.state, tt.isTerminal, cmd.IsTerminal())
			}
		})
	}
}

// TestGetDurationMs tests duration calculation
func TestGetDurationMs(t *testing.T) {
	now := time.Now()
	completed := now.Add(500 * time.Millisecond)

	cmd := &Command{
		CreatedAt:   now,
		CompletedAt: &completed,
	}

	duration := cmd.GetDurationMs()
	if duration < 400 || duration > 600 {
		t.Errorf("Expected ~500ms, got %dms", duration)
	}

	// Test incomplete command
	cmd2 := &Command{
		CreatedAt: now.Add(-100 * time.Millisecond),
	}
	duration2 := cmd2.GetDurationMs()
	if duration2 < 50 || duration2 > 150 {
		t.Errorf("Expected ~100ms for incomplete command, got %dms", duration2)
	}
}

// TestGetAcknowledgmentLatencyMs tests ack latency calculation
func TestGetAcknowledgmentLatencyMs(t *testing.T) {
	now := time.Now()
	ackTime := now.Add(200 * time.Millisecond)

	cmd := &Command{
		CreatedAt:      now,
		AcknowledgedAt: &ackTime,
	}

	latency := cmd.GetAcknowledgmentLatencyMs()
	if latency < 150 || latency > 250 {
		t.Errorf("Expected ~200ms latency, got %dms", latency)
	}

	// Test unacknowledged command
	cmd2 := &Command{CreatedAt: now}
	latency2 := cmd2.GetAcknowledgmentLatencyMs()
	if latency2 != 0 {
		t.Errorf("Expected 0ms for unacknowledged command, got %dms", latency2)
	}
}

// TestGetExecutionDurationMs tests execution duration calculation
func TestGetExecutionDurationMs(t *testing.T) {
	now := time.Now()
	execTime := now.Add(100 * time.Millisecond)
	completedTime := now.Add(1100 * time.Millisecond)

	cmd := &Command{
		ExecutingAt: &execTime,
		CompletedAt: &completedTime,
	}

	duration := cmd.GetExecutionDurationMs()
	if duration < 900 || duration > 1100 {
		t.Errorf("Expected ~1000ms execution duration, got %dms", duration)
	}
}

// TestCommandValidate tests validation logic
func TestCommandValidate(t *testing.T) {
	tests := []struct {
		name    string
		cmd     *Command
		wantErr bool
	}{
		{
			name: "Valid command",
			cmd: &Command{
				AgentID:                 "agent-001",
				CommandType:             CommandTypeInterfaceCreate,
				InitiatedByUserID:       "user-123",
				InitiatedByUsername:     "test@example.com",
				AcknowledgmentTimeoutMs: 500,
				ExecutionTimeoutMs:      30000,
				MaxRetries:              3,
				State:                   CommandStatePending,
			},
			wantErr: false,
		},
		{
			name: "Missing agent_id",
			cmd: &Command{
				CommandType:             CommandTypeInterfaceCreate,
				InitiatedByUserID:       "user-123",
				InitiatedByUsername:     "test@example.com",
				AcknowledgmentTimeoutMs: 500,
				ExecutionTimeoutMs:      30000,
				State:                   CommandStatePending,
			},
			wantErr: true,
		},
		{
			name: "Missing command_type",
			cmd: &Command{
				AgentID:                 "agent-001",
				InitiatedByUserID:       "user-123",
				InitiatedByUsername:     "test@example.com",
				AcknowledgmentTimeoutMs: 500,
				ExecutionTimeoutMs:      30000,
				State:                   CommandStatePending,
			},
			wantErr: true,
		},
		{
			name: "Missing user_id",
			cmd: &Command{
				AgentID:                 "agent-001",
				CommandType:             CommandTypeInterfaceCreate,
				InitiatedByUsername:     "test@example.com",
				AcknowledgmentTimeoutMs: 500,
				ExecutionTimeoutMs:      30000,
				State:                   CommandStatePending,
			},
			wantErr: true,
		},
		{
			name: "Invalid ack timeout",
			cmd: &Command{
				AgentID:                 "agent-001",
				CommandType:             CommandTypeInterfaceCreate,
				InitiatedByUserID:       "user-123",
				InitiatedByUsername:     "test@example.com",
				AcknowledgmentTimeoutMs: -1,
				ExecutionTimeoutMs:      30000,
				State:                   CommandStatePending,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cmd.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestCommandClone tests command cloning for retry
func TestCommandClone(t *testing.T) {
	original := &Command{
		CommandType:         CommandTypeInterfaceCreate,
		Payload:             CommandPayload{"key": "value"},
		AgentID:             "agent-001",
		InitiatedByUserID:   "user-123",
		InitiatedByUsername: "test@example.com",
		RetryCount:          1,
		MaxRetries:          3,
		Metadata:            map[string]interface{}{"meta": "data"},
	}

	clone := original.Clone()

	// Verify new ID
	if clone.ID == original.ID {
		t.Error("Clone should have different ID")
	}

	// Verify retry count incremented
	if clone.RetryCount != 2 {
		t.Errorf("Expected retry count 2, got %d", clone.RetryCount)
	}

	// Verify parent reference
	if clone.ParentCommandID == nil || *clone.ParentCommandID != original.ID {
		t.Error("Clone should reference parent command ID")
	}

	// Verify state reset
	if clone.State != CommandStatePending {
		t.Errorf("Clone should be pending, got %s", clone.State)
	}

	// Verify payload copied
	if clone.Payload["key"] != "value" {
		t.Error("Clone should have copied payload")
	}
}

// TestIsValidCommandState tests state validation
func TestIsValidCommandState(t *testing.T) {
	validStates := []string{
		"pending", "acknowledged", "executing",
		"success", "failed", "timed_out",
	}

	for _, state := range validStates {
		if !IsValidCommandState(state) {
			t.Errorf("State %s should be valid", state)
		}
	}

	invalidStates := []string{"", "invalid", "PENDING", "Pending"}
	for _, state := range invalidStates {
		if IsValidCommandState(state) {
			t.Errorf("State %s should be invalid", state)
		}
	}
}

// TestCommandToJSON tests JSON serialization
func TestCommandToJSON(t *testing.T) {
	cmd := NewCommand(
		CommandTypeInterfaceCreate,
		CommandPayload{"test": "value"},
		"agent-001",
		"user-123",
		"test@example.com",
	)

	jsonData, err := cmd.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize to JSON: %v", err)
	}

	if len(jsonData) == 0 {
		t.Error("JSON data should not be empty")
	}

	// Verify can deserialize
	parsed, err := FromJSON(jsonData)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if parsed.ID != cmd.ID {
		t.Error("Parsed command should have same ID")
	}
	if parsed.CommandType != cmd.CommandType {
		t.Error("Parsed command should have same type")
	}
}

// TestValidCommandStates tests ValidCommandStates helper
func TestValidCommandStates(t *testing.T) {
	states := ValidCommandStates()
	if len(states) != 6 {
		t.Errorf("Expected 6 states, got %d", len(states))
	}

	expectedStates := map[CommandState]bool{
		CommandStatePending:      true,
		CommandStateAcknowledged: true,
		CommandStateExecuting:    true,
		CommandStateSuccess:      true,
		CommandStateFailed:       true,
		CommandStateTimedOut:     true,
	}

	for _, state := range states {
		if !expectedStates[state] {
			t.Errorf("Unexpected state: %s", state)
		}
	}
}

// TestGetExecutionDurationMs tests execution duration calculation edge cases
func TestGetExecutionDurationMs_EdgeCases(t *testing.T) {
	now := time.Now()
	execTime := now.Add(100 * time.Millisecond)

	// Test with nil ExecutingAt
	cmd1 := &Command{
		CreatedAt: now,
	}
	if duration := cmd1.GetExecutionDurationMs(); duration != 0 {
		t.Errorf("Expected 0 for nil ExecutingAt, got %dms", duration)
	}

	// Test with nil CompletedAt
	cmd2 := &Command{
		ExecutingAt: &execTime,
	}
	if duration := cmd2.GetExecutionDurationMs(); duration != 0 {
		t.Errorf("Expected 0 for nil CompletedAt, got %dms", duration)
	}
}

// TestCanRetry_EdgeCases tests retry logic edge cases
func TestCanRetry_EdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		state      CommandState
		retryCount int
		maxRetries int
		canRetry   bool
	}{
		{"Failed with retries left", CommandStateFailed, 0, 3, true},
		{"Failed at max retries", CommandStateFailed, 3, 3, false},
		{"Failed exceeded max", CommandStateFailed, 4, 3, false},
		{"Timed out with retries", CommandStateTimedOut, 1, 3, false},
		{"Pending command", CommandStatePending, 0, 3, false},
		{"Success command", CommandStateSuccess, 0, 3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &Command{
				State:      tt.state,
				RetryCount: tt.retryCount,
				MaxRetries: tt.maxRetries,
			}
			if got := cmd.CanRetry(); got != tt.canRetry {
				t.Errorf("CanRetry() = %v, want %v", got, tt.canRetry)
			}
		})
	}
}

// TestIsTimedOut_AllScenarios tests timeout detection comprehensively
func TestIsTimedOut_AllScenarios(t *testing.T) {
	tests := []struct {
		name           string
		state          CommandState
		createdOffset  time.Duration
		ackedOffset    *time.Duration
		ackTimeout     int
		execTimeout    int
		expectTimedOut bool
	}{
		{
			name:           "Pending within timeout",
			state:          CommandStatePending,
			createdOffset:  -300 * time.Millisecond,
			ackTimeout:     500,
			expectTimedOut: false,
		},
		{
			name:           "Pending exceeded timeout",
			state:          CommandStatePending,
			createdOffset:  -600 * time.Millisecond,
			ackTimeout:     500,
			expectTimedOut: true,
		},
		{
			// An ACKNOWLEDGED command is work already in flight, so it is charged
			// the EXECUTION deadline, not the 500ms acknowledgment deadline. It
			// must therefore survive well past the ack deadline while the agent
			// works.
			name:           "Acknowledged is charged the execution deadline, not the ack deadline",
			state:          CommandStateAcknowledged,
			createdOffset:  -5 * time.Second,
			ackedOffset:    func() *time.Duration { d := -5 * time.Second; return &d }(),
			ackTimeout:     500,
			execTimeout:    30000,
			expectTimedOut: false,
		},
		{
			name:           "Acknowledged exceeded execution deadline",
			state:          CommandStateAcknowledged,
			createdOffset:  -35 * time.Second,
			ackedOffset:    func() *time.Duration { d := -31 * time.Second; return &d }(),
			ackTimeout:     500,
			execTimeout:    30000,
			expectTimedOut: true,
		},
		{
			name:           "Pending is charged the ack deadline",
			state:          CommandStatePending,
			createdOffset:  -400 * time.Millisecond,
			ackTimeout:     500,
			execTimeout:    30000,
			expectTimedOut: false,
		},
		{
			name:           "Executing with ack time within timeout",
			state:          CommandStateExecuting,
			createdOffset:  -35 * time.Second,
			ackedOffset:    func() *time.Duration { d := -25 * time.Second; return &d }(),
			execTimeout:    30000,
			expectTimedOut: false,
		},
		{
			name:           "Executing with ack time exceeded",
			state:          CommandStateExecuting,
			createdOffset:  -35 * time.Second,
			ackedOffset:    func() *time.Duration { d := -31 * time.Second; return &d }(),
			execTimeout:    30000,
			expectTimedOut: true,
		},
		{
			name:           "Executing without ack time fallback",
			state:          CommandStateExecuting,
			createdOffset:  -31 * time.Second,
			execTimeout:    30000,
			expectTimedOut: true,
		},
		{
			name:           "Success never times out",
			state:          CommandStateSuccess,
			createdOffset:  -1 * time.Hour,
			ackTimeout:     500,
			expectTimedOut: false,
		},
		{
			name:           "Failed never times out",
			state:          CommandStateFailed,
			createdOffset:  -1 * time.Hour,
			ackTimeout:     500,
			expectTimedOut: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			cmd := &Command{
				State:                   tt.state,
				CreatedAt:               now.Add(tt.createdOffset),
				AcknowledgmentTimeoutMs: tt.ackTimeout,
				ExecutionTimeoutMs:      tt.execTimeout,
			}
			if tt.ackedOffset != nil {
				ackTime := now.Add(*tt.ackedOffset)
				cmd.AcknowledgedAt = &ackTime
			}

			if got := cmd.IsTimedOut(); got != tt.expectTimedOut {
				t.Errorf("IsTimedOut() = %v, want %v", got, tt.expectTimedOut)
			}
		})
	}
}

// TestFromJSON_ErrorHandling tests JSON parsing error cases
func TestFromJSON_ErrorHandling(t *testing.T) {
	// Test invalid JSON
	_, err := FromJSON([]byte("invalid json"))
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}

	// Test empty JSON
	_, err = FromJSON([]byte("{}"))
	if err != nil {
		t.Errorf("Should handle empty JSON object: %v", err)
	}
}
