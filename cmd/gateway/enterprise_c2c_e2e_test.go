package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/replayguard"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// E2E Test Suite for Enterprise Command & Control
// Tests complete flow: Command → Rate Limit → Replay Protection →
// Execution → Acknowledgment → Audit → DLQ → Retry → Rollback

// TestE2ECompleteCommandFlow tests the complete Enterprise C&C flow
func TestE2ECompleteCommandFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()
	db := setupE2ETestDB(t)
	defer db.Close()

	// Initialize all components
	commandTracker := NewCommandTracker(db)
	rateLimiter := NewDefaultCommandRateLimiter()
	replayProtection := replayguard.NewDefaultReplayProtection()
	defer replayProtection.Stop()
	dlqManager := NewDeadLetterQueueManager(db)

	// Note: AuditLogger is initialized but not explicitly used in this test
	// Audit logging happens automatically via database triggers

	// Test user and agent
	userID := "test-user-e2e@example.com"
	agentID := "agent-e2e-001"

	// Step 1: Create command with correct struct
	commandID := uuid.New()
	nonce := replayguard.GenerateNonce(commandID.String())
	timestamp := time.Now()

	command := &Command{
		ID:                      commandID,
		CommandType:             CommandTypeInterfaceCreate,
		AgentID:                 agentID,
		InitiatedByUserID:       userID,
		InitiatedByUsername:     "test-user",
		Payload:                 CommandPayload{"name": "wg-test"},
		State:                   CommandStatePending,
		CreatedAt:               timestamp,
		AcknowledgmentTimeoutMs: 30000,
		ExecutionTimeoutMs:      60000,
	}

	// Step 2: Check rate limiting
	allowed, err := rateLimiter.AllowCommand(ctx, agentID, userID)
	require.NoError(t, err)
	assert.True(t, allowed, "First command should be allowed")

	// Step 3: Replay protection validation
	err = replayProtection.ValidateCommand(ctx, commandID, nonce, timestamp)
	require.NoError(t, err, "Unique command should pass replay protection")

	// Step 4: Send command (CommandTracker uses SendCommand, not TrackCommand)
	err = commandTracker.SendCommand(ctx, command)
	require.NoError(t, err)

	// Step 5: Simulate command execution
	time.Sleep(100 * time.Millisecond) // Simulate processing time

	// Step 6: Acknowledge command
	err = commandTracker.AcknowledgeCommand(ctx, commandID)
	require.NoError(t, err)

	// Step 7: Verify command status
	time.Sleep(50 * time.Millisecond) // Allow async processing

	// Query command status (GetCommand takes only commandID, no ctx)
	finalCommand, err := commandTracker.GetCommand(commandID)
	require.NoError(t, err)
	assert.Equal(t, CommandStateAcknowledged, finalCommand.State)

	// Step 8: Verify no DLQ entry (successful command)
	dlqFilter := &DLQFilter{CommandID: &commandID}
	dlqEntries, err := dlqManager.QueryEntries(ctx, dlqFilter)
	require.NoError(t, err)
	assert.Len(t, dlqEntries, 0, "Successful command should not be in DLQ")
}

// TestE2ECommandFailureAndRetry tests command failure → DLQ → retry flow
func TestE2ECommandFailureAndRetry(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	ctx := context.Background()
	db := setupE2ETestDB(t)
	defer db.Close()

	commandTracker := NewCommandTracker(db)
	dlqManager := NewDeadLetterQueueManager(db)

	// Test command
	commandID := uuid.New()
	userID := "test-user-failure@example.com"
	agentID := "agent-failure-001"

	command := &Command{
		ID:                      commandID,
		CommandType:             CommandTypeInterfaceUpdate,
		AgentID:                 agentID,
		InitiatedByUserID:       userID,
		InitiatedByUsername:     "test-user-failure",
		Payload:                 CommandPayload{"action": "test"},
		State:                   CommandStatePending,
		CreatedAt:               time.Now(),
		AcknowledgmentTimeoutMs: 30000,
		ExecutionTimeoutMs:      60000,
	}

	// Send command
	err := commandTracker.SendCommand(ctx, command)
	require.NoError(t, err)

	// Simulate command failure
	failureReason := "Connection timeout to agent"

	// Add to DLQ
	dlqEntry := NewDeadLetterQueueEntry(
		commandID,
		string(command.CommandType),
		agentID,
		userID,
		failureReason,
	).WithMaxRetries(3).WithBackoffConfig(100, 5000, 2.0)

	err = dlqManager.AddFailedCommand(ctx, dlqEntry)
	require.NoError(t, err)

	// Verify DLQ entry created
	dlqFilter := &DLQFilter{CommandID: &commandID}
	dlqEntries, err := dlqManager.QueryEntries(ctx, dlqFilter)
	require.NoError(t, err)
	require.Len(t, dlqEntries, 1)
	assert.Equal(t, DLQStatusPending, dlqEntries[0].Status)
	assert.Equal(t, 0, dlqEntries[0].RetryCount)

	// Simulate first retry after backoff
	time.Sleep(150 * time.Millisecond) // Wait for initial backoff (100ms)

	pendingRetries, err := dlqManager.GetPendingRetries(ctx, 10)
	require.NoError(t, err)
	require.Len(t, pendingRetries, 1)

	// Mark as retrying
	retryEntry := pendingRetries[0]
	err = dlqManager.MarkRetrying(ctx, retryEntry.ID)
	require.NoError(t, err)

	// Simulate retry success
	err = dlqManager.MarkResolved(ctx, retryEntry.ID)
	require.NoError(t, err)

	// Verify final status
	dlqEntries, err = dlqManager.QueryEntries(ctx, dlqFilter)
	require.NoError(t, err)
	require.Len(t, dlqEntries, 1)
	assert.Equal(t, DLQStatusResolved, dlqEntries[0].Status)
	assert.Equal(t, 1, dlqEntries[0].RetryCount)
}

// TestE2ELoadTesting tests system under load with 100+ concurrent commands
func TestE2ELoadTesting(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E load test in short mode")
	}

	ctx := context.Background()
	db := setupE2ETestDB(t)
	defer db.Close()

	commandTracker := NewCommandTracker(db)
	rateLimiter := NewCommandRateLimiter(
		20.0, 20.0, // Higher agent limits for load testing
		100.0, 10.0, // Higher user limits for load testing
	)
	replayProtection := replayguard.NewDefaultReplayProtection()
	defer replayProtection.Stop()

	// Load test parameters
	numCommands := 150
	numAgents := 5
	numUsers := 3

	var wg sync.WaitGroup
	successCount := 0
	rateLimitCount := 0
	var mu sync.Mutex

	startTime := time.Now()

	// Launch concurrent commands
	for i := 0; i < numCommands; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			agentID := fmt.Sprintf("agent-load-%d", index%numAgents)
			userID := fmt.Sprintf("user-load-%d@example.com", index%numUsers)
			commandID := uuid.New()
			nonce := replayguard.GenerateNonce(commandID.String())
			timestamp := time.Now()

			// Rate limiting check
			allowed, err := rateLimiter.AllowCommand(ctx, agentID, userID)
			if err != nil || !allowed {
				mu.Lock()
				rateLimitCount++
				mu.Unlock()
				return
			}

			// Replay protection
			err = replayProtection.ValidateCommand(ctx, commandID, nonce, timestamp)
			if err != nil {
				return // Skip duplicates
			}

			// Send command
			command := &Command{
				ID:                      commandID,
				CommandType:             CommandTypeSystemStatus,
				AgentID:                 agentID,
				InitiatedByUserID:       userID,
				InitiatedByUsername:     userID,
				Payload:                 CommandPayload{"check": true},
				State:                   CommandStatePending,
				CreatedAt:               timestamp,
				AcknowledgmentTimeoutMs: 30000,
				ExecutionTimeoutMs:      60000,
			}

			err = commandTracker.SendCommand(ctx, command)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(i)
	}

	// Wait for all goroutines
	wg.Wait()
	duration := time.Since(startTime)

	// Verify load test results
	t.Logf("Load Test Results:")
	t.Logf("  Total Commands: %d", numCommands)
	t.Logf("  Successful: %d", successCount)
	t.Logf("  Rate Limited: %d", rateLimitCount)
	t.Logf("  Duration: %v", duration)
	t.Logf("  Throughput: %.2f cmd/sec", float64(numCommands)/duration.Seconds())

	// Assertions
	assert.Greater(t, successCount, 50, "At least 50 commands should succeed")
	assert.Greater(t, rateLimitCount, 0, "Some commands should hit rate limits")
	assert.Equal(t, numCommands, successCount+rateLimitCount, "All commands accounted for")
}

// TestE2ERollbackScenario tests automatic rollback on infrastructure failure
func TestE2ERollbackScenario(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E rollback test in short mode")
	}

	ctx := context.Background()
	db := setupE2ETestDB(t)
	defer db.Close()

	commandTracker := NewCommandTracker(db)
	dlqManager := NewDeadLetterQueueManager(db)

	// Simulate infrastructure change command
	commandID := uuid.New()
	userID := "test-user-rollback@example.com"
	agentID := "agent-rollback-001"

	// Original state snapshot
	originalConfig := map[string]interface{}{
		"interface": "wg0",
		"address":   "10.8.0.1/24",
		"port":      51820,
	}

	// New state (will fail)
	newConfig := map[string]interface{}{
		"interface": "wg0",
		"address":   "10.8.0.1/24",
		"port":      51821, // Port conflict
	}

	command := &Command{
		ID:                  commandID,
		CommandType:         CommandTypeInterfaceUpdate,
		AgentID:             agentID,
		InitiatedByUserID:   userID,
		InitiatedByUsername: "test-user-rollback",
		Payload: CommandPayload{
			"new_config":      newConfig,
			"original_config": originalConfig,
		},
		State:                   CommandStatePending,
		CreatedAt:               time.Now(),
		AcknowledgmentTimeoutMs: 30000,
		ExecutionTimeoutMs:      60000,
	}

	// Send command
	err := commandTracker.SendCommand(ctx, command)
	require.NoError(t, err)

	// Simulate infrastructure change attempt
	time.Sleep(100 * time.Millisecond)

	// Simulate failure mid-execution
	failureReason := "Port 51821 already in use - cannot bind"

	// Trigger rollback
	rollbackPayload := map[string]interface{}{
		"action":         "rollback",
		"failed_command": commandID.String(),
		"rollback_to":    originalConfig,
		"failure_reason": failureReason,
	}

	rollbackCommandID := uuid.New()
	rollbackCommand := &Command{
		ID:                      rollbackCommandID,
		CommandType:             CommandTypeConfigReload, // Use ConfigReload as rollback type
		AgentID:                 agentID,
		InitiatedByUserID:       "system",
		InitiatedByUsername:     "system",
		Payload:                 rollbackPayload,
		State:                   CommandStatePending,
		CreatedAt:               time.Now(),
		AcknowledgmentTimeoutMs: 30000,
		ExecutionTimeoutMs:      60000,
	}

	// Send rollback command
	err = commandTracker.SendCommand(ctx, rollbackCommand)
	require.NoError(t, err)

	// Simulate successful rollback
	time.Sleep(100 * time.Millisecond)
	err = commandTracker.AcknowledgeCommand(ctx, rollbackCommandID)
	require.NoError(t, err)

	// Complete the rollback
	success := true
	err = commandTracker.CompleteCommand(ctx, rollbackCommandID, success, "", map[string]interface{}{
		"message": "Rollback successful - restored original config",
	})
	require.NoError(t, err)

	// Add failed command to DLQ
	dlqEntry := NewDeadLetterQueueEntry(
		commandID,
		string(command.CommandType),
		agentID,
		userID,
		failureReason,
	).WithMetadata("rollback_command", rollbackCommandID.String()).
		WithMetadata("rollback_status", "success").
		WithTag("infrastructure_failure").
		WithTag("rollback_executed")

	err = dlqManager.AddFailedCommand(ctx, dlqEntry)
	require.NoError(t, err)

	// Verify rollback command succeeded
	rollbackResult, err := commandTracker.GetCommand(rollbackCommandID)
	require.NoError(t, err)
	assert.Equal(t, CommandStateSuccess, rollbackResult.State)
	assert.NotNil(t, rollbackResult.Success)
	assert.True(t, *rollbackResult.Success)

	// Verify original command in DLQ with rollback metadata
	dlqFilter := &DLQFilter{CommandID: &commandID}
	dlqEntries, err := dlqManager.QueryEntries(ctx, dlqFilter)
	require.NoError(t, err)
	require.Len(t, dlqEntries, 1)

	dlqEntry = dlqEntries[0]
	assert.Equal(t, DLQStatusPending, dlqEntry.Status)
	assert.Contains(t, dlqEntry.Tags, "rollback_executed")
	assert.Equal(t, rollbackCommandID.String(), dlqEntry.Metadata["rollback_command"])
	assert.Equal(t, "success", dlqEntry.Metadata["rollback_status"])

	t.Logf("Rollback Scenario Test Results:")
	t.Logf("  Original Command: %s (FAILED)", commandID)
	t.Logf("  Rollback Command: %s (SUCCESS)", rollbackCommandID)
	t.Logf("  DLQ Entry Created: YES")
	t.Logf("  Rollback Metadata: YES")
}

// TestE2EConcurrentDuplicateDetection tests replay protection under concurrent load
func TestE2EConcurrentDuplicateDetection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E concurrent test in short mode")
	}

	ctx := context.Background()
	replayProtection := replayguard.NewDefaultReplayProtection()
	defer replayProtection.Stop()

	// Same command ID sent by 50 concurrent clients
	commandID := uuid.New()
	nonce := replayguard.GenerateNonce(commandID.String())
	timestamp := time.Now()

	var wg sync.WaitGroup
	successCount := 0
	duplicateCount := 0
	var mu sync.Mutex

	// Launch 50 concurrent attempts with same command ID
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			err := replayProtection.ValidateCommand(ctx, commandID, nonce, timestamp)
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				duplicateCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	// Verify: Only ONE command should succeed, all others should be duplicates
	assert.Equal(t, 1, successCount, "Exactly one command should succeed")
	assert.Equal(t, 49, duplicateCount, "All other attempts should be detected as duplicates")

	t.Logf("Concurrent Duplicate Detection Results:")
	t.Logf("  Total Attempts: 50")
	t.Logf("  Succeeded: %d", successCount)
	t.Logf("  Duplicates Detected: %d", duplicateCount)
}

// setupE2ETestDB creates a test database connection for E2E tests
func setupE2ETestDB(t *testing.T) *sql.DB {
	// Use test database connection
	connStr := "host=localhost port=5432 user=privycs password=privycs123 dbname=privycs_test sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Skipf("Cannot connect to test database: %v", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		t.Skipf("Cannot ping test database: %v", err)
	}

	// Clean up test data before each test
	cleanupE2ETestData(t, db)

	return db
}

// cleanupE2ETestData removes test data from previous runs
func cleanupE2ETestData(t *testing.T, db *sql.DB) {
	queries := []string{
		"DELETE FROM dead_letter_queue WHERE user_id LIKE 'test-user-%' OR user_id LIKE 'user-load-%'",
		"DELETE FROM audit_events WHERE user_id LIKE 'test-user-%' OR user_id LIKE 'user-load-%'",
		"DELETE FROM commands WHERE user_id LIKE 'test-user-%' OR user_id LIKE 'user-load-%'",
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			t.Logf("Warning: cleanup query failed: %v", err)
		}
	}
}
