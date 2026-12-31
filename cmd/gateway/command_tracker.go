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

	// dlq receives commands that failed with a transient error AND whose
	// command type is on the retry allowlist (see dead_letter_queue_retry_worker.go).
	// Nil disables enqueueing entirely; enqueue failures never fail the command.
	dlq *DeadLetterQueueManager

	// onComplete, if non-nil, is invoked once by CompleteCommand after a command
	// reaches a terminal state (success OR failure) -- after the DB write and
	// after the DLQ enqueue hook. It exists to re-home the finalizing DB mutation
	// of a tracked mutating command (e.g. peer.remove deleting its row) onto the
	// command-completion path: a tracked command reports completion keyed by
	// command_id, so the legacy requestID-keyed finalizer never fires for it. The
	// hook itself decides what to do per command type (and typically no-ops on
	// failure). Nil disables it. It is set post-construction via SetCompletionHook
	// because the finalizer is a *Gateway method and the tracker is built first.
	onComplete func(cmd *Command)

	// onTimeout is invoked after a command was marked timed out, outside
	// ct.mu. A timeout means the outcome is unknown; the hook decides per
	// command type how to settle it. Nil disables it.
	onTimeout func(cmd *Command)
}

// SetTimeoutHook installs the hook invoked after a command timed out.
func (ct *CommandTracker) SetTimeoutHook(hook func(cmd *Command)) {
	ct.onTimeout = hook
}

// SetCompletionHook installs the terminal-completion hook invoked by
// CompleteCommand. A nil hook disables it.
func (ct *CommandTracker) SetCompletionHook(hook func(cmd *Command)) {
	ct.onComplete = hook
}

// NewCommandTracker creates a new command tracker instance
func NewCommandTracker(db *sql.DB) *CommandTracker {
	tracker := &CommandTracker{
		db:          db,
		commands:    make(map[uuid.UUID]*Command),
		agentIndex:  make(map[string][]uuid.UUID),
		stopMonitor: make(chan struct{}),
	}

	if db != nil {
		tracker.dlq = NewDeadLetterQueueManager(db)
	}

	// Start timeout monitoring goroutine
	tracker.wg.Add(1)
	go tracker.monitorTimeouts()

	return tracker
}

// DeadLetterQueue returns the tracker's DLQ manager (nil if no database).
// The retry worker uses the same manager instance the enqueue path writes to.
func (ct *CommandTracker) DeadLetterQueue() *DeadLetterQueueManager {
	return ct.dlq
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

	// Audits terminal states only; a no-op for the rest. See
	// audit_command_execution.go for why the guard lives in the callee.
	recordCommandAuditIfTerminal(ct.db, cmd)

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

	// The state is final in memory and the site will not report again. A failed
	// write must therefore not skip the retry decision and the completion below.
	dbErr := ct.updateCommandInDB(ctx, cmd)

	// Audits terminal states only; a no-op for the rest. See
	// audit_command_execution.go for why the guard lives in the callee.
	recordCommandAuditIfTerminal(ct.db, cmd)

	// FAILURE SEAM. Everything that turns an agent-reported failure into a
	// retry decision hangs off this one call, and it is deliberately the ONLY
	// thing that does: the state transition and the DB write above have already
	// happened and are not conditional on it. maybeEnqueueFailedCommand never
	// returns an error, so a DLQ problem cannot turn a completed (failed)
	// command into a second, different failure for the caller. The other entry
	// into the same seam is handleTimeout -- a timeout does not flow through
	// CompleteCommand, and timed_out is the dominant real-world failure state.
	if !success {
		ct.maybeEnqueueFailedCommand(ctx, cmd, errorMsg, dlqErrorCodeExecutionFailed)
	}

	// COMPLETION SEAM. Fires for BOTH success and failure so the hook can finalize
	// state that the legacy requestID-keyed response handler no longer sees for a
	// tracked command (e.g. delete the peer row on a successful peer.remove, do
	// nothing on failure so the DLQ can safely re-attempt). It runs AFTER the DB
	// write and the DLQ hook, and ct.mu is NOT held here, so a finalizer is free to
	// touch the database. A timeout does not flow through here (see handleTimeout),
	// which is intentional: leaving the pending_deletion row untouched on timeout is
	// exactly what lets the fenced DLQ retry replay the removal.
	if ct.onComplete != nil {
		ct.onComplete(cmd)
	}

	duration := cmd.GetDurationMs()
	logger.Info("[CommandTracker] Command completed: id=%s success=%v duration=%dms",
		commandID, success, duration)

	if dbErr != nil {
		return fmt.Errorf("failed to update command in DB: %w", dbErr)
	}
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

// commandNotTrackedError: the agent reports on a command the tracker does not
// know. The update check and the upgrade from the console are sent without it,
// and commands from before a restart of the gateway are gone.
type commandNotTrackedError struct{ id uuid.UUID }

func (e commandNotTrackedError) Error() string {
	return fmt.Errorf("command not found: %s", e.id).Error()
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
		return nil, commandNotTrackedError{commandID}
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

	// Audits terminal states only; a no-op for the rest. See
	// audit_command_execution.go for why the guard lives in the callee.
	recordCommandAuditIfTerminal(ct.db, cmd)

	// The ACTUAL state, not the requested one: TransitionTo accepts a report for
	// a stage already passed without moving the state, and claiming the command
	// is now "executing" when it is already "success" would be a log that lies.
	logger.Info("[CommandTracker] Command state changed: id=%s state=%s", commandID, cmd.GetState())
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

// handleTimeout marks a command as timed out.
//
// A timeout does NOT flow through CompleteCommand, so the dead-letter enqueue
// hook has to be invoked here as well -- timed_out is in fact the dominant
// real-world failure state for tracked commands.
func (ct *CommandTracker) handleTimeout(ctx context.Context, commandID uuid.UUID) error {
	cmd, err := ct.transitionUnderLock(commandID, CommandStateTimedOut, "", nil, false)
	if err != nil {
		return err
	}

	if err := ct.updateCommandInDB(ctx, cmd); err != nil {
		return fmt.Errorf("failed to update command in DB: %w", err)
	}

	// Audits terminal states only; a no-op for the rest. See
	// audit_command_execution.go for why the guard lives in the callee.
	recordCommandAuditIfTerminal(ct.db, cmd)

	duration := cmd.GetDurationMs()
	ct.maybeEnqueueFailedCommand(ctx,
		cmd,
		fmt.Sprintf("command timed out after %dms without a completion report", duration),
		dlqErrorCodeTimeout,
	)

	logger.Info("[CommandTracker] Command timed out: id=%s duration=%dms", commandID, duration)

	if ct.onTimeout != nil {
		ct.onTimeout(cmd)
	}

	return nil
}

// ============================================================================
// DEAD LETTER QUEUE ENQUEUE HOOK
// ============================================================================
//
// RETRY vs COMPENSATING ROLLBACK -- READ BEFORE WIDENING THE ALLOWLIST.
//
// The gateway already performs compensating rollback for peer creation
// (rollbackPeerCreation, interfaces_peers_api.go): when the dispatch to the
// agent fails, the peer's database row is DELETED and the true error is
// returned to the operator synchronously (504/500). ROLLBACK WINS. A retry
// that replayed peer.add afterwards would push a peer into the agent's
// WireGuard config with no corresponding database row -- a silent orphan on
// the box. Rollback is synchronous, truthful and leaves DB and agent
// consistent; a retry racing it can only make that worse.
//
// Therefore no command that has a compensating rollback may ever be enqueued.
// Concretely: peer.add is never enqueued. (It cannot even reach this hook
// today -- the real peer/interface/firewall mutations are dispatched
// fire-and-forget over the WebSocket without a command_id, so they never get a
// `commands` row, and dead_letter_queue.command_id has a foreign key to
// commands(id). The allowlist below is what keeps that true if they are ever
// migrated onto the tracked path.)
//
// The allowlist (dlqRetryableCommandTypes) FAILS CLOSED: a newly introduced
// command type is non-retryable until somebody deliberately classifies it and
// documents why replaying it cannot double-apply a mutation.

// maybeEnqueueFailedCommand adds a failed command to the dead letter queue if,
// and only if, both its command type and its failure mode are retry-safe.
// It never returns an error: a DLQ problem must not turn a completed (failed)
// command into a second, different failure for the caller.
func (ct *CommandTracker) maybeEnqueueFailedCommand(
	ctx context.Context,
	cmd *Command,
	failureReason string,
	errorCode string,
) {
	if ct.dlq == nil {
		return
	}

	// Never enqueue a retry of a retry: the DLQ entry for the ORIGINAL command
	// is the single record of the attempt chain, and the retry worker updates it
	// from the retried command's outcome. Enqueueing here would create a second,
	// competing entry per attempt.
	if cmd.ParentCommandID != nil {
		return
	}

	if !isDLQRetryableCommandType(cmd.CommandType) {
		logger.Debug("[CommandTracker] Command type %s is not retry-safe, not enqueueing to DLQ (id=%s)",
			cmd.CommandType, cmd.ID)
		return
	}

	// Terminal failures (validation, authorization, unknown command type, ...)
	// are deterministic: replaying them produces the identical failure. Only
	// transient failures -- agent offline, WebSocket torn down mid-flight,
	// acknowledgment/execution timeout -- are worth retrying.
	if isTerminalCommandFailure(failureReason) {
		logger.Info("[CommandTracker] Command %s failed terminally (%s), not enqueueing to DLQ",
			cmd.ID, failureReason)
		return
	}

	if failureReason == "" {
		failureReason = string(CommandStateFailed)
	}

	entry := NewDeadLetterQueueEntry(
		cmd.ID,
		string(cmd.CommandType),
		cmd.AgentID,
		cmd.InitiatedByUserID,
		failureReason,
	).WithErrorCode(errorCode)

	// The retry worker rebuilds the command from the entry, so the payload and
	// the initiating username have to survive here: the in-memory command cache
	// does not survive a gateway restart.
	entry.Metadata[dlqMetadataPayloadKey] = map[string]interface{}(cmd.Payload)
	entry.Metadata[dlqMetadataUsernameKey] = cmd.InitiatedByUsername
	if meta := commandMetadataForRetry(cmd.Metadata); meta != nil {
		entry.Metadata[dlqMetadataCommandMetaKey] = meta
	}
	entry.OriginalTimestamp = cmd.CreatedAt

	if err := ct.dlq.AddFailedCommand(ctx, entry); err != nil {
		logger.Error("[CommandTracker] Failed to enqueue command %s into DLQ: %v", cmd.ID, err)
		return
	}

	logger.Info("[CommandTracker] Command %s (type=%s agent=%s) enqueued for retry: %s",
		cmd.ID, cmd.CommandType, cmd.AgentID, failureReason)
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
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to query commands: %w", err)
	}

	logger.Info("[CommandTracker] Loaded %d active commands from database", count)
	return nil
}

// scanCommandRow scans a database row into a Command struct.
//
// NULLABILITY IS NOT COSMETIC HERE. commands.error_message and commands.metadata
// are nullable and the INSERT sets NEITHER of them, so every freshly created
// command has error_message = NULL until its first state update. Scanning that
// NULL into a plain string fails ("converting NULL to string is unsupported"),
// and both callers of this function swallow the scan error and `continue`. The
// consequences were silent and exactly backwards from what you would want:
// LoadCommandsFromDB skipped precisely the pending commands it exists to restore
// after a restart, and GET /api/v1/commands omitted them from the list while
// still counting them in `total`. Scan through null-aware types.
func (ct *CommandTracker) scanCommandRow(rows *sql.Rows) (*Command, error) {
	cmd := &Command{}
	var payloadJSON, metadataJSON []byte
	var errorMessage sql.NullString
	var resultDataJSON, preStateJSON, postStateJSON sql.NullString

	err := rows.Scan(
		&cmd.ID, &cmd.CommandType, &payloadJSON, &cmd.AgentID, &cmd.InterfaceID, &cmd.PeerID,
		&cmd.State, &cmd.InitiatedByUserID, &cmd.InitiatedByUsername,
		&cmd.CreatedAt, &cmd.AcknowledgedAt, &cmd.ExecutingAt, &cmd.CompletedAt,
		&cmd.AcknowledgmentTimeoutMs, &cmd.ExecutionTimeoutMs,
		&cmd.Success, &errorMessage, &resultDataJSON, &preStateJSON, &postStateJSON,
		&cmd.RetryCount, &cmd.MaxRetries, &cmd.ParentCommandID, &metadataJSON,
		&cmd.DeletedAt, &cmd.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	cmd.ErrorMessage = errorMessage.String

	if err := json.Unmarshal(payloadJSON, &cmd.Payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// metadata is nullable; a NULL arrives as nil bytes, which is not valid JSON.
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &cmd.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}
	if cmd.Metadata == nil {
		cmd.Metadata = make(map[string]interface{})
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
