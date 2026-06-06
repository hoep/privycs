package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSuricataAutoBanSQL_ListWhitelistByAgentRows verifies the agent-scoped
// whitelist read binds the agent id and filters is_active.
func TestSuricataAutoBanSQL_ListWhitelistByAgentRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, ip_address, cidr_notation, whitelist_type, reason, created_by, created_at\s+FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND is_active = true\s+ORDER BY created_at ASC`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "ip_address", "cidr_notation", "whitelist_type", "reason", "created_by", "created_at"}).
			AddRow(1, "10.0.0.1", "/32", "manual", nil, nil, "2026-01-01"))

	rows, err := NewSuricataAutoBanSQL(db).ListWhitelistByAgentRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListWhitelistByAgentRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
