package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestCleanupWorkerSQL_GetCleanupConfigRow verifies the active-config reader.
func TestCleanupWorkerSQL_GetCleanupConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM data_retention_config`).
		WillReturnRows(sqlmock.NewRows([]string{"cleanup_enabled", "cleanup_interval_hours"}).
			AddRow(true, 6))

	var enabled bool
	var hours int
	if err := NewCleanupWorkerSQL(db).GetCleanupConfigRow(context.Background()).Scan(&enabled, &hours); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || hours != 6 {
		t.Errorf("got %v/%d", enabled, hours)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCleanupWorkerSQL_InsertCleanupJobLogRow verifies the job-log insert
// binds all 7 params and returns the id.
func TestCleanupWorkerSQL_InsertCleanupJobLogRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO data_retention_job_log`).
		WithArgs("Automatic Cleanup", "cleanup", "all", "2026-06-01", "running", "cron", false).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))

	var id int64
	err = NewCleanupWorkerSQL(db).
		InsertCleanupJobLogRow(context.Background(), "Automatic Cleanup", "cleanup", "all", "2026-06-01", "running", "cron", false).
		Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 {
		t.Errorf("got id %d, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCleanupWorkerSQL_UpdateCleanupJobLog verifies the finalize UPDATE.
func TestCleanupWorkerSQL_UpdateCleanupJobLog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE data_retention_job_log`).
		WithArgs("2026-06-01", 1200, "succeeded", 500, int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewCleanupWorkerSQL(db).UpdateCleanupJobLog(context.Background(), "2026-06-01", 1200, "succeeded", 500, int64(42))
	if err != nil {
		t.Fatalf("UpdateCleanupJobLog: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCleanupWorkerSQL_CallCleanupFunctionRow verifies the allowlisted
// function call builds the expected dynamic SELECT.
func TestCleanupWorkerSQL_CallCleanupFunctionRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT \* FROM cleanup_wireguard_raw\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"rows_deleted", "time_taken"}).AddRow(10, "00:00:01"))

	var rows int
	var taken string
	err = NewCleanupWorkerSQL(db).CallCleanupFunctionRow(context.Background(), "cleanup_wireguard_raw").Scan(&rows, &taken)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if rows != 10 {
		t.Errorf("got %d, want 10", rows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestCleanupWorkerSQL_FailInterruptedCleanupJobs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewCleanupWorkerSQL(db)

	mock.ExpectExec(`UPDATE data_retention_job_log\s+SET status = 'failed'.*WHERE job_type = 'cleanup' AND status = 'running'`).
		WillReturnResult(sqlmock.NewResult(0, 5))
	n, err := repo.FailInterruptedCleanupJobs(context.Background())
	if err != nil || n != 5 {
		t.Fatalf("got %d, %v; want 5 rows closed", n, err)
	}

	mock.ExpectExec(`UPDATE data_retention_job_log`).WillReturnError(errors.New("db down"))
	if _, err := repo.FailInterruptedCleanupJobs(context.Background()); err == nil {
		t.Fatal("exec error: want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// TestCleanupWorkerSQL_CallCleanupFunctionRolledBack: test mode must never
// commit what a cleanup function did, also when the function ignores dry_run.
func TestCleanupWorkerSQL_CallCleanupFunctionRolledBack(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewCleanupWorkerSQL(db)

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT \* FROM cleanup_traffic_flows_hourly\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"rows_deleted", "time_taken"}).AddRow(42, "00:00:01"))
	mock.ExpectRollback()
	var n int
	var took string
	if err := repo.CallCleanupFunctionRolledBack(context.Background(), "cleanup_traffic_flows_hourly", &n, &took); err != nil {
		t.Fatalf("call: %v", err)
	}
	if n != 42 {
		t.Fatalf("rows = %d, want 42", n)
	}

	mock.ExpectBegin().WillReturnError(errors.New("no conn"))
	if err := repo.CallCleanupFunctionRolledBack(context.Background(), "cleanup_x", &n); err == nil {
		t.Fatal("begin error: want error")
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT \* FROM cleanup_y\(\)`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := repo.CallCleanupFunctionRolledBack(context.Background(), "cleanup_y", &n); err == nil {
		t.Fatal("query error: want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
