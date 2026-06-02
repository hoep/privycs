package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestCrowdSecBroadcastSQL_CountActiveBansForAgentRow verifies the per-agent
// active-bans count binds the agent id and filters expiry.
func TestCrowdSecBroadcastSQL_CountActiveBansForAgentRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM crowdsec_decisions\s+WHERE agent_id = \$1\s+AND is_active = true\s+AND \(expires_at IS NULL OR expires_at > NOW\(\)\)`).
		WithArgs("agent-z").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

	var n int
	if err := NewCrowdSecBroadcastSQL(db).CountActiveBansForAgentRow(context.Background(), "agent-z").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 5 {
		t.Errorf("got %d, want 5", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
