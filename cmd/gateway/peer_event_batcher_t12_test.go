package main

// Coverage tests for peer_event_batcher.go (batch T12F).
//
// p2peerevenbatc_p2_test.go already covers NewPeerEventBatcher, AddEvent
// (both branches), and Stop() without a prior Start(). processBatches is a
// goroutine loop with an internal ticker/select and is intentionally SKIPPED
// per the hard rules. flushBatch, however, is a plain method (no goroutine,
// no select loop) that processBatches merely calls -- it is fully safe to
// invoke directly with a sqlmock-backed Gateway.dbManager.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// t12PebGateway builds a *Gateway whose dbManager is backed by a sqlmock
// *sql.DB, so flushBatch's tx.Begin/Prepare/Exec/Commit calls (and the
// getPeerIDFromDatabase lookup they trigger) can be scripted.
func t12PebGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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
	return g, mock
}

func TestT12F_FlushBatch_EmptyBatchIsNoOp(t *testing.T) {
	t.Parallel()
	// gateway is a zero-value Gateway: if flushBatch touched dbManager before
	// the len(batch)==0 guard, this would panic (nil dbManager dereference).
	b := &PeerEventBatcher{gateway: &Gateway{}}
	b.flushBatch(nil)
	b.flushBatch([]*PeerActivityEventBatch{})
}

func TestT12F_FlushBatch_BeginTransactionErrorReturnsEarly(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectBegin().WillReturnError(sqlErrForTest)

	b := &PeerEventBatcher{gateway: g}
	batch := []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "abcdefgh12", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: time.Now()},
	}

	// Must not panic; must return without attempting any further DB calls.
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_PrepareEventStatementErrorRollsBack(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO peer_activity_events`).WillReturnError(sqlErrForTest)
	mock.ExpectRollback()

	b := &PeerEventBatcher{gateway: g}
	batch := []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "abcdefgh12", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: time.Now()},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_PrepareStateStatementErrorRollsBack(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO peer_activity_events`)
	mock.ExpectPrepare(`INSERT INTO peer_connection_state`).WillReturnError(sqlErrForTest)
	mock.ExpectRollback()

	b := &PeerEventBatcher{gateway: g}
	batch := []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "abcdefgh12", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: time.Now()},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_FullSuccessCommitsAndReportsSuccessCount(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)

	mock.ExpectBegin()
	eventStmt := mock.ExpectPrepare(`INSERT INTO peer_activity_events`)
	stateStmt := mock.ExpectPrepare(`INSERT INTO peer_connection_state`)

	// One event: getPeerIDFromDatabase's lookup query, then the two prepared
	// statement execs.
	mock.ExpectQuery(`SELECT p\.id FROM wireguard_peers`).
		WillReturnError(sqlErrForTest) // not found -> falls back to "unknown_..." id
	eventStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	stateStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	b := &PeerEventBatcher{gateway: g}
	now := time.Now()
	batch := []*PeerActivityEventBatch{
		{
			EventType:     "connected",
			PeerPublicKey: "abcdefgh12",
			PeerEndpoint:  "10.0.0.5:51820",
			AllowedIPs:    "10.0.0.5/32",
			InterfaceName: "wg0",
			AgentID:       "agent-1",
			Timestamp:     now,
		},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_EventInsertErrorContinuesToNextEventThenCommits(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)

	mock.ExpectBegin()
	eventStmt := mock.ExpectPrepare(`INSERT INTO peer_activity_events`)
	stateStmt := mock.ExpectPrepare(`INSERT INTO peer_connection_state`)

	// Two events: first event's INSERT fails (skipped, state update NOT
	// attempted for it); second event succeeds fully.
	mock.ExpectQuery(`SELECT p\.id FROM wireguard_peers`).WillReturnError(sqlErrForTest)
	eventStmt.ExpectExec().WillReturnError(sqlErrForTest)

	mock.ExpectQuery(`SELECT p\.id FROM wireguard_peers`).WillReturnError(sqlErrForTest)
	eventStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	stateStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	b := &PeerEventBatcher{gateway: g}
	now := time.Now()
	batch := []*PeerActivityEventBatch{
		{EventType: "disconnected", PeerPublicKey: "firstpeer1", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: now, DisconnectReason: "timeout"},
		{EventType: "connected", PeerPublicKey: "secondpeer", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: now.Add(time.Second)},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_StateUpdateErrorIsNonFatalAndStillCommits(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)

	mock.ExpectBegin()
	eventStmt := mock.ExpectPrepare(`INSERT INTO peer_activity_events`)
	stateStmt := mock.ExpectPrepare(`INSERT INTO peer_connection_state`)

	mock.ExpectQuery(`SELECT p\.id FROM wireguard_peers`).WillReturnError(sqlErrForTest)
	eventStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	stateStmt.ExpectExec().WillReturnError(sqlErrForTest)

	mock.ExpectCommit()

	b := &PeerEventBatcher{gateway: g}
	batch := []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "abcdefgh12", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: time.Now()},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_CommitErrorIsHandled(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)

	mock.ExpectBegin()
	eventStmt := mock.ExpectPrepare(`INSERT INTO peer_activity_events`)
	stateStmt := mock.ExpectPrepare(`INSERT INTO peer_connection_state`)

	mock.ExpectQuery(`SELECT p\.id FROM wireguard_peers`).WillReturnError(sqlErrForTest)
	eventStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	stateStmt.ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit().WillReturnError(sqlErrForTest)
	// NOTE: no ExpectRollback() here -- database/sql's Tx.Commit marks the
	// transaction "done" before it even talks to the driver, win or lose, so
	// the deferred tx.Rollback() in flushBatch returns sql.ErrTxDone locally
	// and never reaches the mock driver (mirrors the existing
	// TestAgentConfigAdminMutate_RollbackConfig_CommitError pattern).

	b := &PeerEventBatcher{gateway: g}
	batch := []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "abcdefgh12", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: time.Now()},
	}
	b.flushBatch(batch)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
