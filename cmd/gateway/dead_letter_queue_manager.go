package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ============================================================================
// DEAD LETTER QUEUE MANAGER
// ============================================================================
//
// This file implements the DeadLetterQueueManager for managing failed
// commands with exponential backoff retry mechanism.
//
// FEATURES:
// - Add failed commands to DLQ
// - Retry with exponential backoff
// - Permanent failure detection
// - Cleanup resolved entries
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive error handling
// - Database transaction safety

// DeadLetterQueueManager manages the dead letter queue
type DeadLetterQueueManager struct {
	db *sql.DB
}

// NewDeadLetterQueueManager creates a new DLQ manager
func NewDeadLetterQueueManager(db *sql.DB) *DeadLetterQueueManager {
	return &DeadLetterQueueManager{db: db}
}

// AddFailedCommand adds a failed command to the dead letter queue
func (m *DeadLetterQueueManager) AddFailedCommand(
	ctx context.Context,
	entry *DeadLetterQueueEntry,
) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("entry validation failed: %w", err)
	}

	// Calculate first retry time
	entry.ScheduleNextRetry()

	query := `
		INSERT INTO dead_letter_queue (
			id, command_id, command_type, agent_id, user_id,
			failure_reason, error_code, error_details, stack_trace,
			retry_count, max_retries, next_retry_at, last_retry_at,
			initial_backoff_ms, max_backoff_ms, backoff_multiplier,
			status, nonce, original_timestamp,
			created_at, updated_at, metadata, tags, priority
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, $15, $16,
			$17, $18, $19,
			$20, $21, $22, $23, $24
		)`

	errorDetailsJSON, err := toNullJSON(entry.ErrorDetails)
	if err != nil {
		return fmt.Errorf("failed to marshal error_details: %w", err)
	}

	metadataJSON, err := toNullJSON(entry.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = m.db.ExecContext(ctx, query,
		entry.ID,
		entry.CommandID,
		entry.CommandType,
		entry.AgentID,
		entry.UserID,
		entry.FailureReason,
		repository.ToNullString(entry.ErrorCode),
		errorDetailsJSON,
		repository.ToNullString(entry.StackTrace),
		entry.RetryCount,
		entry.MaxRetries,
		entry.NextRetryAt,
		entry.LastRetryAt,
		entry.InitialBackoffMs,
		entry.MaxBackoffMs,
		entry.BackoffMultiplier,
		entry.Status,
		repository.ToNullString(entry.Nonce),
		entry.OriginalTimestamp,
		entry.CreatedAt,
		entry.UpdatedAt,
		metadataJSON,
		pq.Array(entry.Tags),
		entry.Priority,
	)

	if err != nil {
		return fmt.Errorf("failed to insert DLQ entry: %w", err)
	}

	logger.Info("Added command %s to DLQ (agent: %s, reason: %s)",
		entry.CommandID, entry.AgentID, entry.FailureReason)

	return nil
}

// GetPendingRetries retrieves entries ready for retry
func (m *DeadLetterQueueManager) GetPendingRetries(
	ctx context.Context,
	limit int,
) ([]*DeadLetterQueueEntry, error) {
	query := `
		SELECT
			id, command_id, command_type, agent_id, user_id,
			failure_reason, error_code, error_details, stack_trace,
			retry_count, max_retries, next_retry_at, last_retry_at,
			initial_backoff_ms, max_backoff_ms, backoff_multiplier,
			status, nonce, original_timestamp,
			created_at, updated_at, resolved_at, metadata, tags, priority
		FROM dead_letter_queue
		WHERE status = 'pending'
		  AND next_retry_at IS NOT NULL
		  AND next_retry_at <= NOW()
		ORDER BY priority DESC, next_retry_at ASC
		LIMIT $1`

	rows, err := m.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending retries: %w", err)
	}
	defer rows.Close()

	entries := make([]*DeadLetterQueueEntry, 0)
	for rows.Next() {
		entry, err := m.scanDLQEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating pending retries: %w", err)
	}

	return entries, nil
}

// GetStaleRetrying retrieves entries stuck in 'retrying' for longer than
// staleAfter. An entry can only get stuck this way if the gateway process died
// between claiming the entry and observing the retried command's outcome: the
// in-memory in-flight map is lost, but the row stays 'retrying' forever and
// GetPendingRetries (status = 'pending') would never look at it again.
// The retry worker feeds these back through the normal failure path.
func (m *DeadLetterQueueManager) GetStaleRetrying(
	ctx context.Context,
	staleAfter time.Duration,
	limit int,
) ([]*DeadLetterQueueEntry, error) {
	query := `
		SELECT
			id, command_id, command_type, agent_id, user_id,
			failure_reason, error_code, error_details, stack_trace,
			retry_count, max_retries, next_retry_at, last_retry_at,
			initial_backoff_ms, max_backoff_ms, backoff_multiplier,
			status, nonce, original_timestamp,
			created_at, updated_at, resolved_at, metadata, tags, priority
		FROM dead_letter_queue
		WHERE status = 'retrying'
		  AND last_retry_at IS NOT NULL
		  AND last_retry_at < NOW() - make_interval(secs => $1)
		ORDER BY last_retry_at ASC
		LIMIT $2`

	rows, err := m.db.QueryContext(ctx, query, staleAfter.Seconds(), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query stale retrying entries: %w", err)
	}
	defer rows.Close()

	entries := make([]*DeadLetterQueueEntry, 0)
	for rows.Next() {
		entry, err := m.scanDLQEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating stale retrying entries: %w", err)
	}

	return entries, nil
}

// RescheduleRetry pushes a still-pending entry's next attempt into the future
// WITHOUT touching retry_count and WITHOUT moving it to 'retrying'.
//
// This is what the worker uses when the target agent is offline. Claiming the
// entry (MarkRetrying) is the only thing that increments retry_count, so an
// agent that is down for an hour would otherwise burn all of its attempts
// against a WebSocket that was never there, and the entry would reach
// permanent_failure without a single real dispatch.
func (m *DeadLetterQueueManager) RescheduleRetry(
	ctx context.Context,
	id uuid.UUID,
	nextRetryAt time.Time,
) error {
	query := `
		UPDATE dead_letter_queue
		SET next_retry_at = $2,
		    updated_at = NOW()
		WHERE id = $1 AND status = 'pending'`

	result, err := m.db.ExecContext(ctx, query, id, nextRetryAt)
	if err != nil {
		return fmt.Errorf("failed to reschedule retry: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("entry not found or not in pending status")
	}

	return nil
}

// MarkRetrying marks an entry as currently being retried.
//
// This is the ONLY place retry_count is incremented, and it doubles as the
// concurrency claim: the `status = 'pending'` predicate makes the UPDATE a
// compare-and-swap, so a second worker observing the same row affects 0 rows
// and gets "entry not found or not in pending status".
//
// NOTE ON THE `retry_count = retry_count + 1` BELOW: the migration also defines
// a BEFORE UPDATE trigger that ASSIGNS NEW.retry_count := OLD.retry_count + 1 on
// the pending -> retrying edge. That is NOT a second increment stacked on this
// one -- it is computed from OLD and overwrites this SET clause with the identical
// value (verified against the live schema: one MarkRetrying leaves retry_count = 1,
// not 2). Both sides are kept deliberately: either alone is correct, and removing
// one would silently stop counting attempts if a future path bypassed the other.
func (m *DeadLetterQueueManager) MarkRetrying(
	ctx context.Context,
	id uuid.UUID,
) error {
	query := `
		UPDATE dead_letter_queue
		SET status = 'retrying',
		    retry_count = retry_count + 1,
		    last_retry_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND status = 'pending'`

	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to mark entry as retrying: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("entry not found or not in pending status")
	}

	return nil
}

// MarkResolved marks an entry as successfully resolved
func (m *DeadLetterQueueManager) MarkResolved(
	ctx context.Context,
	id uuid.UUID,
) error {
	query := `
		UPDATE dead_letter_queue
		SET status = 'resolved',
		    resolved_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND status = 'retrying'`

	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to mark entry as resolved: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("entry not found or not in retrying status")
	}

	logger.Info("DLQ entry %s resolved successfully", id)
	return nil
}

// MarkFailed marks an entry as failed and schedules next retry
func (m *DeadLetterQueueManager) MarkFailed(
	ctx context.Context,
	id uuid.UUID,
	failureReason string,
) error {
	// Get current entry to calculate next retry
	entry, err := m.GetEntryByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get entry: %w", err)
	}

	return m.MarkFailedEntry(ctx, entry, failureReason)
}

// MarkFailedEntry is MarkFailed for a caller that has ALREADY loaded the entry
// (the retry worker needs it for the exhaustion notification anyway), saving a
// redundant SELECT on every failed attempt.
func (m *DeadLetterQueueManager) MarkFailedEntry(
	ctx context.Context,
	entry *DeadLetterQueueEntry,
	failureReason string,
) error {
	// Check if max retries exceeded
	if entry.RetryCount >= entry.MaxRetries {
		return m.MarkPermanentFailure(ctx, entry.ID, failureReason)
	}

	// Calculate next retry time
	entry.ScheduleNextRetry()

	query := `
		UPDATE dead_letter_queue
		SET status = 'pending',
		    failure_reason = $2,
		    next_retry_at = $3,
		    updated_at = NOW()
		WHERE id = $1`

	_, err := m.db.ExecContext(ctx, query, entry.ID, failureReason, entry.NextRetryAt)
	if err != nil {
		return fmt.Errorf("failed to mark entry as failed: %w", err)
	}

	logger.Info("DLQ entry %s failed, scheduled for retry at %s",
		entry.ID, entry.NextRetryAt.Format(time.RFC3339))

	return nil
}

// MarkPermanentFailure marks an entry as permanently failed
func (m *DeadLetterQueueManager) MarkPermanentFailure(
	ctx context.Context,
	id uuid.UUID,
	reason string,
) error {
	query := `
		UPDATE dead_letter_queue
		SET status = 'permanent_failure',
		    failure_reason = $2,
		    resolved_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1`

	_, err := m.db.ExecContext(ctx, query, id, reason)
	if err != nil {
		return fmt.Errorf("failed to mark permanent failure: %w", err)
	}

	logger.Warning("DLQ entry %s marked as permanent failure: %s", id, reason)
	return nil
}

// RequeueForImmediateRetry makes an entry eligible for the retry worker's next
// tick. It is what the admin "retry this entry" endpoint calls.
//
// IT DELIBERATELY DOES NOT DISPATCH. The retry worker is the SINGLE dispatch
// path, and it is the only place the retry allowlist, the fencing guard and the
// agent-online check are applied. An admin endpoint that dispatched directly
// would bypass all three -- which is exactly how an operator would hand-replay a
// stale interface.delete onto a re-created interface. Re-queueing instead means
// a manual retry is still policy-checked and still fenced.
//
// It does not touch retry_count either: claiming (MarkRetrying) is the only
// place an attempt is counted, and the worker does that when it really picks the
// entry up.
//
// max_retries is raised to grant ONE further attempt when the entry is already
// exhausted. Without that, the BEFORE UPDATE trigger instantly re-promotes the
// row to permanent_failure -- verified against the live schema, where the trigger
// fires on (retry_count >= max_retries AND status = 'pending') -- so the
// operator's explicit "retry" would silently do nothing and the API would report
// success for it.
//
// The status <> 'retrying' predicate refuses to re-queue an entry the worker is
// dispatching right now; re-queueing that one would permit a concurrent second
// dispatch of the same command.
func (m *DeadLetterQueueManager) RequeueForImmediateRetry(
	ctx context.Context,
	id uuid.UUID,
) error {
	query := `
		UPDATE dead_letter_queue
		SET status = 'pending',
		    next_retry_at = NOW(),
		    resolved_at = NULL,
		    max_retries = GREATEST(max_retries, retry_count + 1),
		    updated_at = NOW()
		WHERE id = $1 AND status <> 'retrying'`

	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to requeue entry for retry: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("entry not found, or a retry is already in flight for it")
	}

	logger.Info("DLQ entry %s re-queued for retry by an operator", id)
	return nil
}

// CancelEntry terminally cancels an entry and RECORDS WHY.
//
// This is what the fencing guard uses when the intent behind a queued retry no
// longer holds. It is deliberately distinct from MarkPermanentFailure: a
// permanent failure means "we tried and could not", a cancellation means "we
// deliberately did not try, because replaying this would now be wrong".
// Collapsing the two would hide the most important thing an operator can learn
// from this queue -- that a stale mutation was caught before it was re-applied.
//
// No status predicate: the worker cancels from 'retrying' (it has already
// claimed the entry), while the admin API cancels from 'pending'.
func (m *DeadLetterQueueManager) CancelEntry(
	ctx context.Context,
	id uuid.UUID,
	reason string,
) error {
	query := `
		UPDATE dead_letter_queue
		SET status = 'cancelled',
		    failure_reason = $2,
		    resolved_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1`

	_, err := m.db.ExecContext(ctx, query, id, reason)
	if err != nil {
		return fmt.Errorf("failed to cancel entry: %w", err)
	}

	logger.Warning("DLQ entry %s cancelled: %s", id, reason)
	return nil
}

// ============================================================================
// FENCING QUERIES
// ============================================================================
//
// A DLQ retry fires minutes after the original command failed, so it replays
// STALE INTENT. These queries re-read the CURRENT desired state from the
// database immediately before re-dispatch, so the worker can reassert the
// intent only if it still holds -- and cancel otherwise.
//
// The hazard they close is NOT double-apply, it is WRONG-apply:
//
//	delete interface wg5 -> dispatch fails -> entry queued
//	  -> operator re-creates wg5
//	    -> retry fires -> deletes the NEW wg5
//
// The identical shape applies to peer.remove, where it would revoke a peer that
// was legitimately re-added in the interim. Both are silent, and both are
// strictly worse than the dropped command the queue exists to recover.

// InterfaceDeleteIntentHolds reports whether "this interface should not exist"
// is STILL true: the intent holds only while no row for that interface name
// exists on that agent.
//
// wireguard_interfaces has no soft-delete column (verified against the live
// schema: the only lifecycle column is `status`, and `status = 'inactive'`
// means STOPPED, not deleted -- a stopped interface is still a configured
// interface that must not be deleted out from under the operator). So presence
// of the row is exactly the signal: if it is back, somebody wants it, and the
// queued delete is stale.
func (m *DeadLetterQueueManager) InterfaceDeleteIntentHolds(
	ctx context.Context,
	agentID string,
	interfaceName string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM wireguard_interfaces
			WHERE agent_id = $1 AND interface_name = $2
		)`

	var exists bool
	if err := m.db.QueryRowContext(ctx, query, agentID, interfaceName).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check interface delete intent: %w", err)
	}

	// The row is back (or never left): the delete is no longer what the database
	// wants. Intent does not hold.
	return !exists, nil
}

// PeerRemoveIntentHolds reports whether "this peer should not be on this
// interface" is STILL true: the intent holds only while no LIVE peer row with
// that public key exists on that interface.
//
// LIVE means pending_deletion = false. It deliberately does NOT mean
// is_active = true, and that distinction is the whole correctness of this
// function:
//
//	is_active on wireguard_peers is AGENT-REPORTED LIVENESS -- it is written
//	from the agent's metrics report (database_metrics_writer_vpn.go), i.e. it
//	reflects whether the peer was last seen handshaking. A perfectly legitimate,
//	fully authorized peer whose laptop is closed has is_active = false. On the
//	live database 187 peers sit at is_active = false, pending_deletion = false.
//
// So a guard keyed on "no ACTIVE peer row" would classify every offline-but-
// authorized peer as absent, let the retry through, and REVOKE it -- committing
// the exact wrong-apply the guard exists to prevent. pending_deletion is the
// real soft-delete marker (it is what the bulk delete path sets), and
// `pending_deletion = false` is the live-peer predicate the rest of the
// codebase already uses (interface_migration_helpers.go).
func (m *DeadLetterQueueManager) PeerRemoveIntentHolds(
	ctx context.Context,
	agentID string,
	interfaceName string,
	publicKey string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE i.agent_id = $1
			  AND i.interface_name = $2
			  AND p.public_key = $3
			  AND p.pending_deletion = false
		)`

	var exists bool
	err := m.db.QueryRowContext(ctx, query, agentID, interfaceName, publicKey).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check peer remove intent: %w", err)
	}

	// A live peer row with this key is back on this interface: removing it is no
	// longer what the database wants. Intent does not hold.
	return !exists, nil
}

// OpenVPNInterfaceStatusIntentHolds reports whether "this OpenVPN interface is
// still meant to be <wantStatus>" is TRUE.
//
// Unlike the WireGuard interface handlers, the OpenVPN control handlers persist
// the REQUESTED state before dispatching (updateOpenVPNInterfaceStatus writes
// 'active' on start and 'inactive' on stop whether or not the send lands). That
// makes openvpn_interfaces.status a durable record of operator INTENT, which is
// what a fence needs: it can be re-read minutes later and still mean something.
//
// Intent holds only while the row still carries the status the queued command was
// dispatched to achieve. If the opposite verb has been issued since, the queued
// entry is stale -- replaying a stop over a deliberate start would take the
// service down again for a request nobody is waiting on.
//
// A VANISHED interface (no row) means intent does NOT hold: the interface has
// been deleted, so neither starting nor stopping it is what the database wants,
// and openvpn.interface.delete owns that teardown.
func (m *DeadLetterQueueManager) OpenVPNInterfaceStatusIntentHolds(
	ctx context.Context,
	agentID string,
	interfaceName string,
	wantStatus string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM openvpn_interfaces
			WHERE agent_id = $1 AND interface_name = $2 AND status = $3
		)`

	var holds bool
	if err := m.db.QueryRowContext(ctx, query, agentID, interfaceName, wantStatus).Scan(&holds); err != nil {
		return false, fmt.Errorf("failed to check openvpn interface status intent: %w", err)
	}

	return holds, nil
}

// OpenVPNInterfaceDeleteIntentHolds reports whether "this OpenVPN interface
// should not exist on this agent" is STILL true. It is the OpenVPN sibling of
// InterfaceDeleteIntentHolds and works the same way: the delete handler drops the
// row unconditionally, so a row that is BACK means the interface was re-created
// after the queued delete was dispatched, and replaying that delete would destroy
// a live, wanted interface.
func (m *DeadLetterQueueManager) OpenVPNInterfaceDeleteIntentHolds(
	ctx context.Context,
	agentID string,
	interfaceName string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM openvpn_interfaces
			WHERE agent_id = $1 AND interface_name = $2
		)`

	var exists bool
	if err := m.db.QueryRowContext(ctx, query, agentID, interfaceName).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check openvpn interface delete intent: %w", err)
	}

	// The row is back (or never left): the delete is no longer what the database
	// wants. Intent does not hold.
	return !exists, nil
}

// OverlayNamespaceDeleteIntentHolds reports whether "this peer's overlay
// namespace should be torn down" is STILL true.
//
// It is keyed on the PEER, not on an interface name, because an overlay
// namespace has no interface of its own -- its identity is entirely derived from
// the peer (ns-<peer_name>, /etc/wireguard/<peer_name>.conf). peer_id is the
// stable key; peer_name is not, because a rename changes it.
//
// Intent holds while no LIVE peer row with that id exists. LIVE means
// pending_deletion = false, mirroring PeerRemoveIntentHolds: a row still flagged
// pending_deletion is a delete that has not finished, which is exactly the case
// the retry is FOR. A row that is gone entirely also means the delete is still
// wanted (the namespace may well be orphaned on the box).
func (m *DeadLetterQueueManager) OverlayNamespaceDeleteIntentHolds(
	ctx context.Context,
	peerID int,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM wireguard_peers
			WHERE id = $1 AND pending_deletion = false
		)`

	var exists bool
	if err := m.db.QueryRowContext(ctx, query, peerID).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check overlay namespace delete intent: %w", err)
	}

	// A live peer row is back: tearing its namespace down is no longer what the
	// database wants. Intent does not hold.
	return !exists, nil
}

// ============================================================================
// WAVE 5 FENCES -- declarative full-state pushes
// ============================================================================
//
// These two fences differ in KIND from the ones above, and the difference is
// what makes them honest rather than invented.
//
// The fences above ask an EXISTENCE question ("is the interface back?", "is the
// peer live again?"). These two cannot: a blocklist config and a tunnel set are
// not objects that come and go, they are values that get overwritten. The stale-
// intent risk is therefore not "the object returned" but "a NEWER value was
// pushed while this one sat in the queue" -- replaying the older payload would
// silently REVERT it. That is the exact trap that disqualified
// openvpn.interface.update (retry_worker.go): a config SNAPSHOT that cannot be
// told apart from a newer one, with no version stamp to compare against.
//
// What rescues these two is that the payload is not an opaque blob -- it is an
// EXACT, INJECTIVE projection of persisted rows that the dispatch site writes
// BEFORE it sends:
//
//	dns.blocklist.config -> dns_blocklist_config, keyed on agent_id, which is the
//	    PRIMARY KEY (the upsert's ON CONFLICT (agent_id) proves the uniqueness).
//	    The 5 payload fields map 1:1 to 5 scalar columns.
//	tcp.tunnels.sync     -> tcp_tunnels rows for the agent, filtered `enabled`,
//	    ordered by tcp_port. The payload IS that projection, built by the same
//	    function the fence calls.
//
// So equality IS the freshness check, and it needs no version column: if the
// queued payload still equals what the database says the agent should have, the
// push is the current intent and replaying it converges. If ANYTHING was changed
// since, the row differs, the fence refuses, and the entry is cancelled instead
// of reverting the newer value. This is strictly stronger than an existence
// probe, and it is the check openvpn.interface.update could not have.

// DNSBlocklistConfigIntentHolds reports whether the queued blocklist push is
// STILL what the database wants for this agent.
//
// Intent holds iff the persisted row projects to exactly the queued payload. A
// row that has changed since (any of the 5 fields) means a newer PUT landed
// while this entry was queued; replaying the old one would revert the operator's
// newer choice -- e.g. re-enabling a blocklist they just turned off.
//
// A MISSING row cannot hold: getDNSBlocklistConfig synthesizes defaults for a
// missing row, and defaults are not evidence that anybody asked for this push.
// The dispatch site always upserts before dispatching, so an absent row means the
// intent was never durably recorded (or was removed) -- either way, do not replay.
func (m *DeadLetterQueueManager) DNSBlocklistConfigIntentHolds(
	ctx context.Context,
	agentID string,
	queued map[string]interface{},
) (bool, error) {
	var cfg DNSBlocklistConfig
	cfg.AgentID = agentID
	err := m.db.QueryRowContext(ctx,
		`SELECT enabled, sources, update_frequency,
		        COALESCE(custom_sources, ''), COALESCE(allowlist_domains, '')
		 FROM dns_blocklist_config WHERE agent_id = $1`,
		agentID).Scan(&cfg.Enabled, &cfg.Sources, &cfg.UpdateFrequency,
		&cfg.CustomSources, &cfg.AllowlistDomains)
	if err == sql.ErrNoRows {
		// No durable record of this intent. Refuse rather than replay.
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check dns blocklist config intent: %w", err)
	}

	same, err := trackedPayloadsEquivalent(dnsBlocklistCommandPayload(&cfg), queued)
	if err != nil {
		return false, fmt.Errorf("failed to compare dns blocklist config intent: %w", err)
	}
	return same, nil
}

// TCPTunnelsSyncIntentHolds reports whether the queued tunnel set is STILL what
// the database wants for this agent.
//
// Intent holds iff the enabled tcp_tunnels rows for the agent project to exactly
// the queued payload. This fence is MANDATORY, not decorative: the agent handler
// is a full-state reconcile that STOPS every tunnel absent from the list, so
// replaying a stale set would tear down tunnels created since the entry was
// queued.
//
// An EMPTY set is a legitimate desired state ("no tunnels"), and it is compared
// like any other: if the payload says empty and the database says empty, the
// intent holds and the reconcile may replay.
func (m *DeadLetterQueueManager) TCPTunnelsSyncIntentHolds(
	ctx context.Context,
	agentID string,
	queued map[string]interface{},
) (bool, error) {
	// Same projection the dispatch site pushes: enabled only, ordered by tcp_port.
	rows, err := m.db.QueryContext(ctx,
		`SELECT interface_name, tcp_port, wg_port
		 FROM tcp_tunnels
		 WHERE agent_id = $1 AND enabled = true
		 ORDER BY tcp_port ASC`, agentID)
	if err != nil {
		return false, fmt.Errorf("failed to check tcp tunnels intent: %w", err)
	}
	defer rows.Close()

	var tunnels []TCPTunnel
	for rows.Next() {
		var t TCPTunnel
		if err := rows.Scan(&t.InterfaceName, &t.TCPPort, &t.WGPort); err != nil {
			return false, fmt.Errorf("failed to scan tcp tunnel intent row: %w", err)
		}
		t.Enabled = true
		tunnels = append(tunnels, t)
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("failed to read tcp tunnels intent: %w", err)
	}

	same, err := trackedPayloadsEquivalent(tcpTunnelsCommandPayload(tunnels), queued)
	if err != nil {
		return false, fmt.Errorf("failed to compare tcp tunnels intent: %w", err)
	}
	return same, nil
}

// GetEntryByID retrieves an entry by ID
func (m *DeadLetterQueueManager) GetEntryByID(
	ctx context.Context,
	id uuid.UUID,
) (*DeadLetterQueueEntry, error) {
	query := `
		SELECT
			id, command_id, command_type, agent_id, user_id,
			failure_reason, error_code, error_details, stack_trace,
			retry_count, max_retries, next_retry_at, last_retry_at,
			initial_backoff_ms, max_backoff_ms, backoff_multiplier,
			status, nonce, original_timestamp,
			created_at, updated_at, resolved_at, metadata, tags, priority
		FROM dead_letter_queue
		WHERE id = $1`

	return m.scanDLQEntry(m.db.QueryRowContext(ctx, query, id))
}

// QueryEntries queries DLQ entries with filter
func (m *DeadLetterQueueManager) QueryEntries(
	ctx context.Context,
	filter *DLQFilter,
) ([]*DeadLetterQueueEntry, error) {
	query, args := buildDLQQuery(filter)

	rows, err := m.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query DLQ entries: %w", err)
	}
	defer rows.Close()

	entries := make([]*DeadLetterQueueEntry, 0)
	for rows.Next() {
		entry, err := m.scanDLQEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating DLQ entries: %w", err)
	}

	return entries, nil
}

// CountEntries counts DLQ entries matching filter
func (m *DeadLetterQueueManager) CountEntries(
	ctx context.Context,
	filter *DLQFilter,
) (int, error) {
	query, args := buildDLQCountQuery(filter)

	var count int
	err := m.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count DLQ entries: %w", err)
	}

	return count, nil
}

// GetStatistics retrieves DLQ statistics
func (m *DeadLetterQueueManager) GetStatistics(
	ctx context.Context,
) (map[string]interface{}, error) {
	query := `SELECT * FROM dlq_statistics`

	var stats struct {
		PendingCount          int
		RetryingCount         int
		ResolvedCount         int
		PermanentFailureCount int
		CancelledCount        int
		AvgRetriesToSuccess   sql.NullFloat64
		MaxRetryCount         sql.NullInt64
		AffectedAgents        int
		AffectedUsers         int
		OldestPending         sql.NullTime
		ReadyForRetry         int
	}

	err := m.db.QueryRowContext(ctx, query).Scan(
		&stats.PendingCount,
		&stats.RetryingCount,
		&stats.ResolvedCount,
		&stats.PermanentFailureCount,
		&stats.CancelledCount,
		&stats.AvgRetriesToSuccess,
		&stats.MaxRetryCount,
		&stats.AffectedAgents,
		&stats.AffectedUsers,
		&stats.OldestPending,
		&stats.ReadyForRetry,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get DLQ statistics: %w", err)
	}

	result := map[string]interface{}{
		"pending_count":           stats.PendingCount,
		"retrying_count":          stats.RetryingCount,
		"resolved_count":          stats.ResolvedCount,
		"permanent_failure_count": stats.PermanentFailureCount,
		"cancelled_count":         stats.CancelledCount,
		"affected_agents":         stats.AffectedAgents,
		"affected_users":          stats.AffectedUsers,
		"ready_for_retry":         stats.ReadyForRetry,
	}

	if stats.AvgRetriesToSuccess.Valid {
		result["avg_retries_to_success"] = stats.AvgRetriesToSuccess.Float64
	}

	if stats.MaxRetryCount.Valid {
		result["max_retry_count"] = stats.MaxRetryCount.Int64
	}

	if stats.OldestPending.Valid {
		result["oldest_pending"] = stats.OldestPending.Time
	}

	return result, nil
}

// CleanupResolved removes resolved entries older than retention period
func (m *DeadLetterQueueManager) CleanupResolved(
	ctx context.Context,
	retentionDays int,
) (int, error) {
	query := `SELECT cleanup_resolved_dlq_entries($1)`

	var deletedCount int
	err := m.db.QueryRowContext(ctx, query, retentionDays).Scan(&deletedCount)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup resolved entries: %w", err)
	}

	logger.Info("Cleaned up %d resolved DLQ entries", deletedCount)
	return deletedCount, nil
}

// scanDLQEntry scans a database row into a DeadLetterQueueEntry
func (m *DeadLetterQueueManager) scanDLQEntry(scanner interface {
	Scan(dest ...interface{}) error
}) (*DeadLetterQueueEntry, error) {
	var entry DeadLetterQueueEntry
	var errorCode, stackTrace, nonce sql.NullString
	var errorDetails, metadata sql.NullString
	var nextRetryAt, lastRetryAt, resolvedAt sql.NullTime
	var tags []string

	err := scanner.Scan(
		&entry.ID,
		&entry.CommandID,
		&entry.CommandType,
		&entry.AgentID,
		&entry.UserID,
		&entry.FailureReason,
		&errorCode,
		&errorDetails,
		&stackTrace,
		&entry.RetryCount,
		&entry.MaxRetries,
		&nextRetryAt,
		&lastRetryAt,
		&entry.InitialBackoffMs,
		&entry.MaxBackoffMs,
		&entry.BackoffMultiplier,
		&entry.Status,
		&nonce,
		&entry.OriginalTimestamp,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&resolvedAt,
		&metadata,
		pq.Array(&tags),
		&entry.Priority,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to scan DLQ entry: %w", err)
	}

	// Convert nullable fields
	entry.ErrorCode = fromNullString(errorCode)
	entry.StackTrace = fromNullString(stackTrace)
	entry.Nonce = fromNullString(nonce)
	entry.NextRetryAt = fromNullTime(nextRetryAt)
	entry.LastRetryAt = fromNullTime(lastRetryAt)
	entry.ResolvedAt = fromNullTime(resolvedAt)
	entry.Tags = tags

	// Parse JSON fields
	if errorDetails.Valid {
		if err := json.Unmarshal([]byte(errorDetails.String), &entry.ErrorDetails); err != nil {
			return nil, fmt.Errorf("failed to unmarshal error_details: %w", err)
		}
	}

	if metadata.Valid {
		if err := json.Unmarshal([]byte(metadata.String), &entry.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &entry, nil
}
