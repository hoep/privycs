package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Durable record of the routing and access rules a client is owed.
//
// The problem this solves: routing used to be dispatched as a fire-and-forget
// event when a client connected. A command that never reached its agent -- a
// gateway restart, a websocket teardown mid-flight -- took the intent with it.
// Nothing remembered that the client was still owed its rules, so it kept
// running with stale routing while reporting as healthy.
//
// Recording the intent BEFORE dispatching turns delivery into something that can
// be retried arbitrarily later: the row survives both ends restarting, and a
// reconnecting agent can be handed everything it still owes.

// ClientRoutingIntent is one outstanding or satisfied obligation.
type ClientRoutingIntent struct {
	ID             int64
	AgentID        string
	ClientID       int
	ClientProtocol string
	Command        string
	Args           map[string]interface{}
	ArgsHash       string
	DesiredAt      time.Time
	AppliedAt      *time.Time
	Attempts       int
	LastAttemptAt  *time.Time
	LastError      string
}

// Applied reports whether the agent has confirmed this intent.
func (i *ClientRoutingIntent) Applied() bool { return i.AppliedAt != nil }

// ClientRoutingIntentsRepository persists routing intents. It reuses the
// gateway's shared pool rather than holding its own handle.
type ClientRoutingIntentsRepository struct {
	connectionPool *ConnectionPoolManager
}

// NewClientRoutingIntentsRepository constructs a repository against an existing
// pool.
func NewClientRoutingIntentsRepository(pool *ConnectionPoolManager) (*ClientRoutingIntentsRepository, error) {
	if pool == nil {
		return nil, fmt.Errorf("connection pool is nil")
	}
	if pool.GetDB() == nil {
		return nil, fmt.Errorf("connection pool has no database")
	}
	return &ClientRoutingIntentsRepository{connectionPool: pool}, nil
}

// hashIntentArgs digests the arguments so an unchanged intent is recognisable
// without comparing whole documents. json.Marshal sorts map keys, so the same
// arguments always produce the same digest.
func hashIntentArgs(args map[string]interface{}) (string, string, error) {
	encoded, err := json.Marshal(args)
	if err != nil {
		return "", "", fmt.Errorf("encode intent args: %w", err)
	}
	sum := sha256.Sum256(encoded)
	return string(encoded), hex.EncodeToString(sum[:]), nil
}

// Record writes the intent as OUTSTANDING before the command is dispatched.
//
// Re-stating an intent replaces the previous one for the same
// (agent, client, protocol, command): these commands are declarative and carry
// the full desired set, so an older one has no value once a newer exists.
//
// Two cases are deliberately distinguished on conflict. Unchanged arguments of
// an intent that is still outstanding keep the failed-attempt history -- a
// client reconnecting with identical routing should not look like a fresh
// obligation. Changed arguments, or an intent that was already applied, start
// from zero: that desired state has not failed yet.
func (r *ClientRoutingIntentsRepository) Record(ctx context.Context, agentID string, clientID int, protocol, command string, args map[string]interface{}) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	encoded, hash, err := hashIntentArgs(args)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO client_routing_intents
			(agent_id, client_id, client_protocol, command, args, args_hash, desired_at, applied_at, attempts)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, NOW(), NULL, 0)
		ON CONFLICT (agent_id, client_id, client_protocol, command) DO UPDATE
		SET args       = EXCLUDED.args,
		    args_hash  = EXCLUDED.args_hash,
		    desired_at = NOW(),
		    applied_at = NULL,
		    attempts   = CASE WHEN client_routing_intents.args_hash = EXCLUDED.args_hash
		                       AND client_routing_intents.applied_at IS NULL
		                      THEN client_routing_intents.attempts ELSE 0 END,
		    last_error = CASE WHEN client_routing_intents.args_hash = EXCLUDED.args_hash
		                       AND client_routing_intents.applied_at IS NULL
		                      THEN client_routing_intents.last_error ELSE NULL END`,
		agentID, clientID, protocol, command, encoded, hash)
	if err != nil {
		return fmt.Errorf("record routing intent: %w", err)
	}
	return nil
}

// MarkApplied records that the agent confirmed the intent and resets the attempt
// count: attempts counts failed dispatches in a row, the number the dead-letter
// cap is compared against. Counting successes too made an intent that had been
// applied a few hundred times look exhausted the next time it was outstanding,
// so a reconnect dead-lettered it instead of re-sending it. Scoped by args_hash so
// a late acknowledgement for a superseded intent cannot mark the current desired
// state as satisfied -- that would be the handler-lies failure mode, one layer up.
func (r *ClientRoutingIntentsRepository) MarkApplied(ctx context.Context, agentID string, clientID int, protocol, command, argsHash string) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	_, err := db.ExecContext(ctx, `
		UPDATE client_routing_intents
		SET applied_at = NOW(), last_attempt_at = NOW(), attempts = 0, last_error = NULL
		WHERE agent_id = $1 AND client_id = $2 AND client_protocol = $3 AND command = $4
		  AND args_hash = $5`,
		agentID, clientID, protocol, command, argsHash)
	if err != nil {
		return fmt.Errorf("mark routing intent applied: %w", err)
	}
	return nil
}

// MarkFailed records an attempt that did not succeed. applied_at stays NULL, so
// the intent remains outstanding and will be re-dispatched.
func (r *ClientRoutingIntentsRepository) MarkFailed(ctx context.Context, agentID string, clientID int, protocol, command, argsHash, reason string) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	_, err := db.ExecContext(ctx, `
		UPDATE client_routing_intents
		SET attempts = attempts + 1, last_attempt_at = NOW(), last_error = $6
		WHERE agent_id = $1 AND client_id = $2 AND client_protocol = $3 AND command = $4
		  AND args_hash = $5`,
		agentID, clientID, protocol, command, argsHash, reason)
	if err != nil {
		return fmt.Errorf("mark routing intent failed: %w", err)
	}
	return nil
}

// ListOutstandingForAgent returns everything an agent still owes, oldest first so
// a reconnecting agent settles its longest-standing debt first.
func (r *ClientRoutingIntentsRepository) ListOutstandingForAgent(ctx context.Context, agentID string) ([]ClientRoutingIntent, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, agent_id, client_id, client_protocol, command, args::text, args_hash,
		       desired_at, applied_at, attempts, last_attempt_at, COALESCE(last_error, '')
		FROM client_routing_intents
		WHERE agent_id = $1 AND applied_at IS NULL
		ORDER BY desired_at ASC`, agentID)
	if err != nil {
		return nil, fmt.Errorf("list outstanding routing intents: %w", err)
	}
	defer rows.Close()

	var out []ClientRoutingIntent
	for rows.Next() {
		var it ClientRoutingIntent
		var argsText string
		if err := rows.Scan(&it.ID, &it.AgentID, &it.ClientID, &it.ClientProtocol, &it.Command,
			&argsText, &it.ArgsHash, &it.DesiredAt, &it.AppliedAt, &it.Attempts,
			&it.LastAttemptAt, &it.LastError); err != nil {
			return nil, fmt.Errorf("scan routing intent: %w", err)
		}
		if err := json.Unmarshal([]byte(argsText), &it.Args); err != nil {
			// A row we cannot decode cannot be replayed. Skipping it keeps the rest
			// of the agent's debt recoverable instead of failing the whole sweep.
			continue
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate routing intents: %w", err)
	}
	return out, nil
}

// ListOutstandingAll returns every unapplied intent across all agents, oldest
// first. This is the operator's view of which clients are running without the
// routing or access rules they were promised.
//
// Bounded by limit so one badly broken agent cannot make the dashboard query
// unbounded; the count is reported separately by CountOutstanding, so a truncated
// list still shows the true total.
func (r *ClientRoutingIntentsRepository) ListOutstandingAll(ctx context.Context, limit int) ([]ClientRoutingIntent, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, agent_id, client_id, client_protocol, command, args::text, args_hash,
		       desired_at, applied_at, attempts, last_attempt_at, COALESCE(last_error, '')
		FROM client_routing_intents
		WHERE applied_at IS NULL
		ORDER BY desired_at ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("list outstanding routing intents: %w", err)
	}
	defer rows.Close()

	var out []ClientRoutingIntent
	for rows.Next() {
		var it ClientRoutingIntent
		var argsText string
		if err := rows.Scan(&it.ID, &it.AgentID, &it.ClientID, &it.ClientProtocol, &it.Command,
			&argsText, &it.ArgsHash, &it.DesiredAt, &it.AppliedAt, &it.Attempts,
			&it.LastAttemptAt, &it.LastError); err != nil {
			return nil, fmt.Errorf("scan routing intent: %w", err)
		}
		_ = json.Unmarshal([]byte(argsText), &it.Args)
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate routing intents: %w", err)
	}
	return out, nil
}

// CountOutstanding reports how many intents are unapplied, overall or for one
// agent when agentID is non-empty. Used to surface degraded clients.
func (r *ClientRoutingIntentsRepository) CountOutstanding(ctx context.Context, agentID string) (int, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return 0, fmt.Errorf("failed to get database connection")
	}
	var n int
	var err error
	if agentID == "" {
		err = db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM client_routing_intents WHERE applied_at IS NULL`).Scan(&n)
	} else {
		err = db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM client_routing_intents WHERE applied_at IS NULL AND agent_id = $1`,
			agentID).Scan(&n)
	}
	if err != nil {
		return 0, fmt.Errorf("count outstanding routing intents: %w", err)
	}
	return n, nil
}

// intentClientTables maps a protocol to the table its client lives in. An
// unknown protocol is not looked up: the CHECK constraint keeps the column to
// these three, and guessing a table name would be worse than skipping the check.
var intentClientTables = map[string]string{
	"openvpn":   "openvpn_clients",
	"wireguard": "wireguard_peers",
	"ipsec":     "ipsec_connections",
}

// ClientStillExists reports whether the client an intent belongs to is still
// present.
//
// This is what keeps a deleted client from leaving an obligation that is
// re-dispatched on every reconnect until it burns through its attempts. It
// covers all three protocols and every deletion path -- including ones written
// later -- which eager cleanup at each delete site cannot: a new delete path
// that forgets to call the cleanup would silently reintroduce the leak, whereas
// this check simply sees the row is gone.
//
// An unknown protocol or a failed lookup answers true, so a check that cannot be
// performed never causes a live client's routing to be dropped.
func (r *ClientRoutingIntentsRepository) ClientStillExists(ctx context.Context, clientID int, protocol string) bool {
	table, known := intentClientTables[protocol]
	if !known {
		return true
	}
	db := r.connectionPool.GetDB()
	if db == nil {
		return true
	}
	var exists bool
	// #nosec G201 -- table comes from intentClientTables, a fixed map, never from input.
	err := db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1)`, table), clientID).Scan(&exists)
	if err != nil {
		return true
	}
	return exists
}

// DeleteIntent removes a single intent by its own id. Used when the client it
// belongs to has gone.
func (r *ClientRoutingIntentsRepository) DeleteIntent(ctx context.Context, id int64) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM client_routing_intents WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete routing intent: %w", err)
	}
	return nil
}

// DeleteRoutingIntentsForClient removes a client's intents once the client
// itself is gone, so a deleted client cannot leave an obligation that is
// re-dispatched on every reconnect until it exhausts its attempts.
//
// Takes a *sql.DB rather than the pool so it can be called from the client
// repositories, which own the delete and are the single point both the direct
// and the deferred deletion paths pass through.
//
// This is the only deletion of an intent, and it is keyed on the client being
// removed -- never on "absent from the desired set". A reconciler that deletes
// because something is missing from its own view is how live routing gets
// destroyed during a partial read.
func DeleteRoutingIntentsForClient(ctx context.Context, db *sql.DB, clientID int, protocol string) error {
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	_, err := db.ExecContext(ctx,
		`DELETE FROM client_routing_intents WHERE client_id = $1 AND client_protocol = $2`,
		clientID, protocol)
	if err != nil {
		return fmt.Errorf("delete routing intents for client: %w", err)
	}
	return nil
}
