package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// peerEventQueueBuffer bounds the in-memory event queue. It is a burst shock
// absorber: peer events pass a 30s debounce before reaching the batcher, so the
// steady-state arrival rate is far below drain capacity, but a reconnect storm
// can enqueue many events between flushes. Sized generously (each queued
// *PeerActivityEventBatch is ~150 B, so 50k ~= 7.5 MB) so AddEvent's
// non-blocking send does not drop under realistic bursts.
const peerEventQueueBuffer = 50000

// PeerActivityEventBatch represents a batch of peer activity events for efficient DB writes
type PeerActivityEventBatch struct {
	EventType        string
	PeerPublicKey    string
	PeerEndpoint     string
	AllowedIPs       string
	InterfaceName    string
	AgentID          string
	DisconnectReason string
	LastHandshake    *time.Time
	Timestamp        time.Time
}

// PeerEventBatcher batches peer activity events to reduce database contention
type PeerEventBatcher struct {
	gateway       *Gateway
	eventQueue    chan *PeerActivityEventBatch
	batchSize     int
	flushInterval time.Duration
	shutdownCh    chan struct{}
	wg            sync.WaitGroup
}

// NewPeerEventBatcher creates a new peer event batcher
func NewPeerEventBatcher(gateway *Gateway, batchSize int, flushInterval time.Duration) *PeerEventBatcher {
	return &PeerEventBatcher{
		gateway:       gateway,
		eventQueue:    make(chan *PeerActivityEventBatch, peerEventQueueBuffer),
		batchSize:     batchSize,
		flushInterval: flushInterval,
		shutdownCh:    make(chan struct{}),
	}
}

// Start starts the batch processor
func (b *PeerEventBatcher) Start() {
	b.wg.Add(1)
	go b.processBatches()
	logger.Info("PeerEventBatcher started (batch_size=%d, flush_interval=%v)", b.batchSize, b.flushInterval)
}

// Stop stops the batch processor and flushes remaining events
func (b *PeerEventBatcher) Stop() {
	close(b.shutdownCh)
	b.wg.Wait()
	logger.Info("PeerEventBatcher stopped")
}

// AddEvent adds a peer event to the batch queue
func (b *PeerEventBatcher) AddEvent(event *PeerActivityEventBatch) {
	select {
	case b.eventQueue <- event:
		// Event enqueued successfully
	default:
		// Queue full - log warning
		logger.Warning("PeerEventBatcher queue full (buffer: %d), dropping event for peer %s", peerEventQueueBuffer, shortKey(event.PeerPublicKey))
	}
}

// processBatches processes events in batches
func (b *PeerEventBatcher) processBatches() {
	defer b.wg.Done()

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	batch := make([]*PeerActivityEventBatch, 0, b.batchSize)

	for {
		select {
		case event := <-b.eventQueue:
			batch = append(batch, event)

			// Flush if batch is full
			if len(batch) >= b.batchSize {
				b.flushBatch(batch)
				batch = batch[:0] // Clear batch
			}

		case <-ticker.C:
			// Periodic flush
			if len(batch) > 0 {
				b.flushBatch(batch)
				batch = batch[:0] // Clear batch
			}

		case <-b.shutdownCh:
			// Shutdown - flush remaining events
			if len(batch) > 0 {
				b.flushBatch(batch)
			}
			// Drain remaining events from queue
			for {
				select {
				case event := <-b.eventQueue:
					batch = append(batch, event)
					if len(batch) >= b.batchSize {
						b.flushBatch(batch)
						batch = batch[:0]
					}
				default:
					// Queue drained - final flush
					if len(batch) > 0 {
						b.flushBatch(batch)
					}
					return
				}
			}
		}
	}
}

// flushBatch writes a batch of events to the database with multi-row statements:
// one batched peer-id lookup, one multi-row INSERT into peer_activity_events, and
// one multi-row UPSERT into peer_connection_state -- 3 round-trips per batch
// instead of the former ~3 per event (a lookup + insert + upsert each). The whole
// batch is one atomic transaction: all events land or none do.
func (b *PeerEventBatcher) flushBatch(batch []*PeerActivityEventBatch) {
	if len(batch) == 0 {
		return
	}
	startTime := time.Now()
	db := b.gateway.dbManager.GetDB()
	ctx := context.Background()

	// Resolve peer IDs for every distinct (public_key, interface, agent) tuple in
	// one query; misses fall back to the historical "unknown_<key>" sentinel.
	peerIDs := b.batchResolvePeerIDs(ctx, db, batch)

	tx, err := db.Begin()
	if err != nil {
		logger.Error("PeerEventBatcher: Failed to begin transaction: %v", err)
		return
	}
	defer func() { _ = tx.Rollback() }() // no-op after a successful Commit

	// --- Multi-row INSERT into peer_activity_events -------------------------
	// event_id is UNIQUE; ON CONFLICT DO NOTHING preserves the old per-row
	// "skip duplicate, keep going" behavior, now atomically for the batch.
	const eventCols = 11
	eventPlaceholders := make([]string, 0, len(batch))
	eventArgs := make([]interface{}, 0, len(batch)*eventCols)
	pos := 1
	for _, event := range batch {
		peerID := peerIDs[peerTupleKey(event.PeerPublicKey, event.InterfaceName, event.AgentID)]
		eventID := fmt.Sprintf("%s_%s_%d", event.EventType, event.InterfaceName, event.Timestamp.UnixNano())
		ph := make([]string, eventCols)
		for i := 0; i < eventCols; i++ {
			ph[i] = fmt.Sprintf("$%d", pos)
			pos++
		}
		eventPlaceholders = append(eventPlaceholders, "("+strings.Join(ph, ",")+")")
		eventArgs = append(eventArgs,
			eventID, peerID, event.PeerPublicKey, event.PeerEndpoint, event.AllowedIPs,
			event.AgentID, event.InterfaceName, event.EventType, event.Timestamp,
			event.LastHandshake, event.DisconnectReason,
		)
	}
	// #nosec G202 -- the concatenated part is only positional placeholders ($N)
	// generated from a counter, never user input; every value is passed as a
	// parameterized argument to ExecContext below.
	eventSQL := `INSERT INTO peer_activity_events (
		event_id, peer_id, peer_public_key, peer_endpoint, allowed_ips, server_id,
		interface_name, event_type, event_timestamp, last_handshake, disconnect_reason
	) VALUES ` + strings.Join(eventPlaceholders, ",") + ` ON CONFLICT (event_id) DO NOTHING`
	if _, err := tx.ExecContext(ctx, eventSQL, eventArgs...); err != nil {
		logger.Error("PeerEventBatcher: batch event insert failed (%d events): %v", len(batch), err)
		return
	}

	// --- Multi-row UPSERT into peer_connection_state ------------------------
	// The PK is (peer_public_key, interface_name). A single INSERT ... ON
	// CONFLICT DO UPDATE errors if the same conflict target appears twice in one
	// VALUES list, so collapse the batch to the LAST event per (key, iface) --
	// matching the old sequential-upsert "last write wins" semantics.
	type stateRow struct {
		key, iface, endpoint string
		connected            bool
		lastHandshake        *time.Time
	}
	order := make([]string, 0, len(batch))
	latest := make(map[string]stateRow, len(batch))
	for _, event := range batch {
		k := peerTupleKey(event.PeerPublicKey, event.InterfaceName, "")
		if _, seen := latest[k]; !seen {
			order = append(order, k)
		}
		latest[k] = stateRow{
			key:           event.PeerPublicKey,
			iface:         event.InterfaceName,
			endpoint:      event.PeerEndpoint,
			connected:     event.EventType == "connected",
			lastHandshake: event.LastHandshake,
		}
	}
	statePlaceholders := make([]string, 0, len(order))
	stateArgs := make([]interface{}, 0, len(order)*5)
	pos = 1
	for _, k := range order {
		s := latest[k]
		statePlaceholders = append(statePlaceholders,
			fmt.Sprintf("($%d,$%d,$%d,NOW(),$%d,$%d)", pos, pos+1, pos+2, pos+3, pos+4))
		pos += 5
		stateArgs = append(stateArgs, s.key, s.iface, s.connected, s.endpoint, s.lastHandshake)
	}
	// #nosec G202 -- concatenation is only positional placeholders ($N) from a
	// counter; every value is a parameterized ExecContext argument.
	stateSQL := `INSERT INTO peer_connection_state (
		peer_public_key, interface_name, is_connected, last_state_change,
		last_endpoint, last_handshake
	) VALUES ` + strings.Join(statePlaceholders, ",") + `
		ON CONFLICT (peer_public_key, interface_name) DO UPDATE SET
			is_connected = EXCLUDED.is_connected,
			last_state_change = NOW(),
			last_endpoint = EXCLUDED.last_endpoint,
			last_handshake = EXCLUDED.last_handshake`
	if _, err := tx.ExecContext(ctx, stateSQL, stateArgs...); err != nil {
		logger.Error("PeerEventBatcher: batch state upsert failed (%d rows): %v", len(order), err)
		return
	}

	if err := tx.Commit(); err != nil {
		logger.Error("PeerEventBatcher: Failed to commit transaction: %v", err)
		return
	}

	duration := time.Since(startTime)
	logger.Info("PeerEventBatcher: Flushed %d events (%d state rows) in %v (%.2f events/sec)",
		len(batch), len(order), duration, float64(len(batch))/duration.Seconds())
}

// peerTupleKey builds a stable map key from identity fields. Pass "" for agent
// to key by (public_key, interface) only (the connection-state PK).
func peerTupleKey(publicKey, iface, agent string) string {
	return publicKey + "\x00" + iface + "\x00" + agent
}

// shortKey returns the first 8 chars of a key for log/sentinel use, guarding
// against keys shorter than 8 (real WireGuard keys are 44 chars).
func shortKey(k string) string {
	if len(k) > 8 {
		return k[:8]
	}
	return k
}

// batchResolvePeerIDs resolves peer IDs for every distinct (public_key,
// interface, agent) tuple in the batch with a single query. Tuples with no
// matching peer fall back to the historical "unknown_<shortkey>" sentinel,
// matching getPeerIDFromDatabase's per-event behavior. On query error every
// tuple keeps its fallback so the flush still persists (with sentinel peer_ids).
func (b *PeerEventBatcher) batchResolvePeerIDs(ctx context.Context, db *sql.DB, batch []*PeerActivityEventBatch) map[string]string {
	result := make(map[string]string, len(batch))
	type tuple struct{ key, iface, agent string }
	distinct := make(map[string]tuple)
	for _, e := range batch {
		tk := peerTupleKey(e.PeerPublicKey, e.InterfaceName, e.AgentID)
		if _, ok := distinct[tk]; !ok {
			distinct[tk] = tuple{e.PeerPublicKey, e.InterfaceName, e.AgentID}
			result[tk] = "unknown_" + shortKey(e.PeerPublicKey)
		}
	}
	if len(distinct) == 0 {
		return result
	}

	placeholders := make([]string, 0, len(distinct))
	args := make([]interface{}, 0, len(distinct)*3)
	pos := 1
	for _, t := range distinct {
		placeholders = append(placeholders, fmt.Sprintf("($%d,$%d,$%d)", pos, pos+1, pos+2))
		pos += 3
		args = append(args, t.key, t.iface, t.agent)
	}
	// #nosec G202 -- concatenation is only positional placeholders ($N) from a
	// counter; every value is a parameterized QueryContext argument.
	query := `SELECT p.public_key, i.interface_name, i.agent_id, p.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE (p.public_key, i.interface_name, i.agent_id) IN (` + strings.Join(placeholders, ",") + `)`
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Warning("PeerEventBatcher: batch peer-id lookup failed, using fallback IDs: %v", err)
		return result
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key, iface, agent, id string
		if err := rows.Scan(&key, &iface, &agent, &id); err != nil {
			continue
		}
		result[peerTupleKey(key, iface, agent)] = id
	}
	if err := rows.Err(); err != nil {
		logger.Warning("PeerEventBatcher: batch peer-id lookup failed, using fallback IDs: %v", err)
		return result
	}
	return result
}
