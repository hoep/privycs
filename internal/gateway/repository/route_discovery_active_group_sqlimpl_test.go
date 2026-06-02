package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRouteDiscoverySQL_ListActiveAgentsInGroupRows verifies the active-only
// group-member read binds the group id and filters on is_active.
func TestRouteDiscoverySQL_ListActiveAgentsInGroupRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id\s+FROM agent_group_members\s+WHERE agent_group_id = \$1 AND is_active = true\s+ORDER BY joined_at ASC`).
		WithArgs("group-7").
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("a1").AddRow("a2"))

	rows, err := NewRouteDiscoverySQL(db).ListActiveAgentsInGroupRows(context.Background(), "group-7")
	if err != nil {
		t.Fatalf("ListActiveAgentsInGroupRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	n := 0
	for rows.Next() {
		n++
	}
	if n != 2 {
		t.Errorf("got %d rows, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
