package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestCrowdSecBroadcastSQL_GetLastBanEventTypeRow verifies the shared
// state-change lookup.
func TestCrowdSecBroadcastSQL_GetLastBanEventTypeRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT event_type FROM system_activity_events\s+WHERE target_id = \$1`).
		WithArgs("1.2.3.4").
		WillReturnRows(sqlmock.NewRows([]string{"event_type"}).AddRow("security_ban_created"))

	var et string
	if err := NewCrowdSecBroadcastSQL(db).GetLastBanEventTypeRow(context.Background(), "1.2.3.4").Scan(&et); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if et != "security_ban_created" {
		t.Errorf("got %q", et)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCrowdSecBroadcastSQL_ListActiveAgentIDsRows verifies the active-agent
// reader.
func TestCrowdSecBroadcastSQL_ListActiveAgentIDsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id FROM agent_configurations WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))

	rows, err := NewCrowdSecBroadcastSQL(db).ListActiveAgentIDsRows(context.Background())
	if err != nil {
		t.Fatalf("ListActiveAgentIDsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCrowdSecBroadcastSQL_CountActiveBansRow verifies the active-bans count.
func TestCrowdSecBroadcastSQL_CountActiveBansRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM crowdsec_decisions WHERE is_active = true`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(12))

	var n int
	if err := NewCrowdSecBroadcastSQL(db).CountActiveBansRow(context.Background()).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 12 {
		t.Errorf("got %d, want 12", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
