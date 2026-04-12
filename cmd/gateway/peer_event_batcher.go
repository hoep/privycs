package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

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
		eventQueue:    make(chan *PeerActivityEventBatch, 5000), // Large buffer for high-load scenarios
		batchSize:     batchSize,
		flushInterval: flushInterval,
		shutdownCh:    make(chan struct{}),
	}
}

// Start starts the batch processor
func (b *PeerEventBatcher) Start() {
	b.wg.Add(1)
	go b.processBatches()
	log.Printf("[INFO] PeerEventBatcher started (batch_size=%d, flush_interval=%v)", b.batchSize, b.flushInterval)
}

// Stop stops the batch processor and flushes remaining events
func (b *PeerEventBatcher) Stop() {
	close(b.shutdownCh)
	b.wg.Wait()
	log.Printf("[INFO] PeerEventBatcher stopped")
}

// AddEvent adds a peer event to the batch queue
func (b *PeerEventBatcher) AddEvent(event *PeerActivityEventBatch) {
	select {
	case b.eventQueue <- event:
		// Event enqueued successfully
	default:
		// Queue full - log warning
		log.Printf("[WARN] PeerEventBatcher queue full (buffer: 5000), dropping event for peer %s", event.PeerPublicKey[:8])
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

// flushBatch writes a batch of events to the database
func (b *PeerEventBatcher) flushBatch(batch []*PeerActivityEventBatch) {
	if len(batch) == 0 {
		return
	}

	startTime := time.Now()

	// Use database transaction for batch insert
	tx, err := b.gateway.dbManager.GetDB().Begin()
	if err != nil {
		log.Printf("[ERROR] PeerEventBatcher: Failed to begin transaction: %v", err)
		return
	}
	defer tx.Rollback() // Rollback if commit fails

	// Prepare statements for batch insert
	eventStmt, err := tx.Prepare(`
		INSERT INTO peer_activity_events (
			event_id, peer_id, peer_public_key, peer_endpoint, allowed_ips, server_id,
			interface_name, event_type, event_timestamp, last_handshake, disconnect_reason
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`)
	if err != nil {
		log.Printf("[ERROR] PeerEventBatcher: Failed to prepare event statement: %v", err)
		return
	}
	defer eventStmt.Close()

	stateStmt, err := tx.Prepare(`
		INSERT INTO peer_connection_state (
			peer_public_key, interface_name, is_connected, last_state_change,
			last_endpoint, last_handshake
		) VALUES ($1, $2, $3, NOW(), $4, $5)
		ON CONFLICT (peer_public_key, interface_name)
		DO UPDATE SET
			is_connected = EXCLUDED.is_connected,
			last_state_change = NOW(),
			last_endpoint = EXCLUDED.last_endpoint,
			last_handshake = EXCLUDED.last_handshake
	`)
	if err != nil {
		log.Printf("[ERROR] PeerEventBatcher: Failed to prepare state statement: %v", err)
		return
	}
	defer stateStmt.Close()

	// Insert all events in batch
	successCount := 0
	for _, event := range batch {
		// Get peer ID
		peerID := b.gateway.getPeerIDFromDatabase(event.PeerPublicKey, event.InterfaceName, event.AgentID)

		// Generate event ID
		eventID := fmt.Sprintf("%s_%s_%d", event.EventType, event.InterfaceName, event.Timestamp.UnixNano())

		// Insert event
		_, err := eventStmt.ExecContext(context.Background(),
			eventID, peerID, event.PeerPublicKey, event.PeerEndpoint, event.AllowedIPs,
			event.AgentID, event.InterfaceName, event.EventType, event.Timestamp,
			event.LastHandshake, event.DisconnectReason,
		)
		if err != nil {
			log.Printf("[WARN] PeerEventBatcher: Failed to insert event for peer %s: %v", event.PeerPublicKey[:8], err)
			continue
		}

		// Update connection state
		isConnected := (event.EventType == "connected")
		_, err = stateStmt.ExecContext(context.Background(),
			event.PeerPublicKey, event.InterfaceName, isConnected,
			event.PeerEndpoint, event.LastHandshake,
		)
		if err != nil {
			log.Printf("[WARN] PeerEventBatcher: Failed to update state for peer %s: %v", event.PeerPublicKey[:8], err)
			// Don't fail the whole batch if state update fails
		}

		successCount++
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("[ERROR] PeerEventBatcher: Failed to commit transaction: %v", err)
		return
	}

	duration := time.Since(startTime)
	log.Printf("[INFO] PeerEventBatcher: Flushed %d/%d events in %v (%.2f events/sec)",
		successCount, len(batch), duration, float64(successCount)/duration.Seconds())
}
