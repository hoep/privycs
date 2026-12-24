package main

import (
	"context"
	"net"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// A re-ban of an address that was banned before must revive its row: the
// table allows one row per (agent_id, ip_address), and a plain INSERT made a
// manual re-ban fail ("duplicate key ... unique_agent_ip_decision") and the
// agent roll the block back.
func TestCreateDecision_RevivesExistingAgentIPRow(t *testing.T) {
	t.Parallel()
	r, mock := newCrowdSecRepoForTest(t)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO crowdsec_decisions .*ON CONFLICT \(agent_id, ip_address\) DO UPDATE SET.*` +
		`origin\s+= CASE WHEN crowdsec_decisions.is_active AND crowdsec_decisions.origin = 'manual' AND EXCLUDED.origin <> 'manual' THEN 'manual' ELSE EXCLUDED.origin END.*` +
		`is_active\s+= EXCLUDED.is_active.*deleted_at\s+= NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(int64(42), now, now))
	reason := "Repeated login attempts"
	d := &CrowdSecDecision{
		AgentID: "agent-1", IPAddress: net.ParseIP("203.0.113.66"),
		DecisionType: "ban", Origin: "manual", IsActive: true, Reason: &reason,
	}
	if err := r.CreateDecision(context.Background(), d); err != nil {
		t.Fatalf("CreateDecision: %v", err)
	}
	if d.ID != 42 {
		t.Fatalf("ID = %d, want the revived row 42", d.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
