package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestTwinAutosyncSQL_GetSettingsRow verifies the singleton settings read.
func TestTwinAutosyncSQL_GetSettingsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT autosync_enabled, backstop_enabled, backstop_interval_min,.*FROM twin_autosync_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f"}).
			AddRow(true, false, 30, 5, 10, 2))

	var a, b bool
	var c, d, e, f int
	err = NewTwinAutosyncSQL(db).GetSettingsRow(context.Background()).Scan(&a, &b, &c, &d, &e, &f)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !a || c != 30 {
		t.Errorf("got a=%v c=%d", a, c)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestTwinAutosyncSQL_UpsertSettings verifies the singleton upsert.
func TestTwinAutosyncSQL_UpsertSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO twin_autosync_settings.*ON CONFLICT \(id\) DO UPDATE SET`).
		WithArgs(true, false, 30, 5, 10, 2).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewTwinAutosyncSQL(db).UpsertSettings(context.Background(), true, false, 30, 5, 10, 2); err != nil {
		t.Fatalf("UpsertSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
