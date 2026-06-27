package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newCleanupDNSMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// ---- CleanupWorkerSQL ----

// TestCleanupWorkerSQL_GetLastCleanupJobTimeRow verifies the last-job read.
func TestCleanupWorkerSQL_GetLastCleanupJobTimeRow(t *testing.T) {
	db, mock := newCleanupDNSMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM data_retention_job_log\s+WHERE job_type = 'cleanup'`).
		WillReturnRows(sqlmock.NewRows([]string{"start_time"}).AddRow("2026-06-25T00:00:00Z"))

	var start string
	if err := NewCleanupWorkerSQL(db).GetLastCleanupJobTimeRow(context.Background()).Scan(&start); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if start == "" {
		t.Errorf("start empty, want a timestamp")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCleanupWorkerSQL_GetDryRunRow verifies the dry-run flag read.
func TestCleanupWorkerSQL_GetDryRunRow(t *testing.T) {
	db, mock := newCleanupDNSMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM data_retention_config\s+WHERE enabled = true`).
		WillReturnRows(sqlmock.NewRows([]string{"dry_run"}).AddRow(true))

	var dryRun bool
	if err := NewCleanupWorkerSQL(db).GetDryRunRow(context.Background()).Scan(&dryRun); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !dryRun {
		t.Errorf("dryRun = false, want true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// ---- DNSAgentConfigSQL ----

// TestDNSAgentConfigSQL_GetAgentPublicIPRow verifies the public-IP read.
func TestDNSAgentConfigSQL_GetAgentPublicIPRow(t *testing.T) {
	db, mock := newCleanupDNSMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_public_ip FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"agent_public_ip"}).AddRow("1.2.3.4"))

	var ip string
	if err := NewDNSAgentConfigSQL(db).GetAgentPublicIPRow(context.Background(), "agent-1").Scan(&ip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ip != "1.2.3.4" {
		t.Errorf("ip = %q, want 1.2.3.4", ip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDNSAgentConfigSQL_GetAgentDNSModeRow verifies the sync-gate mode read.
func TestDNSAgentConfigSQL_GetAgentDNSModeRow(t *testing.T) {
	db, mock := newCleanupDNSMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_server_mode"}).AddRow("privycs"))

	var mode string
	if err := NewDNSAgentConfigSQL(db).GetAgentDNSModeRow(context.Background(), "agent-1").Scan(&mode); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mode != "privycs" {
		t.Errorf("mode = %q, want privycs", mode)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
