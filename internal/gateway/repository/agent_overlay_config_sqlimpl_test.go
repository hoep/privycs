package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentOverlayConfigSQL_GetOverlayConfigRow verifies the overlay-config
// read binds the agent id.
func TestAgentOverlayConfigSQL_GetOverlayConfigRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT\s+COALESCE\(overlay_veth_base_subnet::text, '10.200.0.0/16'\),\s+COALESCE\(overlay_veth_prefix_length, 30\)\s+FROM agent_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"subnet", "prefix"}).AddRow("10.200.0.0/16", 30))

	var subnet string
	var prefix int
	err = NewAgentOverlayConfigSQL(db).GetOverlayConfigRow(context.Background(), "agent-1").Scan(&subnet, &prefix)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if subnet != "10.200.0.0/16" || prefix != 30 {
		t.Errorf("got subnet=%q prefix=%d", subnet, prefix)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentOverlayConfigSQL_UpdateOverlayConfig verifies the overlay-config
// UPDATE binds its three values.
func TestAgentOverlayConfigSQL_UpdateOverlayConfig(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE agent_configurations\s+SET.*overlay_veth_base_subnet = \$1::cidr.*WHERE agent_id = \$3`).
		WithArgs("10.200.0.0/16", 30, "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewAgentOverlayConfigSQL(db).UpdateOverlayConfig(context.Background(), "10.200.0.0/16", 30, "agent-1")
	if err != nil {
		t.Fatalf("UpdateOverlayConfig: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got %d rows", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
