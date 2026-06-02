package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWSInterfaceStatusSQL_GetInterfaceStatusByNameRow verifies the de-dup
// status read.
func TestWSInterfaceStatusSQL_GetInterfaceStatusByNameRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT status FROM wireguard_interfaces\s+WHERE interface_name = \$1 AND agent_id = \$2`).
		WithArgs("wg0", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("active"))

	var status string
	if err := NewWSInterfaceStatusSQL(db).GetInterfaceStatusByNameRow(context.Background(), "wg0", "agent-1").Scan(&status); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if status != "active" {
		t.Errorf("got %q", status)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWSInterfaceStatusSQL_UpdateInterfaceStatusByName verifies the status
// write returns a result.
func TestWSInterfaceStatusSQL_UpdateInterfaceStatusByName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET status = \$1, updated_at = NOW\(\)\s+WHERE interface_name = \$2 AND agent_id = \$3`).
		WithArgs("inactive", "wg0", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewWSInterfaceStatusSQL(db).UpdateInterfaceStatusByName(context.Background(), "inactive", "wg0", "agent-1")
	if err != nil {
		t.Fatalf("UpdateInterfaceStatusByName: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWSInterfaceStatusSQL_InsertInterfaceStateChangeEvent verifies the
// 7-param state-change audit insert.
func TestWSInterfaceStatusSQL_InsertInterfaceStateChangeEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO interface_control_events`).
		WithArgs("evt-1", "wg0", "agent-1", "state_change_up", "system", true, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewWSInterfaceStatusSQL(db).InsertInterfaceStateChangeEvent(context.Background(),
		"evt-1", "wg0", "agent-1", "state_change_up", "system", true, "")
	if err != nil {
		t.Fatalf("InsertInterfaceStateChangeEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
