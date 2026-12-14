package repository

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Only the two IP columns are written; an empty value keeps the stored one.
func TestUpdateAgentPublicIPs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE agent_configurations\s+SET public_ipv4 = COALESCE\(NULLIF\(\$1, ''\), public_ipv4\),\s+public_ipv6 = COALESCE\(NULLIF\(\$2, ''\), public_ipv6\),\s+updated_at = NOW\(\)\s+WHERE agent_id = \$3`).
		WithArgs("203.0.113.1", "", "agent-x").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewAgentConfigEndpointsSQL(db).UpdateAgentPublicIPs(context.Background(), "agent-x", "203.0.113.1", ""); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
