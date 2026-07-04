//go:build integration

package main

// Load / throughput validation for the PeerEventBatcher (production plan §3.6:
// "Batcher-Zahlen (50/500 ms) unter realer Last validieren"). Runs against a
// REAL PostgreSQL container (testcontainers) with the full production schema, so
// the flush transaction, the per-event peer-id lookup, and the connection-state
// upsert all exercise the real query path under a burst.
//
// What this pins:
//   - No data loss under a burst that fits the 5000-event buffer: every event
//     enqueued is persisted to peer_activity_events.
//   - The connection-state upsert collapses repeated events per (peer,iface)
//     to exactly one peer_connection_state row.
//   - A throughput number (events/sec) is reported for regression tracking.
//
// Tagged `integration`; excluded from the default unit run, executed by the
// testcontainers CI job and `make test-integration`.

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"testing"
	"time"
)

// loadTestPeerKey returns a deterministic, unique, 44-char (WireGuard-shaped)
// public key for index i so peer_public_key (varchar(44) NOT NULL) is satisfied.
func loadTestPeerKey(i int) string {
	var b [32]byte
	binary.BigEndian.PutUint64(b[:8], uint64(i)) // #nosec G115 -- test index, always >= 0
	return base64.StdEncoding.EncodeToString(b[:])
}

func TestLoadPeerEventBatcher_BurstNoLossAndThroughput(t *testing.T) {
	g, db := newIntegrationGateway(t)

	const (
		numPeers      = 400
		eventsPerPeer = 10
		totalEvents   = numPeers * eventsPerPeer // 4000
		batchSize     = 50                       // production PeerEventBatcher batch size
		flushInterval = 500 * time.Millisecond   // production flush interval
	)
	// NOTE on burst capacity: the flusher is single-threaded and stalls the queue
	// during each ~50-event DB transaction, so an *instantaneous* burst at/above
	// the 5000-event channel buffer drops a few events (AddEvent's non-blocking
	// send, by design). 4000 stays comfortably under the buffer with >1000 slots
	// of headroom, so even if the flusher drains nothing during the enqueue burst
	// every event is retained -- a deterministic no-loss assertion. In production
	// this margin is never approached: peer events pass a 30s debounce before
	// reaching the batcher, so the real arrival rate is far below buffer capacity.

	batcher := NewPeerEventBatcher(g, batchSize, flushInterval)
	batcher.Start()

	base := time.Now().Add(-time.Hour) // stable, in the past

	start := time.Now()
	// Interleave rounds so a peer's events span multiple batches (realistic) and
	// the per-(peer,iface) upsert is exercised repeatedly.
	k := 0
	for round := 0; round < eventsPerPeer; round++ {
		for peer := 0; peer < numPeers; peer++ {
			eventType := "connected"
			if round%2 == 1 {
				eventType = "disconnected"
			}
			batcher.AddEvent(&PeerActivityEventBatch{
				EventType:     eventType,
				PeerPublicKey: loadTestPeerKey(peer),
				PeerEndpoint:  "203.0.113.7:51820",
				AllowedIPs:    "10.0.0.2/32",
				InterfaceName: fmt.Sprintf("wg%d", peer%20),                 // fixed per peer -> 500 (peer,iface) pairs
				AgentID:       "loadtest-agent",                             // -> server_id (NOT NULL)
				Timestamp:     base.Add(time.Duration(k) * time.Nanosecond), // unique -> unique event_id
			})
			k++
		}
	}
	enqueueDur := time.Since(start)

	// Stop() flushes the final partial batch and drains the queue, then blocks
	// until the processor goroutine has committed everything.
	batcher.Stop()
	totalDur := time.Since(start)

	// The container is fresh per test (PostgresContainer starts a new PG), so
	// these tables hold only this test's writes -- a plain count is exact.

	// --- Assert: no loss. Every enqueued event landed in peer_activity_events. ---
	var eventCount int
	if err := db.QueryRow(`SELECT count(*) FROM peer_activity_events`).Scan(&eventCount); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if eventCount != totalEvents {
		t.Fatalf("event loss: persisted %d/%d peer_activity_events", eventCount, totalEvents)
	}

	// --- Assert: state upsert collapsed to one row per (peer, iface). ---
	var stateCount int
	if err := db.QueryRow(`SELECT count(*) FROM peer_connection_state`).Scan(&stateCount); err != nil {
		t.Fatalf("count state: %v", err)
	}
	if stateCount != numPeers {
		t.Fatalf("state upsert wrong: got %d peer_connection_state rows, want %d", stateCount, numPeers)
	}

	throughput := float64(totalEvents) / totalDur.Seconds()
	t.Logf("PeerEventBatcher load: %d events, enqueue %v, total (incl. flush+drain) %v, throughput %.0f events/sec (batch=%d, flush=%v)",
		totalEvents, enqueueDur, totalDur, throughput, batchSize, flushInterval)
}
