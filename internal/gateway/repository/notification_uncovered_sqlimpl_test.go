package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestNotificationSQL_GetThresholdsRow verifies the 31-col thresholds read
// binds the user id and scans the projection.
func TestNotificationSQL_GetThresholdsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT\s+id, COALESCE\(user_id, ''\), preset_name,.+FROM notification_thresholds\s+WHERE user_id IS NOT DISTINCT FROM NULLIF\(\$1, ''\)`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"preset_name"}).AddRow("default"))

	var preset string
	if err := NewNotificationSQL(db).GetThresholdsRow(context.Background(), "u1").Scan(&preset); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if preset != "default" {
		t.Errorf("got %q, want default", preset)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_InsertThresholdsRow verifies the variadic insert returns
// id/created_at/updated_at.
func TestNotificationSQL_InsertThresholdsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectQuery(`(?s)INSERT INTO notification_thresholds .+RETURNING id, created_at, updated_at`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow("t1", now, now))

	var id string
	var c, u time.Time
	if err := NewNotificationSQL(db).InsertThresholdsRow(context.Background(), "u1").Scan(&id, &c, &u); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "t1" {
		t.Errorf("got id %q, want t1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_UpdateThresholds covers happy and error paths.
func TestNotificationSQL_UpdateThresholds(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)UPDATE notification_thresholds SET.+updated_at = CURRENT_TIMESTAMP\s+WHERE user_id IS NOT DISTINCT FROM NULLIF\(\$1, ''\)`).
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationSQL(db).UpdateThresholds(context.Background(), "u1"); err != nil {
		t.Fatalf("UpdateThresholds: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNotificationSQL_UpdateThresholds_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)UPDATE notification_thresholds SET`).
		WithArgs("u1").
		WillReturnError(errors.New("boom"))

	if err := NewNotificationSQL(db).UpdateThresholds(context.Background(), "u1"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_GetFlapTrackerRow verifies the flap-tracker read binds
// the (user, source, type) triple.
func TestNotificationSQL_GetFlapTrackerRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`(?s)SELECT source_id, source_type, event_type, state_changes, first_change_at, last_change_at, is_flapping, flap_suppressed_until\s+FROM notification_flap_tracker\s+WHERE user_id = \$1 AND source_id = \$2 AND source_type = \$3`).
		WithArgs("u1", "s1", "agent").
		WillReturnRows(sqlmock.NewRows([]string{"source_id"}).AddRow("s1"))

	var src string
	if err := NewNotificationSQL(db).GetFlapTrackerRow(context.Background(), "u1", "s1", "agent").Scan(&src); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if src != "s1" {
		t.Errorf("got %q, want s1", src)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_InsertFlapTracker verifies the new-entry insert binds the
// 5 args (now reused for first/last change).
func TestNotificationSQL_InsertFlapTracker(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)INSERT INTO notification_flap_tracker \(user_id, source_id, source_type, event_type, state_changes, first_change_at, last_change_at\)\s+VALUES \(\$1, \$2, \$3, \$4, 1, \$5, \$5\)`).
		WithArgs("u1", "s1", "agent", "disconnect", now).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationSQL(db).InsertFlapTracker(context.Background(), "u1", "s1", "agent", "disconnect", now); err != nil {
		t.Fatalf("InsertFlapTracker: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_ResetFlapTracker covers happy and error paths.
func TestNotificationSQL_ResetFlapTracker(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)UPDATE notification_flap_tracker\s+SET state_changes = 1, first_change_at = \$3, last_change_at = \$3, is_flapping = false, flap_suppressed_until = NULL\s+WHERE user_id = \$1 AND source_id = \$2`).
		WithArgs("u1", "s1", now).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationSQL(db).ResetFlapTracker(context.Background(), "u1", "s1", now); err != nil {
		t.Fatalf("ResetFlapTracker: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNotificationSQL_ResetFlapTracker_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)UPDATE notification_flap_tracker\s+SET state_changes = 1`).
		WithArgs("u1", "s1", now).
		WillReturnError(errors.New("boom"))

	if err := NewNotificationSQL(db).ResetFlapTracker(context.Background(), "u1", "s1", now); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_UpdateFlapTracker verifies the increment branch binds all
// 6 args.
func TestNotificationSQL_UpdateFlapTracker(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	now := time.Now()
	mock.ExpectExec(`(?s)UPDATE notification_flap_tracker\s+SET state_changes = \$3, last_change_at = \$4, is_flapping = \$5, flap_suppressed_until = \$6\s+WHERE user_id = \$1 AND source_id = \$2`).
		WithArgs("u1", "s1", 3, now, true, nil).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationSQL(db).UpdateFlapTracker(context.Background(), "u1", "s1", 3, now, true, nil); err != nil {
		t.Fatalf("UpdateFlapTracker: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNotificationSQL_DeleteFlapTracker covers happy and error paths.
func TestNotificationSQL_DeleteFlapTracker(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)DELETE FROM notification_flap_tracker\s+WHERE user_id = \$1 AND source_id = \$2 AND source_type = \$3`).
		WithArgs("u1", "s1", "agent").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationSQL(db).DeleteFlapTracker(context.Background(), "u1", "s1", "agent"); err != nil {
		t.Fatalf("DeleteFlapTracker: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNotificationSQL_DeleteFlapTracker_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)DELETE FROM notification_flap_tracker`).
		WithArgs("u1", "s1", "agent").
		WillReturnError(errors.New("boom"))

	if err := NewNotificationSQL(db).DeleteFlapTracker(context.Background(), "u1", "s1", "agent"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
