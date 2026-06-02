package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSuricataAutoBanSQL_GetSuricataConfigRow verifies the per-agent config
// read.
func TestSuricataAutoBanSQL_GetSuricataConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM suricata_config\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	var id int
	if err := NewSuricataAutoBanSQL(db).GetSuricataConfigRow(context.Background(), "agent-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSuricataAutoBanSQL_InsertAutoBan verifies the 26-param ban-audit insert.
func TestSuricataAutoBanSQL_InsertAutoBan(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO suricata_auto_bans`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 26)
	for i := range args {
		args[i] = i
	}
	if err := NewSuricataAutoBanSQL(db).InsertAutoBan(context.Background(), args...); err != nil {
		t.Fatalf("InsertAutoBan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSuricataAutoBanSQL_UpdateAlertAutoBanStatus verifies the alert
// status-link update returns a result.
func TestSuricataAutoBanSQL_UpdateAlertAutoBanStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE suricata_alerts\s+SET auto_ban_triggered = true`).
		WithArgs(42, "alert-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewSuricataAutoBanSQL(db).UpdateAlertAutoBanStatus(context.Background(), 42, "alert-1")
	if err != nil {
		t.Fatalf("UpdateAlertAutoBanStatus: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
