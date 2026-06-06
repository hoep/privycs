package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDNSAgentConfigSQL_GetDNSEnforcementRow verifies the enforcement read
// binds the agent id and returns the five COALESCEd columns.
func TestDNSAgentConfigSQL_GetDNSEnforcementRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT\s+COALESCE\(dns_enforcement_mode, 'off'\).*FROM agent_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"mode", "v4p", "v6p", "v4s", "v6s"}).
			AddRow("block_bypass", "1.1.1.1", "", "", ""))

	var mode, v4p, v6p, v4s, v6s string
	err = NewDNSAgentConfigSQL(db).GetDNSEnforcementRow(context.Background(), "agent-1").
		Scan(&mode, &v4p, &v6p, &v4s, &v6s)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mode != "block_bypass" || v4p != "1.1.1.1" {
		t.Errorf("got mode=%q v4p=%q", mode, v4p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDNSAgentConfigSQL_UpdateDNSEnforcement verifies the enforcement UPDATE
// binds its six values.
func TestDNSAgentConfigSQL_UpdateDNSEnforcement(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE agent_configurations\s+SET dns_enforcement_mode = \$1.*WHERE agent_id = \$6`).
		WithArgs("off", "1.1.1.1", "", "", "", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewDNSAgentConfigSQL(db).UpdateDNSEnforcement(context.Background(),
		"off", "1.1.1.1", "", "", "", "agent-1")
	if err != nil {
		t.Fatalf("UpdateDNSEnforcement: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got %d rows", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
