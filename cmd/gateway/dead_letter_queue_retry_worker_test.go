package main

// Tests for dead_letter_queue_retry_worker.go and the DLQ enqueue hook in
// command_tracker.go. All sqlmock -- no writes to any live database.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
)

// fakeDispatcher stands in for *Gateway: it decides whether the agent is
// "connected" and records the commands that were dispatched to it.
type fakeDispatcher struct {
	agentOnline bool
	dispatched  []*Command
}

func (f *fakeDispatcher) GetAgentByID(string) *AgentConnection {
	if !f.agentOnline {
		return nil
	}
	return &AgentConnection{ID: "agent-1"}
}

func (f *fakeDispatcher) notifyAgentCommand(cmd *Command) {
	f.dispatched = append(f.dispatched, cmd)
}

// ============================================================================
// POLICY: the allowlist is the safety mechanism. It must fail closed.
// ============================================================================

func TestIsDLQRetryableCommandType(t *testing.T) {
	cases := []struct {
		commandType CommandType
		retryable   bool
		why         string
	}{
		{CommandType(MsgTypeSystemCheckUpdates), true, "read-only, idempotent"},
		{CommandTypeSystemStatus, true, "read-only status read"},
		{CommandTypeInterfaceDelete, true, "idempotent handler, admitted behind the fence"},
		{CommandTypePeerRemove, true, "idempotent handler, admitted behind the fence"},
		{CommandType(MsgTypeSystemUpgrade), false, "mutating package upgrade: a retry can hit a live dpkg lock"},
		{CommandTypePeerAdd, false, "has a compensating rollback (rollbackPeerCreation); rollback wins"},
		{CommandTypePeerUpdate, false, "no atomic handler exists: must fail closed"},
		{CommandTypeInterfaceCreate, false, "not allowlisted: must fail closed"},
		{CommandTypeInterfaceStart, false, "wg-quick lies on an already-up interface: false failure verdict"},
		{CommandTypeInterfaceStop, false, "wg-quick lies on an already-down interface: false failure verdict"},
		{CommandTypeConfigReload, false, "not allowlisted: must fail closed"},
		{CommandType("some.future.command"), false, "unknown type must be non-retryable until classified"},
	}

	for _, tc := range cases {
		if got := isDLQRetryableCommandType(tc.commandType); got != tc.retryable {
			t.Errorf("isDLQRetryableCommandType(%s) = %v, want %v (%s)",
				tc.commandType, got, tc.retryable, tc.why)
		}
	}
}

// TestDLQRetryAndRollbackSetsAreDisjoint enforces the invariant that makes retry
// and compensating rollback structurally unable to both fire for one command.
// If someone adds a rollback-owned type to the allowlist, this goes red.
func TestDLQRetryAndRollbackSetsAreDisjoint(t *testing.T) {
	for commandType := range dlqRollbackOwnedCommandTypes {
		if dlqRetryableCommandTypes[commandType] {
			t.Errorf("%s is BOTH retryable and rollback-owned. A DLQ retry would "+
				"re-apply a mutation whose database row the rollback already deleted, "+
				"leaving an orphaned, fully authorized peer on the agent.", commandType)
		}
		if isDLQRetryableCommandType(commandType) {
			t.Errorf("isDLQRetryableCommandType(%s) = true for a rollback-owned type", commandType)
		}
	}

	for commandType := range dlqNeverRetryCommandTypes {
		if isDLQRetryableCommandType(commandType) {
			t.Errorf("isDLQRetryableCommandType(%s) = true for a blacklisted type", commandType)
		}
	}
}

// TestDLQMutatingRetryTypesAreFenced enforces the other half of the safety
// contract: every allowlisted type is EITHER read-only OR fenced. A mutating
// type cannot be allowlisted without a fence, because an unfenced retry replays
// stale intent and wrong-applies it.
func TestDLQMutatingRetryTypesAreFenced(t *testing.T) {
	for commandType := range dlqRetryableCommandTypes {
		readOnly := dlqReadOnlyRetryCommandTypes[commandType]
		fenced := dlqFencedCommandTypes[commandType]

		if !readOnly && !fenced {
			t.Errorf("%s is allowlisted for retry but is neither read-only nor fenced. "+
				"A retry fires minutes late and would replay stale intent unchecked.",
				commandType)
		}
		if readOnly && fenced {
			t.Errorf("%s is marked both read-only and fenced; pick one", commandType)
		}
	}

	// Every fenced type must actually have a case in evaluateFence. The default
	// branch refuses, so a missing case fails closed -- assert that explicitly.
	worker := &DLQRetryWorker{}
	for commandType := range dlqFencedCommandTypes {
		entry := &DeadLetterQueueEntry{
			AgentID:     "agent-1",
			CommandType: string(commandType),
			Metadata:    map[string]interface{}{},
		}
		// No payload at all: the fence must refuse to verify rather than proceed.
		_, _, err := worker.evaluateFence(context.Background(), commandType, entry)
		if err == nil {
			t.Errorf("evaluateFence(%s) with an empty payload returned no error; "+
				"an unverifiable mutation must never be dispatched", commandType)
		}
	}
}

func TestIsTerminalCommandFailure(t *testing.T) {
	terminal := []string{
		"unknown command type: bogus.command",
		"validation failed: missing field",
		"invalid payload",
		"unauthorized",
		"peer not found",
		"conflict: already exists",
	}
	for _, reason := range terminal {
		if !isTerminalCommandFailure(reason) {
			t.Errorf("expected %q to be terminal (must never be retried)", reason)
		}
	}

	transient := []string{
		"command timed out after 30500ms without a completion report",
		"agent disconnected",
		"websocket write failed",
		"",
	}
	for _, reason := range transient {
		if isTerminalCommandFailure(reason) {
			t.Errorf("expected %q to be transient (retryable)", reason)
		}
	}
}

// ============================================================================
// ENQUEUE HOOK (command_tracker.go)
// ============================================================================

// enqueueExpectation is the INSERT the hook must (or must not) issue.
func expectDLQInsert(mock sqlmock.Sqlmock) {
	mock.ExpectExec("INSERT INTO dead_letter_queue").
		WillReturnResult(sqlmock.NewResult(1, 1))
}

func newTrackerWithMock(t *testing.T) (*CommandTracker, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	tracker := &CommandTracker{
		db:          db,
		commands:    make(map[uuid.UUID]*Command),
		agentIndex:  make(map[string][]uuid.UUID),
		stopMonitor: make(chan struct{}),
		dlq:         NewDeadLetterQueueManager(db),
	}
	return tracker, mock
}

func TestMaybeEnqueue_AllowlistedTransientFailure_Enqueues(t *testing.T) {
	tracker, mock := newTrackerWithMock(t)
	expectDLQInsert(mock)

	cmd := NewCommand(CommandType(MsgTypeSystemCheckUpdates), CommandPayload{},
		"agent-1", "user-1", "user@example.com")

	tracker.maybeEnqueueFailedCommand(context.Background(), cmd,
		"command timed out after 30500ms without a completion report", dlqErrorCodeTimeout)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected the allowlisted transient failure to be enqueued: %v", err)
	}
}

// The heart of the safety story: everything below must NOT touch the database.
// sqlmock with zero expectations fails the test if any query is issued.
func TestMaybeEnqueue_RefusesUnsafeCommands(t *testing.T) {
	cases := []struct {
		name          string
		commandType   CommandType
		failureReason string
		parent        bool
		why           string
	}{
		{
			name:          "system_upgrade is blacklisted",
			commandType:   CommandType(MsgTypeSystemUpgrade),
			failureReason: "command timed out",
			why:           "a retry can dispatch a second apt run against a held dpkg lock",
		},
		{
			name:          "peer.add has a compensating rollback",
			commandType:   CommandTypePeerAdd,
			failureReason: "agent disconnected",
			why:           "rollbackPeerCreation already deleted the row; a replay would orphan a peer",
		},
		{
			name:          "interface.create is not allowlisted",
			commandType:   CommandTypeInterfaceCreate,
			failureReason: "agent disconnected",
			why:           "allowlist must fail closed",
		},
		{
			name:          "terminal failure of an allowlisted type",
			commandType:   CommandType(MsgTypeSystemCheckUpdates),
			failureReason: "unknown command type: system_check_updates",
			why:           "deterministic rejection: a replay reproduces it exactly",
		},
		{
			name:          "validation failure of an allowlisted type",
			commandType:   CommandType(MsgTypeSystemCheckUpdates),
			failureReason: "validation failed",
			why:           "terminal failures must never enter the queue",
		},
		{
			name:          "retry of a retry",
			commandType:   CommandType(MsgTypeSystemCheckUpdates),
			failureReason: "command timed out",
			parent:        true,
			why:           "the original entry is the single record of the attempt chain",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tracker, mock := newTrackerWithMock(t)

			cmd := NewCommand(tc.commandType, CommandPayload{},
				"agent-1", "user-1", "user@example.com")
			if tc.parent {
				parentID := uuid.New()
				cmd.ParentCommandID = &parentID
			}

			tracker.maybeEnqueueFailedCommand(context.Background(), cmd,
				tc.failureReason, dlqErrorCodeExecutionFailed)

			// No expectations were registered: any DB call is an error.
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("must not enqueue (%s): %v", tc.why, err)
			}
		})
	}
}

func TestMaybeEnqueue_NilDLQIsNoOp(t *testing.T) {
	tracker := &CommandTracker{commands: make(map[uuid.UUID]*Command)}
	cmd := NewCommand(CommandType(MsgTypeSystemCheckUpdates), CommandPayload{},
		"agent-1", "user-1", "user@example.com")

	// Must not panic.
	tracker.maybeEnqueueFailedCommand(context.Background(), cmd, "timed out", dlqErrorCodeTimeout)
}

// ============================================================================
// RETRY WORKER
// ============================================================================

func newWorkerForTest(t *testing.T, online bool) (*DLQRetryWorker, sqlmock.Sqlmock, *fakeDispatcher) {
	t.Helper()
	tracker, mock := newTrackerWithMock(t)
	dispatcher := &fakeDispatcher{agentOnline: online}
	worker := NewDLQRetryWorker(tracker.dlq, tracker, dispatcher, nil, nil)
	return worker, mock, dispatcher
}

func pendingEntry() *DeadLetterQueueEntry {
	entry := NewDeadLetterQueueEntry(uuid.New(), MsgTypeSystemCheckUpdates,
		"agent-1", "user-1", "command timed out")
	entry.Metadata[dlqMetadataPayloadKey] = map[string]interface{}{}
	entry.Metadata[dlqMetadataUsernameKey] = "user@example.com"
	next := time.Now().Add(-time.Second)
	entry.NextRetryAt = &next
	return entry
}

// An offline agent must NOT burn an attempt: the worker reschedules (retry_count
// untouched) and never claims the entry (MarkRetrying is the only incrementer).
func TestProcessEntry_OfflineAgent_DefersWithoutBurningAnAttempt(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, false)
	entry := pendingEntry()

	// Only a reschedule is allowed. If the worker called MarkRetrying (which
	// contains "retry_count = retry_count + 1"), this expectation would not match
	// and ExpectationsWereMet would fail.
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET next_retry_at").
		WithArgs(entry.ID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("offline agent must be deferred without claiming the entry: %v", err)
	}
	if worker.isInflight(entry.ID) {
		t.Error("entry must not be in flight when the agent is offline")
	}
}

// A non-retryable entry (e.g. inserted via the DLQ API) is permanently failed
// at dispatch time rather than replayed.
func TestProcessEntry_NonRetryableType_PermanentFailure(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := pendingEntry()
	entry.CommandType = string(CommandTypePeerAdd)

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'permanent_failure'").
		WithArgs(entry.ID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("non-retryable entry must be permanently failed: %v", err)
	}
	if len(dispatcher.dispatched) != 0 {
		t.Fatalf("a non-retryable command must never be dispatched, got %d dispatches",
			len(dispatcher.dispatched))
	}
}

// ============================================================================
// FENCING GUARD: the retry must reassert INTENT, not merely replay a command.
// ============================================================================

// fencedEntry builds a claimable entry for a mutating, fenced command type.
func fencedEntry(commandType CommandType, payload map[string]interface{}) *DeadLetterQueueEntry {
	entry := NewDeadLetterQueueEntry(uuid.New(), string(commandType),
		"agent-1", "user-1", "websocket torn down")
	entry.Metadata[dlqMetadataPayloadKey] = payload
	entry.Metadata[dlqMetadataUsernameKey] = "user@example.com"
	next := time.Now().Add(-time.Second)
	entry.NextRetryAt = &next
	return entry
}

// THE CORE WRONG-APPLY CASE. An interface.delete failed and was queued; by the
// time the retry fires the operator has re-created an interface of that name.
// Replaying the delete would destroy the NEW interface. The fence must CANCEL.
func TestFence_InterfaceDelete_InterfaceRecreated_CancelsInsteadOfDeleting(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := fencedEntry(CommandTypeInterfaceDelete, map[string]interface{}{
		"interface_name": "wg5",
	})

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("agent-1", "wg5").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true)) // it is BACK
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'cancelled'").
		WithArgs(entry.ID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a stale interface.delete must be cancelled, not replayed: %v", err)
	}
	if len(dispatcher.dispatched) != 0 {
		t.Fatalf("stale delete was DISPATCHED -- it would have deleted the re-created "+
			"interface (%d dispatches)", len(dispatcher.dispatched))
	}
}

// Intent still holds (the interface is still gone), so the retry proceeds.
func TestFence_InterfaceDelete_StillAbsent_Dispatches(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := fencedEntry(CommandTypeInterfaceDelete, map[string]interface{}{
		"interface_name": "wg5",
	})

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("agent-1", "wg5").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false)) // still absent
	mock.ExpectExec("INSERT INTO commands").WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if len(dispatcher.dispatched) != 1 {
		t.Fatalf("intent still holds; the retry must dispatch, got %d dispatches",
			len(dispatcher.dispatched))
	}
}

// THE SECURITY CASE. A peer.remove was queued; by the time the retry fires the
// peer has been legitimately re-added. Replaying would revoke a valid peer.
func TestFence_PeerRemove_PeerReAdded_CancelsInsteadOfRevoking(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := fencedEntry(CommandTypePeerRemove, map[string]interface{}{
		"interface_name": "wg0",
		"public_key":     "PUBKEY",
	})

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("agent-1", "wg0", "PUBKEY").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true)) // live peer is BACK
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'cancelled'").
		WithArgs(entry.ID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a stale peer.remove must be cancelled, not replayed: %v", err)
	}
	if len(dispatcher.dispatched) != 0 {
		t.Fatal("stale peer.remove was DISPATCHED -- it would have revoked a " +
			"legitimately re-added peer")
	}
}

// An unverifiable fence (database error) must NOT dispatch. Fail closed.
func TestFence_DatabaseError_DoesNotDispatch(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := fencedEntry(CommandTypeInterfaceDelete, map[string]interface{}{
		"interface_name": "wg5",
	})

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("agent-1", "wg5").
		WillReturnError(errors.New("connection reset"))

	worker.processEntry(context.Background(), entry)

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("an unverifiable mutation must never be dispatched")
	}
}

// A fenced command whose payload has no interface name cannot be verified, so
// it must not be dispatched either.
func TestFence_MissingPayloadKeys_DoesNotDispatch(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := fencedEntry(CommandTypePeerRemove, map[string]interface{}{
		"interface_name": "wg0", // public_key missing
	})

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).WillReturnResult(sqlmock.NewResult(0, 1))

	worker.processEntry(context.Background(), entry)

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("a peer.remove without a public_key must not be dispatched")
	}
}

// Read-only types are exempt from the fence: no intent query may be issued.
func TestFence_ReadOnlyType_IsNotFenced(t *testing.T) {
	worker := &DLQRetryWorker{}
	for commandType := range dlqReadOnlyRetryCommandTypes {
		entry := &DeadLetterQueueEntry{CommandType: string(commandType)}
		if !worker.fenceEntry(context.Background(), entry) {
			t.Errorf("read-only type %s must pass the fence unconditionally", commandType)
		}
	}
}

// The happy path: claim, mint a NEW command linked to the original by
// parent_command_id, dispatch it, and remember it as in-flight.
func TestProcessEntry_OnlineAgent_ClaimsAndDispatchesNewCommand(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := pendingEntry()

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO commands").
		WillReturnResult(sqlmock.NewResult(1, 1))

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected claim + new tracked command: %v", err)
	}
	if len(dispatcher.dispatched) != 1 {
		t.Fatalf("expected exactly 1 dispatch, got %d", len(dispatcher.dispatched))
	}

	retried := dispatcher.dispatched[0]
	if retried.ID == entry.CommandID {
		t.Error("retry must mint a NEW command id: the original is in a terminal state")
	}
	if retried.ParentCommandID == nil || *retried.ParentCommandID != entry.CommandID {
		t.Error("retry must link to the original via parent_command_id")
	}
	if retried.CommandType != CommandType(MsgTypeSystemCheckUpdates) {
		t.Errorf("unexpected retry command type: %s", retried.CommandType)
	}
	if !worker.isInflight(entry.ID) {
		t.Error("dispatched retry must be tracked as in flight")
	}
}

// A claim lost to a competing worker (0 rows affected) must not dispatch.
func TestProcessEntry_LostClaim_DoesNotDispatch(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := pendingEntry()

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'retrying'").
		WithArgs(entry.ID).
		WillReturnResult(sqlmock.NewResult(0, 0)) // another worker won the race

	worker.processEntry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interaction: %v", err)
	}
	if len(dispatcher.dispatched) != 0 {
		t.Fatal("a lost claim must not dispatch: the winner is already retrying it")
	}
}

func TestBuildRetryCommand_RebuildsFromEntryMetadata(t *testing.T) {
	entry := pendingEntry()
	entry.Metadata[dlqMetadataPayloadKey] = map[string]interface{}{"force": true}
	entry.RetryCount = 2
	entry.MaxRetries = 5

	cmd := buildRetryCommand(entry)

	if cmd.Payload["force"] != true {
		t.Error("payload must be rebuilt from the entry (the in-memory cache does not survive a restart)")
	}
	if cmd.InitiatedByUsername != "user@example.com" {
		t.Errorf("username must come from entry metadata, got %q", cmd.InitiatedByUsername)
	}
	if cmd.InitiatedByUserID != entry.UserID {
		t.Errorf("user id must come from the entry, got %q", cmd.InitiatedByUserID)
	}
	if cmd.RetryCount != 2 || cmd.MaxRetries != 5 {
		t.Errorf("retry accounting must carry over, got %d/%d", cmd.RetryCount, cmd.MaxRetries)
	}
	if err := cmd.Validate(); err != nil {
		t.Fatalf("rebuilt command must be valid: %v", err)
	}
}

func TestDLQEntryUsername_FallsBackToUserID(t *testing.T) {
	entry := NewDeadLetterQueueEntry(uuid.New(), MsgTypeSystemCheckUpdates,
		"agent-1", "user-1", "timed out")

	// Both Command.Validate and AuditEvent.Validate reject an empty username.
	if got := dlqEntryUsername(entry); got != "user-1" {
		t.Errorf("expected fallback to user id, got %q", got)
	}
}

func TestNewDLQRetryWorker_Defaults(t *testing.T) {
	worker, _, _ := newWorkerForTest(t, true)

	if worker.pollInterval != defaultDLQPollInterval {
		t.Errorf("unexpected poll interval: %s", worker.pollInterval)
	}
	if worker.batchSize != defaultDLQBatchSize {
		t.Errorf("unexpected batch size: %d", worker.batchSize)
	}
	if worker.staleRetryTimeout != defaultDLQStaleRetryTimeout {
		t.Errorf("unexpected stale timeout: %s", worker.staleRetryTimeout)
	}
}

func TestDLQRetryWorker_StartStop(t *testing.T) {
	worker, _, _ := newWorkerForTest(t, true)
	worker.pollInterval = 10 * time.Millisecond

	worker.Start()
	worker.Stop()
	worker.Stop() // must be idempotent (stopOnce)
}

func TestDLQRetryWorker_NilIsSafe(t *testing.T) {
	// StartDeadLetterQueueRetryWorker returns nil when the gateway has no DB or
	// tracker; a caller must be able to defer Stop() unconditionally.
	var worker *DLQRetryWorker
	worker.Start()
	worker.Stop()
}

// dlqRowFor builds a single-entry result set for GetEntryByID / GetStaleRetrying.
func dlqRowFor(entry *DeadLetterQueueEntry, status string, retryCount int) *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(dlqEntryCols).AddRow(
		entry.ID, entry.CommandID, entry.CommandType, entry.AgentID, entry.UserID,
		entry.FailureReason, "timeout", nil, nil,
		retryCount, entry.MaxRetries, &now, &now,
		entry.InitialBackoffMs, entry.MaxBackoffMs, entry.BackoffMultiplier,
		status, nil, now,
		now, now, nil, `{}`, "{}", entry.Priority,
	)
}

// Attempts remain: the entry goes back to pending with a fresh backoff.
func TestHandleRetryFailure_WithinLimit_Reschedules(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()

	mock.ExpectQuery("SELECT").WithArgs(entry.ID).
		WillReturnRows(dlqRowFor(entry, "retrying", 1)) // 1 of 5 attempts used
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'pending'").
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.handleRetryFailure(context.Background(), entry.ID, "retry command ended in state timed_out")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected reschedule while attempts remain: %v", err)
	}
}

// Attempts spent: permanent failure AND an audit row -- an exhausted entry must
// reach a human, not rot in a table nobody reads.
func TestHandleRetryFailure_Exhausted_PermanentFailureIsVisible(t *testing.T) {
	tracker, mock := newTrackerWithMock(t)
	worker := NewDLQRetryWorker(tracker.dlq, tracker, &fakeDispatcher{agentOnline: true},
		NewAuditLogger(tracker.db), nil)
	entry := pendingEntry()

	mock.ExpectQuery("SELECT").WithArgs(entry.ID).
		WillReturnRows(dlqRowFor(entry, "retrying", 5)) // 5 of 5 attempts used
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'permanent_failure'").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The operator-visible record. category=system_event (NOT security_event:
	// LogSecurityEvent would reject it), severity=warning.
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	worker.handleRetryFailure(context.Background(), entry.ID, "retry command ended in state timed_out")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("exhausted entry must be permanently failed AND audited: %v", err)
	}
}

func TestReconcileInflight_RetrySucceeded_ResolvesEntry(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()

	// A retry command that reached success.
	retryCmd := NewCommand(CommandType(MsgTypeSystemCheckUpdates), CommandPayload{},
		"agent-1", "user-1", "user@example.com")
	worker.tracker.addToCache(retryCmd)
	mustTransition(t, retryCmd, CommandStateAcknowledged, CommandStateExecuting, CommandStateSuccess)

	worker.inflight[entry.ID] = dlqInflight{commandID: retryCmd.ID, deadline: time.Now().Add(time.Minute)}

	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'resolved'").
		WithArgs(entry.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.reconcileInflight(context.Background())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a successful retry must resolve the entry: %v", err)
	}
	if worker.isInflight(entry.ID) {
		t.Error("resolved entry must no longer be in flight")
	}
}

func TestReconcileInflight_RetryFailed_FeedsBackIntoFailurePath(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()

	retryCmd := NewCommand(CommandType(MsgTypeSystemCheckUpdates), CommandPayload{},
		"agent-1", "user-1", "user@example.com")
	worker.tracker.addToCache(retryCmd)
	mustTransition(t, retryCmd, CommandStateTimedOut)

	worker.inflight[entry.ID] = dlqInflight{commandID: retryCmd.ID, deadline: time.Now().Add(time.Minute)}

	mock.ExpectQuery("SELECT").WithArgs(entry.ID).
		WillReturnRows(dlqRowFor(entry, "retrying", 1))
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'pending'").
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.reconcileInflight(context.Background())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a failed retry must be rescheduled: %v", err)
	}
	if worker.isInflight(entry.ID) {
		t.Error("settled entry must no longer be in flight")
	}
}

// A gateway restart strands entries in 'retrying'; GetPendingRetries only looks
// at 'pending', so without reclaim they would never be retried again.
func TestRunOnce_ReclaimsStaleRetryingAndProcessesPending(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, false) // agent offline: pending entry is deferred
	stale := pendingEntry()
	pending := pendingEntry()

	// 1. reconcileInflight: nothing in flight.
	// 2. reclaimStaleRetrying
	mock.ExpectQuery("FROM dead_letter_queue\\s+WHERE status = 'retrying'").
		WillReturnRows(dlqRowFor(stale, "retrying", 1))
	mock.ExpectQuery("SELECT").WithArgs(stale.ID).
		WillReturnRows(dlqRowFor(stale, "retrying", 1))
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'pending'").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// 3. processPending -> agent offline -> reschedule, no attempt burned
	mock.ExpectQuery("FROM dead_letter_queue\\s+WHERE status = 'pending'").
		WillReturnRows(dlqRowFor(pending, "pending", 0))
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET next_retry_at").
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.runOnce(context.Background())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("runOnce must reclaim stale entries and process pending ones: %v", err)
	}
}

// mustTransition drives a command through a state chain.
func mustTransition(t *testing.T, cmd *Command, states ...CommandState) {
	t.Helper()
	for _, state := range states {
		if err := cmd.TransitionTo(state); err != nil {
			t.Fatalf("failed to transition to %s: %v", state, err)
		}
	}
}

// ============================================================================
// ERROR BRANCHES -- a DLQ that dies on a database hiccup is worse than none.
// ============================================================================

func TestProcessPending_QueryError_IsTolerated(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	mock.ExpectQuery("FROM dead_letter_queue").WillReturnError(errDLQTest)

	worker.processPending(context.Background())

	if len(dispatcher.dispatched) != 0 {
		t.Fatal("a failed query must not dispatch anything")
	}
}

func TestReclaimStaleRetrying_QueryError_IsTolerated(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	mock.ExpectQuery("FROM dead_letter_queue").WillReturnError(errDLQTest)

	worker.reclaimStaleRetrying(context.Background()) // must not panic
}

func TestHandleRetryFailure_EntryLoadError_IsTolerated(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()
	mock.ExpectQuery("SELECT").WithArgs(entry.ID).WillReturnError(errDLQTest)

	worker.handleRetryFailure(context.Background(), entry.ID, "boom") // must not panic

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interaction: %v", err)
	}
}

// The retry command never made it into the commands table: fail the attempt
// rather than leave the entry stuck in 'retrying'.
func TestDispatchRetry_SendCommandFails_FeedsBackIntoFailurePath(t *testing.T) {
	worker, mock, dispatcher := newWorkerForTest(t, true)
	entry := pendingEntry()

	mock.ExpectExec("INSERT INTO commands").WillReturnError(errDLQTest)
	mock.ExpectQuery("SELECT").WithArgs(entry.ID).
		WillReturnRows(dlqRowFor(entry, "retrying", 1))
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'pending'").
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.dispatchRetry(context.Background(), entry)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a failed dispatch must be fed back into the failure path: %v", err)
	}
	if len(dispatcher.dispatched) != 0 {
		t.Fatal("a command that was never persisted must not be sent to the agent")
	}
	if worker.isInflight(entry.ID) {
		t.Fatal("a command that was never sent must not be tracked as in flight")
	}
}

func TestDeferOfflineAgent_UpdateError_IsTolerated(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, false)
	entry := pendingEntry()
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET next_retry_at").WillReturnError(errDLQTest)

	worker.deferOfflineAgent(context.Background(), entry) // must not panic
}

// An in-flight retry whose command vanished (cache lost) is failed once its
// deadline passes, rather than being watched forever.
func TestReconcileInflight_VanishedCommandPastDeadline_Fails(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()

	worker.inflight[entry.ID] = dlqInflight{
		commandID: uuid.New(), // never added to the tracker cache
		deadline:  time.Now().Add(-time.Minute),
	}

	mock.ExpectQuery("SELECT").WithArgs(entry.ID).
		WillReturnRows(dlqRowFor(entry, "retrying", 1))
	mock.ExpectExec("UPDATE dead_letter_queue\\s+SET status = 'pending'").
		WillReturnResult(sqlmock.NewResult(0, 1))

	worker.reconcileInflight(context.Background())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a vanished retry past its deadline must be failed: %v", err)
	}
	if worker.isInflight(entry.ID) {
		t.Error("entry must be forgotten once failed")
	}
}

// A retry still executing must be left alone: no premature failure, no re-dispatch.
func TestReconcileInflight_StillExecuting_LeftAlone(t *testing.T) {
	worker, mock, _ := newWorkerForTest(t, true)
	entry := pendingEntry()

	retryCmd := NewCommand(CommandType(MsgTypeSystemCheckUpdates), CommandPayload{},
		"agent-1", "user-1", "user@example.com")
	worker.tracker.addToCache(retryCmd)
	mustTransition(t, retryCmd, CommandStateAcknowledged, CommandStateExecuting)

	worker.inflight[entry.ID] = dlqInflight{commandID: retryCmd.ID, deadline: time.Now().Add(time.Minute)}

	worker.reconcileInflight(context.Background()) // zero expectations: no DB calls allowed

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("an executing retry must not touch the DB: %v", err)
	}
	if !worker.isInflight(entry.ID) {
		t.Error("an executing retry must stay in flight")
	}
}

func TestAuditPermanentFailure_InsertError_IsTolerated(t *testing.T) {
	tracker, mock := newTrackerWithMock(t)
	worker := NewDLQRetryWorker(tracker.dlq, tracker, &fakeDispatcher{},
		NewAuditLogger(tracker.db), nil)
	entry := pendingEntry()

	mock.ExpectExec("INSERT INTO audit_events").WillReturnError(errDLQTest)

	// Must not panic: visibility degrades to the log, it does not crash the worker.
	worker.auditPermanentFailure(context.Background(), entry, "exhausted")
}

func TestNotifyPermanentFailure_DispatchesToOperators(t *testing.T) {
	tracker, _ := newTrackerWithMock(t)
	notifier := NewNotificationDispatcher(func() *sql.DB { return tracker.db },
		nil, nil, nil, nil, nil)
	worker := NewDLQRetryWorker(tracker.dlq, tracker, &fakeDispatcher{}, nil, notifier)
	entry := pendingEntry()

	worker.notifyPermanentFailure(entry, "exhausted after 5 attempts")

	select {
	case event := <-notifier.eventChan:
		if event.Type != NotificationEventType(dlqEventTypePermanentFailure) {
			t.Errorf("unexpected event type: %s", event.Type)
		}
		if !event.NotifyAll {
			t.Error("an exhausted command must reach the operators, not a single user")
		}
		if event.Severity != SeverityWarning {
			t.Errorf("unexpected severity: %s", event.Severity)
		}
	default:
		t.Fatal("expected a notification for the exhausted entry")
	}
}

var errDLQTest = errors.New("database unavailable")

// A retried peer.remove must still carry the peer_id its completion hook
// finalizes by, also after the entry went through the database (JSON).
func TestBuildRetryCommand_KeepsCommandMetadataForHooks(t *testing.T) {
	original := map[string]interface{}{"peer_id": 42, dlqMetadataEntryKey: "older-entry"}
	entry := pendingEntry()
	entry.Metadata[dlqMetadataCommandMetaKey] = commandMetadataForRetry(original)

	raw, err := json.Marshal(entry.Metadata)
	if err != nil {
		t.Fatal(err)
	}
	var roundTripped map[string]interface{}
	if err := json.Unmarshal(raw, &roundTripped); err != nil {
		t.Fatal(err)
	}
	entry.Metadata = roundTripped

	cmd := buildRetryCommand(entry)
	if id, ok := metadataPeerID(cmd.Metadata); !ok || id != 42 {
		t.Fatalf("retry lost peer_id: %v", cmd.Metadata)
	}
	if cmd.Metadata[dlqMetadataEntryKey] != entry.ID.String() {
		t.Fatalf("retry must link to its own entry, got %v", cmd.Metadata[dlqMetadataEntryKey])
	}
}
