package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDomainRoutingSyncSQL_GetGroupIDByRuleRow verifies the rule->group lookup
// binds the rule id.
func TestDomainRoutingSyncSQL_GetGroupIDByRuleRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT group_id FROM domain_routing_rules WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"group_id"}).AddRow(42))

	var groupID int
	if err := NewDomainRoutingSyncSQL(db).GetGroupIDByRuleRow(context.Background(), 7).Scan(&groupID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if groupID != 42 {
		t.Errorf("got %d, want 42", groupID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDomainRoutingSyncSQL_UpdateLearnedIPsUnion verifies the jsonb set-union
// update binds the json, group id and agent id.
func TestDomainRoutingSyncSQL_UpdateLearnedIPsUnion(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE domain_routing_groups\s+SET learned_ips = .*jsonb_agg\(DISTINCT val\).*WHERE id = \$2 AND agent_id = \$3`).
		WithArgs(`["1.2.3.4"]`, 42, "agent-x").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewDomainRoutingSyncSQL(db).UpdateLearnedIPsUnion(context.Background(), `["1.2.3.4"]`, 42, "agent-x")
	if err != nil {
		t.Fatalf("UpdateLearnedIPsUnion: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
