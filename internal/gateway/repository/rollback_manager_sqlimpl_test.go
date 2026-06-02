package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRollbackManagerSQL_InsertConfigSnapshot verifies the 13-param snapshot
// insert.
func TestRollbackManagerSQL_InsertConfigSnapshot(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO config_snapshots`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 13)
	for i := range args {
		args[i] = i
	}
	if err := NewRollbackManagerSQL(db).InsertConfigSnapshot(context.Background(), args...); err != nil {
		t.Fatalf("InsertConfigSnapshot: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRollbackManagerSQL_UpdateConfigSnapshot verifies the 6-param status
// update.
func TestRollbackManagerSQL_UpdateConfigSnapshot(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE config_snapshots SET\s+rollback_status = \$1`).
		WithArgs("applied", "2026-06-02", nil, nil, nil, "snap-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewRollbackManagerSQL(db).UpdateConfigSnapshot(context.Background(),
		"applied", "2026-06-02", nil, nil, nil, "snap-1")
	if err != nil {
		t.Fatalf("UpdateConfigSnapshot: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRollbackManagerSQL_GetConfigSnapshotRow verifies the load filters on
// deleted_at IS NULL.
func TestRollbackManagerSQL_GetConfigSnapshotRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM config_snapshots\s+WHERE id = \$1 AND deleted_at IS NULL`).
		WithArgs("snap-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("snap-1"))

	var id string
	if err := NewRollbackManagerSQL(db).GetConfigSnapshotRow(context.Background(), "snap-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "snap-1" {
		t.Errorf("got %q", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
