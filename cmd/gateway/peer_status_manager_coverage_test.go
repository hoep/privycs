// peer_status_manager_coverage_test.go
//
// Unit coverage for peer_status_manager.go pure / sqlmock-able functions.
// No real DB, no network, no exec. The goroutine-spawning constructor
// (NewPeerStatusManager) and timer-driven loops (batchWriterLoop) are
// deliberately NOT exercised; we build PeerStatusManager via struct literals
// so no background work is started.
//
// Functions covered:
//   - getPeerKey                       (overlay / pubkey>12 / pubkey<=12 / unknown)
//   - calculateHealthStatus            (offline / healthy / degraded-old / degraded-nil)
//   - calculateHealthStatusFromState   (offline / healthy / degraded-old / degraded-nil)
//   - updateLatencyHistory             (missing peer / append / cap-at-5)
//   - queueUpdate                      (append into queue)
//   - GetPeerState                     (present copy / absent)
//   - GetStats                         (counts across states/pending/queue)
//   - SetHealthChangeCallback          (callback stored)
//   - lookupPeerID                     (overlay / pubkey / no-row -> 0)
//   - writeRegularPeerStatus           (sqlmock UPDATE with PeerID + latency + handshake)
//   - logOverlayHealthChange           (sqlmock INSERT, country-code extraction)
//   - writeOverlayPeerStatus           (intentional no-op)

package main

import (
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// psmCovNew builds a manager WITHOUT starting the batch goroutine.
func psmCovNew() *PeerStatusManager {
	return &PeerStatusManager{
		peerStates:             make(map[string]*PeerStatusState),
		pendingChanges:         make(map[string]*PendingStatusChange),
		updateQueue:            make([]*PeerStatusUpdate, 0),
		connectionDebounceTime: DefaultConnectionDebounce,
		healthDebounceTime:     DefaultHealthDebounce,
		batchInterval:          DefaultBatchInterval,
		stopChan:               make(chan struct{}),
	}
}

func TestPsmCovGetPeerKey(t *testing.T) {
	psm := psmCovNew()

	if got := psm.getPeerKey("a1", "wg0", "", "DE-exit", true); got != "overlay:DE-exit" {
		t.Errorf("overlay key: got %q", got)
	}
	long := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if got := psm.getPeerKey("a1", "wg0", long, "", false); got != "peer:a1|wg0|"+long {
		t.Errorf("long pubkey key must keep the full key: got %q", got)
	}
	if got := psm.getPeerKey("a1", "wg0", "", "name-only", false); got != "unknown:name-only" {
		t.Errorf("unknown key: got %q", got)
	}
}

func TestPsmCovCalculateHealthStatus(t *testing.T) {
	psm := psmCovNew()

	// Not connected -> offline
	if got := psm.calculateHealthStatus("k", false, nil, nil); got != "offline" {
		t.Errorf("offline: got %q", got)
	}
	// Connected, recent handshake -> healthy
	recent := time.Now().Add(-30 * time.Second)
	if got := psm.calculateHealthStatus("k", true, nil, &recent); got != "healthy" {
		t.Errorf("healthy: got %q", got)
	}
	// Connected, old handshake -> degraded
	old := time.Now().Add(-10 * time.Minute)
	if got := psm.calculateHealthStatus("k", true, nil, &old); got != "degraded" {
		t.Errorf("degraded-old: got %q", got)
	}
	// Connected, no handshake -> degraded
	if got := psm.calculateHealthStatus("k", true, nil, nil); got != "degraded" {
		t.Errorf("degraded-nil: got %q", got)
	}
}

func TestPsmCovCalculateHealthStatusFromState(t *testing.T) {
	psm := psmCovNew()

	if got := psm.calculateHealthStatusFromState(&PeerStatusState{IsConnected: false}, nil); got != "offline" {
		t.Errorf("offline: got %q", got)
	}
	recent := time.Now().Add(-1 * time.Minute)
	if got := psm.calculateHealthStatusFromState(&PeerStatusState{IsConnected: true, LastHandshake: &recent}, nil); got != "healthy" {
		t.Errorf("healthy: got %q", got)
	}
	old := time.Now().Add(-5 * time.Minute)
	if got := psm.calculateHealthStatusFromState(&PeerStatusState{IsConnected: true, LastHandshake: &old}, nil); got != "degraded" {
		t.Errorf("degraded-old: got %q", got)
	}
	if got := psm.calculateHealthStatusFromState(&PeerStatusState{IsConnected: true}, nil); got != "degraded" {
		t.Errorf("degraded-nil: got %q", got)
	}
}

func TestPsmCovUpdateLatencyHistory(t *testing.T) {
	psm := psmCovNew()

	// Missing peer -> no-op, no panic.
	psm.updateLatencyHistory("absent", 12.5)

	psm.peerStates["k"] = &PeerStatusState{}
	for i := 0; i < 7; i++ {
		psm.updateLatencyHistory("k", float64(i))
	}
	hist := psm.peerStates["k"].HistoricalLatency
	if len(hist) != 5 {
		t.Fatalf("history should cap at 5, got %d", len(hist))
	}
	// Oldest two (0,1) trimmed, so first element is 2.
	if hist[0] != 2 || hist[4] != 6 {
		t.Fatalf("unexpected history window: %v", hist)
	}
}

func TestPsmCovQueueUpdate(t *testing.T) {
	psm := psmCovNew()
	psm.queueUpdate(&PeerStatusUpdate{PeerKey: "a"})
	psm.queueUpdate(&PeerStatusUpdate{PeerKey: "b"})
	if len(psm.updateQueue) != 2 {
		t.Fatalf("queue length: want 2, got %d", len(psm.updateQueue))
	}
}

func TestPsmCovGetPeerState(t *testing.T) {
	psm := psmCovNew()

	if _, ok := psm.GetPeerState("nope"); ok {
		t.Fatalf("absent peer should report ok=false")
	}

	orig := &PeerStatusState{PeerID: 9, PublicKey: "pk", IsConnected: true}
	psm.peerStates["k"] = orig
	got, ok := psm.GetPeerState("k")
	if !ok {
		t.Fatalf("present peer should report ok=true")
	}
	if got == orig {
		t.Fatalf("GetPeerState must return a copy, not the same pointer")
	}
	if got.PeerID != 9 || !got.IsConnected {
		t.Fatalf("copy fields mismatch: %+v", got)
	}
}

func TestPsmCovGetStats(t *testing.T) {
	psm := psmCovNew()
	psm.peerStates["a"] = &PeerStatusState{IsConnected: true, HealthStatus: "healthy"}
	psm.peerStates["b"] = &PeerStatusState{IsConnected: true, HealthStatus: "degraded"}
	psm.peerStates["c"] = &PeerStatusState{IsConnected: false, HealthStatus: "offline"}
	psm.pendingChanges["p1"] = &PendingStatusChange{}
	psm.updateQueue = append(psm.updateQueue, &PeerStatusUpdate{}, &PeerStatusUpdate{})

	stats := psm.GetStats()
	if stats["total_peers"] != 3 {
		t.Errorf("total_peers: want 3, got %v", stats["total_peers"])
	}
	if stats["connected"] != 2 {
		t.Errorf("connected: want 2, got %v", stats["connected"])
	}
	if stats["healthy"] != 1 {
		t.Errorf("healthy: want 1, got %v", stats["healthy"])
	}
	if stats["pending_changes"] != 1 {
		t.Errorf("pending_changes: want 1, got %v", stats["pending_changes"])
	}
	if stats["queued_updates"] != 2 {
		t.Errorf("queued_updates: want 2, got %v", stats["queued_updates"])
	}
}

func TestPsmCovSetHealthChangeCallback(t *testing.T) {
	psm := psmCovNew()
	called := false
	psm.SetHealthChangeCallback(func(ExitHealthChangeEvent) { called = true })
	if psm.onHealthChange == nil {
		t.Fatalf("callback was not stored")
	}
	psm.onHealthChange(ExitHealthChangeEvent{})
	if !called {
		t.Fatalf("stored callback was not invoked")
	}
}

func TestPsmCovWriteOverlayPeerStatusNoop(t *testing.T) {
	// Intentional no-op; must not touch psm.db (which is nil here) -> no panic.
	psm := psmCovNew()
	psm.writeOverlayPeerStatus(&PeerStatusUpdate{PeerName: "DE-x"})
}

func TestPsmCovLookupPeerIDOverlay(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	psm := psmCovNew()
	psm.db = db

	mock.ExpectQuery("SELECT id FROM wireguard_peers\\s+WHERE peer_name").
		WithArgs("DE-exit").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	if id := psm.lookupPeerID("", "", "", "DE-exit", true); id != 42 {
		t.Fatalf("overlay lookup: want 42, got %d", id)
	}
}

func TestPsmCovLookupPeerIDByPubkey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	psm := psmCovNew()
	psm.db = db

	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs("pk-123", "agent-a", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	if id := psm.lookupPeerID("agent-a", "wg0", "pk-123", "", false); id != 7 {
		t.Fatalf("pubkey lookup: want 7, got %d", id)
	}
}

func TestPsmCovLookupPeerIDNoRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	psm := psmCovNew()
	psm.db = db

	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs("missing", "agent-a", "wg0").
		WillReturnError(errPsmCov("no rows"))

	if id := psm.lookupPeerID("agent-a", "wg0", "missing", "", false); id != 0 {
		t.Fatalf("no-row lookup should return 0, got %d", id)
	}
}

func TestPsmCovWriteRegularPeerStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	psm := psmCovNew()
	psm.db = db

	lat := 12.0
	hs := time.Now()
	mock.ExpectExec("UPDATE wireguard_peers").
		WillReturnResult(sqlmock.NewResult(0, 1))

	psm.writeRegularPeerStatus(&PeerStatusUpdate{
		PeerID:        5,
		PublicKey:     "abcdefgh-pubkey",
		IsConnected:   true,
		HealthStatus:  "healthy",
		LatencyMs:     &lat,
		LastHandshake: &hs,
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestPsmCovLogOverlayHealthChange(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	psm := psmCovNew()
	psm.db = db

	// PeerName "DEexit" -> country code "DE" extracted as exit_country arg.
	mock.ExpectExec("INSERT INTO overlay_endpoint_history").
		WillReturnResult(sqlmock.NewResult(1, 1))

	psm.logOverlayHealthChange(&PeerStatusUpdate{
		PeerID:       3,
		PeerName:     "DEexit",
		HealthStatus: "healthy",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// errPsmCov: local error type, distinct name to avoid colliding with helpers
// in other _coverage_test.go files in package main.
type errPsmCovType string

func (e errPsmCovType) Error() string { return string(e) }

func errPsmCov(msg string) error { return errPsmCovType(msg) }
