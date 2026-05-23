package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

var dnsAuditColumns = []string{
	"id", "agent_id", "config_id", "action", "old_values", "new_values",
	"sync_duration_ms", "sync_error", "performed_by", "performed_at",
	"ip_address", "user_agent",
}

// ===== RecordDNSSyncAudit =====

func TestDNSRepo_RecordDNSSyncAudit_Success(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	configID := 5
	by := "alice"
	mock.ExpectExec(`INSERT INTO dns_config_audit`).
		WithArgs("agent-1", &configID, "synced", 250, (*string)(nil), &by).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.RecordDNSSyncAudit(context.Background(), "agent-1", &configID, true, 250, nil, &by); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_RecordDNSSyncAudit_Failure(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	errStr := "timeout"
	mock.ExpectExec(`INSERT INTO dns_config_audit`).
		WithArgs("agent-1", (*int)(nil), "sync_failed", 5000, &errStr, (*string)(nil)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.RecordDNSSyncAudit(context.Background(), "agent-1", nil, false, 5000, &errStr, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_RecordDNSSyncAudit_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`INSERT INTO dns_config_audit`).
		WillReturnError(errors.New("boom"))
	if err := r.RecordDNSSyncAudit(context.Background(), "a", nil, true, 100, nil, nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetDNSAuditLog =====

func TestDNSRepo_GetDNSAuditLog_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(dnsAuditColumns).
		AddRow(1, "agent-1", int32(5), "synced", []byte(`{"old":1}`), []byte(`{"new":2}`),
			int32(250), "timeout", "alice", now, "1.2.3.4", "TestAgent/1.0").
		AddRow(2, "agent-1", nil, "config_changed", nil, nil,
			nil, nil, nil, now, nil, nil)
	mock.ExpectQuery(`FROM dns_config_audit\s+WHERE agent_id = \$1`).
		WithArgs("agent-1", 10).
		WillReturnRows(rows)
	got, err := r.GetDNSAuditLog(context.Background(), "agent-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	// First row should have config_id, sync_duration_ms, sync_error, performed_by, ip_address, user_agent populated.
	if got[0].ConfigID == nil || *got[0].ConfigID != 5 {
		t.Errorf("row0 ConfigID mismatch: %+v", got[0])
	}
	if got[0].SyncError == nil || *got[0].SyncError != "timeout" {
		t.Errorf("row0 SyncError mismatch")
	}
	if got[0].PerformedBy == nil || *got[0].PerformedBy != "alice" {
		t.Errorf("row0 PerformedBy mismatch")
	}
	if len(got[0].OldValues) == 0 || len(got[0].NewValues) == 0 {
		t.Errorf("row0 OldValues/NewValues should be populated")
	}
	// Second row should have all nullables as nil.
	if got[1].ConfigID != nil || got[1].SyncError != nil {
		t.Errorf("row1 should have nil nullables: %+v", got[1])
	}
}

func TestDNSRepo_GetDNSAuditLog_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_config_audit`).WillReturnError(errors.New("boom"))
	if _, err := r.GetDNSAuditLog(context.Background(), "a", 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_GetDNSAuditLog_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// id column receives a string -> Scan fails.
	bad := sqlmock.NewRows(dnsAuditColumns).
		AddRow("not-int", "a", nil, "synced", nil, nil, nil, nil, nil, time.Now(), nil, nil)
	mock.ExpectQuery(`FROM dns_config_audit`).WillReturnRows(bad)
	if _, err := r.GetDNSAuditLog(context.Background(), "a", 10); err == nil {
		t.Fatal("expected scan error")
	}
}

// ===== GetAllDNSAuditLogs =====

func TestDNSRepo_GetAllDNSAuditLogs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(dnsAuditColumns).
		AddRow(1, "agent-1", int32(5), "synced", nil, nil,
			nil, nil, nil, now, nil, nil).
		AddRow(2, "agent-2", nil, "sync_failed", nil, nil,
			int32(5000), "timeout", nil, now, "10.0.0.1", "ua")
	mock.ExpectQuery(`FROM dns_config_audit\s+ORDER BY performed_at DESC`).
		WithArgs(50).
		WillReturnRows(rows)
	got, err := r.GetAllDNSAuditLogs(context.Background(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("want 2, got %d", len(got))
	}
	// Row 1 has SyncDurationMs + IPAddress + UserAgent populated.
	if got[1].SyncDurationMs == nil || *got[1].SyncDurationMs != 5000 {
		t.Errorf("row1 SyncDurationMs mismatch")
	}
	if got[1].IPAddress == nil || *got[1].IPAddress != "10.0.0.1" {
		t.Errorf("row1 IPAddress mismatch")
	}
}

func TestDNSRepo_GetAllDNSAuditLogs_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_config_audit`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllDNSAuditLogs(context.Background(), 10); err == nil {
		t.Fatal("expected error")
	}
}
