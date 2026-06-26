package main

// Coverage tests for rollback_manager.go.
//
// The RollbackManager keeps snapshots in an in-memory map and persists them
// through repository.NewRollbackManagerSQL, which issues plain SQL against the
// injected *sql.DB. All DB access here is driven through DATA-DOG/go-sqlmock --
// there is no real database, OS command, or network. sendRollbackCommand (the
// only agent-facing call reached via Rollback) is currently a logging no-op,
// so the rollback success path is safe to drive directly.
//
// All identifiers are prefixed rmgr / TestRmgr to avoid collisions with the
// rbCov* helpers in rollback_handlers_coverage_test.go.

import (
	"context"
	"errors"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func rmgrConfigBefore() map[string]interface{} {
	return map[string]interface{}{"address": "10.0.0.1/24"}
}

// rmgrNewDB returns a sqlmock-backed manager. QueryMatcherEqual would be too
// strict for the multi-line SQL, so the default regexp matcher is used.
func rmgrNewManager(t *testing.T) (*RollbackManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rm := NewRollbackManager(db)
	if rm == nil {
		t.Fatal("NewRollbackManager returned nil")
	}
	return rm, mock
}

// --- NewRollbackManager ------------------------------------------------------

func TestRmgrNewRollbackManager(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	rm := NewRollbackManager(db)
	if rm == nil {
		t.Fatal("expected non-nil manager")
	}
	if rm.snapshots == nil {
		t.Error("expected initialized snapshots map")
	}
	if rm.db != db {
		t.Error("expected db to be wired through")
	}
}

// --- CreateSnapshot ----------------------------------------------------------

func TestRmgrCreateSnapshot_Success(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO config_snapshots")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	snap, err := rm.CreateSnapshot(
		context.Background(),
		uuid.New(), "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap == nil || snap.RollbackStatus != RollbackStatusPending {
		t.Fatalf("expected pending snapshot, got %+v", snap)
	}
	// Snapshot must be cached in memory.
	if _, ok := rm.snapshots[snap.ID]; !ok {
		t.Error("expected snapshot cached in memory")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRmgrCreateSnapshot_ValidationFails(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	// Empty agentID fails ConfigSnapshot.Validate before any DB call.
	_, err := rm.CreateSnapshot(
		context.Background(),
		uuid.New(), "", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin",
	)
	if err == nil {
		t.Fatal("expected validation error for empty agent id")
	}
}

func TestRmgrCreateSnapshot_DBError(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO config_snapshots")).
		WillReturnError(errors.New("boom"))

	_, err := rm.CreateSnapshot(
		context.Background(),
		uuid.New(), "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin",
	)
	if err == nil {
		t.Fatal("expected error when insert fails")
	}
}

// --- MarkSnapshotApplied -----------------------------------------------------

func TestRmgrMarkSnapshotApplied_Success(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	snap := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin")
	rm.snapshots[snap.ID] = snap

	mock.ExpectExec(regexp.QuoteMeta("UPDATE config_snapshots SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := rm.MarkSnapshotApplied(context.Background(), snap.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap.RollbackStatus != RollbackStatusApplied {
		t.Errorf("expected applied, got %s", snap.RollbackStatus)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRmgrMarkSnapshotApplied_NotFound(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	// Not cached; GetSnapshot falls through to the DB lookup which returns
	// no rows -> "snapshot not found".
	mock.ExpectQuery(regexp.QuoteMeta("FROM config_snapshots")).
		WillReturnError(errors.New("no rows"))

	if err := rm.MarkSnapshotApplied(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected not-found error")
	}
}

// --- GetSnapshot / GetCommandSnapshots --------------------------------------

func TestRmgrGetSnapshot_FromMemory(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	snap := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin")
	rm.snapshots[snap.ID] = snap

	got, err := rm.GetSnapshot(context.Background(), snap.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != snap.ID {
		t.Errorf("expected same snapshot returned")
	}
}

func TestRmgrGetSnapshot_DBError(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM config_snapshots")).
		WillReturnError(errors.New("db down"))

	if _, err := rm.GetSnapshot(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error from DB lookup")
	}
}

func TestRmgrGetCommandSnapshots(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	cmdID := uuid.New()
	a := NewConfigSnapshot(cmdID, "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin")
	b := NewConfigSnapshot(cmdID, "agent-1", SnapshotTypePeer, "peer-1",
		rmgrConfigBefore(), "user-1", "admin")
	other := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotTypeSystem, "sys",
		rmgrConfigBefore(), "user-1", "admin")
	rm.snapshots[a.ID] = a
	rm.snapshots[b.ID] = b
	rm.snapshots[other.ID] = other

	got := rm.GetCommandSnapshots(cmdID)
	if len(got) != 2 {
		t.Fatalf("expected 2 snapshots for command, got %d", len(got))
	}
}

// --- Rollback ----------------------------------------------------------------

func TestRmgrRollback_Success(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	// System rollback handler builds a command and calls sendRollbackCommand
	// (a logging no-op), so no agent/network access occurs.
	snap := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotTypeSystem, "sys-1",
		rmgrConfigBefore(), "user-1", "admin")
	rm.snapshots[snap.ID] = snap

	mock.ExpectExec(regexp.QuoteMeta("UPDATE config_snapshots SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := rm.Rollback(context.Background(), snap.ID, "test reason"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap.RollbackStatus != RollbackStatusRolledBack {
		t.Errorf("expected rolled_back, got %s", snap.RollbackStatus)
	}
	if snap.RollbackReason != "test reason" {
		t.Errorf("expected reason recorded, got %q", snap.RollbackReason)
	}
}

func TestRmgrRollback_NotFound(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM config_snapshots")).
		WillReturnError(errors.New("no rows"))

	if err := rm.Rollback(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestRmgrRollback_NotAllowedWhenApplied(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	snap := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotTypeSystem, "sys-1",
		rmgrConfigBefore(), "user-1", "admin")
	if err := snap.MarkApplied(); err != nil {
		t.Fatalf("setup MarkApplied: %v", err)
	}
	rm.snapshots[snap.ID] = snap

	err := rm.Rollback(context.Background(), snap.ID, "x")
	if err == nil {
		t.Fatal("expected error rolling back an applied snapshot")
	}
}

func TestRmgrRollback_NoHandlerForUnknownType(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	// Construct a snapshot with an unrecognised type so getRollbackHandler
	// returns nil -> executeRollback fails before any DB write.
	snap := NewConfigSnapshot(uuid.New(), "agent-1", SnapshotType("bogus"), "res",
		rmgrConfigBefore(), "user-1", "admin")
	rm.snapshots[snap.ID] = snap

	err := rm.Rollback(context.Background(), snap.ID, "x")
	if err == nil {
		t.Fatal("expected error for unknown snapshot type")
	}
	if snap.RollbackStatus != RollbackStatusFailed {
		t.Errorf("expected failed status after handler error, got %s", snap.RollbackStatus)
	}
}

// --- ExecuteWithRollback -----------------------------------------------------

func TestRmgrExecuteWithRollback_SuccessMarksApplied(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO config_snapshots")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE config_snapshots SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := rm.ExecuteWithRollback(
		context.Background(),
		uuid.New(), "agent-1", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin",
		func() error { return nil },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRmgrExecuteWithRollback_FailureTriggersRollback(t *testing.T) {
	rm, mock := rmgrNewManager(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO config_snapshots")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// Rollback path performs the UPDATE after the system handler no-op.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE config_snapshots SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := rm.ExecuteWithRollback(
		context.Background(),
		uuid.New(), "agent-1", SnapshotTypeSystem, "sys-1",
		rmgrConfigBefore(), "user-1", "admin",
		func() error { return errors.New("command boom") },
	)
	if err == nil {
		t.Fatal("expected error after failed command + rollback")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRmgrExecuteWithRollback_SnapshotCreateFails(t *testing.T) {
	rm, _ := rmgrNewManager(t)
	// Empty agent id -> CreateSnapshot validation fails before executeFunc.
	called := false
	err := rm.ExecuteWithRollback(
		context.Background(),
		uuid.New(), "", SnapshotTypeInterface, "wg0",
		rmgrConfigBefore(), "user-1", "admin",
		func() error { called = true; return nil },
	)
	if err == nil {
		t.Fatal("expected error when snapshot creation fails")
	}
	if called {
		t.Error("executeFunc must not run when snapshot creation fails")
	}
}
