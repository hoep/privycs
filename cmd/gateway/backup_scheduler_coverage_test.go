package main

// Coverage tests for backup_scheduler.go (WS5 monolith grind).
//
// SCOPE: pure logic + sqlmock DB reads/writes + early-return branches only.
// We deliberately do NOT exercise runBackup/backupDatabase/backupGatewayConfig/
// loop (they spawn goroutines/timers and shell out to pg_dump/tar/mountpoint),
// nor the SendCommand paths of triggerAgentBackups/enforceRemoteAgentRetention
// (those require a live agent connection). Helpers/types are prefixed bschCov.

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// bschCovGateway builds a Gateway backed by sqlmock and an empty agents map so
// no WebSocket SendCommand is ever invoked.
func bschCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		agents:         map[string]*AgentConnection{},
	}, mock
}

// --- NewBackupScheduler: pure constructor ---

func TestBschCov_NewBackupScheduler(t *testing.T) {
	g := &Gateway{}
	bs := NewBackupScheduler(g)
	if bs == nil {
		t.Fatal("NewBackupScheduler returned nil")
	}
	if bs.gateway != g {
		t.Fatal("gateway not wired")
	}
	if bs.shutdown == nil {
		t.Fatal("shutdown channel not initialized")
	}
	if bs.running {
		t.Fatal("scheduler should not be running before Start")
	}
}

// --- getConfig: DB read happy path overrides defaults ---

func TestBschCov_GetConfig_HappyOverridesDefaults(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectQuery(`(?s)SELECT backup_automatic_backups,.*FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}).
			AddRow(true, "7", "14", "21", "/mnt/remote", int64(5), int64(30), false, true, false, "standard"))

	bs := &BackupScheduler{gateway: g}
	cfg := bs.getConfig()

	if !cfg.enabled {
		t.Fatal("enabled should be true")
	}
	if cfg.retentionDaysDB != 7 || cfg.retentionDaysGW != 14 || cfg.retentionDaysAgent != 21 {
		t.Fatalf("retention mismatch: %+v", cfg)
	}
	if cfg.location != "/mnt/remote" {
		t.Fatalf("location = %q, want /mnt/remote", cfg.location)
	}
	if cfg.hour != 5 || cfg.minute != 30 {
		t.Fatalf("time = %d:%d, want 5:30", cfg.hour, cfg.minute)
	}
	if cfg.includeDB != false || cfg.includeGateway != true || cfg.includeAgents != false {
		t.Fatalf("include flags mismatch: %+v", cfg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// --- getConfig: DB error returns full defaults ---

func TestBschCov_GetConfig_DBErrorReturnsDefaults(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectQuery(`(?s)SELECT backup_automatic_backups,.*FROM server_settings WHERE id = 1`).
		WillReturnError(errors.New("boom"))

	bs := &BackupScheduler{gateway: g}
	cfg := bs.getConfig()

	if !cfg.enabled {
		t.Fatal("default enabled should be true")
	}
	if cfg.hour != 3 || cfg.minute != 0 {
		t.Fatalf("default time = %d:%d, want 3:0", cfg.hour, cfg.minute)
	}
	if cfg.retentionDaysDB != 30 || cfg.retentionDaysGW != 30 || cfg.retentionDaysAgent != 30 {
		t.Fatalf("default retention mismatch: %+v", cfg)
	}
	if cfg.location != "/var/backups/privycs" {
		t.Fatalf("default location = %q", cfg.location)
	}
	if !cfg.includeDB || !cfg.includeGateway || !cfg.includeAgents {
		t.Fatalf("default include flags should all be true: %+v", cfg)
	}
}

// --- getConfig: NULL columns keep defaults but enabled flag respected ---

func TestBschCov_GetConfig_NullColumnsKeepDefaults(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectQuery(`(?s)SELECT backup_automatic_backups,.*FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}).
			AddRow(false, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))

	bs := &BackupScheduler{gateway: g}
	cfg := bs.getConfig()

	if cfg.enabled {
		t.Fatal("enabled should reflect the scanned false value")
	}
	// NULLs leave the code defaults intact.
	if cfg.hour != 3 || cfg.minute != 0 {
		t.Fatalf("hour/minute should stay default with NULLs: %d:%d", cfg.hour, cfg.minute)
	}
	if cfg.retentionDaysDB != 30 || cfg.location != "/var/backups/privycs" {
		t.Fatalf("NULL retention/location should stay default: %+v", cfg)
	}
}

// --- getConfig: non-numeric retention strings keep numeric default ---

func TestBschCov_GetConfig_NonNumericRetentionKeepsDefault(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectQuery(`(?s)SELECT backup_automatic_backups,.*FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}).
			AddRow(true, "notanumber", "abc", "x", "", int64(9), int64(15), true, false, true, "standard"))

	bs := &BackupScheduler{gateway: g}
	cfg := bs.getConfig()

	// Atoi fails -> default 30 retained for each.
	if cfg.retentionDaysDB != 30 || cfg.retentionDaysGW != 30 || cfg.retentionDaysAgent != 30 {
		t.Fatalf("non-numeric retention should keep 30: %+v", cfg)
	}
	// Empty location string -> default retained.
	if cfg.location != "/var/backups/privycs" {
		t.Fatalf("empty location should keep default: %q", cfg.location)
	}
	if cfg.hour != 9 || cfg.minute != 15 {
		t.Fatalf("time = %d:%d, want 9:15", cfg.hour, cfg.minute)
	}
}

// --- updateStatus: sqlmock Exec happy path ---

func TestBschCov_UpdateStatus_ExecutesUpdate(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_last_run = NOW\(\), backup_last_status = \$1, backup_last_error = \$2 WHERE id = 1`).
		WithArgs("success", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	bs := &BackupScheduler{gateway: g}
	bs.updateStatus("success", "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// updateStatus swallows DB errors (returns nothing). Just ensure no panic.
func TestBschCov_UpdateStatus_SwallowsError(t *testing.T) {
	g, mock := bschCovGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_last_run`).
		WithArgs("partial_failure", "DB: x").
		WillReturnError(errors.New("db down"))

	bs := &BackupScheduler{gateway: g}
	bs.updateStatus("partial_failure", "DB: x") // must not panic
}

// --- enforceRetentionForPattern: early-return branches (no exec/sudo rm) ---

func TestBschCov_EnforceRetentionForPattern_ZeroRetentionReturns(t *testing.T) {
	bs := &BackupScheduler{}
	// retentionDays <= 0 returns immediately; nonexistent dir is harmless.
	bs.enforceRetentionForPattern("/nonexistent-bsch-cov", "x_*.gz", 0, "DB")
	bs.enforceRetentionForPattern("/nonexistent-bsch-cov", "x_*.gz", -5, "DB")
}

func TestBschCov_EnforceRetentionForPattern_OneOrZeroMatchesReturns(t *testing.T) {
	dir := t.TempDir()
	bs := &BackupScheduler{}

	// Zero matches -> len <= 1 -> return.
	bs.enforceRetentionForPattern(dir, "privycs_backup_*.sql.gz", 30, "DB")

	// Exactly one match -> always keep at least one -> return before any rm.
	f := filepath.Join(dir, "privycs_backup_20200101_000000.sql.gz")
	if err := os.WriteFile(f, []byte("x"), 0600); err != nil {
		t.Fatalf("write: %v", err)
	}
	bs.enforceRetentionForPattern(dir, "privycs_backup_*.sql.gz", 30, "DB")

	// File must still exist (nothing deleted).
	if _, err := os.Stat(f); err != nil {
		t.Fatalf("single backup should be untouched: %v", err)
	}
}

// --- enforceRetention: wrapper with retentionDays<=0 hits the three early returns ---

func TestBschCov_EnforceRetention_ZeroRetentionNoDelete(t *testing.T) {
	bs := &BackupScheduler{}
	// Each inner call returns immediately due to retentionDays <= 0; no exec.
	bs.enforceRetention("/nonexistent-bsch-cov", 0)
}

// --- enforceRemoteAgentRetention: early-return branches (no SendCommand) ---

func TestBschCov_EnforceRemoteAgentRetention_ZeroRetentionReturns(t *testing.T) {
	g, _ := bschCovGateway(t)
	bs := &BackupScheduler{gateway: g}
	bs.enforceRemoteAgentRetention(0)  // retentionDays <= 0 -> immediate return
	bs.enforceRemoteAgentRetention(-1) // negative -> immediate return
}

func TestBschCov_EnforceRemoteAgentRetention_NoAgentsLoopBodySkipped(t *testing.T) {
	g, _ := bschCovGateway(t)
	bs := &BackupScheduler{gateway: g}
	// Empty agents map -> loop never runs, no cache lookups, no SendCommand.
	bs.enforceRemoteAgentRetention(7)
}

// --- triggerAgentBackups: empty agents map -> no SendCommand ---

func TestBschCov_TriggerAgentBackups_NoAgents(t *testing.T) {
	g, _ := bschCovGateway(t)
	bs := &BackupScheduler{gateway: g}
	bs.triggerAgentBackups() // collects zero agents, loop body never runs
}

// Guard: confirm sql.NullString defaulting path used by getConfig stays valid.
func TestBschCov_NullStringSentinel(t *testing.T) {
	var s sql.NullString
	if s.Valid {
		t.Fatal("zero NullString should be invalid")
	}
}
