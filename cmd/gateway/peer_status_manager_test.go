package main

// Tests for peer_status_manager.go pure-logic + direct-DB functions.
// Skips the debounce-timer paths (handleStatusChange + commitStatusChange)
// since those require synchronous timer-fire fixtures that are
// disproportionately complex for the coverage payoff.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newPeerStatusManagerForTest constructs a PSM and registers a cleanup that
// drains the update queue (so Stop's flushUpdateQueue doesn't try to write to
// a closed sqlmock) and then Stops the background batchWriterLoop goroutine.
func newPeerStatusManagerForTest(t *testing.T) (*PeerStatusManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	psm := NewPeerStatusManager(db)
	t.Cleanup(func() {
		// Clear queue so flushUpdateQueue inside Stop is a no-op -- we
		// don't want background writes against a torn-down mock.
		psm.updateQueueMu.Lock()
		psm.updateQueue = nil
		psm.updateQueueMu.Unlock()
		psm.Stop()
	})
	return psm, mock
}

// ============================================================================
// Constructor + lifecycle
// ============================================================================

func TestNewPeerStatusManager(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	psm := NewPeerStatusManager(db)
	defer psm.Stop()
	if psm == nil || psm.db == nil {
		t.Fatal("constructor did not initialise")
	}
	if psm.peerStates == nil || psm.pendingChanges == nil {
		t.Error("maps not initialised")
	}
	if psm.connectionDebounceTime != DefaultConnectionDebounce {
		t.Errorf("connectionDebounceTime = %v", psm.connectionDebounceTime)
	}
}

func TestPeerStatusManager_SetHealthChangeCallback(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	called := false
	psm.SetHealthChangeCallback(func(event ExitHealthChangeEvent) {
		called = true
	})
	if psm.onHealthChange == nil {
		t.Fatal("callback not stored")
	}
	psm.onHealthChange(ExitHealthChangeEvent{})
	if !called {
		t.Error("stored callback was not invoked")
	}
}

// ============================================================================
// UpdatePeerStatus -- entry paths only (overlay early-return + new peer flows)
// ============================================================================

func TestPeerStatusManager_UpdatePeerStatus_OverlayEarlyReturn(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	// Overlay peer -> early return BEFORE any DB or state changes.
	// Verify peerStates remains empty.
	hs := time.Now()
	lat := 25.0
	psm.UpdatePeerStatus(SourceMetricsWriter, "a1", "wg0", "", "overlay-peer", true, true, "healthy", &lat, &hs, true)
	psm.peerStatesMu.RLock()
	defer psm.peerStatesMu.RUnlock()
	if len(psm.peerStates) != 0 {
		t.Errorf("overlay path must NOT touch peerStates, got %d entries", len(psm.peerStates))
	}
}

func TestPeerStatusManager_UpdatePeerStatus_NewPeerConnected_QueuesInitialWrite(t *testing.T) {
	t.Parallel()
	psm, mock := newPeerStatusManagerForTest(t)
	// New connected peer -> lookupPeerID query + initial write queued.
	mock.ExpectQuery(`SELECT wp.id FROM wireguard_peers wp`).
		WithArgs("pubkey-new", "a1", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	hs := time.Now()
	lat := 25.0
	psm.UpdatePeerStatus(SourceMetricsWriter, "a1", "wg0", "pubkey-new", "alice", false, true, "healthy", &lat, &hs, true)
	psm.peerStatesMu.RLock()
	state, exists := psm.peerStates["peer:a1|wg0|pubkey-new"]
	psm.peerStatesMu.RUnlock()
	if !exists || state.PeerID != 42 {
		t.Errorf("new peer state not stored correctly: %+v", state)
	}
	psm.updateQueueMu.Lock()
	queueLen := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()
	if queueLen != 1 {
		t.Errorf("initial write not queued: queue len %d", queueLen)
	}
}

func TestPeerStatusManager_UpdatePeerStatus_NewPeerDisconnected_SkipsInitialWrite(t *testing.T) {
	t.Parallel()
	psm, mock := newPeerStatusManagerForTest(t)
	mock.ExpectQuery(`SELECT id FROM wireguard_peers`).WillReturnError(errors.New("not found"))
	psm.UpdatePeerStatus(SourceMetricsWriter, "a1", "wg0", "shortpk", "bob", false, false, "offline", nil, nil, true)
	psm.peerStatesMu.RLock()
	_, exists := psm.peerStates["peer:a1|wg0|shortpk"]
	psm.peerStatesMu.RUnlock()
	if !exists {
		t.Error("disconnected peer state should still be registered")
	}
	psm.updateQueueMu.Lock()
	queueLen := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()
	if queueLen != 0 {
		t.Errorf("disconnected peer must NOT queue write, got len %d", queueLen)
	}
}

func TestPeerStatusManager_UpdatePeerStatus_NoChangeJustUpdatesTimestamp(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	// Pre-populate state under the key getPeerKey would derive.
	hs := time.Now()
	psm.peerStatesMu.Lock()
	psm.peerStates["peer:a1|wg0|stable"] = &PeerStatusState{
		PublicKey: "stable", PeerName: "stable",
		IsConnected: true, HealthStatus: "healthy",
		LastHandshake: &hs,
	}
	oldUpdate := psm.peerStates["peer:a1|wg0|stable"].LastUpdate
	psm.peerStatesMu.Unlock()
	time.Sleep(2 * time.Millisecond) // tiny delay to ensure timestamp diff
	// Same status as pre-populated -> exists=true branch + connection/health
	// unchanged -> early return after updating LastUpdate timestamp only.
	psm.UpdatePeerStatus(SourceMetricsWriter, "a1", "wg0", "stable", "stable", false, true, "healthy", nil, &hs, true)
	psm.peerStatesMu.RLock()
	newUpdate := psm.peerStates["peer:a1|wg0|stable"].LastUpdate
	psm.peerStatesMu.RUnlock()
	if !newUpdate.After(oldUpdate) {
		t.Error("LastUpdate should advance on no-change call")
	}
}

func TestPeerStatusManager_UpdatePeerStatus_IncompleteCycleIgnored(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	// Pre-populate state under the key getPeerKey would derive.
	psm.peerStatesMu.Lock()
	psm.peerStates["peer:a1|wg0|incomp"] = &PeerStatusState{
		PublicKey: "incomp", PeerName: "incomp",
		IsConnected: true, HealthStatus: "healthy",
	}
	psm.peerStatesMu.Unlock()
	// cycleComplete=false from SourceMetricsWriter -> early return.
	psm.UpdatePeerStatus(SourceMetricsWriter, "a1", "wg0", "incomp", "incomp", false, false, "offline", nil, nil, false)
	psm.peerStatesMu.RLock()
	state := psm.peerStates["peer:a1|wg0|incomp"]
	psm.peerStatesMu.RUnlock()
	if !state.IsConnected {
		t.Error("incomplete cycle data must NOT mutate IsConnected")
	}
}

// ============================================================================
// calculateHealthStatus -- pure function, 4 branches
// ============================================================================

func TestPeerStatusManager_calculateHealthStatus(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	now := time.Now()
	oldHS := now.Add(-5 * time.Minute)
	cases := []struct {
		name       string
		connected  bool
		latencyMs  *float64
		handshake  *time.Time
		wantStatus string
	}{
		{"not connected -> offline", false, nil, nil, "offline"},
		{"connected with recent handshake -> healthy", true, nil, &now, "healthy"},
		{"connected with old handshake -> degraded", true, nil, &oldHS, "degraded"},
		{"connected no handshake -> degraded", true, nil, nil, "degraded"},
	}
	for _, c := range cases {
		got := psm.calculateHealthStatus("peer:x", c.connected, c.latencyMs, c.handshake)
		if got != c.wantStatus {
			t.Errorf("%s: got %q want %q", c.name, got, c.wantStatus)
		}
	}
}

func TestPeerStatusManager_calculateHealthStatusFromState(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	now := time.Now()
	oldHS := now.Add(-5 * time.Minute)
	cases := []struct {
		name       string
		state      *PeerStatusState
		wantStatus string
	}{
		{"offline state", &PeerStatusState{IsConnected: false}, "offline"},
		{"connected + recent handshake", &PeerStatusState{IsConnected: true, LastHandshake: &now}, "healthy"},
		{"connected + old handshake", &PeerStatusState{IsConnected: true, LastHandshake: &oldHS}, "degraded"},
		{"connected + no handshake", &PeerStatusState{IsConnected: true}, "degraded"},
	}
	for _, c := range cases {
		got := psm.calculateHealthStatusFromState(c.state, nil)
		if got != c.wantStatus {
			t.Errorf("%s: got %q want %q", c.name, got, c.wantStatus)
		}
	}
}

// ============================================================================
// updateLatencyHistory
// ============================================================================

func TestPeerStatusManager_updateLatencyHistory_Happy(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	psm.peerStatesMu.Lock()
	psm.peerStates["peer:x"] = &PeerStatusState{HistoricalLatency: []float64{}}
	psm.peerStatesMu.Unlock()
	for i := 0; i < 7; i++ {
		psm.updateLatencyHistory("peer:x", float64(i))
	}
	psm.peerStatesMu.RLock()
	hist := psm.peerStates["peer:x"].HistoricalLatency
	psm.peerStatesMu.RUnlock()
	// Should clamp to last 5 entries: 2, 3, 4, 5, 6.
	if len(hist) != 5 {
		t.Fatalf("history len = %d want 5", len(hist))
	}
	if hist[0] != 2 || hist[4] != 6 {
		t.Errorf("history clamping wrong: %v", hist)
	}
}

func TestPeerStatusManager_updateLatencyHistory_MissingPeerNoOp(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	// No-op if peer doesn't exist; verify no panic.
	psm.updateLatencyHistory("peer:nonexistent", 10.0)
}

// ============================================================================
// queueUpdate (mutex-protected append)
// ============================================================================

func TestPeerStatusManager_queueUpdate(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	psm.queueUpdate(&PeerStatusUpdate{PeerKey: "peer:x"})
	psm.queueUpdate(&PeerStatusUpdate{PeerKey: "peer:y"})
	psm.updateQueueMu.Lock()
	defer psm.updateQueueMu.Unlock()
	if len(psm.updateQueue) != 2 {
		t.Errorf("queue len = %d", len(psm.updateQueue))
	}
}

// ============================================================================
// getPeerKey -- 4 branches
// ============================================================================

func TestPeerStatusManager_getPeerKey(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	cases := []struct {
		name      string
		pubKey    string
		peerName  string
		isOverlay bool
		want      string
	}{
		{"overlay with name", "", "edge-east", true, "overlay:edge-east"},
		{"short publickey", "short", "name", false, "peer:a1|wg0|short"},
		{"long publickey kept whole", "thisisverylongkey", "n", false, "peer:a1|wg0|thisisverylongkey"},
		{"no key + no overlay -> unknown", "", "named", false, "unknown:named"},
	}
	for _, c := range cases {
		got := psm.getPeerKey("a1", "wg0", c.pubKey, c.peerName, c.isOverlay)
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// ============================================================================
// lookupPeerID -- DB query, 3 branches
// ============================================================================

func TestPeerStatusManager_lookupPeerID_OverlayHappy(t *testing.T) {
	t.Parallel()
	psm, mock := newPeerStatusManagerForTest(t)
	mock.ExpectQuery(`FROM wireguard_peers\s+WHERE peer_name = \$1 AND network_namespace IS NOT NULL`).
		WithArgs("edge-east").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))
	got := psm.lookupPeerID("", "", "", "edge-east", true)
	if got != 99 {
		t.Errorf("got %d", got)
	}
}

func TestPeerStatusManager_lookupPeerID_RegularHappy(t *testing.T) {
	t.Parallel()
	psm, mock := newPeerStatusManagerForTest(t)
	mock.ExpectQuery(`FROM wireguard_peers wp\s+JOIN wireguard_interfaces wi`).
		WithArgs("pubkey", "a1", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	got := psm.lookupPeerID("a1", "wg0", "pubkey", "name", false)
	if got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestPeerStatusManager_lookupPeerID_DBErrorReturnsZero(t *testing.T) {
	t.Parallel()
	psm, mock := newPeerStatusManagerForTest(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("boom"))
	if got := psm.lookupPeerID("a1", "wg0", "pubkey", "", false); got != 0 {
		t.Errorf("expected 0 on DB error, got %d", got)
	}
}

func TestPeerStatusManager_lookupPeerID_EmptyInputsReturnsZero(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	// No publicKey + not overlay -> no query fires -> returns 0.
	if got := psm.lookupPeerID("", "", "", "", false); got != 0 {
		t.Errorf("expected 0 with empty inputs, got %d", got)
	}
}

// ============================================================================
// GetPeerState
// ============================================================================

func TestPeerStatusManager_GetPeerState_Happy(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	psm.peerStatesMu.Lock()
	psm.peerStates["peer:x"] = &PeerStatusState{PublicKey: "x", IsConnected: true}
	psm.peerStatesMu.Unlock()
	got, exists := psm.GetPeerState("peer:x")
	if !exists {
		t.Fatal("expected exists=true")
	}
	if got.PublicKey != "x" {
		t.Errorf("got = %+v", got)
	}
	// Verify it's a copy by mutating the result and re-reading.
	got.PublicKey = "MUTATED"
	got2, _ := psm.GetPeerState("peer:x")
	if got2.PublicKey != "x" {
		t.Error("GetPeerState should return a copy, not a pointer to internal state")
	}
}

func TestPeerStatusManager_GetPeerState_Missing(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	got, exists := psm.GetPeerState("peer:missing")
	if exists || got != nil {
		t.Errorf("missing key: got = %+v exists = %v", got, exists)
	}
}

// ============================================================================
// GetStats
// ============================================================================

func TestPeerStatusManager_GetStats_Happy(t *testing.T) {
	t.Parallel()
	psm, _ := newPeerStatusManagerForTest(t)
	psm.peerStatesMu.Lock()
	psm.peerStates["peer:1"] = &PeerStatusState{IsConnected: true, HealthStatus: "healthy"}
	psm.peerStates["peer:2"] = &PeerStatusState{IsConnected: true, HealthStatus: "degraded"}
	psm.peerStates["peer:3"] = &PeerStatusState{IsConnected: false, HealthStatus: "offline"}
	psm.peerStatesMu.Unlock()
	psm.pendingChangesMu.Lock()
	psm.pendingChanges["peer:1"] = &PendingStatusChange{}
	psm.pendingChangesMu.Unlock()
	psm.queueUpdate(&PeerStatusUpdate{PeerKey: "peer:1"})
	stats := psm.GetStats()
	if stats["total_peers"] != 3 {
		t.Errorf("total_peers = %v", stats["total_peers"])
	}
	if stats["connected"] != 2 {
		t.Errorf("connected = %v", stats["connected"])
	}
	if stats["pending_changes"] != 1 {
		t.Errorf("pending_changes = %v", stats["pending_changes"])
	}
	if stats["queued_updates"] != 1 {
		t.Errorf("queued_updates = %v", stats["queued_updates"])
	}
}

// Unused-import suppression for context (used in lookupPeerID transitively via
// the test calls but not directly in test code).
var _ = context.Background
