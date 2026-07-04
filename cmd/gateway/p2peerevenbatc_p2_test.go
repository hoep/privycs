package main

// Coverage tests for peer_event_batcher.go (batch P2).
//
// Start() is intentionally SKIPPED: it launches a background goroutine
// (processBatches, with an internal ticker) which the task's hard rules
// forbid starting from these tests. Stop() is still covered because calling
// it without a prior Start() is safe: it only closes shutdownCh and waits on
// a WaitGroup whose counter is zero (returns immediately, no goroutine
// involved).

import (
	"testing"
	"time"
)

func TestP2PeerEvenBatcNewPeerEventBatcher(t *testing.T) {
	g := &Gateway{}
	b := NewPeerEventBatcher(g, 25, time.Second)

	if b == nil {
		t.Fatal("expected non-nil batcher")
	}
	if b.batchSize != 25 {
		t.Errorf("expected batchSize=25, got %d", b.batchSize)
	}
	if b.flushInterval != time.Second {
		t.Errorf("expected flushInterval=1s, got %v", b.flushInterval)
	}
	if b.eventQueue == nil {
		t.Error("expected eventQueue channel to be initialized")
	}
	if b.shutdownCh == nil {
		t.Error("expected shutdownCh to be initialized")
	}
}

func TestP2PeerEvenBatcAddEvent_EnqueuesToQueue(t *testing.T) {
	b := NewPeerEventBatcher(&Gateway{}, 10, time.Hour)

	now := time.Now()
	event := &PeerActivityEventBatch{
		EventType:     "connected",
		PeerPublicKey: "abcd1234efgh5678==",
		InterfaceName: "wg0",
		AgentID:       "agent-1",
		Timestamp:     now,
	}

	b.AddEvent(event)

	select {
	case got := <-b.eventQueue:
		if got.PeerPublicKey != event.PeerPublicKey {
			t.Errorf("expected enqueued event PeerPublicKey=%q, got %q", event.PeerPublicKey, got.PeerPublicKey)
		}
	default:
		t.Fatal("expected event to be enqueued")
	}
}

func TestP2PeerEvenBatcAddEvent_QueueFullDropsSilently(t *testing.T) {
	// batchSize is irrelevant to queue capacity (fixed at peerEventQueueBuffer
	// internally); exercise the "queue full" default branch by filling a tiny
	// custom queue directly rather than allocating the full buffer.
	b := &PeerEventBatcher{
		eventQueue: make(chan *PeerActivityEventBatch, 1),
		shutdownCh: make(chan struct{}),
	}

	first := &PeerActivityEventBatch{PeerPublicKey: "aaaaaaaa", InterfaceName: "wg0"}
	second := &PeerActivityEventBatch{PeerPublicKey: "bbbbbbbb", InterfaceName: "wg0"}

	b.AddEvent(first)
	// Queue now full (capacity 1); this must not block or panic.
	b.AddEvent(second)

	if len(b.eventQueue) != 1 {
		t.Fatalf("expected queue to still hold exactly 1 event, got %d", len(b.eventQueue))
	}
}

func TestP2PeerEvenBatcStop_WithoutStartReturnsImmediately(t *testing.T) {
	b := NewPeerEventBatcher(&Gateway{}, 10, time.Hour)

	done := make(chan struct{})
	go func() {
		b.Stop()
		close(done)
	}()

	select {
	case <-done:
		// OK: Stop() returned without a prior Start(), since wg counter is 0.
	case <-time.After(2 * time.Second):
		t.Fatal("Stop() did not return in time")
	}
}
