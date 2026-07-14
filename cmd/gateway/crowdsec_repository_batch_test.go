package main

// Tests for crowdsec_repository_batch.go's UpsertDecisionsBatch.
//
// The batch upsert internally constructs a TaxonomyRepository to classify
// scenarios. For tests that supply decisions WITHOUT scenarios, classification
// is skipped (the loop's `if d.Scenario != nil && *d.Scenario != ""` guard
// means the taxonomy repo is never queried). All tests below use nil/empty
// scenarios so we only need to mock the upsert INSERT itself.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// makeBareDecision returns a minimal *CrowdSecDecision with nil scenario so
// the batch upsert skips taxonomy classification entirely.
func makeBareDecision(agent, ip string) *CrowdSecDecision {
	return &CrowdSecDecision{
		AgentID:      agent,
		IPAddress:    net.ParseIP(ip),
		DecisionType: "ban",
		Origin:       "crowdsec",
	}
}

// distinctDecisions builds n decisions that all differ in (agent_id, ip_address),
// the conflict target of the batch upsert. The chunking tests below MUST use
// distinct keys: UpsertDecisionsBatch now collapses same-key decisions before
// chunking, because PostgreSQL rejects a whole INSERT ... ON CONFLICT DO UPDATE
// command that proposes the same conflict key twice ("cannot affect row a second
// time"). The previous fixtures handed 1600 copies of one single (agent, IP) to a
// statement the database could never have executed -- sqlmock matched the SQL text
// and stayed green, which is exactly how the bug survived.
func distinctDecisions(agent string, n int) []*CrowdSecDecision {
	out := make([]*CrowdSecDecision, n)
	for i := range out {
		out[i] = makeBareDecision(agent, fmt.Sprintf("10.0.%d.%d", i/256, i%256))
	}
	return out
}

func TestUpsertDecisionsBatch_Empty(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })
	n, err := r.UpsertDecisionsBatch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("empty batch should return 0, got %d", n)
	}
	n2, err := r.UpsertDecisionsBatch(context.Background(), []*CrowdSecDecision{})
	if err != nil || n2 != 0 {
		t.Errorf("empty slice should return 0, got %d, %v", n2, err)
	}
}

func TestUpsertDecisionsBatch_SingleChunk(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).
		WillReturnResult(sqlmock.NewResult(0, 3))

	decisions := []*CrowdSecDecision{
		makeBareDecision("a1", "1.2.3.4"),
		makeBareDecision("a1", "5.6.7.8"),
		makeBareDecision("a2", "9.10.11.12"),
	}
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("expected 3 affected, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestUpsertDecisionsBatch_ChunksByLimit(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	// chunkSize = 1500. With 1600 decisions we expect 2 ExecContext calls
	// (one full chunk of 1500, one tail of 100).
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 1500))
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 100))

	decisions := distinctDecisions("a", 1600)
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1600 {
		t.Errorf("expected total 1600, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestUpsertDecisionsBatch_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).
		WillReturnError(errors.New("connection lost"))

	_, err := r.UpsertDecisionsBatch(context.Background(), []*CrowdSecDecision{
		makeBareDecision("a", "1.2.3.4"),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUpsertDecisionsBatch_PartialFailureReturnsCount(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	// First chunk succeeds, second fails. The function should return the
	// running total + the error.
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 1500))
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnError(errors.New("boom"))

	decisions := distinctDecisions("a", 1600)
	n, err := r.UpsertDecisionsBatch(context.Background(), decisions)
	if err == nil {
		t.Fatal("expected error from second chunk")
	}
	if n != 1500 {
		t.Errorf("partial-fail should return running total 1500, got %d", n)
	}
}

// TestUpsertDecisionsBatch_DedupesSameConflictKey pins the guard against
// PostgreSQL's "ON CONFLICT DO UPDATE command cannot affect row a second time".
// CrowdSec routinely ships the same IP twice in one sync (two scenarios, two
// decision_ids), and a single duplicate used to abort the entire 1500-row chunk
// and every chunk after it. The batch must therefore reach the database with one
// row per (agent_id, ip_address) -- keeping the LAST one, as the per-row upsert
// loop this batch replaced did.
func TestUpsertDecisionsBatch_DedupesSameConflictKey(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewCrowdSecRepository(func() *sql.DB { return db })

	// 3 decisions, only 2 distinct conflict keys -> ONE Exec with 2 rows.
	mock.ExpectExec(`INSERT INTO crowdsec_decisions`).WillReturnResult(sqlmock.NewResult(0, 2))

	first := makeBareDecision("a", "10.0.0.1")
	dup := makeBareDecision("a", "10.0.0.1")
	dup.Origin = "suricata" // the later duplicate must win
	other := makeBareDecision("a", "10.0.0.2")

	n, err := r.UpsertDecisionsBatch(context.Background(), []*CrowdSecDecision{first, other, dup})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("expected 2 affected rows, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}

	// Same agent+IP collapses to one row, last write wins; a different IP survives.
	got := dedupeDecisionsByConflictKey([]*CrowdSecDecision{first, other, dup})
	if len(got) != 2 {
		t.Fatalf("expected 2 deduped decisions, got %d", len(got))
	}
	if got[0].Origin != "suricata" {
		t.Errorf("last duplicate should win, got origin %q", got[0].Origin)
	}
	if got[1].IPAddress.String() != "10.0.0.2" {
		t.Errorf("distinct key must survive, got %s", got[1].IPAddress)
	}
}
