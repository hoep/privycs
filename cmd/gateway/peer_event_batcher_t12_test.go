package main

// Coverage tests for peer_event_batcher.go flushBatch (batch T12F, rewritten for
// the multi-row implementation).
//
// p2peerevenbatc_p2_test.go covers NewPeerEventBatcher, AddEvent (both branches),
// and Stop() without a prior Start(). processBatches is a goroutine loop and is
// intentionally skipped. flushBatch is a plain method safe to invoke directly
// with a sqlmock-backed Gateway.dbManager.
//
// The current flushBatch is MULTI-ROW and ATOMIC:
//   1. batchResolvePeerIDs runs ONE lookup query on the DB (before Begin); a
//      lookup error is non-fatal -- every tuple keeps its "unknown_<key>"
//      fallback and the flush proceeds.
//   2. one multi-row INSERT into peer_activity_events (ON CONFLICT DO NOTHING)
//   3. one multi-row UPSERT into peer_connection_state
//   4. Commit. An error in step 2 OR 3 rolls the whole batch back.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

const (
	t12PebLookupRe = `SELECT p\.public_key, i\.interface_name, i\.agent_id, p\.id FROM wireguard_peers`
	t12PebEventRe  = `INSERT INTO peer_activity_events`
	t12PebStateRe  = `INSERT INTO peer_connection_state`
)

// t12PebGateway builds a *Gateway whose dbManager is backed by a sqlmock *sql.DB
// so flushBatch's lookup query, Begin/Exec/Commit calls can be scripted.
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

func t12PebBatch() []*PeerActivityEventBatch {
	now := time.Now()
	return []*PeerActivityEventBatch{
		{EventType: "connected", PeerPublicKey: "peer-key-one", PeerEndpoint: "10.0.0.5:51820", AllowedIPs: "10.0.0.5/32", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: now},
		{EventType: "disconnected", PeerPublicKey: "peer-key-two", InterfaceName: "wg0", AgentID: "agent-1", Timestamp: now.Add(time.Second), DisconnectReason: "timeout"},
	}
}

func t12PebEmptyLookupRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"public_key", "interface_name", "agent_id", "id"})
}

func TestT12F_FlushBatch_EmptyBatchIsNoOp(t *testing.T) {
	t.Parallel()
	// zero-value Gateway: if flushBatch touched dbManager before the len==0
	// guard, this would panic (nil dbManager dereference).
	b := &PeerEventBatcher{gateway: &Gateway{}}
	b.flushBatch(nil)
	b.flushBatch([]*PeerActivityEventBatch{})
}

func TestT12F_FlushBatch_PeerLookupErrorFallsBackAndStillCommits(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	// Lookup fails -> non-fatal: tuples keep the unknown_ fallback and the flush
	// proceeds to a full commit.
	mock.ExpectQuery(t12PebLookupRe).WillReturnError(sqlErrForTest)
	mock.ExpectBegin()
	mock.ExpectExec(t12PebEventRe).WillReturnResult(sqlmock.NewResult(1, 2))
	mock.ExpectExec(t12PebStateRe).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_BeginTransactionErrorReturnsEarly(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectQuery(t12PebLookupRe).WillReturnRows(t12PebEmptyLookupRows())
	mock.ExpectBegin().WillReturnError(sqlErrForTest)

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch()) // must not panic; no Exec/Commit attempted

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_EventInsertErrorRollsBack(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectQuery(t12PebLookupRe).WillReturnRows(t12PebEmptyLookupRows())
	mock.ExpectBegin()
	mock.ExpectExec(t12PebEventRe).WillReturnError(sqlErrForTest)
	mock.ExpectRollback()

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_StateUpsertErrorRollsBack(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	// New behavior: a state-upsert error is FATAL (a failed Exec poisons the tx
	// in Postgres anyway), so the whole batch rolls back.
	mock.ExpectQuery(t12PebLookupRe).WillReturnRows(t12PebEmptyLookupRows())
	mock.ExpectBegin()
	mock.ExpectExec(t12PebEventRe).WillReturnResult(sqlmock.NewResult(1, 2))
	mock.ExpectExec(t12PebStateRe).WillReturnError(sqlErrForTest)
	mock.ExpectRollback()

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_FullSuccessCommits(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	// Lookup resolves one real peer (peer-key-one) and misses the other.
	mock.ExpectQuery(t12PebLookupRe).WillReturnRows(
		t12PebEmptyLookupRows().AddRow("peer-key-one", "wg0", "agent-1", "42"))
	mock.ExpectBegin()
	mock.ExpectExec(t12PebEventRe).WillReturnResult(sqlmock.NewResult(1, 2))
	mock.ExpectExec(t12PebStateRe).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestT12F_FlushBatch_CommitErrorIsHandled(t *testing.T) {
	t.Parallel()
	g, mock := t12PebGateway(t)
	mock.ExpectQuery(t12PebLookupRe).WillReturnRows(t12PebEmptyLookupRows())
	mock.ExpectBegin()
	mock.ExpectExec(t12PebEventRe).WillReturnResult(sqlmock.NewResult(1, 2))
	mock.ExpectExec(t12PebStateRe).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit().WillReturnError(sqlErrForTest)
	// No ExpectRollback: database/sql marks the tx done in Commit before talking
	// to the driver, so the deferred Rollback returns sql.ErrTxDone locally and
	// never reaches the mock driver.

	b := &PeerEventBatcher{gateway: g}
	b.flushBatch(t12PebBatch())

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
