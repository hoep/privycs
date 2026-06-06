package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDBHealthSQL_SelectOne verifies the liveness probe runs SELECT 1.
func TestDBHealthSQL_SelectOne(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"?column?"}).AddRow(1))

	got, err := NewDBHealthSQL(db).SelectOne(context.Background())
	if err != nil {
		t.Fatalf("SelectOne: %v", err)
	}
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
