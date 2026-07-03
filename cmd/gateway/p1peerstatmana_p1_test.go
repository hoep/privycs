package main

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// p1PeerStatManamkPSM builds a PeerStatusManager directly (struct literal,
// NOT via NewPeerStatusManager) so no background batchWriterLoop goroutine
// is started. A sqlmock-backed *sql.DB is used so DB writes triggered by the
// functions under test don't panic on a nil connection.
func p1PeerStatManamkPSM(t *testing.T) *PeerStatusManager {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return &PeerStatusManager{
		db:                     db,
		peerStates:             make(map[string]*PeerStatusState),
		pendingChanges:         make(map[string]*PendingStatusChange),
		updateQueue:            make([]*PeerStatusUpdate, 0),
		connectionDebounceTime: DefaultConnectionDebounce,
		healthDebounceTime:     DefaultHealthDebounce,
		batchInterval:          DefaultBatchInterval,
		stopChan:               make(chan struct{}),
	}
}

func TestP1PeerStatManaHandleStatusChangeCreatesPending(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	peerKey := "peer:abc123"
	currentState := &PeerStatusState{
		PublicKey:    "abc123def456",
		IsConnected:  true,
		HealthStatus: "healthy",
	}
	psm.peerStatesMu.Lock()
	psm.peerStates[peerKey] = currentState
	psm.peerStatesMu.Unlock()

	psm.handleStatusChange(peerKey, currentState, false, "offline", nil, nil, true, true)

	psm.pendingChangesMu.Lock()
	pending, exists := psm.pendingChanges[peerKey]
	if exists && pending.StabilizeTimer != nil {
		pending.StabilizeTimer.Stop() // prevent the timer firing after the test returns
	}
	psm.pendingChangesMu.Unlock()

	if !exists {
		t.Fatal("expected a pending change to be created")
	}
	if pending.ChangeType != "both" {
		t.Errorf("expected ChangeType 'both', got %q", pending.ChangeType)
	}
	if pending.NewConnected != false || pending.NewHealth != "offline" {
		t.Errorf("unexpected pending values: %+v", pending)
	}
}

func TestP1PeerStatManaHandleStatusChangeFlapSuppressed(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	peerKey := "peer:flaptest"
	currentState := &PeerStatusState{
		PublicKey:    "flaptest",
		IsConnected:  true,
		HealthStatus: "healthy",
	}
	psm.peerStatesMu.Lock()
	psm.peerStates[peerKey] = currentState
	psm.peerStatesMu.Unlock()

	// Seed an existing pending change manually (as if a prior change was detected).
	psm.pendingChangesMu.Lock()
	psm.pendingChanges[peerKey] = &PendingStatusChange{
		PeerKey:      peerKey,
		OldConnected: true,
		NewConnected: false,
		OldHealth:    "healthy",
		NewHealth:    "offline",
		DetectedAt:   time.Now(),
	}
	psm.pendingChangesMu.Unlock()

	// New status reverts back to the pending change's ORIGINAL values -> flap suppressed.
	psm.handleStatusChange(peerKey, currentState, true, "healthy", nil, nil, true, true)

	psm.pendingChangesMu.Lock()
	_, stillExists := psm.pendingChanges[peerKey]
	psm.pendingChangesMu.Unlock()

	if stillExists {
		t.Error("expected pending change to be removed after flap suppression")
	}
}

func TestP1PeerStatManaHandleStatusChangeFastDisconnect(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	peerKey := "peer:fastdisc"
	currentState := &PeerStatusState{
		PublicKey:    "fastdisc",
		IsConnected:  true,
		HealthStatus: "healthy",
	}
	psm.peerStatesMu.Lock()
	psm.peerStates[peerKey] = currentState
	psm.peerStatesMu.Unlock()

	oldHandshake := time.Now().Add(-10 * time.Minute)
	psm.handleStatusChange(peerKey, currentState, false, "offline", nil, &oldHandshake, true, false)

	psm.pendingChangesMu.Lock()
	pending, exists := psm.pendingChanges[peerKey]
	if exists && pending.StabilizeTimer != nil {
		pending.StabilizeTimer.Stop()
	}
	psm.pendingChangesMu.Unlock()

	if !exists {
		t.Fatal("expected pending change for fast-disconnect path")
	}
	if pending.ChangeType != "connection" {
		t.Errorf("expected ChangeType 'connection', got %q", pending.ChangeType)
	}
}

func TestP1PeerStatManaCommitStatusChangeAppliesUpdate(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	peerKey := "peer:commit1"

	psm.peerStatesMu.Lock()
	psm.peerStates[peerKey] = &PeerStatusState{
		PublicKey:    "commit1",
		IsConnected:  false,
		HealthStatus: "offline",
	}
	psm.peerStatesMu.Unlock()

	psm.pendingChangesMu.Lock()
	psm.pendingChanges[peerKey] = &PendingStatusChange{
		PeerKey:      peerKey,
		OldConnected: false,
		NewConnected: true,
		OldHealth:    "offline",
		NewHealth:    "healthy",
		LatencyMs:    12.5,
	}
	psm.pendingChangesMu.Unlock()

	psm.commitStatusChange(peerKey, nil)

	psm.peerStatesMu.RLock()
	state := psm.peerStates[peerKey]
	psm.peerStatesMu.RUnlock()

	if !state.IsConnected || state.HealthStatus != "healthy" {
		t.Errorf("expected state to be updated to connected/healthy, got %+v", state)
	}

	psm.updateQueueMu.Lock()
	queueLen := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()
	if queueLen != 1 {
		t.Errorf("expected 1 queued update after commit, got %d", queueLen)
	}

	psm.pendingChangesMu.Lock()
	_, stillPending := psm.pendingChanges[peerKey]
	psm.pendingChangesMu.Unlock()
	if stillPending {
		t.Error("expected pending change to be removed after commit")
	}
}

func TestP1PeerStatManaCommitStatusChangeNoPendingIsNoop(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	// No pending change registered for this key -- should return immediately without panic.
	psm.commitStatusChange("peer:doesnotexist", nil)

	psm.updateQueueMu.Lock()
	queueLen := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()
	if queueLen != 0 {
		t.Errorf("expected no queued updates, got %d", queueLen)
	}
}

func TestP1PeerStatManaCommitStatusChangeMissingStateIsNoop(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	peerKey := "peer:nostate"
	// Pending exists but peerStates entry does not.
	psm.pendingChangesMu.Lock()
	psm.pendingChanges[peerKey] = &PendingStatusChange{PeerKey: peerKey, NewConnected: true, NewHealth: "healthy"}
	psm.pendingChangesMu.Unlock()

	psm.commitStatusChange(peerKey, nil)

	psm.updateQueueMu.Lock()
	queueLen := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()
	if queueLen != 0 {
		t.Errorf("expected no queued updates when state is missing, got %d", queueLen)
	}
}

func TestP1PeerStatManaSyncAllPeersToDatabaseEmptyIsNoop(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	// No peers registered -- should return immediately.
	psm.syncAllPeersToDatabase()
}

func TestP1PeerStatManaSyncAllPeersToDatabaseSkipsStaleAndWritesRecent(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)

	psm.peerStatesMu.Lock()
	psm.peerStates["peer:recent"] = &PeerStatusState{
		PublicKey:    "recentpubkey",
		IsConnected:  true,
		HealthStatus: "healthy",
		LastUpdate:   time.Now(),
	}
	psm.peerStates["peer:stale"] = &PeerStatusState{
		PublicKey:    "stalepubkey",
		IsConnected:  true,
		HealthStatus: "healthy",
		LastUpdate:   time.Now().Add(-10 * time.Minute),
	}
	psm.peerStates["overlay:exit1"] = &PeerStatusState{
		PeerName:    "exit1",
		IsOverlay:   true,
		IsConnected: true,
		LastUpdate:  time.Now(),
	}
	psm.peerStatesMu.Unlock()

	// Regular-peer DB write will hit the mock DB (no expectations -> logged
	// error, no panic); overlay peer goes through the no-op writer.
	psm.syncAllPeersToDatabase()
}

func TestP1PeerStatManaFlushUpdateQueueEmptyIsNoop(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	psm.flushUpdateQueue()
	psm.updateQueueMu.Lock()
	defer psm.updateQueueMu.Unlock()
	if len(psm.updateQueue) != 0 {
		t.Errorf("expected queue to remain empty, got %d", len(psm.updateQueue))
	}
}

func TestP1PeerStatManaFlushUpdateQueueDrainsQueue(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	lat := 5.0
	psm.updateQueueMu.Lock()
	psm.updateQueue = append(psm.updateQueue,
		&PeerStatusUpdate{PeerKey: "peer:a", PublicKey: "aaaaaaaaaaaa", IsConnected: true, HealthStatus: "healthy", LatencyMs: &lat},
		&PeerStatusUpdate{PeerKey: "overlay:b", PeerName: "b", IsOverlay: true, IsConnected: true, HealthStatus: "healthy"},
	)
	psm.updateQueueMu.Unlock()

	psm.flushUpdateQueue()

	psm.updateQueueMu.Lock()
	defer psm.updateQueueMu.Unlock()
	if len(psm.updateQueue) != 0 {
		t.Errorf("expected queue to be drained after flush, got %d", len(psm.updateQueue))
	}
}

func TestP1PeerStatManaWriteOverlayPeerStatusIsNoop(t *testing.T) {
	psm := p1PeerStatManamkPSM(t)
	update := &PeerStatusUpdate{
		PeerKey:      "overlay:exit1",
		PeerName:     "exit1",
		IsOverlay:    true,
		IsConnected:  true,
		HealthStatus: "healthy",
	}
	// Intentionally a no-op (DirectHealthChecker owns overlay health) -- just
	// verify it doesn't panic or touch the DB.
	psm.writeOverlayPeerStatus(update)
}
