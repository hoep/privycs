//go:build integration

package main

// Load / throughput validation for the PeerEventBatcher (production plan §3.6:
// "Batcher-Zahlen (50/500 ms) unter realer Last validieren"). Runs against a
// REAL PostgreSQL container (testcontainers) with the full production schema, so
// the flush transaction, the per-event peer-id lookup, and the connection-state
// upsert all exercise the real query path under a burst.
//
// What this pins:
//   - No data loss under a burst that fits the queue buffer: every event
//     enqueued is persisted to peer_activity_events.
//   - The connection-state upsert collapses repeated events per (peer,iface)
//     to exactly one peer_connection_state row.
//   - A throughput number (events/sec) is reported for regression tracking.
//
// Tagged `integration`; excluded from the default unit run, executed by the
// testcontainers CI job and `make test-integration`.

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strconv"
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
	// 4000 events sit far under the peerEventQueueBuffer channel capacity, so even
	// if the single-threaded flusher drains nothing during the enqueue burst every
	// event is retained -- a deterministic no-loss assertion. (Only an
	// instantaneous burst at/above the buffer would exercise AddEvent's
	// by-design non-blocking drop; in production peer events pass a 30s debounce
	// first, so the real arrival rate stays far below buffer capacity.)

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
				InterfaceName: fmt.Sprintf("wg%d", peer%20),                 // fixed per peer -> numPeers (peer,iface) pairs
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

// TestPeerEventBatcher_ResolvesRealPeerID verifies the batched peer-id lookup
// (batchResolvePeerIDs) resolves a REAL peer to its actual id, not the
// "unknown_<key>" fallback. The load test above only uses synthetic peers (all
// fallback), so this guards the correctness of the multi-row refactor for the
// production path where the peer exists in wireguard_peers.
func TestPeerEventBatcher_ResolvesRealPeerID(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const agentID = "agent-real"
	const ifaceName = "wgreal0"
	peerKey := loadTestPeerKey(999001)

	var ifaceID int
	if err := db.QueryRowContext(ctx,
		`INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, public_key)
		 VALUES ($1, $2, 'server', 'iface-pub-key') RETURNING id`,
		agentID, ifaceName).Scan(&ifaceID); err != nil {
		t.Fatalf("seed interface: %v", err)
	}
	var wantPeerID int
	if err := db.QueryRowContext(ctx,
		`INSERT INTO wireguard_peers (interface_id, public_key, allowed_ips)
		 VALUES ($1, $2, '10.0.0.2/32') RETURNING id`,
		ifaceID, peerKey).Scan(&wantPeerID); err != nil {
		t.Fatalf("seed peer: %v", err)
	}

	batcher := NewPeerEventBatcher(g, 50, 500*time.Millisecond)
	batcher.Start()
	batcher.AddEvent(&PeerActivityEventBatch{
		EventType:     "connected",
		PeerPublicKey: peerKey,
		PeerEndpoint:  "203.0.113.9:51820",
		AllowedIPs:    "10.0.0.2/32",
		InterfaceName: ifaceName,
		AgentID:       agentID,
		Timestamp:     time.Now().Add(-time.Minute),
	})
	batcher.Stop()

	var gotPeerID string
	if err := db.QueryRowContext(ctx,
		`SELECT peer_id FROM peer_activity_events WHERE peer_public_key = $1`, peerKey).Scan(&gotPeerID); err != nil {
		t.Fatalf("read event: %v", err)
	}
	if want := strconv.Itoa(wantPeerID); gotPeerID != want {
		t.Fatalf("peer_id = %q, want real id %q (batched lookup must resolve real peers, not the unknown_ fallback)", gotPeerID, want)
	}
}
