package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRetentionSQL_GetLastStorageSnapshotRow verifies the most-recent snapshot
// read.
func TestRetentionSQL_GetLastStorageSnapshotRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	when := time.Unix(1_700_000_000, 0)
	mock.ExpectQuery(`SELECT created_at FROM data_retention_storage_history ORDER BY created_at DESC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(when))

	var got *time.Time
	if err := NewRetentionSQL(db).GetLastStorageSnapshotRow(context.Background()).Scan(&got); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if got == nil || !got.Equal(when) {
		t.Errorf("got %v, want %v", got, when)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
