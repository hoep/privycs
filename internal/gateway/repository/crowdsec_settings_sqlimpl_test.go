package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestCrowdSecSettingsSQL_GetSettingsRow verifies the per-agent settings read.
func TestCrowdSecSettingsSQL_GetSettingsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id, ban_duration, progressive_ban, progressive_multiplier, debug_mode, updated_at\s+FROM crowdsec_settings\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "ban_duration", "progressive_ban", "progressive_multiplier", "debug_mode", "updated_at"}).
			AddRow("agent-1", "4h", false, 3, false, time.Unix(1_700_000_000, 0)))

	var id, ban string
	var prog, debug bool
	var mult int
	var updated time.Time
	err = NewCrowdSecSettingsSQL(db).GetSettingsRow(context.Background(), "agent-1").
		Scan(&id, &ban, &prog, &mult, &debug, &updated)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ban != "4h" || mult != 3 {
		t.Errorf("got ban=%q mult=%d", ban, mult)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestCrowdSecSettingsSQL_UpsertSettings verifies the settings upsert binds its
// five values.
func TestCrowdSecSettingsSQL_UpsertSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO crowdsec_settings.*ON CONFLICT \(agent_id\)`).
		WithArgs("agent-1", "8h", true, 5, true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewCrowdSecSettingsSQL(db).UpsertSettings(context.Background(), "agent-1", "8h", true, 5, true); err != nil {
		t.Fatalf("UpsertSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
