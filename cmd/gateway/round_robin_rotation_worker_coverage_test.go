package main

// Coverage tests for round_robin_rotation_worker.go (WS5 monolith grind).
//
// The rotation worker's process*/optimize*/rotate* methods all begin by
// reading from the database via repository.NewWireGuardSQL(...). We drive the
// DB-read entry points with a sqlmock-backed Gateway so the EARLY-RETURN
// branches (query error, empty result set) execute without needing a connected
// agent, a WebSocket hub, or any real timers. The worker's goroutine loop
// (Start) and the agent-round-trip portions of the rotate*/optimize* helpers
// (which call GetAgentByID + SendCommandAndWait) are deliberately NOT exercised
// here -- they require a live AgentConnection and would block/race.
//
// All test names are prefixed rrwCov / TestRRWCov to stay unique.

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// rrwCovWorker builds a RoundRobinRotationWorker whose Gateway is backed by a
// sqlmock *sql.DB. Returns the worker and the mock so the caller can register
// query/exec expectations. No ticker/goroutine is started.
func rrwCovWorker(t *testing.T) (*RoundRobinRotationWorker, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	w := &RoundRobinRotationWorker{gateway: g}
	return w, mock
}

// =========================================================================
// NewRoundRobinRotationWorker / Stop (sanity; constructor wires fields)
// =========================================================================

func TestRRWCovNewWorkerWiresFields(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := NewRoundRobinRotationWorker(g)
	if w.gateway != g {
		t.Error("gateway not wired")
	}
	if w.ticker == nil {
		t.Error("ticker not created")
	}
	if w.stopCh == nil {
		t.Error("stopCh not created")
	}
	// Stop must not panic and must release the ticker.
	w.Stop()
}

// =========================================================================
// loadInterfacePushDNS
// =========================================================================

// On a DB error the helper swallows it and returns nil (documented: empty list
// is fine, the agent silently skips DNS pinning).
func TestRRWCovLoadInterfacePushDNSErrorReturnsNil(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`SELECT dns FROM wireguard_interfaces`).
		WithArgs(7).
		WillReturnError(context.DeadlineExceeded)

	got := w.loadInterfacePushDNS(context.Background(), 7)
	if got != nil {
		t.Errorf("expected nil on DB error, got %v", got)
	}
}

// A populated comma/space separated DNS string is split into entries.
func TestRRWCovLoadInterfacePushDNSSplitsList(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`SELECT dns FROM wireguard_interfaces`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"dns"}).AddRow("10.0.0.1, 10.0.0.2"))

	got := w.loadInterfacePushDNS(context.Background(), 11)
	if len(got) != 2 || got[0] != "10.0.0.1" || got[1] != "10.0.0.2" {
		t.Errorf("expected [10.0.0.1 10.0.0.2], got %v", got)
	}
}

// =========================================================================
// process* DB-read entry points -- query ERROR -> logged + early return.
// =========================================================================

func TestRRWCovProcessRoundRobinRotationsQueryError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`FROM peer_routing_rules`).
		WillReturnError(context.DeadlineExceeded)
	// Must return cleanly (logs the error) without panicking.
	w.processRoundRobinRotations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRRWCovProcessLowestLatencyQueryError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`.*`).WillReturnError(context.DeadlineExceeded)
	w.processLowestLatencyOptimizations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRRWCovProcessGeoQueryError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`.*`).WillReturnError(context.DeadlineExceeded)
	w.processGeoOptimizations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRRWCovProcessOpenVPNQueryError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`.*`).WillReturnError(context.DeadlineExceeded)
	w.processOpenVPNClientRotations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// =========================================================================
// process* DB-read entry points -- EMPTY result set -> early return.
// =========================================================================

func TestRRWCovProcessLowestLatencyEmptyRows(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	cols := []string{
		"rule_id", "peer_id", "peer_name", "agent_id",
		"client_interface_id", "client_interface_name", "client_allowed_ip",
		"server_interface_id", "provider_interface_id",
		"current_exit_peer_id", "current_exit_name", "current_exit_latency",
	}
	mock.ExpectQuery(`.*`).WillReturnRows(sqlmock.NewRows(cols))
	// No peers -> returns before touching any agent.
	w.processLowestLatencyOptimizations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRRWCovProcessOpenVPNEmptyRows(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	cols := []string{
		"client_id", "common_name", "agent_id",
		"interface_id", "interface_name", "virtual_address",
		"routing_policy", "protocol_preference",
		"current_exit_id", "current_exit_protocol",
	}
	mock.ExpectQuery(`.*`).WillReturnRows(sqlmock.NewRows(cols))
	// No clients -> returns before requesting the UnifiedRoutingEngine.
	w.processOpenVPNClientRotations(context.Background())
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// =========================================================================
// getHealthyExitsInRegion
// =========================================================================

// Query error -> propagated to caller.
func TestRRWCovGetHealthyExitsInRegionError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectQuery(`.*`).WillReturnError(context.DeadlineExceeded)
	exits, err := w.getHealthyExitsInRegion(context.Background(), 1, "eu")
	if err == nil {
		t.Error("expected error to propagate")
	}
	if exits != nil {
		t.Errorf("expected nil exits on error, got %v", exits)
	}
}

// Rows scanned into ExitSelection structs in order.
func TestRRWCovGetHealthyExitsInRegionRows(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	rows := sqlmock.NewRows([]string{
		"exit_peer_id", "exit_peer_name", "exit_country_code", "exit_city", "exit_latency_ms",
	}).
		AddRow(10, "AT-VIE-001", "AT", "Vienna", 12.5).
		AddRow(11, "DE-FRA-002", "DE", "Frankfurt", 8.0)
	mock.ExpectQuery(`.*`).WillReturnRows(rows)

	exits, err := w.getHealthyExitsInRegion(context.Background(), 5, "eu")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exits) != 2 {
		t.Fatalf("expected 2 exits, got %d", len(exits))
	}
	if exits[0].ExitPeerID != 10 || exits[0].ExitPeerName != "AT-VIE-001" || exits[0].ExitCity != "Vienna" {
		t.Errorf("first exit mismatch: %+v", exits[0])
	}
	if exits[1].ExitPeerID != 11 || exits[1].ExitLatencyMs != 8.0 {
		t.Errorf("second exit mismatch: %+v", exits[1])
	}
}

// =========================================================================
// log*Event helpers -- single INSERT into routing_events. We allow the
// follow-on overlay-history reads to error (they are best-effort: each is
// wrapped with _ = ... and only logged). MatchExpectationsInOrder(false)
// lets the INSERT match regardless of the trailing queries.
// =========================================================================

func TestRRWCovLogLatencyOptimizationEvent(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectExec(`INSERT INTO routing_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// logLatencyOptimizationEvent only does the single routing_events INSERT.
	w.logLatencyOptimizationEvent(context.Background(), "agent-1", 42, 99, 30.0, 12.0, 18.0)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRRWCovLogGeoOptimizationEvent(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectExec(`INSERT INTO routing_events`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	w.logGeoOptimizationEvent(context.Background(), "agent-1", 42, 99, "eu", 30.0, 12.0, 18.0)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// logLatencyOptimizationEvent must not panic if the INSERT itself errors
// (it logs and returns void).
func TestRRWCovLogLatencyOptimizationEventInsertError(t *testing.T) {
	t.Parallel()
	w, mock := rrwCovWorker(t)
	mock.ExpectExec(`INSERT INTO routing_events`).
		WillReturnError(context.DeadlineExceeded)
	w.logLatencyOptimizationEvent(context.Background(), "agent-1", 1, 2, 1.0, 0.5, 0.5)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
